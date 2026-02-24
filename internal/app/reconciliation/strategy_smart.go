package reconciliation

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/agnivade/levenshtein"
	"github.com/angelyuno/angel-challenge/internal/domain/settlement"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
	"github.com/shopspring/decimal"
)

// SmartMatchingStrategy uses a weighted composite score combining multiple signals
// Weights:
//   - Reference similarity: 40% (Levenshtein distance)
//   - Amount similarity: 30% (with currency conversion support)
//   - Time proximity: 20%
//   - Processor consistency: 10%
type SmartMatchingStrategy struct {
	AmountTolerance decimal.Decimal
	TimeWindowDays  int
}

func NewSmartMatchingStrategy() *SmartMatchingStrategy {
	return &SmartMatchingStrategy{
		AmountTolerance: decimal.NewFromFloat(0.05), // 5%
		TimeWindowDays:  7,
	}
}

func (s *SmartMatchingStrategy) Name() string {
	return "SmartMatching"
}

func (s *SmartMatchingStrategy) MinScore() float64 {
	return 0.65
}

func (s *SmartMatchingStrategy) Match(
	ctx context.Context,
	settlement *settlement.Settlement,
	transactions []*transaction.Transaction,
) []MatchCandidate {
	var candidates []MatchCandidate

	for _, tx := range transactions {
		reasons := []string{}
		score := 0.0

		// 1. Reference similarity (40% weight)
		refScore := s.calculateReferenceSimilarity(settlement.ProcessorReference, tx.ProcessorReference)
		score += refScore * 0.40
		if refScore > 0.5 {
			reasons = append(reasons, fmt.Sprintf("Reference similarity: %.2f%%", refScore*100))
		}

		// 2. Amount similarity (30% weight)
		amountScore := s.calculateAmountSimilarity(settlement, tx)
		score += amountScore * 0.30
		if amountScore > 0.5 {
			reasons = append(reasons, fmt.Sprintf("Amount similarity: %.2f%%", amountScore*100))
		}

		// 3. Time proximity (20% weight)
		timeScore := s.calculateTimeProximity(settlement, tx)
		score += timeScore * 0.20
		if timeScore > 0.5 {
			reasons = append(reasons, fmt.Sprintf("Time proximity: %.2f%%", timeScore*100))
		}

		// 4. Processor consistency (10% weight)
		processorScore := 0.0
		if tx.Processor == settlement.Processor {
			processorScore = 1.0
			reasons = append(reasons, "Same processor")
		}
		score += processorScore * 0.10

		// Only return candidates with score >= MinScore
		if score >= s.MinScore() {
			candidates = append(candidates, MatchCandidate{
				TransactionID: tx.ID,
				Score:         score,
				Reasons:       reasons,
			})
		}
	}

	return candidates
}

func (s *SmartMatchingStrategy) calculateReferenceSimilarity(ref1, ref2 string) float64 {
	// Normalize: lowercase and trim
	ref1 = strings.ToLower(strings.TrimSpace(ref1))
	ref2 = strings.ToLower(strings.TrimSpace(ref2))

	if ref1 == ref2 {
		return 1.0
	}

	if ref1 == "" || ref2 == "" {
		return 0.0
	}

	// Calculate Levenshtein distance
	distance := levenshtein.ComputeDistance(ref1, ref2)
	maxLen := math.Max(float64(len(ref1)), float64(len(ref2)))

	if maxLen == 0 {
		return 0.0
	}

	// Convert distance to similarity score (0 to 1)
	similarity := 1.0 - (float64(distance) / maxLen)

	return math.Max(0.0, similarity)
}

func (s *SmartMatchingStrategy) calculateAmountSimilarity(
	settlement *settlement.Settlement,
	tx *transaction.Transaction,
) float64 {
	// Use gross amount for comparison
	settlementAmount := settlement.GrossAmount
	txAmount := tx.Amount

	// Check if currencies match
	if settlementAmount.CurrencyCode != txAmount.CurrencyCode {
		// TODO: If exchange rate is available, convert and compare
		// For now, return 0 for different currencies
		return 0.0
	}

	// Calculate percentage difference
	diff := settlementAmount.Amount.Sub(txAmount.Amount).Abs()
	avgAmount := settlementAmount.Amount.Add(txAmount.Amount).Div(decimal.NewFromInt(2))

	if avgAmount.IsZero() {
		return 0.0
	}

	percentDiff := diff.Div(avgAmount)

	// If within tolerance, return high score
	if percentDiff.LessThanOrEqual(s.AmountTolerance) {
		// Scale from 1.0 (exact) to 0.95 (at tolerance boundary)
		similarity := decimal.NewFromInt(1).Sub(percentDiff.Div(s.AmountTolerance).Mul(decimal.NewFromFloat(0.05)))
		score, _ := similarity.Float64()
		return score
	}

	// Outside tolerance - use exponential decay
	// Score drops quickly as difference increases
	exponent := percentDiff.Sub(s.AmountTolerance).Mul(decimal.NewFromInt(10))
	expValue, _ := exponent.Float64()
	score := 0.95 * math.Exp(-expValue)

	return math.Max(0.0, score)
}

func (s *SmartMatchingStrategy) calculateTimeProximity(
	settlement *settlement.Settlement,
	tx *transaction.Transaction,
) float64 {
	// Use capture date if available, otherwise authorization date
	txDate := tx.AuthorizationDate
	if tx.CaptureDate != nil {
		txDate = *tx.CaptureDate
	}

	// Calculate time difference
	timeDiff := settlement.SettlementDate.Sub(txDate)
	daysDiff := math.Abs(timeDiff.Hours() / 24)

	// If outside time window, return 0
	maxDays := float64(s.TimeWindowDays)
	if daysDiff > maxDays {
		return 0.0
	}

	// Score decreases with time difference
	// Use gaussian-like curve for smoother decay
	score := math.Exp(-math.Pow(daysDiff/maxDays, 2) * 2)

	return math.Max(0.0, score)
}
