package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/angelyuno/angel-challenge/internal/app/reconciliation"
	"github.com/angelyuno/angel-challenge/internal/app/usecases"
	"github.com/angelyuno/angel-challenge/internal/infrastructure/config"
	httpServer "github.com/angelyuno/angel-challenge/internal/infrastructure/http"
	"github.com/angelyuno/angel-challenge/internal/infrastructure/http/handlers"
	"github.com/angelyuno/angel-challenge/internal/infrastructure/persistence/postgres"
)

func main() {
	ctx := context.Background()

	// Load configuration
	cfg := config.DefaultConfig()

	// Initialize database
	dbConfig := postgres.DatabaseConfig{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		Database: cfg.Database.Database,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		SSLMode:  cfg.Database.SSLMode,
		MaxConns: cfg.Database.MaxConns,
		MinConns: cfg.Database.MinConns,
	}

	pool, err := postgres.NewDatabasePool(ctx, dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	log.Println("✓ Database connection established")

	// Run migrations
	databaseURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Database,
		cfg.Database.SSLMode,
	)

	if err := postgres.RunMigrations(databaseURL); err != nil {
		log.Printf("Warning: Failed to run migrations: %v", err)
	} else {
		log.Println("✓ Database migrations completed")
	}

	// Initialize repositories
	txRepo := postgres.NewTransactionRepository(pool)
	settlementRepo := postgres.NewSettlementRepository(pool)

	log.Println("✓ Repositories initialized")

	// Initialize engines
	matchingEngine := reconciliation.NewMatchingEngine()
	detectionEngine := reconciliation.NewDetectionEngine(reconciliation.DefaultDetectionConfig())

	log.Println("✓ Reconciliation engines initialized")

	// Initialize use cases
	ingestTxUseCase := usecases.NewIngestTransactionUseCase(txRepo)
	ingestSettlementUseCase := usecases.NewIngestSettlementUseCase(settlementRepo)
	bulkUploadTxUseCase := usecases.NewBulkUploadTransactionsUseCase(txRepo)
	bulkUploadSettlementsUseCase := usecases.NewBulkUploadSettlementsUseCase(settlementRepo)
	reconciliationUseCase := usecases.NewReconciliationUseCase(
		txRepo,
		settlementRepo,
		matchingEngine,
		detectionEngine,
	)

	log.Println("✓ Use cases initialized")

	// Initialize handlers
	txHandler := handlers.NewTransactionHandler(ingestTxUseCase)
	settlementHandler := handlers.NewSettlementHandler(ingestSettlementUseCase)
	reconciliationHandler := handlers.NewReconciliationHandler(reconciliationUseCase)
	discrepancyHandler := handlers.NewDiscrepancyHandler()
	uploadHandler := handlers.NewUploadHandler(bulkUploadTxUseCase, bulkUploadSettlementsUseCase)

	// Setup router
	router := httpServer.NewRouter(txHandler, settlementHandler, reconciliationHandler, discrepancyHandler, uploadHandler)
	engine := router.Setup()

	log.Println("✓ HTTP router initialized")

	// Start server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: engine,
	}

	// Start server in goroutine
	go func() {
		log.Printf("🚀 Server starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with 5 second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}
