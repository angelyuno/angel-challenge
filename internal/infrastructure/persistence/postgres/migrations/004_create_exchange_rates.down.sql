DROP VIEW IF EXISTS latest_exchange_rates;
DROP INDEX IF EXISTS idx_exchange_rates_created_at;
DROP INDEX IF EXISTS idx_exchange_rates_timestamp;
DROP INDEX IF EXISTS idx_exchange_rates_from_to;
DROP TABLE IF EXISTS exchange_rates;
