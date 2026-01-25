package ledger

import "context"

type TransactionRepository interface {
	Create(ctx context.Context, tx *Transaction) error
	GetByID(ctx context.Context, id string) (*Transaction, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*Transaction, error)
	GetByReferenceID(ctx context.Context, refID string) ([]*Transaction, error)
	Update(ctx context.Context, tx *Transaction) error
}

type AccountRepository interface {
	Create(ctx context.Context, account *Account) error
	GetByID(ctx context.Context, id string) (*Account, error)
	GetByWalletID(ctx context.Context, walletID string) ([]*Account, error)
	GetByMerchantID(ctx context.Context, merchantID string) ([]*Account, error)
	GetBalance(ctx context.Context, accountID string) (int64, error)
}