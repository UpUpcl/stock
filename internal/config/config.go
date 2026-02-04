package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config 应用配置
type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	Database  DatabaseConfig  `mapstructure:"database"`
	Redis     RedisConfig     `mapstructure:"redis"`
	JWT       JWTConfig       `mapstructure:"jwt"`
	Log       LogConfig       `mapstructure:"log"`
	WebSocket WebSocketConfig `mapstructure:"websocket"`
	Cron      CronConfig      `mapstructure:"cron"`
	Crawler   CrawlerConfig   `mapstructure:"crawler"`
	Cache     CacheConfig     `mapstructure:"cache"`
	AI        AIConfig        `mapstructure:"ai"`
	Trading   TradingConfig   `mapstructure:"trading"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port         int `mapstructure:"port"`
	Mode         string `mapstructure:"mode"`
	ReadTimeout  int `mapstructure:"read_timeout"`
	WriteTimeout int `mapstructure:"write_timeout"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	DBName          string `mapstructure:"dbname"`
	SSLMode         string `mapstructure:"sslmode"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
}

// DSN 返回数据库连接字符串
func (c *DatabaseConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

// Addr 返回Redis地址
func (c *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret      string `mapstructure:"secret"`
	ExpireHours int    `mapstructure:"expire_hours"`
}

// ExpireDuration 返回过期时间
func (c *JWTConfig) ExpireDuration() time.Duration {
	return time.Duration(c.ExpireHours) * time.Hour
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `mapstructure:"level"`
	Output     string `mapstructure:"output"`
	FilePath   string `mapstructure:"file_path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxAge     int    `mapstructure:"max_age"`
	MaxBackups int    `mapstructure:"max_backups"`
}

// WebSocketConfig WebSocket配置
type WebSocketConfig struct {
	WriteWait  int `mapstructure:"write_wait"`
	ReadWait   int `mapstructure:"read_wait"`
	PingPeriod int `mapstructure:"ping_period"`
}

// WriteWaitDuration 返回写入等待时间
func (c *WebSocketConfig) WriteWaitDuration() time.Duration {
	return time.Duration(c.WriteWait) * time.Second
}

// ReadWaitDuration 返回读取等待时间
func (c *WebSocketConfig) ReadWaitDuration() time.Duration {
	return time.Duration(c.ReadWait) * time.Second
}

// PingPeriodDuration 返回心跳间隔
func (c *WebSocketConfig) PingPeriodDuration() time.Duration {
	return time.Duration(c.PingPeriod) * time.Second
}

// CronConfig 定时任务配置
type CronConfig struct {
	RealtimeNavUpdate string `mapstructure:"realtime_nav_update"`
	DailyNavUpdate    string `mapstructure:"daily_nav_update"`
	HistoryNavUpdate  string `mapstructure:"history_nav_update"`
}

// CrawlerConfig 爬虫配置
type CrawlerConfig struct {
	TTJJ TTJJConfig `mapstructure:"ttjj"`
}

// TTJJConfig 天天基金配置
type TTJJConfig struct {
	RealtimeURL      string `mapstructure:"realtime_url"`
	DetailURL        string `mapstructure:"detail_url"`
	HistoryURL       string `mapstructure:"history_url"`
	Timeout          int    `mapstructure:"timeout"`
	MaxRetry         int    `mapstructure:"max_retry"`
	RequestInterval  int    `mapstructure:"request_interval"`
}

// TimeoutDuration 返回超时时间
func (c *TTJJConfig) TimeoutDuration() time.Duration {
	return time.Duration(c.Timeout) * time.Millisecond
}

// RequestIntervalDuration 返回请求间隔
func (c *TTJJConfig) RequestIntervalDuration() time.Duration {
	return time.Duration(c.RequestInterval) * time.Millisecond
}

// CacheConfig 缓存配置
type CacheConfig struct {
	RealtimeNavTTL  int `mapstructure:"realtime_nav_ttl"`
	FundInfoTTL     int `mapstructure:"fund_info_ttl"`
	UserPositionTTL int `mapstructure:"user_position_ttl"`
}

// AIConfig AI配置
type AIConfig struct {
	Provider string        `mapstructure:"provider"`
	OpenAI   OpenAIConfig  `mapstructure:"openai"`
	Doubao   DoubaoConfig  `mapstructure:"doubao"`
	Qwen     QwenConfig    `mapstructure:"qwen"`
	Cache    AICacheConfig `mapstructure:"cache"`
}

// OpenAIConfig OpenAI配置
type OpenAIConfig struct {
	APIKey      string  `mapstructure:"api_key"`
	BaseURL     string  `mapstructure:"base_url"`
	Model       string  `mapstructure:"model"`
	MaxTokens   int     `mapstructure:"max_tokens"`
	Temperature float64 `mapstructure:"temperature"`
}

// DoubaoConfig 豆包配置
type DoubaoConfig struct {
	APIKey   string `mapstructure:"api_key"`
	Endpoint string `mapstructure:"endpoint"`
	Model    string `mapstructure:"model"`
}

// QwenConfig 通义千问配置
type QwenConfig struct {
	APIKey   string `mapstructure:"api_key"`
	Endpoint string `mapstructure:"endpoint"`
	Model    string `mapstructure:"model"`
}

// AICacheConfig AI缓存配置
type AICacheConfig struct {
	Enabled bool `mapstructure:"enabled"`
	TTL     int  `mapstructure:"ttl"`
}

// TTLDuration 返回缓存过期时间
func (c *AICacheConfig) TTLDuration() time.Duration {
	return time.Duration(c.TTL) * time.Second
}

// TradingConfig 交易配置
type TradingConfig struct {
	DefaultBuyFeeRate  float64 `mapstructure:"default_buy_fee_rate"`
	DefaultSellFeeRate float64 `mapstructure:"default_sell_fee_rate"`
	MinBuyAmount       float64 `mapstructure:"min_buy_amount"`
	MinSellUnits       float64 `mapstructure:"min_sell_units"`
}

// Load 加载配置文件
func Load(configPath string) (*Config, error) {
	v := viper.New()

	// 设置配置文件
	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")

	// 读取环境变量
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// 读取配置文件
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &config, nil
}
