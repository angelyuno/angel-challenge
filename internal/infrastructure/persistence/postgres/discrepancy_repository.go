package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/angelyuno/angel-challenge/internal/domain/discrepancy"
	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type DiscrepancyRepository struct {
	pool *pgxpool.Pool
}

func NewDiscrepancyRepository(pool *pgxpool.Pool) *DiscrepancyRepository {
	return &DiscrepancyRepository{pool: pool}
}

func (r *DiscrepancyRepository) Create(ctx context.Context, d *discrepancy.Discrepancy) error {
	evidenceJSON, err := json.Marshal(d.Evidence)
	if err != nil {
		return fmt.Errorf("failed to marshal evidence: %w", err)
	}

	var resolutionJSON []byte
	if d.Resolution != nil {
		resolutionJSON, err = json.Marshal(d.Resolution)
		if err != nil {
			return fmt.Errorf("failed to marshal resolution: %w", err)
		}
	}

	query := `
		INSERT INTO discrepancies (
			id, type, root_cause, severity, status,
			transaction_id, settlement_id,
			expected_amount_value, expected_amount_currency,
			actual_amount_value, actual_amount_currency,
			difference_value, difference_currency,
			difference_percent, description, evidence, resolution,
			detected_at, created_at, updated_at, version
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21
		)
	`

	var expectedValue, expectedCurrency, actualValue, actualCurrency, diffValue, diffCurrency interface{}
	if d.ExpectedAmount != nil {
		expectedValue = d.ExpectedAmount.Amount
		expectedCurrency = d.ExpectedAmount.CurrencyCode
	}
	if d.ActualAmount != nil {
		actualValue = d.ActualAmount.Amount
		actualCurrency = d.ActualAmount.CurrencyCode
	}
	if d.Difference != nil {
		diffValue = d.Difference.Amount
		diffCurrency = d.Difference.CurrencyCode
	}

	_, err = r.pool.Exec(ctx, query,
		d.ID, d.Type, d.RootCause, d.Severity, d.Status,
		d.TransactionID, d.SettlementID,
		expectedValue, expectedCurrency,
		actualValue, actualCurrency,
		diffValue, diffCurrency,
		d.DifferencePercent,
		d.Description, evidenceJSON, resolutionJSON,
		d.DetectedAt, d.CreatedAt, d.UpdatedAt, d.Version,
	)
	if err != nil {
		return fmt.Errorf("failed to insert discrepancy: %w", err)
	}

	return nil
}

func (r *DiscrepancyRepository) FindByID(ctx context.Context, id uuid.UUID) (*discrepancy.Discrepancy, error) {
	query := `
		SELECT id, type, root_cause, severity, status,
			transaction_id, settlement_id,
			expected_amount_value, expected_amount_currency,
			actual_amount_value, actual_amount_currency,
			difference_value, difference_currency,
			difference_percent, description, evidence, resolution,
			detected_at, created_at, updated_at, version
		FROM discrepancies
		WHERE id = $1
	`

	var d discrepancy.Discrepancy
	var evidenceJSON, resolutionJSON []byte
	var expectedValue, actualValue, diffValue *decimal.Decimal
	var expectedCurrency, actualCurrency, diffCurrency *string

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&d.ID, &d.Type, &d.RootCause, &d.Severity, &d.Status,
		&d.TransactionID, &d.SettlementID,
		&expectedValue, &expectedCurrency,
		&actualValue, &actualCurrency,
		&diffValue, &diffCurrency,
		&d.DifferencePercent, &d.Description, &evidenceJSON, &resolutionJSON,
		&d.DetectedAt, &d.CreatedAt, &d.UpdatedAt, &d.Version,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find discrepancy: %w", err)
	}

	// Reconstruct money objects
	if expectedValue != nil && expectedCurrency != nil {
		m, err := money.NewMoney(*expectedValue, *expectedCurrency)
		if err != nil {
			return nil, err
		}
		d.ExpectedAmount = &m
	}
	if actualValue != nil && actualCurrency != nil {
		m, err := money.NewMoney(*actualValue, *actualCurrency)
		if err != nil {
			return nil, err
		}
		d.ActualAmount = &m
	}
	if diffValue != nil && diffCurrency != nil {
		m, err := money.NewMoney(*diffValue, *diffCurrency)
		if err != nil {
			return nil, err
		}
		d.Difference = &m
	}

	// Unmarshal evidence
	if err := json.Unmarshal(evidenceJSON, &d.Evidence); err != nil {
		return nil, fmt.Errorf("failed to unmarshal evidence: %w", err)
	}

	// Unmarshal resolution
	if resolutionJSON != nil {
		var res discrepancy.Resolution
		if err := json.Unmarshal(resolutionJSON, &res); err != nil {
			return nil, fmt.Errorf("failed to unmarshal resolution: %w", err)
		}
		d.Resolution = &res
	}

	return &d, nil
}

func (r *DiscrepancyRepository) FindByStatus(ctx context.Context, status discrepancy.Status, limit int) ([]*discrepancy.Discrepancy, error) {
	query := `
		SELECT id, type, root_cause, severity, status,
			transaction_id, settlement_id,
			expected_amount_value, expected_amount_currency,
			actual_amount_value, actual_amount_currency,
			difference_value, difference_currency,
			difference_percent, description, evidence, resolution,
			detected_at, created_at, updated_at, version
		FROM discrepancies
		WHERE status = $1
		ORDER BY severity DESC, detected_at DESC
		LIMIT $2
	`

	rows, err := r.pool.Query(ctx, query, status, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query discrepancies: %w", err)
	}
	defer rows.Close()

	return r.scanDiscrepancies(rows)
}

func (r *DiscrepancyRepository) FindBySeverity(ctx context.Context, severity discrepancy.Severity, limit int) ([]*discrepancy.Discrepancy, error) {
	query := `
		SELECT id, type, root_cause, severity, status,
			transaction_id, settlement_id,
			expected_amount_value, expected_amount_currency,
			actual_amount_value, actual_amount_currency,
			difference_value, difference_currency,
			difference_percent, description, evidence, resolution,
			detected_at, created_at, updated_at, version
		FROM discrepancies
		WHERE severity = $1
		ORDER BY detected_at DESC
		LIMIT $2
	`

	rows, err := r.pool.Query(ctx, query, severity, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query discrepancies: %w", err)
	}
	defer rows.Close()

	return r.scanDiscrepancies(rows)
}

func (r *DiscrepancyRepository) FindByTransactionID(ctx context.Context, transactionID uuid.UUID) ([]*discrepancy.Discrepancy, error) {
	query := `
		SELECT id, type, root_cause, severity, status,
			transaction_id, settlement_id,
			expected_amount_value, expected_amount_currency,
			actual_amount_value, actual_amount_currency,
			difference_value, difference_currency,
			difference_percent, description, evidence, resolution,
			detected_at, created_at, updated_at, version
		FROM discrepancies
		WHERE transaction_id = $1
		ORDER BY detected_at DESC
	`

	rows, err := r.pool.Query(ctx, query, transactionID)
	if err != nil {
		return nil, fmt.Errorf("failed to query discrepancies: %w", err)
	}
	defer rows.Close()

	return r.scanDiscrepancies(rows)
}

func (r *DiscrepancyRepository) Update(ctx context.Context, d *discrepancy.Discrepancy) error {
	evidenceJSON, err := json.Marshal(d.Evidence)
	if err != nil {
		return fmt.Errorf("failed to marshal evidence: %w", err)
	}

	var resolutionJSON []byte
	if d.Resolution != nil {
		resolutionJSON, err = json.Marshal(d.Resolution)
		if err != nil {
			return fmt.Errorf("failed to marshal resolution: %w", err)
		}
	}

	query := `
		UPDATE discrepancies
		SET type = $2, root_cause = $3, severity = $4, status = $5,
			description = $6, evidence = $7, resolution = $8,
			updated_at = $9, version = $10
		WHERE id = $1 AND version = $11
	`

	d.UpdatedAt = time.Now()
	newVersion := d.Version + 1

	result, err := r.pool.Exec(ctx, query,
		d.ID, d.Type, d.RootCause, d.Severity, d.Status,
		d.Description, evidenceJSON, resolutionJSON,
		d.UpdatedAt, newVersion, d.Version,
	)
	if err != nil {
		return fmt.Errorf("failed to update discrepancy: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.New("discrepancy not found or version mismatch")
	}

	d.Version = newVersion
	return nil
}

func (r *DiscrepancyRepository) scanDiscrepancies(rows pgx.Rows) ([]*discrepancy.Discrepancy, error) {
	var discrepancies []*discrepancy.Discrepancy

	for rows.Next() {
		var d discrepancy.Discrepancy
		var evidenceJSON, resolutionJSON []byte
		var expectedValue, actualValue, diffValue *decimal.Decimal
		var expectedCurrency, actualCurrency, diffCurrency *string

		err := rows.Scan(
			&d.ID, &d.Type, &d.RootCause, &d.Severity, &d.Status,
			&d.TransactionID, &d.SettlementID,
			&expectedValue, &expectedCurrency,
			&actualValue, &actualCurrency,
			&diffValue, &diffCurrency,
			&d.DifferencePercent, &d.Description, &evidenceJSON, &resolutionJSON,
			&d.DetectedAt, &d.CreatedAt, &d.UpdatedAt, &d.Version,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan discrepancy: %w", err)
		}

		// Reconstruct money objects
		if expectedValue != nil && expectedCurrency != nil {
			m, err := money.NewMoney(*expectedValue, *expectedCurrency)
			if err != nil {
				return nil, err
			}
			d.ExpectedAmount = &m
		}
		if actualValue != nil && actualCurrency != nil {
			m, err := money.NewMoney(*actualValue, *actualCurrency)
			if err != nil {
				return nil, err
			}
			d.ActualAmount = &m
		}
		if diffValue != nil && diffCurrency != nil {
			m, err := money.NewMoney(*diffValue, *diffCurrency)
			if err != nil {
				return nil, err
			}
			d.Difference = &m
		}

		if err := json.Unmarshal(evidenceJSON, &d.Evidence); err != nil {
			return nil, fmt.Errorf("failed to unmarshal evidence: %w", err)
		}

		if resolutionJSON != nil {
			var res discrepancy.Resolution
			if err := json.Unmarshal(resolutionJSON, &res); err != nil {
				return nil, fmt.Errorf("failed to unmarshal resolution: %w", err)
			}
			d.Resolution = &res
		}

		discrepancies = append(discrepancies, &d)
	}

	return discrepancies, rows.Err()
}
