package handler

import (
	"mall-miniprogram/dto"
	"mall-miniprogram/global"
	"mall-miniprogram/service"
	"github.com/gin-gonic/gin"
	"strconv"
)

// 提交订单
func SubmitOrder(c *gin.Context) {
	uid, _ := c.Get("uid")
	var req dto.SubmitOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, gin.H{"code": global.CodeParam, "msg": "参数错误"})
		return
	}
	err := service.SubmitOrder(uid.(uint), req.ProductID, req.Num)
	if err != nil {
		c.JSON(200, gin.H{"code": global.CodeFail, "msg": "下单失败"})
		return
	}
	c.JSON(200, gin.H{"code": global.CodeSuccess, "msg": "提交成功，等待生成订单"})
}

func CancelOrder(c *gin.Context) {
	// uid, _ := c.Get("uid")
	var req dto.OrderCancelReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, gin.H{"code": global.CodeParam, "msg": "参数错误"})
		return
	}
	err := service.CancelOrder(req.OrderNo)
	if err != nil {
		c.JSON(200, gin.H{"code": global.CodeFail, "msg": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": global.CodeSuccess, "msg": "取消成功"})
}

func OrderDetail(c *gin.Context) {
	uid, _ := c.Get("uid")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	list,total, err := service.GetUserOrderPage(uid.(uint), page, size)
	if err != nil {
		c.JSON(200, gin.H{"code": global.CodeFail, "msg": "查询失败", "err": err.Error()})
		return
	}
	c.JSON(200, gin.H{
		"code": global.CodeSuccess,
		"data": gin.H{"list": list, "total": total},
	})
}


// func WxPayNotify(c *gin.Context) {
// 	var req dto.PayNotifyReq
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		c.JSON(200, gin.H{"code": "FAIL", "message": "参数错误"})
// 		return
// 	}
// 	if req.TradeState == "SUCCESS" {
// 		_ = service.OrderPaySuccess(req.OutTradeNo)
// 	}
// 	// 微信要求返回固定xml/json成功标识
// 	c.JSON(200, gin.H{"code": "SUCCESS"})
// }

// // 管理员发货接口
// func DeliverOrder(c *gin.Context) {
// 	var req dto.OrderDeliverReq
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		c.JSON(200, gin.H{"code": global.CodeParam, "msg": "参数错误"})
// 		return
// 	}
// 	err := service.DeliverGoods(req.OrderNo)
// 	if err != nil {
// 		c.JSON(200, gin.H{"code": global.CodeFail, "msg": "发货失败"})
// 		return
// 	}
// 	c.JSON(200, gin.H{"code": global.CodeSuccess, "msg": "发货成功"})
// }