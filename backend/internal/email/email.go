package email

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
)

var ctx = context.Background()

type SMTPConfig struct {
	Host           string
	Port           int
	SSLPort        int
	User           string
	Password       string
	FromEmail      string
	FromName       string
	UseTLS         bool
	UseSSL         bool
	Timeout        int
	MaxRetries     int
	RetryDelaySec  int
	RateLimitMin   int
	IsProduction   bool
}

var smtpConfig SMTPConfig

var (
	smtpHost     string
	smtpPort     string
	smtpUser     string
	smtpPassword string
	fromEmail    string
	fromName     string
	useTLS       bool
	sslPort      string
	isProduction bool
)

// 速率限制相关常量
const (
	rateLimitPrefix    = "email:rate_limit:"
	maxEmailsPerMinute = 5
)

type VerificationCode struct {
	Email     string
	Code      string
	CreatedAt time.Time
}

type EmailTemplate struct {
	Name        string
	Subject     string
	Body        string
	Description string
}

var (
	templates   = make(map[string]*EmailTemplate)
	templatesMu sync.RWMutex
)

var redisClient *redis.Client

func InitRedis(addr, password string, db int) {
	redisClient = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
}

func InitSMTPConfig() {
	smtpConfig = SMTPConfig{
		Host:           getEnv("SMTP_HOST", "smtp.qq.com"),
		Port:           getEnvInt("SMTP_PORT", 587),
		SSLPort:        getEnvInt("SMTP_SSL_PORT", 465),
		User:           os.Getenv("SMTP_USER"),
		Password:       os.Getenv("SMTP_PASSWORD"),
		FromEmail:      getEnv("SMTP_FROM_EMAIL", os.Getenv("SMTP_USER")),
		FromName:       getEnv("SMTP_FROM_NAME", "果漾 AI"),
		UseTLS:         getEnvBool("SMTP_USE_TLS", true),
		UseSSL:         getEnvBool("SMTP_USE_SSL", false),
		Timeout:        getEnvInt("SMTP_TIMEOUT", 30),
		MaxRetries:     getEnvInt("SMTP_MAX_RETRIES", 3),
		RetryDelaySec:  getEnvInt("SMTP_RETRY_DELAY", 5),
		RateLimitMin:   getEnvInt("SMTP_RATE_LIMIT_MIN", 1),
		IsProduction:   getEnv("APP_ENV", "dev") == "production",
	}

	if smtpConfig.User != "" && smtpConfig.Password != "" {
		log.Printf("[Email Service] SMTP配置完成: %s:%d (TLS:%v, SSL:%v, 生产模式:%v)",
			smtpConfig.Host, smtpConfig.Port, smtpConfig.UseTLS, smtpConfig.UseSSL, smtpConfig.IsProduction)
	} else if smtpConfig.IsProduction {
		log.Printf("[Email Service] [警告] 生产模式下SMTP未配置! 将无法发送邮件")
	} else {
		log.Printf("[Email Service] 开发模式: SMTP未配置，邮件将输出到控制台")
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if value := os.Getenv(key); value != "" {
		if b, err := strconv.ParseBool(value); err == nil {
			return b
		}
	}
	return fallback
}

func GetSMTPConfig() SMTPConfig {
	return smtpConfig
}

func IsConfigured() bool {
	return smtpConfig.User != "" && smtpConfig.Password != ""
}

func IsProduction() bool {
	return smtpConfig.IsProduction
}

func InitEmail() {
	InitSMTPConfig()
	InitTemplates()

	config := GetSMTPConfig()
	smtpHost = config.Host
	smtpPort = fmt.Sprintf("%d", config.Port)
	sslPort = fmt.Sprintf("%d", config.SSLPort)
	smtpUser = config.User
	smtpPassword = config.Password
	fromEmail = config.FromEmail
	fromName = config.FromName
	useTLS = config.UseTLS
	isProduction = config.IsProduction

	if smtpUser != "" && smtpPassword != "" {
		log.Printf("[Email Service] 邮件服务已配置: %s:%s (TLS: %v, 环境: %s)", smtpHost, smtpPort, useTLS, func() string {
			if isProduction {
				return "production"
			}
			return "development"
		}())
	} else if isProduction {
		log.Printf("[Email Service] [警告] 生产模式下SMTP服务未配置! 将无法发送邮件")
	} else {
		log.Printf("[Email Service] 开发模式: SMTP未配置，邮件将输出到控制台")
	}
}

func InitTemplates() {
	defaultTemplates := []*EmailTemplate{
		{
			Name:        "verify_email",
			Subject:     "果漾 AI - 邮箱验证",
			Description: "用户注册时发送的邮箱验证邮件",
			Body: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="UTF-8"><title>果漾 AI - 邮箱验证</title></head>
<body style="font-family: 'PingFang SC', 'Microsoft YaHei', Arial, sans-serif; max-width: 600px; margin: 0 auto; background: #f5f5f5;">
    <div style="background: linear-gradient(135deg, #f59e0b 0%, #d97706 100%); padding: 30px; text-align: center; border-radius: 12px 12px 0 0;">
        <h1 style="color: white; margin: 0; font-size: 24px;">🎨 果漾 AI</h1>
        <p style="color: rgba(255,255,255,0.9); margin: 8px 0 0;">AI 创作平台</p>
    </div>
    <div style="padding: 30px; background: white; border-radius: 0 0 12px 12px; box-shadow: 0 4px 20px rgba(0,0,0,0.1);">
        <h2 style="color: #333; font-size: 18px; margin: 0 0 16px;">邮箱验证</h2>
        <p style="color: #666; margin: 12px 0;">感谢您注册果漾 AI！请点击下方链接验证您的邮箱地址：</p>
        <div style="margin: 24px 0; text-align: center;">
            <a href="{{VERIFY_LINK}}" style="display: inline-block; background: linear-gradient(135deg, #f59e0b 0%, #d97706 100%); color: white; padding: 14px 32px; border-radius: 8px; text-decoration: none; font-weight: 500; font-size: 16px;">验证邮箱</a>
        </div>
        <p style="color: #999; font-size: 14px; margin: 12px 0;">或复制以下链接到浏览器打开：</p>
        <p style="color: #666; font-size: 14px; word-break: break-all; padding: 12px; background: #f8fafc; border-radius: 6px;">{{VERIFY_LINK}}</p>
        <p style="color: #999; font-size: 14px; margin: 12px 0;">此链接有效期为 {{EXPIRY_HOURS}} 小时，请尽快完成验证。</p>
        <p style="color: #ef4444; font-size: 14px; margin: 12px 0;">⚠️ 如果这不是您的操作，请忽略此邮件。</p>
        <div style="margin-top: 24px; padding-top: 20px; border-top: 1px solid #eee;">
            <p style="color: #bbb; font-size: 12px;">如有问题，请联系我们的客服团队</p>
        </div>
    </div>
    <div style="text-align: center; margin-top: 20px;">
        <p style="color: #ccc; font-size: 12px;">© {{YEAR}} 果漾 AI. All rights reserved.</p>
    </div>
</body></html>`,
		},
		{
			Name:        "register",
			Subject:     "果漾 AI - 注册验证码",
			Description: "用户注册时发送的验证码邮件",
			Body: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="UTF-8"><title>果漾 AI - 注册验证</title></head>
<body style="font-family: 'PingFang SC', 'Microsoft YaHei', Arial, sans-serif; max-width: 600px; margin: 0 auto; background: #f5f5f5;">
    <div style="background: linear-gradient(135deg, #f59e0b 0%, #d97706 100%); padding: 30px; text-align: center; border-radius: 12px 12px 0 0;">
        <h1 style="color: white; margin: 0; font-size: 24px;">🎨 果漾 AI</h1>
        <p style="color: rgba(255,255,255,0.9); margin: 8px 0 0;">AI 创作平台</p>
    </div>
    <div style="padding: 30px; background: white; border-radius: 0 0 12px 12px; box-shadow: 0 4px 20px rgba(0,0,0,0.1);">
        <h2 style="color: #333; font-size: 18px; margin: 0 0 16px;">注册验证码</h2>
        <p style="color: #666; margin: 12px 0;">您正在注册果漾 AI 账号，验证码如下：</p>
        <div style="background: linear-gradient(135deg, #fffbeb 0%, #fef3c7 100%); padding: 24px; text-align: center; border-radius: 10px; margin: 20px 0; border: 1px solid #fed7aa;">
            <span style="font-size: 36px; font-weight: 700; color: #d97706; letter-spacing: 10px;">{{CODE}}</span>
        </div>
        <p style="color: #999; font-size: 14px; margin: 12px 0;">验证码有效期为 {{EXPIRY_MINUTES}} 分钟，请尽快使用。</p>
        <p style="color: #ef4444; font-size: 14px; margin: 12px 0;">⚠️ 如果这不是您的操作，请立即检查账号安全。</p>
        <div style="margin-top: 24px; padding-top: 20px; border-top: 1px solid #eee;">
            <p style="color: #bbb; font-size: 12px;">如有问题，请联系我们的客服团队</p>
        </div>
    </div>
    <div style="text-align: center; margin-top: 20px;">
        <p style="color: #ccc; font-size: 12px;">© {{YEAR}} 果漾 AI. All rights reserved.</p>
    </div>
</body></html>`,
		},
		{
			Name:        "login",
			Subject:     "果漾 AI - 登录验证码",
			Description: "用户登录时发送的验证码邮件",
			Body: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="UTF-8"><title>果漾 AI - 登录验证</title></head>
<body style="font-family: 'PingFang SC', 'Microsoft YaHei', Arial, sans-serif; max-width: 600px; margin: 0 auto; background: #f5f5f5;">
    <div style="background: linear-gradient(135deg, #3b82f6 0%, #2563eb 100%); padding: 30px; text-align: center; border-radius: 12px 12px 0 0;">
        <h1 style="color: white; margin: 0; font-size: 24px;">🎨 果漾 AI</h1>
        <p style="color: rgba(255,255,255,0.9); margin: 8px 0 0;">AI 创作平台</p>
    </div>
    <div style="padding: 30px; background: white; border-radius: 0 0 12px 12px; box-shadow: 0 4px 20px rgba(0,0,0,0.1);">
        <h2 style="color: #333; font-size: 18px; margin: 0 0 16px;">登录验证码</h2>
        <p style="color: #666; margin: 12px 0;">您正在登录果漾 AI 账号，验证码如下：</p>
        <div style="background: linear-gradient(135deg, #eff6ff 0%, #dbeafe 100%); padding: 24px; text-align: center; border-radius: 10px; margin: 20px 0; border: 1px solid #bfdbfe;">
            <span style="font-size: 36px; font-weight: 700; color: #2563eb; letter-spacing: 10px;">{{CODE}}</span>
        </div>
        <p style="color: #999; font-size: 14px; margin: 12px 0;">验证码有效期为 {{EXPIRY_MINUTES}} 分钟，请尽快使用。</p>
        <p style="color: #ef4444; font-size: 14px; margin: 12px 0;">⚠️ 如果这不是您的操作，请立即检查账号安全并修改密码。</p>
        <div style="margin-top: 24px; padding-top: 20px; border-top: 1px solid #eee;">
            <p style="color: #bbb; font-size: 12px;">如有问题，请联系我们的客服团队</p>
        </div>
    </div>
    <div style="text-align: center; margin-top: 20px;">
        <p style="color: #ccc; font-size: 12px;">© {{YEAR}} 果漾 AI. All rights reserved.</p>
    </div>
</body></html>`,
		},
		{
			Name:        "reset",
			Subject:     "果漾 AI - 重置密码验证码",
			Description: "用户重置密码时发送的验证码邮件",
			Body: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="UTF-8"><title>果漾 AI - 重置密码</title></head>
<body style="font-family: 'PingFang SC', 'Microsoft YaHei', Arial, sans-serif; max-width: 600px; margin: 0 auto; background: #f5f5f5;">
    <div style="background: linear-gradient(135deg, #ef4444 0%, #dc2626 100%); padding: 30px; text-align: center; border-radius: 12px 12px 0 0;">
        <h1 style="color: white; margin: 0; font-size: 24px;">🎨 果漾 AI</h1>
        <p style="color: rgba(255,255,255,0.9); margin: 8px 0 0;">AI 创作平台</p>
    </div>
    <div style="padding: 30px; background: white; border-radius: 0 0 12px 12px; box-shadow: 0 4px 20px rgba(0,0,0,0.1);">
        <h2 style="color: #333; font-size: 18px; margin: 0 0 16px;">重置密码</h2>
        <p style="color: #666; margin: 12px 0;">您正在重置果漾 AI 账号密码，验证码如下：</p>
        <div style="background: linear-gradient(135deg, #fef2f2 0%, #fee2e2 100%); padding: 24px; text-align: center; border-radius: 10px; margin: 20px 0; border: 1px solid #fecaca;">
            <span style="font-size: 36px; font-weight: 700; color: #dc2626; letter-spacing: 10px;">{{CODE}}</span>
        </div>
        <p style="color: #999; font-size: 14px; margin: 12px 0;">验证码有效期为 {{EXPIRY_MINUTES}} 分钟，请尽快使用。</p>
        <p style="color: #ef4444; font-size: 14px; margin: 12px 0;">⚠️ 如果这不是您的操作，请立即检查账号安全。</p>
        <div style="margin-top: 24px; padding-top: 20px; border-top: 1px solid #eee;">
            <p style="color: #bbb; font-size: 12px;">如有问题，请联系我们的客服团队</p>
        </div>
    </div>
    <div style="text-align: center; margin-top: 20px;">
        <p style="color: #ccc; font-size: 12px;">© {{YEAR}} 果漾 AI. All rights reserved.</p>
    </div>
</body></html>`,
		},
	}

	templatesMu.Lock()
	defer templatesMu.Unlock()

	for _, tpl := range defaultTemplates {
		templates[tpl.Name] = tpl
	}

	log.Printf("[Email Service] 已加载 %d 个邮件模板", len(templates))
}

func RegisterTemplate(name, subject, body string) error {
	templatesMu.Lock()
	defer templatesMu.Unlock()

	if _, exists := templates[name]; exists {
		return fmt.Errorf("模板 %s 已存在", name)
	}

	templates[name] = &EmailTemplate{
		Name:        name,
		Subject:     subject,
		Description: "自定义模板",
		Body:        body,
	}

	log.Printf("[Email Service] 已注册自定义模板: %s", name)
	return nil
}

func GetTemplate(name string) (*EmailTemplate, error) {
	templatesMu.RLock()
	defer templatesMu.RUnlock()

	tpl, exists := templates[name]
	if !exists {
		return nil, fmt.Errorf("模板 %s 不存在", name)
	}
	return tpl, nil
}

func GetAllTemplates() []*EmailTemplate {
	templatesMu.RLock()
	defer templatesMu.RUnlock()

	result := make([]*EmailTemplate, 0, len(templates))
	for _, tpl := range templates {
		result = append(result, tpl)
	}
	return result
}

func RenderTemplate(templateName string, variables map[string]string) (string, string, error) {
	tpl, err := GetTemplate(templateName)
	if err != nil {
		return "", "", err
	}

	body := tpl.Body
	for key, value := range variables {
		body = strings.ReplaceAll(body, "{{"+key+"}}", value)
	}

	body = strings.ReplaceAll(body, "{{YEAR}}", fmt.Sprintf("%d", time.Now().Year()))

	return tpl.Subject, body, nil
}

type SendResult struct {
	Success      bool
	ErrorMessage string
	Attempts     int
	Email        string
	Subject      string
	SentAt       time.Time
}

func SendEmailWithRetry(to, subject, body string) (*SendResult, error) {
	result := &SendResult{
		Success: false,
		Email:   to,
		Subject: subject,
		SentAt:  time.Now(),
	}

	if !IsConfigured() {
		if IsProduction() {
			err := fmt.Errorf("SMTP服务未配置")
			result.ErrorMessage = err.Error()
			log.Printf("[Email Service] [错误] %v", err)
			return result, err
		}
		log.Printf("[Email Service] 开发模式: 邮件 [%s] 发送到 [%s]\n%s", subject, to, body)
		result.Success = true
		return result, nil
	}

	if err := CheckRateLimitWithConfig(to); err != nil {
		result.ErrorMessage = err.Error()
		log.Printf("[Email Service] 速率限制: %s <- %s", to, err.Error())
		return result, err
	}

	config := GetSMTPConfig()
	var err error

	for attempt := 1; attempt <= config.MaxRetries; attempt++ {
		result.Attempts = attempt

		err = sendEmailSMTP(to, subject, body)
		if err == nil {
			result.Success = true
			log.Printf("[Email Service] 邮件发送成功: attempt=%d, to=%s, subject=%s", attempt, to, subject)
			return result, nil
		}

		log.Printf("[Email Service] 邮件发送失败 (attempt %d/%d): %s <- %v",
			attempt, config.MaxRetries, to, err)

		if attempt < config.MaxRetries {
			delay := time.Duration(config.RetryDelaySec * (1 << (attempt - 1))) * time.Second
			log.Printf("[Email Service] 等待 %v 后重试...", delay)
			time.Sleep(delay)
		}
	}

	result.ErrorMessage = err.Error()
	log.Printf("[Email Service] 邮件发送最终失败: %s <- %v", to, err)
	return result, err
}

func sendEmailSMTP(to, subject, body string) error {
	config := GetSMTPConfig()

	from := fmt.Sprintf("%s <%s>", config.FromName, config.FromEmail)
	toAddresses := strings.Split(to, ",")

	headers := make(map[string]string)
	headers["From"] = from
	headers["To"] = to
	headers["Subject"] = encodeSubject(subject)
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/html; charset=UTF-8"

	var message strings.Builder
	for k, v := range headers {
		message.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}
	message.WriteString("\r\n")
	message.WriteString(body)

	auth := smtp.PlainAuth("", config.User, config.Password, config.Host)

	if config.UseSSL {
		return sendEmailSSL(toAddresses, config, auth, message.String())
	}

	return sendEmailTLS(toAddresses, config, auth, message.String())
}

func sendEmailTLS(to []string, config SMTPConfig, auth smtp.Auth, message string) error {
	client, err := smtp.Dial(fmt.Sprintf("%s:%d", config.Host, config.Port))
	if err != nil {
		return fmt.Errorf("连接失败: %w", err)
	}
	defer client.Close()

	if config.UseTLS {
		if err := client.StartTLS(&tls.Config{ServerName: config.Host}); err != nil {
			return fmt.Errorf("TLS握手失败: %w", err)
		}
	}

	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("认证失败: %w", err)
	}

	if err := client.Mail(config.FromEmail); err != nil {
		return fmt.Errorf("设置发件人失败: %w", err)
	}

	for _, addr := range to {
		if err := client.Rcpt(strings.TrimSpace(addr)); err != nil {
			return fmt.Errorf("设置收件人失败 %s: %w", addr, err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("数据传输失败: %w", err)
	}
	defer w.Close()

	_, err = w.Write([]byte(message))
	if err != nil {
		return fmt.Errorf("写入邮件内容失败: %w", err)
	}

	return nil
}

func sendEmailSSL(to []string, config SMTPConfig, auth smtp.Auth, message string) error {
	tlsConfig := &tls.Config{
		ServerName: config.Host,
	}

	conn, err := tls.Dial("tcp", fmt.Sprintf("%s:%d", config.Host, config.SSLPort), tlsConfig)
	if err != nil {
		return fmt.Errorf("SSL连接失败: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, config.Host)
	if err != nil {
		return fmt.Errorf("创建SMTP客户端失败: %w", err)
	}
	defer client.Close()

	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("认证失败: %w", err)
	}

	if err := client.Mail(config.FromEmail); err != nil {
		return fmt.Errorf("设置发件人失败: %w", err)
	}

	for _, addr := range to {
		if err := client.Rcpt(strings.TrimSpace(addr)); err != nil {
			return fmt.Errorf("设置收件人失败 %s: %w", addr, err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("数据传输失败: %w", err)
	}
	defer w.Close()

	_, err = w.Write([]byte(message))
	if err != nil {
		return fmt.Errorf("写入邮件内容失败: %w", err)
	}

	return nil
}

func CheckRateLimitWithConfig(email string) error {
	config := GetSMTPConfig()
	timeWindow := time.Duration(config.RateLimitMin) * time.Minute

	return checkRateLimitWithRedis(email, timeWindow)
}

func checkRateLimitWithRedis(email string, timeWindow time.Duration) error {
	key := rateLimitPrefix + email

	if redisClient != nil {
		return checkRateLimitWithRedisClient(email, key, timeWindow)
	}

	return checkRateLimitInMemory(email, timeWindow)
}

func checkRateLimitWithRedisClient(email, key string, timeWindow time.Duration) error {
	now := time.Now().Unix()
	
	pipe := redisClient.Pipeline()
	pipe.ZRemRangeByScore(ctx, key, "-inf", fmt.Sprintf("%d", now-int64(timeWindow.Seconds())))
	pipe.ZCard(ctx, key)
	pipe.ZAdd(ctx, key, &redis.Z{Score: float64(now), Member: email + ":" + fmt.Sprintf("%d", now)})
	pipe.Expire(ctx, key, timeWindow)
	
	cmders, err := pipe.Exec(ctx)
	if err != nil {
		log.Printf("[Email Service] [警告] Redis速率限制失败，降级到内存实现: %v", err)
		return checkRateLimitInMemory(email, timeWindow)
	}
	
	countCmd := cmders[1].(*redis.IntCmd)
	count, err := countCmd.Result()
	if err != nil {
		log.Printf("[Email Service] [警告] Redis获取计数失败: %v", err)
		return checkRateLimitInMemory(email, timeWindow)
	}

	if count >= maxEmailsPerMinute {
		return fmt.Errorf("邮件发送过于频繁，请%d秒后再试", int(timeWindow.Seconds()))
	}

	return nil
}

var (
	rateLimitMu        sync.Mutex
	emailSendCounts    = make(map[string]int)
	emailLastSend      = make(map[string]time.Time)
)

func checkRateLimitInMemory(email string, timeWindow time.Duration) error {
	rateLimitMu.Lock()
	defer rateLimitMu.Unlock()

	now := time.Now()
	lastSend, exists := emailLastSend[email]

	if exists && now.Sub(lastSend) < timeWindow {
		if emailSendCounts[email] >= maxEmailsPerMinute {
			return fmt.Errorf("邮件发送过于频繁，请%d秒后再试", int(timeWindow.Seconds()))
		}
	} else {
		emailSendCounts[email] = 0
		emailLastSend[email] = now
	}

	emailSendCounts[email]++
	return nil
}

func SendVerificationCode(email, code string) error {
	subject, body, err := RenderTemplate("register", map[string]string{
		"CODE":           code,
		"EXPIRY_MINUTES": "10",
	})
	if err != nil {
		return err
	}

	result, err := SendEmailWithRetry(email, subject, body)
	if err != nil {
		return errors.New(result.ErrorMessage)
	}
	return nil
}

func SendResetPasswordCode(email, code string) error {
	subject, body, err := RenderTemplate("reset", map[string]string{
		"CODE":           code,
		"EXPIRY_MINUTES": "10",
	})
	if err != nil {
		return err
	}

	result, err := SendEmailWithRetry(email, subject, body)
	if err != nil {
		return errors.New(result.ErrorMessage)
	}
	return nil
}

func SendLoginCode(email, code string) error {
	subject, body, err := RenderTemplate("login", map[string]string{
		"CODE":           code,
		"EXPIRY_MINUTES": "10",
	})
	if err != nil {
		return err
	}

	result, err := SendEmailWithRetry(email, subject, body)
	if err != nil {
		return errors.New(result.ErrorMessage)
	}
	return nil
}

func SendEmail(to, subject, body string) error {
	result, err := SendEmailWithRetry(to, subject, body)
	if err != nil {
		return errors.New(result.ErrorMessage)
	}
	return nil
}

func IsProductionMode() bool {
	return isProduction
}

func encodeSubject(subject string) string {
	return fmt.Sprintf("=?UTF-8?B?%s?=", base64Encode(subject))
}

func base64Encode(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

func CheckRateLimit(email string) error {
	return checkRateLimitWithRedis(email, 1*time.Minute)
}

type VerificationStatus string

const (
	VerificationStatusPending  VerificationStatus = "pending"
	VerificationStatusVerified VerificationStatus = "verified"
	VerificationStatusFailed   VerificationStatus = "failed"
	VerificationStatusExpired  VerificationStatus = "expired"
)

type VerificationRecord struct {
	Token       string
	Email       string
	Status      VerificationStatus
	CreatedAt   time.Time
	ExpiresAt   time.Time
	Attempts    int
	MaxAttempts int
}

const (
	verificationPrefix        = "email:verify:"
	tokenExpiryHours          = 24
	maxVerificationAttempts   = 5
)

func GenerateVerificationToken(email string) (string, error) {
	token := generateSecureToken()

	record := VerificationRecord{
		Token:       token,
		Email:       email,
		Status:      VerificationStatusPending,
		CreatedAt:   time.Now(),
		ExpiresAt:   time.Now().Add(tokenExpiryHours * time.Hour),
		Attempts:    0,
		MaxAttempts: maxVerificationAttempts,
	}

	err := saveVerificationRecord(record)
	if err != nil {
		return "", err
	}

	log.Printf("[Verification] 生成验证链接: email=%s, token=%s, expires=%v", email, token, record.ExpiresAt)
	return token, nil
}

func generateSecureToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

func saveVerificationRecord(record VerificationRecord) error {
	if redisClient == nil {
		return fmt.Errorf("Redis客户端未初始化")
	}

	key := verificationPrefix + record.Token
	data := map[string]interface{}{
		"email":        record.Email,
		"status":       string(record.Status),
		"created_at":   record.CreatedAt.Unix(),
		"expires_at":   record.ExpiresAt.Unix(),
		"attempts":     record.Attempts,
		"max_attempts": record.MaxAttempts,
	}

	err := redisClient.HSet(ctx, key, data).Err()
	if err != nil {
		return err
	}

	redisClient.ExpireAt(ctx, key, record.ExpiresAt)
	return nil
}

func GetVerificationRecord(token string) (*VerificationRecord, error) {
	if redisClient == nil {
		return nil, fmt.Errorf("Redis客户端未初始化")
	}

	key := verificationPrefix + token
	data, err := redisClient.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return nil, fmt.Errorf("验证记录不存在")
	}

	record := &VerificationRecord{
		Token:       token,
		Email:       data["email"],
		Status:      VerificationStatus(data["status"]),
		Attempts:    parseInt(data["attempts"], 0),
		MaxAttempts: parseInt(data["max_attempts"], maxVerificationAttempts),
	}

	if val, ok := data["created_at"]; ok {
		record.CreatedAt = time.Unix(int64(parseInt(val, 0)), 0)
	}
	if val, ok := data["expires_at"]; ok {
		record.ExpiresAt = time.Unix(int64(parseInt(val, 0)), 0)
	}

	return record, nil
}

func MarkVerificationVerified(token string) error {
	if redisClient == nil {
		return fmt.Errorf("Redis客户端未初始化")
	}

	key := verificationPrefix + token
	record, err := GetVerificationRecord(token)
	if err != nil {
		return err
	}

	if record.Status == VerificationStatusVerified {
		return fmt.Errorf("已验证过")
	}

	if record.Status == VerificationStatusExpired {
		return fmt.Errorf("验证链接已过期")
	}

	if record.Attempts >= record.MaxAttempts {
		return fmt.Errorf("验证次数已达上限")
	}

	err = redisClient.HSet(ctx, key, "status", string(VerificationStatusVerified)).Err()
	if err != nil {
		return err
	}

	log.Printf("[Verification] 验证成功: email=%s, token=%s", record.Email, token)
	return nil
}

func IncrementVerificationAttempt(token string) error {
	if redisClient == nil {
		return fmt.Errorf("Redis客户端未初始化")
	}

	key := verificationPrefix + token
	return redisClient.HIncrBy(ctx, key, "attempts", 1).Err()
}

func MarkVerificationFailed(token string) error {
	if redisClient == nil {
		return fmt.Errorf("Redis客户端未初始化")
	}

	key := verificationPrefix + token
	err := redisClient.HSet(ctx, key, "status", string(VerificationStatusFailed)).Err()
	if err != nil {
		return err
	}

	log.Printf("[Verification] 验证失败: token=%s", token)
	return nil
}

func DeleteVerificationRecord(token string) error {
	if redisClient == nil {
		return fmt.Errorf("Redis客户端未初始化")
	}

	key := verificationPrefix + token
	return redisClient.Del(ctx, key).Err()
}

func DeleteVerificationRecordByEmail(email string) error {
	if redisClient == nil {
		return fmt.Errorf("Redis客户端未初始化")
	}

	iter := redisClient.Scan(ctx, 0, verificationPrefix+"*", 0).Iterator()
	for iter.Next(ctx) {
		key := iter.Val()
		recordEmail, err := redisClient.HGet(ctx, key, "email").Result()
		if err != nil {
			continue
		}
		if recordEmail == email {
			redisClient.Del(ctx, key)
		}
	}
	return iter.Err()
}

func CreateVerificationLink(email, baseURL string) (string, error) {
	token, err := GenerateVerificationToken(email)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/api/email/verify?token=%s", baseURL, token), nil
}

func parseInt(s string, fallback int) int {
	var i int
	fmt.Sscanf(s, "%d", &i)
	return i
}