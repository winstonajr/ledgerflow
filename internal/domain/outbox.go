package domain

import "time"

type OutboxStatus int

const (
	OutboxStatusUnknown OutboxStatus = iota
	OutboxStatusPending
	OutboxStatusProcessed
	OutboxStatusFailed
)

type OutboxEvent struct {
	ID          string
	AggregateID string
	EventType   string
	Payload     []byte
	Status      OutboxStatus
	Attempts    int
	NextRetryAt time.Time
	CreatedAt   time.Time
}
