package money

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewExchangeRate(t *testing.T) {
	rate := decimal.NewFromFloat(20.5)
	now := time.Now()

	er, err := NewExchangeRate("USD", "MXN", rate, now)
	require.NoError(t, err)
	assert.Equal(t, "USD", er.FromCurrency)
	assert.Equal(t, "MXN", er.ToCurrency)
	assert.Equal(t, "20.500000", er.Rate.StringFixed(6))
}

func TestExchangeRateConvert(t *testing.T) {
	rate := decimal.NewFromFloat(20.5)
	er, err := NewExchangeRate("USD", "MXN", rate, time.Now())
	require.NoError(t, err)

	usd, _ := NewMoneyFromFloat(100.00, "USD")
	mxn, err := er.Convert(usd)
	require.NoError(t, err)

	assert.Equal(t, "MXN", mxn.CurrencyCode)
	assert.Equal(t, "2050.00", mxn.Amount.StringFixed(2))
}

func TestExchangeRateInverse(t *testing.T) {
	rate := decimal.NewFromFloat(20.0)
	er, err := NewExchangeRate("USD", "MXN", rate, time.Now())
	require.NoError(t, err)

	inverse := er.Inverse()
	assert.Equal(t, "MXN", inverse.FromCurrency)
	assert.Equal(t, "USD", inverse.ToCurrency)
	assert.Equal(t, "0.050000", inverse.Rate.StringFixed(6))
}

func TestExchangeRateDifferencePercentage(t *testing.T) {
	now := time.Now()

	expected, err := NewExchangeRate("USD", "MXN", decimal.NewFromFloat(20.0), now)
	require.NoError(t, err)

	actual, err := NewExchangeRate("USD", "MXN", decimal.NewFromFloat(20.5), now)
	require.NoError(t, err)

	diff, err := actual.DifferencePercentage(expected)
	require.NoError(t, err)
	assert.Equal(t, "2.50", diff.StringFixed(2))
}
