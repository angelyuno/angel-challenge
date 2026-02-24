package handlers

import (
	"net/http"

	"github.com/angelyuno/angel-challenge/internal/app/usecases"
	"github.com/gin-gonic/gin"
)

type ReconciliationHandler struct {
	reconciliationUseCase *usecases.ReconciliationUseCase
}

func NewReconciliationHandler(reconciliationUseCase *usecases.ReconciliationUseCase) *ReconciliationHandler {
	return &ReconciliationHandler{
		reconciliationUseCase: reconciliationUseCase,
	}
}

type ReconciliationRequest struct {
	Limit              int     `json:"limit"`
	ThresholdUSD       float64 `json:"threshold_usd"`        // Threshold for flagging (default: $5)
	IncludeAllMatches  bool    `json:"include_all_matches"`  // Include all matches or only flagged
}

type ReconciliationResponse struct {
	// Summary totals
	TotalTransactions     int     `json:"total_transactions"`
	TotalSettlements      int     `json:"total_settlements"`
	MatchedCount          int     `json:"matched_count"`
	UnmatchedTxCount      int     `json:"unmatched_tx_count"`
	UnmatchedStCount      int     `json:"unmatched_st_count"`

	// Financial summary (all in USD)
	TotalExpectedUSD      float64 `json:"total_expected_usd"`
	TotalActualUSD        float64 `json:"total_actual_usd"`
	TotalDiscrepancyUSD   float64 `json:"total_discrepancy_usd"`

	// Discrepancies
	Discrepancies         []DiscrepancySummary `json:"discrepancies"`
	FlaggedDiscrepancies  []DiscrepancySummary `json:"flagged_discrepancies"` // Above threshold
	DiscrepancyTotals     map[string]int       `json:"discrepancy_totals"`
	SeverityTotals        map[string]int       `json:"severity_totals"`

	// Configuration
	ThresholdApplied      float64 `json:"threshold_applied_usd"`
}

type DiscrepancySummary struct {
	Type        string  `json:"type"`
	Severity    string  `json:"severity"`
	Description string  `json:"description"`
	Amount      float64 `json:"amount,omitempty"`
}

func (h *ReconciliationHandler) RunReconciliation(c *gin.Context) {
	var req ReconciliationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req.Limit = 1000 // Default
	}

	// Set default threshold if not provided
	if req.ThresholdUSD == 0 {
		req.ThresholdUSD = 5.0 // Default $5 USD
	}

	resp, err := h.reconciliationUseCase.Execute(c.Request.Context(), usecases.ReconciliationRequest{
		Limit: req.Limit,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Calculate totals (simplified - assumes USD for now)
	var totalExpected, totalActual float64
	for _, match := range resp.MatchResults {
		if match.Transaction != nil {
			amt, _ := match.Transaction.Amount.Amount.Float64()
			totalExpected += amt
		}
		if match.Settlement != nil {
			amt, _ := match.Settlement.GrossAmount.Amount.Float64()
			totalActual += amt
		}
	}

	// Convert discrepancies and apply threshold filtering
	var allDiscrepancies []DiscrepancySummary
	var flaggedDiscrepancies []DiscrepancySummary

	for _, d := range resp.DetectionResults.Discrepancies {
		summary := DiscrepancySummary{
			Type:        string(d.Type),
			Severity:    string(d.Severity),
			Description: d.Description,
		}

		var amount float64
		if d.Difference != nil {
			amount, _ = d.Difference.Amount.Float64()
			summary.Amount = amount
		}

		allDiscrepancies = append(allDiscrepancies, summary)

		// Flag if above threshold
		if amount >= req.ThresholdUSD {
			flaggedDiscrepancies = append(flaggedDiscrepancies, summary)
		}
	}

	// Convert summary maps
	discTotals := make(map[string]int)
	for k, v := range resp.DetectionResults.Summary {
		discTotals[string(k)] = v
	}

	sevTotals := make(map[string]int)
	for k, v := range resp.DetectionResults.SeveritySummary {
		sevTotals[string(k)] = v
	}

	response := ReconciliationResponse{
		TotalTransactions:    resp.TotalTransactions,
		TotalSettlements:     resp.TotalSettlements,
		MatchedCount:         resp.MatchedCount,
		UnmatchedTxCount:     resp.UnmatchedTxCount,
		UnmatchedStCount:     resp.UnmatchedStCount,
		TotalExpectedUSD:     totalExpected,
		TotalActualUSD:       totalActual,
		TotalDiscrepancyUSD:  resp.DetectionResults.TotalImpact,
		Discrepancies:        allDiscrepancies,
		FlaggedDiscrepancies: flaggedDiscrepancies,
		DiscrepancyTotals:    discTotals,
		SeverityTotals:       sevTotals,
		ThresholdApplied:     req.ThresholdUSD,
	}

	c.JSON(http.StatusOK, response)
}
