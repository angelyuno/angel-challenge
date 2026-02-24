package handlers

import (
	"net/http"

	"github.com/angelyuno/angel-challenge/internal/app/usecases"
	"github.com/gin-gonic/gin"
)

type UploadHandler struct {
	bulkUploadTxUseCase         *usecases.BulkUploadTransactionsUseCase
	bulkUploadSettlementsUseCase *usecases.BulkUploadSettlementsUseCase
}

func NewUploadHandler(
	bulkUploadTxUseCase *usecases.BulkUploadTransactionsUseCase,
	bulkUploadSettlementsUseCase *usecases.BulkUploadSettlementsUseCase,
) *UploadHandler {
	return &UploadHandler{
		bulkUploadTxUseCase:         bulkUploadTxUseCase,
		bulkUploadSettlementsUseCase: bulkUploadSettlementsUseCase,
	}
}

// UploadTransactionsCSV handles bulk transaction upload
// Expected CSV format:
// merchant_reference,processor_reference,type,amount,currency,country,processor,date
// MERCH-001,PROC-001,PURCHASE,100.00,USD,USA,stripe,2024-02-24
func (h *UploadHandler) UploadTransactionsCSV(c *gin.Context) {
	// Get file from multipart form
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}
	defer file.Close()

	// Validate file extension
	if header.Filename[len(header.Filename)-4:] != ".csv" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only CSV files are supported"})
		return
	}

	// Execute bulk upload
	resp, err := h.bulkUploadTxUseCase.Execute(c.Request.Context(), file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	statusCode := http.StatusOK
	if resp.FailureCount > 0 && resp.SuccessCount == 0 {
		statusCode = http.StatusBadRequest
	} else if resp.FailureCount > 0 {
		statusCode = http.StatusMultiStatus
	}

	c.JSON(statusCode, gin.H{
		"message":         "Bulk upload completed",
		"total_records":   resp.TotalRecords,
		"success_count":   resp.SuccessCount,
		"failure_count":   resp.FailureCount,
		"errors":          resp.Errors,
		"transaction_ids": resp.TransactionIDs,
	})
}

// UploadSettlementsCSV handles bulk settlement upload
// Expected CSV format:
// processor_reference,processor,gross_amount,net_amount,currency,settlement_date,fee_type,fee_amount
// PROC-001,stripe,100.00,97.00,USD,2024-02-24,PROCESSING,3.00
func (h *UploadHandler) UploadSettlementsCSV(c *gin.Context) {
	// Get file from multipart form
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}
	defer file.Close()

	// Validate file extension
	if len(header.Filename) < 4 || header.Filename[len(header.Filename)-4:] != ".csv" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only CSV files are supported"})
		return
	}

	// Execute bulk upload
	resp, err := h.bulkUploadSettlementsUseCase.Execute(c.Request.Context(), file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	statusCode := http.StatusOK
	if resp.FailureCount > 0 && resp.SuccessCount == 0 {
		statusCode = http.StatusBadRequest
	} else if resp.FailureCount > 0 {
		statusCode = http.StatusMultiStatus
	}

	c.JSON(statusCode, gin.H{
		"message":        "Bulk upload completed",
		"total_records":  resp.TotalRecords,
		"success_count":  resp.SuccessCount,
		"failure_count":  resp.FailureCount,
		"errors":         resp.Errors,
		"settlement_ids": resp.SettlementIDs,
	})
}
