package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"google-ai-proxy/internal/auth"
	"google-ai-proxy/internal/db"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type setRoleRequest struct {
	Role string `json:"role" binding:"required,oneof=user operator admin"`
}

type redeemKeyRequest struct {
	Key string `json:"key" binding:"required"`
}

type bindEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required,len=6"`
}

type updateProfileRequest struct {
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

// GetUserMe returns current user's info.
func GetUserMe(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}

	var user db.User
	if err := db.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户信息失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":             user.ID,
		"email":          user.Email,
		"nickname":       user.Nickname,
		"avatar":         user.Avatar,
		"credits":        user.Credits,
		"total_redeemed": user.TotalRedeemed,
		"invite_code":    user.InviteCode,
		"invite_count":   user.InviteCount,
		"checkin_streak": user.CheckinStreak,
		"last_checkin_date": func() string {
			if user.LastCheckinDate == nil {
				return ""
			}
			return user.LastCheckinDate.Format("2006-01-02")
		}(),
		"status":         user.Status,
		"email_verified": user.EmailVerified,
		"created_at":     user.CreatedAt.UnixMilli(),
	})
}

// RedeemKey redeems a license key for credits.
func RedeemKey(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}

	var req redeemKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求"})
		return
	}

	key := strings.TrimSpace(req.Key)
	if key == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入密钥"})
		return
	}

	// Validate license key
	claims, err := auth.ValidateLicenseKey(key)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的密钥"})
		return
	}

	// Check license in DB
	var license db.License
	err = db.DB.Where("id = ?", claims.ID).First(&license).Error
	if err != nil {
		// Create license record if not exists (for backward compatibility)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			license = db.License{
				ID:          claims.ID,
				Balance:     claims.Credits,
				Status:      LicenseStatusActive,
				OriginalKey: key,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			}
			if err := db.DB.Create(&license).Error; err != nil {
				log.Printf("failed to create license record: %v", err)
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "兑换失败"})
			return
		}
	}

	// Check license status
	if license.Status != LicenseStatusActive {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该密钥已失效"})
		return
	}
	if license.Balance <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该密钥已用完"})
		return
	}

	// Start transaction
	tx := db.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Redeem license
	now := time.Now()
	credits := license.Balance

	// Update user balance
	if err := tx.Model(&db.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"credits":        gorm.Expr("credits + ?", credits),
		"total_redeemed": gorm.Expr("total_redeemed + ?", credits),
		"updated_at":     now,
	}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "兑换失败"})
		return
	}

	// Update license as redeemed
	if err := tx.Model(&license).Updates(map[string]interface{}{
		"status":      LicenseStatusRedeemed,
		"redeemed_by": &userID,
		"redeemed_at": &now,
		"updated_at":  now,
	}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "兑换失败"})
		return
	}

	// Get updated user balance
	var user db.User
	if err := tx.Select("id", "credits").First(&user, userID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "兑换失败"})
		return
	}

	// Record transaction
	if err := recordCreditTransaction(tx, userID, credits, CreditTxTypeRedeem, "license", claims.ID, "密钥兑换"); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "兑换失败"})
		return
	}

	// Send notification
	notification := db.UserNotification{
		UserID:    userID,
		BizKey:    fmt.Sprintf("redeem-%s", claims.ID),
		Title:     "兑换成功",
		Summary:   fmt.Sprintf("成功兑换 %d 钻石", credits),
		Content:   fmt.Sprintf("恭喜！你成功兑换了 %d 钻石！", credits),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := tx.Create(&notification).Error; err != nil {
		log.Printf("failed to create notification: %v", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "兑换失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":         "兑换成功",
		"credits":         credits,
		"current_balance": user.Credits,
	})
}

// DailyCheckin gives user daily checkin reward.
func DailyCheckin(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}

	var user db.User
	if err := db.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户信息失败"})
		return
	}

	today := time.Now().Format("2006-01-02")
	if user.LastCheckinDate != nil && user.LastCheckinDate.Format("2006-01-02") == today {
		c.JSON(http.StatusBadRequest, gin.H{"error": "今天已签到"})
		return
	}

	// Calculate streak and reward
	var streak int
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	if user.LastCheckinDate != nil && user.LastCheckinDate.Format("2006-01-02") == yesterday {
		streak = user.CheckinStreak + 1
	} else {
		streak = 1
	}
	if streak > 7 {
		streak = 7
	}

	// Reward table: day 1=500, day2=600, ..., day7=1500 (1:100 ratio)
	reward := (4 + streak) * 100
	if streak == 7 {
		reward = 1500
	}

	// Start transaction
	tx := db.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	now := time.Now()
	todayDate := time.Now()

	// Update user
	if err := tx.Model(&user).Updates(map[string]interface{}{
		"credits":           gorm.Expr("credits + ?", reward),
		"checkin_streak":    streak,
		"last_checkin_date": todayDate,
		"updated_at":        now,
	}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "签到失败"})
		return
	}

	// Get updated balance
	if err := tx.Select("id", "credits").First(&user, userID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "签到失败"})
		return
	}

	// Record transaction
	if err := recordCreditTransaction(tx, userID, reward, CreditTxTypeDailyCheckin, "checkin", "", fmt.Sprintf("每日签到 (连续%d天)", streak)); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "签到失败"})
		return
	}

	// Send notification
	notification := db.UserNotification{
		UserID:    userID,
		BizKey:    fmt.Sprintf("checkin-%s", today),
		Title:     "签到成功",
		Summary:   fmt.Sprintf("连续签到 %d 天，获得 %d 钻石", streak, reward),
		Content:   fmt.Sprintf("恭喜你连续签到 %d 天，获得 %d 钻石奖励！", streak, reward),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := tx.Create(&notification).Error; err != nil {
		log.Printf("failed to create notification: %v", err)
	}

	// Commit
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "签到失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":         "签到成功",
		"reward":          reward,
		"checkin_streak":  streak,
		"current_balance": user.Credits,
	})
}

// GetInvitationRecords returns user's invitation records.
func GetInvitationRecords(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}

	limit, offset := parseListPagination(c)

	var total int64
	if err := db.DB.Model(&db.InvitationRecord{}).Where("inviter_id = ?", userID).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取邀请记录失败"})
		return
	}

	var records []db.InvitationRecord
	if err := db.DB.Where("inviter_id = ?", userID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&records).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取邀请记录失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":  records,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// GetCreditTransactions returns user's credit transactions.
func GetCreditTransactions(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}

	limit, offset := parseListPagination(c)
	txType := strings.TrimSpace(c.Query("type"))

	query := db.DB.Model(&db.CreditTransaction{}).Where("user_id = ?", userID)
	if txType != "" {
		query = query.Where("type = ?", txType)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取流水失败"})
		return
	}

	var transactions []db.CreditTransaction
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&transactions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取流水失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":  transactions,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// BindEmail binds email to OAuth user.
func BindEmail(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}

	var req bindEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求"})
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	// Verify code
	var verification db.EmailVerification
	err := db.DB.Where("email = ? AND code = ? AND type = ? AND expires_at > ? AND used = ?",
		req.Email, req.Code, "bind", time.Now(), false).First(&verification).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "验证码无效或已过期"})
		return
	}

	// Check if email is already used by another user
	var existingUser db.User
	if err := db.DB.Where("email = ? AND id != ?", req.Email, userID).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "该邮箱已被使用"})
		return
	}

	// Update user
	tx := db.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Model(&db.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"email":          req.Email,
		"email_verified": true,
		"updated_at":     time.Now(),
	}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "绑定失败"})
		return
	}

	// Mark code as used
	tx.Model(&verification).Updates(map[string]interface{}{"used": true})

	// Commit
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "绑定失败"})
		return
	}

	// Return updated user info
	GetUserMe(c)
}

// ListUsers returns paginated user list with optional search.
func ListUsers(c *gin.Context) {
	limit, offset := parseListPagination(c)
	q := strings.TrimSpace(c.Query("q"))
	status := strings.TrimSpace(c.Query("status"))

	query := db.DB.Model(&db.User{})
	if q != "" {
		like := "%" + q + "%"
		query = query.Where("email LIKE ? OR nickname LIKE ?", like, like)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query users"})
		return
	}

	var users []db.User
	if err := query.Order("id DESC").Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query users"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": users, "total": total, "limit": limit, "offset": offset})
}

// GetUser returns detailed user info.
func GetUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	var user db.User
	if err := db.DB.First(&user, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch user"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"item": user})
}

// BanUser sets user status to banned and writes audit log.
func BanUser(c *gin.Context) {
	modifyUserStatus(c, "banned", "ban_user")
}

// UnbanUser sets user status to active and writes audit log.
func UnbanUser(c *gin.Context) {
	modifyUserStatus(c, "active", "unban_user")
}

func modifyUserStatus(c *gin.Context, newStatus string, action string) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	operatorSource := strings.TrimSpace(c.GetString("adminOperatorSource"))
	if operatorSource == "" {
		operatorSource = "admin_console"
	}
	operatorID := strings.TrimSpace(c.GetString("adminOperatorID"))
	if operatorID == "" {
		operatorID = "unknown"
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&db.User{}).Where("id = ?", id).Updates(map[string]interface{}{"status": newStatus, "updated_at": time.Now()}).Error; err != nil {
			return err
		}

		detail, _ := json.Marshal(map[string]string{"new_status": newStatus})

		// write audit log
		logRow := db.AdminAuditLog{
			AdminID:      operatorID,
			Action:       action,
			TargetUserID: &id,
			Detail:       string(detail),
			IP:           c.ClientIP(),
			CreatedAt:    time.Now(),
		}
		if err := tx.Create(&logRow).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to modify user status"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// SetRole changes a user's role (user/operator/admin).
func SetRole(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	var req setRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: " + err.Error()})
		return
	}

	operatorID := strings.TrimSpace(c.GetString("adminOperatorID"))
	if operatorID == "" {
		operatorID = "unknown"
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&db.User{}).Where("id = ?", id).Updates(map[string]interface{}{"role": req.Role, "updated_at": time.Now()}).Error; err != nil {
			return err
		}
		detail := map[string]string{"new_role": req.Role}
		detailJson, _ := json.Marshal(detail)
		// write audit
		logRow := db.AdminAuditLog{
			AdminID:      operatorID,
			Action:       "set_user_role",
			TargetUserID: &id,
			Detail:       string(detailJson),
			IP:           c.ClientIP(),
			CreatedAt:    time.Now(),
		}
		if err := tx.Create(&logRow).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to set role"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
