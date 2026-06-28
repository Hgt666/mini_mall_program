package service

import (
	"mall-miniprogram/dao"
	"mall-miniprogram/db"
	"mall-miniprogram/model"
)

const productCacheKey = "product_list"

func AddProduct(p *model.Product) error {
	err := dao.CreateProduct(p)
	db.RDB.Del(db.Ctx, productCacheKey)
	return err
}

func GetProductPage(page, size int) ([]model.Product, int64, error) {
	return dao.ListUpProduct(page, size)
}

func GetProductDetail(pid uint) (*model.Product, error) {
	return dao.GetProductByID(pid)
}


// 分类
func AddCategory(name string, sort int) error {
	cat := model.Category{Name: name, Sort: sort}
	return dao.CreateCategory(&cat)
}

func GetAllCategory() ([]model.Category, error) {
	return dao.ListAllCategory()
}