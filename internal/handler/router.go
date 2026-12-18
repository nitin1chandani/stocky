package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nitin1chandani/stocky/internal/logger"
	"github.com/sirupsen/logrus"
)

func NewRouter(
	rewardHandler *RewardHandler,
	portfolioHandler *PortfolioHandler,
	pool *pgxpool.Pool,
	log *logrus.Logger,
) *gin.Engine {

	router := gin.New()

	router.Use(logger.RequestLogger(log))
	router.Use(logger.Recovery(log))

	// Liveness: process is up.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	// Readiness: dependencies are reachable.
	router.GET("/readyz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := pool.Ping(ctx); err != nil {
			log.WithError(err).Warn("readiness check failed")
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "unavailable",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "ready",
		})
	})

	v1 := router.Group("/api/v1")

	v1.POST("/reward", rewardHandler.CreateReward)

	v1.GET("/today-stocks/:userId", portfolioHandler.GetTodayStocks)
	v1.GET("/historical-inr/:userId", portfolioHandler.GetHistoricalINR)
	v1.GET("/stats/:userId", portfolioHandler.GetStats)
	v1.GET("/portfolio/:userId", portfolioHandler.GetPortfolio)

	return router
}
