package dto

type AddProductReq struct {
	Name   string  `json:"name" binding:"required"`
	Price  float64 `json:"price" binding:"required,min=0.01"`
	Stock  int     `json:"stock" binding:"required,min=1"`
	Image  string  `json:"image"`
	Desc   string  `json:"desc"`
	Status int     `json:"status"`
}


type AddCategoryReq struct {
	Name string `json:"name" binding:"required"`
	Sort int    `json:"sort"`
}

type ProductPageReq struct {
	Page int `form:"page" binding:"min=1"`
	Size int `form:"size" binding:"min=1,max=50"`
}


