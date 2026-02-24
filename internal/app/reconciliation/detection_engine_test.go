package reconciliation

import (
	"context"
	"testing"
	"time"

	"github.com/angelyuno/angel-challenge/internal/domain/discrepancy"
	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/angelyuno/angel-challenge/internal/domain/settlement"
	"github.com/angelyuno/angel-challenge/internal/domain/shared"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMissingSettlementRule(t *testing.T) {
	config := DefaultDetectionConfig()
	rule := NewMissingSettlementRule(config)

	now := time.Now()
	oldDate := now.AddDate(0, 0, -20) // 20 days ago

	// Create captured transaction with no settlement
	amount, _ := money.NewMoneyFromFloat(150.00, "USD")
	tx, _ := transaction.NewTransaction("MERCH-001", "PROC-001", transaction.TypePurchase, amount, shared.CountryUSA, "stripe")
	tx.AuthorizationDate = oldDate
	err := tx.Capture()
	require.NoError(t, err)
	// Override CaptureDate to be old
	tx.CaptureDate = &oldDate

	detectionCtx := DetectionContext{
		UnmatchedTransactions: []*transaction.Transaction{tx},
		Config:                config,
	}

	discrepancies, err := rule.Check(detectionCtx)
	require.NoError(t, err)
	require.Len(t, discrepancies, 1)

	disc := discrepancies[0]
	assert.Equal(t, discrepancy.TypeMissingSettlement, disc.Type)
	assert.Equal(t, discrepancy.RootCauseMissingData, disc.RootCause)
	assert.NotNil(t, disc.TransactionID)
	assert.Equal(t, tx.ID, *disc.TransactionID)
	assert.Contains(t, disc.Description, "has no settlement")
}

func TestMissingSettlementRule_RecentTransaction(t *testing.T) {
	config := DefaultDetectionConfig()
	rule := NewMissingSettlementRule(config)

	// Create recent captured transaction (5 days ago)
	now := time.Now()
	recentDate := now.AddDate(0, 0, -5)

	amount, _ := money.NewMoneyFromFloat(100.00, "USD")
	tx, _ := transaction.NewTransaction("MERCH-002", "PROC-002", transaction.TypePurchase, amount, shared.CountryUSA, "stripe")
	tx.AuthorizationDate = recentDate
	_ = tx.Capture()

	detectionCtx := DetectionContext{
		UnmatchedTransactions: []*transaction.Transaction{tx},
		Config:                config,
	}

	discrepancies, err := rule.Check(detectionCtx)
	require.NoError(t, err)
	assert.Len(t, discrepancies, 0) // Should not flag recent transactions
}

func TestDuplicateSettlementRule(t *testing.T) {
	config := DefaultDetectionConfig()
	rule := NewDuplicateSettlementRule(config)

	now := time.Now()
	amount, _ := money.NewMoneyFromFloat(100.00, "USD")

	// Create two settlements with same processor reference
	s1, _ := settlement.NewSettlement("PROC-REF-123", "stripe", amount, amount, now)
	s2, _ := settlement.NewSettlement("PROC-REF-123", "stripe", amount, amount, now.Add(1*time.Hour))

	detectionCtx := DetectionContext{
		Settlements: []*settlement.Settlement{s1, s2},
		Config:      config,
	}

	discrepancies, err := rule.Check(detectionCtx)
	require.NoError(t, err)
	require.Len(t, discrepancies, 1) // Only one duplicate reported (the second one)

	disc := discrepancies[0]
	assert.Equal(t, discrepancy.TypeDuplicateSettlement, disc.Type)
	assert.Equal(t, discrepancy.RootCauseDuplicateData, disc.RootCause)
	assert.Equal(t, discrepancy.SeverityCritical, disc.Severity)
	assert.NotNil(t, disc.SettlementID)
	assert.Equal(t, s2.ID, *disc.SettlementID)
	assert.Contains(t, disc.Description, "duplicate")
}

func TestDuplicateSettlementRule_UniqueReferences(t *testing.T) {
	config := DefaultDetectionConfig()
	rule := NewDuplicateSettlementRule(config)

	now := time.Now()
	amount, _ := money.NewMoneyFromFloat(100.00, "USD")

	// Create settlements with different processor references
	s1, _ := settlement.NewSettlement("PROC-REF-001", "stripe", amount, amount, now)
	s2, _ := settlement.NewSettlement("PROC-REF-002", "stripe", amount, amount, now)

	detectionCtx := DetectionContext{
		Settlements: []*settlement.Settlement{s1, s2},
		Config:      config,
	}

	discrepancies, err := rule.Check(detectionCtx)
	require.NoError(t, err)
	assert.Len(t, discrepancies, 0) // No duplicates
}

func TestFeeDiscrepancyRule(t *testing.T) {
	config := DefaultDetectionConfig()
	rule := NewFeeDiscrepancyRule(config)

	now := time.Now()
	grossAmount, _ := money.NewMoneyFromFloat(100.00, "USD")

	// Create settlement with incorrect net amount
	// Gross: 100, Fees: 3, Expected Net: 97, Actual Net: 95 (difference: 2)
	s, _ := settlement.NewSettlement("PROC-001", "stripe", grossAmount, grossAmount, now)

	feeAmount, _ := money.NewMoneyFromFloat(3.00, "USD")
	_ = s.AddFee(settlement.FeeTypeProcessing, feeAmount)

	// Set incorrect net amount
	incorrectNet, _ := money.NewMoneyFromFloat(95.00, "USD")
	s.NetAmount = incorrectNet

	detectionCtx := DetectionContext{
		Settlements: []*settlement.Settlement{s},
		Config:      config,
	}

	discrepancies, err := rule.Check(detectionCtx)
	require.NoError(t, err)
	require.Len(t, discrepancies, 1)

	disc := discrepancies[0]
	assert.Equal(t, discrepancy.TypeFeeDiscrepancy, disc.Type)
	assert.Equal(t, discrepancy.RootCauseFeeCalculation, disc.RootCause)
	assert.NotNil(t, disc.SettlementID)
	assert.Contains(t, disc.Description, "Fee calculation discrepancy")
}

func TestCurrencyConversionRule(t *testing.T) {
	config := DefaultDetectionConfig()
	rule := NewCurrencyConversionRule(config)

	now := time.Now()

	// Transaction in USD
	txAmount, _ := money.NewMoneyFromFloat(100.00, "USD")
	tx, _ := transaction.NewTransaction("MERCH-001", "PROC-001", transaction.TypePurchase, txAmount, shared.CountryUSA, "stripe")
	tx.AuthorizationDate = now

	// Settlement in MXN with wrong rate
	// Expected: 100 USD * 20 = 2000 MXN
	// Actual: 2200 MXN (10% difference)
	settlementAmount, _ := money.NewMoneyFromFloat(2200.00, "MXN")
	s, _ := settlement.NewSettlement("PROC-001", "stripe", settlementAmount, settlementAmount, now)

	match := &MatchResult{
		Transaction: tx,
		Settlement:  s,
		Score:       1.0,
	}

	// Setup exchange rates
	exchangeRates := make(map[string]map[string]float64)
	exchangeRates["USD"] = map[string]float64{"MXN": 20.0}

	detectionCtx := DetectionContext{
		MatchResults:  []*MatchResult{match},
		ExchangeRates: exchangeRates,
		Config:        config,
	}

	discrepancies, err := rule.Check(detectionCtx)
	require.NoError(t, err)
	require.Len(t, discrepancies, 1)

	disc := discrepancies[0]
	assert.Equal(t, discrepancy.TypeCurrencyMismatch, disc.Type)
	assert.Equal(t, discrepancy.RootCauseExchangeRate, disc.RootCause)
	assert.NotNil(t, disc.TransactionID)
	assert.NotNil(t, disc.SettlementID)
	assert.Contains(t, disc.Description, "Currency conversion rate differs")
}

func TestPartialRefundRule(t *testing.T) {
	config := DefaultDetectionConfig()
	rule := NewPartialRefundRule(config)

	now := time.Now()

	// Original purchase: $100
	purchaseAmount, _ := money.NewMoneyFromFloat(100.00, "USD")
	purchase, _ := transaction.NewTransaction("MERCH-001", "PROC-001", transaction.TypePurchase, purchaseAmount, shared.CountryUSA, "stripe")
	purchase.AuthorizationDate = now
	_ = purchase.Capture()

	// Partial refund: $30
	refundAmount, _ := money.NewMoneyFromFloat(30.00, "USD")
	refund, _ := transaction.NewTransaction("MERCH-001", "PROC-REFUND-001", transaction.TypeRefund, refundAmount, shared.CountryUSA, "stripe")
	refund.AuthorizationDate = now.Add(1 * time.Hour)
	_ = refund.Capture()

	// Settlement shows $100 instead of $70 (refund not applied)
	settlementAmount, _ := money.NewMoneyFromFloat(100.00, "USD")
	s, _ := settlement.NewSettlement("PROC-001", "stripe", settlementAmount, settlementAmount, now.Add(2*time.Hour))

	match := &MatchResult{
		Transaction: purchase,
		Settlement:  s,
		Score:       1.0,
	}

	detectionCtx := DetectionContext{
		Transactions: []*transaction.Transaction{purchase, refund},
		MatchResults: []*MatchResult{match},
		Config:       config,
	}

	discrepancies, err := rule.Check(detectionCtx)
	require.NoError(t, err)
	require.Len(t, discrepancies, 1)

	disc := discrepancies[0]
	assert.Equal(t, discrepancy.TypePartialRefund, disc.Type)
	assert.Equal(t, discrepancy.RootCauseRefundNotApplied, disc.RootCause)
	assert.NotNil(t, disc.TransactionID)
	assert.NotNil(t, disc.SettlementID)
	assert.Contains(t, disc.Description, "Partial refund not properly reflected")
}

func TestDetectionEngine_DetectDiscrepancies(t *testing.T) {
	config := DefaultDetectionConfig()
	engine := NewDetectionEngine(config)
	ctx := context.Background()

	now := time.Now()
	oldDate := now.AddDate(0, 0, -20)

	// Create test data with multiple discrepancy types

	// 1. Missing settlement
	amount1, _ := money.NewMoneyFromFloat(100.00, "USD")
	tx1, _ := transaction.NewTransaction("MERCH-001", "PROC-001", transaction.TypePurchase, amount1, shared.CountryUSA, "stripe")
	tx1.AuthorizationDate = oldDate
	_ = tx1.Capture()
	// Override CaptureDate to be old
	tx1.CaptureDate = &oldDate

	// 2. Duplicate settlement
	amount2, _ := money.NewMoneyFromFloat(200.00, "USD")
	s1, _ := settlement.NewSettlement("PROC-REF-DUP", "stripe", amount2, amount2, now)
	s2, _ := settlement.NewSettlement("PROC-REF-DUP", "stripe", amount2, amount2, now)

	// 3. Fee discrepancy
	amount3, _ := money.NewMoneyFromFloat(300.00, "USD")
	s3, _ := settlement.NewSettlement("PROC-003", "stripe", amount3, amount3, now)
	feeAmount, _ := money.NewMoneyFromFloat(10.00, "USD")
	_ = s3.AddFee(settlement.FeeTypeProcessing, feeAmount)
	incorrectNet, _ := money.NewMoneyFromFloat(285.00, "USD") // Should be 290
	s3.NetAmount = incorrectNet

	transactions := []*transaction.Transaction{tx1}
	settlements := []*settlement.Settlement{s1, s2, s3}
	matchResults := []*MatchResult{}

	result, err := engine.DetectDiscrepancies(ctx, transactions, settlements, matchResults)
	require.NoError(t, err)
	require.NotNil(t, result)

	// Should find: 1 missing settlement, 1 duplicate, 1 fee discrepancy
	assert.GreaterOrEqual(t, len(result.Discrepancies), 3)
	assert.Equal(t, 5, len(result.RulesExecuted)) // All 5 rules executed

	// Check summary
	assert.Greater(t, result.Summary[discrepancy.TypeMissingSettlement], 0)
	assert.Greater(t, result.Summary[discrepancy.TypeDuplicateSettlement], 0)
	assert.Greater(t, result.Summary[discrepancy.TypeFeeDiscrepancy], 0)
}

func TestDetectionEngine_GetRules(t *testing.T) {
	config := DefaultDetectionConfig()
	engine := NewDetectionEngine(config)

	rules := engine.GetRules()
	assert.Len(t, rules, 5)
	assert.Contains(t, rules, "MissingSettlement")
	assert.Contains(t, rules, "DuplicateSettlement")
	assert.Contains(t, rules, "CurrencyConversion")
	assert.Contains(t, rules, "FeeDiscrepancy")
	assert.Contains(t, rules, "PartialRefund")
}
