package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"gocode/internal/model"
	"gocode/internal/service"
	"gocode/pkg/response"
)

// ProductController 产品控制器
type ProductController struct {
	productService *service.ProductService
}

// NewProductController 创建产品控制器
func NewProductController() *ProductController {
	return &ProductController{
		productService: service.NewProductService(),
	}
}

// Create 创建产品
// @Router /api/v1/products [post]
func (ctrl *ProductController) Create(c *gin.Context) {
	var req model.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数验证失败: "+err.Error())
		return
	}

	product, err := ctrl.productService.Create(&req)
	if err != nil {
		response.Error(c, 50001, "创建产品失败", err.Error())
		return
	}

	response.SuccessWithMessage(c, "创建产品成功", product)
}

// GetByID 获取产品详情
// @Router /api/v1/products/:id [get]
func (ctrl *ProductController) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的产品ID")
		return
	}

	product, err := ctrl.productService.GetByID(uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, product)
}

// List 获取产品列表
// @Router /api/v1/products [get]
func (ctrl *ProductController) List(c *gin.Context) {
	var query model.ProductListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.BadRequest(c, "参数验证失败: "+err.Error())
		return
	}

	// 设置默认值
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 10
	}

	products, total, err := ctrl.productService.List(&query)
	if err != nil {
		response.InternalServerError(c, "获取产品列表失败")
		return
	}

	response.SuccessWithPage(c, products, total, query.Page, query.PageSize)
}

// Update 更新产品
// @Router /api/v1/products/:id [put]
func (ctrl *ProductController) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的产品ID")
		return
	}

	var req model.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数验证失败: "+err.Error())
		return
	}

	product, err := ctrl.productService.Update(uint(id), &req)
	if err != nil {
		response.Error(c, 50001, "更新产品失败", err.Error())
		return
	}

	response.SuccessWithMessage(c, "更新产品成功", product)
}

// Delete 删除产品
// @Router /api/v1/products/:id [delete]
func (ctrl *ProductController) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的产品ID")
		return
	}

	if err := ctrl.productService.Delete(uint(id)); err != nil {
		response.Error(c, 50001, "删除产品失败", err.Error())
		return
	}

	response.SuccessWithMessage(c, "删除产品成功", nil)
}
