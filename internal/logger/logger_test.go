package logger

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestNew_ProductionJSON(t *testing.T) {
	logger, err := New("info", "json")
	require.NoError(t, err)
	require.NotNil(t, logger)

	defer logger.Sync()

	// Test that logger is functional
	logger.Info("test message")
}

func TestNew_DevelopmentConsole(t *testing.T) {
	logger, err := New("debug", "console")
	require.NoError(t, err)
	require.NotNil(t, logger)

	defer logger.Sync()

	// Test that logger is functional
	logger.Debug("test debug message")
}

func TestNew_InvalidLevelDefaultsToInfo(t *testing.T) {
	logger, err := New("invalid", "json")
	require.NoError(t, err)
	require.NotNil(t, logger)

	defer logger.Sync()
}

func TestParseLevel(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected zapcore.Level
		hasError bool
	}{
		{"debug level", "debug", zapcore.DebugLevel, false},
		{"info level", "info", zapcore.InfoLevel, false},
		{"warn level", "warn", zapcore.WarnLevel, false},
		{"error level", "error", zapcore.ErrorLevel, false},
		{"dpanic level", "dpanic", zapcore.DPanicLevel, false},
		{"panic level", "panic", zapcore.PanicLevel, false},
		{"fatal level", "fatal", zapcore.FatalLevel, false},
		{"invalid level", "invalid", zapcore.InfoLevel, true},
		{"empty level", "", zapcore.InfoLevel, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			level, err := parseLevel(tc.input)

			assert.Equal(t, tc.expected, level)

			if tc.hasError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestNew_AllLogLevels(t *testing.T) {
	levels := []string{"debug", "info", "warn", "error"}

	for _, level := range levels {
		t.Run(level, func(t *testing.T) {
			logger, err := New(level, "json")
			require.NoError(t, err)
			require.NotNil(t, logger)

			defer logger.Sync()

			// Test logging at the configured level
			switch level {
			case "debug":
				logger.Debug("debug message")
			case "info":
				logger.Info("info message")
			case "warn":
				logger.Warn("warn message")
			case "error":
				logger.Error("error message")
			}
		})
	}
}
