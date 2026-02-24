-- Fix circular dependency: settlements table must exist before transactions references it
-- Drop the existing transactions table
DROP TABLE IF EXISTS transactions CASCADE;

-- Recreate transactions without the settlement foreign key
CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY,
    merchant_reference VARCHAR(255) NOT NULL UNIQUE,
    processor_reference VARCHAR(255) NOT NULL,

    -- Transaction details
    type VARCHAR(50) NOT NULL,
    status VARCHAR(50) NOT NULL,
    amount_value DECIMAL(20, 4) NOT NULL,
    amount_currency VARCHAR(3) NOT NULL,
    country VARCHAR(2) NOT NULL,
    processor VARCHAR(100) NOT NULL,
    authorization_date TIMESTAMP NOT NULL,
    capture_date TIMESTAMP,

    -- Expected settlement details
    expected_settlement_currency VARCHAR(3),
    expected_exchange_rate_from VARCHAR(3),
    expected_exchange_rate_to VARCHAR(3),
    expected_exchange_rate DECIMAL(20, 6),
    expected_exchange_rate_timestamp TIMESTAMP,
    expected_settlement_amount_value DECIMAL(20, 4),
    expected_settlement_amount_currency VARCHAR(3),

    -- Reconciliation
    reconciliation_state VARCHAR(50) NOT NULL DEFAULT 'UNMATCHED',
    settlement_id UUID,

    -- Audit fields
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 1
);

CREATE INDEX idx_transactions_processor_reference ON transactions(processor_reference);
CREATE INDEX idx_transactions_status ON transactions(status);
CREATE INDEX idx_transactions_reconciliation_state ON transactions(reconciliation_state);
CREATE INDEX idx_transactions_authorization_date ON transactions(authorization_date);
CREATE INDEX idx_transactions_settlement_id ON transactions(settlement_id);
CREATE INDEX idx_transactions_processor ON transactions(processor);
