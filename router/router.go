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
	// TODO: 完成 users.Register 后，在 /api/v1 路由组中注册 POST /register。
	api := r.Group("/api/v1")
	{
		api.POST("/register", users.Register)
	}
	return r
}
