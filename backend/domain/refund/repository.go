package refund

import "context"

type Repository interface {
	Create(ctx context.Context, refund *Refund) error
	GetByID(ctx context.Context, id string) (*Refund, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*Refund, error)
	Update(ctx context.Context, refund *Refund) error
	ListByPaymentID(ctx context.Context, paymentID string) ([]*Refund, error)
}