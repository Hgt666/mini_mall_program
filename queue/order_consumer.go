package queue

import (
	"encoding/json"
	"fmt"
	"mall-miniprogram/config"
	"mall-miniprogram/db"
	"mall-miniprogram/mqmsg" // 只依赖独立消息包
	"github.com/streadway/amqp"
)

// 定义回调函数类型，外部注入，不硬编码导入service
var OrderHandler func(msg *mqmsg.OrderMsg) error
var DlxHandler func(orderNo string)

// 启动普通订单消费者
func StartOrderConsumer() {
	msgs, err := db.MqChan.Consume(config.OrderQueue, "", false, false, false, false, nil)
	if err != nil {
		panic("consume order queue err:" + err.Error())
	}
	go func() {
		for d := range msgs {
			var msg mqmsg.OrderMsg
			_ = json.Unmarshal(d.Body, &msg)
			if OrderHandler == nil {
				fmt.Println("警告：订单处理回调未注册")
				d.Nack(false, true)
				continue
			}
			err := OrderHandler(&msg)
			if err != nil {
				fmt.Printf("订单处理失败: %v\n", err)
				d.Nack(false, true)
			} else {
				d.Ack(false)
			}
		}
	}()
	fmt.Println("订单队列消费者启动完成")
}

// 死信消费者
// func StartDlxConsumer() {
// 	msgs, err := db.MqChan.Consume(config.OrderDLXQueue, "", false, false, false, false, nil)
// 	if err != nil {
// 		panic("consume dlx queue err:" + err.Error())
// 	}
// 	go func() {
// 		for d := range msgs {
// 			var msg mqmsg.DlxMsg
// 			_ = json.Unmarshal(d.Body, &msg)
// 			if DlxHandler != nil {
// 				DlxHandler(msg.OrderNo)
// 			}
// 			d.Ack(false)
// 		}
// 	}()
// 	fmt.Println("订单死信队列消费者启动完成")
// }

// 生产者发送下单消息
func SendOrderMQ(msg *mqmsg.OrderMsg) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return db.MqChan.Publish("", config.OrderQueue, false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	})
}