package reconciliation

import (
	"fmt"

	"github.com/angelyuno/angel-challenge/internal/domain/discrepancy"
	"github.com/shopspring/decimal"
)

// FeeDiscrepancyRule detects discrepancies in fee calculations
// Checks if the net amount differs from gross amount minus fees as expected
type FeeDiscrepancyRule struct {
	config DetectionConfig
}

func NewFeeDiscrepancyRule(config DetectionConfig) *FeeDiscrepancyRule {
	return &FeeDiscrepancyRule{
		config: config,
	}
}

func (r *FeeDiscrepancyRule) Name() string {
	return "FeeDiscrepancy"
}

func (r *FeeDiscrepancyRule) Severity() discrepancy.Severity {
	return discrepancy.SeverityMedium // Base severity
}

func (r *FeeDiscrepancyRule) Check(ctx DetectionContext) ([]*discrepancy.Discrepancy, error) {
	var discrepancies []*discrepancy.Discrepancy

	// Check all settlements
	for _, s := range ctx.Settlements {
		// Calculate expected net amount: gross - fees
		totalFees, err := s.TotalFees()
		if err != nil {
			return nil, err
		}

		expectedNetAmount, err := s.GrossAmount.Subtract(totalFees)
		if err != nil {
			return nil, err
		}

		// Calculate difference between expected and actual net amount
		difference, err := expectedNetAmount.Subtract(s.NetAmount)
		if err != nil {
			return nil, err
		}
		difference = difference.Abs()

		// Check if difference exceeds tolerance
		toleranceDecimal := decimal.NewFromFloat(r.config.FeeToleranceAmount)
		if difference.Amount.GreaterThan(toleranceDecimal) {
			// Calculate severity
			diffFloat, _ := difference.Amount.Float64()
			severity := r.calculateSeverity(diffFloat, s.GrossAmount.Amount.InexactFloat64())

			disc, err := discrepancy.NewDiscrepancy(
				discrepancy.TypeFeeDiscrepancy,
				discrepancy.RootCauseFeeCalculation,
				severity,
			)
			if err != nil {
				return nil, err
			}

			// Set settlement reference
			disc.SetSettlementReference(s.ID)

			// Description
			totalFeesAmount, _ := totalFees.Amount.Float64()
			expectedNetFloat, _ := expectedNetAmount.Amount.Float64()
			actualNetFloat, _ := s.NetAmount.Amount.Float64()

			disc.SetDescription(fmt.Sprintf(
				"Fee calculation discrepancy: Gross %.2f - Fees %.2f = Expected %.2f, but actual net is %.2f (difference: %.2f %s)",
				s.GrossAmount.Amount.InexactFloat64(),
				totalFeesAmount,
				expectedNetFloat,
				actualNetFloat,
				diffFloat,
				s.Currency,
			))

			// Set amount discrepancy
			err = disc.SetAmountDiscrepancy(expectedNetAmount, s.NetAmount)
			if err != nil {
				return nil, err
			}

			// Add evidence
			disc.AddEvidence("settlement_id", s.ID.String())
			disc.AddEvidence("processor_reference", s.ProcessorReference)
			disc.AddEvidence("gross_amount", s.GrossAmount.Amount.StringFixed(4))
			disc.AddEvidence("net_amount", s.NetAmount.Amount.StringFixed(4))
			disc.AddEvidence("expected_net_amount", expectedNetAmount.Amount.StringFixed(4))
			disc.AddEvidence("total_fees", totalFees.Amount.StringFixed(4))
			disc.AddEvidence("difference", difference.Amount.StringFixed(4))
			disc.AddEvidence("currency", s.Currency)
			disc.AddEvidence("processor", s.Processor)
			disc.AddEvidence("settlement_date", s.SettlementDate)

			// Add individual fee details
			if len(s.Fees) > 0 {
				var feeDetails []map[string]interface{}
				for _, fee := range s.Fees {
					feeDetails = append(feeDetails, map[string]interface{}{
						"type":   string(fee.Type),
						"amount": fee.Amount.Amount.StringFixed(4),
					})
				}
				disc.AddEvidence("fee_breakdown", feeDetails)
			}

			discrepancies = append(discrepancies, disc)
		}
	}

	return discrepancies, nil
}

// calculateSeverity determines severity based on amount difference
func (r *FeeDiscrepancyRule) calculateSeverity(diffAmount, grossAmount float64) discrepancy.Severity {
	// Calculate percentage of gross
	percentOfGross := (diffAmount / grossAmount) * 100

	// Critical: >$1000 difference OR >10% of gross
	if diffAmount >= r.config.CriticalAmountThreshold || percentOfGross > 10 {
		return discrepancy.SeverityCritical
	}

	// High: $100-$1000 difference OR 5-10% of gross
	if diffAmount >= r.config.HighAmountThreshold || percentOfGross > 5 {
		return discrepancy.SeverityHigh
	}

	// Medium: $10-$100 difference OR 2-5% of gross
	if diffAmount >= 10 || percentOfGross > 2 {
		return discrepancy.SeverityMedium
	}

	// Low: <$10 AND <2% of gross
	return discrepancy.SeverityLow
}
