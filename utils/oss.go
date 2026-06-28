package utils

import (
	"mall-miniprogram/config"
	"path/filepath"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

func UploadFile(localPath, fileName string) (string, error) {
	client, err := oss.New(config.OssEndpoint, config.OssAccessKeyId, config.OssAccessKeySecret)
	if err != nil {
		return "", err
	}
	bucket, err := client.Bucket(config.OssBucket)
	if err != nil {
		return "", err
	}
	ext := filepath.Ext(fileName)
	objectKey := "product/" + time.Now().Format("20060102150405") + ext
	err = bucket.PutObjectFromFile(objectKey, localPath)
	if err != nil {
		return "", err
	}
	url := "https://" + config.OssBucket + "." + config.OssEndpoint + "/" + objectKey
	return url, nil
}