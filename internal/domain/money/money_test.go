package money

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMoney(t *testing.T) {
	amount := decimal.NewFromFloat(100.50)
	m, err := NewMoney(amount, "USD")
	require.NoError(t, err)

	assert.Equal(t, "100.50", m.Amount.StringFixed(2))
	assert.Equal(t, "USD", m.CurrencyCode)
}

func TestNewMoneyInvalidCurrency(t *testing.T) {
	amount := decimal.NewFromFloat(100.50)
	_, err := NewMoney(amount, "INVALID")
	assert.Error(t, err)
}

func TestMoneyOperations(t *testing.T) {
	m1, _ := NewMoneyFromFloat(100.00, "USD")
	m2, _ := NewMoneyFromFloat(50.00, "USD")

	// Add
	sum, err := m1.Add(m2)
	require.NoError(t, err)
	assert.Equal(t, "150.00", sum.Amount.StringFixed(2))

	// Subtract
	diff, err := m1.Subtract(m2)
	require.NoError(t, err)
	assert.Equal(t, "50.00", diff.Amount.StringFixed(2))

	// Multiply
	prod, err := m1.Multiply(decimal.NewFromFloat(2))
	require.NoError(t, err)
	assert.Equal(t, "200.00", prod.Amount.StringFixed(2))

	// Divide
	quot, err := m1.Divide(decimal.NewFromFloat(2))
	require.NoError(t, err)
	assert.Equal(t, "50.00", quot.Amount.StringFixed(2))
}

func TestMoneyWithDifferentCurrencies(t *testing.T) {
	m1, _ := NewMoneyFromFloat(100.00, "USD")
	m2, _ := NewMoneyFromFloat(100.00, "MXN")

	_, err := m1.Add(m2)
	assert.Error(t, err, "Should not add different currencies")
}

func TestMinorUnits(t *testing.T) {
	// BRL with 2 decimals
	m, _ := NewMoneyFromFloat(125.87, "BRL")
	minorUnits, err := m.ToMinorUnits()
	require.NoError(t, err)
	assert.Equal(t, int64(12587), minorUnits)

	// Create from minor units
	m2, err := NewMoneyFromMinorUnits(12587, "BRL")
	require.NoError(t, err)
	assert.Equal(t, "125.87", m2.Amount.StringFixed(2))
}

func TestIsValidCurrency(t *testing.T) {
	assert.True(t, IsValidCurrency("USD"))
	assert.True(t, IsValidCurrency("MXN"))
	assert.True(t, IsValidCurrency("EUR"))
	assert.False(t, IsValidCurrency("INVALID"))
}
