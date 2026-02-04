package handler

import (
	"daily/stock/internal/ai"
	"daily/stock/internal/service"

	"github.com/gin-gonic/gin"
)

// DashboardHandler 看板处理器
type DashboardHandler struct {
	calcService *service.CalculatorService
	aiService   *ai.AdvisorService
}

// NewDashboardHandler 创建看板处理器
func NewDashboardHandler(
	calcService *service.CalculatorService,
	aiService *ai.AdvisorService,
) *DashboardHandler {
	return &DashboardHandler{
		calcService: calcService,
		aiService:   aiService,
	}
}

// GetOverview 获取看板总览
// @Summary 获取看板总览
// @Description 获取当前用户的投资总览数据
// @Tags dashboard
// @Produce json
// @Security BearerAuth
// @Success 200 {object} Response
// @Router /api/v1/dashboard/overview [get]
func (h *DashboardHandler) GetOverview(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		Unauthorized(c, "unauthorized")
		return
	}

	overview, err := h.calcService.CalculateOverview(c.Request.Context(), userID)
	if err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, overview)
}

// GetProfit 获取收益汇总
// @Summary 获取收益汇总
// @Description 获取当前用户的收益汇总数据
// @Tags dashboard
// @Produce json
// @Security BearerAuth
// @Success 200 {object} Response
// @Router /api/v1/dashboard/profit [get]
func (h *DashboardHandler) GetProfit(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		Unauthorized(c, "unauthorized")
		return
	}

	profit, err := h.calcService.CalculateProfit(c.Request.Context(), userID)
	if err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, profit)
}

// GetAIAdvice 获取AI投资建议
// @Summary 获取AI投资建议
// @Description 获取基于当前持仓的AI投资建议
// @Tags dashboard
// @Produce json
// @Security BearerAuth
// @Success 200 {object} Response
// @Router /api/v1/dashboard/advice [get]
func (h *DashboardHandler) GetAIAdvice(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		Unauthorized(c, "unauthorized")
		return
	}

	advice, err := h.aiService.GetInvestmentAdvice(c.Request.Context(), userID)
	if err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, advice)
}

// ChatRequest AI对话请求
type ChatRequest struct {
	Message      string `json:"message" binding:"required"`
	IncludeContext bool `json:"include_context"`
}

// AIChat AI对话
// @Summary AI对话
// @Description 与AI投资顾问进行对话
// @Tags dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ChatRequest true "对话消息"
// @Success 200 {object} Response
// @Router /api/v1/dashboard/chat [post]
func (h *DashboardHandler) AIChat(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		Unauthorized(c, "unauthorized")
		return
	}

	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BindError(c, err)
		return
	}

	response, err := h.aiService.Chat(c.Request.Context(), userID, req.Message, req.IncludeContext)
	if err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, gin.H{
		"response": response,
	})
}

// RecalculateRecalculate 重新计算持仓
// @Summary 重新计算持仓
// @Description 重新计算当前用户的所有持仓
// @Tags dashboard
// @Produce json
// @Security BearerAuth
// @Success 200 {object} Response
// @Router /api/v1/dashboard/recalculate [post]
func (h *DashboardHandler) Recalculate(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		Unauthorized(c, "unauthorized")
		return
	}

	if err := h.calcService.RecalculatePositions(c.Request.Context(), userID); err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, gin.H{
		"message": "positions recalculated successfully",
	})
}
