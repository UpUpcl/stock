package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// TableName 持仓表名
const PositionTableName = "positions"

// Position 持仓模型
type Position struct {
	ID             int64           `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID         int64           `json:"user_id" gorm:"uniqueIndex:idx_user_fund;index;not null"`
	FundCode       string          `json:"fund_code" gorm:"uniqueIndex:idx_user_fund;size:10;not null"`
	Units          decimal.Decimal `json:"units" gorm:"type:decimal(12,4);not null"`
	CostAmount     decimal.Decimal `json:"cost_amount" gorm:"type:decimal(12,2);not null"`
	CurrentNAV     decimal.Decimal `json:"current_nav" gorm:"type:decimal(10,4)"`
	CurrentValue   decimal.Decimal `json:"current_value" gorm:"type:decimal(12,2)"`
	ProfitLoss     decimal.Decimal `json:"profit_loss" gorm:"type:decimal(12,2)"`
	ProfitLossRate decimal.Decimal `json:"profit_loss_rate" gorm:"type:decimal(8,4)"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`

	// 关联
	User *User `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Fund *Fund `json:"fund,omitempty" gorm:"foreignKey:FundCode;references:FundCode"`
}

// TableName 指定表名
func (Position) TableName() string {
	return PositionTableName
}

// UpdateCurrentValue 更新当前价值和收益
func (p *Position) UpdateCurrentValue(nav decimal.Decimal) {
	p.CurrentNAV = nav
	p.CurrentValue = p.Units.Mul(nav)

	if p.CostAmount.IsPositive() {
		p.ProfitLoss = p.CurrentValue.Sub(p.CostAmount)
		p.ProfitLossRate = p.ProfitLoss.Div(p.CostAmount).Mul(decimal.NewFromInt(100))
	}
}

// PositionSummary 持仓摘要 (用于API返回)
type PositionSummary struct {
	FundCode       string          `json:"fund_code"`
	FundName       string          `json:"fund_name"`
	FundType       string          `json:"fund_type"`
	Units          decimal.Decimal `json:"units"`
	CostAmount     decimal.Decimal `json:"cost_amount"`
	CurrentNAV     decimal.Decimal `json:"current_nav"`
	CurrentValue   decimal.Decimal `json:"current_value"`
	ProfitLoss     decimal.Decimal `json:"profit_loss"`
	ProfitLossRate decimal.Decimal `json:"profit_loss_rate"`
	DayGrowth      decimal.Decimal `json:"day_growth"`
}
