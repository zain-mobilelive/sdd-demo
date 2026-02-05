package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/mobilelive/management-system/internal/usecase"
	"go.uber.org/zap"
)

// WUClient implements the WUVerificationService interface
type WUClient struct {
	baseURL       string
	httpClient    *http.Client
	logger        *zap.Logger
	retryAttempts int
}

// WUClientConfig holds configuration for the WU client
type WUClientConfig struct {
	BaseURL       string
	Timeout       time.Duration
	RetryAttempts int
	Logger        *zap.Logger
}

// NewWUClient creates a new WU verification service client
func NewWUClient(config WUClientConfig) *WUClient {
	return &WUClient{
		baseURL: config.BaseURL,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		logger:        config.Logger,
		retryAttempts: config.RetryAttempts,
	}
}

// wuVerifyRequest represents the request payload to WU service
type wuVerifyRequest struct {
	TransactionID string `json:"transaction_id"`
	OTP           string `json:"otp"`
}

// wuVerifyResponse represents the response from WU service
type wuVerifyResponse struct {
	Valid       bool   `json:"valid"`
	AccessToken string `json:"access_token,omitempty"`
	Message     string `json:"message,omitempty"`
}

// VerifyOTP verifies the OTP with the WU service
func (c *WUClient) VerifyOTP(ctx context.Context, transactionID string, otp string) (*usecase.WUVerificationResponse, error) {
	reqBody := wuVerifyRequest{
		TransactionID: transactionID,
		OTP:           otp,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		c.logger.Error("failed to marshal request",
			zap.String("transaction_id", transactionID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/verify-otp", c.baseURL)

	var lastErr error
	for attempt := 0; attempt <= c.retryAttempts; attempt++ {
		if attempt > 0 {
			c.logger.Warn("retrying WU verification",
				zap.String("transaction_id", transactionID),
				zap.Int("attempt", attempt),
			)
			// Exponential backoff
			time.Sleep(time.Duration(attempt*100) * time.Millisecond)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(jsonData))
		if err != nil {
			lastErr = fmt.Errorf("failed to create request: %w", err)
			continue
		}

		req.Header.Set("Content-Type", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			c.logger.Warn("WU service request failed",
				zap.String("transaction_id", transactionID),
				zap.Int("attempt", attempt),
				zap.Error(err),
			)
			lastErr = err
			continue
		}

		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			c.logger.Error("failed to read response body",
				zap.String("transaction_id", transactionID),
				zap.Error(err),
			)
			lastErr = fmt.Errorf("failed to read response: %w", err)
			continue
		}

		// Check for non-2xx status codes
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			c.logger.Error("WU service returned error",
				zap.String("transaction_id", transactionID),
				zap.Int("status_code", resp.StatusCode),
				zap.String("response", string(body)),
			)
			lastErr = fmt.Errorf("WU service returned status %d", resp.StatusCode)
			continue
		}

		var wuResp wuVerifyResponse
		if err := json.Unmarshal(body, &wuResp); err != nil {
			c.logger.Error("failed to unmarshal response",
				zap.String("transaction_id", transactionID),
				zap.Error(err),
			)
			lastErr = fmt.Errorf("failed to unmarshal response: %w", err)
			continue
		}

		c.logger.Info("WU verification completed",
			zap.String("transaction_id", transactionID),
			zap.Bool("valid", wuResp.Valid),
		)

		return &usecase.WUVerificationResponse{
			Valid:       wuResp.Valid,
			AccessToken: wuResp.AccessToken,
			Message:     wuResp.Message,
		}, nil
	}

	// All attempts failed
	c.logger.Error("all WU verification attempts failed",
		zap.String("transaction_id", transactionID),
		zap.Int("attempts", c.retryAttempts+1),
		zap.Error(lastErr),
	)

	return nil, usecase.ErrWUServiceUnavailable
}
