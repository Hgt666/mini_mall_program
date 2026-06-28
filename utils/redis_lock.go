package utils

import (
	"mall-miniprogram/db"
	"time"
)

func Lock(key string, expire time.Duration) bool {
	ok, err := db.RDB.SetNX(db.Ctx, key, "lock", expire).Result()
	if err != nil {
		return false
	}
	return ok
}
func UnLock(key string) {
	db.RDB.Del(db.Ctx, key)
}