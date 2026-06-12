package api

import (
	"log"
	"net/http"

	"google-ai-proxy/internal/email"

	"github.com/gin-gonic/gin"
)

type sendVerificationEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type verifyEmailRequest struct {
	Token string `form:"token" binding:"required"`
}

type resendVerificationRequest struct {
	Email string `json:"email" binding:"required,email"`
}

func SendVerificationEmail(c *gin.Context) {
	var req sendVerificationEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求"})
		return
	}

	baseURL := getBaseURL(c)
	verifyLink, err := email.CreateVerificationLink(req.Email, baseURL)
	if err != nil {
		log.Printf("[Email API] 创建验证链接失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建验证链接失败"})
		return
	}

	subject, body, err := email.RenderTemplate("verify_email", map[string]string{
		"VERIFY_LINK": verifyLink,
		"EXPIRY_HOURS": "24",
	})
	if err != nil {
		log.Printf("[Email API] 渲染模板失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "渲染邮件模板失败"})
		return
	}

	result, err := email.SendEmailWithRetry(req.Email, subject, body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.ErrorMessage})
		return
	}

	log.Printf("[Email API] 验证邮件发送成功: email=%s, attempts=%d", req.Email, result.Attempts)
	c.JSON(http.StatusOK, gin.H{
		"message": "验证邮件已发送",
		"attempts": result.Attempts,
	})
}

func VerifyEmail(c *gin.Context) {
	var req verifyEmailRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求"})
		return
	}

	record, err := email.GetVerificationRecord(req.Token)
	if err != nil {
		log.Printf("[Email API] 获取验证记录失败: %v", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "验证链接无效或已过期"})
		return
	}

	if record.Status == email.VerificationStatusVerified {
		c.JSON(http.StatusOK, gin.H{"message": "邮箱已验证过"})
		return
	}

	if record.Status == email.VerificationStatusExpired {
		c.JSON(http.StatusGone, gin.H{"error": "验证链接已过期"})
		return
	}

	if record.Attempts >= record.MaxAttempts {
		c.JSON(http.StatusForbidden, gin.H{"error": "验证次数已达上限"})
		return
	}

	err = email.MarkVerificationVerified(req.Token)
	if err != nil {
		log.Printf("[Email API] 标记验证失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "验证失败"})
		return
	}

	log.Printf("[Email API] 邮箱验证成功: email=%s", record.Email)
	
	handleVerificationSuccess(record.Email)
	
	c.JSON(http.StatusOK, gin.H{
		"message": "邮箱验证成功",
		"email":   record.Email,
	})
}

func ResendVerificationEmail(c *gin.Context) {
	var req resendVerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求"})
		return
	}

	err := email.DeleteVerificationRecordByEmail(req.Email)
	if err != nil {
		log.Printf("[Email API] 删除旧验证记录失败: %v", err)
	}

	baseURL := getBaseURL(c)
	verifyLink, err := email.CreateVerificationLink(req.Email, baseURL)
	if err != nil {
		log.Printf("[Email API] 创建验证链接失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建验证链接失败"})
		return
	}

	subject, body, err := email.RenderTemplate("verify_email", map[string]string{
		"VERIFY_LINK": verifyLink,
		"EXPIRY_HOURS": "24",
	})
	if err != nil {
		log.Printf("[Email API] 渲染模板失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "渲染邮件模板失败"})
		return
	}

	result, err := email.SendEmailWithRetry(req.Email, subject, body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.ErrorMessage})
		return
	}

	log.Printf("[Email API] 验证邮件重发成功: email=%s, attempts=%d", req.Email, result.Attempts)
	c.JSON(http.StatusOK, gin.H{
		"message": "验证邮件已重发",
		"attempts": result.Attempts,
	})
}

func GetEmailServiceHealth(c *gin.Context) {
	isConfigured := email.IsConfigured()
	isProduction := email.IsProduction()

	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"configured": isConfigured,
		"production": isProduction,
		"templates": len(email.GetAllTemplates()),
	})
}

func getBaseURL(c *gin.Context) string {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + c.Request.Host
}

func handleVerificationSuccess(email string) {
	
}
