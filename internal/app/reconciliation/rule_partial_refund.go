package reconciliation

import (
	"fmt"

	"github.com/angelyuno/angel-challenge/internal/domain/discrepancy"
	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
	"github.com/shopspring/decimal"
)

// PartialRefundRule detects partial refunds that are not properly reflected in settlements
// Checks if refunded amounts are properly deducted from settlement amounts
type PartialRefundRule struct {
	config DetectionConfig
}

func NewPartialRefundRule(config DetectionConfig) *PartialRefundRule {
	return &PartialRefundRule{
		config: config,
	}
}

func (r *PartialRefundRule) Name() string {
	return "PartialRefund"
}

func (r *PartialRefundRule) Severity() discrepancy.Severity {
	return discrepancy.SeverityMedium // Base severity
}

func (r *PartialRefundRule) Check(ctx DetectionContext) ([]*discrepancy.Discrepancy, error) {
	var discrepancies []*discrepancy.Discrepancy

	// Group transactions by merchant reference to find refunds
	txMap := make(map[string]*transaction.Transaction)
	refundMap := make(map[string][]*transaction.Transaction)

	for _, tx := range ctx.Transactions {
		if tx.Type == transaction.TypePurchase || tx.Type == transaction.TypeAuthorization {
			txMap[tx.MerchantReference] = tx
		} else if tx.Type == transaction.TypeRefund {
			// Associate refunds with their original transaction
			// Assuming refund has same merchant reference or a related one
			refundMap[tx.MerchantReference] = append(refundMap[tx.MerchantReference], tx)
		}
	}

	// Check each matched transaction with refunds
	for _, match := range ctx.MatchResults {
		tx := match.Transaction
		s := match.Settlement

		// Skip if no refunds for this transaction
		refunds, hasRefunds := refundMap[tx.MerchantReference]
		if !hasRefunds || len(refunds) == 0 {
			continue
		}

		// Calculate total refunded amount
		totalRefunded, err := money.Zero(tx.Currency)
		if err != nil {
			return nil, err
		}

		for _, refund := range refunds {
			// Only count captured/successful refunds
			if refund.Status == transaction.StatusCaptured || refund.Status == transaction.StatusRefunded {
				totalRefunded, err = totalRefunded.Add(refund.Amount)
				if err != nil {
					return nil, err
				}
			}
		}

		// If no refunds were captured, skip
		if totalRefunded.Amount.IsZero() {
			continue
		}

		// Expected settlement amount: original amount - refunded amount
		expectedSettlement, err := tx.Amount.Subtract(totalRefunded)
		if err != nil {
			return nil, err
		}

		// Compare with actual settlement gross amount
		difference, err := expectedSettlement.Subtract(s.GrossAmount)
		if err != nil {
			return nil, err
		}
		difference = difference.Abs()

		// Check if difference exceeds tolerance
		toleranceDecimal := decimal.NewFromFloat(r.config.RefundToleranceAmount)
		if difference.Amount.GreaterThan(toleranceDecimal) {
			// Calculate severity
			diffFloat, _ := difference.Amount.Float64()
			severity := r.calculateSeverity(diffFloat, totalRefunded.Amount.InexactFloat64())

			disc, err := discrepancy.NewDiscrepancy(
				discrepancy.TypePartialRefund,
				discrepancy.RootCauseRefundNotApplied,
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
				"Partial refund not properly reflected: Original %.2f - Refunds %.2f = Expected %.2f, but settlement shows %.2f (difference: %.2f %s)",
				tx.Amount.Amount.InexactFloat64(),
				totalRefunded.Amount.InexactFloat64(),
				expectedSettlement.Amount.InexactFloat64(),
				s.GrossAmount.Amount.InexactFloat64(),
				diffFloat,
				s.Currency,
			))

			// Set amount discrepancy
			err = disc.SetAmountDiscrepancy(expectedSettlement, s.GrossAmount)
			if err != nil {
				return nil, err
			}

			// Add evidence
			disc.AddEvidence("transaction_id", tx.ID.String())
			disc.AddEvidence("settlement_id", s.ID.String())
			disc.AddEvidence("merchant_reference", tx.MerchantReference)
			disc.AddEvidence("original_amount", tx.Amount.Amount.StringFixed(4))
			disc.AddEvidence("total_refunded", totalRefunded.Amount.StringFixed(4))
			disc.AddEvidence("expected_settlement", expectedSettlement.Amount.StringFixed(4))
			disc.AddEvidence("actual_settlement", s.GrossAmount.Amount.StringFixed(4))
			disc.AddEvidence("difference", difference.Amount.StringFixed(4))
			disc.AddEvidence("currency", s.Currency)
			disc.AddEvidence("num_refunds", len(refunds))

			// Add refund details
			var refundDetails []map[string]interface{}
			for _, refund := range refunds {
				refundDetails = append(refundDetails, map[string]interface{}{
					"refund_id":          refund.ID.String(),
					"merchant_reference": refund.MerchantReference,
					"amount":             refund.Amount.Amount.StringFixed(4),
					"status":             string(refund.Status),
					"date":               refund.AuthorizationDate,
				})
			}
			disc.AddEvidence("refund_breakdown", refundDetails)

			discrepancies = append(discrepancies, disc)
		}
	}

	return discrepancies, nil
}

// calculateSeverity determines severity based on refund amount
func (r *PartialRefundRule) calculateSeverity(diffAmount, refundAmount float64) discrepancy.Severity {
	// Calculate percentage of refund
	percentOfRefund := (diffAmount / refundAmount) * 100

	// Critical: >$1000 difference OR >50% of refund missing
	if diffAmount >= r.config.CriticalAmountThreshold || percentOfRefund > 50 {
		return discrepancy.SeverityCritical
	}

	// High: $100-$1000 difference OR 25-50% of refund missing
	if diffAmount >= r.config.HighAmountThreshold || percentOfRefund > 25 {
		return discrepancy.SeverityHigh
	}

	// Medium: $10-$100 difference OR 10-25% of refund missing
	if diffAmount >= 10 || percentOfRefund > 10 {
		return discrepancy.SeverityMedium
	}

	// Low: <$10 AND <10% of refund missing
	return discrepancy.SeverityLow
}
