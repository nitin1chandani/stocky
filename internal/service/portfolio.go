package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"

	"github.com/nitin1chandani/stocky/internal/logger"
	"github.com/nitin1chandani/stocky/internal/models"
	"github.com/nitin1chandani/stocky/internal/repository"
	"github.com/shopspring/decimal"
)

type PortfolioService struct {
	rewardRepo *repository.RewardRepository
	userRepo   *repository.UserRepository
	log        *logrus.Logger
}

func NewPortfolioService(
	rewardRepo *repository.RewardRepository,
	userRepo *repository.UserRepository,
	log *logrus.Logger,
) *PortfolioService {
	return &PortfolioService{
		rewardRepo: rewardRepo,
		userRepo:   userRepo,
		log:        log,
	}
}

type PortfolioHolding struct {
	StockID  int64
	Symbol   string
	Quantity decimal.Decimal
	Price    decimal.Decimal
	ValueINR decimal.Decimal
}

type Portfolio struct {
	UserID        int64
	Holdings      []PortfolioHolding
	TotalValueINR decimal.Decimal
}

type Stats struct {
	UserID        int64
	TodayStocks   []models.Holding
	TotalValueINR decimal.Decimal
}

func (s *PortfolioService) GetTodayRewards(
	ctx context.Context,
	userID int64,
) ([]models.Reward, error) {

	if err := s.validateUser(ctx, userID); err != nil {
		return nil, err
	}

	start, end := todayRange()

	return s.rewardRepo.GetTodayRewards(ctx, userID, start, end)
}

func (s *PortfolioService) GetPortfolio(
	ctx context.Context,
	userID int64,
) (*Portfolio, error) {

	if err := s.validateUser(ctx, userID); err != nil {
		return nil, err
	}

	return s.getPortfolio(ctx, userID)
}

func (s *PortfolioService) GetStats(
	ctx context.Context,
	userID int64,
) (*Stats, error) {

	if err := s.validateUser(ctx, userID); err != nil {
		return nil, err
	}

	start, end := todayRange()

	todayStocks, err := s.rewardRepo.GetTodayHoldings(
		ctx, userID, start, end,
	)
	if err != nil {
		return nil, err
	}

	portfolio, err := s.getPortfolio(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &Stats{
		UserID:        userID,
		TodayStocks:   todayStocks,
		TotalValueINR: portfolio.TotalValueINR,
	}, nil
}

func (s *PortfolioService) validateUser(
	ctx context.Context,
	userID int64,
) error {
	if userID <= 0 {
		return ErrInvalidInput
	}

	_, err := s.userRepo.GetByID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUserNotFound
	}

	return err
}

func (s *PortfolioService) getPortfolio(
	ctx context.Context,
	userID int64,
) (*Portfolio, error) {

	holdings, err := s.rewardRepo.GetHoldingsWithPrices(
		ctx, userID,
	)
	if err != nil {
		return nil, err
	}

	portfolio := &Portfolio{
		UserID:        userID,
		Holdings:      make([]PortfolioHolding, 0, len(holdings)),
		TotalValueINR: decimal.Zero,
	}

	for _, holding := range holdings {
		if !holding.Price.Valid {
			logger.FromGoContext(ctx, s.log).WithFields(logrus.Fields{
				"user_id": userID,
				"symbol":  holding.Symbol,
			}).Warn("missing price for holding, cannot value portfolio")

			return nil, fmt.Errorf(
				"%w: %s",
				ErrPriceUnavailable,
				holding.Symbol,
			)
		}

		price := holding.Price.Decimal
		value := holding.Quantity.Mul(price).Round(4)

		portfolio.Holdings = append(
			portfolio.Holdings,
			PortfolioHolding{
				StockID:  holding.StockID,
				Symbol:   holding.Symbol,
				Quantity: holding.Quantity,
				Price:    price,
				ValueINR: value,
			},
		)

		portfolio.TotalValueINR =
			portfolio.TotalValueINR.Add(value)
	}

	return portfolio, nil
}

func todayRange() (time.Time, time.Time) {
	ist := time.FixedZone("IST", 5*3600+30*60)

	now := time.Now().In(ist)

	start := time.Date(
		now.Year(), now.Month(), now.Day(),
		0, 0, 0, 0, ist,
	)

	end := start.AddDate(0, 0, 1)

	return start.UTC(), end.UTC()
}
