# Quickstart Guide: Verify OTP API

**Feature**: Verify OTP API (001-verify-otp-api)  
**Date**: 2026-01-30  
**Audience**: Developers implementing or testing the Verify OTP API

## Overview

The Verify OTP API provides a single POST endpoint `/v1/verify-otp` for validating 6-digit SMS-based one-time passwords. This guide covers development setup, testing approaches, and implementation workflow following Test-Driven Development (TDD) and Clean Architecture principles.

## Prerequisites

### Required Software
- Go 1.21 or later
- PostgreSQL 14+ (local or Docker)
- Git
- Make (optional, for Makefile targets)
- Docker & Docker Compose (for integration tests and local development)

### Recommended Tools
- golangci-lint (for linting)
- migrate CLI (for database migrations)
- hey or vegeta (for load testing)
- Postman or curl (for manual API testing)

## Development Environment Setup

### 1. Clone Repository and Checkout Branch

```bash
git clone <repository-url>
cd management-system
git checkout 001-verify-otp-api
```

### 2. Install Go Dependencies

```bash
go mod download
go mod verify
```

### 3. Start PostgreSQL Database

**Option A: Docker Compose (Recommended)**
```bash
docker-compose up -d postgres

# Verify PostgreSQL is running
docker-compose ps
docker-compose logs postgres
```

**Option B: Local PostgreSQL**
```bash
# macOS with Homebrew
brew install postgresql@14
brew services start postgresql@14

# Create database
createdb management_system
```

### 4. Run Database Migrations

```bash
# Install migrate CLI (if not installed)
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run migrations
migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/management_system?sslmode=disable" up

# Verify migrations
psql management_system -c "\d transactions"
```

### 5. Configure Environment Variables

Create `.env` file in project root:

```bash
# Server Configuration
SERVER_PORT=8080
SERVER_TIMEOUT=30s

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=management_system
DB_MAX_CONNECTIONS=25

# WU Service Configuration (mock for development)
WU_SERVICE_URL=http://localhost:9000
WU_SERVICE_TIMEOUT=1s
WU_SERVICE_RETRY_ATTEMPTS=2

# Verification Configuration
MAX_VERIFICATION_ATTEMPTS=3
ACCESS_TOKEN_EXPIRY=720

# Logging Configuration
LOG_LEVEL=debug  # Use 'info' in production
LOG_FORMAT=console  # Use 'json' in production
```

Load environment:
```bash
export $(cat .env | xargs)
```

### 6. Verify Setup

```bash
# Run tests to verify setup
go test ./... -v

# Build application
go build -o bin/api cmd/api/main.go

# Run application (requires WU service mock)
./bin/api
```

## Test-Driven Development Workflow

Following constitution principle II (Test-First Development), all code must be written using TDD.

### Phase 1: Write Tests (RED)

**1. Handler Layer Tests**
```bash
# File: internal/handler/verify_otp_handler_test.go

# Test cases to write:
- TestValidateOTP_ValidFormat (6-digit numeric)
- TestValidateOTP_InvalidLength (not 6 digits)
- TestValidateOTP_NonNumeric (contains letters)
- TestValidateDeviceType_SMS (valid)
- TestValidateDeviceType_Empty (defaults to SMS)
- TestValidateDeviceType_Invalid (not SMS)
- TestVerifyOTPHandler_Success (mock use case success)
- TestVerifyOTPHandler_ValidationError (returns 400)
- TestVerifyOTPHandler_BusinessError (returns 400/500)
```

Run tests (should FAIL):
```bash
go test ./internal/handler/... -v
```

**2. Use Case Layer Tests**
```bash
# File: internal/usecase/verify_otp_usecase_test.go

# Test cases to write:
- TestVerifyOTP_Success (valid OTP, passes all checks)
- TestVerifyOTP_AttemptLimitExceeded (returns error code 03)
- TestVerifyOTP_WUServiceFails (returns error code 04)
- TestVerifyOTP_DatabaseUpdateFails (returns error)
- TestVerifyOTP_TransactionStatusUpdated (verifies status change)
```

Run tests (should FAIL):
```bash
go test ./internal/usecase/... -v
```

**3. Repository Layer Tests**
```bash
# File: internal/repository/transaction_repository_test.go

# Test cases to write:
- TestGetTransaction_Found (returns transaction)
- TestGetTransaction_NotFound (returns error)
- TestUpdateStatus_Success (updates status)
- TestIncrementAttempts_Success (increments counter)
- TestIncrementAttempts_ExceedsLimit (constraint violation)
- TestAtomicUpdate_Success (status + attempts in transaction)
```

Run tests (should FAIL):
```bash
go test ./internal/repository/... -v
```

### Phase 2: Implement Code (GREEN)

**1. Implement Handler Layer**
```bash
# Files to create:
internal/handler/verify_otp_handler.go
internal/handler/request.go
internal/handler/response.go
internal/handler/error_mapper.go
```

Run tests:
```bash
go test ./internal/handler/... -v
# Tests should PASS
```

**2. Implement Use Case Layer**
```bash
# Files to create:
internal/usecase/verify_otp_usecase.go
internal/usecase/interfaces.go
internal/usecase/errors.go
```

Run tests:
```bash
go test ./internal/usecase/... -v
# Tests should PASS
```

**3. Implement Repository Layer**
```bash
# Files to create:
internal/repository/transaction_repository.go
internal/repository/models.go
```

Run tests:
```bash
go test ./internal/repository/... -v
# Tests should PASS
```

### Phase 3: Refactor (REFACTOR)

- Extract common validation logic
- Improve error messages
- Optimize database queries
- Add documentation comments
- Run linters

```bash
golangci-lint run ./...
go test ./... -v  # Ensure tests still pass
```

### Phase 4: Integration Tests

**1. Write Integration Tests**
```bash
# File: tests/integration/verify_otp_integration_test.go

# Test cases:
- TestIntegration_FullFlow_Success
- TestIntegration_FullFlow_InvalidOTP
- TestIntegration_FullFlow_AttemptLimit
- TestIntegration_ConcurrentRequests (100 concurrent)
```

**2. Run Integration Tests**
```bash
# Start test database
docker-compose -f tests/integration/docker-compose.test.yml up -d

# Run integration tests
go test ./tests/integration/... -v

# Cleanup
docker-compose -f tests/integration/docker-compose.test.yml down -v
```

## Running the Application

### Development Mode

```bash
# Terminal 1: Start PostgreSQL
docker-compose up postgres

# Terminal 2: Start WU Service Mock (for development)
# Create a simple mock server or use the real WU service
go run cmd/mock-wu/main.go  # If mock exists

# Terminal 3: Start API Server
go run cmd/api/main.go

# Logs should show:
# {"level":"info","msg":"Starting server","port":8080}
# {"level":"info","msg":"Database connected","host":"localhost"}
```

### Production Mode

```bash
# Build binary
go build -o bin/api cmd/api/main.go

# Run with production config
export LOG_LEVEL=info
export LOG_FORMAT=json
./bin/api
```

## Testing the API

### Using curl

**Successful Verification**:
```bash
curl -X POST http://localhost:8080/v1/verify-otp \
  -H "Content-Type: application/json" \
  -d '{
    "data": {
      "otp": "123456",
      "deviceAuthType": "SMS"
    }
  }'

# Expected Response (200):
# {
#   "status": {
#     "code": "00",
#     "description": "Success",
#     "customMessage": {
#       "message": "",
#       "language": "EN"
#     }
#   },
#   "data": {
#     "accessTokenExpiry": "720",
#     "atCount": "1"
#   },
#   "errors": null
# }
```

**Invalid OTP Format**:
```bash
curl -X POST http://localhost:8080/v1/verify-otp \
  -H "Content-Type: application/json" \
  -d '{
    "data": {
      "otp": "12345",
      "deviceAuthType": "SMS"
    }
  }'

# Expected Response (400):
# {
#   "status": {
#     "code": "06",
#     "description": "Error",
#     "customMessage": {
#       "message": "FAILED",
#       "language": "EN"
#     }
#   },
#   "data": null,
#   "errors": [
#     {
#       "code": "01",
#       "description": "Mandatory Data missing or invalid (OTP)"
#     }
#   ]
# }
```

**Invalid Device Type**:
```bash
curl -X POST http://localhost:8080/v1/verify-otp \
  -H "Content-Type: application/json" \
  -d '{
    "data": {
      "otp": "123456",
      "deviceAuthType": "EMAIL"
    }
  }'

# Expected Response (400):
# Error code "02"
```

### Load Testing

```bash
# Install hey
go install github.com/rakyll/hey@latest

# Test with 100 concurrent requests (per SC-007)
hey -n 1000 -c 100 -m POST \
  -H "Content-Type: application/json" \
  -d '{"data":{"otp":"123456","deviceAuthType":"SMS"}}' \
  http://localhost:8080/v1/verify-otp

# Verify:
# - All requests complete successfully
# - 95th percentile < 2 seconds (SC-001)
# - No connection errors
```

## Code Coverage

```bash
# Run tests with coverage
go test ./... -coverprofile=coverage.out

# View coverage summary
go tool cover -func=coverage.out

# Generate HTML coverage report
go tool cover -html=coverage.out -o coverage.html

# Open in browser
open coverage.html

# Verify:
# - Overall coverage >= 80%
# - Critical paths (authentication, data integrity) = 100%
```

## Debugging Tips

### Enable Debug Logging

```bash
export LOG_LEVEL=debug
go run cmd/api/main.go
```

Debug logs will show:
- Request payloads (with masked OTP)
- Validation steps
- Database queries with execution time
- WU service requests/responses
- Error stack traces

### Database Query Inspection

```bash
# Connect to database
psql management_system

# Check transaction records
SELECT id, user_journey_status, verification_attempts, max_verification_attempts 
FROM transactions 
ORDER BY updated_at DESC 
LIMIT 10;

# Check specific transaction
SELECT * FROM transactions WHERE id = '<transaction-id>';

# Monitor slow queries
SELECT * FROM pg_stat_statements 
WHERE query LIKE '%transactions%' 
ORDER BY mean_exec_time DESC;
```

### Common Issues

**Issue: "connection refused" to PostgreSQL**
```bash
# Check if PostgreSQL is running
docker-compose ps postgres

# Check PostgreSQL logs
docker-compose logs postgres

# Restart PostgreSQL
docker-compose restart postgres
```

**Issue: "WU service unavailable"**
```bash
# Verify WU service URL in .env
echo $WU_SERVICE_URL

# Check if WU service (or mock) is running
curl -X POST $WU_SERVICE_URL/verify -d '{"otp":"123456"}'

# Check WU service timeout setting
echo $WU_SERVICE_TIMEOUT
```

**Issue: Tests failing with "database does not exist"**
```bash
# Create test database
createdb management_system_test

# Run migrations on test database
migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/management_system_test?sslmode=disable" up
```

## Next Steps

1. **Review Specification**: [spec.md](spec.md) for complete requirements
2. **Review Plan**: [plan.md](plan.md) for architecture details
3. **Review Data Model**: [data-model.md](data-model.md) for entities and schema
4. **Review API Contract**: [contracts/verify-otp-openapi.yaml](contracts/verify-otp-openapi.yaml)
5. **Start Implementation**: Follow TDD workflow above
6. **Run Quality Gates**: Before committing code:
   ```bash
   # Run all tests
   go test ./... -v
   
   # Check coverage
   go test ./... -coverprofile=coverage.out
   go tool cover -func=coverage.out | grep total
   
   # Run linters
   golangci-lint run ./...
   
   # Format code
   gofmt -w .
   goimports -w .
   
   # Security scan
   gosec ./...
   
   # Vulnerability check
   go list -json -m all | nancy sleuth
   ```

## Architecture Layers Summary

- **Handler Layer** (`internal/handler/`): HTTP request handling, validation, response formatting
- **Use Case Layer** (`internal/usecase/`): Business logic, OTP verification workflow, attempt limiting
- **Repository Layer** (`internal/repository/`): Database access, transaction management
- **Entity Layer** (`internal/entity/`): Domain models, shared across layers
- **Client Layer** (`internal/client/`): WU service HTTP client

**Dependency Direction**: Handler → UseCase → Repository (always inward, never reverse)

## Key Constitution Compliance

- ✅ **Clean Architecture**: Three layers with strict dependency rules
- ✅ **Test-First**: Write tests before implementation (RED → GREEN → REFACTOR)
- ✅ **Comprehensive Testing**: Unit tests per layer + integration tests
- ✅ **Structured Logging**: zap with contextual fields at every layer
- ✅ **Repository Pattern**: Interface-based database access with pgx

## Support

For questions or issues:
1. Check [spec.md](spec.md) for requirements clarification
2. Check [plan.md](plan.md) for technical decisions
3. Review constitution at `.specify/memory/constitution.md`
4. Contact team lead or create an issue in the repository
