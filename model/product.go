package model

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	Name     string  `gorm:"size:200;comment:商品名称;unique"`
	Price    float64 `gorm:"comment:单价"`
	Stock    int     `gorm:"comment:库存"`
	Image    string  `gorm:"size:255;comment:主图"`
	Desc     string  `gorm:"type:text;comment:详情"`
	Status   int     `gorm:"default:1;comment:1上架0下架"`
}