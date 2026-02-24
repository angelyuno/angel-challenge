package reconciliation

import (
	"context"
	"fmt"
	"math"

	"github.com/angelyuno/angel-challenge/internal/domain/settlement"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
	"github.com/shopspring/decimal"
)

// FuzzyAmountStrategy matches settlements to transactions using amount and time proximity
// Score: 0.70 to 0.95 based on amount similarity and time proximity
type FuzzyAmountStrategy struct {
	AmountTolerance  decimal.Decimal // e.g., 0.05 for 5%
	TimeWindowDays   int             // e.g., 7 days
	RequireSameProcessor bool        // If true, only match same processor
}

func NewFuzzyAmountStrategy() *FuzzyAmountStrategy {
	return &FuzzyAmountStrategy{
		AmountTolerance:  decimal.NewFromFloat(0.05), // 5%
		TimeWindowDays:   7,                          // 7 days
		RequireSameProcessor: true,
	}
}

func (s *FuzzyAmountStrategy) Name() string {
	return "FuzzyAmount"
}

func (s *FuzzyAmountStrategy) MinScore() float64 {
	return 0.70
}

func (s *FuzzyAmountStrategy) Match(
	ctx context.Context,
	settlement *settlement.Settlement,
	transactions []*transaction.Transaction,
) []MatchCandidate {
	var candidates []MatchCandidate

	for _, tx := range transactions {
		reasons := []string{}
		score := 0.0

		// Check processor match if required
		if s.RequireSameProcessor && tx.Processor != settlement.Processor {
			continue
		}

		// Calculate amount similarity (60% weight)
		amountScore := s.calculateAmountSimilarity(settlement, tx)
		if amountScore < 0.5 {
			continue // Amount too different
		}
		score += amountScore * 0.6
		reasons = append(reasons, fmt.Sprintf("Amount similarity: %.2f%%", amountScore*100))

		// Calculate time proximity (40% weight)
		timeScore := s.calculateTimeProximity(settlement, tx)
		if timeScore < 0.3 {
			continue // Too far apart in time
		}
		score += timeScore * 0.4
		reasons = append(reasons, fmt.Sprintf("Time proximity: %.2f%%", timeScore*100))

		// Bonus for same processor
		if tx.Processor == settlement.Processor {
			reasons = append(reasons, "Same processor")
		}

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

func (s *FuzzyAmountStrategy) calculateAmountSimilarity(
	settlement *settlement.Settlement,
	tx *transaction.Transaction,
) float64 {
	// Compare settlement gross amount with transaction amount
	// Must have same currency
	if settlement.GrossAmount.CurrencyCode != tx.Amount.CurrencyCode {
		return 0.0
	}

	// Calculate percentage difference
	diff := settlement.GrossAmount.Amount.Sub(tx.Amount.Amount).Abs()
	avgAmount := settlement.GrossAmount.Amount.Add(tx.Amount.Amount).Div(decimal.NewFromInt(2))

	if avgAmount.IsZero() {
		return 0.0
	}

	percentDiff := diff.Div(avgAmount)

	// If within tolerance, return high score
	if percentDiff.LessThanOrEqual(s.AmountTolerance) {
		// Scale from 1.0 (exact) to 0.9 (at tolerance boundary)
		similarity := decimal.NewFromInt(1).Sub(percentDiff.Div(s.AmountTolerance).Mul(decimal.NewFromFloat(0.1)))
		score, _ := similarity.Float64()
		return math.Max(0.9, score)
	}

	// Outside tolerance but still calculate a score
	// Max 10% difference allowed
	maxDiff := decimal.NewFromFloat(0.10)
	if percentDiff.GreaterThan(maxDiff) {
		return 0.0
	}

	// Linear scale from 0.9 (at tolerance) to 0.5 (at max diff)
	normalizedDiff := percentDiff.Sub(s.AmountTolerance).Div(maxDiff.Sub(s.AmountTolerance))
	similarity := decimal.NewFromFloat(0.9).Sub(normalizedDiff.Mul(decimal.NewFromFloat(0.4)))
	score, _ := similarity.Float64()
	return math.Max(0.0, score)
}

func (s *FuzzyAmountStrategy) calculateTimeProximity(
	settlement *settlement.Settlement,
	tx *transaction.Transaction,
) float64 {
	// Use authorization date or capture date (whichever is later)
	txDate := tx.AuthorizationDate
	if tx.CaptureDate != nil {
		txDate = *tx.CaptureDate
	}

	// Calculate days difference
	daysDiff := math.Abs(settlement.SettlementDate.Sub(txDate).Hours() / 24)

	// If within time window, calculate score
	maxDays := float64(s.TimeWindowDays)
	if daysDiff > maxDays {
		return 0.0
	}

	// Score decreases linearly from 1.0 (same day) to 0.3 (at boundary)
	score := 1.0 - (daysDiff / maxDays * 0.7)
	return math.Max(0.3, score)
}
