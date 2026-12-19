package router

import (
	"net/http"

	"pg002/handler"

	"github.com/gin-gonic/gin"
)

func New(users *handler.UserHandler) *gin.Engine {
	r := gin.Default()
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	api := r.Group("/api/v1")
	{
		api.POST("/register", users.Register)
		api.POST("/login", users.Login)
	}
	return r
}
