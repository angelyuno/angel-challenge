package money

import (
	"errors"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// ExchangeRate represents a conversion rate between two currencies
type ExchangeRate struct {
	FromCurrency string
	ToCurrency   string
	Rate         decimal.Decimal
	Timestamp    time.Time
}

// NewExchangeRate creates a new ExchangeRate
func NewExchangeRate(from, to string, rate decimal.Decimal, timestamp time.Time) (ExchangeRate, error) {
	if !IsValidCurrency(from) {
		return ExchangeRate{}, fmt.Errorf("invalid from currency: %s", from)
	}
	if !IsValidCurrency(to) {
		return ExchangeRate{}, fmt.Errorf("invalid to currency: %s", to)
	}
	if rate.LessThanOrEqual(decimal.Zero) {
		return ExchangeRate{}, errors.New("exchange rate must be positive")
	}
	if from == to {
		return ExchangeRate{}, errors.New("from and to currencies cannot be the same")
	}

	return ExchangeRate{
		FromCurrency: from,
		ToCurrency:   to,
		Rate:         rate.Round(6), // 6 decimal places for exchange rates
		Timestamp:    timestamp,
	}, nil
}

// Convert converts money from one currency to another using this exchange rate
func (e ExchangeRate) Convert(m Money) (Money, error) {
	if m.CurrencyCode != e.FromCurrency {
		return Money{}, fmt.Errorf("money currency %s does not match exchange rate from currency %s", m.CurrencyCode, e.FromCurrency)
	}

	convertedAmount := m.Amount.Mul(e.Rate)
	return NewMoney(convertedAmount, e.ToCurrency)
}

// Inverse returns the inverse exchange rate (e.g., USD->MXN becomes MXN->USD)
func (e ExchangeRate) Inverse() ExchangeRate {
	return ExchangeRate{
		FromCurrency: e.ToCurrency,
		ToCurrency:   e.FromCurrency,
		Rate:         decimal.NewFromInt(1).Div(e.Rate).Round(6),
		Timestamp:    e.Timestamp,
	}
}

// IsExpired checks if the exchange rate is older than the given duration
func (e ExchangeRate) IsExpired(maxAge time.Duration) bool {
	return time.Since(e.Timestamp) > maxAge
}

// DifferencePercentage calculates the percentage difference between two exchange rates
// Returns the absolute percentage difference
func (e ExchangeRate) DifferencePercentage(other ExchangeRate) (decimal.Decimal, error) {
	if e.FromCurrency != other.FromCurrency || e.ToCurrency != other.ToCurrency {
		return decimal.Zero, errors.New("exchange rates must be for the same currency pair")
	}

	diff := e.Rate.Sub(other.Rate).Abs()
	percentage := diff.Div(other.Rate).Mul(decimal.NewFromInt(100))
	return percentage.Round(2), nil
}

// String returns a string representation of the exchange rate
func (e ExchangeRate) String() string {
	return fmt.Sprintf("%s/%s: %s (at %s)", e.FromCurrency, e.ToCurrency, e.Rate.StringFixed(6), e.Timestamp.Format(time.RFC3339))
}
