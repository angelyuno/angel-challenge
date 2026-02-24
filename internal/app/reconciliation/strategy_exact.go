package reconciliation

import (
	"context"

	"github.com/angelyuno/angel-challenge/internal/domain/settlement"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
)

// ExactReferenceStrategy matches settlements to transactions using exact processor reference
// This is the most reliable matching strategy with Score = 1.0
type ExactReferenceStrategy struct{}

func NewExactReferenceStrategy() *ExactReferenceStrategy {
	return &ExactReferenceStrategy{}
}

func (s *ExactReferenceStrategy) Name() string {
	return "ExactReference"
}

func (s *ExactReferenceStrategy) MinScore() float64 {
	return 1.0
}

func (s *ExactReferenceStrategy) Match(
	ctx context.Context,
	settlement *settlement.Settlement,
	transactions []*transaction.Transaction,
) []MatchCandidate {
	var candidates []MatchCandidate

	for _, tx := range transactions {
		// Exact match on processor reference
		if tx.ProcessorReference == settlement.ProcessorReference {
			candidates = append(candidates, MatchCandidate{
				TransactionID: tx.ID,
				Score:         1.0,
				Reasons: []string{
					"Exact processor reference match",
				},
			})
		}
	}

	return candidates
}
