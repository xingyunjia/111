package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"os"
	"strconv"
	"strings"

	"google-ai-proxy/internal/auth"
	"google-ai-proxy/internal/db"

	"github.com/gin-gonic/gin"
)

// UserAuthMiddleware protects user endpoints with JWT token.
func UserAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := strings.TrimSpace(c.GetHeader("Authorization"))
		if strings.HasPrefix(strings.ToLower(token), "bearer ") {
			token = strings.TrimSpace(token[7:])
		}

		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
			c.Abort()
			return
		}

		claims, err := auth.ValidateUserToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的登录凭证"})
			c.Abort()
			return
		}

		var user db.User
		if err := db.DB.Select("id", "status").First(&user, claims.UserID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "用户不存在"})
			c.Abort()
			return
		}

		if user.Status != "" && user.Status != "active" {
			c.JSON(http.StatusForbidden, gin.H{"error": "账号已被禁用"})
			c.Abort()
			return
		}

		c.Set("userID", user.ID)
		c.Set("userEmail", claims.Email)
		c.Next()
	}
}

// AuthMiddleware protects admin endpoints with a static token.
// Provide token via X-Admin-Token header (preferred) or Authorization: Bearer <token>.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// First try static ADMIN_TOKEN
		expected := strings.TrimSpace(os.Getenv("ADMIN_TOKEN"))
		token := strings.TrimSpace(c.GetHeader("X-Admin-Token"))
		if token == "" {
			authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
			if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
				token = strings.TrimSpace(authHeader[7:])
			}
		}

		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing admin token"})
			c.Abort()
			return
		}

		// If static token configured and matches, allow access as admin_console
		if expected != "" && subtle.ConstantTimeCompare([]byte(token), []byte(expected)) == 1 {
			sum := sha256.Sum256([]byte(token))
			c.Set("adminOperatorSource", "admin_console")
			c.Set("adminOperatorID", hex.EncodeToString(sum[:8]))
			c.Next()
			return
		}

		// Otherwise, try JWT user token and verify role
		claims, err := auth.ValidateUserToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		// fetch user and check role
		var user db.User
		if err := db.DB.Select("id", "role").First(&user, claims.UserID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
			c.Abort()
			return
		}
		role := strings.ToLower(strings.TrimSpace(user.Role))
		if role != "admin" && role != "operator" {
			c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			c.Abort()
			return
		}

		c.Set("adminOperatorSource", "user_jwt")
		c.Set("adminOperatorID", strconv.FormatUint(user.ID, 10))
		c.Next()
	}
}
