package payment

import (
	"time"

	"github.com/google/uuid"
	"github.com/kakebarai/wallet-backend/domain/common"
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "PENDING"
	PaymentStatusCompleted PaymentStatus = "COMPLETED"
	PaymentStatusFailed    PaymentStatus = "FAILED"
	PaymentStatusRefunded  PaymentStatus = "REFUNDED"
	PaymentStatusPartiallyRefunded PaymentStatus = "PARTIALLY_REFUNDED"
)

type Payment struct {
	ID              string
	WalletID        string
	MerchantID      string
	Amount          common.Money
	MerchantFee     common.Money
	PlatformFee     common.Money
	NetAmount       common.Money
	Status          PaymentStatus
	IdempotencyKey  string
	ReferenceID     string
	Description     string
	RefundedAmount  common.Money
	FailureReason   *string
	CompletedAt     *time.Time
	FailedAt        *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func NewPayment(walletID, merchantID string, amount common.Money, merchantFee, platformFee common.Money, idempotencyKey, referenceID, description string) *Payment {
	netAmount, _ := amount.Subtract(merchantFee)
	netAmount, _ = netAmount.Subtract(platformFee)

	return &Payment{
		ID:             uuid.New().String(),
		WalletID:       walletID,
		MerchantID:     merchantID,
		Amount:         amount,
		MerchantFee:    merchantFee,
		PlatformFee:    platformFee,
		NetAmount:      netAmount,
		Status:         PaymentStatusPending,
		IdempotencyKey: idempotencyKey,
		ReferenceID:    referenceID,
		Description:    description,
		RefundedAmount: common.NewMoney(0, amount.Currency),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
}

func (p *Payment) Complete() error {
	if p.Status != PaymentStatusPending {
		return ErrInvalidPaymentStatus
	}

	now := time.Now()
	p.Status = PaymentStatusCompleted
	p.CompletedAt = &now
	p.UpdatedAt = now
	return nil
}

func (p *Payment) Fail(reason string) error {
	if p.Status != PaymentStatusPending {
		return ErrInvalidPaymentStatus
	}

	now := time.Now()
	p.Status = PaymentStatusFailed
	p.FailureReason = &reason
	p.FailedAt = &now
	p.UpdatedAt = now
	return nil
}

func (p *Payment) ProcessRefund(amount common.Money) error {
	if p.Status != PaymentStatusCompleted && p.Status != PaymentStatusPartiallyRefunded {
		return ErrCannotRefund
	}

	newRefunded, err := p.RefundedAmount.Add(amount)
	if err != nil {
		return err
	}

	diff, _ := newRefunded.Subtract(p.Amount)
	if diff.IsPositive() {
		return ErrRefundExceedsPayment
	}

	p.RefundedAmount = newRefunded

	diff2, _ := p.RefundedAmount.Subtract(p.Amount)
	if diff2.IsZero() {
		p.Status = PaymentStatusRefunded
	} else {
		p.Status = PaymentStatusPartiallyRefunded
	}

	p.UpdatedAt = time.Now()
	return nil
}

func (p *Payment) GetRefundableAmount() common.Money {
	refundable, _ := p.Amount.Subtract(p.RefundedAmount)
	return refundable
}