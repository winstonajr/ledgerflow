package domain

import "errors"

var (
	ErrInsufficientBalance     = errors.New("insufficient balance")
	ErrInvalidAmount           = errors.New("amount must be greater than zero")
	ErrAccountNotFound         = errors.New("account not found")
	ErrSameAccount             = errors.New("same account")
	ErrDuplicateIdempotencyKey = errors.New("duplicate idempotency key")
)
