package persistence

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/kakebarai/wallet-backend/domain/common"
	"github.com/kakebarai/wallet-backend/domain/wallet"
)

type WalletRepository struct {
	db *sqlx.DB
}

func NewWalletRepository(db *sqlx.DB) *WalletRepository {
	return &WalletRepository{db: db}
}

func (r *WalletRepository) Create(ctx context.Context, w *wallet.Wallet) error {
	query := `
		INSERT INTO wallets (id, customer_id, available_balance, held_balance, currency, status, created_at, updated_at)
		VALUES (:id, :customer_id, :available_balance, :held_balance, :currency, :status, :created_at, :updated_at)
	`

	data := map[string]interface{}{
		"id":                w.ID,
		"customer_id":       w.CustomerID,
		"available_balance": w.AvailableBalance.Int64(),
		"held_balance":      w.HeldBalance.Int64(),
		"currency":          w.AvailableBalance.Currency,
		"status":            w.Status,
		"created_at":        w.CreatedAt,
		"updated_at":        w.UpdatedAt,
	}

	_, err := r.db.NamedExecContext(ctx, query, data)
	if err != nil {
		return fmt.Errorf("failed to create wallet: %w", err)
	}

	return nil
}

func (r *WalletRepository) GetByID(ctx context.Context, id string) (*wallet.Wallet, error) {
	var w walletDB
	query := `
		SELECT id, customer_id, available_balance, held_balance, currency, status, created_at, updated_at
		FROM wallets
		WHERE id = $1
	`

	err := r.db.GetContext(ctx, &w, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, wallet.ErrWalletNotFound
		}
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	return w.toDomain(), nil
}

func (r *WalletRepository) GetByCustomerID(ctx context.Context, customerID string) (*wallet.Wallet, error) {
	var w walletDB
	query := `
		SELECT id, customer_id, available_balance, held_balance, currency, status, created_at, updated_at
		FROM wallets
		WHERE customer_id = $1
	`

	err := r.db.GetContext(ctx, &w, query, customerID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, wallet.ErrWalletNotFound
		}
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	return w.toDomain(), nil
}

func (r *WalletRepository) Update(ctx context.Context, w *wallet.Wallet) error {
	query := `
		UPDATE wallets
		SET available_balance = :available_balance,
		    held_balance = :held_balance,
		    status = :status,
		    updated_at = :updated_at
		WHERE id = :id
	`

	data := map[string]interface{}{
		"id":                w.ID,
		"available_balance": w.AvailableBalance.Int64(),
		"held_balance":      w.HeldBalance.Int64(),
		"status":            w.Status,
		"updated_at":        w.UpdatedAt,
	}

	result, err := r.db.NamedExecContext(ctx, query, data)
	if err != nil {
		return fmt.Errorf("failed to update wallet: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rows == 0 {
		return wallet.ErrWalletNotFound
	}

	return nil
}

func (r *WalletRepository) GetForUpdate(ctx context.Context, id string) (*wallet.Wallet, error) {
	var w walletDB
	query := `
		SELECT id, customer_id, available_balance, held_balance, currency, status, created_at, updated_at
		FROM wallets
		WHERE id = $1
		FOR UPDATE
	`

	err := r.db.GetContext(ctx, &w, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, wallet.ErrWalletNotFound
		}
		return nil, fmt.Errorf("failed to get wallet for update: %w", err)
	}

	return w.toDomain(), nil
}

type walletDB struct {
	ID               string                `db:"id"`
	CustomerID       string                `db:"customer_id"`
	AvailableBalance int64                 `db:"available_balance"`
	HeldBalance      int64                 `db:"held_balance"`
	Currency         common.Currency       `db:"currency"`
	Status           wallet.WalletStatus   `db:"status"`
	CreatedAt        sql.NullTime          `db:"created_at"`
	UpdatedAt        sql.NullTime          `db:"updated_at"`
}

func (w *walletDB) toDomain() *wallet.Wallet {
	return &wallet.Wallet{
		ID:               w.ID,
		CustomerID:       w.CustomerID,
		AvailableBalance: common.NewMoney(w.AvailableBalance, w.Currency),
		HeldBalance:      common.NewMoney(w.HeldBalance, w.Currency),
		Status:           w.Status,
		CreatedAt:        w.CreatedAt.Time,
		UpdatedAt:        w.UpdatedAt.Time,
	}
}