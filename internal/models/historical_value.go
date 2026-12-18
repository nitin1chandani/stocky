package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type HistoricalValue struct {
	Date     time.Time
	ValueINR decimal.NullDecimal
}
