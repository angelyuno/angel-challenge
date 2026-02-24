DROP INDEX IF EXISTS idx_settlement_fees_fee_type;
DROP INDEX IF EXISTS idx_settlement_fees_settlement_id;
DROP TABLE IF EXISTS settlement_fees;

DROP INDEX IF EXISTS idx_settlements_batch_id;
DROP INDEX IF EXISTS idx_settlements_processor;
DROP INDEX IF EXISTS idx_settlements_transaction_id;
DROP INDEX IF EXISTS idx_settlements_settlement_date;
DROP INDEX IF EXISTS idx_settlements_match_status;
DROP INDEX IF EXISTS idx_settlements_processor_reference;
DROP TABLE IF EXISTS settlements;
