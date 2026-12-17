package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type EntryDirection string

const (
	DirectionDebit  EntryDirection = "DEBIT"
	DirectionCredit EntryDirection = "CREDIT"
)

type LedgerEntry struct {
	ID            int64
	TransactionID int64
	AccountID     int64
	Direction     EntryDirection
	Amount        decimal.Decimal
	CreatedAt     time.Time
}
