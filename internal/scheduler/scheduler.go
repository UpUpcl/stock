package scheduler

import (
	"context"
	"daily/stock/internal/config"
	"daily/stock/internal/crawler"
	"daily/stock/internal/models"
	"daily/stock/internal/repository"
	"daily/stock/internal/service"
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

// Scheduler 定时任务调度器
type Scheduler struct {
	cron           *cron.Cron
	cfg            *config.CronConfig
	crawlerService *crawler.Service
	posService     *service.PositionService
	fundRepo       *repository.FundRepository
	posRepo        *repository.PositionRepository
	logger         *zap.Logger
}

// NewScheduler 创建调度器
func NewScheduler(
	cfg *config.CronConfig,
	crawlerService *crawler.Service,
	posService *service.PositionService,
	fundRepo *repository.FundRepository,
	posRepo *repository.PositionRepository,
	logger *zap.Logger,
) *Scheduler {
	return &Scheduler{
		cron:           cron.New(cron.WithSeconds()),
		cfg:            cfg,
		crawlerService: crawlerService,
		posService:     posService,
		fundRepo:       fundRepo,
		posRepo:        posRepo,
		logger:         logger,
	}
}

// Start 启动调度器
func (s *Scheduler) Start() error {
	// 盘中每分钟更新实时估值
	if _, err := s.cron.AddFunc(s.cfg.RealtimeNavUpdate, s.updateRealtimeNAV); err != nil {
		return fmt.Errorf("failed to schedule realtime NAV update: %w", err)
	}

	// 每天晚上8点更新昨日净值
	if _, err := s.cron.AddFunc(s.cfg.DailyNavUpdate, s.updateDailyNAV); err != nil {
		return fmt.Errorf("failed to schedule daily NAV update: %w", err)
	}

	// 每天晚上9点更新历史净值
	if _, err := s.cron.AddFunc(s.cfg.HistoryNavUpdate, s.updateHistoryNAV); err != nil {
		return fmt.Errorf("failed to schedule history NAV update: %w", err)
	}

	s.cron.Start()
	s.logger.Info("scheduler started")
	return nil
}

// Stop 停止调度器
func (s *Scheduler) Stop() {
	s.cron.Stop()
	s.logger.Info("scheduler stopped")
}

// updateRealtimeNAS 更新实时估值
func (s *Scheduler) updateRealtimeNAV() {
	ctx := context.Background()
	startTime := time.Now()

	s.logger.Info("starting realtime NAV update")

	// 获取所有有持仓的基金代码
	codes, err := s.getActiveFundCodes(ctx)
	if err != nil {
		s.logger.Error("failed to get active fund codes", zap.Error(err))
		return
	}

	if len(codes) == 0 {
		s.logger.Debug("no active funds to update")
		return
	}

	s.logger.Info("fetching realtime NAV", zap.Int("count", len(codes)))

	// 并发获取实时估值
	estimations, err := s.crawlerService.BatchGetRealTimeEstimationWithConcurrency(ctx, codes, 5)
	if err != nil {
		s.logger.Error("failed to fetch realtime NAV", zap.Error(err))
		return
	}

	// 更新数据库
	successCount := 0
	for code, estimation := range estimations {
		if err := s.processRealtimeEstimation(ctx, code, estimation); err != nil {
			s.logger.Error("failed to process realtime estimation",
				zap.String("fund_code", code),
				zap.Error(err))
			continue
		}
		successCount++
	}

	duration := time.Since(startTime)
	s.logger.Info("realtime NAV update completed",
		zap.Int("total", len(codes)),
		zap.Int("success", successCount),
		zap.Duration("duration", duration))
}

// updateDailyNAV 更新昨日净值
func (s *Scheduler) updateDailyNAV() {
	ctx := context.Background()
	startTime := time.Now()

	s.logger.Info("starting daily NAV update")

	// 获取所有基金代码
	codes, err := s.fundRepo.GetCodes(ctx)
	if err != nil {
		s.logger.Error("failed to get fund codes", zap.Error(err))
		return
	}

	s.logger.Info("fetching daily NAV", zap.Int("count", len(codes)))

	// 获取每个基金的最新净值
	successCount := 0
	for _, code := range codes {
		estimation, err := s.crawlerService.GetRealTimeEstimation(ctx, code)
		if err != nil {
			s.logger.Warn("failed to fetch estimation",
				zap.String("fund_code", code),
				zap.Error(err))
			continue
		}

		if err := s.processDailyNAV(ctx, code, estimation); err != nil {
			s.logger.Error("failed to process daily NAV",
				zap.String("fund_code", code),
				zap.Error(err))
			continue
		}
		successCount++

		// 请求间隔
		time.Sleep(200 * time.Millisecond)
	}

	duration := time.Since(startTime)
	s.logger.Info("daily NAV update completed",
		zap.Int("total", len(codes)),
		zap.Int("success", successCount),
		zap.Duration("duration", duration))
}

// updateHistoryNAV 更新历史净值
func (s *Scheduler) updateHistoryNAV() {
	ctx := context.Background()
	startTime := time.Now()

	s.logger.Info("starting history NAV update")

	// 获取所有基金代码
	codes, err := s.fundRepo.GetCodes(ctx)
	if err != nil {
		s.logger.Error("failed to get fund codes", zap.Error(err))
		return
	}

	s.logger.Info("fetching history NAV", zap.Int("count", len(codes)))

	// 获取历史净值（最近30天）
	successCount := 0
	for _, code := range codes {
		history, err := s.crawlerService.GetRealTimeEstimation(ctx, code)
		if err != nil {
			s.logger.Warn("failed to fetch history",
				zap.String("fund_code", code),
				zap.Error(err))
			continue
		}

		// 保存历史净值
		nav := &models.FundHistoryNav{
			FundCode: code,
			NAV:      history.YesterdayNAV,
			NAVDate:  startTime,
		}

		if err := s.fundRepo.CreateHistoryNav(ctx, nav); err != nil {
			s.logger.Warn("failed to save history NAV",
				zap.String("fund_code", code),
				zap.Error(err))
			continue
		}
		successCount++

		// 请求间隔
		time.Sleep(200 * time.Millisecond)
	}

	duration := time.Since(startTime)
	s.logger.Info("history NAV update completed",
		zap.Int("total", len(codes)),
		zap.Int("success", successCount),
		zap.Duration("duration", duration))
}

// getActiveFundCodes 获取有持仓的基金代码
func (s *Scheduler) getActiveFundCodes(ctx context.Context) ([]string, error) {
	// 获取所有有持仓的基金代码
	var codes []string

	// 简化实现，实际应该查询positions表获取有持仓的基金
	funds, _, err := s.fundRepo.List(ctx, 0, 1000)
	if err != nil {
		return nil, err
	}

	for _, fund := range funds {
		codes = append(codes, fund.FundCode)
	}

	return codes, nil
}

// processRealtimeEstimation 处理实时估值
func (s *Scheduler) processRealtimeEstimation(ctx context.Context, code string, estimation *models.FundRealtimeEstimation) error {
	// 解析增长率
	growthRate, err := crawler.ParseGrowthRate(estimation.EstGrowthRate)
	if err != nil {
		return err
	}

	// 更新基金信息
	if err := s.fundRepo.UpdateNAV(ctx, code,
		estimation.YesterdayNAV.InexactFloat64(),
		0, // 累计净值暂时为0
		growthRate.InexactFloat64(),
		estimation.NAVDate); err != nil {
		return err
	}

	// 更新持仓
	return s.posService.UpdatePositionNAV(ctx, code, estimation.EstNAV)
}

// processDailyNAV 处理每日净值
func (s *Scheduler) processDailyNAV(ctx context.Context, code string, estimation *models.FundRealtimeEstimation) error {
	// 解析增长率
	growthRate, err := crawler.ParseGrowthRate(estimation.EstGrowthRate)
	if err != nil {
		return err
	}

	// 更新基金信息
	if err := s.fundRepo.UpdateNAV(ctx, code,
		estimation.YesterdayNAV.InexactFloat64(),
		0, // 累计净值暂时为0
		growthRate.InexactFloat64(),
		estimation.NAVDate); err != nil {
		return err
	}

	// 保存历史净值记录
	navDate, err := crawler.ParseNAVDate(estimation.NAVDate)
	if err != nil {
		return err
	}

	history := &models.FundHistoryNav{
		FundCode: code,
		NAV:      estimation.YesterdayNAV,
		NAVDate:  navDate,
		DayGrowth: growthRate,
	}

	return s.fundRepo.CreateHistoryNav(ctx, history)
}

// TriggerUpdate 手动触发更新
func (s *Scheduler) TriggerUpdate() {
	s.updateRealtimeNAV()
}
