package charge

import (
	"time"

	"github.com/google/uuid"
	"github.com/kakebarai/wallet-backend/domain/common"
)

type ChargeStatus string

const (
	ChargeStatusInitiated  ChargeStatus = "CHARGE_INITIATED"
	ChargeStatusAuthorized ChargeStatus = "CHARGE_AUTHORIZED"
	ChargeStatusCaptured   ChargeStatus = "CHARGE_CAPTURED"
	ChargeStatusPosted     ChargeStatus = "CHARGE_POSTED"
	ChargeStatusFailed     ChargeStatus = "CHARGE_FAILED"
	ChargeStatusReversed   ChargeStatus = "CHARGE_REVERSED"
)

type ChargeMethod string

const (
	ChargeMethodCard       ChargeMethod = "CARD"
	ChargeMethodBank       ChargeMethod = "BANK"
	ChargeMethodConvenience ChargeMethod = "CONVENIENCE_STORE"
)

type Charge struct {
	ID             string
	WalletID       string
	Amount         common.Money
	Status         ChargeStatus
	Method         ChargeMethod
	IdempotencyKey string
	ExternalID     string
	PSPName        string
	PSPReferenceID *string
	PSPFee         *common.Money
	FailureReason  *string
	AuthorizedAt   *time.Time
	CapturedAt     *time.Time
	PostedAt       *time.Time
	FailedAt       *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewCharge(walletID string, amount common.Money, method ChargeMethod, idempotencyKey string, externalID string, pspName string) *Charge {
	return &Charge{
		ID:             uuid.New().String(),
		WalletID:       walletID,
		Amount:         amount,
		Status:         ChargeStatusInitiated,
		Method:         method,
		IdempotencyKey: idempotencyKey,
		ExternalID:     externalID,
		PSPName:        pspName,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
}

func (c *Charge) Authorize(pspReferenceID string) error {
	if c.Status != ChargeStatusInitiated {
		return ErrInvalidChargeStatus
	}

	now := time.Now()
	c.Status = ChargeStatusAuthorized
	c.PSPReferenceID = &pspReferenceID
	c.AuthorizedAt = &now
	c.UpdatedAt = now
	return nil
}

func (c *Charge) Capture() error {
	if c.Status != ChargeStatusAuthorized {
		return ErrInvalidChargeStatus
	}

	now := time.Now()
	c.Status = ChargeStatusCaptured
	c.CapturedAt = &now
	c.UpdatedAt = now
	return nil
}

func (c *Charge) Post() error {
	if c.Status != ChargeStatusCaptured && c.Status != ChargeStatusAuthorized {
		return ErrInvalidChargeStatus
	}

	now := time.Now()
	c.Status = ChargeStatusPosted
	c.PostedAt = &now
	c.UpdatedAt = now
	return nil
}

func (c *Charge) Fail(reason string) error {
	if c.Status == ChargeStatusPosted || c.Status == ChargeStatusFailed {
		return ErrInvalidChargeStatus
	}

	now := time.Now()
	c.Status = ChargeStatusFailed
	c.FailureReason = &reason
	c.FailedAt = &now
	c.UpdatedAt = now
	return nil
}

func (c *Charge) CanBePosted() bool {
	return c.Status == ChargeStatusCaptured || c.Status == ChargeStatusAuthorized
}

func (c *Charge) IsFinalized() bool {
	return c.Status == ChargeStatusPosted || c.Status == ChargeStatusFailed || c.Status == ChargeStatusReversed
}