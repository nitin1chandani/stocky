package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Reward struct {
	ID             int64
	UserID         int64
	StockID        int64
	Quantity       decimal.Decimal
	IdempotencyKey string
	RewardedAt     time.Time
	CreatedAt      time.Time
}
