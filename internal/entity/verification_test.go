package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVerificationRequest_Validate_Valid(t *testing.T) {
	req := &VerificationRequest{
		TransactionID: "txn-123",
		UserID:        "user-456",
		OTP:           "123456",
		SessionID:     "session-789",
	}

	err := req.Validate()
	assert.NoError(t, err)
}

func TestVerificationRequest_Validate_MissingTransactionID(t *testing.T) {
	req := &VerificationRequest{
		UserID:    "user-456",
		OTP:       "123456",
		SessionID: "session-789",
	}

	err := req.Validate()
	assert.ErrorIs(t, err, ErrInvalidTransactionID)
}

func TestVerificationRequest_Validate_MissingUserID(t *testing.T) {
	req := &VerificationRequest{
		TransactionID: "txn-123",
		OTP:           "123456",
		SessionID:     "session-789",
	}

	err := req.Validate()
	assert.ErrorIs(t, err, ErrInvalidUserID)
}

func TestVerificationRequest_Validate_MissingSessionID(t *testing.T) {
	req := &VerificationRequest{
		TransactionID: "txn-123",
		UserID:        "user-456",
		OTP:           "123456",
	}

	err := req.Validate()
	assert.ErrorIs(t, err, ErrInvalidSessionID)
}

func TestVerificationRequest_Validate_EmptyOTP(t *testing.T) {
	req := &VerificationRequest{
		TransactionID: "txn-123",
		UserID:        "user-456",
		OTP:           "",
		SessionID:     "session-789",
	}

	err := req.Validate()
	assert.ErrorIs(t, err, ErrInvalidOTP)
}

func TestVerificationRequest_Validate_OTPTooShort(t *testing.T) {
	req := &VerificationRequest{
		TransactionID: "txn-123",
		UserID:        "user-456",
		OTP:           "12345",
		SessionID:     "session-789",
	}

	err := req.Validate()
	assert.ErrorIs(t, err, ErrOTPTooShort)
}

func TestVerificationRequest_Validate_OTPTooLong(t *testing.T) {
	req := &VerificationRequest{
		TransactionID: "txn-123",
		UserID:        "user-456",
		OTP:           "1234567",
		SessionID:     "session-789",
	}

	err := req.Validate()
	assert.ErrorIs(t, err, ErrOTPTooLong)
}

func TestVerificationRequest_Validate_OTPNotNumeric(t *testing.T) {
	req := &VerificationRequest{
		TransactionID: "txn-123",
		UserID:        "user-456",
		OTP:           "12a456",
		SessionID:     "session-789",
	}

	err := req.Validate()
	assert.ErrorIs(t, err, ErrOTPNotNumeric)
}

func TestTransaction_CanAttemptVerification_True(t *testing.T) {
	txn := &Transaction{
		VerificationAttempts:    2,
		MaxVerificationAttempts: 3,
	}

	assert.True(t, txn.CanAttemptVerification())
}

func TestTransaction_CanAttemptVerification_False(t *testing.T) {
	txn := &Transaction{
		VerificationAttempts:    3,
		MaxVerificationAttempts: 3,
	}

	assert.False(t, txn.CanAttemptVerification())
}

func TestTransaction_IncrementAttempts(t *testing.T) {
	txn := &Transaction{
		VerificationAttempts:    0,
		MaxVerificationAttempts: 3,
	}

	txn.IncrementAttempts()
	assert.Equal(t, 1, txn.VerificationAttempts)

	txn.IncrementAttempts()
	assert.Equal(t, 2, txn.VerificationAttempts)
}

func TestTransaction_IsVerified_True(t *testing.T) {
	txn := &Transaction{
		UserJourneyStatus: "verified",
	}

	assert.True(t, txn.IsVerified())
}

func TestTransaction_IsVerified_False(t *testing.T) {
	txn := &Transaction{
		UserJourneyStatus: "pending",
	}

	assert.False(t, txn.IsVerified())
}

func TestNewSuccessResult(t *testing.T) {
	result := NewSuccessResult("token-123", 720)

	assert.True(t, result.Success)
	assert.Equal(t, "OTP verified successfully", result.Message)
	assert.Equal(t, "token-123", result.AccessToken)
	assert.Equal(t, 720, result.AccessTokenExpiry)
	assert.Empty(t, result.ErrorCode)
}

func TestNewErrorResult(t *testing.T) {
	result := NewErrorResult("01", "Invalid OTP", 2)

	assert.False(t, result.Success)
	assert.Equal(t, "Invalid OTP", result.Message)
	assert.Equal(t, "01", result.ErrorCode)
	assert.Equal(t, 2, result.RemainingAttempts)
	assert.Empty(t, result.AccessToken)
}
