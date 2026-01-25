package wallet

import (
	"time"

	"github.com/google/uuid"
	"github.com/kakebarai/wallet-backend/domain/common"
)

type WalletStatus string

const (
	WalletStatusActive    WalletStatus = "ACTIVE"
	WalletStatusSuspended WalletStatus = "SUSPENDED"
	WalletStatusClosed    WalletStatus = "CLOSED"
)

type Wallet struct {
	ID                string
	CustomerID        string
	AvailableBalance  common.Money
	HeldBalance       common.Money
	Status            WalletStatus
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func NewWallet(customerID string, currency common.Currency) *Wallet {
	return &Wallet{
		ID:               uuid.New().String(),
		CustomerID:       customerID,
		AvailableBalance: common.NewMoney(0, currency),
		HeldBalance:      common.NewMoney(0, currency),
		Status:           WalletStatusActive,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
}

func (w *Wallet) GetTotalBalance() common.Money {
	total, _ := w.AvailableBalance.Add(w.HeldBalance)
	return total
}

func (w *Wallet) CanWithdraw(amount common.Money) bool {
	if w.Status != WalletStatusActive {
		return false
	}
	result, _ := w.AvailableBalance.Subtract(amount)
	return !result.IsNegative()
}

func (w *Wallet) Deposit(amount common.Money) error {
	if w.Status != WalletStatusActive {
		return ErrWalletNotActive
	}

	newBalance, err := w.AvailableBalance.Add(amount)
	if err != nil {
		return err
	}

	w.AvailableBalance = newBalance
	w.UpdatedAt = time.Now()
	return nil
}

func (w *Wallet) Withdraw(amount common.Money) error {
	if !w.CanWithdraw(amount) {
		return ErrInsufficientBalance
	}

	newBalance, err := w.AvailableBalance.Subtract(amount)
	if err != nil {
		return err
	}

	w.AvailableBalance = newBalance
	w.UpdatedAt = time.Now()
	return nil
}

func (w *Wallet) Hold(amount common.Money) error {
	if w.Status != WalletStatusActive {
		return ErrWalletNotActive
	}

	if !w.CanWithdraw(amount) {
		return ErrInsufficientBalance
	}

	newAvailable, _ := w.AvailableBalance.Subtract(amount)
	newHeld, _ := w.HeldBalance.Add(amount)

	w.AvailableBalance = newAvailable
	w.HeldBalance = newHeld
	w.UpdatedAt = time.Now()
	return nil
}

func (w *Wallet) ReleaseHold(amount common.Money) error {
	result, _ := w.HeldBalance.Subtract(amount)
	if result.IsNegative() {
		return ErrInsufficientHeldBalance
	}

	newAvailable, _ := w.AvailableBalance.Add(amount)
	newHeld, _ := w.HeldBalance.Subtract(amount)

	w.AvailableBalance = newAvailable
	w.HeldBalance = newHeld
	w.UpdatedAt = time.Now()
	return nil
}