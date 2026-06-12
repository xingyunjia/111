package admin

import (
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net/http"
	"os"
	"strings"

	"google-ai-proxy/internal/auth"
	"google-ai-proxy/internal/db"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware protects admin endpoints.
// Supports both static ADMIN_TOKEN (for backwards compatibility) and JWT tokens.
// JWT tokens must belong to users with admin or operator role.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		expectedStaticToken := strings.TrimSpace(os.Getenv("ADMIN_TOKEN"))

		// Try to get token from X-Admin-Token first
		token := strings.TrimSpace(c.GetHeader("X-Admin-Token"))
		var tokenSource string

		if token == "" {
			// Try Authorization header
			authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
			if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
				token = strings.TrimSpace(authHeader[7:])
				tokenSource = "Authorization: Bearer"
			}
		} else {
			tokenSource = "X-Admin-Token"
		}

		log.Printf("[AdminAuth] Request: %s %s, TokenSource: %s", c.Request.Method, c.Request.URL.Path, tokenSource)

		if token == "" {
			log.Println("[AdminAuth] Error: missing token")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing admin token"})
			c.Abort()
			return
		}

		log.Printf("[AdminAuth] Token length: %d, Dot count: %d", len(token), strings.Count(token, "."))

		// Check if token is a JWT token (has 3 parts)
		if strings.Count(token, ".") == 2 {
			log.Println("[AdminAuth] Trying JWT validation...")
			// Try JWT validation
			claims, err := auth.ValidateUserToken(token)
			if err != nil {
				log.Printf("[AdminAuth] JWT validation failed: %v", err)
			} else if claims != nil {
				log.Printf("[AdminAuth] JWT valid, UserID: %d, Email: %s", claims.UserID, claims.Email)
				// Token is valid JWT, check user role
				var user db.User
				if err := db.DB.Where("id = ?", claims.UserID).First(&user).Error; err != nil {
					log.Printf("[AdminAuth] User not found for ID %d: %v", claims.UserID, err)
				} else {
					log.Printf("[AdminAuth] User found, email: %s, role: %s", user.Email, user.Role)
					role := strings.ToLower(strings.TrimSpace(user.Role))
					if role == "admin" || role == "operator" {
						sum := sha256.Sum256([]byte(token))
						c.Set("adminOperatorSource", "jwt_token")
						c.Set("adminOperatorID", hex.EncodeToString(sum[:8]))
						c.Set("adminUserID", user.ID)
						c.Set("adminUserEmail", user.Email)
						c.Set("adminUserRole", user.Role)
						log.Printf("[AdminAuth] Success! User %s has role %s", user.Email, user.Role)
						c.Next()
						return
					} else {
						log.Printf("[AdminAuth] User %s has role %s, required admin/operator", user.Email, user.Role)
					}
				}
			}
			// JWT invalid or user not admin - fall through to static token check
			log.Println("[AdminAuth] JWT path failed, falling back to static token check")
		}

		// Fallback: static token comparison
		if expectedStaticToken != "" {
			log.Printf("[AdminAuth] Trying static token comparison...")
			if subtleConstantTimeCompare(token, expectedStaticToken) {
				sum := sha256.Sum256([]byte(token))
				c.Set("adminOperatorSource", "static_token")
				c.Set("adminOperatorID", hex.EncodeToString(sum[:8]))
				log.Println("[AdminAuth] Success! Using static token")
				c.Next()
				return
			} else {
				log.Println("[AdminAuth] Static token mismatch")
			}
		}

		log.Println("[AdminAuth] Error: invalid token (all methods failed)")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid admin token"})
		c.Abort()
		return
	}
}

// subtleConstantTimeCompare performs constant-time comparison to prevent timing attacks
func subtleConstantTimeCompare(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var result byte
	for i := 0; i < len(a); i++ {
		result |= a[i] ^ b[i]
	}
	return result == 0
}
