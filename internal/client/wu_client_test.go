package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mobilelive/management-system/internal/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewWUClient(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	config := WUClientConfig{
		BaseURL:       "http://localhost:9000",
		Timeout:       1 * time.Second,
		RetryAttempts: 2,
		Logger:        logger,
	}

	client := NewWUClient(config)

	assert.NotNil(t, client)
	assert.Equal(t, "http://localhost:9000", client.baseURL)
	assert.Equal(t, 2, client.retryAttempts)
}

func TestWUClient_VerifyOTP_Success(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/verify-otp", r.URL.Path)
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		// Verify request body
		var reqBody wuVerifyRequest
		err := json.NewDecoder(r.Body).Decode(&reqBody)
		require.NoError(t, err)
		assert.Equal(t, "txn-123", reqBody.TransactionID)
		assert.Equal(t, "123456", reqBody.OTP)

		// Send success response
		resp := wuVerifyResponse{
			Valid:       true,
			AccessToken: "token-abc-123",
			Message:     "OTP verified successfully",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	logger, _ := zap.NewDevelopment()
	client := NewWUClient(WUClientConfig{
		BaseURL:       server.URL,
		Timeout:       5 * time.Second,
		RetryAttempts: 2,
		Logger:        logger,
	})

	ctx := context.Background()
	result, err := client.VerifyOTP(ctx, "txn-123", "123456")

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.Valid)
	assert.Equal(t, "token-abc-123", result.AccessToken)
	assert.Equal(t, "OTP verified successfully", result.Message)
}

func TestWUClient_VerifyOTP_InvalidOTP(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := wuVerifyResponse{
			Valid:   false,
			Message: "Invalid OTP",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	logger, _ := zap.NewDevelopment()
	client := NewWUClient(WUClientConfig{
		BaseURL:       server.URL,
		Timeout:       5 * time.Second,
		RetryAttempts: 2,
		Logger:        logger,
	})

	ctx := context.Background()
	result, err := client.VerifyOTP(ctx, "txn-123", "999999")

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.False(t, result.Valid)
	assert.Empty(t, result.AccessToken)
	assert.Equal(t, "Invalid OTP", result.Message)
}

func TestWUClient_VerifyOTP_ServerError_WithRetry(t *testing.T) {
	attemptCount := 0

	// Create mock server that fails initially then succeeds
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attemptCount++
		if attemptCount <= 2 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		resp := wuVerifyResponse{
			Valid:       true,
			AccessToken: "token-after-retry",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	logger, _ := zap.NewDevelopment()
	client := NewWUClient(WUClientConfig{
		BaseURL:       server.URL,
		Timeout:       5 * time.Second,
		RetryAttempts: 2,
		Logger:        logger,
	})

	ctx := context.Background()
	result, err := client.VerifyOTP(ctx, "txn-123", "123456")

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.Valid)
	assert.Equal(t, "token-after-retry", result.AccessToken)
	assert.Equal(t, 3, attemptCount) // Initial attempt + 2 retries
}

func TestWUClient_VerifyOTP_AllAttemptsFail(t *testing.T) {
	// Create mock server that always fails
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	logger, _ := zap.NewDevelopment()
	client := NewWUClient(WUClientConfig{
		BaseURL:       server.URL,
		Timeout:       5 * time.Second,
		RetryAttempts: 2,
		Logger:        logger,
	})

	ctx := context.Background()
	result, err := client.VerifyOTP(ctx, "txn-123", "123456")

	assert.Nil(t, result)
	assert.ErrorIs(t, err, usecase.ErrWUServiceUnavailable)
}

func TestWUClient_VerifyOTP_Timeout(t *testing.T) {
	// Create mock server with delay
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	logger, _ := zap.NewDevelopment()
	client := NewWUClient(WUClientConfig{
		BaseURL:       server.URL,
		Timeout:       100 * time.Millisecond, // Very short timeout
		RetryAttempts: 1,
		Logger:        logger,
	})

	ctx := context.Background()
	result, err := client.VerifyOTP(ctx, "txn-123", "123456")

	assert.Nil(t, result)
	assert.ErrorIs(t, err, usecase.ErrWUServiceUnavailable)
}

func TestWUClient_VerifyOTP_ContextCancellation(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(1 * time.Second)
	}))
	defer server.Close()

	logger, _ := zap.NewDevelopment()
	client := NewWUClient(WUClientConfig{
		BaseURL:       server.URL,
		Timeout:       5 * time.Second,
		RetryAttempts: 2,
		Logger:        logger,
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	result, err := client.VerifyOTP(ctx, "txn-123", "123456")

	assert.Nil(t, result)
	assert.ErrorIs(t, err, usecase.ErrWUServiceUnavailable)
}
