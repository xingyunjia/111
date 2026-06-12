package api

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"google-ai-proxy/internal/auth"
	"google-ai-proxy/internal/db"
	"google-ai-proxy/internal/email"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type adminLoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type sendCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
	Type  string `json:"type" binding:"required,oneof=register login reset bind"`
}

type registerRequest struct {
	Email      string `json:"email" binding:"required,email"`
	Code       string `json:"code" binding:"required,len=6"`
	Password   string `json:"password" binding:"required,min=6"`
	Nickname   string `json:"nickname"`
	InviteCode string `json:"invite_code"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password"`
	Code     string `json:"code"`
}

type resetPasswordRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Code     string `json:"code" binding:"required,len=6"`
	Password string `json:"password" binding:"required,min=6"`
}

// AdminLogin authenticates an admin/operator user and returns JWT token.
func AdminLogin(c *gin.Context) {
	var req adminLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: " + err.Error()})
		return
	}

	var user db.User
	if err := db.DB.Where("email = ?", strings.ToLower(strings.TrimSpace(req.Email))).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	role := strings.ToLower(strings.TrimSpace(user.Role))
	if role != "admin" && role != "operator" {
		c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}

	token, err := auth.GenerateUserToken(user.ID, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token, "expires_in": int64(7 * 24 * 3600)})
}

// SendVerificationCode sends email verification code.
func SendVerificationCode(c *gin.Context) {
	var req sendCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求"})
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if !isValidEmail(req.Email) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的邮箱地址"})
		return
	}

	// Check rate limit: 1 code per minute per email
	var recent db.EmailVerification
	if err := db.DB.Where("email = ? AND created_at > ?", req.Email, time.Now().Add(-1*time.Minute)).First(&recent).Error; err == nil {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "请稍候再试"})
		return
	}

	// Cleanup old codes for this email
	db.DB.Where("email = ?", req.Email).Delete(&db.EmailVerification{})

	code := db.GenerateVerificationCode()
	verification := db.EmailVerification{
		Email:     req.Email,
		Code:      code,
		Type:      req.Type,
		ExpiresAt: time.Now().Add(10 * time.Minute),
		CreatedAt: time.Now(),
	}

	if err := db.DB.Create(&verification).Error; err != nil {
		log.Printf("failed to create verification code: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "发送失败"})
		return
	}

	// Send email
	var err error
	switch req.Type {
	case "login":
		err = email.SendLoginCode(req.Email, code)
	case "reset":
		err = email.SendResetPasswordCode(req.Email, code)
	default:
		err = email.SendVerificationCode(req.Email, code)
	}
	if err != nil {
		log.Printf("failed to send verification email: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "邮件发送失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "验证码已发送"})
}

// Register registers a new user.
func Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求"})
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	// Verify code
	var verification db.EmailVerification
	err := db.DB.Where("email = ? AND code = ? AND type = ? AND expires_at > ? AND used = ?",
		req.Email, req.Code, "register", time.Now(), false).First(&verification).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "验证码无效或已过期"})
		return
	}

	// Mark code as used
	db.DB.Model(&verification).Updates(map[string]interface{}{"used": true})

	// Check if user already exists
	var existingUser db.User
	if err := db.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "该邮箱已注册"})
		return
	}

	// Start transaction
	tx := db.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Hash password
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "注册失败"})
		return
	}

	// Generate unique invite code
	inviteCode := db.GenerateInviteCode()
	for i := 0; i < 10; i++ {
		var count int64
		if tx.Model(&db.User{}).Where("invite_code = ?", inviteCode).Count(&count).Error == nil && count == 0 {
			break
		}
		inviteCode = db.GenerateInviteCode()
	}

	// Check and process invite code
	var inviterID *uint64
	req.InviteCode = strings.TrimSpace(req.InviteCode)
	if req.InviteCode != "" {
		var inviter db.User
		if err := tx.Where("invite_code = ?", req.InviteCode).First(&inviter).Error; err == nil {
			inviterID = &inviter.ID
		}
	}

	// Create user
	now := time.Now()

	// Use custom nickname or generate one
	userNickname := req.Nickname
	if userNickname == "" {
		userNickname = "用户" + strconv.FormatUint(uint64(time.Now().UnixNano()%10000), 10)
	}

	user := db.User{
		Email:         req.Email,
		PasswordHash:  hashedPassword,
		Nickname:      userNickname,
		Credits:       100, // Signup bonus (1 CNY = 100 diamonds)
		Status:        "active",
		EmailVerified: true,
		InviteCode:    inviteCode,
		InvitedBy:     inviterID,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := tx.Create(&user).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "注册失败"})
		return
	}

	// Record signup credit transaction (100 diamonds = 1 CNY * 100)
	if err := recordCreditTransaction(tx, user.ID, 100, CreditTxTypeRegisterGift, "signup", "", "注册奖励"); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "注册失败"})
		return
	}

	// Process invite reward if applicable
	if inviterID != nil {
		// Check if already counted
		var existingInvite db.InvitationRecord
		if tx.Where("inviter_id = ? AND invitee_email = ?", *inviterID, req.Email).First(&existingInvite).Error == gorm.ErrRecordNotFound {
			// Give inviter reward (100 diamonds = 1 CNY * 100)
			tx.Model(&db.User{}).Where("id = ?", *inviterID).UpdateColumn("credits", gorm.Expr("credits + ?", 100))
			tx.Model(&db.User{}).Where("id = ?", *inviterID).UpdateColumn("invite_count", gorm.Expr("invite_count + ?", 1))

			// Record inviter transaction
			var inviterUser db.User
			tx.Select("id", "credits").First(&inviterUser, *inviterID)
			recordCreditTransaction(tx, *inviterID, 100, CreditTxTypeInviteReward, "invite", strconv.FormatUint(user.ID, 10), "邀请奖励")

			// Create invitation record
			inviteRecord := db.InvitationRecord{
				InviterID:       *inviterID,
				InviteeID:       user.ID,
				InviteeEmail:    req.Email,
				CreditsRewarded: 100,
				CreatedAt:       now,
			}
			tx.Create(&inviteRecord)

			// Send notification to inviter
			inviterNotification := db.UserNotification{
				UserID:    *inviterID,
				BizKey:    fmt.Sprintf("invite-success-%d", user.ID),
				Title:     "邀请奖励",
				Summary:   fmt.Sprintf("你成功邀请了新用户，获得 100 钻石奖励。"),
				Content:   fmt.Sprintf("恭喜！你成功邀请了新用户，已获得 100 钻石奖励。"),
				CreatedAt: now,
				UpdatedAt: now,
			}
			tx.Create(&inviterNotification)
		}
	}

	// Send welcome notification to new user
	welcomeNotification := db.UserNotification{
		UserID:    user.ID,
		BizKey:    fmt.Sprintf("welcome-%d", user.ID),
		Title:     "欢迎来到果漾AI",
		Summary:   "恭喜你注册成功，已获得 100 钻石奖励！",
		Content:   "恭喜你注册成功！已获得 100 钻石奖励，快去体验吧！",
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := tx.Create(&welcomeNotification).Error; err != nil {
		log.Printf("failed to create welcome notification: %v", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "注册失败"})
		return
	}

	// Generate token
	token, err := auth.GenerateUserToken(user.ID, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成登录凭证失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user": gin.H{
			"id":             user.ID,
			"email":          user.Email,
			"nickname":       user.Nickname,
			"avatar":         user.Avatar,
			"credits":        user.Credits,
			"invite_code":    user.InviteCode,
			"status":         user.Status,
			"email_verified": user.EmailVerified,
		},
	})
}

// LoginWithEmail logs user in with email and password or code.
func LoginWithEmail(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求"})
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	// Check if either password or code is provided
	if req.Password == "" && req.Code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求"})
		return
	}

	var user db.User
	if err := db.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "账号或密码错误"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "登录失败"})
		}
		return
	}

	// Verify credentials
	valid := false
	if req.Password != "" {
		valid = auth.CheckPassword(req.Password, user.PasswordHash)
	} else if req.Code != "" {
		// Check verification code
		var verification db.EmailVerification
		err := db.DB.Where("email = ? AND code = ? AND type = ? AND expires_at > ? AND used = ?",
			req.Email, req.Code, "login", time.Now(), false).First(&verification).Error
		if err == nil {
			valid = true
			// Mark code as used
			db.DB.Model(&verification).Updates(map[string]interface{}{"used": true})
		}
	}

	if !valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "账号或密码错误"})
		return
	}

	if user.Status != "" && user.Status != "active" {
		c.JSON(http.StatusForbidden, gin.H{"error": "账号已被禁用"})
		return
	}

	// Update last login
	now := time.Now()
	db.DB.Model(&user).Updates(map[string]interface{}{"last_login_at": &now})

	// Generate token
	token, err := auth.GenerateUserToken(user.ID, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成登录凭证失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user": gin.H{
			"id":             user.ID,
			"email":          user.Email,
			"nickname":       user.Nickname,
			"avatar":         user.Avatar,
			"credits":        user.Credits,
			"invite_code":    user.InviteCode,
			"status":         user.Status,
			"email_verified": user.EmailVerified,
		},
	})
}

// ResetPassword resets user password.
func ResetPassword(c *gin.Context) {
	var req resetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求"})
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	// Verify code
	var verification db.EmailVerification
	err := db.DB.Where("email = ? AND code = ? AND type = ? AND expires_at > ? AND used = ?",
		req.Email, req.Code, "reset", time.Now(), false).First(&verification).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "验证码无效或已过期"})
		return
	}

	// Find user
	var user db.User
	if err := db.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "重置失败"})
		}
		return
	}

	// Hash new password
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "重置失败"})
		return
	}

	// Update password
	if err := db.DB.Model(&user).Updates(map[string]interface{}{
		"password_hash": hashedPassword,
		"updated_at":    time.Now(),
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "重置失败"})
		return
	}

	// Mark code as used
	db.DB.Model(&verification).Updates(map[string]interface{}{"used": true})

	c.JSON(http.StatusOK, gin.H{"message": "密码重置成功"})
}

// StartVerificationCleanup starts a background worker to clean up expired verification codes.
func StartVerificationCleanup() {
	go func() {
		log.Println("[VerificationCleanup] worker started")
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for {
			<-ticker.C
			result := db.DB.Where("expires_at < ?", time.Now().Add(-24*time.Hour)).Delete(&db.EmailVerification{})
			if result.Error != nil {
				log.Printf("[VerificationCleanup] failed: %v", result.Error)
			} else if result.RowsAffected > 0 {
				log.Printf("[VerificationCleanup] deleted %d expired codes", result.RowsAffected)
			}
		}
	}()
}
