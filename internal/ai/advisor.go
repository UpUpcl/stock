package ai

import (
	"context"
	"daily/stock/internal/repository"
	"daily/stock/internal/service"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

// AdvisorService AI投资顾问服务
type AdvisorService struct {
	client      AIClient
	posRepo     *repository.PositionRepository
	fundRepo    *repository.FundRepository
	calcService *service.CalculatorService
	redis       *redis.Client
	logger      *zap.Logger
	cacheEnabled bool
	cacheTTL     time.Duration
}

// NewAdvisorService 创建AI顾问服务
func NewAdvisorService(
	client AIClient,
	posRepo *repository.PositionRepository,
	fundRepo *repository.FundRepository,
	calcService *service.CalculatorService,
	redis *redis.Client,
	logger *zap.Logger,
	cacheEnabled bool,
	cacheTTL time.Duration,
) *AdvisorService {
	return &AdvisorService{
		client:       client,
		posRepo:      posRepo,
		fundRepo:     fundRepo,
		calcService:  calcService,
		redis:        redis,
		logger:       logger,
		cacheEnabled: cacheEnabled,
		cacheTTL:     cacheTTL,
	}
}

// GetInvestmentAdvice 获取投资建议
func (s *AdvisorService) GetInvestmentAdvice(ctx context.Context, userID int64) (*AdviceResponse, error) {
	// 检查缓存
	if s.cacheEnabled {
		cached, err := s.getCachedAdvice(ctx, userID)
		if err == nil && cached != nil {
			s.logger.Debug("using cached advice", zap.Int64("user_id", userID))
			return cached, nil
		}
	}

	// 收集持仓数据
	data, err := s.collectPortfolioData(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to collect portfolio data: %w", err)
	}

	// 调用AI获取建议
	response, err := s.client.GetAdvice(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("failed to get AI advice: %w", err)
	}

	// 缓存结果
	if s.cacheEnabled {
		if err := s.cacheAdvice(ctx, userID, response); err != nil {
			s.logger.Warn("failed to cache advice",
				zap.Int64("user_id", userID),
				zap.Error(err))
		}
	}

	return response, nil
}

// Chat 对话式问答
func (s *AdvisorService) Chat(ctx context.Context, userID int64, message string, includeContext bool) (string, error) {
	messages := []Message{
		{
			Role:    "system",
			Content: SystemPrompt,
		},
	}

	// 如果需要包含持仓上下文
	if includeContext {
		data, err := s.collectPortfolioData(ctx, userID)
		if err == nil {
			prompt := BuildChatPrompt(message, data)
			messages = append(messages, Message{
				Role:    "user",
				Content: prompt,
			})
		} else {
			messages = append(messages, Message{
				Role:    "user",
				Content: message,
			})
		}
	} else {
		messages = append(messages, Message{
			Role:    "user",
			Content: message,
		})
	}

	response, err := s.client.Chat(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("failed to chat: %w", err)
	}

	return response.Content, nil
}

// collectPortfolioData 收集持仓数据
func (s *AdvisorService) collectPortfolioData(ctx context.Context, userID int64) (*PortfolioData, error) {
	positions, err := s.posRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	data := &PortfolioData{
		UserID:    userID,
		Positions: []PositionSummary{},
	}

	typeMap := make(map[string]decimal.Decimal)

	for _, pos := range positions {
		// 获取基金信息
		fund, err := s.fundRepo.FindByCode(ctx, pos.FundCode)
		if err != nil {
			continue
		}

		// 计算收益率
		profitRate := decimal.Zero
		if pos.CostAmount.IsPositive() {
			profitRate = pos.ProfitLoss.Div(pos.CostAmount).Mul(decimal.NewFromInt(100))
		}

		summary := PositionSummary{
			FundCode:      pos.FundCode,
			FundName:      fund.FundName,
			FundType:      fund.FundType,
			Units:         pos.Units,
			CostAmount:    pos.CostAmount,
			CurrentValue:  pos.CurrentValue,
			ProfitLoss:    pos.ProfitLoss,
			ProfitRate:    profitRate,
			DayGrowth:     fund.DayGrowth,
		}
		data.Positions = append(data.Positions, summary)

		// 统计类型分布
		if fund.FundType != "" {
			typeMap[fund.FundType] = typeMap[fund.FundType].Add(pos.CurrentValue)
		}

		data.TotalCost = data.TotalCost.Add(pos.CostAmount)
		data.TotalValue = data.TotalValue.Add(pos.CurrentValue)
	}

	// 计算总收益
	data.TotalProfit = data.TotalValue.Sub(data.TotalCost)
	if data.TotalCost.IsPositive() {
		data.TotalProfitRate = data.TotalProfit.Div(data.TotalCost).Mul(decimal.NewFromInt(100))
	}

	// 构建类型分布
	for fundType, amount := range typeMap {
		ratio := decimal.Zero
		if data.TotalValue.IsPositive() {
			ratio = amount.Div(data.TotalValue).Mul(decimal.NewFromInt(100))
		}
		data.FundTypes = append(data.FundTypes, TypeDistribution{
			Type:   fundType,
			Amount: amount,
			Ratio:  ratio,
		})
	}

	// 评估风险等级
	data.RiskLevel = s.assessRiskLevel(data)

	return data, nil
}

// assessRiskLevel 评估风险等级
func (s *AdvisorService) assessRiskLevel(data *PortfolioData) string {
	stockRatio := decimal.Zero
	bondRatio := decimal.Zero
	mixedRatio := decimal.Zero

	for _, dist := range data.FundTypes {
		typeUpper := strings.ToUpper(dist.Type)
		if strings.Contains(typeUpper, "股票") || strings.Contains(typeUpper, "INDEX") {
			stockRatio = stockRatio.Add(dist.Ratio)
		} else if strings.Contains(typeUpper, "债券") {
			bondRatio = bondRatio.Add(dist.Ratio)
		} else if strings.Contains(typeUpper, "混合") {
			mixedRatio = mixedRatio.Add(dist.Ratio)
		}
	}

	// 根据股票型基金占比评估风险
	if stockRatio.GreaterThan(decimal.NewFromInt(60)) {
		return "高风险"
	} else if stockRatio.GreaterThan(decimal.NewFromInt(30)) {
		return "中等风险"
	}
	return "低风险"
}

// getCachedAdvice 获取缓存的建议
func (s *AdvisorService) getCachedAdvice(ctx context.Context, userID int64) (*AdviceResponse, error) {
	key := fmt.Sprintf("ai:advice:%d", userID)
	val, err := s.redis.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	// 这里简化处理，实际应该序列化/反序列化
	return &AdviceResponse{
		Summary: val,
	}, nil
}

// cacheAdvice 缓存建议
func (s *AdvisorService) cacheAdvice(ctx context.Context, userID int64, response *AdviceResponse) error {
	key := fmt.Sprintf("ai:advice:%d", userID)
	return s.redis.Set(ctx, key, response.Summary, s.cacheTTL).Err()
}
