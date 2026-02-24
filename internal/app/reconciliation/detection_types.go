package reconciliation

import (
	"github.com/angelyuno/angel-challenge/internal/domain/discrepancy"
	"github.com/angelyuno/angel-challenge/internal/domain/settlement"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
)

// DetectionRule defines the interface for discrepancy detection rules
type DetectionRule interface {
	// Name returns the unique name of this rule
	Name() string

	// Check executes the rule and returns discrepancies found
	Check(context DetectionContext) ([]*discrepancy.Discrepancy, error)

	// Severity returns the base severity level for this rule
	Severity() discrepancy.Severity
}

// DetectionContext provides all data needed for discrepancy detection
type DetectionContext struct {
	// Transactions to analyze
	Transactions []*transaction.Transaction

	// Settlements to analyze
	Settlements []*settlement.Settlement

	// Match results from matching engine
	MatchResults []*MatchResult

	// Unmatched transactions (no settlement found)
	UnmatchedTransactions []*transaction.Transaction

	// Unmatched settlements (no transaction found)
	UnmatchedSettlements []*settlement.Settlement

	// Exchange rates for currency conversion validation
	ExchangeRates map[string]map[string]float64 // [fromCurrency][toCurrency]rate

	// Configuration thresholds
	Config DetectionConfig
}

// DetectionConfig holds configuration thresholds for detection rules
type DetectionConfig struct {
	// Missing settlement threshold (days since authorization)
	MissingSettlementDays int

	// Currency conversion tolerance (percentage)
	CurrencyTolerancePercent float64

	// Fee discrepancy tolerance (absolute amount)
	FeeToleranceAmount float64

	// Partial refund tolerance (absolute amount)
	RefundToleranceAmount float64

	// Amount threshold for critical severity (in USD equivalent)
	CriticalAmountThreshold float64

	// Amount threshold for high severity (in USD equivalent)
	HighAmountThreshold float64
}

// DefaultDetectionConfig returns default configuration
func DefaultDetectionConfig() DetectionConfig {
	return DetectionConfig{
		MissingSettlementDays:    14,
		CurrencyTolerancePercent: 2.0,
		FeeToleranceAmount:       1.0,
		RefundToleranceAmount:    0.5,
		CriticalAmountThreshold:  1000.0,
		HighAmountThreshold:      100.0,
	}
}

// DetectionResult holds the results of running all detection rules
type DetectionResult struct {
	// All discrepancies found
	Discrepancies []*discrepancy.Discrepancy

	// Summary by type
	Summary map[discrepancy.DiscrepancyType]int

	// Summary by severity
	SeveritySummary map[discrepancy.Severity]int

	// Total amount impacted (in USD equivalent)
	TotalImpact float64

	// Rules executed
	RulesExecuted []string
}
