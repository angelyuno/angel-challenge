-- Discrepancies table
CREATE TABLE IF NOT EXISTS discrepancies (
    id UUID PRIMARY KEY,

    -- Classification
    type VARCHAR(50) NOT NULL,
    root_cause VARCHAR(50) NOT NULL,
    severity VARCHAR(50) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'OPEN',

    -- References
    transaction_id UUID,
    settlement_id UUID,

    -- Discrepancy details
    expected_amount_value DECIMAL(20, 4),
    expected_amount_currency VARCHAR(3),
    actual_amount_value DECIMAL(20, 4),
    actual_amount_currency VARCHAR(3),
    difference_value DECIMAL(20, 4),
    difference_currency VARCHAR(3),
    difference_percent DECIMAL(8, 2),

    -- Additional context
    description TEXT,
    evidence JSONB,

    -- Resolution
    resolved_at TIMESTAMP,
    resolved_by VARCHAR(255),
    resolution_notes TEXT,
    resolution_action_taken TEXT,

    -- Audit fields
    detected_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 1,

    -- Constraints
    CONSTRAINT fk_discrepancy_transaction FOREIGN KEY (transaction_id) REFERENCES transactions(id) ON DELETE CASCADE,
    CONSTRAINT fk_discrepancy_settlement FOREIGN KEY (settlement_id) REFERENCES settlements(id) ON DELETE CASCADE
);

CREATE INDEX idx_discrepancies_type ON discrepancies(type);
CREATE INDEX idx_discrepancies_severity ON discrepancies(severity);
CREATE INDEX idx_discrepancies_status ON discrepancies(status);
CREATE INDEX idx_discrepancies_transaction_id ON discrepancies(transaction_id);
CREATE INDEX idx_discrepancies_settlement_id ON discrepancies(settlement_id);
CREATE INDEX idx_discrepancies_detected_at ON discrepancies(detected_at);
