package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DiscrepancyHandler struct {
	// TODO: Add discrepancy use case
}

func NewDiscrepancyHandler() *DiscrepancyHandler {
	return &DiscrepancyHandler{}
}

type DiscrepancyDetailResponse struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	RootCause   string                 `json:"root_cause"`
	Severity    string                 `json:"severity"`
	Status      string                 `json:"status"`
	Description string                 `json:"description"`
	Expected    *AmountDetail          `json:"expected_amount,omitempty"`
	Actual      *AmountDetail          `json:"actual_amount,omitempty"`
	Difference  *AmountDetail          `json:"difference,omitempty"`
	DiffPercent float64                `json:"difference_percent"`
	Evidence    map[string]interface{} `json:"evidence"`
	DetectedAt  string                 `json:"detected_at"`
}

type AmountDetail struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

type ListDiscrepanciesRequest struct {
	Status       string  `form:"status"`        // Filter by status
	Severity     string  `form:"severity"`      // Filter by severity
	Type         string  `form:"type"`          // Filter by type
	ThresholdUSD float64 `form:"threshold_usd"` // Min amount threshold
	Limit        int     `form:"limit"`
}

func (h *DiscrepancyHandler) ListDiscrepancies(c *gin.Context) {
	var req ListDiscrepanciesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		req.Limit = 100 // Default
	}

	// TODO: Implement list from repository
	c.JSON(http.StatusOK, gin.H{
		"discrepancies": []interface{}{},
		"total":         0,
		"message":       "Implement ListDiscrepanciesUseCase",
	})
}

func (h *DiscrepancyHandler) GetDiscrepancy(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid discrepancy ID"})
		return
	}

	// TODO: Implement get from repository
	_ = id
	c.JSON(http.StatusOK, gin.H{
		"id":      idStr,
		"message": "Implement GetDiscrepancyUseCase",
	})
}
