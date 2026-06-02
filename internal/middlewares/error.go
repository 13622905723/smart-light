package middlewares

import (
	"log"

	"github.com/gin-gonic/gin"
)

// 捕获恐慌并处理错误的中间件
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				c.JSON(500, "服务器繁忙,请稍后再试!")
				log.Println("服务器出错:", err)
				//终止当前上下文
				c.Abort()
				return
			}
		}()
		//继续处理请求
		c.Next()
	}
}
