<!--
SYNC IMPACT REPORT
==================
Version Change: Initial → 1.0.0
Type: MINOR (Initial constitution creation with full governance framework)

Principles Defined:
  + I. Clean Architecture (Uncle Bob's 3-Layer Pattern)
  + II. Test-First Development (NON-NEGOTIABLE)
  + III. Comprehensive Testing Coverage
  + IV. Structured Logging & Observability
  + V. Repository & Dependency Standards

Sections Added:
  + Core Principles (5 principles)
  + Technology Stack & Standards
  + Development Workflow & Quality Gates
  + Governance

Templates Status:
  ✅ plan-template.md - Constitution Check section aligns with principles
  ✅ spec-template.md - User scenarios and requirements match testing requirements
  ✅ tasks-template.md - Phase structure supports TDD and layer-based implementation
  ⚠ Templates require no updates (generic enough to support constitution)

Follow-up TODOs:
  - None (all fields completed based on user requirements)

Date: 2026-01-30
-->

# Management System Constitution

## Core Principles

### I. Clean Architecture (Uncle Bob's 3-Layer Pattern)

**MUST** implement all features using Uncle Bob's Clean Architecture with exactly three layers:

- **Handler Layer**: HTTP/CLI entry points, request/response handling, input validation, error formatting. MUST NOT contain business logic.
- **Use Case Layer**: Business logic orchestration, domain rules, application workflows. MUST be framework-agnostic and independently testable.
- **Repository Layer**: Data access abstraction, database operations, external service integration. MUST implement interfaces defined by use case layer.

**Dependency Rule**: Dependencies MUST point inward only. Handlers depend on use cases; use cases depend on repository interfaces; repositories implement interfaces without reverse dependencies.

**Rationale**: Enforces separation of concerns, enables independent testing of business logic, facilitates technology replacement without business logic changes, ensures testability at each layer boundary.

### II. Test-First Development (NON-NEGOTIABLE)

**Test-Driven Development (TDD) is mandatory**:

1. **Tests MUST be written first** before any implementation code
2. **Tests MUST fail initially** (Red phase) - verify failure before proceeding
3. **Implementation follows** to make tests pass (Green phase)
4. **Refactor** while maintaining passing tests
5. **User approval required** on test scenarios before implementation begins

**No code merges without corresponding tests**. Every pull request MUST include tests that were written before the implementation.

**Rationale**: Ensures requirements are clearly defined, prevents over-engineering, creates living documentation, catches regressions early, forces testable design patterns.

### III. Comprehensive Testing Coverage

**ALL three layers MUST have both unit tests AND integration tests**:

**Unit Tests** (using testify library):
- **Handler Layer**: Test request parsing, validation, response formatting, error handling in isolation (mock use cases)
- **Use Case Layer**: Test business logic, workflows, edge cases in isolation (mock repositories)
- **Repository Layer**: Test data access logic, query construction, error handling (mock database or use in-memory)

**Integration Tests** (using testify library):
- **Handler → Use Case → Repository**: Full stack tests with real database (PostgreSQL test instance)
- **API Contract Tests**: Verify endpoint contracts, request/response schemas, status codes
- **Database Integration**: Test migrations, transactions, constraints, data integrity

**Coverage Requirements**:
- Minimum 80% code coverage across all layers
- 100% coverage for critical paths (authentication, authorization, data integrity)
- Edge cases and error scenarios MUST be tested

**Rationale**: Layer-by-layer testing isolates failures, integration tests verify system cohesion, comprehensive coverage prevents production surprises.

### IV. Structured Logging & Observability

**Logging MUST use the zap library exclusively**:

- **Structured logging required**: All logs MUST use structured fields (no string concatenation)
- **Log Levels**:
  - `Debug`: Development details, verbose information (disabled in production)
  - `Info`: Normal operations, significant events, state changes
  - `Warn`: Recoverable errors, degraded functionality, unusual conditions
  - `Error`: Operation failures requiring attention
  - `Fatal`: Unrecoverable failures requiring shutdown
  
- **Contextual Information**: Include request IDs, user IDs, correlation IDs, operation context
- **Performance Logging**: Log slow operations (>100ms database queries, >500ms API calls)
- **Security Events**: Log authentication attempts, authorization failures, sensitive data access

**Per-Layer Logging Requirements**:
- **Handler**: Request/response logging, authentication events, input validation failures
- **Use Case**: Business operation start/complete, decision points, business rule violations
- **Repository**: Database query execution time, connection pool status, data access errors

**Rationale**: Zap provides high-performance structured logging essential for production debugging, structured fields enable log aggregation and analysis, consistent logging across layers aids troubleshooting.

### V. Repository & Dependency Standards

**Go Modules & Dependencies**:
- **MUST use Go modules** for dependency management
- **MUST pin dependency versions** in go.mod
- **MUST NOT use** deprecated or unmaintained libraries
- **Security**: Run `go mod tidy` and vulnerability scans before every merge

**Repository Pattern**:
- **Interfaces defined in use case layer**, implementations in repository layer
- **Connection pooling required** for PostgreSQL (pgx preferred driver)
- **Transaction management** MUST be handled at repository layer
- **Migration management** using a standard tool (e.g., golang-migrate, goose)

**Code Organization**:
```
/cmd              - Application entry points
/internal
  /handler        - Handler layer (HTTP, CLI)
  /usecase        - Use case layer (business logic)
  /repository     - Repository layer (data access)
  /entity         - Domain entities (shared across layers)
  /config         - Configuration management
/pkg              - Public libraries (if any)
/migrations       - Database migrations
/tests
  /unit           - Unit tests per layer
  /integration    - Integration tests
```

**Rationale**: Clear structure prevents circular dependencies, enforces architectural boundaries, enables straightforward navigation and onboarding.

## Technology Stack & Standards

**Required Technologies**:
- **Language**: Go (latest stable version recommended, minimum Go 1.21)
- **Database**: PostgreSQL (version 14+ recommended)
- **Testing Framework**: testify/suite, testify/assert, testify/mock
- **Logging**: zap (uber-go/zap)
- **Database Driver**: pgx or lib/pq with connection pooling
- **HTTP Framework**: Standard library or gin-gonic/gin (if web API required)

**Prohibited**:
- Global state (except logger initialization)
- Direct database access outside repository layer
- Business logic in handlers or repositories
- Non-testify testing libraries (maintain consistency)
- String-based logging (zap structured logging only)

**Code Quality Standards**:
- **MUST pass** `go vet` and `golangci-lint` without errors
- **MUST format** code with `gofmt` or `goimports`
- **MUST document** exported functions, types, and packages
- **Error handling**: MUST wrap errors with context (`fmt.Errorf` with `%w`)
- **Context propagation**: MUST pass `context.Context` through call chains

## Development Workflow & Quality Gates

**Feature Development Workflow**:

1. **Specification Phase**: Create feature spec with user stories, acceptance criteria, test scenarios
2. **Planning Phase**: Design data models, define interfaces, plan layer interactions
3. **Test Writing Phase**: Write failing tests for all layers (unit + integration)
4. **Implementation Phase**: Implement to pass tests (Red → Green → Refactor)
5. **Review Phase**: Code review verifying architecture compliance, test coverage, documentation
6. **Integration Phase**: Merge after all gates pass

**Quality Gates (ALL must pass before merge)**:

- ✅ All tests pass (unit + integration)
- ✅ Code coverage ≥ 80% (critical paths 100%)
- ✅ Clean architecture verified (dependencies point inward only)
- ✅ Linters pass (go vet, golangci-lint)
- ✅ Documentation complete (GoDoc for exported items)
- ✅ Security scan passes (gosec, go mod vulnerabilities)
- ✅ Integration tests run against real PostgreSQL instance
- ✅ Logging uses zap structured logging exclusively
- ✅ No business logic in handlers or repositories

**Code Review Checklist**:
- [ ] Architecture: Three layers clearly separated, dependencies point inward
- [ ] Tests: Written before implementation, comprehensive coverage
- [ ] Logging: Zap structured logging at appropriate levels
- [ ] Error Handling: Errors wrapped with context, properly propagated
- [ ] Database: Repository pattern followed, transactions managed correctly
- [ ] Security: No SQL injection vulnerabilities, input validation present

## Governance

**This constitution supersedes all other development practices and guidelines.**

**Amendment Process**:
1. Proposed changes MUST be documented with rationale
2. Impact analysis MUST include affected code, templates, documentation
3. Version bump according to semantic versioning:
   - **MAJOR**: Backward-incompatible changes (e.g., removing/changing core principles)
   - **MINOR**: New principles, expanded guidance (e.g., adding new standards)
   - **PATCH**: Clarifications, wording improvements, non-semantic fixes
4. Migration plan MUST be provided for breaking changes
5. Amendments require approval before adoption

**Enforcement**:
- All pull requests MUST verify compliance with constitution principles
- Architecture violations MUST be justified and documented
- Quality gates are enforced via CI/CD pipeline
- Regular audits to ensure ongoing compliance

**Runtime Guidance**:
- Developers MUST consult `.specify/templates/agent-file-template.md` for AI-assisted development guidance
- Specifications follow `.specify/templates/spec-template.md`
- Implementation plans follow `.specify/templates/plan-template.md`
- Tasks organized per `.specify/templates/tasks-template.md`

**Version**: 1.0.0 | **Ratified**: 2026-01-30 | **Last Amended**: 2026-01-30
