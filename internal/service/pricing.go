package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nitin1chandani/stocky/internal/models"
	"github.com/nitin1chandani/stocky/internal/repository"
)

const yahooChartURL = "https://query1.finance.yahoo.com/v8/finance/chart/%s.NS?interval=1h&range=5d"

type PricingService struct {
	stockRepo  *repository.StockRepository
	priceRepo  *repository.StockPriceRepository
	httpClient *http.Client
}

func NewPricingService(
	stockRepo *repository.StockRepository,
	priceRepo *repository.StockPriceRepository,
) *PricingService {
	return &PricingService{
		stockRepo:  stockRepo,
		priceRepo:  priceRepo,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// RefreshPrices fetches the last 5 days of hourly NSE prices for every stock
// and upserts them, so hours missed during downtime are backfilled on the next run.
func (s *PricingService) RefreshPrices(ctx context.Context) error {
	stocks, err := s.stockRepo.List(ctx)
	if err != nil {
		return err
	}

	var errs []error

	for _, stock := range stocks {
		if err := s.refreshStock(ctx, stock); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			errs = append(errs, fmt.Errorf("%s: %w", stock.Symbol, err))
		}
	}

	return errors.Join(errs...)
}

func (s *PricingService) refreshStock(ctx context.Context, stock models.Stock) error {
	prices, err := s.fetchHourlyPrices(ctx, stock.Symbol)
	if err != nil {
		return err
	}

	for _, p := range prices {
		p.StockID = stock.ID

		if err := s.priceRepo.Upsert(ctx, &p); err != nil {
			return err
		}
	}

	return nil
}

type yahooChartResponse struct {
	Chart struct {
		Result []struct {
			Timestamp  []int64 `json:"timestamp"`
			Indicators struct {
				Quote []struct {
					Close []*float64 `json:"close"`
				} `json:"quote"`
			} `json:"indicators"`
		} `json:"result"`
		Error *struct {
			Description string `json:"description"`
		} `json:"error"`
	} `json:"chart"`
}

func (s *PricingService) fetchHourlyPrices(ctx context.Context, symbol string) ([]models.StockPrice, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf(yahooChartURL, symbol), nil)
	if err != nil {
		return nil, err
	}

	// Yahoo rejects requests without a browser-like User-Agent with 429.
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var body yahooChartResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode yahoo response (status %d): %w", resp.StatusCode, err)
	}

	if body.Chart.Error != nil {
		return nil, fmt.Errorf("yahoo: %s", body.Chart.Error.Description)
	}

	if resp.StatusCode != http.StatusOK || len(body.Chart.Result) == 0 || len(body.Chart.Result[0].Indicators.Quote) == 0 {
		return nil, fmt.Errorf("yahoo: unexpected response (status %d)", resp.StatusCode)
	}

	result := body.Chart.Result[0]
	closes := result.Indicators.Quote[0].Close

	prices := make([]models.StockPrice, 0, len(result.Timestamp))

	for i, ts := range result.Timestamp {
		if i >= len(closes) || closes[i] == nil || *closes[i] <= 0 {
			continue
		}

		prices = append(prices, models.StockPrice{
			Price:    decimal.NewFromFloat(*closes[i]).Round(2),
			PricedAt: time.Unix(ts, 0).UTC(),
		})
	}

	return prices, nil
}
