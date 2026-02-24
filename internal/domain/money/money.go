package money

import (
	"errors"
	"fmt"

	"github.com/angelyuno/angel-challenge/internal/platform/currency"
	"github.com/shopspring/decimal"
)

// Money represents a monetary amount with currency
// Uses decimal.Decimal for precision to avoid floating-point errors
type Money struct {
	Amount       decimal.Decimal
	CurrencyCode string // ISO 4217 currency code
}

// NewMoney creates a new Money instance
func NewMoney(amount decimal.Decimal, currencyCode string) (Money, error) {
	curr, err := currency.GetCurrency(currencyCode)
	if err != nil {
		return Money{}, err
	}

	return Money{
		Amount:       amount.Round(int32(curr.Decimals)),
		CurrencyCode: currencyCode,
	}, nil
}

// NewMoneyFromFloat creates Money from float64 (use with caution)
func NewMoneyFromFloat(amount float64, currencyCode string) (Money, error) {
	curr, err := currency.GetCurrency(currencyCode)
	if err != nil {
		return Money{}, err
	}

	return Money{
		Amount:       decimal.NewFromFloat(amount).Round(int32(curr.Decimals)),
		CurrencyCode: currencyCode,
	}, nil
}

// NewMoneyFromString creates Money from string amount
func NewMoneyFromString(amount string, currencyCode string) (Money, error) {
	dec, err := decimal.NewFromString(amount)
	if err != nil {
		return Money{}, fmt.Errorf("invalid amount: %w", err)
	}
	return NewMoney(dec, currencyCode)
}

// NewMoneyFromMinorUnits creates Money from minor units (e.g., cents)
func NewMoneyFromMinorUnits(amount int64, currencyCode string) (Money, error) {
	dec, err := currency.ParseAmountFromMinorUnitsToDecimal(amount, currencyCode)
	if err != nil {
		return Money{}, err
	}
	return NewMoney(dec, currencyCode)
}

// Add adds two money amounts (must be same currency)
func (m Money) Add(other Money) (Money, error) {
	if m.CurrencyCode != other.CurrencyCode {
		return Money{}, errors.New("cannot add money with different currencies")
	}

	curr, err := currency.GetCurrency(m.CurrencyCode)
	if err != nil {
		return Money{}, err
	}

	return Money{
		Amount:       m.Amount.Add(other.Amount).Round(int32(curr.Decimals)),
		CurrencyCode: m.CurrencyCode,
	}, nil
}

// Subtract subtracts two money amounts (must be same currency)
func (m Money) Subtract(other Money) (Money, error) {
	if m.CurrencyCode != other.CurrencyCode {
		return Money{}, errors.New("cannot subtract money with different currencies")
	}

	curr, err := currency.GetCurrency(m.CurrencyCode)
	if err != nil {
		return Money{}, err
	}

	return Money{
		Amount:       m.Amount.Sub(other.Amount).Round(int32(curr.Decimals)),
		CurrencyCode: m.CurrencyCode,
	}, nil
}

// Multiply multiplies money by a decimal factor
func (m Money) Multiply(factor decimal.Decimal) (Money, error) {
	curr, err := currency.GetCurrency(m.CurrencyCode)
	if err != nil {
		return Money{}, err
	}

	return Money{
		Amount:       m.Amount.Mul(factor).Round(int32(curr.Decimals)),
		CurrencyCode: m.CurrencyCode,
	}, nil
}

// Divide divides money by a decimal factor
func (m Money) Divide(divisor decimal.Decimal) (Money, error) {
	if divisor.IsZero() {
		return Money{}, errors.New("cannot divide by zero")
	}

	curr, err := currency.GetCurrency(m.CurrencyCode)
	if err != nil {
		return Money{}, err
	}

	return Money{
		Amount:       m.Amount.Div(divisor).Round(int32(curr.Decimals)),
		CurrencyCode: m.CurrencyCode,
	}, nil
}

// IsZero checks if the amount is zero
func (m Money) IsZero() bool {
	return m.Amount.IsZero()
}

// IsPositive checks if the amount is positive
func (m Money) IsPositive() bool {
	return m.Amount.IsPositive()
}

// IsNegative checks if the amount is negative
func (m Money) IsNegative() bool {
	return m.Amount.IsNegative()
}

// Abs returns the absolute value
func (m Money) Abs() Money {
	return Money{
		Amount:       m.Amount.Abs(),
		CurrencyCode: m.CurrencyCode,
	}
}

// IsWithinTolerance checks if two money amounts are within a tolerance percentage
// tolerance is expressed as a decimal (e.g., 0.05 for 5%)
func (m Money) IsWithinTolerance(other Money, tolerance decimal.Decimal) (bool, error) {
	if m.CurrencyCode != other.CurrencyCode {
		return false, errors.New("cannot compare money with different currencies")
	}

	diff := m.Amount.Sub(other.Amount).Abs()
	maxDiff := m.Amount.Abs().Mul(tolerance)

	return diff.LessThanOrEqual(maxDiff), nil
}

// Compare compares two money amounts
// Returns: -1 if m < other, 0 if m == other, 1 if m > other
func (m Money) Compare(other Money) (int, error) {
	if m.CurrencyCode != other.CurrencyCode {
		return 0, errors.New("cannot compare money with different currencies")
	}
	return m.Amount.Cmp(other.Amount), nil
}

// Equals checks if two money amounts are equal
func (m Money) Equals(other Money) bool {
	return m.CurrencyCode == other.CurrencyCode && m.Amount.Equal(other.Amount)
}

// String returns a string representation of the money
func (m Money) String() string {
	curr, err := currency.GetCurrency(m.CurrencyCode)
	if err != nil {
		return fmt.Sprintf("%s %s", m.Amount.String(), m.CurrencyCode)
	}
	return fmt.Sprintf("%s %s", m.Amount.StringFixed(int32(curr.Decimals)), m.CurrencyCode)
}

// ToMinorUnits converts the money amount to minor units (e.g., cents)
func (m Money) ToMinorUnits() (int64, error) {
	return currency.ParseAmountFromDecimalToMinorUnits(m.Amount, m.CurrencyCode)
}

// GetCurrency returns the currency information
func (m Money) GetCurrency() (currency.Currency, error) {
	return currency.GetCurrency(m.CurrencyCode)
}

// IsValidCurrency checks if a currency code is valid
func IsValidCurrency(currencyCode string) bool {
	_, err := currency.GetCurrency(currencyCode)
	return err == nil
}

// Zero returns a zero money amount in the given currency
func Zero(currencyCode string) (Money, error) {
	return NewMoney(decimal.Zero, currencyCode)
}
