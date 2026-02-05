package testhelpers

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TransactionFixture represents test data for a transaction
type TransactionFixture struct {
	ID                      string
	UserID                  string
	UserJourneyStatus       string
	SessionID               string
	VerificationAttempts    int
	MaxVerificationAttempts int
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

// CreateTransactionFixture inserts a test transaction into the database
func CreateTransactionFixture(ctx context.Context, pool *pgxpool.Pool, fixture TransactionFixture) (string, error) {
	// Generate ID if not provided
	if fixture.ID == "" {
		fixture.ID = uuid.New().String()
	}

	// Set defaults if not provided
	if fixture.UserJourneyStatus == "" {
		fixture.UserJourneyStatus = "pending"
	}
	if fixture.MaxVerificationAttempts == 0 {
		fixture.MaxVerificationAttempts = 3
	}
	if fixture.CreatedAt.IsZero() {
		fixture.CreatedAt = time.Now()
	}
	if fixture.UpdatedAt.IsZero() {
		fixture.UpdatedAt = time.Now()
	}

	query := `
		INSERT INTO transactions (
			id, user_id, user_journey_status, session_id,
			verification_attempts, max_verification_attempts,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`

	var id string
	err := pool.QueryRow(ctx, query,
		fixture.ID,
		fixture.UserID,
		fixture.UserJourneyStatus,
		fixture.SessionID,
		fixture.VerificationAttempts,
		fixture.MaxVerificationAttempts,
		fixture.CreatedAt,
		fixture.UpdatedAt,
	).Scan(&id)

	if err != nil {
		return "", err
	}

	return id, nil
}

// GetTransactionByID retrieves a transaction by ID for test verification
func GetTransactionByID(ctx context.Context, pool *pgxpool.Pool, id string) (*TransactionFixture, error) {
	query := `
		SELECT id, user_id, user_journey_status, session_id,
		       verification_attempts, max_verification_attempts,
		       created_at, updated_at
		FROM transactions
		WHERE id = $1
	`

	var fixture TransactionFixture
	err := pool.QueryRow(ctx, query, id).Scan(
		&fixture.ID,
		&fixture.UserID,
		&fixture.UserJourneyStatus,
		&fixture.SessionID,
		&fixture.VerificationAttempts,
		&fixture.MaxVerificationAttempts,
		&fixture.CreatedAt,
		&fixture.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &fixture, nil
}

// Common test fixtures for different scenarios

// ValidPendingTransaction creates a transaction ready for OTP verification
func ValidPendingTransaction() TransactionFixture {
	return TransactionFixture{
		UserID:                  "user-123",
		UserJourneyStatus:       "otp_sent",
		SessionID:               "session-abc",
		VerificationAttempts:    0,
		MaxVerificationAttempts: 3,
	}
}

// TransactionWithOneAttempt creates a transaction with one failed attempt
func TransactionWithOneAttempt() TransactionFixture {
	return TransactionFixture{
		UserID:                  "user-456",
		UserJourneyStatus:       "otp_sent",
		SessionID:               "session-def",
		VerificationAttempts:    1,
		MaxVerificationAttempts: 3,
	}
}

// TransactionAtMaxAttempts creates a transaction that has reached max attempts
func TransactionAtMaxAttempts() TransactionFixture {
	return TransactionFixture{
		UserID:                  "user-789",
		UserJourneyStatus:       "otp_sent",
		SessionID:               "session-ghi",
		VerificationAttempts:    3,
		MaxVerificationAttempts: 3,
	}
}

// VerifiedTransaction creates an already verified transaction
func VerifiedTransaction() TransactionFixture {
	return TransactionFixture{
		UserID:                  "user-verified",
		UserJourneyStatus:       "verified",
		SessionID:               "session-verified",
		VerificationAttempts:    1,
		MaxVerificationAttempts: 3,
	}
}
