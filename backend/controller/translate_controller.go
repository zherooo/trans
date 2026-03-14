package controller

import (
	"fmt"
	"net/http"

	"trans/model/dto"
	"trans/service"

	"github.com/gin-gonic/gin"
)

// TranslateController 翻译控制器
type TranslateController struct {
	translateService *service.TranslateService
}

// NewTranslateController 创建翻译控制器实例
func NewTranslateController() *TranslateController {
	return &TranslateController{
		translateService: service.NewTranslateService(),
	}
}

// Translate 单次翻译接口
// POST /api/translate
func (c *TranslateController) Translate(ctx *gin.Context) {
	var req dto.TranslateRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.Error(dto.CodeBadRequest, "请求参数错误"))
		return
	}

	// 获取用户 ID（如果已登录）
	var uid uint64 = 0
	if userID, exists := ctx.Get("user_id"); exists && userID != nil {
		uid = userID.(uint64)
	}

	resp, err := c.translateService.Translate(ctx.Request.Context(), &req, uid)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.Error(dto.CodeInternalError, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.Success(resp))
}

// BatchTranslate 批量翻译接口
// POST /api/translate/batch
func (c *TranslateController) BatchTranslate(ctx *gin.Context) {
	var req dto.BatchTranslateRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.Error(dto.CodeBadRequest, "请求参数错误"))
		return
	}

	// 获取用户 ID（如果已登录）
	var uid uint64 = 0
	if userID, exists := ctx.Get("user_id"); exists && userID != nil {
		uid = userID.(uint64)
	}

	resp, err := c.translateService.BatchTranslate(ctx.Request.Context(), &req, uid)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.Error(dto.CodeInternalError, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.Success(resp))
}

// GetHistory 获取翻译历史
// GET /api/translate/history
func (c *TranslateController) GetHistory(ctx *gin.Context) {
	// 必须登录才能查看历史
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, dto.Error(dto.CodeUnauthorized, "请先登录"))
		return
	}

	page := ctx.DefaultQuery("page", "1")
	pageSize := ctx.DefaultQuery("pageSize", "20")

	var p, ps int
	fmt.Sscanf(page, "%d", &p)
	fmt.Sscanf(pageSize, "%d", &ps)

	resp, err := c.translateService.GetHistory(ctx.Request.Context(), userID.(uint64), p, ps)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.Error(dto.CodeInternalError, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.Success(resp))
}

// DeleteHistory 删除翻译历史
// DELETE /api/translate/history/:id
func (c *TranslateController) DeleteHistory(ctx *gin.Context) {
	// 必须登录才能删除历史
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, dto.Error(dto.CodeUnauthorized, "请先登录"))
		return
	}

	idStr := ctx.Param("id")
	var id uint64
	fmt.Sscanf(idStr, "%d", &id)
	_ = userID // 使用 userID 变量

	if err := c.translateService.DeleteHistory(ctx.Request.Context(), id); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.Error(dto.CodeInternalError, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.Success(nil))
}
