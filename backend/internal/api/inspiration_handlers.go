package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"google-ai-proxy/internal/db"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ListPublicInspirations 列出公开的灵感
func ListPublicInspirations(c *gin.Context) {
	limit, offset := parseListPagination(c)
	typeFilter := strings.TrimSpace(c.Query("type")) // image/video/all
	sortBy := strings.TrimSpace(c.DefaultQuery("sort_by", "new"))

	query := db.DB.Model(&db.InspirationPost{}).
		Where("status = ? AND review_status = ?", "published", "approved")

	if typeFilter != "" && typeFilter != "all" {
		query = query.Where("type = ?", typeFilter)
	}

	orderClause := "published_at DESC, id DESC"
	if sortBy == "popular" {
		orderClause = "like_count DESC, published_at DESC, id DESC"
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query inspirations"})
		return
	}

	var posts []db.InspirationPost
	if err := query.Order(orderClause).Limit(limit).Offset(offset).Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query inspirations"})
		return
	}

	userIDSet := map[uint64]struct{}{}
	for _, post := range posts {
		userIDSet[post.UserID] = struct{}{}
	}
	userIDs := make([]uint64, 0, len(userIDSet))
	for id := range userIDSet {
		userIDs = append(userIDs, id)
	}

	authors := map[uint64]db.User{}
	if len(userIDs) > 0 {
		var users []db.User
		if err := db.DB.Select("id", "nickname", "avatar").Where("id IN ?", userIDs).Find(&users).Error; err == nil {
			for _, user := range users {
				authors[user.ID] = user
			}
		}
	}

	items := make([]inspirationResponse, 0, len(posts))
	for _, post := range posts {
		author := authors[post.UserID]
		if author.ID == 0 {
			author = db.User{ID: post.UserID, Nickname: "Creator"}
		}
		items = append(items, buildPublicInspirationResponse(post, author))
	}

	c.JSON(http.StatusOK, gin.H{
		"items":   items,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

// buildPublicInspirationResponse 构建公开的灵感响应
func buildPublicInspirationResponse(post db.InspirationPost, author db.User) inspirationResponse {
	publishedAt := post.PublishedAt
	if publishedAt.IsZero() {
		publishedAt = post.CreatedAt
	}

	mediaURLs := parseJSONStringArray(post.MediaURLs)
	images := []string{}
	videoURL := ""
	postType := strings.ToLower(strings.TrimSpace(post.Type))
	if postType == "video" {
		if len(mediaURLs) > 0 {
			videoURL = mediaURLs[0]
		}
	} else {
		images = mediaURLs
	}

	coverURL := strings.TrimSpace(post.CoverURL)
	if coverURL == "" {
		if len(images) > 0 {
			coverURL = images[0]
		} else {
			coverURL = videoURL
		}
	}

	// 解析 Tags
	tags := parseJSONStringArray(post.Tags)

	reviewedAtUnix := int64(0)
	if post.ReviewedAt != nil && !post.ReviewedAt.IsZero() {
		reviewedAtUnix = post.ReviewedAt.UnixMilli()
	}

	return inspirationResponse{
		ID:               post.ID,
		ShareID:          post.ShareID,
		Type:             post.Type,
		Title:            post.Title,
		Description:      post.Description,
		Prompt:           post.Prompt,
		Images:           images,
		VideoURL:         videoURL,
		CoverURL:         coverURL,
		Tags:             tags,
		ReviewStatus:     post.ReviewStatus,
		ReviewedBySource: post.ReviewedBySource,
		ReviewedByID:     post.ReviewedByID,
		ReviewedAt:       reviewedAtUnix,
		PublishedAt:      publishedAt.UnixMilli(),
		Author: authorResponse{
			UserID:   author.ID,
			Nickname: author.Nickname,
			Avatar:   author.Avatar,
		},
	}
}

// GetPublicInspiration 获取单个公开的灵感
func GetPublicInspiration(c *gin.Context) {
	shareID := strings.TrimSpace(c.Param("shareID"))
	if shareID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid share id"})
		return
	}

	var post db.InspirationPost
	if err := db.DB.Where("share_id = ? AND status = ? AND review_status = ?", shareID, "published", "approved").First(&post).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "inspiration not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query inspiration"})
		}
		return
	}

	var author db.User
	if err := db.DB.Select("id", "nickname", "avatar").First(&author, post.UserID).Error; err != nil {
		author = db.User{ID: post.UserID, Nickname: "Creator"}
	}

	c.JSON(http.StatusOK, buildPublicInspirationResponse(post, author))
}

// PublishInspiration 发布灵感
func PublishInspiration(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "please login first"})
		return
	}

	type PublishRequest struct {
		GenerationID uint64   `json:"generation_id"` // 可选：从已有generation分享
		Title        string   `json:"title" binding:"required,min=2,max=100"`
		Description  string   `json:"description"`
		Prompt       string   `json:"prompt"`
		Tags         []string `json:"tags"`
		Images       []string `json:"images"`    // 直接上传模式使用的图片
		VideoURL     string   `json:"video_url"` // 直接上传模式使用的视频
		CoverURL     string   `json:"cover_url"`
		Type         string   `json:"type"` // image/video
	}
	var req PublishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	shareID := uuid.New().String()[:8]
	now := time.Now()

	var post db.InspirationPost

	// 模式1：从已有的generation分享
	if req.GenerationID > 0 {
		var gen db.Generation
		if err := db.DB.Where("id = ? AND user_id = ?", req.GenerationID, userID).First(&gen).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "generation not found"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query generation"})
			}
			return
		}

		mediaURLs := gen.Images
		if gen.VideoURL != "" {
			mediaJSON, _ := json.Marshal([]string{gen.VideoURL})
			mediaURLs = string(mediaJSON)
		}

		post = db.InspirationPost{
			ShareID:             shareID,
			UserID:              userID,
			SourceGenerationID:  &req.GenerationID,
			Type:                gen.Type,
			Title:               req.Title,
			Prompt:              gen.Prompt,
			MediaURLs:           mediaURLs,
			Status:              "published",
			ReviewStatus:        "approved",
			PublishedAt:         now,
			CreatedAt:           now,
			UpdatedAt:           now,
		}
		if gen.Params != "" && gen.Params != "{}" {
			var params map[string]interface{}
			json.Unmarshal([]byte(gen.Params), &params)
			if params != nil && params["coverUrl"] != nil {
				post.CoverURL, _ = params["coverUrl"].(string)
			}
		}
	} else {
		// 模式2：直接上传分享
		// 验证至少有一种媒体
		hasImages := len(req.Images) > 0
		hasVideo := req.VideoURL != ""
		if !hasImages && !hasVideo {
			c.JSON(http.StatusBadRequest, gin.H{"error": "at least one image or video is required"})
			return
		}

		postType := strings.ToLower(strings.TrimSpace(req.Type))
		if postType == "" {
			postType = "image"
		}

		// 准备 MediaURLs
		var mediaURLs string
		if hasVideo {
			mediaJSON, _ := json.Marshal([]string{req.VideoURL})
			mediaURLs = string(mediaJSON)
		} else {
			mediaJSON, _ := json.Marshal(req.Images)
			mediaURLs = string(mediaJSON)
		}

		// 准备 Tags
		var tagsJSON []byte
		if len(req.Tags) > 0 {
			tagsJSON, _ = json.Marshal(req.Tags)
		}

		post = db.InspirationPost{
			ShareID:        shareID,
			UserID:         userID,
			Type:           postType,
			Title:          req.Title,
			Prompt:         req.Prompt,
			Description:    req.Description,
			MediaURLs:      mediaURLs,
			CoverURL:       req.CoverURL,
			Tags:           string(tagsJSON),
			Status:         "published",
			ReviewStatus:   "approved",
			PublishedAt:    now,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
	}

	if err := db.DB.Create(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to publish inspiration"})
		return
	}

	var author db.User
	if err := db.DB.Select("id", "nickname", "avatar").First(&author, userID).Error; err != nil {
		author = db.User{ID: userID, Nickname: "Creator"}
	}

	c.JSON(http.StatusOK, buildPublicInspirationResponse(post, author))
}

// ListMyInspirations 列出我的灵感
func ListMyInspirations(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "please login first"})
		return
	}

	limit, offset := parseListPagination(c)
	statusFilter := strings.TrimSpace(c.Query("status")) // all/pending/approved/rejected

	query := db.DB.Model(&db.InspirationPost{}).
		Where("user_id = ? AND status = ?", userID, "published")

	if statusFilter != "" && statusFilter != "all" {
		query = query.Where("review_status = ?", statusFilter)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query inspirations"})
		return
	}

	var posts []db.InspirationPost
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query inspirations"})
		return
	}

	var author db.User
	if err := db.DB.Select("id", "nickname", "avatar").First(&author, userID).Error; err != nil {
		author = db.User{ID: userID, Nickname: "Creator"}
	}

	items := make([]inspirationResponse, 0, len(posts))
	for _, post := range posts {
		items = append(items, buildPublicInspirationResponse(post, author))
	}

	c.JSON(http.StatusOK, gin.H{
		"items":   items,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

// UnshareInspirationByShareID 取消发布灵感
func UnshareInspirationByShareID(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "please login first"})
		return
	}

	shareID := strings.TrimSpace(c.Param("shareID"))
	if shareID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid share id"})
		return
	}

	result := db.DB.Where("share_id = ? AND user_id = ?", shareID, userID).Delete(&db.InspirationPost{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to unshare inspiration"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "inspiration not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "unshared successfully"})
}

// LikeInspiration 点赞灵感
func LikeInspiration(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "please login first"})
		return
	}

	shareID := strings.TrimSpace(c.Param("shareID"))
	if shareID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid share id"})
		return
	}

	var post db.InspirationPost
	if err := db.DB.Where("share_id = ? AND status = ? AND review_status = ?", shareID, "published", "approved").First(&post).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "inspiration not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query inspiration"})
		}
		return
	}

	// 检查是否已经点赞
	var existingLike db.InspirationLike
	err := db.DB.Where("post_id = ? AND user_id = ?", post.ID, userID).First(&existingLike).Error
	if err == nil {
		c.JSON(http.StatusOK, gin.H{"liked": true})
		return
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		like := db.InspirationLike{
			PostID:    post.ID,
			UserID:    userID,
			CreatedAt: now,
		}
		if err := tx.Create(&like).Error; err != nil {
			return err
		}
		if err := tx.Model(&db.InspirationPost{}).Where("id = ?", post.ID).UpdateColumn("like_count", gorm.Expr("like_count + ?", 1)).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to like inspiration"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"liked": true})
}

// UnlikeInspiration 取消点赞灵感
func UnlikeInspiration(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "please login first"})
		return
	}

	shareID := strings.TrimSpace(c.Param("shareID"))
	if shareID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid share id"})
		return
	}

	var post db.InspirationPost
	if err := db.DB.Where("share_id = ? AND status = ?", shareID, "published").First(&post).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "inspiration not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query inspiration"})
		}
		return
	}

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("post_id = ? AND user_id = ?", post.ID, userID).Delete(&db.InspirationLike{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected > 0 {
			if err := tx.Model(&db.InspirationPost{}).Where("id = ?", post.ID).UpdateColumn("like_count", gorm.Expr("like_count - ?", 1)).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to unlike inspiration"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"liked": false})
}

// GetInspirationLikeStatus 获取灵感点赞状态
func GetInspirationLikeStatus(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusOK, gin.H{"liked": false})
		return
	}

	shareID := strings.TrimSpace(c.Param("shareID"))
	if shareID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid share id"})
		return
	}

	var post db.InspirationPost
	if err := db.DB.Where("share_id = ? AND status = ?", shareID, "published").First(&post).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "inspiration not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query inspiration"})
		}
		return
	}

	var existingLike db.InspirationLike
	err := db.DB.Where("post_id = ? AND user_id = ?", post.ID, userID).First(&existingLike).Error
	liked := err == nil

	c.JSON(http.StatusOK, gin.H{"liked": liked})
}

// ListLikedInspirations 列出我点赞的灵感
func ListLikedInspirations(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "please login first"})
		return
	}

	limit, offset := parseListPagination(c)

	var likes []db.InspirationLike
	if err := db.DB.Where("user_id = ?", userID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&likes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query likes"})
		return
	}

	var total int64
	if err := db.DB.Model(&db.InspirationLike{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to count likes"})
		return
	}

	if len(likes) == 0 {
		c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": total})
		return
	}

	postIDs := make([]uint64, 0, len(likes))
	for _, like := range likes {
		postIDs = append(postIDs, like.PostID)
	}

	var posts []db.InspirationPost
	if err := db.DB.Where("id IN ?", postIDs).Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query inspirations"})
		return
	}

	userIDSet := map[uint64]struct{}{}
	for _, post := range posts {
		userIDSet[post.UserID] = struct{}{}
	}
	userIDs := make([]uint64, 0, len(userIDSet))
	for id := range userIDSet {
		userIDs = append(userIDs, id)
	}

	authors := map[uint64]db.User{}
	if len(userIDs) > 0 {
		var users []db.User
		if err := db.DB.Select("id", "nickname", "avatar").Where("id IN ?", userIDs).Find(&users).Error; err == nil {
			for _, user := range users {
				authors[user.ID] = user
			}
		}
	}

	postMap := map[uint64]db.InspirationPost{}
	for _, post := range posts {
		postMap[post.ID] = post
	}

	items := make([]inspirationResponse, 0, len(likes))
	for _, like := range likes {
		if post, ok := postMap[like.PostID]; ok {
			author := authors[post.UserID]
			if author.ID == 0 {
				author = db.User{ID: post.UserID, Nickname: "Creator"}
			}
			items = append(items, buildPublicInspirationResponse(post, author))
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items":   items,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

// MarkInspirationRemix 标记使用灵感 remix
func MarkInspirationRemix(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "please login first"})
		return
	}

	shareID := strings.TrimSpace(c.Param("shareID"))
	if shareID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid share id"})
		return
	}

	var post db.InspirationPost
	if err := db.DB.Where("share_id = ? AND status = ? AND review_status = ?", shareID, "published", "approved").First(&post).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "inspiration not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query inspiration"})
		}
		return
	}

	// 增加 remix count
	if err := db.DB.Model(&db.InspirationPost{}).Where("id = ?", post.ID).UpdateColumn("remix_count", gorm.Expr("remix_count + ?", 1)).Error; err != nil {
		log.Printf("failed to increment remix count: %v", err)
	}

	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

// ListInspirationTags 列出灵感标签
func ListInspirationTags(c *gin.Context) {
	// TODO: 实现标签功能
	c.JSON(http.StatusOK, gin.H{"tags": []string{}})
}
