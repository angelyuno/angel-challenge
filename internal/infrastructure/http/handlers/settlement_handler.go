package handlers

import (
	"net/http"
	"time"

	"github.com/angelyuno/angel-challenge/internal/app/usecases"
	"github.com/gin-gonic/gin"
)

type SettlementHandler struct {
	ingestUseCase *usecases.IngestSettlementUseCase
}

func NewSettlementHandler(ingestUseCase *usecases.IngestSettlementUseCase) *SettlementHandler {
	return &SettlementHandler{
		ingestUseCase: ingestUseCase,
	}
}

type CreateSettlementRequest struct {
	ProcessorReference string     `json:"processor_reference" binding:"required"`
	Processor          string     `json:"processor" binding:"required"`
	GrossAmount        float64    `json:"gross_amount" binding:"required"`
	NetAmount          float64    `json:"net_amount" binding:"required"`
	Currency           string     `json:"currency" binding:"required"`
	SettlementDate     time.Time  `json:"settlement_date" binding:"required"`
	Fees               []FeeInput `json:"fees"`
}

type FeeInput struct {
	Type   string  `json:"type" binding:"required"`
	Amount float64 `json:"amount" binding:"required"`
}

type SettlementResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func (h *SettlementHandler) CreateSettlement(c *gin.Context) {
	var req CreateSettlementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fees := make([]usecases.FeeInput, len(req.Fees))
	for i, f := range req.Fees {
		fees[i] = usecases.FeeInput{
			Type:   f.Type,
			Amount: f.Amount,
		}
	}

	resp, err := h.ingestUseCase.Execute(c.Request.Context(), usecases.IngestSettlementRequest{
		ProcessorReference: req.ProcessorReference,
		Processor:          req.Processor,
		GrossAmount:        req.GrossAmount,
		NetAmount:          req.NetAmount,
		Currency:           req.Currency,
		SettlementDate:     req.SettlementDate,
		Fees:               fees,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, SettlementResponse{
		ID:     resp.SettlementID.String(),
		Status: resp.Status,
	})
}
