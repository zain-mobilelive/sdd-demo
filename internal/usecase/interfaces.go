package usecase

import (
	"context"

	"github.com/mobilelive/management-system/internal/entity"
)

// TransactionRepository defines the interface for transaction data access
type TransactionRepository interface {
	// GetByID retrieves a transaction by its ID
	GetByID(ctx context.Context, transactionID string) (*entity.Transaction, error)

	// Update updates a transaction in the database
	Update(ctx context.Context, transaction *entity.Transaction) error

	// UpdateStatus updates only the user journey status
	UpdateStatus(ctx context.Context, transactionID string, status string) error

	// IncrementVerificationAttempts increments the verification attempt counter
	IncrementVerificationAttempts(ctx context.Context, transactionID string) error
}

// WUVerificationService defines the interface for WU verification service
type WUVerificationService interface {
	// VerifyOTP verifies the OTP with the WU service
	VerifyOTP(ctx context.Context, transactionID string, otp string) (*WUVerificationResponse, error)
}

// WUVerificationResponse represents the response from WU verification service
type WUVerificationResponse struct {
	Valid       bool
	AccessToken string
	Message     string
}
