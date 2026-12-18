package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/nitin1chandani/stocky/internal/config"
	"github.com/nitin1chandani/stocky/internal/database"
	"github.com/nitin1chandani/stocky/internal/handler"
	"github.com/nitin1chandani/stocky/internal/logger"
	"github.com/nitin1chandani/stocky/internal/repository"
	"github.com/nitin1chandani/stocky/internal/service"
	"github.com/nitin1chandani/stocky/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		logrus.WithError(err).Fatal("failed to load configuration")
	}

	log, err := logger.New(cfg.LogLevel, cfg.LogFormat)
	if err != nil {
		logrus.WithError(err).Fatal("failed to initialize logger")
	}

	log.WithFields(logrus.Fields{
		"port":       cfg.Port,
		"log_level":  cfg.LogLevel,
		"log_format": cfg.LogFormat,
	}).Info("starting stocky application")

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	pool, err := database.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		log.WithError(err).Fatal("failed to connect to database")
	}
	defer pool.Close()

	log.Info("database connection established")

	// Initialize repositories
	userRepo := repository.NewUserRepository(pool)
	stockRepo := repository.NewStockRepository(pool)
	rewardRepo := repository.NewRewardRepository(pool)
	priceRepo := repository.NewStockPriceRepository(pool)

	// Initialize services
	rewardService := service.NewRewardService(
		pool, rewardRepo, stockRepo, log,
	)

	portfolioService := service.NewPortfolioService(
		rewardRepo, userRepo, log,
	)

	pricingService := service.NewPricingService(
		stockRepo, priceRepo, log,
	)

	// Initialize handlers
	rewardHandler := handler.NewRewardHandler(rewardService)
	portfolioHandler := handler.NewPortfolioHandler(portfolioService)

	// Initialize router
	router := handler.NewRouter(
		rewardHandler,
		portfolioHandler,
		pool,
		log,
	)

	// Start pricing worker
	pricingWorker := worker.NewPricingWorker(pricingService, log)

	workerDone := make(chan struct{})

	go func() {
		defer close(workerDone)
		pricingWorker.Start(ctx)
	}()

	// Configure HTTP server
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)

	go func() {
		log.WithField("port", cfg.Port).Info("starting HTTP server")
		serverErr <- server.ListenAndServe()
	}()

	// Wait for shutdown signal or server failure
	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")

	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			log.WithError(err).Error("HTTP server failed")
		}
	}

	stop()

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.WithError(err).Error("graceful shutdown failed")
		_ = server.Close()
	}

	log.Info("http server stopped, waiting for pricing worker")

	<-workerDone

	log.Info("application stopped")
}
