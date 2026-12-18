package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/nitin1chandani/stocky/internal/service"
)

type PortfolioHandler struct {
	portfolioService *service.PortfolioService
}

func NewPortfolioHandler(
	portfolioService *service.PortfolioService,
) *PortfolioHandler {
	return &PortfolioHandler{
		portfolioService: portfolioService,
	}
}

func parseUserID(c *gin.Context) (int64, error) {
	userID, err := strconv.ParseInt(
		c.Param("userId"), 10, 64,
	)

	if err != nil || userID <= 0 {
		return 0, service.ErrInvalidInput
	}

	return userID, nil
}

func (h *PortfolioHandler) GetTodayStocks(c *gin.Context) {
	userID, err := parseUserID(c)
	if err != nil {
		handleError(c, err)
		return
	}

	rewards, err := h.portfolioService.GetTodayRewards(
		c.Request.Context(), userID,
	)
	if err != nil {
		handleError(c, err)
		return
	}

	response := TodayStocksResponse{
		UserID:  userID,
		Rewards: make([]RewardResponse, 0, len(rewards)),
	}

	for _, reward := range rewards {
		response.Rewards = append(
			response.Rewards,
			RewardResponse{
				ID:         reward.ID,
				UserID:     reward.UserID,
				StockID:    reward.StockID,
				Quantity:   reward.Quantity,
				RewardedAt: reward.RewardedAt,
			},
		)
	}

	c.JSON(http.StatusOK, response)
}

func (h *PortfolioHandler) GetHistoricalINR(c *gin.Context) {
	userID, err := parseUserID(c)
	if err != nil {
		handleError(c, err)
		return
	}

	history, err := h.portfolioService.GetHistoricalINR(
		c.Request.Context(), userID,
	)
	if err != nil {
		handleError(c, err)
		return
	}

	response := HistoricalINRResponse{
		UserID:  userID,
		History: make([]HistoricalValueResponse, 0, len(history)),
	}

	for _, item := range history {
		response.History = append(
			response.History,
			HistoricalValueResponse{
				Date:     item.Date.Format("2006-01-02"),
				ValueINR: item.ValueINR.Decimal,
			},
		)
	}

	c.JSON(http.StatusOK, response)
}

func (h *PortfolioHandler) GetStats(c *gin.Context) {
	userID, err := parseUserID(c)
	if err != nil {
		handleError(c, err)
		return
	}

	stats, err := h.portfolioService.GetStats(
		c.Request.Context(), userID,
	)
	if err != nil {
		handleError(c, err)
		return
	}

	response := StatsResponse{
		UserID:        stats.UserID,
		TodayStocks:   make([]StockQuantityResponse, 0, len(stats.TodayStocks)),
		TotalValueINR: stats.TotalValueINR,
	}

	for _, stock := range stats.TodayStocks {
		response.TodayStocks = append(
			response.TodayStocks,
			StockQuantityResponse{
				Symbol:   stock.Symbol,
				Quantity: stock.Quantity,
			},
		)
	}

	c.JSON(http.StatusOK, response)
}

func (h *PortfolioHandler) GetPortfolio(c *gin.Context) {
	userID, err := parseUserID(c)
	if err != nil {
		handleError(c, err)
		return
	}

	portfolio, err := h.portfolioService.GetPortfolio(
		c.Request.Context(), userID,
	)
	if err != nil {
		handleError(c, err)
		return
	}

	response := PortfolioResponse{
		UserID:        portfolio.UserID,
		Holdings:      make([]PortfolioHoldingResponse, 0, len(portfolio.Holdings)),
		TotalValueINR: portfolio.TotalValueINR,
	}

	for _, holding := range portfolio.Holdings {
		response.Holdings = append(
			response.Holdings,
			PortfolioHoldingResponse{
				Symbol:   holding.Symbol,
				Quantity: holding.Quantity,
				Price:    holding.Price,
				ValueINR: holding.ValueINR,
			},
		)
	}

	c.JSON(http.StatusOK, response)
}
