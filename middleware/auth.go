package middleware

import (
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
	}
}
