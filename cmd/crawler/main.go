package main

import (
	"context"
	"daily/stock/internal/config"
	"daily/stock/internal/crawler"
	"daily/stock/internal/models"
	"daily/stock/internal/repository"
	"fmt"
	"log"
	"os"
	"time"

	"go.uber.org/zap"
)

func main() {
	// 配置文件路径
	configPath := "configs/config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	// 加载配置
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化日志
	logger, err := zap.NewDevelopment()
	if err != nil {
		log.Fatalf("Failed to init logger: %v", err)
	}
	defer logger.Sync()

	// 初始化数据库
	repo, err := repository.New(&cfg.Database)
	if err != nil {
		logger.Fatal("Failed to init database", zap.Error(err))
	}
	defer repo.Close()

	// 初始化爬虫服务
	crawlerService := crawler.NewService(&cfg.Crawler, logger)

	// 执行一次完整的数据更新
	if err := runFullUpdate(context.Background(), crawlerService, repo, logger); err != nil {
		logger.Fatal("Failed to run full update", zap.Error(err))
	}

	logger.Info("Crawler service completed successfully")
}

// runFullUpdate 执行完整的数据更新
func runFullUpdate(ctx context.Context, crawlerService *crawler.Service, repo *repository.Repository, logger *zap.Logger) error {
	startTime := time.Now()

	// 1. 获取所有基金代码
	fundRepo := repository.NewFundRepository(repo)
	fundCodes, err := fundRepo.GetCodes(ctx)
	if err != nil {
		return fmt.Errorf("failed to get fund codes: %w", err)
	}

	if len(fundCodes) == 0 {
		logger.Info("No funds to update")
		return nil
	}

	logger.Info("Starting full update", zap.Int("fund_count", len(fundCodes)))

	// 2. 批量获取实时估值
	logger.Info("Fetching realtime estimations...")
	estimations, err := crawlerService.BatchGetRealTimeEstimationWithConcurrency(ctx, fundCodes, 10)
	if err != nil {
		return fmt.Errorf("failed to fetch estimations: %w", err)
	}

	logger.Info("Fetched estimations", zap.Int("count", len(estimations)))

	// 3. 更新基金数据
	successCount := 0
	for code, estimation := range estimations {
		if err := processFund(ctx, fundRepo, code, estimation); err != nil {
			logger.Warn("Failed to process fund",
				zap.String("fund_code", code),
				zap.Error(err))
			continue
		}
		successCount++
	}

	duration := time.Since(startTime)
	logger.Info("Full update completed",
		zap.Int("total", len(fundCodes)),
		zap.Int("success", successCount),
		zap.Duration("duration", duration))

	return nil
}

// processFund 处理单个基金的数据更新
func processFund(ctx context.Context, fundRepo *repository.FundRepository, code string, estimation *models.FundRealtimeEstimation) error {

	// 检查基金是否存在
	fund, err := fundRepo.FindByCode(ctx, code)
	if err != nil {
		// 基金不存在，创建新基金
		fund = &models.Fund{
			FundCode: code,
			FundName: estimation.Name,
		}
		if err := fundRepo.Create(ctx, fund); err != nil {
			return fmt.Errorf("failed to create fund: %w", err)
		}
	}

	// 解析增长率
	growthRate, err := crawler.ParseGrowthRate(estimation.EstGrowthRate)
	if err != nil {
		return fmt.Errorf("failed to parse growth rate: %w", err)
	}

	// 更新基金净值
	if err := fundRepo.UpdateNAV(ctx, code,
		estimation.YesterdayNAV.InexactFloat64(),
		0,
		growthRate.InexactFloat64(),
		estimation.NAVDate); err != nil {
		return fmt.Errorf("failed to update NAV: %w", err)
	}

	return nil
}
