package reconciliation

import (
	"fmt"

	"github.com/angelyuno/angel-challenge/internal/domain/discrepancy"
	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/angelyuno/angel-challenge/internal/domain/settlement"
)

// DuplicateSettlementRule detects settlements that appear multiple times for the same transaction
// Severity: Always CRITICAL (potential double-payment)
type DuplicateSettlementRule struct {
	config DetectionConfig
}

func NewDuplicateSettlementRule(config DetectionConfig) *DuplicateSettlementRule {
	return &DuplicateSettlementRule{
		config: config,
	}
}

func (r *DuplicateSettlementRule) Name() string {
	return "DuplicateSettlement"
}

func (r *DuplicateSettlementRule) Severity() discrepancy.Severity {
	return discrepancy.SeverityCritical
}

func (r *DuplicateSettlementRule) Check(ctx DetectionContext) ([]*discrepancy.Discrepancy, error) {
	var discrepancies []*discrepancy.Discrepancy

	// Group settlements by processor reference
	refMap := make(map[string][]*settlement.Settlement)
	for _, s := range ctx.Settlements {
		if s.ProcessorReference != "" {
			refMap[s.ProcessorReference] = append(refMap[s.ProcessorReference], s)
		}
	}

	// Check for duplicates
	for ref, settlements := range refMap {
		if len(settlements) <= 1 {
			continue
		}

		// Found duplicates - create discrepancy for each duplicate beyond the first
		for i := 1; i < len(settlements); i++ {
			s := settlements[i]
			firstSettlement := settlements[0]

			disc, err := discrepancy.NewDiscrepancy(
				discrepancy.TypeDuplicateSettlement,
				discrepancy.RootCauseDuplicateData,
				discrepancy.SeverityCritical, // Always critical
			)
			if err != nil {
				return nil, err
			}

			// Set settlement reference
			disc.SetSettlementReference(s.ID)

			// Description
			disc.SetDescription(fmt.Sprintf(
				"Settlement %s is a duplicate of %s (reference: %s). Found %d total settlements with same reference.",
				s.ID.String(),
				firstSettlement.ID.String(),
				ref,
				len(settlements),
			))

			// Set amount discrepancy (duplicate amount)
			zeroAmount, err := money.Zero(s.Currency)
			if err != nil {
				return nil, err
			}
			err = disc.SetAmountDiscrepancy(zeroAmount, s.GrossAmount)
			if err != nil {
				return nil, err
			}

			// Add evidence
			disc.AddEvidence("settlement_id", s.ID.String())
			disc.AddEvidence("duplicate_of", firstSettlement.ID.String())
			disc.AddEvidence("processor_reference", ref)
			disc.AddEvidence("total_duplicates", len(settlements))
			disc.AddEvidence("duplicate_number", i+1)
			disc.AddEvidence("settlement_date", s.SettlementDate)
			disc.AddEvidence("first_settlement_date", firstSettlement.SettlementDate)
			disc.AddEvidence("gross_amount", s.GrossAmount.Amount.StringFixed(4))
			disc.AddEvidence("net_amount", s.NetAmount.Amount.StringFixed(4))
			disc.AddEvidence("currency", s.Currency)
			disc.AddEvidence("processor", s.Processor)

			// Add all duplicate settlement IDs to evidence
			var duplicateIDs []string
			for _, ds := range settlements {
				duplicateIDs = append(duplicateIDs, ds.ID.String())
			}
			disc.AddEvidence("all_duplicate_ids", duplicateIDs)

			discrepancies = append(discrepancies, disc)
		}
	}

	return discrepancies, nil
}
