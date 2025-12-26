package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/shreyanshjain7174/stocky/internal/cache"
	"github.com/shreyanshjain7174/stocky/internal/config"
	"github.com/shreyanshjain7174/stocky/internal/handler"
	"github.com/shreyanshjain7174/stocky/internal/middleware"
	"github.com/shreyanshjain7174/stocky/internal/repository"
	"github.com/shreyanshjain7174/stocky/internal/service"
	"github.com/sirupsen/logrus"
)

func main() {
	// Configure logrus
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	logrus.SetLevel(logrus.InfoLevel)

	logrus.Info("Starting Stocky API server...")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logrus.WithError(err).Fatal("Failed to load configuration")
	}

	// Connect to database
	db, err := repository.NewDB(&cfg.Database)
	if err != nil {
		logrus.WithError(err).Fatal("Failed to connect to database")
	}
	defer db.Close()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	stockRepo := repository.NewStockRepository(db)
	rewardRepo := repository.NewRewardRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	ledgerRepo := repository.NewLedgerRepository(db)
	priceRepo := repository.NewPriceRepository(db)

	// Initialize cache
	priceCache := cache.NewPriceCache(cfg.Cache.PriceCacheTTL)

	// Initialize services
	priceService := service.NewMockPriceService()
	ledgerService := service.NewLedgerService(db, ledgerRepo, accountRepo)
	rewardService := service.NewRewardService(
		rewardRepo,
		userRepo,
		stockRepo,
		ledgerService,
		priceService,
		priceCache,
	)
	portfolioService := service.NewPortfolioService(
		rewardRepo,
		userRepo,
		priceRepo,
		ledgerService,
		priceService,
		priceCache,
	)

	// Start price updater background job
	priceUpdater := service.NewPriceUpdater(
		priceService,
		priceRepo,
		stockRepo,
		cfg.Cache.PriceUpdateInterval,
	)
	priceUpdater.Start()
	defer priceUpdater.Stop()

	// Initialize handlers
	healthHandler := handler.NewHealthHandler()
	rewardHandler := handler.NewRewardHandler(rewardService)
	portfolioHandler := handler.NewPortfolioHandler(portfolioService)
	statsHandler := handler.NewStatsHandler(portfolioService)

	// Setup Gin router
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	// Add middleware
	router.Use(middleware.Recovery())
	router.Use(middleware.Logger())

	// Health check endpoint
	router.GET("/health", healthHandler.Health)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Reward endpoints
		v1.POST("/reward", rewardHandler.CreateReward)

		// Portfolio endpoints
		v1.GET("/today-stocks/:userId", portfolioHandler.GetTodayStocks)
		v1.GET("/historical-inr/:userId", portfolioHandler.GetHistoricalINR)
		v1.GET("/portfolio/:userId", portfolioHandler.GetPortfolio)

		// Stats endpoint
		v1.GET("/stats/:userId", statsHandler.GetStats)
	}

	// Start server in goroutine
	serverAddr := fmt.Sprintf(":%d", cfg.Server.Port)
	go func() {
		logrus.Infof("Server listening on %s", serverAddr)
		if err := router.Run(serverAddr); err != nil {
			logrus.WithError(err).Fatal("Failed to start server")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutting down server...")
}
