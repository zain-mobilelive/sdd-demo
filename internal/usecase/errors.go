package usecase

import "errors"

var (
	// Business logic errors
	ErrTransactionNotFound      = errors.New("transaction not found")
	ErrInvalidOTP               = errors.New("invalid OTP provided")
	ErrMaxAttemptsExceeded      = errors.New("maximum verification attempts exceeded")
	ErrTransactionAlreadyVerified = errors.New("transaction already verified")
	ErrWUServiceUnavailable     = errors.New("WU service is unavailable")
	ErrInvalidTransactionState  = errors.New("transaction is in invalid state")

	// Repository errors
	ErrDatabaseConnection = errors.New("database connection failed")
	ErrDatabaseQuery      = errors.New("database query failed")
	ErrDatabaseUpdate     = errors.New("database update failed")
)
