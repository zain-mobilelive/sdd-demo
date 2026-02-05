# Management System - Verify OTP API

REST API for OTP verification following Clean Architecture principles.

## Architecture

**Clean Architecture (3 Layers)**:
- **Handler Layer**: HTTP request handling, validation, response formatting
- **Use Case Layer**: Business logic, OTP verification workflow, attempt limiting
- **Repository Layer**: PostgreSQL database access, transaction management

**Tech Stack**:
- **Language**: Go 1.21+
- **Framework**: Gin (HTTP), Pgx v5 (PostgreSQL)
- **Logging**: Zap (structured logging)
- **Testing**: Testify (unit + integration tests)
- **Database**: PostgreSQL 14+

## Quick Start

### Prerequisites
- Go 1.21 or later
- Docker & Docker Compose
- PostgreSQL 14+ (or use Docker Compose)

### Local Development

```bash
# Clone and navigate to project
cd management-system

# Install dependencies
go mod download

# Start PostgreSQL
docker-compose up -d postgres

# Run database migrations
migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/management_system?sslmode=disable" up

# Copy environment variables
cp .env.example .env

# Run the application
go run cmd/api/main.go
```

### Run Tests

```bash
# Unit tests
go test ./internal/... -v

# Integration tests
go test ./tests/integration/... -v

# All tests with coverage
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Docker Deployment

```bash
# Build and run with Docker Compose
docker-compose up --build

# API will be available at http://localhost:8080
```

## API Endpoints

### POST /v1/verify-otp
Verifies a 6-digit SMS OTP.

**Request**:
```json
{
  "data": {
    "otp": "123456",
    "deviceAuthType": "SMS"
  }
}
```

**Success Response (200)**:
```json
{
  "status": {
    "code": "00",
    "description": "Success",
    "customMessage": {"message": "", "language": "EN"}
  },
  "data": {
    "accessTokenExpiry": "720",
    "atCount": "5"
  },
  "errors": null
}
```

**Error Response (400)**:
```json
{
  "status": {
    "code": "06",
    "description": "Error",
    "customMessage": {"message": "FAILED", "language": "EN"}
  },
  "data": null,
  "errors": [
    {"code": "01", "description": "Mandatory Data missing or invalid (OTP)"}
  ]
}
```

## Project Structure

```
cmd/api/              - Application entry point
internal/
  handler/            - HTTP handlers
  usecase/            - Business logic
  repository/         - Database access
  entity/             - Domain entities
  config/             - Configuration
  client/             - External service clients
migrations/           - Database migrations
tests/
  integration/        - Integration tests
  contract/           - API contract tests
```

## Development

### Code Quality
```bash
# Run linters
golangci-lint run ./...

# Format code
gofmt -w .
goimports -w .

# Security scan
gosec ./...
```

### Database Migrations

```bash
# Create new migration
migrate create -ext sql -dir migrations -seq migration_name

# Apply migrations
migrate -path migrations -database "postgres://..." up

# Rollback
migrate -path migrations -database "postgres://..." down 1
```

## Documentation

- **Feature Spec**: `specs/001-verify-otp-api/spec.md`
- **Implementation Plan**: `specs/001-verify-otp-api/plan.md`
- **API Contract**: `specs/001-verify-otp-api/contracts/verify-otp-openapi.yaml`
- **Development Guide**: `specs/001-verify-otp-api/quickstart.md`

## Contributing

1. Follow TDD: Write tests first (RED → GREEN → REFACTOR)
2. Maintain Clean Architecture: Dependencies point inward only
3. Use structured logging (zap) for all operations
4. Ensure ≥80% code coverage (100% for critical paths)
5. Run quality gates before committing

## License

Proprietary - MobileLive
