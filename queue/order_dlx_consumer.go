package queue

// import (
// 	"encoding/json"
// 	"fmt"
// 	"mall-miniprogram/config"
// 	"mall-miniprogram/db"
// 	"mall-miniprogram/service"
// )

// type DlxMsg struct {
// 	OrderNo string
// }

// func StartDlxConsumer() {
// 	msgs, _ := db.MqChan.Consume(config.OrderDLXQueue, "", false, false, false, false, nil)
// 	go func() {
// 		for d := range msgs {
// 			var msg DlxMsg
// 			_ = json.Unmarshal(d.Body, &msg)
// 			service.AutoCloseOrder(msg.OrderNo)
// 			fmt.Println("超时订单自动关闭", msg.OrderNo)
// 			d.Ack(false)
// 		}
// 	}()
// 	fmt.Println("订单死信消费者启动成功")
// }