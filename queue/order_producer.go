package queue

// import (
// 	"encoding/json"
// 	"mall-miniprogram/config"
// 	"mall-miniprogram/db"
// 	"github.com/streadway/amqp"
// )

// type OrderMsg struct {
// 	UserID    uint
// 	ProductID uint
// 	Num       int
// }

// func SendOrderMQ(msg *OrderMsg) error {
// 	body, err := json.Marshal(msg)
// 	if err != nil {
// 		return err
// 	}
// 	return db.MqChan.Publish("", config.OrderQueue, false, false, amqp.Publishing{
// 		ContentType: "application/json",
// 		Body:        body,
// 	})
// }