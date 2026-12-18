package service

import "errors"

var (
	ErrInvalidInput        = errors.New("invalid input")
	ErrUserNotFound        = errors.New("user not found")
	ErrStockNotFound       = errors.New("stock not found")
	ErrIdempotencyConflict = errors.New("idempotency key conflict")
	ErrPriceUnavailable    = errors.New("stock price unavailable")

	ErrLedgerAccountNotFound = errors.New("ledger account not found")
	ErrInvalidLedgerEntry    = errors.New("invalid ledger entry")
	ErrUnbalancedLedger      = errors.New("unbalanced ledger transaction")
)
