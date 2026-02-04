package handler

import (
	"daily/stock/internal/models"
	"daily/stock/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

// TransactionHandler 交易处理器
type TransactionHandler struct {
	txService *service.TransactionService
}

// NewTransactionHandler 创建交易处理器
func NewTransactionHandler(txService *service.TransactionService) *TransactionHandler {
	return &TransactionHandler{
		txService: txService,
	}
}

// CreateTransaction 创建交易记录
// @Summary 创建交易记录
// @Description 创建买入或卖出交易记录
// @Tags transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body handler.CreateTransactionRequest true "交易信息"
// @Success 200 {object} Response
// @Router /api/v1/transactions [post]
func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		Unauthorized(c, "unauthorized")
		return
	}

	var req CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BindError(c, err)
		return
	}

	// 转换为服务层请求
	svcReq := &service.CreateTransactionRequest{
		FundCode:        req.FundCode,
		TransactionType: models.TransactionType(req.TransactionType),
		Amount:          req.Amount,
		Units:           req.Units,
		NAV:             req.NAV,
	}

	tx, err := h.txService.CreateTransaction(c.Request.Context(), userID, svcReq)
	if err != nil {
		BadRequest(c, err.Error())
		return
	}

	Success(c, tx)
}

// CreateTransactionRequest 创建交易请求
type CreateTransactionRequest struct {
	FundCode        string          `json:"fund_code" binding:"required"`
	TransactionType string          `json:"transaction_type" binding:"required,oneof=buy sell"`
	Amount          decimal.Decimal `json:"amount" binding:"required,gt=0"`
	Units           decimal.Decimal `json:"units" binding:"required,gt=0"`
	NAV             decimal.Decimal `json:"nav" binding:"required,gt=0"`
	TransactionDate string          `json:"transaction_date"`
}

// ListTransactions 获取交易记录列表
// @Summary 获取交易记录列表
// @Description 获取当前用户的交易记录
// @Tags transactions
// @Produce json
// @Security BearerAuth
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} Response
// @Router /api/v1/transactions [get]
func (h *TransactionHandler) ListTransactions(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		Unauthorized(c, "unauthorized")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	transactions, total, err := h.txService.ListTransactions(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, ListResponse{
		Total: total,
		Items: transactions,
	})
}

// GetTransaction 获取交易详情
// @Summary 获取交易详情
// @Description 获取指定交易的详细信息
// @Tags transactions
// @Produce json
// @Security BearerAuth
// @Param id path int true "交易ID"
// @Success 200 {object} Response
// @Router /api/v1/transactions/:id [get]
func (h *TransactionHandler) GetTransaction(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		Unauthorized(c, "unauthorized")
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		BadRequest(c, "invalid transaction id")
		return
	}

	transaction, err := h.txService.GetTransaction(c.Request.Context(), userID, id)
	if err != nil {
		NotFound(c, "transaction not found")
		return
	}

	Success(c, transaction)
}

// DeleteTransaction 删除交易记录
// @Summary 删除交易记录
// @Description 删除指定的交易记录
// @Tags transactions
// @Produce json
// @Security BearerAuth
// @Param id path int true "交易ID"
// @Success 200 {object} Response
// @Router /api/v1/transactions/:id [delete]
func (h *TransactionHandler) DeleteTransaction(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		Unauthorized(c, "unauthorized")
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		BadRequest(c, "invalid transaction id")
		return
	}

	if err := h.txService.DeleteTransaction(c.Request.Context(), userID, id); err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, gin.H{
		"message": "transaction deleted successfully",
	})
}
