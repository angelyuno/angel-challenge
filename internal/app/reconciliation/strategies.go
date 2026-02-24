package reconciliation

import (
	"context"

	"github.com/angelyuno/angel-challenge/internal/domain/settlement"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
)

// MatchingStrategy defines the interface for different matching strategies
type MatchingStrategy interface {
	// Name returns the name of the strategy
	Name() string

	// Match attempts to find matching transactions for a settlement
	// Returns a list of candidates with scores
	Match(ctx context.Context, s *settlement.Settlement, transactions []*transaction.Transaction) []MatchCandidate

	// MinScore returns the minimum acceptable score for this strategy
	MinScore() float64
}

// StrategyResult represents the result from a single strategy
type StrategyResult struct {
	Strategy   string
	Candidates []MatchCandidate
}
