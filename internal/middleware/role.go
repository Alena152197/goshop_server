package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireRole allows only given roles. Use after AuthRequired.
func RequireRole(roles ...string) gin.HandlerFunc {
	set := make(map[string]struct{})
	for _, r := range roles {
		set[r] = struct{}{}
	}
	return func(c *gin.Context) {
		role, ok := c.Get(KeyRole)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization required"})
			return
		}
		if _, allowed := set[role.(string)]; !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}
