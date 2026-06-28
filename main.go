package main

import (
	"mall-miniprogram/db"
	"mall-miniprogram/global"
	"mall-miniprogram/model"
	"mall-miniprogram/queue"
	"mall-miniprogram/router"
	"mall-miniprogram/service"
	"mall-miniprogram/utils"
	"github.com/robfig/cron/v3"
	"mall-miniprogram/dao" // dao层
)

func main() {
	// 初始化本地上传目录
	err1 := utils.InitLocalDir()
	if err1 != nil {
		panic("创建上传目录失败:" + err1.Error())
	}

	// 初始化雪花
	var err error
	global.Snow, err = utils.NewSnowflake(0)
	if err != nil {
		panic("snowflake init fail:" + err.Error())
	}

	db.InitMysql()
	db.InitRedis()
	db.InitRabbitMQ()

	_ = db.DB.AutoMigrate(&model.User{}, &model.Product{}, &model.Order{}, &model.Category{})

	// 自动创建默认管理员
	err = dao.InitDefaultAdmin()
	if err != nil {
		panic("init admin fail:" + err.Error())
	}

	// 注入业务回调，解耦queue和service
	queue.OrderHandler = service.CreateOrder
	queue.DlxHandler = service.AutoCloseOrder

	queue.StartOrderConsumer()
	// queue.StartDlxConsumer()

	// 定时任务
	c := cron.New(cron.WithSeconds())
	// c.AddFunc("0 */5 * * * *", service.CronCloseExpireOrder)
	c.Start()

	r := router.InitRouter()
	r.Run(":8080")
}