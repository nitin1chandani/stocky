package repository

import (
	"context"

	"github.com/nitin1chandani/stocky/internal/models"
)

type StockRepository struct {
	db DBTX
}

func NewStockRepository(db DBTX) *StockRepository {
	return &StockRepository{db: db}
}

// GetBySymbol returns stock by symbol
func (r *StockRepository) GetBySymbol(ctx context.Context, symbol string) (*models.Stock, error) {
	query := `
		SELECT id, symbol, name, created_at
		FROM stocks
		WHERE symbol = $1
	`

	var stock models.Stock

	err := r.db.QueryRow(ctx, query, symbol).Scan(
		&stock.ID,
		&stock.Symbol,
		&stock.Name,
		&stock.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &stock, nil
}

// List list all stocks from stocks table
func (r *StockRepository) List(ctx context.Context) ([]models.Stock, error) {
	query := `
		SELECT id, symbol, name, created_at
		FROM stocks
		ORDER BY id
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stocks := make([]models.Stock, 0)

	for rows.Next() {
		var stock models.Stock

		err := rows.Scan(
			&stock.ID,
			&stock.Symbol,
			&stock.Name,
			&stock.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		stocks = append(stocks, stock)
	}

	return stocks, rows.Err()
}
