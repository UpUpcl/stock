package service

import (
	"context"
	"daily/stock/internal/models"
	"daily/stock/internal/repository"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

// PositionService 持仓服务
type PositionService struct {
	posRepo  *repository.PositionRepository
	fundRepo *repository.FundRepository
	logger   *zap.Logger
}

// NewPositionService 创建持仓服务
func NewPositionService(
	posRepo *repository.PositionRepository,
	fundRepo *repository.FundRepository,
	logger *zap.Logger,
) *PositionService {
	return &PositionService{
		posRepo:  posRepo,
		fundRepo: fundRepo,
		logger:   logger,
	}
}

// ListPositions 获取用户持仓列表
func (s *PositionService) ListPositions(ctx context.Context, userID int64) ([]models.PositionSummary, error) {
	positions, err := s.posRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	summaries := make([]models.PositionSummary, 0, len(positions))
	for _, pos := range positions {
		var fund *models.Fund
		if pos.Fund == nil {
			fund, _ = s.fundRepo.FindByCode(ctx, pos.FundCode)
		} else {
			fund = pos.Fund
		}

		fundName := ""
		fundType := ""
		dayGrowth := decimal.Zero
		if fund != nil {
			fundName = fund.FundName
			fundType = fund.FundType
			dayGrowth = fund.DayGrowth
		}

		summaries = append(summaries, models.PositionSummary{
			FundCode:       pos.FundCode,
			FundName:       fundName,
			FundType:       fundType,
			Units:          pos.Units,
			CostAmount:     pos.CostAmount,
			CurrentNAV:     pos.CurrentNAV,
			CurrentValue:   pos.CurrentValue,
			ProfitLoss:     pos.ProfitLoss,
			ProfitLossRate: pos.ProfitLossRate,
			DayGrowth:      dayGrowth,
		})
	}

	return summaries, nil
}

// GetPosition 获取单个持仓详情
func (s *PositionService) GetPosition(ctx context.Context, userID int64, fundCode string) (*models.Position, error) {
	position, err := s.posRepo.FindByUserAndFund(ctx, userID, fundCode)
	if err != nil {
		return nil, err
	}

	// 确保关联Fund数据
	if position.Fund == nil {
		fund, _ := s.fundRepo.FindByCode(ctx, fundCode)
		position.Fund = fund
	}

	return position, nil
}

// UpdatePositionNAV 更新持仓净值
func (s *PositionService) UpdatePositionNAV(ctx context.Context, fundCode string, nav decimal.Decimal) error {
	// 获取所有该基金的持仓
	posList, err := s.posRepo.ListByFundCode(ctx, fundCode)
	if err != nil {
		return err
	}

	// 更新每个持仓
	for _, pos := range posList {
		pos.UpdateCurrentValue(nav)
		if err := s.posRepo.UpdatePositionValue(ctx, &pos); err != nil {
			s.logger.Error("failed to update position value",
				zap.Int64("user_id", pos.UserID),
				zap.String("fund_code", fundCode),
				zap.Error(err))
		}
	}

	return nil
}

// GetUserFunds 获取用户持有的基金代码列表
func (s *PositionService) GetUserFunds(ctx context.Context, userID int64) ([]string, error) {
	return s.posRepo.GetUserFunds(ctx, userID)
}
