package http

import (
	"github.com/angelyuno/angel-challenge/internal/infrastructure/http/handlers"
	"github.com/gin-gonic/gin"
)

type Router struct {
	transactionHandler    *handlers.TransactionHandler
	settlementHandler     *handlers.SettlementHandler
	reconciliationHandler *handlers.ReconciliationHandler
	discrepancyHandler    *handlers.DiscrepancyHandler
	uploadHandler         *handlers.UploadHandler
}

func NewRouter(
	transactionHandler *handlers.TransactionHandler,
	settlementHandler *handlers.SettlementHandler,
	reconciliationHandler *handlers.ReconciliationHandler,
	discrepancyHandler *handlers.DiscrepancyHandler,
	uploadHandler *handlers.UploadHandler,
) *Router {
	return &Router{
		transactionHandler:    transactionHandler,
		settlementHandler:     settlementHandler,
		reconciliationHandler: reconciliationHandler,
		discrepancyHandler:    discrepancyHandler,
		uploadHandler:         uploadHandler,
	}
}

func (r *Router) Setup() *gin.Engine {
	router := gin.Default()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1
	v1 := router.Group("/api/v1")
	{
		// Transactions
		transactions := v1.Group("/transactions")
		{
			transactions.POST("", r.transactionHandler.CreateTransaction)
			transactions.GET("/:id", r.transactionHandler.GetTransaction)
		}

		// Settlements
		settlements := v1.Group("/settlements")
		{
			settlements.POST("", r.settlementHandler.CreateSettlement)
		}

		// Reconciliation
		reconciliation := v1.Group("/reconciliation")
		{
			reconciliation.POST("/run", r.reconciliationHandler.RunReconciliation)
		}

		// Discrepancies
		discrepancies := v1.Group("/discrepancies")
		{
			discrepancies.GET("", r.discrepancyHandler.ListDiscrepancies)
			discrepancies.GET("/:id", r.discrepancyHandler.GetDiscrepancy)
		}

		// Bulk Upload
		upload := v1.Group("/upload")
		{
			upload.POST("/transactions", r.uploadHandler.UploadTransactionsCSV)
			upload.POST("/settlements", r.uploadHandler.UploadSettlementsCSV)
		}
	}

	return router
}
