package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		fmt.Println("请求开始")

		c.Next()

		fmt.Println("请求结束")
		fmt.Println("耗时", time.Since(start))
	}
}
