package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nitin1chandani/stocky/internal/logger"
	"github.com/nitin1chandani/stocky/internal/service"
)

type RewardHandler struct {
	rewardService *service.RewardService
}

func NewRewardHandler(
	rewardService *service.RewardService,
) *RewardHandler {
	return &RewardHandler{
		rewardService: rewardService,
	}
}

func (h *RewardHandler) CreateReward(c *gin.Context) {
	var req RewardRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.FromContext(c).WithError(err).Debug("failed to bind reward request")
		handleError(c, service.ErrInvalidInput)
		return
	}

	reward, err := h.rewardService.CreateReward(
		c.Request.Context(),
		service.CreateRewardInput{
			UserID:         req.UserID,
			Symbol:         req.Symbol,
			Quantity:       req.Quantity,
			IdempotencyKey: req.IdempotencyKey,
			RewardedAt:     req.RewardedAt,
		},
	)
	if err != nil {
		handleError(c, err)
		return
	}

	response := RewardResponse{
		ID:         reward.ID,
		UserID:     reward.UserID,
		StockID:    reward.StockID,
		Quantity:   reward.Quantity,
		RewardedAt: reward.RewardedAt,
	}

	c.JSON(http.StatusOK, response)
}
