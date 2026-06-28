package config

const (
	// MySQL
	MysqlDSN = "root:rootpasswd@tcp(127.0.0.1:3307)/mini_mall?charset=utf8mb4&parseTime=True&loc=Local"
	// Redis
	RedisAddr     = "127.0.0.1:6379"
	RedisPassword = ""
	RedisDB       = 0
	// RabbitMQ
	RabbitMQURL   = "amqp://guest:guest@127.0.0.1:5672/"
	OrderQueue    = "order_queue"
	OrderDLXQueue = "order_dlx_queue" // 死信队列 超时取消订单
	// JWT
	JwtSecret = "mall-mini-secret-2026"
	JwtExpire = 3600 * 24 * 7 // 7天
	// 订单超时时间 30分钟未支付自动取消
	OrderExpireMinute = 30

	// OSS
	OssEndpoint        = "oss-cn-xxx.aliyuncs.com"
	OssBucket          = "your-bucket-name"
	OssAccessKeyId     = "xxx"
	OssAccessKeySecret = "xxx"

	// 微信支付
	WxPayMchId     = "你的商户号"
	WxPayAppId     = "小程序AppID"
	WxPayV3Key     = "商户V3密钥"
	WxPayCertPath  = "./cert/apiclient_cert.pem"
	WxPayKeyPath   = "./cert/apiclient_key.pem"
	WxPayNotifyUrl = "https://你的备案域名/api/pay/notify"

	// 后台管理员登录密码
	AdminDefaultPwd = "htt666"
)
