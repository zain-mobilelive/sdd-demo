package entity

import (
	"errors"
	"time"
)

var (
	ErrInvalidTransactionID   = errors.New("transaction_id is required")
	ErrInvalidUserID          = errors.New("user_id is required")
	ErrInvalidOTP             = errors.New("otp is required and must be 6 digits")
	ErrInvalidSessionID       = errors.New("session_id is required")
	ErrInvalidMaxAttempts     = errors.New("max_verification_attempts must be positive")
	ErrOTPTooShort            = errors.New("otp must be at least 6 characters")
	ErrOTPTooLong             = errors.New("otp must be at most 6 characters")
	ErrOTPNotNumeric          = errors.New("otp must contain only digits")
)

// VerificationRequest represents an OTP verification request from a client
type VerificationRequest struct {
	TransactionID string `json:"transaction_id" binding:"required"`
	UserID        string `json:"user_id" binding:"required"`
	OTP           string `json:"otp" binding:"required"`
	SessionID     string `json:"session_id" binding:"required"`
}

// Validate validates the verification request
func (v *VerificationRequest) Validate() error {
	if v.TransactionID == "" {
		return ErrInvalidTransactionID
	}

	if v.UserID == "" {
		return ErrInvalidUserID
	}

	if v.SessionID == "" {
		return ErrInvalidSessionID
	}

	if err := validateOTP(v.OTP); err != nil {
		return err
	}

	return nil
}

// validateOTP validates the OTP format
func validateOTP(otp string) error {
	if otp == "" {
		return ErrInvalidOTP
	}

	if len(otp) < 6 {
		return ErrOTPTooShort
	}

	if len(otp) > 6 {
		return ErrOTPTooLong
	}

	// Check if all characters are digits
	for _, ch := range otp {
		if ch < '0' || ch > '9' {
			return ErrOTPNotNumeric
		}
	}

	return nil
}

// Transaction represents a user journey transaction in the database
type Transaction struct {
	ID                       string
	UserID                   string
	UserJourneyStatus        string
	SessionID                string
	VerificationAttempts     int
	MaxVerificationAttempts  int
	Metadata                 map[string]interface{}
	CreatedAt                time.Time
	UpdatedAt                time.Time
}

// CanAttemptVerification checks if another verification attempt is allowed
func (t *Transaction) CanAttemptVerification() bool {
	return t.VerificationAttempts < t.MaxVerificationAttempts
}

// IncrementAttempts increments the verification attempt counter
func (t *Transaction) IncrementAttempts() {
	t.VerificationAttempts++
}

// IsVerified checks if the transaction is in verified status
func (t *Transaction) IsVerified() bool {
	return t.UserJourneyStatus == "verified"
}

// VerificationResult represents the result of an OTP verification attempt
type VerificationResult struct {
	Success           bool
	Message           string
	ErrorCode         string
	AccessToken       string
	AccessTokenExpiry int
	RemainingAttempts int
}

// NewSuccessResult creates a successful verification result
func NewSuccessResult(accessToken string, expiryMinutes int) *VerificationResult {
	return &VerificationResult{
		Success:           true,
		Message:           "OTP verified successfully",
		AccessToken:       accessToken,
		AccessTokenExpiry: expiryMinutes,
	}
}

// NewErrorResult creates an error verification result
func NewErrorResult(errorCode string, message string, remainingAttempts int) *VerificationResult {
	return &VerificationResult{
		Success:           false,
		Message:           message,
		ErrorCode:         errorCode,
		RemainingAttempts: remainingAttempts,
	}
}
