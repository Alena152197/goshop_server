package middleware

import (
	"net/http"
	"strings"

	"goshop_server/pkg/jwt"

	"github.com/gin-gonic/gin"
)

// JWTSecretMiddleware sets jwtSecret in context for handlers.
func JWTSecretMiddleware(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("jwtSecret", secret)
		c.Next()
	}
}

// Context keys for auth.
const (
	KeyUserID = "userId"
	KeyRole   = "role"
)

// OptionalAuth parses Bearer token if present and sets userId, role in context. Does not abort.
func OptionalAuth(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" || !strings.HasPrefix(auth, prefix) {
			c.Next()
			return
		}
		tokenString := strings.TrimPrefix(auth, prefix)
		claims, err := jwt.Parse(secret, tokenString)
		if err != nil {
			c.Next()
			return
		}
		c.Set(KeyUserID, claims.UserID)
		c.Set(KeyRole, claims.Role)
		c.Next()
	}
}

const prefix = "Bearer "

// AuthRequired parses Bearer token and sets userId, role in context. Returns 401 if invalid.
func AuthRequired(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization required"})
			return
		}
		if !strings.HasPrefix(auth, prefix) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
			return
		}
		tokenString := strings.TrimPrefix(auth, prefix)
		claims, err := jwt.Parse(secret, tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}
		c.Set(KeyUserID, claims.UserID)
		c.Set(KeyRole, claims.Role)
		c.Next()
	}
}
