package models

import "github.com/shopspring/decimal"

type Holding struct {
	StockID  int64
	Symbol   string
	Quantity decimal.Decimal
}
