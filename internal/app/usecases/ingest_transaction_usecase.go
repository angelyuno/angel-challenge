package usecases

import (
	"context"
	"fmt"

	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/angelyuno/angel-challenge/internal/domain/shared"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
	"github.com/google/uuid"
)

type IngestTransactionUseCase struct {
	repo transaction.Repository
}

func NewIngestTransactionUseCase(repo transaction.Repository) *IngestTransactionUseCase {
	return &IngestTransactionUseCase{repo: repo}
}

type IngestTransactionRequest struct {
	MerchantReference  string
	ProcessorReference string
	Type               string
	Amount             float64
	Currency           string
	Country            string
	Processor          string
}

type IngestTransactionResponse struct {
	TransactionID uuid.UUID
	Status        string
}

func (uc *IngestTransactionUseCase) Execute(ctx context.Context, req IngestTransactionRequest) (*IngestTransactionResponse, error) {
	// Validate and convert type
	txType := transaction.Type(req.Type)
	if !txType.IsValid() {
		return nil, fmt.Errorf("invalid transaction type: %s", req.Type)
	}

	// Create money
	amount, err := money.NewMoneyFromFloat(req.Amount, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("invalid amount: %w", err)
	}

	// Validate country
	country := shared.Country(req.Country)
	if !country.IsValid() {
		return nil, fmt.Errorf("invalid country: %s", req.Country)
	}

	// Create transaction
	tx, err := transaction.NewTransaction(
		req.MerchantReference,
		req.ProcessorReference,
		txType,
		amount,
		country,
		req.Processor,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Save to repository
	if err := uc.repo.Create(ctx, tx); err != nil {
		return nil, fmt.Errorf("failed to save transaction: %w", err)
	}

	return &IngestTransactionResponse{
		TransactionID: tx.ID,
		Status:        string(tx.Status),
	}, nil
}
