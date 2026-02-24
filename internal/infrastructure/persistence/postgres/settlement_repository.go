package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/angelyuno/angel-challenge/internal/domain/settlement"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type SettlementRepository struct {
	pool *pgxpool.Pool
}

func NewSettlementRepository(pool *pgxpool.Pool) *SettlementRepository {
	return &SettlementRepository{pool: pool}
}

func (r *SettlementRepository) Create(ctx context.Context, s *settlement.Settlement) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO settlements (
			id, processor_reference, processor, currency,
			gross_amount, net_amount, settlement_date,
			match_status, created_at, updated_at, version
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err = tx.Exec(ctx, query,
		s.ID,
		s.ProcessorReference,
		s.Processor,
		s.Currency,
		s.GrossAmount.Amount,
		s.NetAmount.Amount,
		s.SettlementDate,
		s.MatchStatus,
		s.CreatedAt,
		s.UpdatedAt,
		s.Version,
	)
	if err != nil {
		return fmt.Errorf("failed to insert settlement: %w", err)
	}

	// Insert fees
	if len(s.Fees) > 0 {
		feeQuery := `
			INSERT INTO settlement_fees (settlement_id, fee_type, amount_value, amount_currency)
			VALUES ($1, $2, $3, $4)
		`
		for _, fee := range s.Fees {
			_, err = tx.Exec(ctx, feeQuery,
				s.ID,
				fee.Type,
				fee.Amount.Amount,
				fee.Amount.CurrencyCode,
			)
			if err != nil {
				return fmt.Errorf("failed to insert fee: %w", err)
			}
		}
	}

	return tx.Commit(ctx)
}

func (r *SettlementRepository) FindByID(ctx context.Context, id uuid.UUID) (*settlement.Settlement, error) {
	query := `
		SELECT id, processor_reference, processor, currency,
			gross_amount, net_amount, settlement_date, match_status,
			created_at, updated_at, version
		FROM settlements
		WHERE id = $1
	`

	var s settlement.Settlement
	var grossAmount, netAmount decimal.Decimal

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&s.ID,
		&s.ProcessorReference,
		&s.Processor,
		&s.Currency,
		&grossAmount,
		&netAmount,
		&s.SettlementDate,
		&s.MatchStatus,
		&s.CreatedAt,
		&s.UpdatedAt,
		&s.Version,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find settlement: %w", err)
	}

	// Reconstruct money
	s.GrossAmount, err = money.NewMoney(grossAmount, s.Currency)
	if err != nil {
		return nil, err
	}
	s.NetAmount, err = money.NewMoney(netAmount, s.Currency)
	if err != nil {
		return nil, err
	}

	// Load fees
	s.Fees, err = r.loadFees(ctx, id, s.Currency)
	if err != nil {
		return nil, err
	}

	return &s, nil
}

func (r *SettlementRepository) FindByProcessorReference(ctx context.Context, processorRef string) ([]*settlement.Settlement, error) {
	query := `
		SELECT id, processor_reference, processor, currency,
			gross_amount, net_amount, settlement_date, match_status,
			created_at, updated_at, version
		FROM settlements
		WHERE processor_reference = $1
		ORDER BY settlement_date DESC
	`

	rows, err := r.pool.Query(ctx, query, processorRef)
	if err != nil {
		return nil, fmt.Errorf("failed to query settlements: %w", err)
	}
	defer rows.Close()

	return r.scanSettlements(ctx, rows)
}

func (r *SettlementRepository) FindUnmatched(ctx context.Context, limit int) ([]*settlement.Settlement, error) {
	return r.FindUnmatchedSettlements(ctx, limit)
}

func (r *SettlementRepository) FindUnmatchedSettlements(ctx context.Context, limit int) ([]*settlement.Settlement, error) {
	query := `
		SELECT id, processor_reference, processor, currency,
			gross_amount, net_amount, settlement_date, match_status,
			created_at, updated_at, version
		FROM settlements
		WHERE match_status = 'UNMATCHED'
		ORDER BY settlement_date DESC
		LIMIT $1
	`

	rows, err := r.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query unmatched settlements: %w", err)
	}
	defer rows.Close()

	return r.scanSettlements(ctx, rows)
}

func (r *SettlementRepository) FindByMatchStatus(ctx context.Context, status settlement.MatchStatus, limit int) ([]*settlement.Settlement, error) {
	query := `
		SELECT id, processor_reference, processor, currency,
			gross_amount, net_amount, settlement_date, match_status,
			created_at, updated_at, version
		FROM settlements
		WHERE match_status = $1
		ORDER BY settlement_date DESC
		LIMIT $2
	`

	rows, err := r.pool.Query(ctx, query, status, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query settlements: %w", err)
	}
	defer rows.Close()

	return r.scanSettlements(ctx, rows)
}

func (r *SettlementRepository) FindByDateRange(ctx context.Context, from, to time.Time, limit int) ([]*settlement.Settlement, error) {
	query := `
		SELECT id, processor_reference, processor, currency,
			gross_amount, net_amount, settlement_date, match_status,
			created_at, updated_at, version
		FROM settlements
		WHERE settlement_date >= $1 AND settlement_date <= $2
		ORDER BY settlement_date DESC
		LIMIT $3
	`

	rows, err := r.pool.Query(ctx, query, from, to, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query settlements: %w", err)
	}
	defer rows.Close()

	return r.scanSettlements(ctx, rows)
}

func (r *SettlementRepository) FindByProcessor(ctx context.Context, processor string, limit int) ([]*settlement.Settlement, error) {
	query := `
		SELECT id, processor_reference, processor, currency,
			gross_amount, net_amount, settlement_date, match_status,
			created_at, updated_at, version
		FROM settlements
		WHERE processor = $1
		ORDER BY settlement_date DESC
		LIMIT $2
	`

	rows, err := r.pool.Query(ctx, query, processor, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query settlements: %w", err)
	}
	defer rows.Close()

	return r.scanSettlements(ctx, rows)
}

func (r *SettlementRepository) FindByBatchID(ctx context.Context, batchID string) ([]*settlement.Settlement, error) {
	// TODO: Add batch_id column to settlements table
	// For now, return empty slice
	return []*settlement.Settlement{}, nil
}

func (r *SettlementRepository) Update(ctx context.Context, s *settlement.Settlement) error {
	query := `
		UPDATE settlements
		SET processor_reference = $2, processor = $3, currency = $4,
			gross_amount = $5, net_amount = $6, settlement_date = $7,
			match_status = $8, updated_at = $9, version = $10
		WHERE id = $1 AND version = $11
	`

	s.UpdatedAt = time.Now()
	newVersion := s.Version + 1

	result, err := r.pool.Exec(ctx, query,
		s.ID,
		s.ProcessorReference,
		s.Processor,
		s.Currency,
		s.GrossAmount.Amount,
		s.NetAmount.Amount,
		s.SettlementDate,
		s.MatchStatus,
		s.UpdatedAt,
		newVersion,
		s.Version,
	)
	if err != nil {
		return fmt.Errorf("failed to update settlement: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.New("settlement not found or version mismatch (optimistic locking conflict)")
	}

	s.Version = newVersion
	return nil
}

func (r *SettlementRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Delete fees first
	_, err = tx.Exec(ctx, "DELETE FROM settlement_fees WHERE settlement_id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete fees: %w", err)
	}

	// Delete settlement
	result, err := tx.Exec(ctx, "DELETE FROM settlements WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete settlement: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.New("settlement not found")
	}

	return tx.Commit(ctx)
}

func (r *SettlementRepository) loadFees(ctx context.Context, settlementID uuid.UUID, currency string) ([]settlement.Fee, error) {
	query := `
		SELECT fee_type, amount_value
		FROM settlement_fees
		WHERE settlement_id = $1
	`

	rows, err := r.pool.Query(ctx, query, settlementID)
	if err != nil {
		return nil, fmt.Errorf("failed to query fees: %w", err)
	}
	defer rows.Close()

	var fees []settlement.Fee
	for rows.Next() {
		var feeType settlement.FeeType
		var amount decimal.Decimal

		if err := rows.Scan(&feeType, &amount); err != nil {
			return nil, fmt.Errorf("failed to scan fee: %w", err)
		}

		feeMoney, err := money.NewMoney(amount, currency)
		if err != nil {
			return nil, err
		}

		fees = append(fees, settlement.Fee{
			Type:   feeType,
			Amount: feeMoney,
		})
	}

	return fees, rows.Err()
}

func (r *SettlementRepository) scanSettlements(ctx context.Context, rows pgx.Rows) ([]*settlement.Settlement, error) {
	var settlements []*settlement.Settlement

	for rows.Next() {
		var s settlement.Settlement
		var grossAmount, netAmount decimal.Decimal

		err := rows.Scan(
			&s.ID,
			&s.ProcessorReference,
			&s.Processor,
			&s.Currency,
			&grossAmount,
			&netAmount,
			&s.SettlementDate,
			&s.MatchStatus,
			&s.CreatedAt,
			&s.UpdatedAt,
			&s.Version,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan settlement: %w", err)
		}

		s.GrossAmount, err = money.NewMoney(grossAmount, s.Currency)
		if err != nil {
			return nil, err
		}
		s.NetAmount, err = money.NewMoney(netAmount, s.Currency)
		if err != nil {
			return nil, err
		}

		s.Fees, err = r.loadFees(ctx, s.ID, s.Currency)
		if err != nil {
			return nil, err
		}

		settlements = append(settlements, &s)
	}

	return settlements, rows.Err()
}
