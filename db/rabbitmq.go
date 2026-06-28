package db

import (
	"mall-miniprogram/config"
	"github.com/streadway/amqp"
)

var MqConn *amqp.Connection
var MqChan *amqp.Channel

func InitRabbitMQ() {
	var err error
	MqConn, err = amqp.Dial(config.RabbitMQURL)
	if err != nil {
		panic("mq connect err:" + err.Error())
	}
	MqChan, err = MqConn.Channel()
	if err != nil {
		panic("mq channel err:" + err.Error())
	}

	// 死信交换机
	dlxEx := "order_dlx_ex"
	_ = MqChan.ExchangeDeclare(dlxEx, "direct", true, false, false, false, nil)

	// 普通队列，绑定死信
	_, err = MqChan.QueueDeclare(
		config.OrderQueue,
		true, false, false, false,
		amqp.Table{
			"x-dead-letter-exchange":    dlxEx,
			"x-dead-letter-routing-key": config.OrderDLXQueue,
			"x-message-ttl": config.OrderExpireMinute * 60 * 1000,
		},
	)
	// 死信队列
	_, err = MqChan.QueueDeclare(config.OrderDLXQueue, true, false, false, false, nil)
	MqChan.QueueBind(config.OrderDLXQueue, config.OrderDLXQueue, dlxEx, false, nil)
}