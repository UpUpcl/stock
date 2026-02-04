package models

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// TableName 基金表名
const (
	FundTableName        = "funds"
	FundNavHistoryTable  = "fund_nav_history"
)

// Fund 基金信息模型
type Fund struct {
	ID             int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	FundCode       string         `json:"fund_code" gorm:"uniqueIndex;size:10;not null"`
	FundName       string         `json:"fund_name" gorm:"size:100;not null"`
	FundType       string         `json:"fund_type" gorm:"size:20"`
	Company        string         `json:"company" gorm:"size:50"`
	NAV            decimal.Decimal `json:"nav" gorm:"type:decimal(10,4)"`
	AccumulatedNAV decimal.Decimal `json:"accumulated_nav" gorm:"type:decimal(10,4)"`
	DayGrowth      decimal.Decimal `json:"day_growth" gorm:"type:decimal(8,4)"`
	NAVDate        *time.Time     `json:"nav_date" gorm:"type:date"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName 指定表名
func (Fund) TableName() string {
	return FundTableName
}

// FundType 基金类型常量
const (
	FundTypeStock       = "股票型"
	FundTypeBond        = "债券型"
	FundTypeMixed       = "混合型"
	FundTypeIndex       = "指数型"
	FundTypeETF         = "ETF"
	FundTypeLOF         = "LOF"
	FundTypeMoneyMarket = "货币型"
	FundTypeQDII        = "QDII"
	FundTypeFOF         = "FOF"
)

// FundRealtimeEstimation 基金实时估值 (用于爬虫)
type FundRealtimeEstimation struct {
	FundCode   string          `json:"fundcode"`
	Name       string          `json:"name"`
	NAVDate    string          `json:"jzrq"`      // 净值日期
	YesterdayNAV decimal.Decimal `json:"dwjz"`    // 昨日单位净值
	EstNAV     decimal.Decimal `json:"gsz"`      // 估算值
	EstGrowthRate string       `json:"gszzl"`    // 估算增长率
	EstTime    string          `json:"gztime"`   // 估算时间
}

// FundHistoryNav 基金历史净值
type FundHistoryNav struct {
	ID             int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	FundCode       string         `json:"fund_code" gorm:"index:idx_fund_nav_date;size:10;not null"`
	NAV            decimal.Decimal `json:"nav" gorm:"type:decimal(10,4);not null"`
	AccumulatedNAV decimal.Decimal `json:"accumulated_nav" gorm:"type:decimal(10,4)"`
	DayGrowth      decimal.Decimal `json:"day_growth" gorm:"type:decimal(8,4)"`
	NAVDate        time.Time      `json:"nav_date" gorm:"type:date;index:idx_fund_nav_date;not null"`
	CreatedAt      time.Time      `json:"created_at"`
}

// TableName 指定表名
func (FundHistoryNav) TableName() string {
	return FundNavHistoryTable
}

// BeforeCreate GORM钩子
func (f *FundHistoryNav) BeforeCreate(tx *gorm.DB) error {
	// 检查是否已存在相同日期的记录
	var count int64
	if err := tx.Model(&FundHistoryNav{}).
		Where("fund_code = ? AND nav_date = ?", f.FundCode, f.NAVDate).
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return gorm.ErrDuplicatedKey
	}
	return nil
}
