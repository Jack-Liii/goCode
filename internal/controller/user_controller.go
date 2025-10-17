package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"gocode/internal/model"
	"gocode/internal/service"
	"gocode/pkg/response"
)

// UserController 用户控制器
type UserController struct {
	userService *service.UserService
}

// NewUserController 创建用户控制器
func NewUserController() *UserController {
	return &UserController{
		userService: service.NewUserService(),
	}
}

// Create 创建用户
// @Router /api/v1/users [post]
func (ctrl *UserController) Create(c *gin.Context) {
	var req model.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数验证失败: "+err.Error())
		return
	}

	user, err := ctrl.userService.Create(&req)
	if err != nil {
		response.Error(c, 50001, "创建用户失败", err.Error())
		return
	}

	response.SuccessWithMessage(c, "创建用户成功", user)
}

// GetByID 获取用户详情
// @Router /api/v1/users/:id [get]
func (ctrl *UserController) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的用户ID")
		return
	}

	user, err := ctrl.userService.GetByID(uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, user)
}

// List 获取用户列表
// @Router /api/v1/users [get]
func (ctrl *UserController) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	users, total, err := ctrl.userService.List(page, pageSize)
	if err != nil {
		response.InternalServerError(c, "获取用户列表失败")
		return
	}

	response.SuccessWithPage(c, users, total, page, pageSize)
}

// Update 更新用户
// @Router /api/v1/users/:id [put]
func (ctrl *UserController) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的用户ID")
		return
	}

	var req model.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数验证失败: "+err.Error())
		return
	}

	user, err := ctrl.userService.Update(uint(id), &req)
	if err != nil {
		response.Error(c, 50001, "更新用户失败", err.Error())
		return
	}

	response.SuccessWithMessage(c, "更新用户成功", user)
}

// Delete 删除用户
// @Router /api/v1/users/:id [delete]
func (ctrl *UserController) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的用户ID")
		return
	}

	if err := ctrl.userService.Delete(uint(id)); err != nil {
		response.Error(c, 50001, "删除用户失败", err.Error())
		return
	}

	response.SuccessWithMessage(c, "删除用户成功", nil)
}
