---
description: "Implementation tasks for Verify OTP API feature"
---

# Tasks: Verify OTP API

**Feature Branch**: `001-verify-otp-api`  
**Input**: Design documents from `/specs/001-verify-otp-api/`  
**Prerequisites**: plan.md ✅, spec.md ✅, research.md ✅, data-model.md ✅, contracts/ ✅

**Tests**: ALL tests are included per constitution requirement II (Test-First Development - NON-NEGOTIABLE)

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `- [ ] [ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (US1, US2, US3, US4)
- Include exact file paths in descriptions

## Implementation Strategy

**MVP Scope**: User Story 1 (Successful OTP Verification) - delivers core authentication flow

**Incremental Delivery**:
1. Phase 1-2: Setup & foundational infrastructure (required for all stories)
2. Phase 3: User Story 1 (P1) - MVP ready for deployment
3. Phase 4-6: User Stories 2-4 (P2-P3) - enhanced security and validation

**Each user story is independently testable** and can be deployed separately.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [X] T001 Initialize Go module with go.mod and go.sum in repository root
- [X] T002 [P] Create project directory structure per plan.md: cmd/api/, internal/{handler,usecase,repository,entity,config,client}/, migrations/, tests/{integration,contract}/
- [X] T003 [P] Add production dependencies to go.mod: gin v1.10.0, pgx/v5 v5.5.1, zap v1.26.0, viper v1.18.2, golang-migrate v4.17.0
- [X] T004 [P] Add testing dependencies to go.mod: testify v1.8.4, dockertest v3.10.0
- [X] T005 Configure golangci-lint with .golangci.yml for code quality enforcement
- [X] T006 [P] Create Dockerfile for containerized deployment
- [X] T007 [P] Create docker-compose.yml with PostgreSQL service for local development
- [X] T008 Create README.md with project overview, setup instructions, and architecture summary

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T009 Create database migration 000001_create_transactions_table.up.sql in migrations/ with id, user_journey_status, created_at, updated_at fields
- [X] T010 Create database migration 000001_create_transactions_table.down.sql for rollback
- [X] T011 Create database migration 000002_add_verification_fields.up.sql adding verification_attempts, max_verification_attempts, check constraint
- [X] T012 Create database migration 000002_add_verification_fields.down.sql for rollback
- [X] T013 Implement configuration management in internal/config/config.go with structs for server, database, WU service, verification settings using viper
- [X] T014 [P] Write unit tests for configuration validation in internal/config/config_test.go
- [X] T015 Initialize zap logger in internal/logger/logger.go with development/production configurations per research.md logging strategy
- [X] T016 [P] Create logging middleware in internal/handler/middleware/logging.go for request ID generation and request/response logging
- [X] T017 Define domain entities in internal/entity/: verification_request.go, transaction.go, verification_result.go per data-model.md
- [X] T018 [P] Define repository interfaces in internal/usecase/interfaces.go: TransactionRepository and WUVerificationService
- [X] T019 [P] Define business error types in internal/usecase/errors.go: ErrInvalidOTP, ErrInvalidDeviceType, ErrAttemptLimitExceeded, ErrWUVerificationFailed
- [X] T020 Implement WU service HTTP client in internal/client/wu_client.go with retry logic, timeout (1s), and structured logging
- [X] T021 [P] Write unit tests for WU client in internal/client/wu_client_test.go using httptest for mock server
- [X] T022 Create database test helpers in tests/integration/testhelpers/db.go for PostgreSQL container lifecycle using dockertest
- [X] T023 [P] Create test data fixtures in tests/integration/testhelpers/fixtures.go for transaction records

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Successful OTP Verification (Priority: P1) 🎯 MVP

**Goal**: Implement core authentication flow where valid OTP verification updates transaction status to success and returns access token configuration

**Independent Test**: Send POST request with valid 6-digit OTP, verify transaction status = OTP_VERIFY_SUCCESS, confirm response contains accessTokenExpiry and atCount

### Tests for User Story 1 (TDD - Write FIRST)

**⚠️ RED Phase: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T024 [P] [US1] Write handler unit test in internal/handler/verify_otp_handler_test.go: TestVerifyOTPHandler_ValidRequest_Success (mock use case, verify 200 response)
- [ ] T025 [P] [US1] Write handler unit test: TestValidateOTP_ValidFormat_SixDigitNumeric (validates "123456" passes)
- [ ] T026 [P] [US1] Write handler unit test: TestValidateDeviceType_EmptyDefaultsToSMS (empty string defaults to "SMS")
- [ ] T027 [P] [US1] Write use case unit test in internal/usecase/verify_otp_usecase_test.go: TestVerifyOTP_Success_UpdatesStatusAndReturnsData (mock repo and WU client)
- [ ] T028 [P] [US1] Write use case unit test: TestVerifyOTP_Success_CallsWUServiceWithOTP (verify WU client invoked correctly)
- [ ] T029 [P] [US1] Write repository unit test in internal/repository/transaction_repository_test.go: TestUpdateStatus_Success_SetsOTPVerifySuccess
- [ ] T030 [P] [US1] Write repository unit test: TestIncrementAttempts_Success_IncrementsCounter
- [ ] T031 [P] [US1] Write integration test in tests/integration/verify_otp_integration_test.go: TestIntegration_ValidOTP_FullStackSuccess with real PostgreSQL
- [ ] T032 [P] [US1] Write contract test in tests/contract/verify_otp_contract_test.go: TestContract_SuccessResponse_MatchesOpenAPISchema

**Run tests - verify all FAIL (RED phase complete)**

### Implementation for User Story 1 (GREEN Phase)

- [ ] T033 [US1] Implement request DTO validation in internal/handler/request.go with struct tags for OTP (required, len=6, numeric) and deviceAuthType (omitempty, eq=SMS)
- [ ] T034 [US1] Implement response DTO formatting in internal/handler/response.go with SuccessResponse and ErrorResponse structs matching API contract
- [ ] T035 [US1] Implement error mapper in internal/handler/error_mapper.go: mapToAPIError function converting domain errors to API error codes
- [ ] T036 [US1] Implement PostgreSQL transaction repository in internal/repository/transaction_repository.go with UpdateStatus and IncrementAttempts methods using pgx
- [ ] T037 [US1] Implement database models in internal/repository/models.go mapping to transactions table schema
- [ ] T038 [US1] Implement verify OTP use case in internal/usecase/verify_otp_usecase.go: Execute method with WU service call and transaction update orchestration
- [ ] T039 [US1] Implement HTTP handler in internal/handler/verify_otp_handler.go: VerifyOTP POST endpoint with validation, use case invocation, response formatting
- [ ] T040 [US1] Wire up dependencies in cmd/api/main.go: initialize repository, use case, handler with dependency injection
- [ ] T041 [US1] Register POST /v1/verify-otp route in cmd/api/main.go with logging middleware

**Run tests - verify all PASS (GREEN phase complete)**

### Refactor for User Story 1

- [ ] T042 [US1] Add structured logging to handler layer: request received, validation results, response status with zap contextual fields
- [ ] T043 [US1] Add structured logging to use case layer: verification start/complete, WU service call duration, decision points
- [ ] T044 [US1] Add structured logging to repository layer: query execution time, affected rows with zap
- [ ] T045 [US1] Add GoDoc comments to all exported functions, types, and interfaces in handler, usecase, repository packages
- [ ] T046 [US1] Run golangci-lint and fix any issues in US1 code
- [ ] T047 [US1] Verify test coverage ≥80% for US1 code paths: go test -coverprofile=coverage.out ./...

**Checkpoint**: User Story 1 complete - MVP ready for deployment. Core authentication flow fully functional and tested.

---

## Phase 4: User Story 2 - Invalid OTP Handling (Priority: P2)

**Goal**: Implement comprehensive error handling for invalid OTP formats and values with clear error codes and transaction status updates to FAIL

**Independent Test**: Submit invalid OTP formats (non-numeric, wrong length, incorrect value), verify error codes 01/04 returned, transaction status = OTP_VERIFY_FAIL

### Tests for User Story 2 (TDD - Write FIRST)

**⚠️ RED Phase: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T048 [P] [US2] Write handler unit test: TestValidateOTP_InvalidLength_Returns Error01 (OTP "12345" fails validation)
- [ ] T049 [P] [US2] Write handler unit test: TestValidateOTP_NonNumeric_ReturnsError01 (OTP "12A456" fails validation)
- [ ] T050 [P] [US2] Write handler unit test: TestValidateOTP_MissingOTP_ReturnsError01 (empty OTP fails validation)
- [ ] T051 [P] [US2] Write use case unit test: TestVerifyOTP_WUServiceReturnsInvalid_ReturnsError04AndUpdatesFail (mock WU client failure)
- [ ] T052 [P] [US2] Write use case unit test: TestVerifyOTP_Failure_UpdatesTransactionStatusToFail
- [ ] T053 [P] [US2] Write repository unit test: TestUpdateStatus_Fail_SetsOTPVerifyFail
- [ ] T054 [P] [US2] Write integration test: TestIntegration_InvalidOTPFormat_Returns400WithError01
- [ ] T055 [P] [US2] Write integration test: TestIntegration_WUServiceFails_Returns400WithError04AndFailStatus
- [ ] T056 [P] [US2] Write contract test: TestContract_ErrorResponse_MatchesOpenAPISchema with error codes 01 and 04

**Run tests - verify all FAIL (RED phase complete)**

### Implementation for User Story 2 (GREEN Phase)

- [ ] T057 [US2] Enhance request validation in internal/handler/request.go to return specific error for missing OTP field
- [ ] T058 [US2] Enhance error mapper in internal/handler/error_mapper.go: add mapping for validation errors to error code "01"
- [ ] T059 [US2] Enhance error mapper to handle WU service errors: map ErrWUVerificationFailed to error code "04"
- [ ] T060 [US2] Update use case in internal/usecase/verify_otp_usecase.go: handle WU verification failure, update transaction to OTP_VERIFY_FAIL
- [ ] T061 [US2] Update repository in internal/repository/transaction_repository.go: ensure UpdateStatus handles FAIL status correctly
- [ ] T062 [US2] Add HTTP 400 error response handling in internal/handler/verify_otp_handler.go for validation failures
- [ ] T063 [US2] Add HTTP 400/500 error response handling for WU service failures based on error type

**Run tests - verify all PASS (GREEN phase complete)**

### Refactor for User Story 2

- [ ] T064 [US2] Add error logging to handler: log validation failures with request context and masked OTP
- [ ] T065 [US2] Add error logging to use case: log WU service failures with error details and verification context
- [ ] T066 [US2] Add error logging to repository: log transaction update failures with transaction ID
- [ ] T067 [US2] Add test data fixtures in tests/contract/testdata/: invalid_otp_format.json, invalid_otp_value.json
- [ ] T068 [US2] Run golangci-lint and fix any issues in US2 code
- [ ] T069 [US2] Verify test coverage ≥80% including error paths

**Checkpoint**: User Story 2 complete - Invalid OTP handling with comprehensive error responses and status tracking

---

## Phase 5: User Story 3 - Verification Attempt Limit Protection (Priority: P2)

**Goal**: Implement brute-force attack prevention by tracking and enforcing maximum verification attempt limits

**Independent Test**: Simulate multiple failed attempts, verify that after reaching limit (3 attempts), subsequent requests return error code "03"

### Tests for User Story 3 (TDD - Write FIRST)

**⚠️ RED Phase: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T070 [P] [US3] Write use case unit test: TestVerifyOTP_AttemptLimitExceeded_ReturnsError03 (mock repo returns attempts = 3, max = 3)
- [ ] T071 [P] [US3] Write use case unit test: TestVerifyOTP_ChecksAttemptLimitBeforeWUCall (verify WU service NOT called when limit exceeded)
- [ ] T072 [P] [US3] Write repository unit test: TestCheckAttemptLimit_ExceedsMax_ReturnsError
- [ ] T073 [P] [US3] Write repository unit test: TestIncrementAttempts_ReachesMax_ConstraintPreventsExceed (database constraint test)
- [ ] T074 [P] [US3] Write integration test: TestIntegration_MultipleFailedAttempts_EventuallyReturnsError03 (3 failed attempts then 4th returns error 03)
- [ ] T075 [P] [US3] Write integration test: TestIntegration_AttemptLimitExceeded_LogsViolation
- [ ] T076 [P] [US3] Write contract test: TestContract_AttemptLimitError_MatchesOpenAPISchema with error code 03

**Run tests - verify all FAIL (RED phase complete)**

### Implementation for User Story 3 (GREEN Phase)

- [ ] T077 [US3] Add GetAttemptCount method to TransactionRepository interface in internal/usecase/interfaces.go
- [ ] T078 [US3] Implement GetAttemptCount in internal/repository/transaction_repository.go: SELECT verification_attempts, max_verification_attempts FROM transactions WHERE id = $1
- [ ] T079 [US3] Update use case in internal/usecase/verify_otp_usecase.go: check attempt limit BEFORE calling WU service, return ErrAttemptLimitExceeded if exceeded
- [ ] T080 [US3] Enhance error mapper in internal/handler/error_mapper.go: map ErrAttemptLimitExceeded to error code "03"
- [ ] T081 [US3] Update repository IncrementAttempts to use atomic UPDATE with RETURNING clause for thread safety
- [ ] T082 [US3] Add HTTP 400 error response handling in handler for attempt limit violations

**Run tests - verify all PASS (GREEN phase complete)**

### Refactor for User Story 3

- [ ] T083 [US3] Add security logging to use case: log attempt limit violations with user context, transaction ID, current attempt count
- [ ] T084 [US3] Add performance logging to repository: log slow attempt count queries (>100ms threshold)
- [ ] T085 [US3] Add GoDoc comments explaining security rationale for attempt limiting
- [ ] T086 [US3] Run golangci-lint and fix any issues in US3 code
- [ ] T087 [US3] Verify test coverage 100% for security-critical attempt limiting code

**Checkpoint**: User Story 3 complete - Brute-force attack prevention with attempt limiting fully operational

---

## Phase 6: User Story 4 - Invalid Device Type Handling (Priority: P3)

**Goal**: Implement device type validation rejecting non-SMS authentication methods for future extensibility

**Independent Test**: Submit requests with deviceAuthType values other than "SMS" (e.g., "EMAIL", "VOICE"), verify error code "02" returned

### Tests for User Story 4 (TDD - Write FIRST)

**⚠️ RED Phase: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T088 [P] [US4] Write handler unit test: TestValidateDeviceType_EMAIL_ReturnsError02 (deviceAuthType "EMAIL" fails validation)
- [ ] T089 [P] [US4] Write handler unit test: TestValidateDeviceType_VOICE_ReturnsError02 (deviceAuthType "VOICE" fails validation)
- [ ] T090 [P] [US4] Write handler unit test: TestValidateDeviceType_InvalidString_ReturnsError02 (random string fails validation)
- [ ] T091 [P] [US4] Write integration test: TestIntegration_InvalidDeviceType_Returns400WithError02
- [ ] T092 [P] [US4] Write contract test: TestContract_InvalidDeviceTypeError_MatchesOpenAPISchema with error code 02

**Run tests - verify all FAIL (RED phase complete)**

### Implementation for User Story 4 (GREEN Phase)

- [ ] T093 [US4] Enhance request validation in internal/handler/request.go: add custom validator for deviceAuthType allowing only "SMS" or empty
- [ ] T094 [US4] Enhance error mapper in internal/handler/error_mapper.go: map device type validation errors to error code "02"
- [ ] T095 [US4] Add HTTP 400 error response handling in handler for invalid device type
- [ ] T096 [US4] Update request DTO validation to properly handle case sensitivity (only "SMS" uppercase allowed)

**Run tests - verify all PASS (GREEN phase complete)**

### Refactor for User Story 4

- [ ] T097 [US4] Add validation logging to handler: log invalid device type attempts with provided value
- [ ] T098 [US4] Add test data fixture in tests/contract/testdata/: invalid_device_type.json
- [ ] T099 [US4] Add GoDoc comments explaining future extensibility for additional device types
- [ ] T100 [US4] Run golangci-lint and fix any issues in US4 code
- [ ] T101 [US4] Verify test coverage ≥80% for device type validation

**Checkpoint**: User Story 4 complete - Device type validation with extensibility foundation

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Final quality improvements, performance optimization, and production readiness

- [ ] T102 [P] Create integration test with docker-compose.test.yml for isolated PostgreSQL test instance
- [ ] T103 [P] Implement load test script using hey: 100 concurrent requests, verify p95 latency <2s per SC-007
- [ ] T104 [P] Add health check endpoint GET /health for container orchestration liveness/readiness probes
- [ ] T105 [P] Create .env.example with all required environment variables and documentation
- [ ] T106 Implement graceful shutdown in cmd/api/main.go: drain connections, close database pool, flush logs
- [ ] T107 [P] Add request timeout middleware (30s) to prevent hanging requests
- [ ] T108 [P] Add panic recovery middleware with structured error logging
- [ ] T109 Run security scan with gosec on entire codebase and fix any HIGH severity issues
- [ ] T110 Run go mod tidy and vulnerability check: go list -json -m all | nancy sleuth
- [ ] T111 [P] Optimize database queries: add EXPLAIN ANALYZE for slow queries, add indexes if needed
- [ ] T112 [P] Configure pgxpool connection settings: max connections 25, max idle time 5min, health check interval
- [ ] T113 [P] Add Prometheus metrics exposition for observability: request count, duration, error rate
- [ ] T114 Verify all exported functions have GoDoc comments with examples where appropriate
- [ ] T115 Run gofmt and goimports on entire codebase
- [ ] T116 Create CI/CD pipeline configuration (.github/workflows/ci.yml) with test, lint, build, security scan stages
- [ ] T117 [P] Add performance benchmarks for critical paths: BenchmarkVerifyOTPHandler, BenchmarkVerifyOTPUseCase
- [ ] T118 Run full integration test suite against real PostgreSQL and verify 99.9% success rate per SC-006
- [ ] T119 Validate OpenAPI contract: ensure contracts/verify-otp-openapi.yaml matches actual implementation
- [ ] T120 Final code coverage check: verify ≥80% overall, 100% for critical paths (auth, data integrity, security)

---

## Task Summary

**Total Tasks**: 120  
**By Phase**:
- Phase 1 (Setup): 8 tasks
- Phase 2 (Foundational): 15 tasks
- Phase 3 (US1 - P1 MVP): 24 tasks
- Phase 4 (US2 - P2): 22 tasks
- Phase 5 (US3 - P2): 18 tasks
- Phase 6 (US4 - P3): 14 tasks
- Phase 7 (Polish): 19 tasks

**By User Story**:
- US1 (Successful OTP): 24 tasks
- US2 (Invalid OTP): 22 tasks
- US3 (Attempt Limiting): 18 tasks
- US4 (Device Type): 14 tasks
- Infrastructure/Shared: 42 tasks

**Parallel Work Opportunities**: 48 tasks marked [P] can be executed in parallel

---

## Dependencies & Execution Order

### User Story Completion Order

```
Phase 1-2 (Setup & Foundation)
       ↓
   [MUST COMPLETE BEFORE USER STORIES]
       ↓
┌──────┴──────┐
│   Phase 3   │  User Story 1 (P1) ← MVP: Deploy after this
│     US1     │  Can deploy independently
└──────┬──────┘
       ↓
┌──────┴──────┐
│   Phase 4   │  User Story 2 (P2)
│     US2     │  Depends on US1 (error handling extends success path)
└──────┬──────┘
       ↓
┌──────┴──────┐
│   Phase 5   │  User Story 3 (P2)
│     US3     │  Depends on US1 and US2 (adds attempt limiting to existing flows)
└──────┬──────┘
       ↓
┌──────┴──────┐
│   Phase 6   │  User Story 4 (P3)
│     US4     │  Independent validation, can be done in parallel with US3
└──────┬──────┘
       ↓
   Phase 7 (Polish)
```

**Critical Path**: Setup → Foundation → US1 → US2 → US3 → US4 → Polish

**Minimum Viable Product (MVP)**: Complete through Phase 3 (US1) = 47 tasks

---

## Parallel Execution Examples

### Phase 1 (Setup) - Parallel Work
**Can run simultaneously**:
- Team Member 1: T001, T002 (directory structure)
- Team Member 2: T003, T004 (dependencies)
- Team Member 3: T006, T007 (Docker setup)
- Team Member 4: T005, T008 (linting + docs)

### Phase 2 (Foundation) - Parallel Work
**Wave 1** (after migrations ready):
- Team Member 1: T013, T014 (config)
- Team Member 2: T017 (entities)
- Team Member 3: T020, T021 (WU client)
- Team Member 4: T022, T023 (test helpers)

**Wave 2** (after Wave 1):
- Team Member 1: T015, T016 (logging)
- Team Member 2: T018, T019 (interfaces + errors)

### Phase 3 (US1) - Parallel Test Writing
**All test tasks T024-T032 can be written in parallel by different team members**:
- Team Member 1: Handler tests (T024-T026)
- Team Member 2: Use case tests (T027-T028)
- Team Member 3: Repository tests (T029-T030)
- Team Member 4: Integration + contract tests (T031-T032)

### Phase 3 (US1) - Parallel Implementation
**After tests written**:
- Team Member 1: Handler layer (T033-T035, T039)
- Team Member 2: Use case layer (T038)
- Team Member 3: Repository layer (T036-T037)
- Team Member 4: Integration (T040-T041)

### Phase 7 (Polish) - Parallel Work
**Can run simultaneously**:
- Team Member 1: T102, T103 (testing)
- Team Member 2: T104, T105 (ops)
- Team Member 3: T109, T110 (security)
- Team Member 4: T111, T112 (performance)
- Team Member 5: T113, T116 (observability + CI/CD)

---

## Format Validation ✅

**All 120 tasks follow strict checklist format**:
- ✅ Checkbox: `- [ ]` at start
- ✅ Task ID: Sequential T001-T120
- ✅ [P] marker: 48 tasks marked as parallelizable
- ✅ [Story] label: US1 (24), US2 (22), US3 (18), US4 (14)
- ✅ Description: Clear action with exact file path
- ✅ No [NEEDS CLARIFICATION] markers

**Independent Test Criteria**:
- ✅ US1: POST valid OTP → verify success response + DB status
- ✅ US2: POST invalid OTP → verify error codes + FAIL status
- ✅ US3: Exceed attempts → verify error 03 + limit enforced
- ✅ US4: Invalid device type → verify error 02

---

## Next Steps

1. **Start with MVP**: Complete Phases 1-3 (47 tasks) for deployable core authentication
2. **Run quality gates** after each phase:
   ```bash
   go test ./... -v
   go test ./... -coverprofile=coverage.out
   golangci-lint run ./...
   gosec ./...
   ```
3. **Deploy MVP** after Phase 3, gather feedback
4. **Iterate** through Phases 4-7 for enhanced security and production readiness

**Estimated Effort**:
- Setup + Foundation: 2-3 days
- US1 (MVP): 3-4 days
- US2-US4: 4-5 days
- Polish: 2-3 days
- **Total**: 11-15 days (with 2-3 developers working in parallel)
