-- Exchange rates cache table
CREATE TABLE IF NOT EXISTS exchange_rates (
    id UUID PRIMARY KEY,
    from_currency VARCHAR(3) NOT NULL,
    to_currency VARCHAR(3) NOT NULL,
    rate DECIMAL(20, 6) NOT NULL,
    timestamp TIMESTAMP NOT NULL,
    source VARCHAR(100), -- API source (e.g., 'exchangerate-api', 'manual')

    -- Audit fields
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    -- Unique constraint: one rate per currency pair per timestamp
    CONSTRAINT uq_exchange_rates_pair_timestamp UNIQUE (from_currency, to_currency, timestamp)
);

CREATE INDEX idx_exchange_rates_from_to ON exchange_rates(from_currency, to_currency);
CREATE INDEX idx_exchange_rates_timestamp ON exchange_rates(timestamp);
CREATE INDEX idx_exchange_rates_created_at ON exchange_rates(created_at);

-- Create a view for latest exchange rates
CREATE OR REPLACE VIEW latest_exchange_rates AS
SELECT DISTINCT ON (from_currency, to_currency)
    id,
    from_currency,
    to_currency,
    rate,
    timestamp,
    source,
    created_at
FROM exchange_rates
ORDER BY from_currency, to_currency, timestamp DESC;
