package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/shared/response"
)

func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}

	return func(c *gin.Context) {
		role, exists := c.Get("user_role")
		if !exists || !allowed[role.(string)] {
			response.Forbidden(c, "insufficient permissions")
			c.Abort()
			return
		}
		c.Next()
	}
}
