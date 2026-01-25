package refund

import (
	"time"

	"github.com/google/uuid"
	"github.com/kakebarai/wallet-backend/domain/common"
)

type RefundStatus string

const (
	RefundStatusPending   RefundStatus = "PENDING"
	RefundStatusCompleted RefundStatus = "COMPLETED"
	RefundStatusFailed    RefundStatus = "FAILED"
)

type Refund struct {
	ID             string
	PaymentID      string
	Amount         common.Money
	Status         RefundStatus
	IdempotencyKey string
	Reason         string
	ProcessedAt    *time.Time
	FailedAt       *time.Time
	FailureReason  *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewRefund(paymentID string, amount common.Money, idempotencyKey, reason string) *Refund {
	return &Refund{
		ID:             uuid.New().String(),
		PaymentID:      paymentID,
		Amount:         amount,
		Status:         RefundStatusPending,
		IdempotencyKey: idempotencyKey,
		Reason:         reason,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
}

func (r *Refund) Complete() error {
	if r.Status != RefundStatusPending {
		return ErrInvalidRefundStatus
	}

	now := time.Now()
	r.Status = RefundStatusCompleted
	r.ProcessedAt = &now
	r.UpdatedAt = now
	return nil
}

func (r *Refund) Fail(reason string) error {
	if r.Status != RefundStatusPending {
		return ErrInvalidRefundStatus
	}

	now := time.Now()
	r.Status = RefundStatusFailed
	r.FailedAt = &now
	r.FailureReason = &reason
	r.UpdatedAt = now
	return nil
}