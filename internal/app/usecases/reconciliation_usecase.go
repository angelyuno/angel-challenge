package usecases

import (
	"context"
	"fmt"
	"time"

	"github.com/angelyuno/angel-challenge/internal/app/reconciliation"
	"github.com/angelyuno/angel-challenge/internal/domain/settlement"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
)

// ReconciliationUseCase orchestrates the full reconciliation process
type ReconciliationUseCase struct {
	txRepo          transaction.Repository
	settlementRepo  settlement.Repository
	matchingEngine  *reconciliation.MatchingEngine
	detectionEngine *reconciliation.DetectionEngine
}

func NewReconciliationUseCase(
	txRepo transaction.Repository,
	settlementRepo settlement.Repository,
	matchingEngine *reconciliation.MatchingEngine,
	detectionEngine *reconciliation.DetectionEngine,
) *ReconciliationUseCase {
	return &ReconciliationUseCase{
		txRepo:          txRepo,
		settlementRepo:  settlementRepo,
		matchingEngine:  matchingEngine,
		detectionEngine: detectionEngine,
	}
}

type ReconciliationRequest struct {
	Limit int // Max number of unmatched items to process
}

type ReconciliationResponse struct {
	MatchResults      []*reconciliation.MatchResult
	DetectionResults  *reconciliation.DetectionResult
	TotalTransactions int
	TotalSettlements  int
	MatchedCount      int
	UnmatchedTxCount  int
	UnmatchedStCount  int
}

func (uc *ReconciliationUseCase) Execute(ctx context.Context, req ReconciliationRequest) (*ReconciliationResponse, error) {
	if req.Limit == 0 {
		req.Limit = 1000
	}

	// 1. Load unmatched transactions and settlements
	unmatchedTxs, err := uc.txRepo.FindUnmatchedTransactions(ctx, time.Time{}, req.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to load unmatched transactions: %w", err)
	}

	unmatchedSettlements, err := uc.settlementRepo.FindUnmatchedSettlements(ctx, req.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to load unmatched settlements: %w", err)
	}

	// 2. Run matching engine
	matchResults, err := uc.matchingEngine.MatchBatch(ctx, unmatchedSettlements, unmatchedTxs)
	if err != nil {
		return nil, fmt.Errorf("failed to match batch: %w", err)
	}

	// Convert map to slice
	var matches []*reconciliation.MatchResult
	for _, match := range matchResults {
		matches = append(matches, match)
	}

	// 3. Update match status in database
	for _, match := range matches {
		if match.IsAcceptable() {
			// Update transaction reconciliation status
			if err := match.Transaction.MarkAsReconciled(); err != nil {
				return nil, fmt.Errorf("failed to mark transaction as reconciled: %w", err)
			}
			if err := uc.txRepo.Update(ctx, match.Transaction); err != nil {
				return nil, fmt.Errorf("failed to update transaction: %w", err)
			}

			// Update settlement match status
			match.Settlement.MatchStatus = settlement.MatchStatusMatched
			if err := uc.settlementRepo.Update(ctx, match.Settlement); err != nil {
				return nil, fmt.Errorf("failed to update settlement: %w", err)
			}
		}
	}

	// 4. Run detection engine
	detectionResults, err := uc.detectionEngine.DetectDiscrepancies(
		ctx,
		unmatchedTxs,
		unmatchedSettlements,
		matches,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to detect discrepancies: %w", err)
	}

	return &ReconciliationResponse{
		MatchResults:      matches,
		DetectionResults:  detectionResults,
		TotalTransactions: len(unmatchedTxs),
		TotalSettlements:  len(unmatchedSettlements),
		MatchedCount:      len(matches),
		UnmatchedTxCount:  len(unmatchedTxs) - len(matches),
		UnmatchedStCount:  len(unmatchedSettlements) - len(matches),
	}, nil
}
