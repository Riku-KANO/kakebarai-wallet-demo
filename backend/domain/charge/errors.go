package charge

import "errors"

var (
	ErrChargeNotFound      = errors.New("charge not found")
	ErrInvalidChargeStatus = errors.New("invalid charge status")
	ErrDuplicateCharge     = errors.New("duplicate charge")
)