package discrepancy

import (
	"context"

	"github.com/google/uuid"
)

// Repository defines the interface for discrepancy persistence
type Repository interface {
	// Create stores a new discrepancy
	Create(ctx context.Context, discrepancy *Discrepancy) error

	// FindByID retrieves a discrepancy by its ID
	FindByID(ctx context.Context, id uuid.UUID) (*Discrepancy, error)

	// Update updates an existing discrepancy
	Update(ctx context.Context, discrepancy *Discrepancy) error

	// FindByTransactionID retrieves discrepancies for a transaction
	FindByTransactionID(ctx context.Context, transactionID uuid.UUID) ([]*Discrepancy, error)

	// FindBySettlementID retrieves discrepancies for a settlement
	FindBySettlementID(ctx context.Context, settlementID uuid.UUID) ([]*Discrepancy, error)

	// FindByType retrieves discrepancies by type
	FindByType(ctx context.Context, discType DiscrepancyType, limit int) ([]*Discrepancy, error)

	// FindBySeverity retrieves discrepancies by severity
	FindBySeverity(ctx context.Context, severity Severity, limit int) ([]*Discrepancy, error)

	// FindByStatus retrieves discrepancies by status
	FindByStatus(ctx context.Context, status Status, limit int) ([]*Discrepancy, error)

	// FindOpenDiscrepancies retrieves all open discrepancies
	FindOpenDiscrepancies(ctx context.Context, limit int) ([]*Discrepancy, error)

	// FindCriticalDiscrepancies retrieves critical severity discrepancies
	FindCriticalDiscrepancies(ctx context.Context, limit int) ([]*Discrepancy, error)
}
