package router

import (
	"net/http"

	"pg002/handler"
	"pg002/middleware"
	"pg002/service"

	"github.com/gin-gonic/gin"
)

func New(userHandler *handler.UserHandler, userService *service.UserService) *gin.Engine {
	r := gin.Default()
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	api := r.Group("/api/v1")
	{
		api.POST("/register", userHandler.Register)
		api.POST("/login", userHandler.Login)
		protected := api.Group("")
		protected.Use(middleware.Auth(userService))
		{
			protected.GET("/me", userHandler.Me)
			//protected.POST("/logout", userHandler.Logout)
		}
	}
	return r
}
