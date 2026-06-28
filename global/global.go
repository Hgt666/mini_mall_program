package global

import (
	"errors"
	"mall-miniprogram/utils"
)

// 全局雪花生成器，所有包可导入global使用
var Snow *utils.Snowflake

// 统一响应码
const (
	CodeSuccess = 0
	CodeFail    = 500
	CodeParam   = 400
	CodeAuth    = 401
)

var (
	ErrStockNotEnough = errors.New("库存不足")
	ErrOrderNotExist  = errors.New("订单不存在")
	ErrOrderPaid      = errors.New("订单已支付，无法取消")
	ErrOrderExpire    = errors.New("订单已超时关闭")
)