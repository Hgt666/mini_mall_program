package service

import (
	"mall-miniprogram/dao"
	"mall-miniprogram/model"
	"mall-miniprogram/utils"
	"errors"
	"mall-miniprogram/config"
	"gorm.io/gorm"
	
)

// 模拟微信code换取openid，真实项目调用微信官方接口
func WxLogin(code string) (string, uint, string, string, error) {
	openid := "mock_openid_" + code
	user, err := dao.GetUserByOpenID(openid)
	if err != nil {
		// 注册新用户
		newUser := model.User{
			OpenID: openid,
			Name:   "微信用户",
			Avatar: "",
		}
		_ = dao.CreateUser(&newUser)
		user = &newUser
	}
	token, err := utils.GenerateToken(user.ID)
	return token, user.ID, user.Name, user.Avatar, err
}


// AdminLogin 后台管理员密码登录
func AdminLogin(password string) (string, error) {
	if password != config.AdminDefaultPwd {
		return "", errors.New("密码错误")
	}
	// 统一调用DAO层获取管理员，不直接操作db
	admin, err := dao.GetAdminUser()
	if err == gorm.ErrRecordNotFound {
		return "", errors.New("管理员不存在")
	}
	if err != nil {
		return "", err
	}
	token, err := utils.GenerateToken(admin.ID)
	return token, err
}