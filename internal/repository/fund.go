package repository

import (
	"context"
	"daily/stock/internal/models"
)

// FundRepository 基金数据访问
type FundRepository struct {
	repo *Repository
}

// NewFundRepository 创建基金Repository
func NewFundRepository(repo *Repository) *FundRepository {
	return &FundRepository{repo: repo}
}

// Create 创建基金
func (r *FundRepository) Create(ctx context.Context, fund *models.Fund) error {
	return r.repo.WithContext(ctx).Create(fund).Error
}

// FindByCode 根据代码查找基金
func (r *FundRepository) FindByCode(ctx context.Context, code string) (*models.Fund, error) {
	var fund models.Fund
	err := r.repo.WithContext(ctx).Where("fund_code = ?", code).First(&fund).Error
	if err != nil {
		return nil, err
	}
	return &fund, nil
}

// Update 更新基金
func (r *FundRepository) Update(ctx context.Context, fund *models.Fund) error {
	return r.repo.WithContext(ctx).Save(fund).Error
}

// UpdateNAV 更新基金净值
func (r *FundRepository) UpdateNAV(ctx context.Context, code string, nav, accumulatedNav, dayGrowth float64, navDate string) error {
	return r.repo.WithContext(ctx).Model(&models.Fund{}).
		Where("fund_code = ?", code).
		Updates(map[string]interface{}{
			"nav":             nav,
			"accumulated_nav": accumulatedNav,
			"day_growth":      dayGrowth,
			"nav_date":        navDate,
		}).Error
}

// List 列出基金
func (r *FundRepository) List(ctx context.Context, offset, limit int) ([]models.Fund, int64, error) {
	var funds []models.Fund
	var total int64

	db := r.repo.WithContext(ctx).Model(&models.Fund{})

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.Offset(offset).Limit(limit).Find(&funds).Error
	return funds, total, err
}

// Search 搜索基金
func (r *FundRepository) Search(ctx context.Context, keyword string, offset, limit int) ([]models.Fund, int64, error) {
	var funds []models.Fund
	var total int64

	db := r.repo.WithContext(ctx).Model(&models.Fund{}).
		Where("fund_code LIKE ? OR fund_name LIKE ?", "%"+keyword+"%", "%"+keyword+"%")

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.Offset(offset).Limit(limit).Find(&funds).Error
	return funds, total, err
}

// GetCodes 获取所有基金代码
func (r *FundRepository) GetCodes(ctx context.Context) ([]string, error) {
	var codes []string
	err := r.repo.WithContext(ctx).Model(&models.Fund{}).
		Pluck("fund_code", &codes).Error
	return codes, err
}

// CreateHistoryNav 创建历史净值记录
func (r *FundRepository) CreateHistoryNav(ctx context.Context, nav *models.FundHistoryNav) error {
	// 使用 FirstOrCreate 避免重复
	return r.repo.WithContext(ctx).
		Where("fund_code = ? AND nav_date = ?", nav.FundCode, nav.NAVDate).
		FirstOrCreate(nav).Error
}

// GetHistoryNav 获取历史净值
func (r *FundRepository) GetHistoryNav(ctx context.Context, code string, offset, limit int) ([]models.FundHistoryNav, int64, error) {
	var navs []models.FundHistoryNav
	var total int64

	db := r.repo.WithContext(ctx).Model(&models.FundHistoryNav{}).
		Where("fund_code = ?", code).
		Order("nav_date DESC")

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.Offset(offset).Limit(limit).Find(&navs).Error
	return navs, total, err
}

// GetLatestNav 获取最新净值
func (r *FundRepository) GetLatestNav(ctx context.Context, code string) (*models.FundHistoryNav, error) {
	var nav models.FundHistoryNav
	err := r.repo.WithContext(ctx).
		Where("fund_code = ?", code).
		Order("nav_date DESC").
		First(&nav).Error
	if err != nil {
		return nil, err
	}
	return &nav, nil
}

// BatchCreateFunds 批量创建基金
func (r *FundRepository) BatchCreateFunds(ctx context.Context, funds []models.Fund) error {
	return r.repo.WithContext(ctx).Create(&funds).Error
}

// BatchCreateHistoryNav 批量创建历史净值
func (r *FundRepository) BatchCreateHistoryNav(ctx context.Context, navs []models.FundHistoryNav) error {
	return r.repo.WithContext(ctx).Create(&navs).Error
}
