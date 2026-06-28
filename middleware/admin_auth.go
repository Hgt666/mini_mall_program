package middleware

import (
	"mall-miniprogram/global"
	"mall-miniprogram/dao"
	"github.com/gin-gonic/gin"
)

func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 取出登录时存入的用户数字ID
		uidVal, ok := c.Get("uid")
		if !ok {
			c.JSON(200, gin.H{"code": global.CodeAuth, "msg": "未登录"})
			c.Abort()
			return
		}
		uid := uidVal.(uint)

		// 根据数字ID查询用户，不再传空openid
		user, err := dao.GetUserByID(uid)
		if err != nil {
			c.JSON(200, gin.H{"code": global.CodeAuth, "msg": "用户不存在"})
			c.Abort()
			return
		}
		if user.IsAdmin != 1 {
			c.JSON(200, gin.H{"code": global.CodeAuth, "msg": "无管理员权限"})
			c.Abort()
			return
		}

		// uid本来就在上下文，无需重复Set，直接放行
		c.Next()
	}
}