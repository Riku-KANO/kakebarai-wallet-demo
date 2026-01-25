package payment

import "errors"

var (
	ErrPaymentNotFound       = errors.New("payment not found")
	ErrInvalidPaymentStatus  = errors.New("invalid payment status")
	ErrDuplicatePayment      = errors.New("duplicate payment")
	ErrCannotRefund          = errors.New("cannot refund payment in current status")
	ErrRefundExceedsPayment  = errors.New("refund amount exceeds payment amount")
)