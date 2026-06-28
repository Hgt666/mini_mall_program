package dao

import (
	"mall-miniprogram/db"
	"mall-miniprogram/model"
)

func CreateProduct(p *model.Product) error {
	return db.DB.Create(p).Error
}
func UpdateProduct(p *model.Product) error {
	return db.DB.Save(p).Error
}
func GetProductByID(id uint) (*model.Product, error) {
	var p model.Product
	err := db.DB.First(&p, id).Error
	return &p, err
}
func ListUpProduct(page, size int) ([]model.Product, int64, error) {
	var list []model.Product
	var total int64
	tx := db.DB.Model(&model.Product{}).Where("status=1").Order("id desc")
	tx.Count(&total)
	err := tx.Limit(size).Offset((page-1)*size).Find(&list).Error
	return list, total, err
}
func UpdateStock(id uint, stock int) error {
	return db.DB.Model(&model.Product{}).Where("id=?", id).Update("stock", stock).Error
}



// 分类操作
func CreateCategory(c *model.Category) error {
	return db.DB.Create(c).Error
}

func ListAllCategory() ([]model.Category, error) {
	var list []model.Category
	err := db.DB.Order("sort asc").Find(&list).Error
	return list, err
}