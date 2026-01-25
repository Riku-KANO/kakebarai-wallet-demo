package common

import (
	"fmt"

	"github.com/shopspring/decimal"
)

type Currency string

const (
	CurrencyJPY Currency = "JPY"
)

type Money struct {
	Amount   decimal.Decimal
	Currency Currency
}

func NewMoney(amount int64, currency Currency) Money {
	return Money{
		Amount:   decimal.NewFromInt(amount),
		Currency: currency,
	}
}

func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, fmt.Errorf("cannot add different currencies: %s and %s", m.Currency, other.Currency)
	}
	return Money{
		Amount:   m.Amount.Add(other.Amount),
		Currency: m.Currency,
	}, nil
}

func (m Money) Subtract(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, fmt.Errorf("cannot subtract different currencies: %s and %s", m.Currency, other.Currency)
	}
	return Money{
		Amount:   m.Amount.Sub(other.Amount),
		Currency: m.Currency,
	}, nil
}

func (m Money) IsNegative() bool {
	return m.Amount.LessThan(decimal.Zero)
}

func (m Money) IsZero() bool {
	return m.Amount.Equal(decimal.Zero)
}

func (m Money) IsPositive() bool {
	return m.Amount.GreaterThan(decimal.Zero)
}

func (m Money) Int64() int64 {
	return m.Amount.IntPart()
}

func (m Money) String() string {
	return fmt.Sprintf("%s %s", m.Amount.String(), m.Currency)
}