package models

import "time"

type LedgerTransaction struct {
	ID          int64
	RewardID    int64
	Description string
	CreatedAt   time.Time
}
