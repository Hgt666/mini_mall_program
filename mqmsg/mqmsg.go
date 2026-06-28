package mqmsg

// 下单消息
type OrderMsg struct {
	UserID    uint
	ProductID uint
	Num       int
}

// 死信关闭订单消息
type DlxMsg struct {
	OrderNo string
}