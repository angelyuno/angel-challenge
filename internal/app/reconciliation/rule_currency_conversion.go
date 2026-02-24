package reconciliation

import (
	"fmt"

	"github.com/angelyuno/angel-challenge/internal/domain/discrepancy"
	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/shopspring/decimal"
)

// CurrencyConversionRule detects discrepancies in currency conversion rates
// Checks if the settlement amount differs from expected due to exchange rate issues
type CurrencyConversionRule struct {
	config DetectionConfig
}

func NewCurrencyConversionRule(config DetectionConfig) *CurrencyConversionRule {
	return &CurrencyConversionRule{
		config: config,
	}
}

func (r *CurrencyConversionRule) Name() string {
	return "CurrencyConversion"
}

func (r *CurrencyConversionRule) Severity() discrepancy.Severity {
	return discrepancy.SeverityMedium // Base severity
}

func (r *CurrencyConversionRule) Check(ctx DetectionContext) ([]*discrepancy.Discrepancy, error) {
	var discrepancies []*discrepancy.Discrepancy

	// Check all matched transactions where currencies differ
	for _, match := range ctx.MatchResults {
		tx := match.Transaction
		s := match.Settlement

		// Skip if same currency
		if tx.Currency == s.Currency {
			continue
		}

		// Get expected exchange rate from context (if available)
		var expectedRate float64
		if rates, ok := ctx.ExchangeRates[tx.Currency]; ok {
			if rate, ok := rates[s.Currency]; ok {
				expectedRate = rate
			}
		}

		// If no exchange rate available, skip (can't validate)
		if expectedRate == 0 {
			continue
		}

		// Calculate expected settlement amount
		expectedAmount := tx.Amount.Amount.Mul(decimal.NewFromFloat(expectedRate))

		// Calculate actual rate used
		actualRate := s.GrossAmount.Amount.Div(tx.Amount.Amount)

		// Calculate percentage difference in rates
		rateDiff := actualRate.Sub(decimal.NewFromFloat(expectedRate)).Abs()
		rateDiffPercent := rateDiff.Div(decimal.NewFromFloat(expectedRate)).Mul(decimal.NewFromInt(100))

		// Check if difference exceeds tolerance
		if rateDiffPercent.GreaterThan(decimal.NewFromFloat(r.config.CurrencyTolerancePercent)) {
			// Calculate amount difference
			amountDiff := s.GrossAmount.Amount.Sub(expectedAmount).Abs()

			// Calculate severity
			diffFloat, _ := amountDiff.Float64()
			rateDiffFloat, _ := rateDiffPercent.Float64()
			severity := r.calculateSeverity(diffFloat, rateDiffFloat)

			disc, err := discrepancy.NewDiscrepancy(
				discrepancy.TypeCurrencyMismatch,
				discrepancy.RootCauseExchangeRate,
				severity,
			)
			if err != nil {
				return nil, err
			}

			// Set references
			disc.SetTransactionReference(tx.ID)
			disc.SetSettlementReference(s.ID)

			// Description
			disc.SetDescription(fmt.Sprintf(
				"Currency conversion rate differs by %.2f%%. Expected rate: %.4f, Actual rate: %s (%s to %s)",
				rateDiffFloat,
				expectedRate,
				actualRate.StringFixed(4),
				tx.Currency,
				s.Currency,
			))

			// Set amount discrepancy
			expectedMoney, err := money.NewMoney(expectedAmount, s.Currency)
			if err != nil {
				return nil, err
			}
			err = disc.SetAmountDiscrepancy(expectedMoney, s.GrossAmount)
			if err != nil {
				return nil, err
			}

			// Add evidence
			disc.AddEvidence("transaction_id", tx.ID.String())
			disc.AddEvidence("settlement_id", s.ID.String())
			disc.AddEvidence("from_currency", tx.Currency)
			disc.AddEvidence("to_currency", s.Currency)
			disc.AddEvidence("transaction_amount", tx.Amount.Amount.StringFixed(4))
			disc.AddEvidence("settlement_amount", s.GrossAmount.Amount.StringFixed(4))
			disc.AddEvidence("expected_rate", expectedRate)
			disc.AddEvidence("actual_rate", actualRate.StringFixed(4))
			disc.AddEvidence("rate_difference_percent", rateDiffFloat)
			disc.AddEvidence("amount_difference", amountDiff.StringFixed(4))
			disc.AddEvidence("transaction_date", tx.AuthorizationDate)
			disc.AddEvidence("settlement_date", s.SettlementDate)

			discrepancies = append(discrepancies, disc)
		}
	}

	return discrepancies, nil
}

// calculateSeverity determines severity based on amount difference and rate difference
func (r *CurrencyConversionRule) calculateSeverity(amountDiff, rateDiffPercent float64) discrepancy.Severity {
	// Critical: >$1000 difference OR >10% rate difference
	if amountDiff >= r.config.CriticalAmountThreshold || rateDiffPercent > 10 {
		return discrepancy.SeverityCritical
	}

	// High: $100-$1000 difference OR 5-10% rate difference
	if amountDiff >= r.config.HighAmountThreshold || rateDiffPercent > 5 {
		return discrepancy.SeverityHigh
	}

	// Medium: $10-$100 difference OR 2-5% rate difference
	if amountDiff >= 10 || rateDiffPercent > 2 {
		return discrepancy.SeverityMedium
	}

	// Low: <$10 AND <2% rate difference
	return discrepancy.SeverityLow
}
