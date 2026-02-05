package testhelpers

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/dockertest/v3"
	"github.com/ory/dockertest/v3/docker"
)

const (
	PostgresImage   = "postgres"
	PostgresVersion = "14-alpine"
)

// PostgresContainer represents a test PostgreSQL container
type PostgresContainer struct {
	Pool     *dockertest.Pool
	Resource *dockertest.Resource
	ConnPool *pgxpool.Pool
	DSN      string
}

// SetupPostgres starts a PostgreSQL container for integration tests
func SetupPostgres() (*PostgresContainer, error) {
	pool, err := dockertest.NewPool("")
	if err != nil {
		return nil, fmt.Errorf("failed to connect to docker: %w", err)
	}

	pool.MaxWait = 60 * time.Second

	// Start PostgreSQL container
	resource, err := pool.RunWithOptions(&dockertest.RunOptions{
		Repository: PostgresImage,
		Tag:        PostgresVersion,
		Env: []string{
			"POSTGRES_PASSWORD=testpass",
			"POSTGRES_USER=testuser",
			"POSTGRES_DB=testdb",
			"listen_addresses='*'",
		},
	}, func(config *docker.HostConfig) {
		config.AutoRemove = true
		config.RestartPolicy = docker.RestartPolicy{Name: "no"}
	})

	if err != nil {
		return nil, fmt.Errorf("failed to start resource: %w", err)
	}

	// Exponential backoff to connect to database
	hostPort := resource.GetHostPort("5432/tcp")
	dsn := fmt.Sprintf("postgres://testuser:testpass@%s/testdb?sslmode=disable", hostPort)

	var connPool *pgxpool.Pool

	err = pool.Retry(func() error {
		var retryErr error
		connPool, retryErr = pgxpool.New(context.Background(), dsn)
		if retryErr != nil {
			return retryErr
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		return connPool.Ping(ctx)
	})

	if err != nil {
		if purgeErr := pool.Purge(resource); purgeErr != nil {
			log.Printf("failed to purge resource: %v", purgeErr)
		}
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return &PostgresContainer{
		Pool:     pool,
		Resource: resource,
		ConnPool: connPool,
		DSN:      dsn,
	}, nil
}

// Teardown cleans up the test PostgreSQL container
func (pc *PostgresContainer) Teardown() error {
	if pc.ConnPool != nil {
		pc.ConnPool.Close()
	}

	if err := pc.Pool.Purge(pc.Resource); err != nil {
		return fmt.Errorf("failed to purge resource: %w", err)
	}

	return nil
}

// RunMigrations executes database migrations on the test database
func (pc *PostgresContainer) RunMigrations(migrationsPath string) error {
	// Open sql.DB connection for migrations
	db, err := sql.Open("pgx", pc.DSN)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	// Execute migration files manually (simplified for testing)
	// In production, use golang-migrate library
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS transactions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id VARCHAR(255) NOT NULL,
			user_journey_status VARCHAR(50) NOT NULL,
			session_id VARCHAR(255),
			metadata JSONB,
			verification_attempts INT DEFAULT 0 NOT NULL,
			max_verification_attempts INT DEFAULT 3 NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
			CONSTRAINT check_attempt_limit CHECK (verification_attempts <= max_verification_attempts),
			CONSTRAINT check_status_values CHECK (
				user_journey_status IN (
					'pending',
					'otp_sent',
					'otp_verified',
					'verified',
					'failed',
					'expired'
				)
			)
		);

		CREATE INDEX IF NOT EXISTS idx_transactions_user_id ON transactions(user_id);
		CREATE INDEX IF NOT EXISTS idx_transactions_status ON transactions(user_journey_status);
		CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON transactions(created_at DESC);

		CREATE OR REPLACE FUNCTION update_updated_at_column()
		RETURNS TRIGGER AS $$
		BEGIN
			NEW.updated_at = CURRENT_TIMESTAMP;
			RETURN NEW;
		END;
		$$ language 'plpgsql';

		DROP TRIGGER IF EXISTS update_transactions_updated_at ON transactions;
		CREATE TRIGGER update_transactions_updated_at
			BEFORE UPDATE ON transactions
			FOR EACH ROW
			EXECUTE FUNCTION update_updated_at_column();
	`)

	if err != nil {
		return fmt.Errorf("failed to execute migrations: %w", err)
	}

	return nil
}

// TruncateTables cleans all data from test tables (useful between tests)
func (pc *PostgresContainer) TruncateTables(ctx context.Context) error {
	_, err := pc.ConnPool.Exec(ctx, "TRUNCATE TABLE transactions RESTART IDENTITY CASCADE")
	if err != nil {
		return fmt.Errorf("failed to truncate tables: %w", err)
	}
	return nil
}
