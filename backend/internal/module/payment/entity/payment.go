package entity

import "time"

type Payment struct {
	ID        int
	Merchant  string
	Status    string
	Amount    int
	CreatedAt time.Time
}
