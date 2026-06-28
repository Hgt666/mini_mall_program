package handler

import (
	"mall-miniprogram/dto"
	"mall-miniprogram/global"
	"mall-miniprogram/service"
	"github.com/gin-gonic/gin"
)

func WxLogin(c *gin.Context) {
	var req dto.WxLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, gin.H{"code": global.CodeParam, "msg": "参数错误"})
		return
	}
	token, uid, name, avatar, err := service.WxLogin(req.Code)
	if err != nil {
		c.JSON(200, gin.H{"code": global.CodeFail, "msg": "登录失败"})
		return
	}
	c.JSON(200, gin.H{
		"code": global.CodeSuccess,
		"data": dto.LoginResp{
			Token: token,
			UID:   uid,
			Name:  name,
			Avatar: avatar,
		},
	})
}

func AdminLogin(c *gin.Context) {
	var req dto.AdminLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, gin.H{"code": global.CodeParam, "msg": "参数错误"})
		return
	}
	token, err := service.AdminLogin(req.Password)
	if err != nil {
		c.JSON(200, gin.H{"code": global.CodeFail, "msg": err.Error()})
		return
	}
	c.JSON(200, gin.H{
		"code": global.CodeSuccess,
		"data": dto.AdminLoginResp{Token: token},
	})
}