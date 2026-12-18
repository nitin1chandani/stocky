package service

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nitin1chandani/stocky/internal/models"
	"github.com/nitin1chandani/stocky/internal/repository"
)

type PricingService struct {
	stockRepo *repository.StockRepository
	priceRepo *repository.StockPriceRepository
}

func NewPricingService(
	stockRepo *repository.StockRepository,
	priceRepo *repository.StockPriceRepository,
) *PricingService {
	return &PricingService{
		stockRepo: stockRepo,
		priceRepo: priceRepo,
	}
}

// RefreshPrices Price creation/generation logic
func (s *PricingService) RefreshPrices(ctx context.Context) error {
	stocks, err := s.stockRepo.List(ctx)
	if err != nil {
		return err
	}

	pricedAt := time.Now().UTC().Truncate(time.Hour)

	for _, stock := range stocks {
		price := generateRandomPrice()

		stockPrice := &models.StockPrice{
			StockID:  stock.ID,
			Price:    price,
			PricedAt: pricedAt,
		}

		if err := s.priceRepo.Create(ctx, stockPrice); err != nil {
			return fmt.Errorf(
				"failed to update price for %s: %w",
				stock.Symbol, err,
			)
		}
	}

	return nil
}

func generateRandomPrice() decimal.Decimal {
	// Random price between ₹100 and ₹5000
	price := 100 + rand.Float64()*4900

	return decimal.NewFromFloat(price).Round(4)
}
