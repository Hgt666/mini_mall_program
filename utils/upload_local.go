package utils

import (
	// "mall-miniprogram/config"
	"os"
	"path/filepath"
	"time"
)

// 本地文件存储根目录
const localSaveDir = "./static/upload/product"

// InitLocalDir 启动时自动创建文件夹
func InitLocalDir() error {
	return os.MkdirAll(localSaveDir, 0755)
}

// UploadLocalFile 本地保存图片，返回可访问URL
func UploadLocalFile(localTempPath, fileName string) (string, error) {
	// 自动创建目录
	_ = InitLocalDir()
	ext := filepath.Ext(fileName)
	newName := time.Now().Format("20060102150405") + ext
	savePath := filepath.Join(localSaveDir, newName)

	// 复制临时文件到静态目录
	src, err := os.ReadFile(localTempPath)
	if err != nil {
		return "", err
	}
	err = os.WriteFile(savePath, src, 0644)
	if err != nil {
		return "", err
	}

	// 本地访问地址，gin开启静态文件服务
	url := "/static/upload/product/" + newName
	return url, nil
}