package middleware

import (
	"mall-miniprogram/global"
	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				c.JSON(200, gin.H{
					"code": global.CodeFail,
					"msg":  "系统异常",
				})
				c.Abort()
			}
		}()
		c.Next()
	}
}