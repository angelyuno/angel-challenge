package services

import (
	"context"
	"time"

	"github.com/angelyuno/angel-challenge/internal/domain/money"
)

// CurrencyService provides currency conversion services
type CurrencyService interface {
	// GetExchangeRate gets the exchange rate from one currency to another
	GetExchangeRate(ctx context.Context, from, to string, date time.Time) (*money.ExchangeRate, error)

	// Convert converts money from one currency to another
	Convert(ctx context.Context, amount money.Money, toCurrency string, date time.Time) (money.Money, error)

	// GetSupportedCurrencies returns all supported currency codes
	GetSupportedCurrencies() []string
}
