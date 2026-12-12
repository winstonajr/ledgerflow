package domain

import "time"

type Account struct {
	ID           string
	OwnerName    string
	BalanceCents int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (a *Account) Debit(amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if a.BalanceCents < amount {
		return ErrInsufficientBalance
	}
	a.BalanceCents -= amount
	return nil
}

func (a *Account) Credit(amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	a.BalanceCents += amount
	return nil
}
