package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	Server       ServerConfig
	Database     DatabaseConfig
	WUService    WUServiceConfig
	Verification VerificationConfig
	Logging      LoggingConfig
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Port    int
	Timeout time.Duration
}

// DatabaseConfig holds PostgreSQL database configuration
type DatabaseConfig struct {
	Host           string
	Port           int
	User           string
	Password       string
	Database       string
	MaxConnections int
}

// WUServiceConfig holds WU verification service configuration
type WUServiceConfig struct {
	URL           string
	Timeout       time.Duration
	RetryAttempts int
}

// VerificationConfig holds OTP verification settings
type VerificationConfig struct {
	MaxAttempts        int
	AccessTokenExpiry int
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level  string
	Format string
}

// Load reads configuration from environment variables and config files
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")

	// Set defaults
	setDefaults()

	// Bind specific environment variables
	bindEnvVars()

	// Read config file (optional - env vars take precedence)
	if err := viper.ReadInConfig(); err != nil {
		// Config file not found is acceptable - we can run with env vars only
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	var cfg Config

	// Server configuration
	cfg.Server.Port = viper.GetInt("server.port")
	cfg.Server.Timeout = viper.GetDuration("server.timeout")

	// Database configuration
	cfg.Database.Host = viper.GetString("database.host")
	cfg.Database.Port = viper.GetInt("database.port")
	cfg.Database.User = viper.GetString("database.user")
	cfg.Database.Password = viper.GetString("database.password")
	cfg.Database.Database = viper.GetString("database.database")
	cfg.Database.MaxConnections = viper.GetInt("database.max_connections")

	// WU Service configuration
	cfg.WUService.URL = viper.GetString("wu_service.url")
	cfg.WUService.Timeout = viper.GetDuration("wu_service.timeout")
	cfg.WUService.RetryAttempts = viper.GetInt("wu_service.retry_attempts")

	// Verification configuration
	cfg.Verification.MaxAttempts = viper.GetInt("verification.max_attempts")
	cfg.Verification.AccessTokenExpiry = viper.GetInt("verification.access_token_expiry")

	// Logging configuration
	cfg.Logging.Level = viper.GetString("logging.level")
	cfg.Logging.Format = viper.GetString("logging.format")

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &cfg, nil
}

func bindEnvVars() {
	// Server
	viper.BindEnv("server.port", "SERVER_PORT")
	viper.BindEnv("server.timeout", "SERVER_TIMEOUT")

	// Database
	viper.BindEnv("database.host", "DATABASE_HOST")
	viper.BindEnv("database.port", "DATABASE_PORT")
	viper.BindEnv("database.user", "DATABASE_USER")
	viper.BindEnv("database.password", "DATABASE_PASSWORD")
	viper.BindEnv("database.database", "DATABASE_DATABASE")
	viper.BindEnv("database.max_connections", "DATABASE_MAX_CONNECTIONS")

	// WU Service
	viper.BindEnv("wu_service.url", "WU_SERVICE_URL")
	viper.BindEnv("wu_service.timeout", "WU_SERVICE_TIMEOUT")
	viper.BindEnv("wu_service.retry_attempts", "WU_SERVICE_RETRY_ATTEMPTS")

	// Verification
	viper.BindEnv("verification.max_attempts", "VERIFICATION_MAX_ATTEMPTS")
	viper.BindEnv("verification.access_token_expiry", "VERIFICATION_ACCESS_TOKEN_EXPIRY")

	// Logging
	viper.BindEnv("logging.level", "LOGGING_LEVEL")
	viper.BindEnv("logging.format", "LOGGING_FORMAT")
}

// Validate checks if configuration values are valid
func (c *Config) Validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	if c.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}

	if c.Database.User == "" {
		return fmt.Errorf("database user is required")
	}

	if c.Database.Database == "" {
		return fmt.Errorf("database name is required")
	}

	if c.WUService.URL == "" {
		return fmt.Errorf("WU service URL is required")
	}

	if c.Verification.MaxAttempts <= 0 {
		return fmt.Errorf("max verification attempts must be positive")
	}

	if c.Logging.Level == "" {
		c.Logging.Level = "info"
	}

	if c.Logging.Format == "" {
		c.Logging.Format = "json"
	}

	return nil
}

// ConnectionString returns the PostgreSQL connection string
func (c *Config) ConnectionString() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.Database,
	)
}

func setDefaults() {
	// Server defaults
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.timeout", 30*time.Second)

	// Database defaults
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "postgres")
	viper.SetDefault("database.password", "postgres")
	viper.SetDefault("database.database", "management_system")
	viper.SetDefault("database.max_connections", 25)

	// WU Service defaults
	viper.SetDefault("wu_service.url", "http://localhost:9000")
	viper.SetDefault("wu_service.timeout", 1*time.Second)
	viper.SetDefault("wu_service.retry_attempts", 2)

	// Verification defaults
	viper.SetDefault("verification.max_attempts", 3)
	viper.SetDefault("verification.access_token_expiry", 720)

	// Logging defaults
	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.format", "json")
}
