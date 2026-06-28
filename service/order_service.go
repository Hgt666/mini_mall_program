package service

import (
	"errors"
	"fmt"
	"mall-miniprogram/dao"
	"mall-miniprogram/db"
	"mall-miniprogram/global"
	"mall-miniprogram/model"
	"mall-miniprogram/mqmsg"
	"mall-miniprogram/queue"
	"mall-miniprogram/utils"
	"time"
)

// SubmitOrder 发给MQ
func SubmitOrder(uid, pid uint, num int) error {
	msg := mqmsg.OrderMsg{
		UserID:    uid,
		ProductID: pid,
		Num:       num,
	}
	return queue.SendOrderMQ(&msg)
}

// CancelOrder
func CancelOrder(orderNo string) error {
	return dao.UpdateOrderStatus(orderNo, 6)
}



// GetUserOrderPage
func GetUserOrderPage(uid uint, page, size int) ([]model.Order,int64, error) {
	return dao.GetUserOrderPage(uid, page, size)
}

// // OrderPaySuccess
// func OrderPaySuccess(orderNo string) error {
// 	return dao.UpdateOrderStatus(orderNo, model.OrderStatusPaySuccess)
// }

// // DeliverGoods
// func DeliverGoods(orderNo string) error {
// 	return dao.UpdateOrderStatus(orderNo, model.OrderStatusDeliverGoods)
// }





// CreateOrder 供queue回调调用，入参改为独立mqmsg结构体
func CreateOrder(msg *mqmsg.OrderMsg) error {
	lockKey := fmt.Sprintf("stock_lock:%d", msg.ProductID)
	if !utils.Lock(lockKey, 10*time.Second) {
		return errors.New("订单处理中，请稍后重试")
	}
	defer utils.UnLock(lockKey)

	tx := db.DB.Begin()
	p, err := dao.GetProductByID(msg.ProductID)
	if err != nil {
		tx.Rollback()
		return err
	}
	if p.Stock < msg.Num {
		tx.Rollback()
		return global.ErrStockNotEnough
	}
	newStock := p.Stock - msg.Num
	_ = dao.UpdateStock(p.ID, newStock)

	orderNo, err := global.Snow.NextStrID()
	if err != nil {
		tx.Rollback()
		return err
	}
	total := p.Price * float64(msg.Num)
	order := &model.Order{
		OrderNo:    orderNo,
		UserID:     msg.UserID,
		ProductID:  msg.ProductID,
		Num:        msg.Num,
		TotalPrice: total,
		Status:     model.OrderStatusUnPay,
	}
	_ = dao.CreateOrder(order)
	tx.Commit()

	// CheckStockWarning(msg.ProductID)
	return nil
}

// AutoCloseOrder 死信回调
func AutoCloseOrder(orderNo string) {
	o, err := dao.GetOrderByNo(orderNo)
	if err != nil || o.Status != model.OrderStatusUnPay {
		return
	}
	dao.UpdateOrderStatus(orderNo, model.OrderStatusClose)
	p, _ := dao.GetProductByID(o.ProductID)
	dao.UpdateStock(p.ID, p.Stock+o.Num)
}