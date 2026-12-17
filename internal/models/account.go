package models

import "time"

type AccountType string

const (
	AccountTypeAsset     AccountType = "ASSET"
	AccountTypeLiability AccountType = "LIABILITY"
	AccountTypeEquity    AccountType = "EQUITY"
	AccountTypeRevenue   AccountType = "REVENUE"
	AccountTypeExpense   AccountType = "EXPENSE"
)

type LedgerAccount struct {
	ID          int64
	Code        string
	Name        string
	AccountType AccountType
	CreatedAt   time.Time
}
