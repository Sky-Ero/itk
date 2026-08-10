package wallet

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (Wallet, error) {
	query := `SELECT id, balance, created_at, updated_at FROM wallets WHERE id = $1`
	var w Wallet
	err := r.db.QueryRow(ctx, query, id).Scan(&w.ID, &w.Balance, &w.CreatedAt, &w.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Wallet{}, ErrWalletNotFound
	}
	return w, err
}

func (r *Repository) Deposit(ctx context.Context, id uuid.UUID, amount int64) (int64, error) {
	query := `
		INSERT INTO wallets (id, balance, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (id) DO UPDATE 
		SET balance = wallets.balance + EXCLUDED.balance, updated_at = NOW()
		RETURNING balance;
	`
	var newBalance int64
	err := r.db.QueryRow(ctx, query, id, amount).Scan(&newBalance)
	return newBalance, err
}

func (r *Repository) Withdraw(ctx context.Context, id uuid.UUID, amount int64) (int64, error) {
	query := `
		UPDATE wallets
		SET balance = balance - $2, updated_at = NOW()
		WHERE id = $1 AND balance >= $2
		RETURNING balance;
	`
	var newBalance int64
	err := r.db.QueryRow(ctx, query, id, amount).Scan(&newBalance)
	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		_ = r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM wallets WHERE id = $1)`, id).Scan(&exists)
		if !exists {
			return 0, ErrWalletNotFound
		}
		return 0, ErrInsufficientFund
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "balance_non_negative" {
		return 0, ErrInsufficientFund
	}

	return newBalance, err
}
