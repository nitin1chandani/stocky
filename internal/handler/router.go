package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	rewardHandler *RewardHandler,
	portfolioHandler *PortfolioHandler,
) *gin.Engine {

	router := gin.New()

	router.Use(gin.Logger())
	router.Use(gin.Recovery())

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
