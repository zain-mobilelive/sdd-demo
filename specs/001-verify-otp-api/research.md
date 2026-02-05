# Research: Verify OTP API

**Feature**: Verify OTP API (001-verify-otp-api)  
**Date**: 2026-01-30  
**Purpose**: Technical research to resolve design decisions and technology choices

## Research Tasks Completed

All technical context decisions were clearly defined by the project constitution and feature requirements. No unknowns requiring research.

## Technology Decisions

### 1. HTTP Framework Selection

**Decision**: gin-gonic/gin

**Rationale**: 
- Constitution permits standard library or gin-gonic/gin for HTTP frameworks
- Gin provides built-in JSON binding/validation, reducing boilerplate for request parsing
- Excellent middleware support for logging, recovery, and CORS
- Performance optimized with radix tree routing (faster than standard library for complex routes)
- Large ecosystem and community support
- Well-documented testability with httptest package integration

**Alternatives Considered**:
- **Go standard library net/http**: More verbose for JSON handling, requires manual middleware chaining, but zero external dependencies and complete control
  - Rejected: Gin's productivity benefits outweigh dependency concerns for REST API
- **Echo**: Similar performance to Gin, slightly different API design
  - Rejected: Gin has larger community and more extensive middleware ecosystem
- **Fiber**: Fastest framework based on fasthttp
  - Rejected: Constitution specifies standard library or Gin; Fiber uses non-standard request/response types complicating testing

### 2. Database Driver Selection

**Decision**: jackc/pgx/v5

**Rationale**:
- Constitution recommends pgx as preferred PostgreSQL driver
- Native PostgreSQL driver written specifically for PostgreSQL (not generic database/sql wrapper)
- Superior performance: binary protocol, connection pooling (pgxpool), prepared statement caching
- Better error messages with PostgreSQL-specific error codes
- Built-in support for PostgreSQL-specific features (LISTEN/NOTIFY, COPY, arrays)
- Comprehensive logging hooks for query performance monitoring (aligns with observability requirements)
- Active maintenance and wide adoption in Go PostgreSQL projects

**Alternatives Considered**:
- **lib/pq with database/sql**: Standard library approach, more generic
  - Rejected: Lower performance, less PostgreSQL-specific functionality, pgx offers better observability
- **GORM**: Full ORM with migrations, relationships, hooks
  - Rejected: Unnecessary abstraction for simple transaction status updates; repository pattern provides sufficient abstraction without ORM complexity

### 3. Migration Tool Selection

**Decision**: golang-migrate/migrate

**Rationale**:
- Industry standard for Go database migrations
- Supports PostgreSQL with pgx driver
- CLI tool for applying migrations outside application
- Bidirectional migrations (up/down) for rollback safety
- File-based migrations with version control friendly format
- Can be embedded in application or run standalone
- Simple SQL-based migrations (no DSL to learn)
- Active maintenance and comprehensive documentation

**Alternatives Considered**:
- **pressly/goose**: Similar functionality, supports both SQL and Go migrations
  - Rejected: golang-migrate more widely adopted, simpler SQL-only approach reduces complexity
- **Atlas**: Modern declarative migration tool with schema diffing
  - Rejected: Overkill for simple table schema; learning curve not justified for single-table updates
- **GORM AutoMigrate**: Automatic schema generation from structs
  - Rejected: Not using GORM ORM; prefer explicit version-controlled migrations

### 4. Request Validation Strategy

**Decision**: Gin's binding/validation with custom validators

**Rationale**:
- Gin includes go-playground/validator/v10 for struct tag-based validation
- Supports custom validation functions for domain-specific rules (6-digit numeric OTP)
- Declarative validation reduces boilerplate and improves readability
- Error messages can be customized and mapped to business error codes
- Validation failures caught at handler layer (proper separation of concerns)
- Performance optimized with compiled validation rules

**Implementation Approach**:
```go
type VerifyOTPRequest struct {
    Data struct {
        OTP            string `json:"otp" binding:"required,len=6,numeric"`
        DeviceAuthType string `json:"deviceAuthType" binding:"omitempty,eq=SMS"`
    } `json:"data" binding:"required"`
}
```

**Alternatives Considered**:
- **Manual validation in handler**: Full control but verbose and error-prone
  - Rejected: Struct tag validation more maintainable and testable
- **ozzo-validation**: Fluent validation API, no struct tags
  - Rejected: Gin's built-in validation sufficient; additional dependency not needed

### 5. WU Service Client Design

**Decision**: net/http client with retry logic and timeouts

**Rationale**:
- Standard library HTTP client provides all necessary functionality
- Interface-based design enables easy mocking for unit tests
- Retry logic with exponential backoff for transient failures
- Configurable timeouts prevent hanging requests (spec requires <2s total response)
- Circuit breaker pattern (if WU service has availability issues)
- Structured logging of request/response for debugging

**Configuration**:
- Connection timeout: 500ms
- Request timeout: 1s (leaves 1s for validation and DB operations to meet <2s requirement)
- Retry attempts: 2 (with 100ms exponential backoff)
- Total max duration: ~1.2s including retries

**Alternatives Considered**:
- **resty**: Feature-rich HTTP client with built-in retry, debugging
  - Rejected: Standard library sufficient; interface abstraction provides testability without additional dependency
- **gRPC client**: If WU service uses gRPC
  - Rejected: Spec shows JSON-based responses suggesting REST API; no gRPC mentioned

### 6. Attempt Counter Storage

**Decision**: Database field in transactions table

**Rationale**:
- Spec requires transaction status updates, implying transaction record exists
- Atomic increment with database constraints prevents race conditions
- Persistent across application restarts
- Simple query pattern: SELECT + UPDATE in transaction
- Aligns with FR-008 requirement to track and enforce attempt limits
- No additional storage mechanism needed (Redis, memcache)

**Schema Approach**:
```sql
ALTER TABLE transactions 
ADD COLUMN verification_attempts INTEGER DEFAULT 0,
ADD COLUMN max_verification_attempts INTEGER DEFAULT 3,
ADD CONSTRAINT check_attempt_limit 
    CHECK (verification_attempts <= max_verification_attempts);
```

**Alternatives Considered**:
- **Redis counter**: Fast in-memory counter with TTL
  - Rejected: Adds infrastructure dependency; database sufficient for performance requirements
- **In-memory cache**: Application-level counter
  - Rejected: Lost on restart, doesn't scale horizontally, spec requires persistent tracking

### 7. Error Code Mapping Strategy

**Decision**: Domain error types with mapper at handler layer

**Rationale**:
- Use case layer returns domain-specific errors (ErrInvalidOTP, ErrAttemptLimitExceeded, ErrWUServiceFailed)
- Handler layer maps domain errors to API error codes (01, 02, 03, 04) and HTTP status codes
- Clean separation: business logic doesn't know about API error codes
- Single source of truth for error code mapping
- Testable mapping logic independent of business logic
- Easy to add new error codes without modifying use case layer

**Pattern**:
```go
// usecase/errors.go
var (
    ErrInvalidOTP = errors.New("invalid OTP format")
    ErrInvalidDeviceType = errors.New("invalid device type")
    ErrAttemptLimitExceeded = errors.New("attempt limit exceeded")
    ErrWUVerificationFailed = errors.New("WU verification failed")
)

// handler/error_mapper.go
func mapToAPIError(err error) (code string, httpStatus int, description string)
```

**Alternatives Considered**:
- **Error codes in use case**: Business logic returns API error codes directly
  - Rejected: Violates clean architecture; use case shouldn't know about API contracts
- **Custom error types with codes**: Rich error types carrying codes
  - Rejected: Simpler to map at boundary; domain errors should be domain-focused

### 8. Logging Strategy Implementation

**Decision**: Zap logger with middleware and per-layer loggers

**Rationale**:
- Constitution mandates zap for structured logging
- Request ID generated in middleware, propagated via context.Context
- Each layer receives logger from context with pre-populated fields
- No global logger instance (except initialization)
- Sampling in production to reduce log volume under high load
- Separate development and production configurations

**Layer-Specific Fields**:
- Handler: request_id, method, path, client_ip, user_agent, duration_ms
- Use Case: operation, user_id, masked_otp, device_auth_type, attempt_count
- Repository: query_duration_ms, affected_rows, transaction_id

**Configuration**:
```go
// Development: console output, debug level
// Production: JSON output, info level, sampling
```

**Alternatives Considered**:
- **Global logger**: Simple but makes testing harder and prevents request-scoped fields
  - Rejected: Context-based logger enables request tracing and better testing
- **Multiple logger instances**: Separate logger per layer
  - Rejected: Single logger with contextual fields more maintainable

### 9. Testing Strategy Details

**Decision**: Table-driven tests with testify suite

**Rationale**:
- testify/suite provides setup/teardown hooks for test isolation
- Table-driven tests reduce duplication for multiple scenarios
- testify/assert provides readable assertions
- testify/mock for interface mocking (repository, WU client)
- Integration tests use dockertest for PostgreSQL container lifecycle

**Test Organization**:
- Unit tests: Co-located with implementation (*_test.go files)
- Integration tests: Separate /tests/integration directory
- Contract tests: /tests/contract with JSON fixtures in testdata/
- Test helpers: Shared setup code in testhelpers/ package

**Coverage Tooling**:
```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

**Alternatives Considered**:
- **Ginkgo/Gomega**: BDD-style testing
  - Rejected: Constitution specifies testify; team familiarity and consistency
- **Standard testing only**: No additional framework
  - Rejected: testify provides better assertions and mocking; mandated by constitution

### 10. Configuration Management

**Decision**: viper with environment variables and config files

**Rationale**:
- 12-factor app principle: configuration via environment
- Viper supports multiple sources: ENV, config files, defaults
- Type-safe configuration struct
- Easy local development (config.yaml) and production deployment (ENV vars)
- Supports configuration validation on startup
- Watch for config file changes (useful for development)

**Configuration Structure**:
```yaml
server:
  port: 8080
  timeout: 30s

database:
  host: localhost
  port: 5432
  user: postgres
  password: ${DB_PASSWORD}
  database: management_system
  max_connections: 25

wu_service:
  url: https://wu-service.example.com
  timeout: 1s
  retry_attempts: 2

verification:
  max_attempts: 3
  access_token_expiry: 720
```

**Alternatives Considered**:
- **Environment variables only**: Simple but verbose for complex config
  - Rejected: Config files better for local development; viper supports both
- **kelseyhightower/envconfig**: Simple ENV parsing
  - Rejected: Less flexible than viper; no config file support

## Best Practices Research

### Go Clean Architecture Patterns

**Key Patterns for This Feature**:

1. **Interface Segregation**: Define minimal interfaces at use case layer
   ```go
   type TransactionRepository interface {
       UpdateStatus(ctx context.Context, txID string, status string) error
       IncrementAttempts(ctx context.Context, txID string) (int, error)
   }
   
   type WUVerificationService interface {
       VerifyOTP(ctx context.Context, otp string) error
   }
   ```

2. **Dependency Injection**: Constructor injection for dependencies
   ```go
   func NewVerifyOTPUseCase(repo TransactionRepository, wuClient WUVerificationService, logger *zap.Logger) *VerifyOTPUseCase
   ```

3. **Error Handling**: Wrap errors with context for debugging
   ```go
   if err != nil {
       return fmt.Errorf("failed to update transaction status: %w", err)
   }
   ```

4. **Context Propagation**: Pass context through all layers for cancellation and values
   ```go
   func (uc *VerifyOTPUseCase) Execute(ctx context.Context, req *entity.VerificationRequest) error
   ```

### PostgreSQL Best Practices

**Transaction Management**:
- Use pgx.Tx for atomic operations (status update + attempt increment)
- Set appropriate isolation level (READ COMMITTED sufficient)
- Handle deadlocks with retry logic at repository layer

**Connection Pooling**:
- pgxpool.Pool with max connections matching workload
- Health checks with Ping() on startup
- Graceful shutdown to drain connection pool

**Query Performance**:
- Index on transaction ID (primary key likely already indexed)
- EXPLAIN ANALYZE for slow queries
- Monitor with pg_stat_statements extension

### Gin Framework Best Practices

**Middleware Ordering**:
1. Recovery middleware (panic recovery)
2. Request ID generation
3. Logging middleware
4. CORS (if needed)
5. Request handlers

**Error Handling**:
- Use gin.Context.AbortWithStatusJSON for errors
- Consistent error response format
- Avoid gin.Context.JSON followed by return (use AbortWithStatusJSON)

**Testing**:
- Use httptest.NewRecorder for response recording
- gin.CreateTestContext for handler testing
- Mock use case layer for handler tests

### Security Best Practices

**Input Validation**:
- Validate at handler boundary (fail fast)
- Sanitize all user input
- Use parameterized queries (pgx does this automatically)

**SQL Injection Prevention**:
- pgx automatically uses prepared statements
- Never concatenate user input into SQL strings
- Use pgx.Row.Scan with type safety

**Attempt Limiting**:
- Database-level constraint for attempt counter
- Consider exponential backoff between attempts (future enhancement)
- Log suspicious patterns (many failed attempts from same IP)

**Logging Security**:
- Mask OTP in logs (show only first/last digit or length)
- Don't log sensitive data (passwords, tokens)
- Use zap.String("otp_masked", maskOTP(otp))

## Dependencies Research

### Production Dependencies

**Core Dependencies**:
```go
require (
    github.com/gin-gonic/gin v1.10.0           // HTTP framework
    github.com/jackc/pgx/v5 v5.5.1              // PostgreSQL driver
    go.uber.org/zap v1.26.0                     // Structured logging
    github.com/spf13/viper v1.18.2              // Configuration management
    github.com/golang-migrate/migrate/v4 v4.17.0 // Database migrations
)
```

**Testing Dependencies**:
```go
require (
    github.com/stretchr/testify v1.8.4         // Testing framework
    github.com/ory/dockertest/v3 v3.10.0       // Docker containers for integration tests
)
```

**Rationale for Each**:
- gin: Production-ready HTTP framework with excellent ecosystem
- pgx: High-performance PostgreSQL driver with connection pooling
- zap: Fast structured logger (constitution requirement)
- viper: Flexible configuration with ENV and file support
- migrate: Database schema version control
- testify: Constitution-mandated testing framework
- dockertest: Reliable integration test environment

**Security Considerations**:
- All dependencies actively maintained (checked GitHub activity)
- No known critical vulnerabilities (checked via govulncheck)
- Major versions selected for stability (v1.x for gin, v5.x for pgx)
- go.sum ensures reproducible builds and prevents tampering

### Version Pinning Strategy

**Approach**: Pin to specific minor versions, allow patch updates
```go
// go.mod
require (
    github.com/gin-gonic/gin v1.10.0  // Allows 1.10.x patches
    // NOT v1.x (too permissive) or v1.10.0 exactly (misses patches)
)
```

**Update Cadence**:
- Patch updates: Automatic (security fixes, bug fixes)
- Minor updates: Quarterly review (new features, deprecations)
- Major updates: Annual review with migration plan (breaking changes)

## Performance Considerations

### Latency Budget Breakdown

**Total: 2 seconds (per SC-001)**

- Request parsing/validation: 50ms
- Attempt limit check (DB query): 50ms
- WU service verification: 1000ms (configured timeout)
- Transaction status update (DB query): 50ms
- Response formatting: 50ms
- Buffer for network/overhead: 800ms

**Validation-Only Path** (invalid format, no WU call):
- Target: <500ms (per SC-002)
- Request parsing/validation: 50ms
- Error response formatting: 50ms
- Buffer: 400ms

### Concurrency Handling

**Target**: 100 concurrent requests (per SC-007)

**Strategy**:
- pgxpool with 25 max connections (handles 4x requests with connection reuse)
- WU service client with connection pooling (http.Transport MaxIdleConns: 50)
- Gin runs each request in separate goroutine (built-in concurrency)
- Database connection pool prevents connection exhaustion

**Load Testing**:
- Use hey or vegeta for load testing
- Target: 100 concurrent requests, <2s p95 latency
- Verify no connection pool exhaustion errors

### Database Query Optimization

**Expected Queries**:
1. `SELECT verification_attempts, max_verification_attempts FROM transactions WHERE id = $1`
2. `UPDATE transactions SET verification_attempts = verification_attempts + 1 WHERE id = $1`
3. `UPDATE transactions SET user_journey_status = $1 WHERE id = $1`

**Optimization**:
- Combine queries 2 and 3 in single transaction (reduces roundtrips)
- Use prepared statements (pgx automatic)
- Index on transaction ID (assume primary key already indexed)
- Consider RETURNING clause to get updated values without separate SELECT

## Open Questions (None)

All technical decisions resolved. No clarification needed from stakeholders.

## Summary

All technology choices align with project constitution:
- ✅ Go 1.21+ with gin, pgx, zap, testify as mandated
- ✅ Clean architecture with clear layer boundaries
- ✅ Test-first approach enabled by testable design
- ✅ Comprehensive testing strategy (unit + integration)
- ✅ Structured logging with zap throughout
- ✅ Repository pattern with interface-based design
- ✅ Security best practices (input validation, SQL injection prevention)
- ✅ Performance targets achievable with chosen stack

No NEEDS CLARIFICATION items remaining. Ready for Phase 1 design.
