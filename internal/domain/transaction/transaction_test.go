package transaction

import (
	"testing"

	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/angelyuno/angel-challenge/internal/domain/shared"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTransaction(t *testing.T) {
	amount, _ := money.NewMoneyFromFloat(100.00, "USD")

	tx, err := NewTransaction(
		"MERCH-001",
		"PROC-001",
		TypePurchase,
		amount,
		shared.CountryMexico,
		"stripe",
	)

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, tx.ID)
	assert.Equal(t, "MERCH-001", tx.MerchantReference)
	assert.Equal(t, StatusPending, tx.Status)
	assert.Equal(t, ReconciliationUnmatched, tx.ReconciliationState)
}

func TestTransactionStateTransitions(t *testing.T) {
	amount, _ := money.NewMoneyFromFloat(100.00, "USD")
	tx, err := NewTransaction("MERCH-001", "PROC-001", TypeAuthorization, amount, shared.CountryUSA, "stripe")
	require.NoError(t, err)

	// Pending -> Authorized
	err = tx.Authorize()
	assert.NoError(t, err)
	assert.Equal(t, StatusAuthorized, tx.Status)

	// Authorized -> Captured
	err = tx.Capture()
	assert.NoError(t, err)
	assert.Equal(t, StatusCaptured, tx.Status)
	assert.NotNil(t, tx.CaptureDate)
}

func TestTransactionRefund(t *testing.T) {
	amount, _ := money.NewMoneyFromFloat(100.00, "USD")
	tx, err := NewTransaction("MERCH-001", "PROC-001", TypePurchase, amount, shared.CountryUSA, "stripe")
	require.NoError(t, err)

	err = tx.Capture()
	require.NoError(t, err)

	// Full refund
	err = tx.Refund(amount)
	assert.NoError(t, err)
	assert.Equal(t, StatusRefunded, tx.Status)
}

func TestTransactionReconciliation(t *testing.T) {
	amount, _ := money.NewMoneyFromFloat(100.00, "USD")
	tx, err := NewTransaction("MERCH-001", "PROC-001", TypePurchase, amount, shared.CountryUSA, "stripe")
	require.NoError(t, err)

	settlementID := uuid.New()

	err = tx.MarkAsMatched(settlementID)
	assert.NoError(t, err)
	assert.Equal(t, ReconciliationMatched, tx.ReconciliationState)
	assert.Equal(t, settlementID, *tx.SettlementID)
}

func TestTransactionCalculateExpectedNetAmount(t *testing.T) {
	amount, _ := money.NewMoneyFromFloat(100.00, "USD")
	tx, err := NewTransaction("MERCH-001", "PROC-001", TypePurchase, amount, shared.CountryUSA, "stripe")
	require.NoError(t, err)

	feePercentage := decimal.NewFromFloat(2.9)
	netAmount, err := tx.CalculateExpectedNetAmount(feePercentage)
	require.NoError(t, err)

	assert.Equal(t, "97.10", netAmount.Amount.StringFixed(2))
}
