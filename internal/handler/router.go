package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nitin1chandani/stocky/internal/logger"
	"github.com/sirupsen/logrus"
)

func NewRouter(
	rewardHandler *RewardHandler,
	portfolioHandler *PortfolioHandler,
	log *logrus.Logger,
) *gin.Engine {

	router := gin.New()

	router.Use(logger.RequestLogger(log))
	router.Use(logger.Recovery(log))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	router.POST("/reward", rewardHandler.CreateReward)

	router.GET("/today-stocks/:userId", portfolioHandler.GetTodayStocks)
	router.GET("/historical-inr/:userId", portfolioHandler.GetHistoricalINR)
	router.GET("/stats/:userId", portfolioHandler.GetStats)
	router.GET("/portfolio/:userId", portfolioHandler.GetPortfolio)

	return router
}
