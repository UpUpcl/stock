package crawler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"

	"daily/stock/internal/config"
	"daily/stock/internal/models"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

// TTJJCrawler 天天基金爬虫
type TTJJCrawler struct {
	cfg    *config.TTJJConfig
	logger *zap.Logger
	client *http.Client
}

// NewTTJJCrawler 创建天天基金爬虫实例
func NewTTJJCrawler(cfg *config.TTJJConfig, logger *zap.Logger) *TTJJCrawler {
	return &TTJJCrawler{
		cfg: cfg,
		logger: logger,
		client: &http.Client{
			Timeout: cfg.TimeoutDuration(),
		},
	}
}

// FetchRealTimeEstimation 获取基金实时估值
func (c *TTJJCrawler) FetchRealTimeEstimation(ctx context.Context, fundCode string) (*models.FundRealtimeEstimation, error) {
	url := fmt.Sprintf(c.cfg.RealtimeURL, fundCode, time.Now().UnixMilli())

	c.logger.Debug("fetching real-time estimation",
		zap.String("fund_code", fundCode),
		zap.String("url", url))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body failed: %w", err)
	}

	// 使用正则表达式提取JSON数据
	// 返回格式: var fundgz = {...};
	re := regexp.MustCompile(`\{.*\}`)
	match := re.FindString(string(body))
	if match == "" {
		return nil, fmt.Errorf("no valid JSON found in response")
	}

	var estimation models.FundRealtimeEstimation
	if err := json.Unmarshal([]byte(match), &estimation); err != nil {
		return nil, fmt.Errorf("parse JSON failed: %w", err)
	}

	c.logger.Debug("fetched real-time estimation",
		zap.String("fund_code", fundCode),
		zap.String("name", estimation.Name),
		zap.String("est_growth_rate", estimation.EstGrowthRate))

	return &estimation, nil
}

// FetchFundDetail 获取基金详情
func (c *TTJJCrawler) FetchFundDetail(ctx context.Context, fundCode string) (*models.Fund, error) {
	// 基金详情API
	// http://fundf10.eastmoney.com/F10DataApi.aspx?type=lsjz&code=519674&page=1&per=1&rt={timestamp}
	url := fmt.Sprintf("%s?type=lsjz&code=%s&page=1&per=1&rt=%d",
		c.cfg.DetailURL, fundCode, time.Now().UnixMilli())

	c.logger.Debug("fetching fund detail",
		zap.String("fund_code", fundCode),
		zap.String("url", url))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	_, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body failed: %w", err)
	}

	// 解析响应数据并构建基金信息
	// 这里简化处理，实际需要解析HTML或JSON响应
	fund := &models.Fund{
		FundCode: fundCode,
		// 其他字段需要从API响应中解析
	}

	return fund, nil
}

// FetchHistoryNAV 获取基金历史净值
func (c *TTJJCrawler) FetchHistoryNAV(ctx context.Context, fundCode string, days int) ([]models.FundHistoryNav, error) {
	// 历史净值API
	// http://fund.eastmoney.com/f10/F10DataApi.aspx?type=lsjz&code=519674&page=1&per=20&rt={timestamp}
	url := fmt.Sprintf("%s?type=lsjz&code=%s&page=1&per=%d&rt=%d",
		c.cfg.HistoryURL, fundCode, days, time.Now().UnixMilli())

	c.logger.Debug("fetching history NAV",
		zap.String("fund_code", fundCode),
		zap.Int("days", days),
		zap.String("url", url))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http status code: %d", resp.StatusCode)
	}

	_, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body failed: %w", err)
	}

	// 解析历史净值数据
	// 这里需要根据实际API响应格式进行解析
	// 暂时返回空数组
	return []models.FundHistoryNav{}, nil
}

// BatchFetchRealTimeEstimation 批量获取实时估值
func (c *TTJJCrawler) BatchFetchRealTimeEstimation(ctx context.Context, fundCodes []string) (map[string]*models.FundRealtimeEstimation, error) {
	results := make(map[string]*models.FundRealtimeEstimation)

	for _, code := range fundCodes {
		estimation, err := c.FetchRealTimeEstimation(ctx, code)
		if err != nil {
			c.logger.Warn("failed to fetch estimation",
				zap.String("fund_code", code),
				zap.Error(err))
			continue
		}
		results[code] = estimation

		// 请求间隔，避免被反爬
		time.Sleep(c.cfg.RequestIntervalDuration())
	}

	return results, nil
}

// ParseGrowthRate 解析增长率字符串
// 输入: "+1.23%", "-0.45%"
// 输出: 1.23, -0.45
func ParseGrowthRate(rateStr string) (decimal.Decimal, error) {
	// 移除百分号
	re := regexp.MustCompile(`[+-]?\d+\.?\d*`)
	match := re.FindString(rateStr)
	if match == "" {
		return decimal.Zero, fmt.Errorf("invalid growth rate format: %s", rateStr)
	}

	return decimal.NewFromString(match)
}

// ParseNAVDate 解析净值日期
// 输入: "2020-05-14"
// 输出: time.Time
func ParseNAVDate(dateStr string) (time.Time, error) {
	return time.Parse("2006-01-02", dateStr)
}
