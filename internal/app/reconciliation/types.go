package reconciliation

import (
	"github.com/angelyuno/angel-challenge/internal/domain/settlement"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
	"github.com/google/uuid"
)

// MatchResult represents the result of matching a settlement with transactions
type MatchResult struct {
	Settlement   *settlement.Settlement
	Transaction  *transaction.Transaction
	Score        float64 // 0.0 to 1.0
	Confidence   MatchConfidence
	StrategyUsed string
	Reasons      []string // Why this match was made
}

// MatchConfidence represents the confidence level of a match
type MatchConfidence string

const (
	ConfidenceHigh   MatchConfidence = "HIGH"   // Score >= 0.95
	ConfidenceMedium MatchConfidence = "MEDIUM" // Score >= 0.70
	ConfidenceLow    MatchConfidence = "LOW"    // Score >= 0.50
	ConfidenceNone   MatchConfidence = "NONE"   // Score < 0.50
)

// MatchCandidate represents a potential match
type MatchCandidate struct {
	TransactionID uuid.UUID
	Score         float64
	Reasons       []string
}

// GetConfidence returns the confidence level based on score
func GetConfidence(score float64) MatchConfidence {
	if score >= 0.95 {
		return ConfidenceHigh
	} else if score >= 0.70 {
		return ConfidenceMedium
	} else if score >= 0.50 {
		return ConfidenceLow
	}
	return ConfidenceNone
}

// IsAcceptable returns true if the match score is acceptable (>= 0.50)
func (m *MatchResult) IsAcceptable() bool {
	return m.Score >= 0.50
}

// IsHighConfidence returns true if confidence is HIGH
func (m *MatchResult) IsHighConfidence() bool {
	return m.Confidence == ConfidenceHigh
}
