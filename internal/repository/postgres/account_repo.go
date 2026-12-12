package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/winstonajr/ledgerflow/internal/domain"
)

type AccountRepository struct {
	pool *pgxpool.Pool
}

func NewAccountRepository(pool *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{
		pool: pool,
	}
}

func (r *AccountRepository) GetByID(ctx context.Context, id string) (*domain.Account, error) {
	const query = `
		SELECT id, owner_name, balance_cents, created_at, updated_at
		FROM accounts
		WHERE id = $1
	`
	var acc domain.Account
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&acc.ID, &acc.OwnerName, &acc.BalanceCents, &acc.CreatedAt, &acc.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrAccountNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get account by id: %w", err)
	}
	return &acc, nil
}

func (r *AccountRepository) Create(ctx context.Context, acc *domain.Account) error {
	const query = `
		INSERT INTO accounts (owner_name)
		VALUES ($1)
		RETURNING id, owner_name, balance_cents, created_at, updated_at
	`

	err := r.pool.QueryRow(ctx, query, acc.OwnerName).Scan(
		&acc.ID, &acc.OwnerName, &acc.BalanceCents, &acc.CreatedAt, &acc.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create account: %w", err)
	}

	return nil
}
