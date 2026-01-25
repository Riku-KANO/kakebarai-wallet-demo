package payment

import "context"

type Repository interface {
	Create(ctx context.Context, payment *Payment) error
	GetByID(ctx context.Context, id string) (*Payment, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*Payment, error)
	Update(ctx context.Context, payment *Payment) error
	ListByWalletID(ctx context.Context, walletID string) ([]*Payment, error)
	ListByMerchantID(ctx context.Context, merchantID string) ([]*Payment, error)
	GetForUpdate(ctx context.Context, id string) (*Payment, error)
}