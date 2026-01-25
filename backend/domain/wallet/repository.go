package wallet

import "context"

type Repository interface {
	Create(ctx context.Context, wallet *Wallet) error
	GetByID(ctx context.Context, id string) (*Wallet, error)
	GetByCustomerID(ctx context.Context, customerID string) (*Wallet, error)
	Update(ctx context.Context, wallet *Wallet) error
	GetForUpdate(ctx context.Context, id string) (*Wallet, error)
}