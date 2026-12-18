package repository

import (
	"context"

	"github.com/nitin1chandani/stocky/internal/models"
)

type StockPriceRepository struct {
	db DBTX
}

func NewStockPriceRepository(db DBTX) *StockPriceRepository {
	return &StockPriceRepository{db: db}
}

// Upsert inserts a price, or updates it if one already exists for that stock and time.
func (r *StockPriceRepository) Upsert(ctx context.Context, price *models.StockPrice) error {
	query := `
		INSERT INTO stock_prices (stock_id, price, priced_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (stock_id, priced_at) DO UPDATE SET price = EXCLUDED.price
		RETURNING id, created_at
	`

	return r.db.QueryRow(
		ctx,
		query,
		price.StockID,
		price.Price,
		price.PricedAt,
	).Scan(
		&price.ID,
		&price.CreatedAt,
	)
}

// GetLatestPrice gets the latest price of a stock by id.
func (r *StockPriceRepository) GetLatestPrice(ctx context.Context, stockID int64) (*models.StockPrice, error) {
	query := `
		SELECT id, stock_id, price, priced_at, created_at
		FROM stock_prices
		WHERE stock_id = $1
		ORDER BY priced_at DESC
		LIMIT 1
	`

	var price models.StockPrice

	err := r.db.QueryRow(ctx, query, stockID).Scan(
		&price.ID,
		&price.StockID,
		&price.Price,
		&price.PricedAt,
		&price.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &price, nil
}
