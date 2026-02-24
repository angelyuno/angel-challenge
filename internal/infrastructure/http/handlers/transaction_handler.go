package handlers

import (
	"net/http"

	"github.com/angelyuno/angel-challenge/internal/app/usecases"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TransactionHandler struct {
	ingestUseCase *usecases.IngestTransactionUseCase
}

func NewTransactionHandler(ingestUseCase *usecases.IngestTransactionUseCase) *TransactionHandler {
	return &TransactionHandler{
		ingestUseCase: ingestUseCase,
	}
}

type CreateTransactionRequest struct {
	MerchantReference  string  `json:"merchant_reference" binding:"required"`
	ProcessorReference string  `json:"processor_reference" binding:"required"`
	Type               string  `json:"type" binding:"required"`
	Amount             float64 `json:"amount" binding:"required"`
	Currency           string  `json:"currency" binding:"required"`
	Country            string  `json:"country" binding:"required"`
	Processor          string  `json:"processor" binding:"required"`
}

type TransactionResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	var req CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.ingestUseCase.Execute(c.Request.Context(), usecases.IngestTransactionRequest{
		MerchantReference:  req.MerchantReference,
		ProcessorReference: req.ProcessorReference,
		Type:               req.Type,
		Amount:             req.Amount,
		Currency:           req.Currency,
		Country:            req.Country,
		Processor:          req.Processor,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, TransactionResponse{
		ID:     resp.TransactionID.String(),
		Status: resp.Status,
	})
}

func (h *TransactionHandler) GetTransaction(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid transaction ID"})
		return
	}

	// Get from repository via use case
	// TODO: Create GetTransactionUseCase
	_ = id
	c.JSON(http.StatusOK, gin.H{
		"id":     idStr,
		"status": "pending",
		"message": "Transaction detail endpoint - implement GetTransactionUseCase",
	})
}
