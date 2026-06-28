package dto

type SubmitOrderReq struct {
	ProductID uint `json:"product_id" binding:"required"`
	Num       int  `json:"num" binding:"required,min=1"`
}
type OrderPageReq struct {
	Page int `form:"page" binding:"min=1"`
	Size int `form:"size" binding:"min=1,max=50"`
}
type OrderCancelReq struct {
	OrderNo string `json:"order_no" binding:"required"`
}

type PayNotifyReq struct {
	OutTradeNo string `json:"out_trade_no"`
	TradeState string `json:"trade_state"`
}

// 发货请求
type OrderDeliverReq struct {
	OrderNo       string `json:"order_no" binding:"required"`
	ExpressNo     string `json:"express_no" binding:"required"`
	ExpressCompany string `json:"express_company" binding:"required"`
}