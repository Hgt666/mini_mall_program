package middleware

import (
	"mall-miniprogram/global"
	"mall-miniprogram/utils"
	"github.com/gin-gonic/gin"
	"strings"
)

func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			c.JSON(200, gin.H{"code": global.CodeAuth, "msg": "未登录"})
			c.Abort()
			return
		}
		tokenStr := auth[7:]
		claims, err := utils.ParseToken(tokenStr)
		if err != nil {
			c.JSON(200, gin.H{"code": global.CodeAuth, "msg": "token失效"})
			c.Abort()
			return
		}
		// 存入上下文
		c.Set("uid", claims.UID)
		c.Next()
	}
}