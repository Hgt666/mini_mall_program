package model

import "gorm.io/gorm"

const (
	OrderStatusUnPay = 0 // 待支付
	OrderStatusPay  = 1 // 已支付
	OrderStatusClose= 2 // 已关闭(超时/手动取消)
	OrderStatusDone = 3 // 已完成
)

type Order struct {
	gorm.Model
	OrderNo    string  `gorm:"size:64;unique;comment:订单号"`
	UserID     uint    `gorm:"comment:用户id"`
	ProductID  uint    `gorm:"comment:商品id"`
	Num        int     `gorm:"comment:购买数量"`
	TotalPrice float64 `gorm:"comment:总价"`
	Status     int     `gorm:"default:0;comment:订单状态  0待支付 1已支付 2待发货 3已发货 4已收货 5已退款 6已取消"`
	ExpressNo  string  `gorm:"size:64;comment:快递单号"`
	ExpressCompany string `gorm:"size:32;comment:快递公司"`
}