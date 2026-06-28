package handler

import (
	"mall-miniprogram/dto"
	"mall-miniprogram/global"
	"mall-miniprogram/model"
	"mall-miniprogram/service"
	"mall-miniprogram/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

func AddProduct(c *gin.Context) {
	var req dto.AddProductReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, gin.H{"code": global.CodeParam, "msg": "参数错误"})
		return
	}
	p := model.Product{
		Name: req.Name, Price: req.Price, Stock: req.Stock, Image: req.Image, Desc: req.Desc, Status: req.Status,
	}
	err := service.AddProduct(&p)
	if err != nil {
		c.JSON(200, gin.H{"code": global.CodeFail, "msg": "上架失败", "err": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": global.CodeSuccess, "msg": "上架成功"})
}

func ProductList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	list, total, err := service.GetProductPage(page, size)
	if err != nil {
		c.JSON(200, gin.H{"code": global.CodeFail, "msg": "查询失败", "err": err.Error()})
		return
	}
	c.JSON(200, gin.H{
		"code": global.CodeSuccess,
		"data": gin.H{"list": list, "total": total},
	})
}



// 分类
func AddCategory(c *gin.Context) {
	var req dto.AddCategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, gin.H{"code": global.CodeParam, "msg": "参数错误"})
		return
	}
	err := service.AddCategory(req.Name, req.Sort)
	if err != nil {
		c.JSON(200, gin.H{"code": global.CodeFail, "msg": "添加分类失败"})
		return
	}
	c.JSON(200, gin.H{"code": global.CodeSuccess, "msg": "分类添加成功"})
}

func GetCategoryList(c *gin.Context) {
	list, err := service.GetAllCategory()
	if err != nil {
		c.JSON(200, gin.H{"code": global.CodeFail, "msg": "查询分类失败"})
		return
	}
	c.JSON(200, gin.H{"code": global.CodeSuccess, "data": list})
}


func UploadImage1(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(200, gin.H{"code": global.CodeParam, "msg": "文件不存在"})
		return
	}
	savePath := "./tmp/" + file.Filename
	_ = c.SaveUploadedFile(file, savePath)
	url, err := utils.UploadFile(savePath, file.Filename)
	if err != nil {
		c.JSON(200, gin.H{"code": global.CodeFail, "msg": "上传失败", "err": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": global.CodeSuccess, "data": gin.H{"url": url}})
}


func UploadImage(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(200, gin.H{"code": global.CodeParam, "msg": "文件不存在"})
		return
	}
	// 临时存放
	tmpPath := "./tmp/" + file.Filename
	_ = c.SaveUploadedFile(file, tmpPath)

	// 本地存储替代OSS
	url, err := utils.UploadLocalFile(tmpPath, file.Filename)
	if err != nil {
		c.JSON(200, gin.H{"code": global.CodeFail, "msg": "上传失败"})
		return
	}
	c.JSON(200, gin.H{"code": global.CodeSuccess, "data": gin.H{"url": url}})
}