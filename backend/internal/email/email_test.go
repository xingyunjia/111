package email

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGetEnv(t *testing.T) {
	// 测试获取存在的环境变量
	os.Setenv("TEST_EMAIL_VAR", "test_value")
	defer os.Unsetenv("TEST_EMAIL_VAR")

	result := getEnv("TEST_EMAIL_VAR", "fallback")
	assert.Equal(t, "test_value", result)

	// 测试获取不存在的环境变量
	result = getEnv("NON_EXISTENT_VAR", "fallback")
	assert.Equal(t, "fallback", result)
}

func TestGetEnvInt(t *testing.T) {
	// 测试有效的整数
	os.Setenv("TEST_INT_VAR", "42")
	defer os.Unsetenv("TEST_INT_VAR")

	result := getEnvInt("TEST_INT_VAR", 10)
	assert.Equal(t, 42, result)

	// 测试无效的整数
	os.Setenv("TEST_INT_VAR", "invalid")
	result = getEnvInt("TEST_INT_VAR", 10)
	assert.Equal(t, 10, result)

	// 测试不存在的变量
	result = getEnvInt("NON_EXISTENT_INT", 10)
	assert.Equal(t, 10, result)
}

func TestGetEnvBool(t *testing.T) {
	// 测试 true
	os.Setenv("TEST_BOOL_TRUE", "true")
	defer os.Unsetenv("TEST_BOOL_TRUE")
	result := getEnvBool("TEST_BOOL_TRUE", false)
	assert.True(t, result)

	// 测试 false
	os.Setenv("TEST_BOOL_FALSE", "false")
	defer os.Unsetenv("TEST_BOOL_FALSE")
	result = getEnvBool("TEST_BOOL_FALSE", true)
	assert.False(t, result)

	// 测试无效值
	os.Setenv("TEST_BOOL_INVALID", "invalid")
	result = getEnvBool("TEST_BOOL_INVALID", true)
	assert.True(t, result)

	// 测试不存在的变量
	result = getEnvBool("NON_EXISTENT_BOOL", true)
	assert.True(t, result)
}

func TestInitSMTPConfig(t *testing.T) {
	// 备份环境变量
	originalHost := os.Getenv("SMTP_HOST")
	originalPort := os.Getenv("SMTP_PORT")
	originalUser := os.Getenv("SMTP_USER")
	originalPassword := os.Getenv("SMTP_PASSWORD")

	// 设置测试环境变量
	os.Setenv("SMTP_HOST", "smtp.example.com")
	os.Setenv("SMTP_PORT", "587")
	os.Setenv("SMTP_USER", "test@example.com")
	os.Setenv("SMTP_PASSWORD", "test_password")
	os.Setenv("SMTP_FROM_EMAIL", "from@example.com")
	os.Setenv("SMTP_FROM_NAME", "Test Sender")
	os.Setenv("SMTP_USE_TLS", "true")
	os.Setenv("SMTP_USE_SSL", "false")
	os.Setenv("SMTP_TIMEOUT", "30")
	os.Setenv("SMTP_MAX_RETRIES", "3")
	os.Setenv("SMTP_RETRY_DELAY", "5")
	os.Setenv("SMTP_RATE_LIMIT_MIN", "1")
	os.Setenv("APP_ENV", "production")

	defer func() {
		os.Setenv("SMTP_HOST", originalHost)
		os.Setenv("SMTP_PORT", originalPort)
		os.Setenv("SMTP_USER", originalUser)
		os.Setenv("SMTP_PASSWORD", originalPassword)
		os.Unsetenv("SMTP_FROM_EMAIL")
		os.Unsetenv("SMTP_FROM_NAME")
		os.Unsetenv("SMTP_USE_TLS")
		os.Unsetenv("SMTP_USE_SSL")
		os.Unsetenv("SMTP_TIMEOUT")
		os.Unsetenv("SMTP_MAX_RETRIES")
		os.Unsetenv("SMTP_RETRY_DELAY")
		os.Unsetenv("SMTP_RATE_LIMIT_MIN")
		os.Unsetenv("APP_ENV")
	}()

	InitSMTPConfig()
	config := GetSMTPConfig()

	assert.Equal(t, "smtp.example.com", config.Host)
	assert.Equal(t, 587, config.Port)
	assert.Equal(t, "test@example.com", config.User)
	assert.Equal(t, "test_password", config.Password)
	assert.Equal(t, "from@example.com", config.FromEmail)
	assert.Equal(t, "Test Sender", config.FromName)
	assert.True(t, config.UseTLS)
	assert.False(t, config.UseSSL)
	assert.Equal(t, 30, config.Timeout)
	assert.Equal(t, 3, config.MaxRetries)
	assert.Equal(t, 5, config.RetryDelaySec)
	assert.Equal(t, 1, config.RateLimitMin)
	assert.True(t, config.IsProduction)
	assert.True(t, IsConfigured())
}

func TestIsConfigured(t *testing.T) {
	// 测试未配置
	os.Setenv("SMTP_USER", "")
	os.Setenv("SMTP_PASSWORD", "")
	InitSMTPConfig()
	assert.False(t, IsConfigured())

	// 测试已配置
	os.Setenv("SMTP_USER", "test@example.com")
	os.Setenv("SMTP_PASSWORD", "password")
	InitSMTPConfig()
	assert.True(t, IsConfigured())
}

func TestRegisterTemplate(t *testing.T) {
	InitTemplates()

	// 测试注册新模板
	err := RegisterTemplate("test_template", "Test Subject", "<html>Test Body</html>")
	assert.Nil(t, err)

	// 测试注册已存在的模板
	err = RegisterTemplate("test_template", "Duplicate", "Body")
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "已存在")
}

func TestGetTemplate(t *testing.T) {
	InitTemplates()

	// 测试获取存在的模板
	tpl, err := GetTemplate("register")
	assert.Nil(t, err)
	assert.NotNil(t, tpl)
	assert.Equal(t, "register", tpl.Name)
	assert.Contains(t, tpl.Subject, "注册验证码")

	// 测试获取不存在的模板
	tpl, err = GetTemplate("non_existent")
	assert.NotNil(t, err)
	assert.Nil(t, tpl)
}

func TestRenderTemplate(t *testing.T) {
	InitTemplates()

	subject, body, err := RenderTemplate("register", map[string]string{
		"CODE":           "123456",
		"EXPIRY_MINUTES": "10",
	})

	assert.Nil(t, err)
	assert.Contains(t, subject, "注册验证码")
	assert.Contains(t, body, "123456")
	assert.Contains(t, body, "10")
	assert.Contains(t, body, fmt.Sprintf("%d", time.Now().Year()))
}

func TestEncodeSubject(t *testing.T) {
	subject := "测试主题"
	encoded := encodeSubject(subject)
	assert.Contains(t, encoded, "=?UTF-8?B?")
}

func TestBase64Encode(t *testing.T) {
	input := "test string"
	encoded := base64Encode(input)
	assert.Equal(t, "dGVzdCBzdHJpbmc=", encoded)
}

func TestParseInt(t *testing.T) {
	result := parseInt("42", 0)
	assert.Equal(t, 42, result)

	// 测试无效输入
	result = parseInt("invalid", 10)
	assert.Equal(t, 0, result)

	// 测试空字符串
	result = parseInt("", 5)
	assert.Equal(t, 0, result)
}

func TestCheckRateLimitInMemory(t *testing.T) {
	// 重置速率限制状态
	rateLimitMu.Lock()
	emailSendCounts = make(map[string]int)
	emailLastSend = make(map[string]time.Time)
	rateLimitMu.Unlock()

	testEmail := "test@example.com"

	// 测试正常发送（未超过限制）
	err := checkRateLimitInMemory(testEmail, 1*time.Minute)
	assert.Nil(t, err)

	// 模拟多次发送（maxEmailsPerMinute - 1 次，因为第一次已经发送了）
	for i := 0; i < maxEmailsPerMinute-1; i++ {
		err = checkRateLimitInMemory(testEmail, 1*time.Minute)
		assert.Nil(t, err)
	}

	// 测试超过限制
	err = checkRateLimitInMemory(testEmail, 1*time.Minute)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "过于频繁")
}

func TestCheckRateLimitTimeout(t *testing.T) {
	// 重置速率限制状态
	rateLimitMu.Lock()
	emailSendCounts = make(map[string]int)
	emailLastSend = make(map[string]time.Time)
	rateLimitMu.Unlock()

	testEmail := "timeout@example.com"

	// 发送一次
	err := checkRateLimitInMemory(testEmail, 1*time.Second)
	assert.Nil(t, err)

	// 等待超时后再发送
	time.Sleep(1 * time.Second)

	// 超时后应该可以再次发送
	err = checkRateLimitInMemory(testEmail, 1*time.Second)
	assert.Nil(t, err)
}

func TestGenerateSecureToken(t *testing.T) {
	token := generateSecureToken()
	assert.NotEmpty(t, token)
	// Token 应该是 base64 URL 编码的 32 字节数据
	assert.Equal(t, 44, len(token)) // 32 bytes * 4/3 = 42.67, rounded up to 44
}

func TestSendEmailWithRetry_DevelopmentMode(t *testing.T) {
	// 设置为开发模式
	os.Setenv("SMTP_USER", "")
	os.Setenv("SMTP_PASSWORD", "")
	os.Setenv("APP_ENV", "dev")
	InitSMTPConfig()

	result, err := SendEmailWithRetry("test@example.com", "Test Subject", "<html>Test Body</html>")
	assert.Nil(t, err)
	assert.True(t, result.Success)
	assert.Equal(t, "test@example.com", result.Email)
	assert.Equal(t, "Test Subject", result.Subject)
}

func TestSendVerificationCode(t *testing.T) {
	// 设置为开发模式
	os.Setenv("SMTP_USER", "")
	os.Setenv("SMTP_PASSWORD", "")
	os.Setenv("APP_ENV", "dev")
	InitSMTPConfig()
	InitTemplates()

	err := SendVerificationCode("test@example.com", "123456")
	assert.Nil(t, err)
}

func TestSendLoginCode(t *testing.T) {
	os.Setenv("SMTP_USER", "")
	os.Setenv("SMTP_PASSWORD", "")
	os.Setenv("APP_ENV", "dev")
	InitSMTPConfig()
	InitTemplates()

	err := SendLoginCode("test@example.com", "654321")
	assert.Nil(t, err)
}

func TestSendResetPasswordCode(t *testing.T) {
	os.Setenv("SMTP_USER", "")
	os.Setenv("SMTP_PASSWORD", "")
	os.Setenv("APP_ENV", "dev")
	InitSMTPConfig()
	InitTemplates()

	err := SendResetPasswordCode("test@example.com", "111111")
	assert.Nil(t, err)
}

func TestSendEmail(t *testing.T) {
	os.Setenv("SMTP_USER", "")
	os.Setenv("SMTP_PASSWORD", "")
	os.Setenv("APP_ENV", "dev")
	InitSMTPConfig()

	err := SendEmail("test@example.com", "Test", "Body")
	assert.Nil(t, err)
}

func TestIsProductionMode(t *testing.T) {
	// 测试开发模式
	os.Setenv("APP_ENV", "dev")
	InitSMTPConfig()
	assert.False(t, IsProduction())

	// 测试生产模式
	os.Setenv("APP_ENV", "production")
	InitSMTPConfig()
	assert.True(t, IsProduction())
}

func TestGetAllTemplates(t *testing.T) {
	InitTemplates()
	templates := GetAllTemplates()
	assert.NotEmpty(t, templates)
	assert.GreaterOrEqual(t, len(templates), 4) // register, login, reset, verify_email
}