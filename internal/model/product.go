package model

import (
	"time"

	"gorm.io/gorm"
)

// Product 产品模型
type Product struct {
	ID          uint           `json:"id" gorm:"primarykey"`
	Name        string         `json:"name" gorm:"type:varchar(100);not null"`
	Description string         `json:"description" gorm:"type:text"`
	Price       float64        `json:"price" gorm:"type:decimal(10,2);not null"`
	Stock       int            `json:"stock" gorm:"type:int;not null;default:0"`
	Category    string         `json:"category" gorm:"type:varchar(50);index"`
	Status      int8           `json:"status" gorm:"type:tinyint;default:1;index"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName 指定表名
func (Product) TableName() string {
	return "products"
}

// CreateProductRequest 创建产品请求
type CreateProductRequest struct {
	Name        string  `json:"name" binding:"required,min=1,max=100"`
	Description string  `json:"description" binding:"omitempty,max=500"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int     `json:"stock" binding:"required,gte=0"`
	Category    string  `json:"category" binding:"omitempty,min=1,max=50"`
}

// UpdateProductRequest 更新产品请求
type UpdateProductRequest struct {
	Name        string   `json:"name" binding:"omitempty,min=1,max=100"`
	Description string   `json:"description" binding:"omitempty,max=500"`
	Price       *float64 `json:"price" binding:"omitempty,gt=0"`
	Stock       *int     `json:"stock" binding:"omitempty,gte=0"`
	Category    string   `json:"category" binding:"omitempty,min=1,max=50"`
	Status      *int8    `json:"status" binding:"omitempty,oneof=0 1"`
}

// ProductListQuery 产品列表查询参数
type ProductListQuery struct {
	Page     int    `form:"page" binding:"omitempty,gte=1"`
	PageSize int    `form:"page_size" binding:"omitempty,gte=1,lte=100"`
	Category string `form:"category" binding:"omitempty"`
	Keyword  string `form:"keyword" binding:"omitempty"`
}
