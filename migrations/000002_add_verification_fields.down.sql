ALTER TABLE transactions
    DROP CONSTRAINT IF EXISTS check_attempt_limit,
    DROP COLUMN IF EXISTS max_verification_attempts,
    DROP COLUMN IF EXISTS verification_attempts;
