package model

import "gorm.io/gorm"

type Category struct {
	gorm.Model
	Name string `gorm:"size:50;comment:分类名称"`
	Sort int    `gorm:"default:0;comment:排序"`
}