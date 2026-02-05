# Data Model: Verify OTP API

**Feature**: Verify OTP API (001-verify-otp-api)  
**Date**: 2026-01-30  
**Purpose**: Define domain entities, database schema, and data relationships

## Domain Entities

### 1. VerificationRequest

**Purpose**: Represents an OTP verification request from the client

**Attributes**:
- `OTP` (string): The 6-digit numeric one-time password to verify
- `DeviceAuthType` (string): Authentication device type (currently only "SMS" supported, defaults to "SMS" if empty)

**Validation Rules**:
- OTP: Required, must be exactly 6 characters, must be numeric
- DeviceAuthType: Optional (defaults to "SMS"), must be "SMS" if provided

**Lifecycle**: Created from HTTP request, validated at handler layer, passed to use case layer

**Related Entities**: None (input DTO)

---

### 2. VerificationResult

**Purpose**: Represents the outcome of an OTP verification operation

**Attributes**:
- `Success` (bool): Whether verification succeeded or failed
- `ErrorCode` (string): Business error code if failed ("01", "02", "03", "04", or empty)
- `ErrorDescription` (string): Human-readable error description
- `AccessTokenExpiry` (int): Token expiry duration in minutes (720) - only set on success
- `AttemptCount` (int): Current verification attempt count (atCount field) - only set on success

**States**:
- Success state: Success=true, ErrorCode="", AccessTokenExpiry and AttemptCount populated
- Failure state: Success=false, ErrorCode and ErrorDescription populated, data fields empty

**Lifecycle**: Created by use case layer after verification, transformed to HTTP response by handler

**Related Entities**: VerificationRequest (input), Transaction (causes status update)

---

### 3. Transaction

**Purpose**: Database record tracking user authentication journey with verification status

**Attributes**:
- `ID` (string/UUID): Unique transaction identifier (primary key)
- `UserJourneyStatus` (string): Current stage in authentication flow (updated to "OTP_VERIFY_SUCCESS" or "OTP_VERIFY_FAIL")
- `VerificationAttempts` (int): Number of OTP verification attempts made
- `MaxVerificationAttempts` (int): Maximum allowed verification attempts (configured limit, default 3)
- `CreatedAt` (timestamp): Transaction creation time
- `UpdatedAt` (timestamp): Last update time
- [Additional fields]: User ID, session ID, etc. (assumed to exist, not modified by this feature)

**Business Rules**:
- VerificationAttempts must not exceed MaxVerificationAttempts
- UserJourneyStatus transitions:
  - Any prior status → "OTP_VERIFY_SUCCESS" (on successful verification)
  - Any prior status → "OTP_VERIFY_FAIL" (on failed verification)
- VerificationAttempts increments on each verification attempt (success or failure)

**Lifecycle**: Created during OTP generation (separate feature), updated by this feature during verification

**Related Entities**: VerificationRequest (triggers update), VerificationResult (reflects update outcome)

---

### 4. WUVerificationRequest

**Purpose**: Request payload for WU backend verification service

**Attributes**:
- `OTP` (string): The OTP to verify
- [Additional fields]: Transaction ID, timestamp, signature (assumed based on typical verification service patterns)

**Lifecycle**: Created by use case layer, sent to WU service via HTTP client

**Related Entities**: VerificationRequest (source of OTP)

**Note**: Exact schema depends on WU service contract (assumed to exist)

---

### 5. WUVerificationResponse

**Purpose**: Response from WU backend verification service

**Attributes**:
- `Valid` (bool): Whether OTP is valid
- `ErrorCode` (string): WU service error code (if verification fails)
- `ErrorMessage` (string): WU service error description

**Lifecycle**: Received from WU service, interpreted by use case layer

**Related Entities**: VerificationResult (influences success/failure)

**Note**: Exact schema depends on WU service contract (assumed to exist)

---

### 6. APIResponse

**Purpose**: Standardized HTTP response structure for success and error cases

**Attributes**:
- `Status` (StatusInfo): Status information
  - `Code` (string): Response code ("00" for success, "06" for error)
  - `Description` (string): Response description ("Success" or "Error")
  - `CustomMessage` (CustomMessage):
    - `Message` (string): Custom message text (often empty)
    - `Language` (string): Language code (e.g., "EN")
- `Data` (interface{}): Response data (object on success, null on error)
  - On success: `{accessTokenExpiry: "720", atCount: "5"}`
  - On error: `null`
- `Errors` ([]ErrorDetail): Array of errors (null on success, populated on error)
  - `Code` (string): Error code ("01", "02", "03", "04")
  - `Description` (string): Error description

**Variants**:
- Success Response: Status.Code="00", Data populated, Errors=null
- Error Response: Status.Code="06", Data=null, Errors populated

**Lifecycle**: Created by handler layer from VerificationResult, serialized to JSON HTTP response

**Related Entities**: VerificationResult (source of data)

---

## Database Schema

### Transactions Table

**Table Name**: `transactions`

**Schema**:
```sql
CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- User journey tracking
    user_journey_status VARCHAR(50) NOT NULL,
    
    -- OTP verification tracking
    verification_attempts INTEGER NOT NULL DEFAULT 0,
    max_verification_attempts INTEGER NOT NULL DEFAULT 3,
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Additional fields (assumed to exist for broader authentication system)
    user_id UUID,
    session_id VARCHAR(255),
    device_info JSONB,
    
    -- Constraints
    CONSTRAINT check_attempt_limit 
        CHECK (verification_attempts <= max_verification_attempts),
    CONSTRAINT check_status_values
        CHECK (user_journey_status IN (
            'OTP_SENT', 
            'OTP_VERIFY_SUCCESS', 
            'OTP_VERIFY_FAIL',
            -- Other possible status values
            'INITIATED',
            'COMPLETED'
        ))
);
```

**Indexes**:
```sql
-- Primary key automatically indexed
CREATE INDEX idx_transactions_user_id ON transactions(user_id);
CREATE INDEX idx_transactions_status ON transactions(user_journey_status);
CREATE INDEX idx_transactions_created_at ON transactions(created_at DESC);
```

**Triggers**:
```sql
-- Auto-update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_transactions_updated_at
    BEFORE UPDATE ON transactions
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

**Migration Strategy**:
- Migration 000001: Create transactions table with basic fields
- Migration 000002: Add verification_attempts and max_verification_attempts columns
- Migration 000003: Add constraints and indexes

---

## Data Relationships

### Entity Relationship Diagram

```
┌─────────────────────┐
│ VerificationRequest │ (Input from client)
│ - otp               │
│ - deviceAuthType    │
└──────────┬──────────┘
           │
           │ validates & processes
           ▼
    ┌──────────────┐
    │  Use Case    │
    │   Layer      │
    └──────┬───────┘
           │
           ├─────────────────────┐
           │                     │
           │ queries/updates     │ calls
           ▼                     ▼
    ┌─────────────┐      ┌───────────────────┐
    │ Transaction │      │ WU Verification   │
    │  (Database) │      │     Service       │
    │             │      │ (External API)    │
    └─────────────┘      └───────────────────┘
           │                     │
           │                     │
           │ status result       │ valid/invalid result
           └─────────────────────┘
                     │
                     ▼
           ┌──────────────────┐
           │ VerificationResult│
           │ - success         │
           │ - errorCode       │
           │ - data            │
           └──────────┬─────────┘
                      │
                      │ transforms to
                      ▼
              ┌──────────────┐
              │ APIResponse  │
              │ - status     │
              │ - data       │
              │ - errors     │
              └──────────────┘
                      │
                      ▼
              (HTTP Response)
```

### Data Flow

**Successful Verification Flow**:
1. Client sends VerificationRequest → Handler
2. Handler validates request format → Use Case
3. Use Case checks Transaction.VerificationAttempts < MaxVerificationAttempts
4. Use Case sends OTP to WU Service → receives Valid=true
5. Use Case updates Transaction.UserJourneyStatus = "OTP_VERIFY_SUCCESS"
6. Use Case increments Transaction.VerificationAttempts
7. Use Case creates VerificationResult (Success=true, AccessTokenExpiry=720, AttemptCount=current)
8. Handler transforms to APIResponse (Status.Code="00", Data populated)
9. Handler returns HTTP 200 with JSON response

**Failed Verification Flow** (Invalid OTP):
1. Client sends VerificationRequest → Handler
2. Handler validates request format (passes) → Use Case
3. Use Case checks attempts (passes)
4. Use Case sends OTP to WU Service → receives Valid=false, ErrorCode="INVALID"
5. Use Case updates Transaction.UserJourneyStatus = "OTP_VERIFY_FAIL"
6. Use Case increments Transaction.VerificationAttempts
7. Use Case creates VerificationResult (Success=false, ErrorCode="04", ErrorDescription="WU Verify OTP failed")
8. Handler transforms to APIResponse (Status.Code="06", Errors=[{Code:"04", Description:"WU Verify OTP failed"}])
9. Handler returns HTTP 400 with JSON error response

**Validation Failure Flow** (Invalid Format):
1. Client sends VerificationRequest → Handler
2. Handler validates request format (fails: OTP not 6 digits)
3. Handler creates APIResponse (Status.Code="06", Errors=[{Code:"01", Description:"Mandatory Data missing or invalid (OTP)"}])
4. Handler returns HTTP 400 with JSON error response
5. Use Case never invoked (fail fast at handler)

---

## Data Validation Rules

### Input Validation (Handler Layer)

**VerificationRequest.OTP**:
- Required: Yes
- Type: String
- Format: Numeric characters only (0-9)
- Length: Exactly 6 characters
- Examples:
  - Valid: "123456", "000000", "999999"
  - Invalid: "12345" (too short), "1234567" (too long), "12A456" (non-numeric), "" (empty)
- Error: Code "01", Description "Mandatory Data missing or invalid (OTP)"

**VerificationRequest.DeviceAuthType**:
- Required: No (defaults to "SMS" if empty)
- Type: String
- Allowed Values: "SMS"
- Examples:
  - Valid: "SMS", "" (defaults to SMS), null (defaults to SMS)
  - Invalid: "EMAIL", "VOICE", "TOTP", "sms" (case-sensitive)
- Error: Code "02", Description "Invalid Device type (Only SMS allowed)"

### Business Rule Validation (Use Case Layer)

**Attempt Limit**:
- Rule: Transaction.VerificationAttempts < Transaction.MaxVerificationAttempts
- Check: Before calling WU service
- Error: Code "03", Description "OTP verification count exceeds limit"
- HTTP Status: 400

**WU Verification**:
- Rule: WU service returns Valid=true
- Check: After calling WU service
- Error: Code "04", Description "WU Verify OTP failed"
- HTTP Status: 400 (client error: wrong OTP) or 500 (WU service error)

### Database Constraints

**Check Constraint**:
```sql
CONSTRAINT check_attempt_limit 
    CHECK (verification_attempts <= max_verification_attempts)
```
- Prevents database-level violations
- Returns error if update would exceed limit

**Not Null Constraints**:
- user_journey_status: Must always have a value
- verification_attempts: Must always be a number (default 0)
- max_verification_attempts: Must always be a number (default 3)

---

## Data Transformation Mapping

### Request → Domain Entity

**HTTP Request → VerificationRequest**:
```json
// Input
{
    "data": {
        "otp": "123456",
        "deviceAuthType": "SMS"
    }
}

// Domain Entity
VerificationRequest{
    OTP: "123456",
    DeviceAuthType: "SMS"
}
```

### Domain Entity → Response

**VerificationResult (Success) → APIResponse**:
```go
// Domain Entity
VerificationResult{
    Success: true,
    ErrorCode: "",
    AccessTokenExpiry: 720,
    AttemptCount: 5
}

// HTTP Response
{
    "status": {
        "code": "00",
        "description": "Success",
        "customMessage": {
            "message": "",
            "language": "EN"
        }
    },
    "data": {
        "accessTokenExpiry": "720",
        "atCount": "5"
    },
    "errors": null
}
```

**VerificationResult (Failure) → APIResponse**:
```go
// Domain Entity
VerificationResult{
    Success: false,
    ErrorCode: "01",
    ErrorDescription: "Mandatory Data missing or invalid (OTP)"
}

// HTTP Response
{
    "status": {
        "code": "06",
        "description": "Error",
        "customMessage": {
            "message": "FAILED",
            "language": "EN"
        }
    },
    "data": null,
    "errors": [
        {
            "code": "01",
            "description": "Mandatory Data missing or invalid (OTP)"
        }
    ]
}
```

---

## Performance Considerations

### Database Query Patterns

**Query 1: Check Attempt Limit**
```sql
SELECT verification_attempts, max_verification_attempts 
FROM transactions 
WHERE id = $1;
```
- Frequency: Every verification request
- Expected rows: 1
- Performance: ~5-10ms (indexed primary key lookup)

**Query 2: Update Status and Increment Attempts** (Atomic)
```sql
BEGIN;
UPDATE transactions 
SET user_journey_status = $1,
    verification_attempts = verification_attempts + 1
WHERE id = $2
RETURNING verification_attempts;
COMMIT;
```
- Frequency: Every verification request
- Expected rows: 1
- Performance: ~10-20ms (write with index lookup)

**Total Database Time**: ~15-30ms per request (well within 50ms budget from research)

### Data Volume Estimates

**Assumptions**:
- 10,000 users per day
- Average 1.5 verification attempts per user (some fail first attempt)
- 15,000 verification requests per day
- Peak load: 100 concurrent requests (per SC-007)

**Storage Growth**:
- Transaction record size: ~500 bytes
- Daily new records: 10,000 transactions = 5 MB/day
- Annual growth: ~1.8 GB/year (manageable without partitioning)

**Query Load**:
- 15,000 queries/day = ~0.17 queries/second average
- Peak: 100 concurrent = need for connection pooling (25 connections planned)

---

## Summary

**Entities Defined**: 6 domain entities covering request, response, database, and external service
**Database Tables**: 1 table (transactions) with verification tracking fields
**Validation Rules**: Comprehensive input and business validation
**Data Flow**: Clear flow from HTTP request through layers to database and external service
**Performance**: Query patterns designed for <50ms database operations

All data models align with:
- ✅ Clean Architecture (entities in separate layer)
- ✅ Business requirements (20 functional requirements mapped)
- ✅ Performance goals (query patterns within latency budget)
- ✅ Testability (clear entity boundaries for mocking)
