package service

import (
	"context"
	"daily/stock/internal/repository"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

// CalculatorService 收益计算服务
type CalculatorService struct {
	posRepo  *repository.PositionRepository
	txRepo   *repository.TransactionRepository
	fundRepo *repository.FundRepository
	logger   *zap.Logger
}

// NewCalculatorService 创建计算服务
func NewCalculatorService(
	posRepo *repository.PositionRepository,
	txRepo *repository.TransactionRepository,
	fundRepo *repository.FundRepository,
	logger *zap.Logger,
) *CalculatorService {
	return &CalculatorService{
		posRepo:  posRepo,
		txRepo:   txRepo,
		fundRepo: fundRepo,
		logger:   logger,
	}
}

// DashboardOverview 看板总览
type DashboardOverview struct {
	TotalAssets     decimal.Decimal `json:"total_assets"`
	TodayProfit     decimal.Decimal `json:"today_profit"`
	TodayProfitRate decimal.Decimal `json:"today_profit_rate"`
	TotalProfit     decimal.Decimal `json:"total_profit"`
	TotalProfitRate decimal.Decimal `json:"total_profit_rate"`
	PositionValue   decimal.Decimal `json:"position_value"`
	AvailableAmount decimal.Decimal `json:"available_amount"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// ProfitSummary 收益汇总
type ProfitSummary struct {
	CostAmount     decimal.Decimal `json:"cost_amount"`
	CurrentValue   decimal.Decimal `json:"current_value"`
	ProfitLoss     decimal.Decimal `json:"profit_loss"`
	ProfitLossRate decimal.Decimal `json:"profit_loss_rate"`
	TodayProfit    decimal.Decimal `json:"today_profit"`
}

// CalculateOverview 计算看板总览
func (s *CalculatorService) CalculateOverview(ctx context.Context, userID int64) (*DashboardOverview, error) {
	positions, err := s.posRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	overview := &DashboardOverview{
		UpdatedAt: time.Now(),
	}

	var totalCost decimal.Decimal
	var totalValue decimal.Decimal
	var todayProfit decimal.Decimal

	for _, pos := range positions {
		totalCost = totalCost.Add(pos.CostAmount)
		totalValue = totalValue.Add(pos.CurrentValue)

		// 计算今日收益 = 昨日价值 × 今日涨跌幅
		if pos.CurrentNAV.IsPositive() && !pos.Fund.DayGrowth.IsZero() {
			yesterdayValue := pos.CurrentValue.Div(decimal.NewFromInt(1).Add(pos.Fund.DayGrowth.Div(decimal.NewFromInt(100))))
			todayProfit = todayProfit.Add(pos.CurrentValue.Sub(yesterdayValue))
		}
	}

	overview.PositionValue = totalValue
	overview.TotalAssets = totalValue // 假设没有可用余额

	// 计算总收益
	overview.TotalProfit = totalValue.Sub(totalCost)
	if totalCost.IsPositive() {
		overview.TotalProfitRate = overview.TotalProfit.Div(totalCost).Mul(decimal.NewFromInt(100))
	}

	// 计算今日收益
	overview.TodayProfit = todayProfit
	if totalValue.IsPositive() {
		overview.TodayProfitRate = todayProfit.Div(totalValue).Mul(decimal.NewFromInt(100))
	}

	return overview, nil
}

// CalculateProfit 计算收益汇总
func (s *CalculatorService) CalculateProfit(ctx context.Context, userID int64) (*ProfitSummary, error) {
	positions, err := s.posRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	summary := &ProfitSummary{}

	for _, pos := range positions {
		summary.CostAmount = summary.CostAmount.Add(pos.CostAmount)
		summary.CurrentValue = summary.CurrentValue.Add(pos.CurrentValue)
	}

	summary.ProfitLoss = summary.CurrentValue.Sub(summary.CostAmount)
	if summary.CostAmount.IsPositive() {
		summary.ProfitLossRate = summary.ProfitLoss.Div(summary.CostAmount).Mul(decimal.NewFromInt(100))
	}

	// 计算今日收益
	todayProfit := decimal.Zero
	for _, pos := range positions {
		if pos.Fund != nil && !pos.Fund.DayGrowth.IsZero() {
			dayGrowthRate := pos.Fund.DayGrowth.Div(decimal.NewFromInt(100))
			todayProfit = todayProfit.Add(pos.CurrentValue.Mul(dayGrowthRate))
		}
	}
	summary.TodayProfit = todayProfit

	return summary, nil
}

// CalculateFundProfit 计算单个基金收益
func (s *CalculatorService) CalculateFundProfit(ctx context.Context, userID int64, fundCode string) (*ProfitSummary, error) {
	position, err := s.posRepo.FindByUserAndFund(ctx, userID, fundCode)
	if err != nil {
		return nil, err
	}

	summary := &ProfitSummary{
		CostAmount:   position.CostAmount,
		CurrentValue: position.CurrentValue,
	}

	summary.ProfitLoss = summary.CurrentValue.Sub(summary.CostAmount)
	if summary.CostAmount.IsPositive() {
		summary.ProfitLossRate = summary.ProfitLoss.Div(summary.CostAmount).Mul(decimal.NewFromInt(100))
	}

	// 获取基金日涨跌
	fund, err := s.fundRepo.FindByCode(ctx, fundCode)
	if err == nil && !fund.DayGrowth.IsZero() {
		dayGrowthRate := fund.DayGrowth.Div(decimal.NewFromInt(100))
		summary.TodayProfit = position.CurrentValue.Mul(dayGrowthRate)
	}

	return summary, nil
}

// RecalculatePositions 重新计算所有持仓
func (s *CalculatorService) RecalculatePositions(ctx context.Context, userID int64) error {
	positions, err := s.posRepo.ListByUser(ctx, userID)
	if err != nil {
		return err
	}

	for _, pos := range positions {
		fund, err := s.fundRepo.FindByCode(ctx, pos.FundCode)
		if err != nil {
			continue
		}

		pos.UpdateCurrentValue(fund.NAV)
		if err := s.posRepo.UpdatePositionValue(ctx, &pos); err != nil {
			s.logger.Error("failed to recalculate position",
				zap.Int64("user_id", userID),
				zap.String("fund_code", pos.FundCode),
				zap.Error(err))
		}
	}

	return nil
}
