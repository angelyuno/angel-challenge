package discrepancy

// DiscrepancyType represents the type of discrepancy detected
type DiscrepancyType string

const (
	TypeMissingSettlement   DiscrepancyType = "MISSING_SETTLEMENT"   // Transaction with no settlement
	TypeDuplicateSettlement DiscrepancyType = "DUPLICATE_SETTLEMENT" // Multiple settlements for one transaction
	TypeCurrencyMismatch    DiscrepancyType = "CURRENCY_MISMATCH"    // Currency conversion rate discrepancy
	TypeFeeDiscrepancy      DiscrepancyType = "FEE_DISCREPANCY"      // Fee calculation discrepancy
	TypePartialRefund       DiscrepancyType = "PARTIAL_REFUND"       // Partial refund not reflected
	TypeAmountMismatch      DiscrepancyType = "AMOUNT_MISMATCH"      // General amount mismatch
	TypeOrphanedSettlement  DiscrepancyType = "ORPHANED_SETTLEMENT"  // Settlement with no transaction
)

// RootCause represents the identified root cause of a discrepancy
type RootCause string

const (
	RootCauseExchangeRate      RootCause = "EXCHANGE_RATE"       // Exchange rate difference
	RootCauseFeeCalculation    RootCause = "FEE_CALCULATION"     // Fee calculation error
	RootCauseMissingData       RootCause = "MISSING_DATA"        // Missing transaction or settlement
	RootCauseDuplicateData     RootCause = "DUPLICATE_DATA"      // Duplicate settlement
	RootCauseProcessorError    RootCause = "PROCESSOR_ERROR"     // Processor-side error
	RootCauseTimingMismatch    RootCause = "TIMING_MISMATCH"     // Timing issue (rates changed)
	RootCauseRefundNotApplied  RootCause = "REFUND_NOT_APPLIED"  // Refund not reflected in settlement
	RootCauseUnknown           RootCause = "UNKNOWN"             // Unknown cause
)

// Severity represents the severity level of a discrepancy
type Severity string

const (
	SeverityCritical Severity = "CRITICAL" // >$1000 or >10% difference
	SeverityHigh     Severity = "HIGH"     // $500-$1000 or 5-10% difference
	SeverityMedium   Severity = "MEDIUM"   // $100-$500 or 2-5% difference
	SeverityLow      Severity = "LOW"      // <$100 or <2% difference
)

// Status represents the resolution status of a discrepancy
type Status string

const (
	StatusOpen       Status = "OPEN"       // Newly detected
	StatusInvestigating Status = "INVESTIGATING" // Under investigation
	StatusResolved   Status = "RESOLVED"   // Resolved
	StatusAccepted   Status = "ACCEPTED"   // Accepted as valid difference
	StatusEscalated  Status = "ESCALATED"  // Escalated to processor
)

// IsValid checks if the discrepancy type is valid
func (d DiscrepancyType) IsValid() bool {
	switch d {
	case TypeMissingSettlement, TypeDuplicateSettlement, TypeCurrencyMismatch,
		TypeFeeDiscrepancy, TypePartialRefund, TypeAmountMismatch, TypeOrphanedSettlement:
		return true
	default:
		return false
	}
}

// IsValid checks if the root cause is valid
func (r RootCause) IsValid() bool {
	switch r {
	case RootCauseExchangeRate, RootCauseFeeCalculation, RootCauseMissingData,
		RootCauseDuplicateData, RootCauseProcessorError, RootCauseTimingMismatch,
		RootCauseRefundNotApplied, RootCauseUnknown:
		return true
	default:
		return false
	}
}

// IsValid checks if the severity is valid
func (s Severity) IsValid() bool {
	switch s {
	case SeverityCritical, SeverityHigh, SeverityMedium, SeverityLow:
		return true
	default:
		return false
	}
}

// IsValid checks if the status is valid
func (s Status) IsValid() bool {
	switch s {
	case StatusOpen, StatusInvestigating, StatusResolved, StatusAccepted, StatusEscalated:
		return true
	default:
		return false
	}
}
