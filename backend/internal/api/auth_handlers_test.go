package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"google-ai-proxy/internal/db"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) {
	// 设置 SQLite 数据库用于测试
	os.Setenv("DB_DRIVER", "sqlite")
	os.Setenv("DB_PATH", ":memory:")
	
	// 初始化数据库
	db.InitDB()
	
	// 运行测试
	os.Exit(m.Run())
}

func TestIsValidEmail(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		expected bool
	}{
		{"valid email", "test@example.com", true},
		{"valid email with subdomain", "user@sub.example.com", true},
		{"invalid - missing @", "test.example.com", false},
		{"invalid - empty", "", false},
		{"invalid - no domain", "test@", false},
		{"invalid - special chars", "test#@example.com", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidEmail(tt.email)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSendVerificationCode_InvalidRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	r.POST("/api/send-code", SendVerificationCode)

	tests := []struct {
		name           string
		body           string
		expectedStatus int
		expectedError  string
	}{
		{"missing email", `{"type": "register"}`, http.StatusBadRequest, "无效的请求"},
		{"missing type", `{"email": "test@example.com"}`, http.StatusBadRequest, "无效的请求"},
		{"invalid email", `{"email": "invalid", "type": "register"}`, http.StatusBadRequest, "无效的请求"},
		{"invalid type", `{"email": "test@example.com", "type": "invalid"}`, http.StatusBadRequest, "无效的请求"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/send-code", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Contains(t, response["error"], tt.expectedError)
			}
		})
	}
}

func TestRegister_InvalidRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	r.POST("/api/register", Register)

	tests := []struct {
		name           string
		body           string
		expectedStatus int
		expectedError  string
	}{
		{"missing email", `{"code": "123456", "password": "password123"}`, http.StatusBadRequest, "无效的请求"},
		{"missing code", `{"email": "test@example.com", "password": "password123"}`, http.StatusBadRequest, "无效的请求"},
		{"missing password", `{"email": "test@example.com", "code": "123456"}`, http.StatusBadRequest, "无效的请求"},
		{"invalid email", `{"email": "invalid", "code": "123456", "password": "password123"}`, http.StatusBadRequest, "无效的请求"},
		{"code wrong length", `{"email": "test@example.com", "code": "123", "password": "password123"}`, http.StatusBadRequest, "无效的请求"},
		{"password too short", `{"email": "test@example.com", "code": "123456", "password": "123"}`, http.StatusBadRequest, "无效的请求"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/register", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Contains(t, response["error"], tt.expectedError)
			}
		})
	}
}

func TestLoginWithEmail_InvalidRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	r.POST("/api/login", LoginWithEmail)

	tests := []struct {
		name           string
		body           string
		expectedStatus int
		expectedError  string
	}{
		{"missing email", `{"password": "password123"}`, http.StatusBadRequest, "无效的请求"},
		{"invalid email", `{"email": "invalid"}`, http.StatusBadRequest, "无效的请求"},
		{"neither password nor code", `{"email": "test@example.com"}`, http.StatusBadRequest, "无效的请求"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/login", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Contains(t, response["error"], tt.expectedError)
			}
		})
	}
}

func TestResetPassword_InvalidRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	r.POST("/api/reset-password", ResetPassword)

	tests := []struct {
		name           string
		body           string
		expectedStatus int
		expectedError  string
	}{
		{"missing email", `{"code": "123456", "password": "password123"}`, http.StatusBadRequest, "无效的请求"},
		{"missing code", `{"email": "test@example.com", "password": "password123"}`, http.StatusBadRequest, "无效的请求"},
		{"missing password", `{"email": "test@example.com", "code": "123456"}`, http.StatusBadRequest, "无效的请求"},
		{"invalid email", `{"email": "invalid", "code": "123456", "password": "password123"}`, http.StatusBadRequest, "无效的请求"},
		{"code wrong length", `{"email": "test@example.com", "code": "123", "password": "password123"}`, http.StatusBadRequest, "无效的请求"},
		{"password too short", `{"email": "test@example.com", "code": "123456", "password": "123"}`, http.StatusBadRequest, "无效的请求"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/reset-password", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Contains(t, response["error"], tt.expectedError)
			}
		})
	}
}

func TestAdminLogin_InvalidRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	r.POST("/api/admin/login", AdminLogin)

	tests := []struct {
		name           string
		body           string
		expectedStatus int
		expectedError  string
	}{
		{"missing email", `{"password": "password123"}`, http.StatusBadRequest, "invalid request"},
		{"missing password", `{"email": "admin@example.com"}`, http.StatusBadRequest, "invalid request"},
		{"invalid email", `{"email": "invalid", "password": "password123"}`, http.StatusBadRequest, "invalid request"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/admin/login", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Contains(t, response["error"], tt.expectedError)
			}
		})
	}
}

func TestAdminLogin_InvalidCredentials(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	r.POST("/api/admin/login", AdminLogin)

	// 测试不存在的用户
	req := httptest.NewRequest("POST", "/api/admin/login", strings.NewReader(`{"email": "nonexistent@example.com", "password": "password123"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Contains(t, response["error"], "invalid credentials")
}