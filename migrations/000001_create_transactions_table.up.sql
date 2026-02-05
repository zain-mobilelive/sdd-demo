CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- User journey tracking
    user_journey_status VARCHAR(50) NOT NULL DEFAULT 'INITIATED',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Additional fields for broader authentication system
    user_id UUID,
    session_id VARCHAR(255),
    device_info JSONB,
    
    -- Status value constraint
    CONSTRAINT check_status_values
        CHECK (user_journey_status IN (
            'INITIATED',
            'OTP_SENT',
            'OTP_VERIFY_SUCCESS',
            'OTP_VERIFY_FAIL',
            'COMPLETED'
        ))
);

-- Indexes for performance
CREATE INDEX idx_transactions_user_id ON transactions(user_id);
CREATE INDEX idx_transactions_status ON transactions(user_journey_status);
CREATE INDEX idx_transactions_created_at ON transactions(created_at DESC);

-- Auto-update updated_at timestamp trigger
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
