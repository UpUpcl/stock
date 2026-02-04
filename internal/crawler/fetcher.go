package crawler

import (
	"context"
	"daily/stock/internal/config"
	"daily/stock/internal/models"
	"sync"

	"go.uber.org/zap"
)

// Fetcher 统一数据抓取接口
type Fetcher interface {
	FetchRealTimeEstimation(ctx context.Context, fundCode string) (*models.FundRealtimeEstimation, error)
	FetchFundDetail(ctx context.Context, fundCode string) (*models.Fund, error)
	FetchHistoryNAV(ctx context.Context, fundCode string, days int) ([]models.FundHistoryNav, error)
	BatchFetchRealTimeEstimation(ctx context.Context, fundCodes []string) (map[string]*models.FundRealtimeEstimation, error)
}

// Service 爬虫服务
type Service struct {
	ttjj   *TTJJCrawler
	logger *zap.Logger
	cfg    *config.CrawlerConfig
}

// NewService 创建爬虫服务
func NewService(cfg *config.CrawlerConfig, logger *zap.Logger) *Service {
	return &Service{
		ttjj:   NewTTJJCrawler(&cfg.TTJJ, logger),
		logger: logger,
		cfg:    cfg,
	}
}

// GetRealTimeEstimation 获取实时估值
func (s *Service) GetRealTimeEstimation(ctx context.Context, fundCode string) (*models.FundRealtimeEstimation, error) {
	return s.ttjj.FetchRealTimeEstimation(ctx, fundCode)
}

// BatchGetRealTimeEstimation 批量获取实时估值
func (s *Service) BatchGetRealTimeEstimation(ctx context.Context, fundCodes []string) (map[string]*models.FundRealtimeEstimation, error) {
	return s.ttjj.BatchFetchRealTimeEstimation(ctx, fundCodes)
}

// BatchGetRealTimeEstimationWithConcurrency 并发批量获取实时估值
func (s *Service) BatchGetRealTimeEstimationWithConcurrency(ctx context.Context, fundCodes []string, concurrency int) (map[string]*models.FundRealtimeEstimation, error) {
	results := make(map[string]*models.FundRealtimeEstimation)
	var mu sync.Mutex
	var wg sync.WaitGroup

	// 创建任务通道
	tasks := make(chan string, len(fundCodes))
	for _, code := range fundCodes {
		tasks <- code
	}
	close(tasks)

	// 启动worker
	workers := concurrency
	if workers > len(fundCodes) {
		workers = len(fundCodes)
	}

	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for code := range tasks {
				estimation, err := s.ttjj.FetchRealTimeEstimation(ctx, code)
				if err != nil {
					s.logger.Warn("failed to fetch estimation",
						zap.String("fund_code", code),
						zap.Error(err))
					continue
				}

				mu.Lock()
				results[code] = estimation
				mu.Unlock()

				// 请求间隔
				// time.Sleep(s.cfg.TTJJ.RequestIntervalDuration())
			}
		}()
	}

	wg.Wait()
	return results, nil
}
