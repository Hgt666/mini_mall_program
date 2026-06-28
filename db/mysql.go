package db

import (
	"mall-miniprogram/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitMysql() {
	var err error
	DB, err = gorm.Open(mysql.Open(config.MysqlDSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic("mysql connect fail:" + err.Error())
	}
}