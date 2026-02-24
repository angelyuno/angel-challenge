package transaction

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Repository defines the interface for transaction persistence
type Repository interface {
	// Create stores a new transaction
	Create(ctx context.Context, tx *Transaction) error

	// FindByID retrieves a transaction by its ID
	FindByID(ctx context.Context, id uuid.UUID) (*Transaction, error)

	// FindByMerchantReference retrieves a transaction by merchant reference
	FindByMerchantReference(ctx context.Context, merchantRef string) (*Transaction, error)

	// FindByProcessorReference retrieves transactions by processor reference
	FindByProcessorReference(ctx context.Context, processorRef string) ([]*Transaction, error)

	// Update updates an existing transaction
	Update(ctx context.Context, tx *Transaction) error

	// FindUnmatchedTransactions retrieves transactions without settlements
	FindUnmatchedTransactions(ctx context.Context, olderThan time.Time, limit int) ([]*Transaction, error)

	// FindByReconciliationState retrieves transactions by reconciliation state
	FindByReconciliationState(ctx context.Context, state ReconciliationState, limit int) ([]*Transaction, error)

	// FindByDateRange retrieves transactions within a date range
	FindByDateRange(ctx context.Context, from, to time.Time, limit int) ([]*Transaction, error)

	// FindByProcessor retrieves transactions by processor
	FindByProcessor(ctx context.Context, processor string, limit int) ([]*Transaction, error)
}
