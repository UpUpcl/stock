package repository

import (
	"context"
	"daily/stock/internal/models"
)

// PositionRepository 持仓数据访问
type PositionRepository struct {
	repo *Repository
}

// NewPositionRepository 创建持仓Repository
func NewPositionRepository(repo *Repository) *PositionRepository {
	return &PositionRepository{repo: repo}
}

// Create 创建持仓
func (r *PositionRepository) Create(ctx context.Context, position *models.Position) error {
	return r.repo.WithContext(ctx).Create(position).Error
}

// FindByUserAndFund 根据用户和基金查找持仓
func (r *PositionRepository) FindByUserAndFund(ctx context.Context, userID int64, fundCode string) (*models.Position, error) {
	var position models.Position
	err := r.repo.WithContext(ctx).
		Preload("Fund").
		Where("user_id = ? AND fund_code = ?", userID, fundCode).
		First(&position).Error
	if err != nil {
		return nil, err
	}
	return &position, nil
}

// Update 更新持仓
func (r *PositionRepository) Update(ctx context.Context, position *models.Position) error {
	return r.repo.WithContext(ctx).Save(position).Error
}

// UpdateNAV 更新持仓净值相关数据
func (r *PositionRepository) UpdateNAV(ctx context.Context, userID int64, fundCode string, nav float64) error {
	return r.repo.WithContext(ctx).Model(&models.Position{}).
		Where("user_id = ? AND fund_code = ?", userID, fundCode).
		Update("current_nav", nav).Error
}

// ListByUser 获取用户持仓列表
func (r *PositionRepository) ListByUser(ctx context.Context, userID int64) ([]models.Position, error) {
	var positions []models.Position
	err := r.repo.WithContext(ctx).
		Preload("Fund").
		Where("user_id = ?", userID).
		Order("id ASC").
		Find(&positions).Error
	return positions, err
}

// Delete 删除持仓
func (r *PositionRepository) Delete(ctx context.Context, id int64) error {
	return r.repo.WithContext(ctx).Delete(&models.Position{}, id).Error
}

// DeleteByUserAndFund 删除用户某只基金的持仓
func (r *PositionRepository) DeleteByUserAndFund(ctx context.Context, userID int64, fundCode string) error {
	return r.repo.WithContext(ctx).
		Where("user_id = ? AND fund_code = ?", userID, fundCode).
		Delete(&models.Position{}).Error
}

// GetUserFunds 获取用户持有的基金代码列表
func (r *PositionRepository) GetUserFunds(ctx context.Context, userID int64) ([]string, error) {
	var codes []string
	err := r.repo.WithContext(ctx).Model(&models.Position{}).
		Where("user_id = ?", userID).
		Pluck("fund_code", &codes).Error
	return codes, err
}

// UpdatePositionValue 更新持仓价值和收益
func (r *PositionRepository) UpdatePositionValue(ctx context.Context, position *models.Position) error {
	return r.repo.WithContext(ctx).Model(position).Updates(map[string]interface{}{
		"current_nav":      position.CurrentNAV,
		"current_value":    position.CurrentValue,
		"profit_loss":      position.ProfitLoss,
		"profit_loss_rate": position.ProfitLossRate,
	}).Error
}

// BatchUpdateNAV 批量更新持仓净值
func (r *PositionRepository) BatchUpdateNAV(ctx context.Context, fundCode string, nav float64) error {
	return r.repo.WithContext(ctx).Model(&models.Position{}).
		Where("fund_code = ?", fundCode).
		Update("current_nav", nav).Error
}

// ListByFundCode 获取指定基金的所有持仓
func (r *PositionRepository) ListByFundCode(ctx context.Context, fundCode string) ([]models.Position, error) {
	var positions []models.Position
	err := r.repo.WithContext(ctx).
		Where("fund_code = ?", fundCode).
		Find(&positions).Error
	return positions, err
}

// GetRepository 获取底层的Repository
func (r *PositionRepository) GetRepository() *Repository {
	return r.repo
}
