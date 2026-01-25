package refund

import "errors"

var (
	ErrRefundNotFound      = errors.New("refund not found")
	ErrInvalidRefundStatus = errors.New("invalid refund status")
	ErrDuplicateRefund     = errors.New("duplicate refund")
)