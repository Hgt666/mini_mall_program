package router

import (
	"github.com/gin-gonic/gin"
	"mall-miniprogram/handler"
	"mall-miniprogram/middleware"
)

func InitRouter() *gin.Engine {
	r := gin.Default()
	r.Use(middleware.Recovery()) // 全局异常

	// 静态资源映射 /static -> ./static 文件夹
	r.Static("/static", "./static")

	api := r.Group("/api")
	{
		// 无需登录
		user := api.Group("/user")
		user.POST("/wxlogin", handler.WxLogin)
		user.POST("/admin/login", handler.AdminLogin)

		product := api.Group("/product")
		product.GET("/list", handler.ProductList)

		// 需要登录鉴权
		auth := api.Group("/")
		auth.Use(middleware.JWTAuth())
		{
			// 商品后台上架
			auth.POST("/product/add", handler.AddProduct)
			// 订单
			order := auth.Group("/order")
			order.POST("/submit", handler.SubmitOrder)
			order.POST("/cancel", handler.CancelOrder)
			order.GET("/order_detail", handler.OrderDetail)

			// 管理员分组
			admin := auth.Group("/admin")
			admin.Use(middleware.AdminAuth())
			{
				admin.POST("/product/add", handler.AddProduct)
				admin.POST("/product/upload", handler.UploadImage)
				admin.POST("/product/category/add", handler.AddCategory)
				// admin.POST("/order/deliver", handler.DeliverOrder)
			}

			// 分类
			product.POST("/category/add", handler.AddCategory)
			product.GET("/category/list", handler.GetCategoryList)

			auth.POST("/product/upload", handler.UploadImage)
		}

		// api.POST("/pay/notify", handler.WxPayNotify)
	}
	return r
}
