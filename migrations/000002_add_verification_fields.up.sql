ALTER TABLE transactions
    ADD COLUMN verification_attempts INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN max_verification_attempts INTEGER NOT NULL DEFAULT 3,
    ADD CONSTRAINT check_attempt_limit 
        CHECK (verification_attempts <= max_verification_attempts);
