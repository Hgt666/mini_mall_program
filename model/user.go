package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	OpenID string `gorm:"size:100;unique;comment:微信openid"`
	Name   string `gorm:"size:50;comment:昵称"`
	Avatar string `gorm:"size:255;comment:头像"`
	IsAdmin int `gorm:"default:0;comment:1管理员 0普通用户"`
}