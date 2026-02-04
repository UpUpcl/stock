package service

import (
	"context"
	"daily/stock/internal/models"
	"daily/stock/internal/repository"
	"errors"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// TransactionService 交易服务
type TransactionService struct {
	txRepo      *repository.TransactionRepository
	posRepo     *repository.PositionRepository
	fundRepo    *repository.FundRepository
	logger      *zap.Logger
	minBuyAmount  decimal.Decimal
	minSellUnits  decimal.Decimal
}

// NewTransactionService 创建交易服务
func NewTransactionService(
	txRepo *repository.TransactionRepository,
	posRepo *repository.PositionRepository,
	fundRepo *repository.FundRepository,
	logger *zap.Logger,
	minBuyAmount, minSellUnits float64,
) *TransactionService {
	return &TransactionService{
		txRepo:       txRepo,
		posRepo:      posRepo,
		fundRepo:     fundRepo,
		logger:       logger,
		minBuyAmount: decimal.NewFromFloat(minBuyAmount),
		minSellUnits: decimal.NewFromFloat(minSellUnits),
	}
}

// CreateTransactionRequest 创建交易请求
type CreateTransactionRequest struct {
	FundCode       string          `json:"fund_code" binding:"required"`
	TransactionType models.TransactionType `json:"transaction_type" binding:"required,oneof=buy sell"`
	Amount         decimal.Decimal `json:"amount" binding:"required,gt=0"`
	Units          decimal.Decimal `json:"units" binding:"required,gt=0"`
	NAV            decimal.Decimal `json:"nav" binding:"required,gt=0"`
	TransactionDate time.Time     `json:"transaction_date"`
}

// CreateTransaction 创建交易记录
func (s *TransactionService) CreateTransaction(ctx context.Context, userID int64, req *CreateTransactionRequest) (*models.Transaction, error) {
	// 验证基金是否存在
	fund, err := s.fundRepo.FindByCode(ctx, req.FundCode)
	if err != nil {
		return nil, errors.New("fund not found")
	}

	// 设置交易日期
	if req.TransactionDate.IsZero() {
		req.TransactionDate = time.Now()
	}

	// 创建交易记录
	transaction := &models.Transaction{
		UserID:         userID,
		FundCode:       req.FundCode,
		TransactionType: req.TransactionType,
		Amount:         req.Amount,
		Units:          req.Units,
		NAV:            req.NAV,
		TransactionDate: req.TransactionDate,
	}

	// 在事务中执行交易和持仓更新
	err = s.posRepo.GetRepository().Transaction(func(tx *gorm.DB) error {
		// 创建交易记录
		if err := tx.Create(transaction).Error; err != nil {
			return err
		}

		// 更新持仓
		return s.updatePosition(ctx, userID, req.FundCode, fund, transaction)
	})

	if err != nil {
		return nil, err
	}

	s.logger.Info("transaction created",
		zap.Int64("user_id", userID),
		zap.String("fund_code", req.FundCode),
		zap.String("type", string(req.TransactionType)),
		zap.String("amount", req.Amount.String()))

	return transaction, nil
}

// updatePosition 更新持仓
func (s *TransactionService) updatePosition(ctx context.Context, userID int64, fundCode string, fund *models.Fund, transaction *models.Transaction) error {
	position, err := s.posRepo.FindByUserAndFund(ctx, userID, fundCode)

	if err == nil {
		// 持仓已存在，更新
		if transaction.TransactionType == models.TransactionTypeBuy {
			// 买入：增加份额和成本
			position.Units = position.Units.Add(transaction.Units)
			position.CostAmount = position.CostAmount.Add(transaction.Amount)
		} else {
			// 卖出：减少份额和成本
			position.Units = position.Units.Sub(transaction.Units)

			// 按比例减少成本
			if position.Units.IsZero() {
				position.CostAmount = decimal.Zero
			} else {
				// 成本按份额比例减少
				costPerUnit := position.CostAmount.Div(position.Units.Add(transaction.Units))
				reducedCost := costPerUnit.Mul(transaction.Units)
				position.CostAmount = position.CostAmount.Sub(reducedCost)
			}
		}

		// 更新当前价值和收益
		position.UpdateCurrentValue(fund.NAV)

		// 如果份额为0，删除持仓
		if position.Units.IsZero() || position.Units.IsNegative() {
			return s.posRepo.DeleteByUserAndFund(ctx, userID, fundCode)
		}

		return s.posRepo.Update(ctx, position)
	}

	// 持仓不存在，创建新持仓
	if transaction.TransactionType == models.TransactionTypeSell {
		return errors.New("insufficient position for sell")
	}

	position = &models.Position{
		UserID:     userID,
		FundCode:   fundCode,
		Units:      transaction.Units,
		CostAmount: transaction.Amount,
		CurrentNAV: fund.NAV,
	}
	position.UpdateCurrentValue(fund.NAV)

	return s.posRepo.Create(ctx, position)
}

// GetTransaction 获取交易详情
func (s *TransactionService) GetTransaction(ctx context.Context, userID, id int64) (*models.Transaction, error) {
	transaction, err := s.txRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 验证权限
	if transaction.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	return transaction, nil
}

// ListTransactions 获取交易列表
func (s *TransactionService) ListTransactions(ctx context.Context, userID int64, page, pageSize int) ([]models.Transaction, int64, error) {
	offset := (page - 1) * pageSize
	return s.txRepo.ListByUser(ctx, userID, offset, pageSize)
}

// DeleteTransaction 删除交易记录
func (s *TransactionService) DeleteTransaction(ctx context.Context, userID, id int64) error {
	transaction, err := s.txRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// 验证权限
	if transaction.UserID != userID {
		return errors.New("unauthorized")
	}

	return s.txRepo.Delete(ctx, id)
}
