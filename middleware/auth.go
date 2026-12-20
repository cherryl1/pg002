package middleware

import (
	"errors"
	"pg002/service"

	"github.com/gin-gonic/gin"
)

func Auth(userService *service.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("session")
		if token == "" || err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "请先登录"})
			return
		}
		user, err := userService.Authenticate(c.Request.Context(), token)
		if errors.Is(err, service.ErrInvalidSession) {
			c.AbortWithStatusJSON(401, gin.H{"error": "请先登录"})
			return
		}
		if err != nil {
			c.AbortWithStatusJSON(500, gin.H{"error": "服务器错误"})
			return
		}
		c.Set("user", user)
		c.Next()

	}
}
