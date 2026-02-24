package reconciliation

import (
	"context"
	"fmt"

	"github.com/angelyuno/angel-challenge/internal/domain/discrepancy"
	"github.com/angelyuno/angel-challenge/internal/domain/settlement"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
)

// DetectionEngine orchestrates discrepancy detection using multiple rules
type DetectionEngine struct {
	rules  []DetectionRule
	config DetectionConfig
}

// NewDetectionEngine creates a new detection engine with default rules
func NewDetectionEngine(config DetectionConfig) *DetectionEngine {
	return &DetectionEngine{
		rules: []DetectionRule{
			NewMissingSettlementRule(config),
			NewDuplicateSettlementRule(config),
			NewCurrencyConversionRule(config),
			NewFeeDiscrepancyRule(config),
			NewPartialRefundRule(config),
		},
		config: config,
	}
}

// NewDetectionEngineWithRules creates a detection engine with custom rules
func NewDetectionEngineWithRules(rules []DetectionRule, config DetectionConfig) *DetectionEngine {
	return &DetectionEngine{
		rules:  rules,
		config: config,
	}
}

// DetectDiscrepancies runs all detection rules and returns found discrepancies
func (e *DetectionEngine) DetectDiscrepancies(
	ctx context.Context,
	transactions []*transaction.Transaction,
	settlements []*settlement.Settlement,
	matchResults []*MatchResult,
) (*DetectionResult, error) {
	// Build detection context
	detectionCtx := e.buildContext(transactions, settlements, matchResults)

	var allDiscrepancies []*discrepancy.Discrepancy
	var rulesExecuted []string

	// Execute each rule
	for _, rule := range e.rules {
		discrepancies, err := rule.Check(detectionCtx)
		if err != nil {
			return nil, fmt.Errorf("error executing rule %s: %w", rule.Name(), err)
		}

		allDiscrepancies = append(allDiscrepancies, discrepancies...)
		rulesExecuted = append(rulesExecuted, rule.Name())
	}

	// Build result summary
	result := &DetectionResult{
		Discrepancies:   allDiscrepancies,
		Summary:         make(map[discrepancy.DiscrepancyType]int),
		SeveritySummary: make(map[discrepancy.Severity]int),
		TotalImpact:     0.0,
		RulesExecuted:   rulesExecuted,
	}

	// Calculate summaries
	for _, d := range allDiscrepancies {
		result.Summary[d.Type]++
		result.SeveritySummary[d.Severity]++

		// Add to total impact (convert to USD if needed)
		if d.Difference != nil {
			// TODO: Convert to USD if not already
			amount, _ := d.Difference.Amount.Float64()
			result.TotalImpact += amount
		}
	}

	return result, nil
}

// buildContext prepares the detection context from inputs
func (e *DetectionEngine) buildContext(
	transactions []*transaction.Transaction,
	settlements []*settlement.Settlement,
	matchResults []*MatchResult,
) DetectionContext {
	// Build maps for quick lookup
	matchedTxIDs := make(map[string]bool)
	matchedSettlementIDs := make(map[string]bool)

	for _, match := range matchResults {
		if match.Transaction != nil {
			matchedTxIDs[match.Transaction.ID.String()] = true
		}
		if match.Settlement != nil {
			matchedSettlementIDs[match.Settlement.ID.String()] = true
		}
	}

	// Find unmatched transactions
	var unmatchedTxs []*transaction.Transaction
	for _, tx := range transactions {
		if !matchedTxIDs[tx.ID.String()] {
			unmatchedTxs = append(unmatchedTxs, tx)
		}
	}

	// Find unmatched settlements
	var unmatchedSettlements []*settlement.Settlement
	for _, s := range settlements {
		if !matchedSettlementIDs[s.ID.String()] {
			unmatchedSettlements = append(unmatchedSettlements, s)
		}
	}

	return DetectionContext{
		Transactions:          transactions,
		Settlements:           settlements,
		MatchResults:          matchResults,
		UnmatchedTransactions: unmatchedTxs,
		UnmatchedSettlements:  unmatchedSettlements,
		ExchangeRates:         make(map[string]map[string]float64), // TODO: Load from service
		Config:                e.config,
	}
}

// GetRules returns the list of rules used by this engine
func (e *DetectionEngine) GetRules() []string {
	names := make([]string, len(e.rules))
	for i, rule := range e.rules {
		names[i] = rule.Name()
	}
	return names
}
