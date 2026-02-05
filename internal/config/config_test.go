package config

import (
	"os"
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_WithDefaults(t *testing.T) {
	// Reset viper before test
	viper.Reset()

	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)

	// Verify defaults
	assert.Equal(t, 8080, cfg.Server.Port)
	assert.Equal(t, 30*time.Second, cfg.Server.Timeout)
	assert.Equal(t, "localhost", cfg.Database.Host)
	assert.Equal(t, 5432, cfg.Database.Port)
	assert.Equal(t, "postgres", cfg.Database.User)
	assert.Equal(t, "management_system", cfg.Database.Database)
	assert.Equal(t, 25, cfg.Database.MaxConnections)
	assert.Equal(t, "http://localhost:9000", cfg.WUService.URL)
	assert.Equal(t, 1*time.Second, cfg.WUService.Timeout)
	assert.Equal(t, 2, cfg.WUService.RetryAttempts)
	assert.Equal(t, 3, cfg.Verification.MaxAttempts)
	assert.Equal(t, 720, cfg.Verification.AccessTokenExpiry)
	assert.Equal(t, "info", cfg.Logging.Level)
	assert.Equal(t, "json", cfg.Logging.Format)
}

func TestLoad_WithEnvironmentVariables(t *testing.T) {
	// Reset viper and set environment variables
	viper.Reset()
	os.Setenv("SERVER_PORT", "9090")
	os.Setenv("DATABASE_HOST", "db.example.com")
	os.Setenv("DATABASE_USER", "testuser")
	os.Setenv("DATABASE_PASSWORD", "testpass")
	os.Setenv("DATABASE_DATABASE", "testdb")
	os.Setenv("WU_SERVICE_URL", "https://wu.example.com")
	os.Setenv("VERIFICATION_MAX_ATTEMPTS", "5")
	os.Setenv("LOGGING_LEVEL", "debug")

	defer func() {
		os.Unsetenv("SERVER_PORT")
		os.Unsetenv("DATABASE_HOST")
		os.Unsetenv("DATABASE_USER")
		os.Unsetenv("DATABASE_PASSWORD")
		os.Unsetenv("DATABASE_DATABASE")
		os.Unsetenv("WU_SERVICE_URL")
		os.Unsetenv("VERIFICATION_MAX_ATTEMPTS")
		os.Unsetenv("LOGGING_LEVEL")
	}()

	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)

	// Verify environment variables override defaults
	assert.Equal(t, 9090, cfg.Server.Port)
	assert.Equal(t, "db.example.com", cfg.Database.Host)
	assert.Equal(t, "testuser", cfg.Database.User)
	assert.Equal(t, "testpass", cfg.Database.Password)
	assert.Equal(t, "testdb", cfg.Database.Database)
	assert.Equal(t, "https://wu.example.com", cfg.WUService.URL)
	assert.Equal(t, 5, cfg.Verification.MaxAttempts)
	assert.Equal(t, "debug", cfg.Logging.Level)
}

func TestValidate_ValidConfig(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{
			Port:    8080,
			Timeout: 30 * time.Second,
		},
		Database: DatabaseConfig{
			Host:           "localhost",
			Port:           5432,
			User:           "postgres",
			Password:       "postgres",
			Database:       "testdb",
			MaxConnections: 25,
		},
		WUService: WUServiceConfig{
			URL:           "http://localhost:9000",
			Timeout:       1 * time.Second,
			RetryAttempts: 2,
		},
		Verification: VerificationConfig{
			MaxAttempts:        3,
			AccessTokenExpiry: 720,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
		},
	}

	err := cfg.Validate()
	assert.NoError(t, err)
}

func TestValidate_InvalidServerPort(t *testing.T) {
	testCases := []struct {
		name string
		port int
	}{
		{"zero port", 0},
		{"negative port", -1},
		{"port too large", 65536},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{
				Server: ServerConfig{Port: tc.port},
				Database: DatabaseConfig{
					Host:     "localhost",
					User:     "postgres",
					Database: "testdb",
				},
				WUService: WUServiceConfig{
					URL: "http://localhost:9000",
				},
				Verification: VerificationConfig{
					MaxAttempts: 3,
				},
			}

			err := cfg.Validate()
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "invalid server port")
		})
	}
}

func TestValidate_MissingDatabaseHost(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Port: 8080},
		Database: DatabaseConfig{
			Host:     "",
			User:     "postgres",
			Database: "testdb",
		},
		WUService: WUServiceConfig{
			URL: "http://localhost:9000",
		},
		Verification: VerificationConfig{
			MaxAttempts: 3,
		},
	}

	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database host is required")
}

func TestValidate_MissingDatabaseUser(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Port: 8080},
		Database: DatabaseConfig{
			Host:     "localhost",
			User:     "",
			Database: "testdb",
		},
		WUService: WUServiceConfig{
			URL: "http://localhost:9000",
		},
		Verification: VerificationConfig{
			MaxAttempts: 3,
		},
	}

	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database user is required")
}

func TestValidate_MissingDatabaseName(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Port: 8080},
		Database: DatabaseConfig{
			Host:     "localhost",
			User:     "postgres",
			Database: "",
		},
		WUService: WUServiceConfig{
			URL: "http://localhost:9000",
		},
		Verification: VerificationConfig{
			MaxAttempts: 3,
		},
	}

	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database name is required")
}

func TestValidate_MissingWUServiceURL(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Port: 8080},
		Database: DatabaseConfig{
			Host:     "localhost",
			User:     "postgres",
			Database: "testdb",
		},
		WUService: WUServiceConfig{
			URL: "",
		},
		Verification: VerificationConfig{
			MaxAttempts: 3,
		},
	}

	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "WU service URL is required")
}

func TestValidate_InvalidMaxAttempts(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Port: 8080},
		Database: DatabaseConfig{
			Host:     "localhost",
			User:     "postgres",
			Database: "testdb",
		},
		WUService: WUServiceConfig{
			URL: "http://localhost:9000",
		},
		Verification: VerificationConfig{
			MaxAttempts: 0,
		},
	}

	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "max verification attempts must be positive")
}

func TestValidate_DefaultLoggingValues(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Port: 8080},
		Database: DatabaseConfig{
			Host:     "localhost",
			User:     "postgres",
			Database: "testdb",
		},
		WUService: WUServiceConfig{
			URL: "http://localhost:9000",
		},
		Verification: VerificationConfig{
			MaxAttempts: 3,
		},
		Logging: LoggingConfig{
			Level:  "",
			Format: "",
		},
	}

	err := cfg.Validate()
	assert.NoError(t, err)
	assert.Equal(t, "info", cfg.Logging.Level)
	assert.Equal(t, "json", cfg.Logging.Format)
}

func TestConnectionString(t *testing.T) {
	cfg := &Config{
		Database: DatabaseConfig{
			Host:     "db.example.com",
			Port:     5432,
			User:     "testuser",
			Password: "testpass",
			Database: "testdb",
		},
	}

	expected := "host=db.example.com port=5432 user=testuser password=testpass dbname=testdb sslmode=disable"
	actual := cfg.ConnectionString()
	assert.Equal(t, expected, actual)
}
