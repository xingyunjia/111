package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestNewAppError(t *testing.T) {
	err := NewAppError(ErrorCodeInvalidRequest, "请求错误", "详情", errors.New("底层错误"))

	assert.Equal(t, ErrorCodeInvalidRequest, err.Code)
	assert.Equal(t, "请求错误", err.Message)
	assert.Equal(t, "详情", err.Detail)
	assert.NotNil(t, err.Err)
}

func TestNewBadRequestError(t *testing.T) {
	err := NewBadRequestError("参数错误", "缺少name参数")

	assert.Equal(t, ErrorCodeInvalidRequest, err.Code)
	assert.Equal(t, "参数错误", err.Message)
	assert.Equal(t, "缺少name参数", err.Detail)
}

func TestNewUnauthorizedError(t *testing.T) {
	err := NewUnauthorizedError("未登录")

	assert.Equal(t, ErrorCodeUnauthorized, err.Code)
	assert.Equal(t, "未登录", err.Message)
}

func TestNewForbiddenError(t *testing.T) {
	err := NewForbiddenError("无权限")

	assert.Equal(t, ErrorCodeForbidden, err.Code)
	assert.Equal(t, "无权限", err.Message)
}

func TestNewNotFoundError(t *testing.T) {
	err := NewNotFoundError("资源不存在")

	assert.Equal(t, ErrorCodeNotFound, err.Code)
	assert.Equal(t, "资源不存在", err.Message)
}

func TestNewInternalError(t *testing.T) {
	underlyingErr := errors.New("数据库连接失败")
	err := NewInternalError("内部错误", underlyingErr)

	assert.Equal(t, ErrorCodeInternalError, err.Code)
	assert.Equal(t, "内部错误", err.Message)
	assert.Equal(t, underlyingErr, err.Err)
}

func TestNewDatabaseError(t *testing.T) {
	underlyingErr := errors.New("SQL执行失败")
	err := NewDatabaseError("数据库错误", underlyingErr)

	assert.Equal(t, ErrorCodeDatabaseError, err.Code)
	assert.Equal(t, "数据库错误", err.Message)
	assert.Equal(t, "SQL执行失败", err.Detail)
}

func TestNewValidationError(t *testing.T) {
	err := NewValidationError("验证失败", "email格式不正确")

	assert.Equal(t, ErrorCodeValidationError, err.Code)
	assert.Equal(t, "验证失败", err.Message)
	assert.Equal(t, "email格式不正确", err.Detail)
}

func TestNewConflictError(t *testing.T) {
	err := NewConflictError("资源冲突", "邮箱已被注册")

	assert.Equal(t, ErrorCodeResourceConflict, err.Code)
	assert.Equal(t, "资源冲突", err.Message)
	assert.Equal(t, "邮箱已被注册", err.Detail)
}

func TestNewServiceUnavailableError(t *testing.T) {
	underlyingErr := errors.New("服务暂时不可用")
	err := NewServiceUnavailableError("服务不可用", underlyingErr)

	assert.Equal(t, ErrorCodeServiceUnavailable, err.Code)
	assert.Equal(t, "服务不可用", err.Message)
	assert.Equal(t, underlyingErr, err.Err)
}

func TestNewPaymentRequiredError(t *testing.T) {
	err := NewPaymentRequiredError("积分不足", "当前积分: 0, 需要: 10")

	assert.Equal(t, ErrorCodePaymentRequired, err.Code)
	assert.Equal(t, "积分不足", err.Message)
	assert.Equal(t, "当前积分: 0, 需要: 10", err.Detail)
}

func TestAppErrorError(t *testing.T) {
	err := NewBadRequestError("错误", "详情")
	assert.Equal(t, "错误: 详情", err.Error())

	err2 := NewUnauthorizedError("未登录")
	assert.Equal(t, "未登录", err2.Error())
}

func TestGetRequestID(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = httptest.NewRequest("GET", "/test", nil)

	result := getRequestID(c)
	assert.Empty(t, result)

	c.Request.Header.Set("X-Request-ID", "test-request-id")
	result = getRequestID(c)
	assert.Equal(t, "test-request-id", result)

	c.Set("request_id", "context-request-id")
	result = getRequestID(c)
	assert.Equal(t, "test-request-id", result)
}

func TestAbortWithBadRequest(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = httptest.NewRequest("POST", "/api/test", nil)

	AbortWithBadRequest(c, "参数错误", "缺少name")

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAbortWithUnauthorized(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = httptest.NewRequest("GET", "/api/user/me", nil)

	AbortWithUnauthorized(c, "未登录")

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAbortWithForbidden(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = httptest.NewRequest("GET", "/api/admin", nil)

	AbortWithForbidden(c, "无权限")

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestAbortWithNotFound(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = httptest.NewRequest("GET", "/api/resource/123", nil)

	AbortWithNotFound(c, "资源不存在")

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestAbortWithInternalError(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = httptest.NewRequest("POST", "/api/generate", nil)

	AbortWithInternalError(c, "服务器错误")

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestErrorCodeConstants(t *testing.T) {
	assert.Equal(t, 0, ErrorCodeSuccess)
	assert.Equal(t, 40001, ErrorCodeInvalidRequest)
	assert.Equal(t, 40002, ErrorCodeValidationError)
	assert.Equal(t, 40901, ErrorCodeResourceConflict)
	assert.Equal(t, 40101, ErrorCodeUnauthorized)
	assert.Equal(t, 40301, ErrorCodeForbidden)
	assert.Equal(t, 40401, ErrorCodeNotFound)
	assert.Equal(t, 42901, ErrorCodeRateLimitExceeded)
	assert.Equal(t, 50001, ErrorCodeInternalError)
	assert.Equal(t, 50002, ErrorCodeDatabaseError)
	assert.Equal(t, 50003, ErrorCodeExternalService)
	assert.Equal(t, 50301, ErrorCodeServiceUnavailable)
	assert.Equal(t, 50401, ErrorCodeGatewayTimeout)
	assert.Equal(t, 40201, ErrorCodePaymentRequired)
}