package wallet

import "errors"

var (
	ErrWalletNotFound          = errors.New("wallet not found")
	ErrWalletNotActive         = errors.New("wallet is not active")
	ErrInsufficientBalance     = errors.New("insufficient balance")
	ErrInsufficientHeldBalance = errors.New("insufficient held balance")
	ErrInvalidCurrency         = errors.New("invalid currency")
)