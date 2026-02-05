# Feature Specification: Verify OTP API

**Feature Branch**: `001-verify-otp-api`  
**Created**: 2026-01-30  
**Status**: Draft  
**Input**: User description: "Verify OTP API - POST /v1/verify-otp endpoint with validation, business logic for transaction status updates, and comprehensive error handling"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Successful OTP Verification (Priority: P1)

A user submits a valid 6-digit numeric OTP received via SMS to verify their identity and complete their authentication journey. The system validates the OTP, updates the transaction status to success, and returns access token configuration.

**Why this priority**: Core authentication flow - without this, users cannot complete identity verification and access the system. This is the primary success path that delivers immediate business value.

**Independent Test**: Can be fully tested by sending a POST request with valid OTP and device type, verifying the transaction status is updated to OTP_VERIFY_SUCCESS, and confirming the response contains access token details.

**Acceptance Scenarios**:

1. **Given** a user has received a valid 6-digit OTP via SMS, **When** they submit the OTP with deviceAuthType "SMS", **Then** the system validates the OTP, updates transaction status to OTP_VERIFY_SUCCESS, and returns status code "00" with accessTokenExpiry and atCount data
2. **Given** a user submits a valid OTP, **When** deviceAuthType is empty or not provided, **Then** the system defaults to "SMS" and processes the verification successfully
3. **Given** a valid OTP verification request, **When** processed successfully, **Then** the system logs the request, validation steps, and successful response

---

### User Story 2 - Invalid OTP Handling (Priority: P2)

A user submits an invalid OTP (wrong format, incorrect value, or expired), and the system rejects the verification attempt with clear error messaging while updating the transaction status to failed and tracking verification attempts.

**Why this priority**: Security and user experience - prevents unauthorized access while providing clear feedback. Essential for maintaining system integrity.

**Independent Test**: Can be tested by submitting various invalid OTP formats (non-numeric, wrong length, incorrect value) and verifying appropriate error codes are returned, transaction status updates to OTP_VERIFY_FAIL, and attempt counter increments.

**Acceptance Scenarios**:

1. **Given** a user submits an OTP that is not 6 digits, **When** the validation runs, **Then** the system returns error code "01" with description "Mandatory Data missing or invalid (OTP)" and HTTP 400 status
2. **Given** a user submits a non-numeric OTP, **When** the validation runs, **Then** the system returns error code "01" and logs the validation failure
3. **Given** a user submits a valid format but incorrect OTP value, **When** verification fails at the backend, **Then** the system returns error code "04" with "WU Verify OTP failed", updates transaction status to OTP_VERIFY_FAIL, and logs the failure
4. **Given** any OTP verification failure, **When** the error response is generated, **Then** the system returns HTTP 400 or 500 based on error type with structured error details

---

### User Story 3 - Verification Attempt Limit Protection (Priority: P2)

The system prevents brute-force attacks by tracking and limiting OTP verification attempts, rejecting requests when the maximum attempt count is exceeded.

**Why this priority**: Security critical - prevents malicious actors from attempting unlimited OTP guesses. Protects user accounts and system integrity.

**Independent Test**: Can be tested by simulating multiple failed OTP attempts and verifying that after reaching the limit, subsequent requests return error code "03" regardless of OTP validity.

**Acceptance Scenarios**:

1. **Given** a user has reached the maximum OTP verification attempts, **When** they submit another OTP (even if valid), **Then** the system returns error code "03" with description "OTP verification count exceeds limit" and HTTP 400 status
2. **Given** the verification count limit is exceeded, **When** the request is rejected, **Then** the system logs the attempt limit violation with user context

---

### User Story 4 - Invalid Device Type Handling (Priority: P3)

The system validates the deviceAuthType parameter and rejects requests with unsupported authentication methods, currently only allowing SMS-based verification.

**Why this priority**: Input validation and future extensibility - ensures data integrity and prepares for potential multi-channel authentication expansion.

**Independent Test**: Can be tested by submitting requests with various deviceAuthType values (e.g., "EMAIL", "VOICE", invalid strings) and verifying error code "02" is returned for non-SMS types.

**Acceptance Scenarios**:

1. **Given** a user submits an OTP with deviceAuthType other than "SMS", **When** the validation runs, **Then** the system returns error code "02" with description "Invalid Device type (Only SMS allowed)" and HTTP 400 status
2. **Given** an invalid device type is provided, **When** the error is logged, **Then** the system captures the invalid value and request context

---

### Edge Cases

- What happens when the OTP field is completely missing from the request payload?
- How does the system handle OTP values with leading zeros (e.g., "000123")?
- What happens when the request contains extra unexpected fields?
- How does the system behave if the transaction record doesn't exist for updating status?
- What happens when database connection fails during transaction status update?
- How does the system handle concurrent OTP verification attempts from the same user?
- What happens if the verification service (WU) is unavailable or times out?
- How are network interruptions during the verification process handled?

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST expose a POST endpoint at `/v1/verify-otp` to accept OTP verification requests
- **FR-002**: System MUST accept JSON requests with structure containing `data.otp` and `data.deviceAuthType` fields
- **FR-003**: System MUST validate that OTP is numeric and exactly 6 digits in length before processing
- **FR-004**: System MUST validate that deviceAuthType is "SMS" or empty (defaulting to "SMS" when empty)
- **FR-005**: System MUST reject requests with non-numeric OTP values and return error code "01"
- **FR-006**: System MUST reject requests with OTP not exactly 6 digits and return error code "01"
- **FR-007**: System MUST reject requests with deviceAuthType other than "SMS" and return error code "02"
- **FR-008**: System MUST track OTP verification attempt count and reject requests exceeding the limit with error code "03"
- **FR-009**: System MUST verify the OTP with backend verification service (referenced as "WU")
- **FR-010**: System MUST update the transactions table `user_journey_status` field to "OTP_VERIFY_SUCCESS" on successful verification
- **FR-011**: System MUST update the transactions table `user_journey_status` field to "OTP_VERIFY_FAIL" on failed verification
- **FR-012**: System MUST return success response with status code "00" and data containing `accessTokenExpiry` and `atCount` on successful verification
- **FR-013**: System MUST return error response with appropriate error code ("01", "02", "03", "04") and HTTP status (400 or 500) on failures
- **FR-014**: System MUST return HTTP 400 for client errors (validation failures, business rule violations)
- **FR-015**: System MUST return HTTP 500 for server errors (database failures, service unavailability)
- **FR-016**: System MUST log request received, validation steps, errors, and response for every API call
- **FR-017**: System MUST structure error responses with `status`, `data` (null on error), and `errors` array containing error details
- **FR-018**: System MUST structure success responses with `status`, `data` object, and `errors` (null on success)
- **FR-019**: System MUST include customMessage with language and message fields in status responses
- **FR-020**: System MUST handle WU verification service failures and return error code "04" with appropriate HTTP status

### Key Entities *(include if feature involves data)*

- **OTP Verification Request**: User-submitted data containing the one-time password and authentication method type, requiring validation before processing
- **Transaction Record**: Database record tracking user authentication journey with fields including user_journey_status that gets updated based on verification outcome
- **Verification Attempt Counter**: Tracking mechanism (likely associated with transaction or user session) that counts failed verification attempts to enforce security limits
- **Access Token Configuration**: Response data containing token expiry duration (in minutes/seconds) and attempt count, returned upon successful verification
- **Error Response**: Structured error information containing code, description, and contextual details for failed operations

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Valid OTP submissions are verified and processed within 2 seconds from request to response
- **SC-002**: Invalid OTP formats are rejected with appropriate error codes within 500 milliseconds (validation-only, no backend call)
- **SC-003**: 100% of OTP verification attempts are logged with complete request/response details for audit and debugging
- **SC-004**: System successfully prevents brute-force attacks by enforcing attempt limits with zero bypass scenarios
- **SC-005**: Error responses provide clear, actionable error codes enabling clients to implement appropriate user messaging
- **SC-006**: Transaction status updates complete successfully in 99.9% of verification attempts (success or fail status recorded)
- **SC-007**: System handles 100 concurrent OTP verification requests without performance degradation
- **SC-008**: Zero SQL injection vulnerabilities in OTP validation and transaction update operations

## Assumptions

- Maximum OTP verification attempt count is defined elsewhere in the system configuration (not specified in requirements)
- "WU" refers to an existing backend verification service with its own API contract
- Transaction records already exist before OTP verification (created during OTP generation phase)
- Access token expiry value ("720") represents minutes or seconds (assumed minutes based on typical patterns)
- The `atCount` field represents remaining verification attempts or total attempts made (context suggests remaining)
- Database schema for transactions table already includes `user_journey_status` field
- Authentication/authorization for the endpoint itself is handled by middleware (not specified in OTP verification logic)
- Request correlation/tracking IDs are provided by infrastructure logging (not explicitly in request payload)
- Language codes follow standard ISO format ("EN" for English as shown in example)
- Custom messages can be empty strings when no specific message is needed

## Dependencies

- Backend OTP verification service (WU) must be available and operational
- Database (PostgreSQL) must be accessible for transaction status updates
- Transactions table must exist with appropriate schema including `user_journey_status` field
- Logging infrastructure (zap) must be configured and operational
- Request validation framework/library for input sanitization
- HTTP framework (standard library or gin) for endpoint implementation

## Out of Scope

- OTP generation and delivery (separate feature)
- User registration or account creation
- Access token generation and management (only expiry configuration returned)
- Session management beyond verification
- Rate limiting at infrastructure level (though attempt limiting is in scope)
- Multi-factor authentication beyond SMS OTP
- OTP resend functionality
- Localization/translation of error messages (only language code provided)
- Detailed audit trail beyond basic logging
- Admin interfaces for managing OTP settings or viewing verification history
