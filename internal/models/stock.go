package models

import "time"

type Stock struct {
	ID        int64
	Symbol    string
	Name      string
	CreatedAt time.Time
}
