package handler

import (
	"daily/stock/internal/crawler"
	"daily/stock/internal/repository"
	"strconv"

	"github.com/gin-gonic/gin"
)

// FundHandler 基金处理器
type FundHandler struct {
	fundRepo *repository.FundRepository
	crawler  *crawler.Service
}

// NewFundHandler 创建基金处理器
func NewFundHandler(
	fundRepo *repository.FundRepository,
	crawler *crawler.Service,
) *FundHandler {
	return &FundHandler{
		fundRepo: fundRepo,
		crawler:  crawler,
	}
}

// ListFunds 获取基金列表
// @Summary 获取基金列表
// @Description 分页获取基金列表
// @Tags funds
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} Response
// @Router /api/v1/funds [get]
func (h *FundHandler) ListFunds(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	funds, total, err := h.fundRepo.List(c.Request.Context(), offset, pageSize)
	if err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, ListResponse{
		Total: total,
		Items: funds,
	})
}

// SearchFunds 搜索基金
// @Summary 搜索基金
// @Description 根据关键词搜索基金
// @Tags funds
// @Produce json
// @Param q query string true "搜索关键词"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} Response
// @Router /api/v1/funds/search [get]
func (h *FundHandler) SearchFunds(c *gin.Context) {
	keyword := c.Query("q")
	if keyword == "" {
		BadRequest(c, "search keyword is required")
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

	offset := (page - 1) * pageSize

	funds, total, err := h.fundRepo.Search(c.Request.Context(), keyword, offset, pageSize)
	if err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, ListResponse{
		Total: total,
		Items: funds,
	})
}

// GetFund 获取基金详情
// @Summary 获取基金详情
// @Description 获取指定基金的详细信息
// @Tags funds
// @Produce json
// @Param code path string true "基金代码"
// @Success 200 {object} Response
// @Router /api/v1/funds/:code [get]
func (h *FundHandler) GetFund(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		BadRequest(c, "fund code is required")
		return
	}

	fund, err := h.fundRepo.FindByCode(c.Request.Context(), code)
	if err != nil {
		NotFound(c, "fund not found")
		return
	}

	// 获取实时估值
	estimation, _ := h.crawler.GetRealTimeEstimation(c.Request.Context(), code)

	data := gin.H{
		"fund": fund,
	}
	if estimation != nil {
		data["realtime"] = estimation
	}

	Success(c, data)
}

// GetFundHistory 获取基金历史净值
// @Summary 获取基金历史净值
// @Description 获取指定基金的历史净值数据
// @Tags funds
// @Produce json
// @Param code path string true "基金代码"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(30)
// @Success 200 {object} Response
// @Router /api/v1/funds/:code/history [get]
func (h *FundHandler) GetFundHistory(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		BadRequest(c, "fund code is required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "30"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 30
	}

	offset := (page - 1) * pageSize

	history, total, err := h.fundRepo.GetHistoryNav(c.Request.Context(), code, offset, pageSize)
	if err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, ListResponse{
		Total: total,
		Items: history,
	})
}

// GetFundRealtime 获取基金实时估值
// @Summary 获取基金实时估值
// @Description 获取指定基金的实时估值数据
// @Tags funds
// @Produce json
// @Param code path string true "基金代码"
// @Success 200 {object} Response
// @Router /api/v1/funds/:code/realtime [get]
func (h *FundHandler) GetFundRealtime(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		BadRequest(c, "fund code is required")
		return
	}

	estimation, err := h.crawler.GetRealTimeEstimation(c.Request.Context(), code)
	if err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, estimation)
}
