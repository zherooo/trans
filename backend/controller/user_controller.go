package controller

import (
	"net/http"

	"trans/model/dto"
	"trans/service"

	"github.com/gin-gonic/gin"
)

// UserController 用户控制器
type UserController struct {
	userService *service.UserService
}

// NewUserController 创建用户控制器实例
func NewUserController() *UserController {
	return &UserController{
		userService: service.NewUserService(),
	}
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6,max=50"`
	Email    string `json:"email" binding:"omitempty,email"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Register 用户注册
// POST /api/auth/register
func (c *UserController) Register(ctx *gin.Context) {
	var req RegisterRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.Error(dto.CodeBadRequest, "请求参数错误"))
		return
	}

	if err := c.userService.Register(req.Username, req.Password, req.Email); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.Error(dto.CodeBadRequest, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.Success("注册成功"))
}

// Login 用户登录
// POST /api/auth/login
func (c *UserController) Login(ctx *gin.Context) {
	var req LoginRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.Error(dto.CodeBadRequest, "请求参数错误"))
		return
	}

	token, err := c.userService.Login(req.Username, req.Password)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, dto.Error(dto.CodeUnauthorized, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.Success(gin.H{
		"token": token,
	}))
}

// Logout 用户登出
// POST /api/auth/logout
func (c *UserController) Logout(ctx *gin.Context) {
	// JWT 是无状态的，登出只需要前端清除 Token
	// 如果需要支持 Token 黑名单，可以在这里将 Token 加入 Redis 黑名单
	ctx.JSON(http.StatusOK, dto.Success("登出成功"))
}

// Profile 获取当前用户信息
// GET /api/auth/profile
func (c *UserController) Profile(ctx *gin.Context) {
	userID, exists1 := ctx.Get("user_id")
	username, exists2 := ctx.Get("username")

	if !exists1 || !exists2 {
		ctx.JSON(http.StatusUnauthorized, dto.Error(dto.CodeUnauthorized, "未授权"))
		return
	}

	ctx.JSON(http.StatusOK, dto.Success(gin.H{
		"user_id":  userID,
		"username": username,
	}))
}
