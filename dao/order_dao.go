package dao

import (
	"mall-miniprogram/db"
	"mall-miniprogram/model"
)

func CreateOrder(o *model.Order) error {
	return db.DB.Create(o).Error
}
func GetOrderByNo(no string) (*model.Order, error) {
	var o model.Order
	err := db.DB.Where("order_no=?", no).First(&o).Error
	return &o, err
}
func ListOrderByUser(uid uint, page, size int) ([]model.Order, int64, error) {
	var list []model.Order
	var total int64
	tx := db.DB.Where("user_id=?", uid).Order("created_at desc")
	tx.Count(&total)
	err := tx.Limit(size).Offset((page-1)*size).Find(&list).Error
	return list, total, err
}
func UpdateOrderStatus(no string, status int) error {
	return db.DB.Model(&model.Order{}).Where("order_no=?", no).Update("status", status).Error
}

// 发货更新
func DeliverOrder(orderNo, expressNo, company string) error {
	return db.DB.Model(&model.Order{}).
		Where("order_no = ?", orderNo).
		Updates(map[string]any{
			"express_no":      expressNo,
			"express_company": company,
			"status":          model.OrderStatusDone,
		}).Error
}

// GetUserOrderPage
func GetUserOrderPage(uid uint, page, size int) ([]model.Order, int64, error) {
	var list []model.Order
	var total int64
	tx := db.DB.Model(&model.Order{}).Where("user_id=?", uid).Order("created_at desc")
	tx.Count(&total)
	err := tx.Limit(size).Offset((page-1)*size).Find(&list).Error
	return list, total, err
}