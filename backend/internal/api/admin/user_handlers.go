package admin

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"google-ai-proxy/internal/auth"
	"google-ai-proxy/internal/db"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type userResponse struct {
	ID            uint64  `json:"id"`
	Email         string  `json:"email"`
	Nickname      string  `json:"nickname"`
	Avatar        string  `json:"avatar"`
	Credits       int     `json:"credits"`
	TotalRedeemed int     `json:"total_redeemed"`
	UsageCount    int     `json:"usage_count"`
	Status        string  `json:"status"`
	EmailVerified bool    `json:"email_verified"`
	InviteCode    string  `json:"invite_code"`
	InvitedBy     *uint64 `json:"invited_by"`
	InviteCount   int     `json:"invite_count"`
	LastLoginAt   int64   `json:"last_login_at"`
	CreatedAt     int64   `json:"created_at"`
	UpdatedAt     int64   `json:"updated_at"`
}

type updateUserRequest struct {
	Credits  *int    `json:"credits"`
	Delta    *int    `json:"delta"`
	Status   *string `json:"status"`
	Nickname *string `json:"nickname"`
}

func buildUserResponse(user db.User) userResponse {
	lastLoginAt := int64(0)
	if user.LastLoginAt != nil {
		lastLoginAt = user.LastLoginAt.UnixMilli()
	}

	return userResponse{
		ID:            user.ID,
		Email:         user.Email,
		Nickname:      user.Nickname,
		Avatar:        user.Avatar,
		Credits:       user.Credits,
		TotalRedeemed: user.TotalRedeemed,
		UsageCount:    user.UsageCount,
		Status:        user.Status,
		EmailVerified: user.EmailVerified,
		InviteCode:    user.InviteCode,
		InvitedBy:     user.InvitedBy,
		InviteCount:   user.InviteCount,
		LastLoginAt:   lastLoginAt,
		CreatedAt:     user.CreatedAt.UnixMilli(),
		UpdatedAt:     user.UpdatedAt.UnixMilli(),
	}
}

func ListUsers(c *gin.Context) {
	limit, offset := parseListPagination(c)
	queryText := strings.TrimSpace(c.Query("q"))
	status := strings.TrimSpace(c.DefaultQuery("status", "all"))

	query := db.DB.Model(&db.User{})
	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	if queryText != "" {
		likeExpr := "%" + queryText + "%"
		if userID, err := strconv.ParseUint(queryText, 10, 64); err == nil {
			query = query.Where("id = ? OR email LIKE ? OR nickname LIKE ?", userID, likeExpr, likeExpr)
		} else {
			query = query.Where("email LIKE ? OR nickname LIKE ?", likeExpr, likeExpr)
		}
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query users"})
		return
	}

	var users []db.User
	if err := query.Order("updated_at DESC").Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query users"})
		return
	}

	items := make([]userResponse, 0, len(users))
	for _, user := range users {
		items = append(items, buildUserResponse(user))
	}

	c.JSON(http.StatusOK, gin.H{
		"items":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
		"q":      queryText,
		"status": status,
	})
}

func UpdateUser(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || userID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: " + err.Error()})
		return
	}

	if req.Credits == nil && req.Delta == nil && req.Status == nil && req.Nickname == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nothing to update"})
		return
	}
	if req.Credits != nil && req.Delta != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provide either credits or delta, not both"})
		return
	}

	var updatedUser db.User
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		var user db.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, userID).Error; err != nil {
			return err
		}

		updates := map[string]interface{}{"updated_at": time.Now()}
		deltaAmount := 0
		if req.Status != nil {
			updates["status"] = strings.TrimSpace(*req.Status)
		}
		if req.Nickname != nil {
			updates["nickname"] = strings.TrimSpace(*req.Nickname)
		}
		if req.Credits != nil {
			deltaAmount = *req.Credits - user.Credits
			updates["credits"] = *req.Credits
		}
		if req.Delta != nil {
			deltaAmount = *req.Delta
			updates["credits"] = gorm.Expr("credits + ?", deltaAmount)
		}

		if err := tx.Model(&db.User{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
			return err
		}

		if deltaAmount != 0 {
			var afterUser db.User
			if err := tx.Select("id", "credits").First(&afterUser, userID).Error; err != nil {
				return err
			}
			txRecord := db.CreditTransaction{
				UserID:       userID,
				Delta:        deltaAmount,
				BalanceAfter: afterUser.Credits,
				Type:         "admin_adjust",
				Source:       "admin",
				SourceID:     strconv.FormatUint(userID, 10),
				Note:         fmt.Sprintf("Administrator adjusted balance by %d", deltaAmount),
				CreatedAt:    time.Now(),
			}
			if err := tx.Create(&txRecord).Error; err != nil {
				return err
			}
		}

		if err := tx.First(&updatedUser, userID).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"item": buildUserResponse(updatedUser)})
}

func GetUser(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || userID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var user db.User
	if err := db.DB.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"item": buildUserResponse(user)})
}

func BanUser(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || userID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	if err := db.DB.Model(&db.User{}).Where("id = ?", userID).Update("status", "banned").Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to ban user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func UnbanUser(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || userID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	if err := db.DB.Model(&db.User{}).Where("id = ?", userID).Update("status", "active").Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to unban user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func SetRole(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || userID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var req struct {
		Role string `json:"role" binding:"required,oneof=user operator admin"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	if err := db.DB.Model(&db.User{}).Where("id = ?", userID).Update("role", req.Role).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to set role"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ResetPasswordRequest 重置密码请求
type ResetPasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// ResetPassword 重置用户密码
func ResetPassword(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || userID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "密码长度至少6位"})
		return
	}

	// 检查用户是否存在
	var user db.User
	if err := db.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to find user"})
		return
	}

	// 哈希新密码
	hashedPassword, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码加密失败"})
		return
	}

	// 更新密码
	if err := db.DB.Model(&db.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"password_hash": hashedPassword,
		"updated_at":    time.Now(),
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to reset password"})
		return
	}

	// 获取操作者ID
	operatorID := ""
	if id, exists := c.Get("adminOperatorID"); exists {
		operatorID = id.(string)
	}

	// 记录审计日志
	auditLog := db.AdminAuditLog{
		AdminID:      operatorID,
		Action:       "reset_password",
		TargetUserID: &userID,
		Detail:       fmt.Sprintf("Reset password for user %s (UID: %d)", user.Email, userID),
		IP:           c.ClientIP(),
		CreatedAt:    time.Now(),
	}
	db.DB.Create(&auditLog)

	c.JSON(http.StatusOK, gin.H{
		"ok":      true,
		"message": "密码重置成功",
	})
}
