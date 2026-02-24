package usecases

import (
	"context"
	"fmt"
	"time"

	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/angelyuno/angel-challenge/internal/domain/settlement"
	"github.com/google/uuid"
)

type IngestSettlementUseCase struct {
	repo settlement.Repository
}

func NewIngestSettlementUseCase(repo settlement.Repository) *IngestSettlementUseCase {
	return &IngestSettlementUseCase{repo: repo}
}

type IngestSettlementRequest struct {
	ProcessorReference string
	Processor          string
	GrossAmount        float64
	NetAmount          float64
	Currency           string
	SettlementDate     time.Time
	Fees               []FeeInput
}

type FeeInput struct {
	Type   string
	Amount float64
}

type IngestSettlementResponse struct {
	SettlementID uuid.UUID
	Status       string
}

func (uc *IngestSettlementUseCase) Execute(ctx context.Context, req IngestSettlementRequest) (*IngestSettlementResponse, error) {
	// Create money
	grossAmount, err := money.NewMoneyFromFloat(req.GrossAmount, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("invalid gross amount: %w", err)
	}

	netAmount, err := money.NewMoneyFromFloat(req.NetAmount, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("invalid net amount: %w", err)
	}

	// Create settlement
	s, err := settlement.NewSettlement(
		req.ProcessorReference,
		req.Processor,
		grossAmount,
		netAmount,
		req.SettlementDate,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create settlement: %w", err)
	}

	// Add fees
	for _, feeInput := range req.Fees {
		feeType := settlement.FeeType(feeInput.Type)
		if !feeType.IsValid() {
			return nil, fmt.Errorf("invalid fee type: %s", feeInput.Type)
		}

		feeAmount, err := money.NewMoneyFromFloat(feeInput.Amount, req.Currency)
		if err != nil {
			return nil, fmt.Errorf("invalid fee amount: %w", err)
		}

		if err := s.AddFee(feeType, feeAmount); err != nil {
			return nil, fmt.Errorf("failed to add fee: %w", err)
		}
	}

	// Save to repository
	if err := uc.repo.Create(ctx, s); err != nil {
		return nil, fmt.Errorf("failed to save settlement: %w", err)
	}

	return &IngestSettlementResponse{
		SettlementID: s.ID,
		Status:       string(s.MatchStatus),
	}, nil
}
