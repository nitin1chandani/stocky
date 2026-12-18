package models

import "github.com/shopspring/decimal"

type Holding struct {
	StockID  int64
	Symbol   string
	Quantity decimal.Decimal
}

type HoldingWithPrice struct {
	StockID  int64
	Symbol   string
	Quantity decimal.Decimal
	Price    decimal.NullDecimal
}
