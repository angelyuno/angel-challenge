package reconciliation

import (
	"context"
	"fmt"
	"sort"

	"github.com/angelyuno/angel-challenge/internal/domain/settlement"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
)

// MatchingEngine orchestrates the matching process using multiple strategies
type MatchingEngine struct {
	strategies []MatchingStrategy
}

// NewMatchingEngine creates a new matching engine with default strategies
func NewMatchingEngine() *MatchingEngine {
	return &MatchingEngine{
		strategies: []MatchingStrategy{
			NewExactReferenceStrategy(),   // Try exact match first
			NewSmartMatchingStrategy(),     // Then smart composite
			NewFuzzyAmountStrategy(),       // Finally fuzzy
		},
	}
}

// NewMatchingEngineWithStrategies creates a matching engine with custom strategies
func NewMatchingEngineWithStrategies(strategies []MatchingStrategy) *MatchingEngine {
	return &MatchingEngine{
		strategies: strategies,
	}
}

// FindBestMatch finds the best matching transaction for a settlement
// Returns the best match result or nil if no acceptable match found
func (e *MatchingEngine) FindBestMatch(
	ctx context.Context,
	s *settlement.Settlement,
	transactions []*transaction.Transaction,
) (*MatchResult, error) {
	if len(transactions) == 0 {
		return nil, nil
	}

	// Try each strategy in order
	var allCandidates []MatchCandidate
	var bestStrategy string

	for _, strategy := range e.strategies {
		candidates := strategy.Match(ctx, s, transactions)

		// If exact match found (score = 1.0), return immediately
		for _, candidate := range candidates {
			if candidate.Score == 1.0 {
				tx := e.findTransaction(transactions, candidate.TransactionID)
				if tx == nil {
					continue
				}

				return &MatchResult{
					Settlement:   s,
					Transaction:  tx,
					Score:        candidate.Score,
					Confidence:   GetConfidence(candidate.Score),
					StrategyUsed: strategy.Name(),
					Reasons:      candidate.Reasons,
				}, nil
			}
		}

		// Collect all candidates from this strategy
		for _, candidate := range candidates {
			candidate.Reasons = append(
				[]string{fmt.Sprintf("Strategy: %s", strategy.Name())},
				candidate.Reasons...,
			)
			allCandidates = append(allCandidates, candidate)
			if bestStrategy == "" && len(candidates) > 0 {
				bestStrategy = strategy.Name()
			}
		}
	}

	// No matches found
	if len(allCandidates) == 0 {
		return nil, nil
	}

	// Sort candidates by score (highest first)
	sort.Slice(allCandidates, func(i, j int) bool {
		return allCandidates[i].Score > allCandidates[j].Score
	})

	// Return best candidate
	bestCandidate := allCandidates[0]
	tx := e.findTransaction(transactions, bestCandidate.TransactionID)
	if tx == nil {
		return nil, fmt.Errorf("transaction %s not found in candidates", bestCandidate.TransactionID)
	}

	return &MatchResult{
		Settlement:   s,
		Transaction:  tx,
		Score:        bestCandidate.Score,
		Confidence:   GetConfidence(bestCandidate.Score),
		StrategyUsed: bestStrategy,
		Reasons:      bestCandidate.Reasons,
	}, nil
}

// FindAllMatches finds all potential matches for a settlement
// Returns matches sorted by score (highest first)
func (e *MatchingEngine) FindAllMatches(
	ctx context.Context,
	s *settlement.Settlement,
	transactions []*transaction.Transaction,
) ([]*MatchResult, error) {
	if len(transactions) == 0 {
		return nil, nil
	}

	// Collect all candidates from all strategies
	candidateMap := make(map[string]MatchCandidate) // transactionID -> best candidate

	for _, strategy := range e.strategies {
		candidates := strategy.Match(ctx, s, transactions)

		for _, candidate := range candidates {
			txID := candidate.TransactionID.String()

			// Keep the candidate with highest score for each transaction
			if existing, exists := candidateMap[txID]; !exists || candidate.Score > existing.Score {
				candidate.Reasons = append(
					[]string{fmt.Sprintf("Strategy: %s", strategy.Name())},
					candidate.Reasons...,
				)
				candidateMap[txID] = candidate
			}
		}
	}

	// Convert map to slice
	var candidates []MatchCandidate
	for _, candidate := range candidateMap {
		candidates = append(candidates, candidate)
	}

	// Sort by score (highest first)
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Score > candidates[j].Score
	})

	// Convert to MatchResults
	var results []*MatchResult
	for _, candidate := range candidates {
		tx := e.findTransaction(transactions, candidate.TransactionID)
		if tx == nil {
			continue
		}

		results = append(results, &MatchResult{
			Settlement:   s,
			Transaction:  tx,
			Score:        candidate.Score,
			Confidence:   GetConfidence(candidate.Score),
			StrategyUsed: "Multiple", // Combined from multiple strategies
			Reasons:      candidate.Reasons,
		})
	}

	return results, nil
}

// MatchBatch matches multiple settlements against a pool of transactions
// Returns a map of settlement ID to best match result
func (e *MatchingEngine) MatchBatch(
	ctx context.Context,
	settlements []*settlement.Settlement,
	transactions []*transaction.Transaction,
) (map[string]*MatchResult, error) {
	results := make(map[string]*MatchResult)

	for _, s := range settlements {
		match, err := e.FindBestMatch(ctx, s, transactions)
		if err != nil {
			return nil, fmt.Errorf("error matching settlement %s: %w", s.ID, err)
		}

		if match != nil {
			results[s.ID.String()] = match
		}
	}

	return results, nil
}

// Helper to find transaction by ID
func (e *MatchingEngine) findTransaction(transactions []*transaction.Transaction, id interface{}) *transaction.Transaction {
	idStr := fmt.Sprintf("%v", id)
	for _, tx := range transactions {
		if tx.ID.String() == idStr {
			return tx
		}
	}
	return nil
}

// GetStrategies returns the list of strategies used by this engine
func (e *MatchingEngine) GetStrategies() []string {
	names := make([]string, len(e.strategies))
	for i, strategy := range e.strategies {
		names[i] = strategy.Name()
	}
	return names
}
