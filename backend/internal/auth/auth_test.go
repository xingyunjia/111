package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestHashPassword(t *testing.T) {
	password := "test_password_123"
	
	// 测试密码哈希
	hash, err := HashPassword(password)
	assert.Nil(t, err)
	assert.NotEmpty(t, hash)
	assert.True(t, len(hash) > 10)
	
	// 测试相同密码生成不同哈希（bcrypt 会添加随机盐）
	hash2, err := HashPassword(password)
	assert.Nil(t, err)
	assert.NotEqual(t, hash, hash2)
}

func TestCheckPassword(t *testing.T) {
	password := "test_password_123"
	wrongPassword := "wrong_password"
	
	// 哈希密码
	hash, err := HashPassword(password)
	assert.Nil(t, err)
	
	// 测试正确密码验证
	result := CheckPassword(password, hash)
	assert.True(t, result)
	
	// 测试错误密码验证
	result = CheckPassword(wrongPassword, hash)
	assert.False(t, result)
	
	// 测试空密码
	result = CheckPassword("", hash)
	assert.False(t, result)
	
	// 测试空哈希
	result = CheckPassword(password, "")
	assert.False(t, result)
}

func TestGenerateUserToken(t *testing.T) {
	// 设置密钥
	SecretKey = []byte("test_secret_key_1234567890")
	
	userID := uint64(123)
	email := "test@example.com"
	
	// 测试生成令牌
	token, err := GenerateUserToken(userID, email)
	assert.Nil(t, err)
	assert.NotEmpty(t, token)
	
	// 解析令牌验证内容
	claims := &UserClaims{}
	parsedToken, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return SecretKey, nil
	})
	
	assert.Nil(t, err)
	assert.True(t, parsedToken.Valid)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, email, claims.Email)
	
	// 验证过期时间（7天）
	assert.WithinDuration(t, time.Now().Add(7*24*time.Hour), claims.ExpiresAt.Time, 1*time.Minute)
}

func TestValidateUserToken(t *testing.T) {
	// 设置密钥
	SecretKey = []byte("test_secret_key_1234567890")
	
	userID := uint64(456)
	email := "validate@example.com"
	
	// 先生成令牌
	token, err := GenerateUserToken(userID, email)
	assert.Nil(t, err)
	
	// 测试验证有效令牌
	claims, err := ValidateUserToken(token)
	assert.Nil(t, err)
	assert.NotNil(t, claims)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, email, claims.Email)
	
	// 测试验证无效令牌（篡改）
	invalidToken := token + "modified"
	claims, err = ValidateUserToken(invalidToken)
	assert.NotNil(t, err)
	assert.Nil(t, claims)
	
	// 测试空令牌
	claims, err = ValidateUserToken("")
	assert.NotNil(t, err)
	assert.Nil(t, claims)
}

func TestGenerateAndValidateLicenseKey(t *testing.T) {
	// 设置密钥
	LicenseSecretKey = []byte("license_secret_key_1234567890")
	
	credits := 1000
	
	// 测试生成许可证密钥
	key, err := GenerateLicenseKey(credits)
	assert.Nil(t, err)
	assert.NotEmpty(t, key)
	
	// 测试验证许可证密钥
	claims, err := ValidateLicenseKey(key)
	assert.Nil(t, err)
	assert.NotNil(t, claims)
	assert.Equal(t, credits, claims.Credits)
	assert.NotEmpty(t, claims.ID)
	
	// 测试验证无效密钥
	claims, err = ValidateLicenseKey("invalid_key")
	assert.NotNil(t, err)
	assert.Nil(t, claims)
}

func TestUserClaimsStruct(t *testing.T) {
	claims := &UserClaims{
		UserID: 12345,
		Email:  "test@test.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	
	assert.Equal(t, uint64(12345), claims.UserID)
	assert.Equal(t, "test@test.com", claims.Email)
	assert.False(t, claims.ExpiresAt.Time.Before(time.Now()))
}

func TestLicenseClaimsStruct(t *testing.T) {
	claims := &LicenseClaims{
		ID:      "test-license-id",
		Credits: 500,
	}
	
	assert.Equal(t, "test-license-id", claims.ID)
	assert.Equal(t, 500, claims.Credits)
}