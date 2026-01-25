package wallet_test

import (
	"testing"

	"github.com/kakebarai/wallet-backend/domain/common"
	"github.com/kakebarai/wallet-backend/domain/wallet"
	"github.com/stretchr/testify/assert"
)

func TestNewWallet(t *testing.T) {
	customerID := "customer-123"
	currency := common.CurrencyJPY

	w := wallet.NewWallet(customerID, currency)

	assert.NotEmpty(t, w.ID)
	assert.Equal(t, customerID, w.CustomerID)
	assert.Equal(t, int64(0), w.AvailableBalance.Int64())
	assert.Equal(t, int64(0), w.HeldBalance.Int64())
	assert.Equal(t, wallet.WalletStatusActive, w.Status)
	assert.Equal(t, currency, w.AvailableBalance.Currency)
}

func TestWallet_Deposit(t *testing.T) {
	w := wallet.NewWallet("customer-123", common.CurrencyJPY)
	amount := common.NewMoney(10000, common.CurrencyJPY)

	err := w.Deposit(amount)

	assert.NoError(t, err)
	assert.Equal(t, int64(10000), w.AvailableBalance.Int64())
}

func TestWallet_Deposit_InactiveWallet(t *testing.T) {
	w := wallet.NewWallet("customer-123", common.CurrencyJPY)
	w.Status = wallet.WalletStatusSuspended
	amount := common.NewMoney(10000, common.CurrencyJPY)

	err := w.Deposit(amount)

	assert.ErrorIs(t, err, wallet.ErrWalletNotActive)
}

func TestWallet_Withdraw(t *testing.T) {
	w := wallet.NewWallet("customer-123", common.CurrencyJPY)
	w.AvailableBalance = common.NewMoney(10000, common.CurrencyJPY)
	amount := common.NewMoney(5000, common.CurrencyJPY)

	err := w.Withdraw(amount)

	assert.NoError(t, err)
	assert.Equal(t, int64(5000), w.AvailableBalance.Int64())
}

func TestWallet_Withdraw_InsufficientBalance(t *testing.T) {
	w := wallet.NewWallet("customer-123", common.CurrencyJPY)
	w.AvailableBalance = common.NewMoney(1000, common.CurrencyJPY)
	amount := common.NewMoney(5000, common.CurrencyJPY)

	err := w.Withdraw(amount)

	assert.ErrorIs(t, err, wallet.ErrInsufficientBalance)
}

func TestWallet_Hold(t *testing.T) {
	w := wallet.NewWallet("customer-123", common.CurrencyJPY)
	w.AvailableBalance = common.NewMoney(10000, common.CurrencyJPY)
	amount := common.NewMoney(3000, common.CurrencyJPY)

	err := w.Hold(amount)

	assert.NoError(t, err)
	assert.Equal(t, int64(7000), w.AvailableBalance.Int64())
	assert.Equal(t, int64(3000), w.HeldBalance.Int64())
}

func TestWallet_ReleaseHold(t *testing.T) {
	w := wallet.NewWallet("customer-123", common.CurrencyJPY)
	w.AvailableBalance = common.NewMoney(7000, common.CurrencyJPY)
	w.HeldBalance = common.NewMoney(3000, common.CurrencyJPY)
	amount := common.NewMoney(2000, common.CurrencyJPY)

	err := w.ReleaseHold(amount)

	assert.NoError(t, err)
	assert.Equal(t, int64(9000), w.AvailableBalance.Int64())
	assert.Equal(t, int64(1000), w.HeldBalance.Int64())
}

func TestWallet_CanWithdraw(t *testing.T) {
	tests := []struct {
		name             string
		availableBalance int64
		withdrawAmount   int64
		status           wallet.WalletStatus
		expected         bool
	}{
		{
			name:             "sufficient balance and active",
			availableBalance: 10000,
			withdrawAmount:   5000,
			status:           wallet.WalletStatusActive,
			expected:         true,
		},
		{
			name:             "insufficient balance",
			availableBalance: 1000,
			withdrawAmount:   5000,
			status:           wallet.WalletStatusActive,
			expected:         false,
		},
		{
			name:             "wallet suspended",
			availableBalance: 10000,
			withdrawAmount:   5000,
			status:           wallet.WalletStatusSuspended,
			expected:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := wallet.NewWallet("customer-123", common.CurrencyJPY)
			w.AvailableBalance = common.NewMoney(tt.availableBalance, common.CurrencyJPY)
			w.Status = tt.status
			amount := common.NewMoney(tt.withdrawAmount, common.CurrencyJPY)

			result := w.CanWithdraw(amount)

			assert.Equal(t, tt.expected, result)
		})
	}
}