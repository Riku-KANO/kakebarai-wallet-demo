package charge

import "context"

type Repository interface {
	Create(ctx context.Context, charge *Charge) error
	GetByID(ctx context.Context, id string) (*Charge, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*Charge, error)
	GetByExternalID(ctx context.Context, externalID string, pspName string) (*Charge, error)
	Update(ctx context.Context, charge *Charge) error
	ListByWalletID(ctx context.Context, walletID string) ([]*Charge, error)
}