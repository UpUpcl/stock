package app

import (
	"context"
	"daily/stock/internal/ai"
	"daily/stock/internal/config"
	"daily/stock/internal/crawler"
	"daily/stock/internal/handler"
	"daily/stock/internal/repository"
	"daily/stock/internal/router"
	"daily/stock/internal/scheduler"
	"daily/stock/internal/service"
	"daily/stock/internal/websocket"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// App 应用程序
type App struct {
	cfg     *config.Config
	logger  *zap.Logger
	db      *repository.Repository
	redis   *redis.Client
	hub     *websocket.Hub
	server  *http.Server
	sched   *scheduler.Scheduler
}

// New 创建应用程序
func New(cfgPath string) (*App, error) {
	// 加载配置
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// 初始化日志
	logger, err := initLogger(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to init logger: %w", err)
	}

	// 初始化数据库
	db, err := repository.New(&cfg.Database)
	if err != nil {
		logger.Fatal("failed to init database", zap.Error(err))
	}

	// 自动迁移
	if err := db.AutoMigrate(); err != nil {
		logger.Fatal("failed to auto migrate", zap.Error(err))
	}

	// 初始化Redis
	redisClient := initRedis(cfg)

	// 初始化WebSocket Hub
	hub := websocket.NewHub(logger)

	// 初始化Repository
	userRepo := repository.NewUserRepository(db)
	fundRepo := repository.NewFundRepository(db)
	txRepo := repository.NewTransactionRepository(db)
	posRepo := repository.NewPositionRepository(db)

	// 初始化Service
	userService := service.NewUserService(userRepo, logger, cfg.JWT.Secret, cfg.JWT.ExpireDuration())
	crawlerService := crawler.NewService(&cfg.Crawler, logger)
	calcService := service.NewCalculatorService(posRepo, txRepo, fundRepo, logger)
	posService := service.NewPositionService(posRepo, fundRepo, logger)
	txService := service.NewTransactionService(txRepo, posRepo, fundRepo, logger,
		cfg.Trading.MinBuyAmount, cfg.Trading.MinSellUnits)

	// 初始化AI客户端
	aiClient, err := ai.NewClient(&cfg.AI)
	if err != nil {
		logger.Warn("failed to init AI client, using mock", zap.Error(err))
		aiClient = ai.NewMockClient()
	}

	aiService := ai.NewAdvisorService(aiClient, posRepo, fundRepo, calcService, redisClient, logger,
		cfg.AI.Cache.Enabled, cfg.AI.Cache.TTLDuration())

	// 初始化Scheduler
	sched := scheduler.NewScheduler(&cfg.Cron, crawlerService, posService, fundRepo, posRepo, logger)

	// 初始化Handler
	authHandler := handler.NewAuthHandler(userService)
	fundHandler := handler.NewFundHandler(fundRepo, crawlerService)
	txHandler := handler.NewTransactionHandler(txService)
	posHandler := handler.NewPositionHandler(posService)
	dashboardHandler := handler.NewDashboardHandler(calcService, aiService)

	// 设置路由
	authMiddleware := handler.AuthMiddleware(userService)
	r := router.SetupRouter(authHandler, fundHandler, txHandler, posHandler, dashboardHandler, authMiddleware)

	// 创建HTTP服务器
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	return &App{
		cfg:    cfg,
		logger: logger,
		db:     db,
		redis:  redisClient,
		hub:    hub,
		server: server,
		sched:  sched,
	}, nil
}

// Run 运行应用程序
func (a *App) Run() error {
	// 创建上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 启动WebSocket Hub
	go a.hub.Run(ctx)

	// 启动定时任务
	if err := a.sched.Start(); err != nil {
		return fmt.Errorf("failed to start scheduler: %w", err)
	}

	// 启动HTTP服务器
	go func() {
		a.logger.Info("server started",
			zap.Int("port", a.cfg.Server.Port),
			zap.String("mode", a.cfg.Server.Mode))
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			a.logger.Error("server error", zap.Error(err))
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	a.logger.Info("server shutting down...")

	// 优雅关闭
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	// 停止定时任务
	a.sched.Stop()

	// 关闭HTTP服务器
	if err := a.server.Shutdown(shutdownCtx); err != nil {
		a.logger.Error("server shutdown error", zap.Error(err))
	}

	// 关闭数据库
	a.db.Close()

	// 关闭Redis
	a.redis.Close()

	a.logger.Info("server stopped")
	return nil
}

// initLogger 初始化日志
func initLogger(cfg *config.Config) (*zap.Logger, error) {
	var logger *zap.Logger
	var err error

	if cfg.Log.Output == "file" {
		// 文件输出
		logger, err = zap.NewProduction()
	} else {
		// 控制台输出
		logger, err = zap.NewDevelopment()
	}

	if err != nil {
		return nil, err
	}

	return logger, nil
}

// initRedis 初始化Redis
func initRedis(cfg *config.Config) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
		PoolSize: cfg.Redis.PoolSize,
	})
}

// GetLogger 获取日志器
func (a *App) GetLogger() *zap.Logger {
	return a.logger
}

// GetHub 获取WebSocket Hub
func (a *App) GetHub() *websocket.Hub {
	return a.hub
}

// GetDB 获取数据库
func (a *App) GetDB() *repository.Repository {
	return a.db
}
