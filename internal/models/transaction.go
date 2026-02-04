package models

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// TableName 交易表名
const TransactionTableName = "transactions"

// TransactionType 交易类型
type TransactionType string

const (
	TransactionTypeBuy  TransactionType = "buy"
	TransactionTypeSell TransactionType = "sell"
)

// Transaction 交易记录模型
type Transaction struct {
	ID             int64           `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID         int64           `json:"user_id" gorm:"index:idx_user_transaction;not null"`
	FundCode       string          `json:"fund_code" gorm:"index:idx_user_transaction;size:10;not null"`
	TransactionType TransactionType `json:"transaction_type" gorm:"size:10;not null"`
	Amount         decimal.Decimal `json:"amount" gorm:"type:decimal(12,2);not null"`
	Units          decimal.Decimal `json:"units" gorm:"type:decimal(12,4);not null"`
	NAV            decimal.Decimal `json:"nav" gorm:"type:decimal(10,4);not null"`
	Fee            decimal.Decimal `json:"fee" gorm:"type:decimal(10,2);default:0"`
	TransactionDate time.Time      `json:"transaction_date" gorm:"type:date;not null"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`

	// 关联
	User   *User  `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Fund   *Fund  `json:"fund,omitempty" gorm:"foreignKey:FundCode;references:FundCode"`
}

// TableName 指定表名
func (Transaction) TableName() string {
	return TransactionTableName
}

// BeforeCreate 创建前钩子
func (t *Transaction) BeforeCreate(tx *gorm.DB) error {
	// 计算手续费
	if t.Fee.IsZero() {
		t.Fee = t.calculateFee()
	}
	return nil
}

// calculateFee 计算手续费
func (t *Transaction) calculateFee() decimal.Decimal {
	// 这里可以配置不同的费率
	// 默认: 买入0.15%, 卖出0.5%
	var feeRate decimal.Decimal
	if t.TransactionType == TransactionTypeBuy {
		feeRate = decimal.NewFromFloat(0.0015) // 0.15%
	} else {
		feeRate = decimal.NewFromFloat(0.005) // 0.5%
	}
	return t.Amount.Mul(feeRate)
}
