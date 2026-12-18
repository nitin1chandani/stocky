package service

import (
	"context"
	"time"

	"github.com/nitin1chandani/stocky/internal/models"
	"github.com/nitin1chandani/stocky/internal/repository"
	"github.com/shopspring/decimal"
)

type PortfolioService struct {
	rewardRepo *repository.RewardRepository
	priceRepo  *repository.StockPriceRepository
}

func NewPortfolioService(
	rewardRepo *repository.RewardRepository,
	priceRepo *repository.StockPriceRepository,
) *PortfolioService {
	return &PortfolioService{
		rewardRepo: rewardRepo,
		priceRepo:  priceRepo,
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

	start, end := todayRange()

	return s.rewardRepo.GetTodayRewards(ctx, userID, start, end)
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

func (s *PortfolioService) GetPortfolio(
	ctx context.Context,
	userID int64,
) (*Portfolio, error) {

	holdings, err := s.rewardRepo.GetHoldings(ctx, userID)
	if err != nil {
		return nil, err
	}

	portfolio := &Portfolio{
		UserID:        userID,
		Holdings:      make([]PortfolioHolding, 0, len(holdings)),
		TotalValueINR: decimal.Zero,
	}

	for _, holding := range holdings {
		price, err := s.priceRepo.GetLatestPrice(ctx, holding.StockID)
		if err != nil {
			return nil, err
		}

		value := holding.Quantity.Mul(price.Price).Round(4)

		portfolio.Holdings = append(
			portfolio.Holdings,
			PortfolioHolding{
				StockID:  holding.StockID,
				Symbol:   holding.Symbol,
				Quantity: holding.Quantity,
				Price:    price.Price,
				ValueINR: value,
			},
		)

		portfolio.TotalValueINR = portfolio.TotalValueINR.Add(value)
	}

	return portfolio, nil
}

func (s *PortfolioService) GetStats(
	ctx context.Context,
	userID int64,
) (*Stats, error) {

	start, end := todayRange()

	todayStocks, err := s.rewardRepo.GetTodayHoldings(
		ctx, userID, start, end,
	)
	if err != nil {
		return nil, err
	}

	portfolio, err := s.GetPortfolio(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &Stats{
		UserID:        userID,
		TodayStocks:   todayStocks,
		TotalValueINR: portfolio.TotalValueINR,
	}, nil
}
