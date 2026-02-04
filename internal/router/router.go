package router

import (
	"daily/stock/internal/handler"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由
func SetupRouter(
	authHandler *handler.AuthHandler,
	fundHandler *handler.FundHandler,
	txHandler *handler.TransactionHandler,
	posHandler *handler.PositionHandler,
	dashboardHandler *handler.DashboardHandler,
	authMiddleware gin.HandlerFunc,
) *gin.Engine {
	r := gin.Default()

	// CORS中间件
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1
	v1 := r.Group("/api/v1")
	{
		// 认证相关
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// 用户相关 (需要认证)
		user := v1.Group("/user")
		user.Use(authMiddleware)
		{
			user.GET("/profile", authHandler.GetProfile)
		}

		// 基金相关 (公开访问)
		funds := v1.Group("/funds")
		{
			funds.GET("", fundHandler.ListFunds)
			funds.GET("/search", fundHandler.SearchFunds)
			funds.GET("/:code", fundHandler.GetFund)
			funds.GET("/:code/history", fundHandler.GetFundHistory)
			funds.GET("/:code/realtime", fundHandler.GetFundRealtime)
		}

		// 交易相关 (需要认证)
		transactions := v1.Group("/transactions")
		transactions.Use(authMiddleware)
		{
			transactions.GET("", txHandler.ListTransactions)
			transactions.POST("", txHandler.CreateTransaction)
			transactions.GET("/:id", txHandler.GetTransaction)
			transactions.DELETE("/:id", txHandler.DeleteTransaction)
		}

		// 持仓相关 (需要认证)
		positions := v1.Group("/positions")
		positions.Use(authMiddleware)
		{
			positions.GET("", posHandler.ListPositions)
			positions.GET("/:code", posHandler.GetPosition)
		}

		// 看板相关 (需要认证)
		dashboard := v1.Group("/dashboard")
		dashboard.Use(authMiddleware)
		{
			dashboard.GET("/overview", dashboardHandler.GetOverview)
			dashboard.GET("/profit", dashboardHandler.GetProfit)
			dashboard.GET("/advice", dashboardHandler.GetAIAdvice)
			dashboard.POST("/chat", dashboardHandler.AIChat)
			dashboard.POST("/recalculate", dashboardHandler.Recalculate)
		}
	}

	return r
}
