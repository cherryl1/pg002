package router

import (
	"net/http"

	"pg002/handler"
	"pg002/middleware"
	"pg002/service"

	"github.com/gin-gonic/gin"
)

func New(
	userHandler *handler.UserHandler,
	userService *service.UserService,
	bookHandler *handler.BookHandler,
	categoryHandler *handler.CategoryHandler,
	billHandler *handler.BillHandler,
) *gin.Engine {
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
			protected.PATCH("/me", userHandler.UpdateNickname)
			protected.POST("/logout", userHandler.Logout)
			protected.PUT("/password", userHandler.ChangePassword)
			protected.POST("/books", bookHandler.Create)
			protected.GET("/books", bookHandler.List)
			protected.GET("/books/:id/bills", billHandler.List)
			protected.GET("/books/:id/statistics/monthly", billHandler.MonthlyStatistics)
			protected.GET("/books/:id/statistics/categories", billHandler.CategoryStatistics)
			protected.GET("/books/:id/statistics/trend", billHandler.TrendStatistics)
			protected.PATCH("/books/:id", bookHandler.Rename)
			protected.DELETE("/books/:id", bookHandler.Delete)
			protected.GET("/categories", categoryHandler.List)
			protected.POST("/categories", categoryHandler.Create)
			protected.PATCH("/categories/:id", categoryHandler.Rename)
			protected.DELETE("/categories/:id", categoryHandler.Delete)
			protected.POST("/bills", billHandler.Create)
			protected.PUT("/bills/:id", billHandler.Update)
			protected.DELETE("/bills/:id", billHandler.Delete)
		}
	}
	return r
}
