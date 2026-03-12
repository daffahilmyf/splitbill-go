package domain

import "time"

type Payment struct {
	ID        string
	GroupID   string
	PayerID   string
	PayeeID   string
	Amount    Money
	PaidAt    time.Time
	CreatedAt time.Time
}
