package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const userIDKey = "userID"

// Middleware memeriksa header "Authorization: Bearer <token>".
// Kalau valid, ID user disimpan di context agar bisa dibaca handler.
func Middleware(tm *TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "token tidak ada, gunakan header Authorization: Bearer <token>",
			})
			return
		}

		userID, err := tm.Parse(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "token tidak valid atau sudah kedaluwarsa",
			})
			return
		}

		c.Set(userIDKey, userID)
		c.Next()
	}
}

// UserID mengambil ID user yang sudah login dari context Gin.
func UserID(c *gin.Context) int64 {
	return c.GetInt64(userIDKey)
}
