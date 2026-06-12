package api

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// ErrorCode 错误码定义
const (
	ErrorCodeSuccess             = 0
	ErrorCodeInvalidRequest      = 40001
	ErrorCodeValidationError     = 40002
	ErrorCodeResourceConflict    = 40901
	ErrorCodeUnauthorized        = 40101
	ErrorCodeForbidden           = 40301
	ErrorCodeNotFound            = 40401
	ErrorCodeRateLimitExceeded   = 42901
	ErrorCodeInternalError       = 50001
	ErrorCodeDatabaseError       = 50002
	ErrorCodeExternalService     = 50003
	ErrorCodeServiceUnavailable  = 50301
	ErrorCodeGatewayTimeout      = 50401
	ErrorCodePaymentRequired     = 40201
)

// ErrorResponse 统一错误响应格式
type ErrorResponse struct {
	Code      int       `json:"code"`      // 错误码
	Message   string    `json:"message"`   // 错误信息
	Detail    string    `json:"detail"`    // 错误详情
	Timestamp time.Time `json:"timestamp"` // 时间戳
	Path      string    `json:"path"`      // 请求路径
	RequestID string    `json:"request_id"` // 请求ID
}

// AppError 自定义应用错误
type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail"`
	Err     error  `json:"-"`
}

// Error 返回错误信息
func (e *AppError) Error() string {
	if e.Detail != "" {
		return e.Message + ": " + e.Detail
	}
	return e.Message
}

// NewAppError 创建新的应用错误
func NewAppError(code int, message string, detail string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Detail:  detail,
		Err:     err,
	}
}

// NewBadRequestError 创建请求错误
func NewBadRequestError(message string, detail string) *AppError {
	return NewAppError(ErrorCodeInvalidRequest, message, detail, nil)
}

// NewUnauthorizedError 创建未授权错误
func NewUnauthorizedError(message string) *AppError {
	return NewAppError(ErrorCodeUnauthorized, message, "", nil)
}

// NewForbiddenError 创建禁止访问错误
func NewForbiddenError(message string) *AppError {
	return NewAppError(ErrorCodeForbidden, message, "", nil)
}

// NewNotFoundError 创建未找到错误
func NewNotFoundError(message string) *AppError {
	return NewAppError(ErrorCodeNotFound, message, "", nil)
}

// NewInternalError 创建内部错误
func NewInternalError(message string, err error) *AppError {
	return NewAppError(ErrorCodeInternalError, message, "", err)
}

// NewDatabaseError 创建数据库错误
func NewDatabaseError(message string, err error) *AppError {
	return NewAppError(ErrorCodeDatabaseError, message, err.Error(), err)
}

// NewValidationError 创建验证错误
func NewValidationError(message string, detail string) *AppError {
	return NewAppError(ErrorCodeValidationError, message, detail, nil)
}

// NewConflictError 创建资源冲突错误
func NewConflictError(message string, detail string) *AppError {
	return NewAppError(ErrorCodeResourceConflict, message, detail, nil)
}

// NewServiceUnavailableError 创建服务不可用错误
func NewServiceUnavailableError(message string, err error) *AppError {
	return NewAppError(ErrorCodeServiceUnavailable, message, "", err)
}

// NewGatewayTimeoutError 创建网关超时错误
func NewGatewayTimeoutError(message string, err error) *AppError {
	return NewAppError(ErrorCodeGatewayTimeout, message, "", err)
}

// NewPaymentRequiredError 创建支付要求错误
func NewPaymentRequiredError(message string, detail string) *AppError {
	return NewAppError(ErrorCodePaymentRequired, message, detail, nil)
}

// ErrorHandler 全局错误处理中间件
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[Panic] Recovered from panic: %v", r)
				handlePanicError(c, r)
			}
		}()

		c.Next()

		// 检查是否有错误
		if len(c.Errors) > 0 {
			err := c.Errors.Last()

			// 判断是否为自定义错误
			if err != nil && err.Err != nil {
				if e, ok := err.Err.(*AppError); ok {
					handleAppError(c, e)
					return
				}
			}
			// 处理未知错误
			handleUnknownError(c, err)
		}
	}
}

// handleAppError 处理应用错误
func handleAppError(c *gin.Context, err *AppError) {
	log.Printf("[Error] Code=%d, Message=%s, Detail=%s, Path=%s",
		err.Code, err.Message, err.Detail, c.Request.URL.Path)

	statusCode := http.StatusInternalServerError
	switch err.Code {
	case ErrorCodeInvalidRequest, ErrorCodeValidationError:
		statusCode = http.StatusBadRequest
	case ErrorCodeUnauthorized:
		statusCode = http.StatusUnauthorized
	case ErrorCodeForbidden:
		statusCode = http.StatusForbidden
	case ErrorCodeNotFound:
		statusCode = http.StatusNotFound
	case ErrorCodeRateLimitExceeded:
		statusCode = http.StatusTooManyRequests
	}

	response := ErrorResponse{
		Code:      err.Code,
		Message:   err.Message,
		Detail:    err.Detail,
		Timestamp: time.Now(),
		Path:      c.Request.URL.Path,
		RequestID: getRequestID(c),
	}

	c.JSON(statusCode, response)
}

// handleUnknownError 处理未知错误
func handleUnknownError(c *gin.Context, err *gin.Error) {
	log.Printf("[Error] Unknown error: %v, Path=%s", err.Err, c.Request.URL.Path)

	response := ErrorResponse{
		Code:      ErrorCodeInternalError,
		Message:   "服务器内部错误",
		Detail:    err.Error(),
		Timestamp: time.Now(),
		Path:      c.Request.URL.Path,
		RequestID: getRequestID(c),
	}

	c.JSON(http.StatusInternalServerError, response)
}

// handlePanicError 处理panic错误
func handlePanicError(c *gin.Context, r interface{}) {
	log.Printf("[Panic] Path=%s, Error=%v", c.Request.URL.Path, r)

	response := ErrorResponse{
		Code:      ErrorCodeInternalError,
		Message:   "服务器内部错误",
		Detail:    "服务端发生未预期的错误",
		Timestamp: time.Now(),
		Path:      c.Request.URL.Path,
		RequestID: getRequestID(c),
	}

	c.JSON(http.StatusInternalServerError, response)
}

// getRequestID 获取请求ID
func getRequestID(c *gin.Context) string {
	if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
		return requestID
	}
	if requestID, exists := c.Get("request_id"); exists {
		return requestID.(string)
	}
	return ""
}

// AbortWithError 中止请求并返回错误
func AbortWithError(c *gin.Context, statusCode int, code int, message string, detail string) {
	err := NewAppError(code, message, detail, nil)
	c.Error(err).SetType(gin.ErrorTypePublic)
	c.AbortWithStatus(statusCode)
}

// AbortWithBadRequest 中止请求并返回请求错误
func AbortWithBadRequest(c *gin.Context, message string, detail string) {
	AbortWithError(c, http.StatusBadRequest, ErrorCodeInvalidRequest, message, detail)
}

// AbortWithUnauthorized 中止请求并返回未授权错误
func AbortWithUnauthorized(c *gin.Context, message string) {
	AbortWithError(c, http.StatusUnauthorized, ErrorCodeUnauthorized, message, "")
}

// AbortWithForbidden 中止请求并返回禁止访问错误
func AbortWithForbidden(c *gin.Context, message string) {
	AbortWithError(c, http.StatusForbidden, ErrorCodeForbidden, message, "")
}

// AbortWithNotFound 中止请求并返回未找到错误
func AbortWithNotFound(c *gin.Context, message string) {
	AbortWithError(c, http.StatusNotFound, ErrorCodeNotFound, message, "")
}

// AbortWithInternalError 中止请求并返回内部错误
func AbortWithInternalError(c *gin.Context, message string) {
	AbortWithError(c, http.StatusInternalServerError, ErrorCodeInternalError, message, "")
}