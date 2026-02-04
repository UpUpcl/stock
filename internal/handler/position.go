package handler

import (
	"daily/stock/internal/service"

	"github.com/gin-gonic/gin"
)

// PositionHandler 持仓处理器
type PositionHandler struct {
	posService *service.PositionService
}

// NewPositionHandler 创建持仓处理器
func NewPositionHandler(posService *service.PositionService) *PositionHandler {
	return &PositionHandler{
		posService: posService,
	}
}

// ListPositions 获取持仓列表
// @Summary 获取持仓列表
// @Description 获取当前用户的所有持仓
// @Tags positions
// @Produce json
// @Security BearerAuth
// @Success 200 {object} Response
// @Router /api/v1/positions [get]
func (h *PositionHandler) ListPositions(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		Unauthorized(c, "unauthorized")
		return
	}

	summaries, err := h.posService.ListPositions(c.Request.Context(), userID)
	if err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, summaries)
}

// GetPosition 获取单个持仓详情
// @Summary 获取持仓详情
// @Description 获取指定基金的持仓详情
// @Tags positions
// @Produce json
// @Security BearerAuth
// @Param code path string true "基金代码"
// @Success 200 {object} Response
// @Router /api/v1/positions/:code [get]
func (h *PositionHandler) GetPosition(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		Unauthorized(c, "unauthorized")
		return
	}

	code := c.Param("code")
	if code == "" {
		BadRequest(c, "fund code is required")
		return
	}

	position, err := h.posService.GetPosition(c.Request.Context(), userID, code)
	if err != nil {
		NotFound(c, "position not found")
		return
	}

	Success(c, position)
}
