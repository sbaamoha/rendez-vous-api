package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/shared/jwtutil"
	"github.com/sba/rendez-vous-api/internal/shared/response"
)

func Auth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr, err := c.Cookie("access_token")
		if err != nil {
			response.Unauthorized(c, "missing access token")
			c.Abort()
			return
		}

		claims, err := jwtutil.ParseToken(tokenStr, jwtSecret)
		if err != nil {
			response.Unauthorized(c, "invalid or expired access token")
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("user_role", claims.Role)
		c.Next()
	}
}
