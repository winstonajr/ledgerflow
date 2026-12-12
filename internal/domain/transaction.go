package domain

import "time"

type TransactionStatus int

const (
	TransactionStatusUnknown TransactionStatus = iota
	TransactionStatusCompleted
	TransactionStatusFailed
)

type Transaction struct {
	ID             string
	FromAccountID  string
	ToAccountID    string
	AmountCents    int64
	IdempotencyKey string
	Status         TransactionStatus
	CreatedAt      time.Time
}
