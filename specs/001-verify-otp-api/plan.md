# Implementation Plan: Verify OTP API

**Branch**: `001-verify-otp-api` | **Date**: 2026-01-30 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/001-verify-otp-api/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

Implement a REST API endpoint POST /v1/verify-otp that validates 6-digit numeric OTPs, verifies against backend service (WU), updates transaction journey status, and returns access token configuration. The feature enforces security through attempt limiting, provides comprehensive error handling with 4 distinct error codes, and ensures complete request/response logging. Technical approach follows Clean Architecture with Handler/UseCase/Repository layers, using Go with PostgreSQL for data persistence, testify for comprehensive testing coverage, and zap for structured logging.

## Technical Context

**Language/Version**: Go 1.21+ (latest stable recommended)  
**Primary Dependencies**: gin-gonic/gin (HTTP framework), uber-go/zap (logging), jackc/pgx/v5 (PostgreSQL driver), stretchr/testify (testing), golang-migrate (database migrations)  
**Storage**: PostgreSQL 14+ with transactions table containing user_journey_status field  
**Testing**: testify/suite, testify/assert, testify/mock for unit and integration tests  
**Target Platform**: Linux server (containerized deployment assumed)  
**Project Type**: Single backend API service  
**Performance Goals**: <2s end-to-end verification, <500ms validation-only responses, 100 concurrent requests without degradation  
**Constraints**: 99.9% transaction status update success rate, zero SQL injection vulnerabilities, 80%+ code coverage (100% on critical paths), all requests must be logged with structured fields  
**Scale/Scope**: Single API endpoint with 4 user stories, 20 functional requirements, integration with external WU verification service

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### ✅ I. Clean Architecture (3-Layer Pattern)

**Status**: COMPLIANT

**Handler Layer**: HTTP endpoint at /v1/verify-otp handles request parsing, input validation (OTP format, device type), response formatting, and error code mapping. No business logic in handler.

**Use Case Layer**: Business logic for OTP verification workflow, attempt limit checking, WU service orchestration, transaction status update decisions. Framework-agnostic and independently testable.

**Repository Layer**: Database access for transaction status updates, attempt counter management. Implements interfaces defined by use case layer with proper transaction handling.

**Dependency Flow**: Handler → Use Case Interface → Repository Interface (dependencies point inward only)

### ✅ II. Test-First Development (NON-NEGOTIABLE)

**Status**: COMPLIANT

**TDD Approach**:
1. Spec provides 4 independently testable user stories with clear acceptance criteria
2. Each functional requirement (FR-001 to FR-020) maps to specific test scenarios
3. Tests will be written for all three layers before implementation:
   - Handler tests: Request validation, error code mapping, response formatting
   - Use case tests: Business logic, attempt limiting, verification orchestration
   - Repository tests: Transaction status updates, attempt tracking
4. Integration tests for full stack (Handler → Use Case → Repository → PostgreSQL)

**Test Coverage Goals**: 80% minimum, 100% for critical paths (authentication, data integrity, security)

### ✅ III. Comprehensive Testing Coverage

**Status**: COMPLIANT

**Unit Tests** (using testify):
- Handler: Mock use cases, test validation rules (6-digit numeric, SMS device type), error response formatting
- Use Case: Mock repositories and WU service, test verification logic, attempt limits, status decision logic
- Repository: Mock database or in-memory, test query construction, transaction handling

**Integration Tests** (using testify):
- Full stack with real PostgreSQL test instance
- API contract tests for /v1/verify-otp endpoint (request/response schemas, status codes)
- Database integration tests for transaction status updates, concurrent request handling

**Coverage Requirements**: Minimum 80% overall, 100% for security paths (attempt limiting, SQL injection prevention)

### ✅ IV. Structured Logging & Observability

**Status**: COMPLIANT

**Zap Structured Logging**:
- Handler Layer: Log request received (method, endpoint, request ID), validation results, response status
- Use Case Layer: Log verification start/complete, attempt count checks, WU service calls, business decision points
- Repository Layer: Log database query execution times, transaction status updates, connection pool status

**Log Levels**:
- Info: Request received, verification success/fail, transaction status updates
- Warn: Attempt limit approaching, WU service slow response
- Error: Validation failures, WU service errors, database errors
- Debug: Detailed request payloads, intermediate processing steps (development only)

**Contextual Fields**: request_id, user_id (if available), otp_masked, device_auth_type, attempt_count, verification_result, duration_ms

**FR-016 Compliance**: All requests logged with complete lifecycle (receive → validate → verify → respond)

### ✅ V. Repository & Dependency Standards

**Status**: COMPLIANT

**Go Modules**: go.mod with pinned versions for all dependencies (gin, zap, pgx, testify, golang-migrate)

**Repository Pattern**:
- Use case layer defines `TransactionRepository` interface
- Repository layer implements interface with pgx connection pooling
- Transaction management at repository layer (atomic status updates)
- Migration tool for schema management

**Code Organization** (follows constitution structure):
```
/cmd/api              - Main application entry point
/internal
  /handler            - HTTP handlers for /v1/verify-otp
  /usecase            - OTP verification business logic
  /repository         - PostgreSQL transaction repository
  /entity             - Domain entities (VerifyOTPRequest, TransactionRecord, etc.)
  /config             - Configuration loading (DB, WU service, limits)
/migrations           - Database migrations for transactions table
/tests
  /unit               - Unit tests per layer
  /integration        - Integration tests with PostgreSQL
```

**Security**: Run `go mod tidy`, `gosec`, and vulnerability scans before merge

### 🔍 Pre-Research Phase Assessment

**All constitution principles: COMPLIANT**

No complexity violations. Standard 3-layer architecture with single API endpoint, clear separation of concerns, comprehensive testing strategy, and structured logging throughout.

## Project Structure

### Documentation (this feature)

```text
specs/001-verify-otp-api/
├── spec.md              # Feature specification (completed)
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
│   └── verify-otp-openapi.yaml
├── checklists/          # Quality gates
│   └── requirements.md  # Spec quality checklist (completed)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
cmd/
└── api/
    └── main.go          # Application entry point, server initialization

internal/
├── handler/
│   ├── verify_otp_handler.go       # HTTP handler for POST /v1/verify-otp
│   ├── verify_otp_handler_test.go  # Unit tests (mock use case)
│   ├── request.go                  # Request DTO validation
│   ├── response.go                 # Response DTO formatting
│   └── middleware/
│       └── logging.go              # Request/response logging middleware
├── usecase/
│   ├── verify_otp_usecase.go       # Business logic orchestration
│   ├── verify_otp_usecase_test.go  # Unit tests (mock repository & WU service)
│   ├── interfaces.go               # Repository and WU service interfaces
│   └── errors.go                   # Business error types
├── repository/
│   ├── transaction_repository.go      # PostgreSQL implementation
│   ├── transaction_repository_test.go # Unit tests (mock DB)
│   └── models.go                      # Database models
├── entity/
│   ├── verification_request.go     # Domain entity for OTP verification
│   ├── transaction.go              # Transaction domain entity
│   └── verification_result.go      # Verification outcome entity
├── config/
│   ├── config.go                   # Configuration struct and loading
│   └── config_test.go              # Configuration validation tests
└── client/
    ├── wu_client.go                # WU service HTTP client
    └── wu_client_test.go           # Unit tests (mock HTTP)

migrations/
├── 000001_create_transactions_table.up.sql
├── 000001_create_transactions_table.down.sql
├── 000002_add_attempt_counter.up.sql
└── 000002_add_attempt_counter.down.sql

tests/
├── integration/
│   ├── verify_otp_integration_test.go    # Full stack tests with PostgreSQL
│   ├── testhelpers/
│   │   ├── db.go                         # Test database setup/teardown
│   │   └── fixtures.go                   # Test data fixtures
│   └── docker-compose.test.yml           # PostgreSQL test instance
└── contract/
    ├── verify_otp_contract_test.go       # API contract tests
    └── testdata/
        ├── valid_request.json
        ├── invalid_otp_format.json
        └── invalid_device_type.json

go.mod                   # Go module dependencies
go.sum                   # Dependency checksums
.golangci.yml            # Linter configuration
Dockerfile               # Container image definition
docker-compose.yml       # Local development environment
README.md                # Project documentation
```

**Structure Decision**: Single backend API project following Go standard layout and Clean Architecture principles from constitution. The `/cmd/api` contains entry point, `/internal` enforces package privacy with clear layer separation (handler/usecase/repository), `/migrations` manages database schema, and `/tests` contains integration and contract tests separate from unit tests (co-located with implementation).

## Post-Design Constitution Re-Evaluation

*Re-checked after Phase 1 design completion*

### ✅ I. Clean Architecture (3-Layer Pattern)

**Status**: COMPLIANT

**Design Verification**:
- **data-model.md** defines 6 domain entities with clear boundaries
- **Entity layer** (`internal/entity/`) contains pure domain models (VerificationRequest, Transaction, VerificationResult)
- **Handler layer** dependencies: Uses use case interface (VerifyOTPUseCase), no direct repository access
- **Use case layer** dependencies: Defines repository interfaces (TransactionRepository, WUVerificationService), no framework dependencies
- **Repository layer** dependencies: Implements use case interfaces using pgx, no reverse dependencies
- **Dependency flow validated**: Handler → UseCase Interface → Repository Interface (strictly inward)

**Files confirming compliance**:
- contracts/verify-otp-openapi.yaml: Handler-level contract (JSON request/response)
- data-model.md: Clear entity separation with lifecycle boundaries
- quickstart.md: Architecture layers summary confirms 3-layer structure

### ✅ II. Test-First Development (NON-NEGOTIABLE)

**Status**: COMPLIANT

**Design Verification**:
- **quickstart.md** documents TDD workflow: Write Tests (RED) → Implement (GREEN) → Refactor
- **Test structure planned**: Unit tests per layer + integration tests + contract tests
- **Test examples provided**: 27+ specific test cases across all layers documented in quickstart
- **Test data fixtures**: contracts/ directory includes testdata/ with JSON fixtures for validation
- **Pre-implementation verification**: Tests defined before any implementation code exists

**Test Coverage Design**:
- Handler: 9 test cases for validation and error mapping
- Use Case: 5 test cases for business logic and orchestration
- Repository: 6 test cases for data access and transactions
- Integration: 4 test cases for full stack with PostgreSQL
- Contract: API schema validation tests

### ✅ III. Comprehensive Testing Coverage

**Status**: COMPLIANT

**Design Verification**:
- **Unit test strategy**: Each layer has mocked dependencies (testify/mock)
  - Handler: Mock use case, test request/response handling
  - Use Case: Mock repository + WU client, test business rules
  - Repository: Mock database (or in-memory), test query logic
- **Integration test strategy**: dockertest for PostgreSQL container, full stack tests
- **Contract test strategy**: JSON fixtures validate API contract compliance
- **Coverage targets**: 80% minimum overall, 100% for critical paths (documented in quickstart.md)

**Test Files Planned** (from data-model.md and quickstart.md):
- internal/handler/verify_otp_handler_test.go
- internal/usecase/verify_otp_usecase_test.go
- internal/repository/transaction_repository_test.go
- tests/integration/verify_otp_integration_test.go
- tests/contract/verify_otp_contract_test.go

### ✅ IV. Structured Logging & Observability

**Status**: COMPLIANT

**Design Verification**:
- **research.md** documents zap configuration strategy (development vs production)
- **Logging per layer** defined:
  - Handler: request_id, method, path, client_ip, duration_ms
  - Use Case: operation, user_id, masked_otp, device_auth_type, attempt_count
  - Repository: query_duration_ms, affected_rows, transaction_id
- **Context-based logger**: Propagated via context.Context (no global logger except initialization)
- **Security**: OTP masking strategy documented (mask OTP in logs)
- **Performance logging**: Slow query logging (>100ms DB, >500ms API) per constitution

**Logging Implementation Plan** (from research.md):
- Middleware generates request ID
- Logger attached to context with pre-populated fields
- Each layer adds domain-specific fields
- Production: JSON output with sampling
- Development: Console output with debug level

### ✅ V. Repository & Dependency Standards

**Status**: COMPLIANT

**Design Verification**:
- **go.mod dependency plan**: gin v1.10.0, pgx/v5 v5.5.1, zap v1.26.0, testify v1.8.4, golang-migrate v4.17.0
- **Version pinning strategy**: Specific minor versions documented in research.md
- **Repository pattern**: TransactionRepository interface defined in use case layer, implementation in repository layer
- **Connection pooling**: pgxpool with 25 max connections (documented in research.md)
- **Migration strategy**: golang-migrate with SQL migrations in /migrations directory
- **Code organization**: Matches constitution structure exactly (cmd/, internal/, migrations/, tests/)

**Security Measures Designed**:
- go mod tidy and vulnerability scans required (documented in quickstart.md)
- Parameterized queries via pgx (prevents SQL injection)
- Input validation at handler boundary
- Attempt limiting with database constraints

### 🔍 Post-Design Assessment

**All constitution principles: COMPLIANT**

**Design Quality**:
- ✅ All layers clearly defined with documented responsibilities
- ✅ Comprehensive test strategy covering all layers
- ✅ Logging strategy ensures full observability
- ✅ Repository pattern with clean interfaces
- ✅ No complexity violations or architectural compromises

**Artifacts Confirming Compliance**:
1. **spec.md**: 4 user stories, 20 functional requirements (technology-agnostic)
2. **research.md**: 10 technology decisions with rationale, all aligned with constitution
3. **data-model.md**: 6 entities with clear boundaries, validation rules, data flow
4. **contracts/verify-otp-openapi.yaml**: Handler-level contract (OpenAPI 3.0)
5. **quickstart.md**: TDD workflow, development setup, testing guide

**Ready for Phase 2**: /speckit.tasks command to generate implementation tasks

## Complexity Tracking

**No violations recorded.**

All design decisions comply with constitution principles. No justifications required.
