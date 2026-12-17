package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type StockPrice struct {
	ID        int64
	StockID   int64
	Price     decimal.Decimal
	PricedAt  time.Time
	CreatedAt time.Time
}
