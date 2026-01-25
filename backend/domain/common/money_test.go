package common_test

import (
	"testing"

	"github.com/kakebarai/wallet-backend/domain/common"
	"github.com/stretchr/testify/assert"
)

func TestNewMoney(t *testing.T) {
	money := common.NewMoney(10000, common.CurrencyJPY)

	assert.Equal(t, int64(10000), money.Int64())
	assert.Equal(t, common.CurrencyJPY, money.Currency)
	assert.Equal(t, "10000 JPY", money.String())
}

func TestMoney_Add(t *testing.T) {
	money1 := common.NewMoney(10000, common.CurrencyJPY)
	money2 := common.NewMoney(5000, common.CurrencyJPY)

	result, err := money1.Add(money2)

	assert.NoError(t, err)
	assert.Equal(t, int64(15000), result.Int64())
	assert.Equal(t, common.CurrencyJPY, result.Currency)
}

func TestMoney_Add_DifferentCurrencies(t *testing.T) {
	money1 := common.NewMoney(10000, common.CurrencyJPY)
	money2 := common.NewMoney(100, common.Currency("USD"))

	result, err := money1.Add(money2)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot add different currencies")
	assert.Equal(t, int64(0), result.Int64())
}

func TestMoney_Subtract(t *testing.T) {
	money1 := common.NewMoney(10000, common.CurrencyJPY)
	money2 := common.NewMoney(3000, common.CurrencyJPY)

	result, err := money1.Subtract(money2)

	assert.NoError(t, err)
	assert.Equal(t, int64(7000), result.Int64())
	assert.Equal(t, common.CurrencyJPY, result.Currency)
}

func TestMoney_Subtract_DifferentCurrencies(t *testing.T) {
	money1 := common.NewMoney(10000, common.CurrencyJPY)
	money2 := common.NewMoney(100, common.Currency("USD"))

	result, err := money1.Subtract(money2)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot subtract different currencies")
	assert.Equal(t, int64(0), result.Int64())
}

func TestMoney_IsNegative(t *testing.T) {
	tests := []struct {
		name     string
		amount   int64
		expected bool
	}{
		{"positive amount", 10000, false},
		{"zero amount", 0, false},
		{"negative amount", -5000, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			money := common.NewMoney(tt.amount, common.CurrencyJPY)
			assert.Equal(t, tt.expected, money.IsNegative())
		})
	}
}

func TestMoney_IsZero(t *testing.T) {
	tests := []struct {
		name     string
		amount   int64
		expected bool
	}{
		{"positive amount", 10000, false},
		{"zero amount", 0, true},
		{"negative amount", -5000, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			money := common.NewMoney(tt.amount, common.CurrencyJPY)
			assert.Equal(t, tt.expected, money.IsZero())
		})
	}
}

func TestMoney_IsPositive(t *testing.T) {
	tests := []struct {
		name     string
		amount   int64
		expected bool
	}{
		{"positive amount", 10000, true},
		{"zero amount", 0, false},
		{"negative amount", -5000, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			money := common.NewMoney(tt.amount, common.CurrencyJPY)
			assert.Equal(t, tt.expected, money.IsPositive())
		})
	}
}

func TestMoney_SubtractResultingInNegative(t *testing.T) {
	money1 := common.NewMoney(5000, common.CurrencyJPY)
	money2 := common.NewMoney(10000, common.CurrencyJPY)

	result, err := money1.Subtract(money2)

	assert.NoError(t, err)
	assert.Equal(t, int64(-5000), result.Int64())
	assert.True(t, result.IsNegative())
}