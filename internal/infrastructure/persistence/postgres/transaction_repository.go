package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/angelyuno/angel-challenge/internal/domain/shared"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type TransactionRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{pool: pool}
}

func (r *TransactionRepository) Create(ctx context.Context, tx *transaction.Transaction) error {
	query := `
		INSERT INTO transactions (
			id, merchant_reference, processor_reference, type, status,
			amount_value, amount_currency, country, processor, authorization_date, capture_date,
			expected_settlement_currency, expected_exchange_rate_from, expected_exchange_rate_to,
			expected_exchange_rate, expected_exchange_rate_timestamp,
			expected_settlement_amount_value, expected_settlement_amount_currency,
			reconciliation_state, settlement_id, created_at, updated_at, version
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23)
	`

	var captureDate sql.NullTime
	if tx.CaptureDate != nil {
		captureDate = sql.NullTime{Time: *tx.CaptureDate, Valid: true}
	}

	var exchangeRateFrom, exchangeRateTo sql.NullString
	var exchangeRate sql.NullString
	var exchangeRateTimestamp sql.NullTime
	var expectedAmountValue sql.NullString
	var expectedAmountCurrency sql.NullString

	if tx.ExpectedExchangeRate != nil {
		exchangeRateFrom = sql.NullString{String: tx.ExpectedExchangeRate.FromCurrency, Valid: true}
		exchangeRateTo = sql.NullString{String: tx.ExpectedExchangeRate.ToCurrency, Valid: true}
		exchangeRate = sql.NullString{String: tx.ExpectedExchangeRate.Rate.String(), Valid: true}
		exchangeRateTimestamp = sql.NullTime{Time: tx.ExpectedExchangeRate.Timestamp, Valid: true}
	}

	if tx.ExpectedSettlementAmount != nil {
		expectedAmountValue = sql.NullString{String: tx.ExpectedSettlementAmount.Amount.String(), Valid: true}
		expectedAmountCurrency = sql.NullString{String: tx.ExpectedSettlementAmount.CurrencyCode, Valid: true}
	}

	var settlementID sql.NullString
	if tx.SettlementID != nil {
		settlementID = sql.NullString{String: tx.SettlementID.String(), Valid: true}
	}

	_, err := r.pool.Exec(ctx, query,
		tx.ID, tx.MerchantReference, tx.ProcessorReference, tx.Type, tx.Status,
		tx.Amount.Amount.String(), tx.Amount.CurrencyCode, tx.Country, tx.Processor,
		tx.AuthorizationDate, captureDate,
		tx.ExpectedSettlementCurrency, exchangeRateFrom, exchangeRateTo,
		exchangeRate, exchangeRateTimestamp,
		expectedAmountValue, expectedAmountCurrency,
		tx.ReconciliationState, settlementID, tx.CreatedAt, tx.UpdatedAt, tx.Version,
	)

	return err
}

func (r *TransactionRepository) FindByID(ctx context.Context, id uuid.UUID) (*transaction.Transaction, error) {
	query := `
		SELECT id, merchant_reference, processor_reference, type, status,
			   amount_value, amount_currency, country, processor, authorization_date, capture_date,
			   expected_settlement_currency, expected_exchange_rate_from, expected_exchange_rate_to,
			   expected_exchange_rate, expected_exchange_rate_timestamp,
			   expected_settlement_amount_value, expected_settlement_amount_currency,
			   reconciliation_state, settlement_id, created_at, updated_at, version
		FROM transactions
		WHERE id = $1
	`

	return r.scanTransaction(r.pool.QueryRow(ctx, query, id))
}

func (r *TransactionRepository) FindByMerchantReference(ctx context.Context, merchantRef string) (*transaction.Transaction, error) {
	query := `
		SELECT id, merchant_reference, processor_reference, type, status,
			   amount_value, amount_currency, country, processor, authorization_date, capture_date,
			   expected_settlement_currency, expected_exchange_rate_from, expected_exchange_rate_to,
			   expected_exchange_rate, expected_exchange_rate_timestamp,
			   expected_settlement_amount_value, expected_settlement_amount_currency,
			   reconciliation_state, settlement_id, created_at, updated_at, version
		FROM transactions
		WHERE merchant_reference = $1
	`

	return r.scanTransaction(r.pool.QueryRow(ctx, query, merchantRef))
}

func (r *TransactionRepository) FindByProcessorReference(ctx context.Context, processorRef string) ([]*transaction.Transaction, error) {
	query := `
		SELECT id, merchant_reference, processor_reference, type, status,
			   amount_value, amount_currency, country, processor, authorization_date, capture_date,
			   expected_settlement_currency, expected_exchange_rate_from, expected_exchange_rate_to,
			   expected_exchange_rate, expected_exchange_rate_timestamp,
			   expected_settlement_amount_value, expected_settlement_amount_currency,
			   reconciliation_state, settlement_id, created_at, updated_at, version
		FROM transactions
		WHERE processor_reference = $1
	`

	rows, err := r.pool.Query(ctx, query, processorRef)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanTransactions(rows)
}

func (r *TransactionRepository) Update(ctx context.Context, tx *transaction.Transaction) error {
	query := `
		UPDATE transactions
		SET type = $2, status = $3, amount_value = $4, amount_currency = $5,
			country = $6, processor = $7, capture_date = $8,
			expected_settlement_currency = $9, expected_exchange_rate_from = $10,
			expected_exchange_rate_to = $11, expected_exchange_rate = $12,
			expected_exchange_rate_timestamp = $13, expected_settlement_amount_value = $14,
			expected_settlement_amount_currency = $15, reconciliation_state = $16,
			settlement_id = $17, updated_at = $18, version = $19
		WHERE id = $1 AND version = $20
	`

	var captureDate sql.NullTime
	if tx.CaptureDate != nil {
		captureDate = sql.NullTime{Time: *tx.CaptureDate, Valid: true}
	}

	var exchangeRateFrom, exchangeRateTo sql.NullString
	var exchangeRate sql.NullString
	var exchangeRateTimestamp sql.NullTime
	var expectedAmountValue sql.NullString
	var expectedAmountCurrency sql.NullString

	if tx.ExpectedExchangeRate != nil {
		exchangeRateFrom = sql.NullString{String: tx.ExpectedExchangeRate.FromCurrency, Valid: true}
		exchangeRateTo = sql.NullString{String: tx.ExpectedExchangeRate.ToCurrency, Valid: true}
		exchangeRate = sql.NullString{String: tx.ExpectedExchangeRate.Rate.String(), Valid: true}
		exchangeRateTimestamp = sql.NullTime{Time: tx.ExpectedExchangeRate.Timestamp, Valid: true}
	}

	if tx.ExpectedSettlementAmount != nil {
		expectedAmountValue = sql.NullString{String: tx.ExpectedSettlementAmount.Amount.String(), Valid: true}
		expectedAmountCurrency = sql.NullString{String: tx.ExpectedSettlementAmount.CurrencyCode, Valid: true}
	}

	var settlementID sql.NullString
	if tx.SettlementID != nil {
		settlementID = sql.NullString{String: tx.SettlementID.String(), Valid: true}
	}

	oldVersion := tx.Version
	tx.Version++
	tx.UpdatedAt = time.Now()

	result, err := r.pool.Exec(ctx, query,
		tx.ID, tx.Type, tx.Status, tx.Amount.Amount.String(), tx.Amount.CurrencyCode,
		tx.Country, tx.Processor, captureDate,
		tx.ExpectedSettlementCurrency, exchangeRateFrom, exchangeRateTo,
		exchangeRate, exchangeRateTimestamp, expectedAmountValue, expectedAmountCurrency,
		tx.ReconciliationState, settlementID, tx.UpdatedAt, tx.Version, oldVersion,
	)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("optimistic lock: transaction %s was modified", tx.ID)
	}

	return nil
}

func (r *TransactionRepository) FindUnmatchedTransactions(ctx context.Context, olderThan time.Time, limit int) ([]*transaction.Transaction, error) {
	query := `
		SELECT id, merchant_reference, processor_reference, type, status,
			   amount_value, amount_currency, country, processor, authorization_date, capture_date,
			   expected_settlement_currency, expected_exchange_rate_from, expected_exchange_rate_to,
			   expected_exchange_rate, expected_exchange_rate_timestamp,
			   expected_settlement_amount_value, expected_settlement_amount_currency,
			   reconciliation_state, settlement_id, created_at, updated_at, version
		FROM transactions
		WHERE reconciliation_state = $1 AND authorization_date < $2
		ORDER BY authorization_date ASC
		LIMIT $3
	`

	rows, err := r.pool.Query(ctx, query, transaction.ReconciliationUnmatched, olderThan, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanTransactions(rows)
}

func (r *TransactionRepository) FindByReconciliationState(ctx context.Context, state transaction.ReconciliationState, limit int) ([]*transaction.Transaction, error) {
	query := `
		SELECT id, merchant_reference, processor_reference, type, status,
			   amount_value, amount_currency, country, processor, authorization_date, capture_date,
			   expected_settlement_currency, expected_exchange_rate_from, expected_exchange_rate_to,
			   expected_exchange_rate, expected_exchange_rate_timestamp,
			   expected_settlement_amount_value, expected_settlement_amount_currency,
			   reconciliation_state, settlement_id, created_at, updated_at, version
		FROM transactions
		WHERE reconciliation_state = $1
		ORDER BY authorization_date DESC
		LIMIT $2
	`

	rows, err := r.pool.Query(ctx, query, state, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanTransactions(rows)
}

func (r *TransactionRepository) FindByDateRange(ctx context.Context, from, to time.Time, limit int) ([]*transaction.Transaction, error) {
	query := `
		SELECT id, merchant_reference, processor_reference, type, status,
			   amount_value, amount_currency, country, processor, authorization_date, capture_date,
			   expected_settlement_currency, expected_exchange_rate_from, expected_exchange_rate_to,
			   expected_exchange_rate, expected_exchange_rate_timestamp,
			   expected_settlement_amount_value, expected_settlement_amount_currency,
			   reconciliation_state, settlement_id, created_at, updated_at, version
		FROM transactions
		WHERE authorization_date >= $1 AND authorization_date <= $2
		ORDER BY authorization_date DESC
		LIMIT $3
	`

	rows, err := r.pool.Query(ctx, query, from, to, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanTransactions(rows)
}

func (r *TransactionRepository) FindByProcessor(ctx context.Context, processor string, limit int) ([]*transaction.Transaction, error) {
	query := `
		SELECT id, merchant_reference, processor_reference, type, status,
			   amount_value, amount_currency, country, processor, authorization_date, capture_date,
			   expected_settlement_currency, expected_exchange_rate_from, expected_exchange_rate_to,
			   expected_exchange_rate, expected_exchange_rate_timestamp,
			   expected_settlement_amount_value, expected_settlement_amount_currency,
			   reconciliation_state, settlement_id, created_at, updated_at, version
		FROM transactions
		WHERE processor = $1
		ORDER BY authorization_date DESC
		LIMIT $2
	`

	rows, err := r.pool.Query(ctx, query, processor, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanTransactions(rows)
}

// Helper functions for scanning

type scanner interface {
	Scan(dest ...interface{}) error
}

func (r *TransactionRepository) scanTransaction(row scanner) (*transaction.Transaction, error) {
	var (
		id, merchantRef, processorRef, txType, status, amountValue, amountCurrency, country, processor string
		authDate, createdAt, updatedAt                                                                  time.Time
		captureDate                                                                                     sql.NullTime
		expectedSettlementCurrency                                                                      sql.NullString
		exchangeRateFrom, exchangeRateTo, exchangeRate                                                  sql.NullString
		exchangeRateTimestamp                                                                           sql.NullTime
		expectedAmountValue, expectedAmountCurrency                                                     sql.NullString
		reconciliationState                                                                             string
		settlementID                                                                                    sql.NullString
		version                                                                                         int
	)

	err := row.Scan(
		&id, &merchantRef, &processorRef, &txType, &status,
		&amountValue, &amountCurrency, &country, &processor, &authDate, &captureDate,
		&expectedSettlementCurrency, &exchangeRateFrom, &exchangeRateTo,
		&exchangeRate, &exchangeRateTimestamp,
		&expectedAmountValue, &expectedAmountCurrency,
		&reconciliationState, &settlementID, &createdAt, &updatedAt, &version,
	)

	if err != nil {
		return nil, err
	}

	// Parse amount
	amountDec, err := decimal.NewFromString(amountValue)
	if err != nil {
		return nil, fmt.Errorf("invalid amount: %w", err)
	}

	amount, err := money.NewMoney(amountDec, amountCurrency)
	if err != nil {
		return nil, fmt.Errorf("invalid money: %w", err)
	}

	tx := &transaction.Transaction{
		ID:                  uuid.MustParse(id),
		MerchantReference:   merchantRef,
		ProcessorReference:  processorRef,
		Type:                transaction.Type(txType),
		Status:              transaction.Status(status),
		Amount:              amount,
		Currency:            amountCurrency,
		Country:             shared.Country(country),
		Processor:           processor,
		AuthorizationDate:   authDate,
		ReconciliationState: transaction.ReconciliationState(reconciliationState),
		CreatedAt:           createdAt,
		UpdatedAt:           updatedAt,
		Version:             version,
	}

	if captureDate.Valid {
		tx.CaptureDate = &captureDate.Time
	}

	if expectedSettlementCurrency.Valid {
		tx.ExpectedSettlementCurrency = expectedSettlementCurrency.String
	}

	if exchangeRate.Valid && exchangeRateFrom.Valid && exchangeRateTo.Valid {
		rate, err := decimal.NewFromString(exchangeRate.String)
		if err == nil && exchangeRateTimestamp.Valid {
			er, err := money.NewExchangeRate(exchangeRateFrom.String, exchangeRateTo.String, rate, exchangeRateTimestamp.Time)
			if err == nil {
				tx.ExpectedExchangeRate = &er
			}
		}
	}

	if expectedAmountValue.Valid && expectedAmountCurrency.Valid {
		expectedDec, err := decimal.NewFromString(expectedAmountValue.String)
		if err == nil {
			expectedMoney, err := money.NewMoney(expectedDec, expectedAmountCurrency.String)
			if err == nil {
				tx.ExpectedSettlementAmount = &expectedMoney
			}
		}
	}

	if settlementID.Valid {
		sid := uuid.MustParse(settlementID.String)
		tx.SettlementID = &sid
	}

	return tx, nil
}

type rowScanner interface {
	Next() bool
	Scan(dest ...interface{}) error
	Err() error
}

func (r *TransactionRepository) scanTransactions(rows rowScanner) ([]*transaction.Transaction, error) {
	var transactions []*transaction.Transaction

	for rows.Next() {
		var (
			id, merchantRef, processorRef, txType, status, amountValue, amountCurrency, country, processor string
			authDate, createdAt, updatedAt                                                                  time.Time
			captureDate                                                                                     sql.NullTime
			expectedSettlementCurrency                                                                      sql.NullString
			exchangeRateFrom, exchangeRateTo, exchangeRate                                                  sql.NullString
			exchangeRateTimestamp                                                                           sql.NullTime
			expectedAmountValue, expectedAmountCurrency                                                     sql.NullString
			reconciliationState                                                                             string
			settlementID                                                                                    sql.NullString
			version                                                                                         int
		)

		err := rows.Scan(
			&id, &merchantRef, &processorRef, &txType, &status,
			&amountValue, &amountCurrency, &country, &processor, &authDate, &captureDate,
			&expectedSettlementCurrency, &exchangeRateFrom, &exchangeRateTo,
			&exchangeRate, &exchangeRateTimestamp,
			&expectedAmountValue, &expectedAmountCurrency,
			&reconciliationState, &settlementID, &createdAt, &updatedAt, &version,
		)

		if err != nil {
			return nil, err
		}

		// Parse amount
		amountDec, err := decimal.NewFromString(amountValue)
		if err != nil {
			return nil, fmt.Errorf("invalid amount: %w", err)
		}

		amount, err := money.NewMoney(amountDec, amountCurrency)
		if err != nil {
			return nil, fmt.Errorf("invalid money: %w", err)
		}

		tx := &transaction.Transaction{
			ID:                  uuid.MustParse(id),
			MerchantReference:   merchantRef,
			ProcessorReference:  processorRef,
			Type:                transaction.Type(txType),
			Status:              transaction.Status(status),
			Amount:              amount,
			Currency:            amountCurrency,
			Country:             shared.Country(country),
			Processor:           processor,
			AuthorizationDate:   authDate,
			ReconciliationState: transaction.ReconciliationState(reconciliationState),
			CreatedAt:           createdAt,
			UpdatedAt:           updatedAt,
			Version:             version,
		}

		if captureDate.Valid {
			tx.CaptureDate = &captureDate.Time
		}

		if expectedSettlementCurrency.Valid {
			tx.ExpectedSettlementCurrency = expectedSettlementCurrency.String
		}

		if exchangeRate.Valid && exchangeRateFrom.Valid && exchangeRateTo.Valid {
			rate, err := decimal.NewFromString(exchangeRate.String)
			if err == nil && exchangeRateTimestamp.Valid {
				er, err := money.NewExchangeRate(exchangeRateFrom.String, exchangeRateTo.String, rate, exchangeRateTimestamp.Time)
				if err == nil {
					tx.ExpectedExchangeRate = &er
				}
			}
		}

		if expectedAmountValue.Valid && expectedAmountCurrency.Valid {
			expectedDec, err := decimal.NewFromString(expectedAmountValue.String)
			if err == nil {
				expectedMoney, err := money.NewMoney(expectedDec, expectedAmountCurrency.String)
				if err == nil {
					tx.ExpectedSettlementAmount = &expectedMoney
				}
			}
		}

		if settlementID.Valid {
			sid := uuid.MustParse(settlementID.String)
			tx.SettlementID = &sid
		}

		transactions = append(transactions, tx)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return transactions, nil
}

// Ensure TransactionRepository implements the interface
var _ transaction.Repository = (*TransactionRepository)(nil)
