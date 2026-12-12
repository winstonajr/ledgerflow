package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/winstonajr/ledgerflow/internal/domain"
)

type TransferRepository struct {
	pool *pgxpool.Pool
}

func NewTransferRepository(pool *pgxpool.Pool) *TransferRepository {
	return &TransferRepository{
		pool: pool,
	}
}

func (r *TransferRepository) ExecuteTransfer(ctx context.Context, t *domain.Transaction, outbox *domain.OutboxEvent) error {
	if t.FromAccountID == t.ToAccountID {
		return domain.ErrSameAccount
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const lockQuery = `
		SELECT id, owner_name, balance_cents
		FROM accounts
		WHERE id IN ($1, $2)
		ORDER BY id
		FOR UPDATE
	`

	rows, err := tx.Query(ctx, lockQuery, t.FromAccountID, t.ToAccountID)
	if err != nil {
		return fmt.Errorf("lock accounts: %w", err)
	}

	accounts := make(map[string]*domain.Account, 2)

	for rows.Next() {
		var acc domain.Account
		if err := rows.Scan(&acc.ID, &acc.OwnerName, &acc.BalanceCents); err != nil {
			rows.Close()
			return fmt.Errorf("scan account: %w", err)
		}
		accounts[acc.ID] = &acc
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate accounts: %w", err)
	}

	rows.Close()

	fromAcc, okFrom := accounts[t.FromAccountID]
	toAcc, okTo := accounts[t.ToAccountID]
	if !okFrom || !okTo {
		return domain.ErrAccountNotFound
	}

	if err := fromAcc.Debit(t.AmountCents); err != nil {
		return err
	}
	if err := toAcc.Credit(t.AmountCents); err != nil {
		return err
	}

	const balanceQuery = `
		UPDATE accounts
		SET balance_cents = $1, updated_at = NOW()
		WHERE id = $2
	`
	if _, err := tx.Exec(ctx, balanceQuery, fromAcc.BalanceCents, fromAcc.ID); err != nil {
		return fmt.Errorf("update from account: %w", err)
	}
	if _, err := tx.Exec(ctx, balanceQuery, toAcc.BalanceCents, toAcc.ID); err != nil {
		return fmt.Errorf("update to account: %w", err)
	}

	const txQuery = `
		INSERT INTO transactions (from_account_id, to_account_id, amount_cents, idempotency_key, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`
	err = tx.QueryRow(ctx, txQuery,
		t.FromAccountID, t.ToAccountID, t.AmountCents, t.IdempotencyKey, t.Status,
	).Scan(&t.ID, &t.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrDuplicateIdempotencyKey
		}
		return fmt.Errorf("insert transaction: %w", err)
	}

	if outbox.AggregateID == "" {
		outbox.AggregateID = t.ID
	}

	const outboxQuery = `
		INSERT INTO outbox_events (aggregate_id, event_type, payload, status, attempts, next_retry_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`
	err = tx.QueryRow(ctx, outboxQuery,
		outbox.AggregateID, outbox.EventType, outbox.Payload, outbox.Status, outbox.Attempts, outbox.NextRetryAt,
	).Scan(&outbox.ID, &outbox.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert outbox event: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}
