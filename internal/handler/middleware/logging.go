package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	RequestIDHeader = "X-Request-ID"
	RequestIDKey    = "request_id"
)

// Logger returns a gin middleware that logs HTTP requests using zap
func Logger(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Generate or extract request ID
		requestID := c.GetHeader(RequestIDHeader)
		if requestID == "" {
			requestID = uuid.New().String()
		}

		// Store request ID in context for downstream handlers
		c.Set(RequestIDKey, requestID)

		// Set request ID in response header
		c.Writer.Header().Set(RequestIDHeader, requestID)

		// Record start time
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		// Create logger with request context
		reqLogger := logger.With(
			zap.String("request_id", requestID),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
		)

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)
		statusCode := c.Writer.Status()

		// Log request completion
		fields := []zap.Field{
			zap.Int("status", statusCode),
			zap.Duration("latency", latency),
			zap.Int("body_size", c.Writer.Size()),
		}

		if len(c.Errors) > 0 {
			// Log errors if any occurred
			for _, e := range c.Errors {
				reqLogger.Error("request error",
					append(fields, zap.Error(e.Err))...,
				)
			}
		} else {
			// Log based on status code
			if statusCode >= 500 {
				reqLogger.Error("server error", fields...)
			} else if statusCode >= 400 {
				reqLogger.Warn("client error", fields...)
			} else {
				reqLogger.Info("request completed", fields...)
			}
		}
	}
}

// GetRequestID extracts the request ID from the gin context
func GetRequestID(c *gin.Context) string {
	if requestID, exists := c.Get(RequestIDKey); exists {
		if id, ok := requestID.(string); ok {
			return id
		}
	}
	return ""
}

// WithRequestLogger returns a logger with request ID attached
func WithRequestLogger(c *gin.Context, logger *zap.Logger) *zap.Logger {
	requestID := GetRequestID(c)
	if requestID != "" {
		return logger.With(zap.String("request_id", requestID))
	}
	return logger
}
