package reconciliation

import (
	"fmt"
	"time"

	"github.com/angelyuno/angel-challenge/internal/domain/discrepancy"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
)

// MissingSettlementRule detects transactions that were captured but never settled
// Severity: Based on transaction amount and age
type MissingSettlementRule struct {
	config DetectionConfig
}

func NewMissingSettlementRule(config DetectionConfig) *MissingSettlementRule {
	return &MissingSettlementRule{
		config: config,
	}
}

func (r *MissingSettlementRule) Name() string {
	return "MissingSettlement"
}

func (r *MissingSettlementRule) Severity() discrepancy.Severity {
	return discrepancy.SeverityMedium // Base severity, will be adjusted per transaction
}

func (r *MissingSettlementRule) Check(ctx DetectionContext) ([]*discrepancy.Discrepancy, error) {
	var discrepancies []*discrepancy.Discrepancy

	// Calculate the threshold date
	thresholdDate := time.Now().AddDate(0, 0, -r.config.MissingSettlementDays)

	// Check all unmatched transactions
	for _, tx := range ctx.UnmatchedTransactions {
		// Only check captured transactions or refunded transactions
		if tx.Status != transaction.StatusCaptured && tx.Status != transaction.StatusRefunded && tx.Status != transaction.StatusPartiallyRefunded {
			continue
		}

		// Get the capture date or authorization date
		checkDate := tx.AuthorizationDate
		if tx.CaptureDate != nil {
			checkDate = *tx.CaptureDate
		}

		// If transaction is older than threshold, it's missing a settlement
		if checkDate.Before(thresholdDate) {
			// Calculate severity based on amount
			daysSinceCapture := int(time.Since(checkDate).Hours() / 24)
			severity := r.calculateSeverity(tx.Amount.Amount.InexactFloat64(), daysSinceCapture)

			disc, err := discrepancy.NewDiscrepancy(
				discrepancy.TypeMissingSettlement,
				discrepancy.RootCauseMissingData,
				severity,
			)
			if err != nil {
				return nil, err
			}

			// Set references and details
			disc.SetTransactionReference(tx.ID)
			disc.SetDescription(fmt.Sprintf(
				"Transaction %s captured on %s has no settlement after %d days",
				tx.MerchantReference,
				checkDate.Format("2006-01-02"),
				daysSinceCapture,
			))

			// Set expected amount (what should have been settled)
			err = disc.SetAmountDiscrepancy(tx.Amount, tx.Amount)
			if err != nil {
				return nil, err
			}

			// Add evidence
			disc.AddEvidence("transaction_id", tx.ID.String())
			disc.AddEvidence("merchant_reference", tx.MerchantReference)
			disc.AddEvidence("processor_reference", tx.ProcessorReference)
			disc.AddEvidence("capture_date", checkDate)
			disc.AddEvidence("days_since_capture", daysSinceCapture)
			disc.AddEvidence("amount", tx.Amount.Amount.StringFixed(4))
			disc.AddEvidence("currency", tx.Currency)
			disc.AddEvidence("processor", tx.Processor)

			discrepancies = append(discrepancies, disc)
		}
	}

	return discrepancies, nil
}

// calculateSeverity determines severity based on amount and age
func (r *MissingSettlementRule) calculateSeverity(amountUSD float64, daysSinceCapture int) discrepancy.Severity {
	// Critical: >$1000 OR >30 days old
	if amountUSD >= r.config.CriticalAmountThreshold || daysSinceCapture > 30 {
		return discrepancy.SeverityCritical
	}

	// High: $100-$1000 OR 21-30 days old
	if amountUSD >= r.config.HighAmountThreshold || daysSinceCapture > 21 {
		return discrepancy.SeverityHigh
	}

	// Medium: $10-$100 OR 14-21 days old
	if amountUSD >= 10 || daysSinceCapture > 14 {
		return discrepancy.SeverityMedium
	}

	// Low: <$10 AND <14 days old
	return discrepancy.SeverityLow
}
