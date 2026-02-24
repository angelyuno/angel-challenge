-- Settlements table
CREATE TABLE IF NOT EXISTS settlements (
    id UUID PRIMARY KEY,
    processor_reference VARCHAR(255) NOT NULL,
    processor VARCHAR(100) NOT NULL,

    -- Settlement details
    gross_amount_value DECIMAL(20, 4) NOT NULL,
    gross_amount_currency VARCHAR(3) NOT NULL,
    net_amount_value DECIMAL(20, 4) NOT NULL,
    net_amount_currency VARCHAR(3) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    settlement_date TIMESTAMP NOT NULL,

    -- Matching
    match_status VARCHAR(50) NOT NULL DEFAULT 'UNMATCHED',
    transaction_id UUID,
    match_score DECIMAL(5, 4), -- 0.0000 to 1.0000

    -- Metadata
    batch_id VARCHAR(255),
    processor_data JSONB,

    -- Audit fields
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 1,

    -- Constraints
    CONSTRAINT fk_transaction FOREIGN KEY (transaction_id) REFERENCES transactions(id) ON DELETE SET NULL
);

CREATE INDEX idx_settlements_processor_reference ON settlements(processor_reference);
CREATE INDEX idx_settlements_match_status ON settlements(match_status);
CREATE INDEX idx_settlements_settlement_date ON settlements(settlement_date);
CREATE INDEX idx_settlements_transaction_id ON settlements(transaction_id);
CREATE INDEX idx_settlements_processor ON settlements(processor);
CREATE INDEX idx_settlements_batch_id ON settlements(batch_id);

-- Settlement fees table
CREATE TABLE IF NOT EXISTS settlement_fees (
    id UUID PRIMARY KEY,
    settlement_id UUID NOT NULL,
    fee_type VARCHAR(50) NOT NULL,
    amount_value DECIMAL(20, 4) NOT NULL,
    amount_currency VARCHAR(3) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_settlement_fees FOREIGN KEY (settlement_id) REFERENCES settlements(id) ON DELETE CASCADE
);

CREATE INDEX idx_settlement_fees_settlement_id ON settlement_fees(settlement_id);
CREATE INDEX idx_settlement_fees_fee_type ON settlement_fees(fee_type);
