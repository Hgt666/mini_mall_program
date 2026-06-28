package dto

// 微信登录
type WxLoginReq struct {
	Code string `json:"code" binding:"required"`
}
type LoginResp struct {
	Token string `json:"token"`
	UID   uint   `json:"user_id"`
	Name  string `json:"name"`
	Avatar string `json:"avatar"`
}

type AdminLoginReq struct {
	Password string `json:"password" binding:"required"`
}
type AdminLoginResp struct {
	Token string `json:"token"`
}