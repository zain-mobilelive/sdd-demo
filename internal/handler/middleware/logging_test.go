package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestLogger_GeneratesRequestID(t *testing.T) {
	// Create test logger
	logger, err := zap.NewDevelopment()
	require.NoError(t, err)

	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create router with logging middleware
	router := gin.New()
	router.Use(Logger(logger))

	router.GET("/test", func(c *gin.Context) {
		requestID := GetRequestID(c)
		assert.NotEmpty(t, requestID)

		// Verify it's a valid UUID
		_, err := uuid.Parse(requestID)
		assert.NoError(t, err)

		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	// Make request
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	// Verify response header contains request ID
	requestID := w.Header().Get(RequestIDHeader)
	assert.NotEmpty(t, requestID)
}

func TestLogger_UsesProvidedRequestID(t *testing.T) {
	// Create test logger
	logger, err := zap.NewDevelopment()
	require.NoError(t, err)

	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create router with logging middleware
	router := gin.New()
	router.Use(Logger(logger))

	expectedID := "test-request-id-123"

	router.GET("/test", func(c *gin.Context) {
		requestID := GetRequestID(c)
		assert.Equal(t, expectedID, requestID)
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	// Make request with custom request ID
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set(RequestIDHeader, expectedID)
	router.ServeHTTP(w, req)

	// Verify response header contains the same request ID
	requestID := w.Header().Get(RequestIDHeader)
	assert.Equal(t, expectedID, requestID)
}

func TestLogger_LogsSuccessfulRequest(t *testing.T) {
	// Create test logger
	logger, err := zap.NewDevelopment()
	require.NoError(t, err)

	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create router with logging middleware
	router := gin.New()
	router.Use(Logger(logger))

	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	// Make request
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test?param=value", nil)
	router.ServeHTTP(w, req)

	// Verify successful response
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestLogger_LogsClientError(t *testing.T) {
	// Create test logger
	logger, err := zap.NewDevelopment()
	require.NoError(t, err)

	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create router with logging middleware
	router := gin.New()
	router.Use(Logger(logger))

	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
	})

	// Make request
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	// Verify client error response
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestLogger_LogsServerError(t *testing.T) {
	// Create test logger
	logger, err := zap.NewDevelopment()
	require.NoError(t, err)

	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create router with logging middleware
	router := gin.New()
	router.Use(Logger(logger))

	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	})

	// Make request
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	// Verify server error response
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestGetRequestID_ReturnsEmptyWhenNotSet(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	requestID := GetRequestID(c)
	assert.Empty(t, requestID)
}

func TestGetRequestID_ReturnsSetID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	expectedID := "test-id-456"
	c.Set(RequestIDKey, expectedID)

	requestID := GetRequestID(c)
	assert.Equal(t, expectedID, requestID)
}

func TestWithRequestLogger_AddsRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	logger, err := zap.NewDevelopment()
	require.NoError(t, err)

	requestID := "test-request-789"
	c.Set(RequestIDKey, requestID)

	reqLogger := WithRequestLogger(c, logger)
	assert.NotNil(t, reqLogger)
}

func TestWithRequestLogger_NoRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	logger, err := zap.NewDevelopment()
	require.NoError(t, err)

	reqLogger := WithRequestLogger(c, logger)
	assert.NotNil(t, reqLogger)
	assert.Equal(t, logger, reqLogger) // Should return the same logger
}
