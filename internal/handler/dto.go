package handler

import (
	"time"

	"github.com/shopspring/decimal"
)

type RewardRequest struct {
	UserID         int64           `json:"user_id" binding:"required"`
	Symbol         string          `json:"symbol" binding:"required"`
	Quantity       decimal.Decimal `json:"quantity" binding:"required"`
	IdempotencyKey string          `json:"idempotency_key" binding:"required"`
	RewardedAt     time.Time       `json:"rewarded_at" binding:"required"`
}

type RewardResponse struct {
	ID         int64           `json:"id"`
	UserID     int64           `json:"user_id"`
	StockID    int64           `json:"stock_id"`
	Quantity   decimal.Decimal `json:"quantity"`
	RewardedAt time.Time       `json:"rewarded_at"`
}

type TodayStocksResponse struct {
	UserID  int64            `json:"user_id"`
	Rewards []RewardResponse `json:"rewards"`
}

type HistoricalValueResponse struct {
	Date     string              `json:"date"`
	ValueINR decimal.NullDecimal `json:"value_inr"`
}

type HistoricalINRResponse struct {
	UserID  int64                     `json:"user_id"`
	History []HistoricalValueResponse `json:"history"`
}

type PortfolioHoldingResponse struct {
	Symbol   string          `json:"symbol"`
	Quantity decimal.Decimal `json:"quantity"`
	Price    decimal.Decimal `json:"price"`
	ValueINR decimal.Decimal `json:"value_inr"`
}

type PortfolioResponse struct {
	UserID        int64                      `json:"user_id"`
	Holdings      []PortfolioHoldingResponse `json:"holdings"`
	TotalValueINR decimal.Decimal            `json:"total_value_inr"`
}

type StockQuantityResponse struct {
	Symbol   string          `json:"symbol"`
	Quantity decimal.Decimal `json:"quantity"`
}

type StatsResponse struct {
	UserID        int64                   `json:"user_id"`
	TodayStocks   []StockQuantityResponse `json:"today_stocks"`
	TotalValueINR decimal.Decimal         `json:"total_value_inr"`
}
