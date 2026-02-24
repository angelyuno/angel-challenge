package currency

import (
	"context"
	"fmt"
	"time"

	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/shopspring/decimal"
)

// ExchangeRateService implements currency conversion with caching
type ExchangeRateService struct {
	// Static rates for demo - in production would use external API
	rates map[string]map[string]decimal.Decimal
}

func NewExchangeRateService() *ExchangeRateService {
	// Initialize with approximate rates (USD as base)
	return &ExchangeRateService{
		rates: map[string]map[string]decimal.Decimal{
			"USD": {
				"MXN": decimal.NewFromFloat(20.0),
				"BRL": decimal.NewFromFloat(5.0),
				"COP": decimal.NewFromFloat(4000.0),
				"ARS": decimal.NewFromFloat(350.0),
				"CLP": decimal.NewFromFloat(900.0),
				"PEN": decimal.NewFromFloat(3.7),
			},
			"MXN": {
				"USD": decimal.NewFromFloat(0.05),
			},
			"BRL": {
				"USD": decimal.NewFromFloat(0.20),
			},
			"COP": {
				"USD": decimal.NewFromFloat(0.00025),
			},
		},
	}
}

func (s *ExchangeRateService) GetExchangeRate(ctx context.Context, from, to string, date time.Time) (*money.ExchangeRate, error) {
	if from == to {
		return &money.ExchangeRate{
			FromCurrency: from,
			ToCurrency:   to,
			Rate:         decimal.NewFromInt(1),
			Timestamp:    time.Now(),
		}, nil
	}

	if rates, ok := s.rates[from]; ok {
		if rate, ok := rates[to]; ok {
			return &money.ExchangeRate{
				FromCurrency: from,
				ToCurrency:   to,
				Rate:         rate,
				Timestamp:    date,
			}, nil
		}
	}

	return nil, fmt.Errorf("exchange rate not found for %s to %s", from, to)
}

func (s *ExchangeRateService) Convert(ctx context.Context, amount money.Money, toCurrency string, date time.Time) (money.Money, error) {
	if amount.CurrencyCode == toCurrency {
		return amount, nil
	}

	rate, err := s.GetExchangeRate(ctx, amount.CurrencyCode, toCurrency, date)
	if err != nil {
		return money.Money{}, err
	}

	convertedAmount := amount.Amount.Mul(rate.Rate)
	return money.NewMoney(convertedAmount, toCurrency)
}

func (s *ExchangeRateService) GetSupportedCurrencies() []string {
	return []string{"USD", "MXN", "BRL", "COP", "ARS", "CLP", "PEN"}
}
