package settlement

// MatchStatus represents the matching status of a settlement
type MatchStatus string

const (
	MatchStatusUnmatched MatchStatus = "UNMATCHED" // Not yet matched with transaction
	MatchStatusMatched   MatchStatus = "MATCHED"   // Successfully matched
	MatchStatusOrphaned  MatchStatus = "ORPHANED"  // No corresponding transaction found
	MatchStatusDuplicate MatchStatus = "DUPLICATE" // Duplicate settlement detected
)

// FeeType represents the type of fee deducted
type FeeType string

const (
	FeeTypeProcessing   FeeType = "PROCESSING"   // Payment processor fee
	FeeTypeInterchange  FeeType = "INTERCHANGE"  // Card interchange fee
	FeeTypeNetwork      FeeType = "NETWORK"      // Card network fee
	FeeTypeAssessment   FeeType = "ASSESSMENT"   // Assessment fee
	FeeTypeRiskManagement FeeType = "RISK_MANAGEMENT" // Risk/fraud management fee
	FeeTypeCurrency     FeeType = "CURRENCY"     // Currency conversion fee
	FeeTypeOther        FeeType = "OTHER"        // Other fees
)

// IsValid checks if the match status is valid
func (m MatchStatus) IsValid() bool {
	switch m {
	case MatchStatusUnmatched, MatchStatusMatched, MatchStatusOrphaned, MatchStatusDuplicate:
		return true
	default:
		return false
	}
}

// IsValid checks if the fee type is valid
func (f FeeType) IsValid() bool {
	switch f {
	case FeeTypeProcessing, FeeTypeInterchange, FeeTypeNetwork,
		FeeTypeAssessment, FeeTypeRiskManagement, FeeTypeCurrency, FeeTypeOther:
		return true
	default:
		return false
	}
}
