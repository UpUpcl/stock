package repository

import (
	"context"
	"daily/stock/internal/models"
)

// TransactionRepository 交易数据访问
type TransactionRepository struct {
	repo *Repository
}

// NewTransactionRepository 创建交易Repository
func NewTransactionRepository(repo *Repository) *TransactionRepository {
	return &TransactionRepository{repo: repo}
}

// Create 创建交易记录
func (r *TransactionRepository) Create(ctx context.Context, tx *models.Transaction) error {
	return r.repo.WithContext(ctx).Create(tx).Error
}

// FindByID 根据ID查找交易
func (r *TransactionRepository) FindByID(ctx context.Context, id int64) (*models.Transaction, error) {
	var transaction models.Transaction
	err := r.repo.WithContext(ctx).Preload("Fund").First(&transaction, id).Error
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

// Update 更新交易
func (r *TransactionRepository) Update(ctx context.Context, tx *models.Transaction) error {
	return r.repo.WithContext(ctx).Save(tx).Error
}

// Delete 删除交易
func (r *TransactionRepository) Delete(ctx context.Context, id int64) error {
	return r.repo.WithContext(ctx).Delete(&models.Transaction{}, id).Error
}

// ListByUser 获取用户交易列表
func (r *TransactionRepository) ListByUser(ctx context.Context, userID int64, offset, limit int) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	db := r.repo.WithContext(ctx).Model(&models.Transaction{}).
		Where("user_id = ?", userID).
		Preload("Fund").
		Order("transaction_date DESC, created_at DESC")

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.Offset(offset).Limit(limit).Find(&transactions).Error
	return transactions, total, err
}

// ListByUserAndFund 获取用户某只基金的交易列表
func (r *TransactionRepository) ListByUserAndFund(ctx context.Context, userID int64, fundCode string) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.repo.WithContext(ctx).
		Where("user_id = ? AND fund_code = ?", userID, fundCode).
		Order("transaction_date ASC").
		Find(&transactions).Error
	return transactions, err
}

// GetTotalCostByUserAndFund 获取用户某只基金的总成本
func (r *TransactionRepository) GetTotalCostByUserAndFund(ctx context.Context, userID int64, fundCode string) (float64, error) {
	var result struct {
		TotalAmount float64
		TotalUnits  float64
	}

	err := r.repo.WithContext(ctx).Model(&models.Transaction{}).
		Select("COALESCE(SUM(amount), 0) as total_amount, COALESCE(SUM(units), 0) as total_units").
		Where("user_id = ? AND fund_code = ? AND transaction_type = ?", userID, fundCode, models.TransactionTypeBuy).
		Scan(&result).Error

	return result.TotalAmount, err
}

// GetTotalUnitsByUserAndFund 获取用户某只基金的净持有份额
func (r *TransactionRepository) GetTotalUnitsByUserAndFund(ctx context.Context, userID int64, fundCode string) (float64, error) {
	var result struct {
		TotalUnits float64
	}

	err := r.repo.WithContext(ctx).Model(&models.Transaction{}).
		Select("COALESCE(SUM(CASE WHEN transaction_type = 'buy' THEN units ELSE -units END), 0) as total_units").
		Where("user_id = ? AND fund_code = ?", userID, fundCode).
		Scan(&result).Error

	return result.TotalUnits, err
}
