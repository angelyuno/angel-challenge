package reconciliation

import (
	"context"
	"testing"
	"time"

	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/angelyuno/angel-challenge/internal/domain/settlement"
	"github.com/angelyuno/angel-challenge/internal/domain/shared"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExactReferenceStrategy(t *testing.T) {
	strategy := NewExactReferenceStrategy()
	ctx := context.Background()

	// Create test data
	amount, _ := money.NewMoneyFromFloat(100.00, "USD")

	tx1, _ := transaction.NewTransaction("MERCH-001", "PROC-REF-123", transaction.TypePurchase, amount, shared.CountryUSA, "stripe")
	tx2, _ := transaction.NewTransaction("MERCH-002", "PROC-REF-456", transaction.TypePurchase, amount, shared.CountryUSA, "stripe")

	s, _ := settlement.NewSettlement("PROC-REF-123", "stripe", amount, amount, time.Now())

	transactions := []*transaction.Transaction{tx1, tx2}

	// Test exact match
	candidates := strategy.Match(ctx, s, transactions)

	require.Len(t, candidates, 1)
	assert.Equal(t, tx1.ID, candidates[0].TransactionID)
	assert.Equal(t, 1.0, candidates[0].Score)
	assert.Contains(t, candidates[0].Reasons[0], "Exact")
}

func TestFuzzyAmountStrategy(t *testing.T) {
	strategy := NewFuzzyAmountStrategy()
	ctx := context.Background()

	now := time.Now()
	settlementDate := now.Add(2 * 24 * time.Hour) // 2 days later

	// Test case 1: Amount within tolerance (5%)
	amount1, _ := money.NewMoneyFromFloat(100.00, "USD")
	amount2, _ := money.NewMoneyFromFloat(102.00, "USD") // 2% difference

	tx1, _ := transaction.NewTransaction("MERCH-001", "PROC-001", transaction.TypePurchase, amount1, shared.CountryUSA, "stripe")
	tx1.AuthorizationDate = now

	s1, _ := settlement.NewSettlement("PROC-001-SETTLEMENT", "stripe", amount2, amount2, settlementDate)

	candidates := strategy.Match(ctx, s1, []*transaction.Transaction{tx1})

	require.Len(t, candidates, 1)
	assert.GreaterOrEqual(t, candidates[0].Score, 0.70)
	assert.Less(t, candidates[0].Score, 1.0)

	// Test case 2: Amount outside tolerance
	amount3, _ := money.NewMoneyFromFloat(150.00, "USD") // 50% difference
	tx2, _ := transaction.NewTransaction("MERCH-002", "PROC-002", transaction.TypePurchase, amount3, shared.CountryUSA, "stripe")
	tx2.AuthorizationDate = now

	s2, _ := settlement.NewSettlement("PROC-002-SETTLEMENT", "stripe", amount1, amount1, settlementDate)

	candidates2 := strategy.Match(ctx, s2, []*transaction.Transaction{tx2})
	assert.Len(t, candidates2, 0) // Should not match

	// Test case 3: Different currencies should not match
	amountMXN, _ := money.NewMoneyFromFloat(100.00, "MXN")
	tx3, _ := transaction.NewTransaction("MERCH-003", "PROC-003", transaction.TypePurchase, amountMXN, shared.CountryMexico, "stripe")
	tx3.AuthorizationDate = now

	candidates3 := strategy.Match(ctx, s1, []*transaction.Transaction{tx3})
	assert.Len(t, candidates3, 0) // Should not match different currencies
}

func TestSmartMatchingStrategy(t *testing.T) {
	strategy := NewSmartMatchingStrategy()
	ctx := context.Background()

	now := time.Now()
	amount, _ := money.NewMoneyFromFloat(100.00, "USD")

	// Test case: Similar reference + similar amount + close time
	tx, _ := transaction.NewTransaction("MERCH-001", "STRIPE-TX-12345", transaction.TypePurchase, amount, shared.CountryUSA, "stripe")
	tx.AuthorizationDate = now

	settlementDate := now.Add(1 * 24 * time.Hour)
	s, _ := settlement.NewSettlement("STRIPE-SETTLEMENT-12345", "stripe", amount, amount, settlementDate)

	candidates := strategy.Match(ctx, s, []*transaction.Transaction{tx})

	require.Len(t, candidates, 1)
	assert.GreaterOrEqual(t, candidates[0].Score, 0.65) // Above min score
	assert.Greater(t, len(candidates[0].Reasons), 0)
}

func TestMatchingEngine_FindBestMatch(t *testing.T) {
	engine := NewMatchingEngine()
	ctx := context.Background()

	now := time.Now()
	amount, _ := money.NewMoneyFromFloat(100.00, "USD")

	// Create transactions
	tx1, _ := transaction.NewTransaction("MERCH-001", "EXACT-MATCH", transaction.TypePurchase, amount, shared.CountryUSA, "stripe")
	tx1.AuthorizationDate = now

	amount2, _ := money.NewMoneyFromFloat(101.00, "USD")
	tx2, _ := transaction.NewTransaction("MERCH-002", "FUZZY-MATCH", transaction.TypePurchase, amount2, shared.CountryUSA, "stripe")
	tx2.AuthorizationDate = now

	transactions := []*transaction.Transaction{tx1, tx2}

	// Test 1: Exact match should win
	settlementDate := now.Add(1 * 24 * time.Hour)
	s1, _ := settlement.NewSettlement("EXACT-MATCH", "stripe", amount, amount, settlementDate)

	match, err := engine.FindBestMatch(ctx, s1, transactions)
	require.NoError(t, err)
	require.NotNil(t, match)
	assert.Equal(t, tx1.ID, match.Transaction.ID)
	assert.Equal(t, 1.0, match.Score)
	assert.Equal(t, ConfidenceHigh, match.Confidence)
	assert.Equal(t, "ExactReference", match.StrategyUsed)

	// Test 2: Fuzzy match when no exact match
	s2, _ := settlement.NewSettlement("NO-EXACT-MATCH", "stripe", amount, amount, settlementDate)

	match2, err := engine.FindBestMatch(ctx, s2, transactions)
	require.NoError(t, err)
	require.NotNil(t, match2)
	assert.Greater(t, match2.Score, 0.0)
	assert.Less(t, match2.Score, 1.0)

	// Test 3: No match when transactions list is empty
	match3, err := engine.FindBestMatch(ctx, s1, []*transaction.Transaction{})
	require.NoError(t, err)
	assert.Nil(t, match3)
}

func TestMatchingEngine_MatchBatch(t *testing.T) {
	engine := NewMatchingEngine()
	ctx := context.Background()

	now := time.Now()
	amount, _ := money.NewMoneyFromFloat(100.00, "USD")

	// Create settlements
	settlementDate := now.Add(1 * 24 * time.Hour)
	s1, _ := settlement.NewSettlement("PROC-001", "stripe", amount, amount, settlementDate)
	s2, _ := settlement.NewSettlement("PROC-002", "stripe", amount, amount, settlementDate)

	settlements := []*settlement.Settlement{s1, s2}

	// Create transactions
	tx1, _ := transaction.NewTransaction("MERCH-001", "PROC-001", transaction.TypePurchase, amount, shared.CountryUSA, "stripe")
	tx1.AuthorizationDate = now

	tx2, _ := transaction.NewTransaction("MERCH-002", "PROC-002", transaction.TypePurchase, amount, shared.CountryUSA, "stripe")
	tx2.AuthorizationDate = now

	transactions := []*transaction.Transaction{tx1, tx2}

	// Match batch
	results, err := engine.MatchBatch(ctx, settlements, transactions)
	require.NoError(t, err)
	assert.Len(t, results, 2)

	// Verify both settlements matched
	assert.NotNil(t, results[s1.ID.String()])
	assert.NotNil(t, results[s2.ID.String()])
	assert.Equal(t, 1.0, results[s1.ID.String()].Score)
	assert.Equal(t, 1.0, results[s2.ID.String()].Score)
}

func TestMatchConfidence(t *testing.T) {
	tests := []struct {
		score      float64
		confidence MatchConfidence
	}{
		{1.0, ConfidenceHigh},
		{0.95, ConfidenceHigh},
		{0.85, ConfidenceMedium},
		{0.70, ConfidenceMedium},
		{0.60, ConfidenceLow},
		{0.50, ConfidenceLow},
		{0.40, ConfidenceNone},
	}

	for _, tt := range tests {
		t.Run(string(tt.confidence), func(t *testing.T) {
			confidence := GetConfidence(tt.score)
			assert.Equal(t, tt.confidence, confidence)
		})
	}
}

func TestMatchResult_IsAcceptable(t *testing.T) {
	amount, _ := money.NewMoneyFromFloat(100.00, "USD")
	tx, _ := transaction.NewTransaction("MERCH-001", "PROC-001", transaction.TypePurchase, amount, shared.CountryUSA, "stripe")
	s, _ := settlement.NewSettlement("PROC-001", "stripe", amount, amount, time.Now())

	tests := []struct {
		score      float64
		acceptable bool
	}{
		{1.0, true},
		{0.75, true},
		{0.50, true},
		{0.49, false},
		{0.0, false},
	}

	for _, tt := range tests {
		result := &MatchResult{
			Settlement:  s,
			Transaction: tx,
			Score:       tt.score,
			Confidence:  GetConfidence(tt.score),
		}

		assert.Equal(t, tt.acceptable, result.IsAcceptable())
	}
}
