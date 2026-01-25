package ledger

import "errors"

var (
	ErrInvalidTransactionStatus = errors.New("invalid transaction status")
	ErrUnbalancedTransaction    = errors.New("transaction entries are not balanced")
	ErrInsufficientBalance      = errors.New("insufficient balance")
	ErrDuplicateTransaction     = errors.New("duplicate transaction")
)