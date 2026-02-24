package settlement

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Repository defines the interface for settlement persistence
type Repository interface {
	// Create stores a new settlement
	Create(ctx context.Context, settlement *Settlement) error

	// FindByID retrieves a settlement by its ID
	FindByID(ctx context.Context, id uuid.UUID) (*Settlement, error)

	// FindByProcessorReference retrieves settlements by processor reference
	FindByProcessorReference(ctx context.Context, processorRef string) ([]*Settlement, error)

	// Update updates an existing settlement
	Update(ctx context.Context, settlement *Settlement) error

	// FindUnmatchedSettlements retrieves settlements without transaction matches
	FindUnmatchedSettlements(ctx context.Context, limit int) ([]*Settlement, error)

	// FindByMatchStatus retrieves settlements by match status
	FindByMatchStatus(ctx context.Context, status MatchStatus, limit int) ([]*Settlement, error)

	// FindByDateRange retrieves settlements within a date range
	FindByDateRange(ctx context.Context, from, to time.Time, limit int) ([]*Settlement, error)

	// FindByProcessor retrieves settlements by processor
	FindByProcessor(ctx context.Context, processor string, limit int) ([]*Settlement, error)

	// FindByBatchID retrieves settlements by batch ID
	FindByBatchID(ctx context.Context, batchID string) ([]*Settlement, error)
}
