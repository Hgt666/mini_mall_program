package dao

import (
	"mall-miniprogram/db"
	"mall-miniprogram/model"
)

// GetUserByOpenID 根据openid查询用户
func GetUserByOpenID(openid string) (*model.User, error) {
	var u model.User
	err := db.DB.Where("open_id = ?", openid).First(&u).Error
	return &u, err
}

// GetUserByID 根据自增ID查询用户
func GetUserByID(uid uint) (*model.User, error) {
	var u model.User
	err := db.DB.First(&u, uid).Error
	return &u, err
}

// CreateUser 创建普通用户
func CreateUser(u *model.User) error {
	return db.DB.Create(u).Error
}

// InitDefaultAdmin 初始化默认管理员，仅首次运行创建
func InitDefaultAdmin() error {
	adminOpenID := "admin_system_default_001"
	var count int64
	db.DB.Model(&model.User{}).Where("is_admin = 1").Count(&count)
	// 已有管理员直接返回，不重复创建
	if count > 0 {
		return nil
	}
	admin := model.User{
		OpenID:  adminOpenID,
		Name:    "系统超级管理员",
		Avatar:  "",
		IsAdmin: 1,
	}
	return db.DB.Create(&admin).Error
}

// GetAdminUser 获取管理员账号
func GetAdminUser() (*model.User, error) {
	var admin model.User
	err := db.DB.Where("is_admin = 1").First(&admin).Error
	return &admin, err
}