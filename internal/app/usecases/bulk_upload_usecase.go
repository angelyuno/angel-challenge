package usecases

import (
	"context"
	"fmt"
	"io"

	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/angelyuno/angel-challenge/internal/domain/settlement"
	"github.com/angelyuno/angel-challenge/internal/domain/shared"
	"github.com/angelyuno/angel-challenge/internal/domain/transaction"
	"github.com/angelyuno/angel-challenge/internal/infrastructure/parsers"
)

// BulkUploadTransactionsUseCase handles bulk transaction upload
type BulkUploadTransactionsUseCase struct {
	repo   transaction.Repository
	parser *parsers.TransactionCSVParser
}

func NewBulkUploadTransactionsUseCase(repo transaction.Repository) *BulkUploadTransactionsUseCase {
	return &BulkUploadTransactionsUseCase{
		repo:   repo,
		parser: parsers.NewTransactionCSVParser(),
	}
}

type BulkUploadTransactionsResponse struct {
	TotalRecords    int      `json:"total_records"`
	SuccessCount    int      `json:"success_count"`
	FailureCount    int      `json:"failure_count"`
	Errors          []string `json:"errors,omitempty"`
	TransactionIDs  []string `json:"transaction_ids"`
}

func (uc *BulkUploadTransactionsUseCase) Execute(ctx context.Context, csvReader io.Reader) (*BulkUploadTransactionsResponse, error) {
	// Parse CSV
	records, err := uc.parser.Parse(csvReader)
	if err != nil {
		return nil, fmt.Errorf("failed to parse CSV: %w", err)
	}

	response := &BulkUploadTransactionsResponse{
		TotalRecords: len(records),
		Errors:       []string{},
		TransactionIDs: []string{},
	}

	// Process each record
	for recNum, record := range records {
		rowNum := recNum + 2 // CSV row number (header is row 1)
		// Validate and convert type
		txType := transaction.Type(record.Type)
		if !txType.IsValid() {
			response.FailureCount++
			response.Errors = append(response.Errors, fmt.Sprintf("row %d: invalid type '%s'", rowNum, record.Type))
			continue
		}

		// Create money
		amount, err := money.NewMoneyFromFloat(record.Amount, record.Currency)
		if err != nil {
			response.FailureCount++
			response.Errors = append(response.Errors, fmt.Sprintf("row %d: invalid amount: %v", rowNum, err))
			continue
		}

		// Validate country
		country := shared.Country(record.Country)
		if !country.IsValid() {
			response.FailureCount++
			response.Errors = append(response.Errors, fmt.Sprintf("row %d: invalid country '%s'", rowNum, record.Country))
			continue
		}

		// Create transaction
		tx, err := transaction.NewTransaction(
			record.MerchantReference,
			record.ProcessorReference,
			txType,
			amount,
			country,
			record.Processor,
		)
		if err != nil {
			response.FailureCount++
			response.Errors = append(response.Errors, fmt.Sprintf("row %d: failed to create transaction: %v", rowNum, err))
			continue
		}

		// Override authorization date from CSV
		tx.AuthorizationDate = record.Date

		// Save to repository
		if err := uc.repo.Create(ctx, tx); err != nil {
			response.FailureCount++
			response.Errors = append(response.Errors, fmt.Sprintf("row %d: failed to save: %v", rowNum, err))
			continue
		}

		response.SuccessCount++
		response.TransactionIDs = append(response.TransactionIDs, tx.ID.String())
	}

	return response, nil
}

// BulkUploadSettlementsUseCase handles bulk settlement upload
type BulkUploadSettlementsUseCase struct {
	repo   settlement.Repository
	parser *parsers.SettlementCSVParser
}

func NewBulkUploadSettlementsUseCase(repo settlement.Repository) *BulkUploadSettlementsUseCase {
	return &BulkUploadSettlementsUseCase{
		repo:   repo,
		parser: parsers.NewSettlementCSVParser(),
	}
}

type BulkUploadSettlementsResponse struct {
	TotalRecords   int      `json:"total_records"`
	SuccessCount   int      `json:"success_count"`
	FailureCount   int      `json:"failure_count"`
	Errors         []string `json:"errors,omitempty"`
	SettlementIDs  []string `json:"settlement_ids"`
}

func (uc *BulkUploadSettlementsUseCase) Execute(ctx context.Context, csvReader io.Reader) (*BulkUploadSettlementsResponse, error) {
	// Parse CSV
	records, err := uc.parser.Parse(csvReader)
	if err != nil {
		return nil, fmt.Errorf("failed to parse CSV: %w", err)
	}

	response := &BulkUploadSettlementsResponse{
		TotalRecords: len(records),
		Errors:       []string{},
		SettlementIDs: []string{},
	}

	// Process each record
	for _, record := range records {
		// Create money
		grossAmount, err := money.NewMoneyFromFloat(record.GrossAmount, record.Currency)
		if err != nil {
			response.FailureCount++
			response.Errors = append(response.Errors, fmt.Sprintf("settlement %s: invalid gross_amount: %v", record.ProcessorReference, err))
			continue
		}

		netAmount, err := money.NewMoneyFromFloat(record.NetAmount, record.Currency)
		if err != nil {
			response.FailureCount++
			response.Errors = append(response.Errors, fmt.Sprintf("settlement %s: invalid net_amount: %v", record.ProcessorReference, err))
			continue
		}

		// Create settlement
		s, err := settlement.NewSettlement(
			record.ProcessorReference,
			record.Processor,
			grossAmount,
			netAmount,
			record.SettlementDate,
		)
		if err != nil {
			response.FailureCount++
			response.Errors = append(response.Errors, fmt.Sprintf("settlement %s: failed to create: %v", record.ProcessorReference, err))
			continue
		}

		// Add fees
		for _, feeRecord := range record.Fees {
			feeType := settlement.FeeType(feeRecord.Type)
			if !feeType.IsValid() {
				response.FailureCount++
				response.Errors = append(response.Errors, fmt.Sprintf("settlement %s: invalid fee type '%s'", record.ProcessorReference, feeRecord.Type))
				continue
			}

			feeAmount, err := money.NewMoneyFromFloat(feeRecord.Amount, record.Currency)
			if err != nil {
				response.FailureCount++
				response.Errors = append(response.Errors, fmt.Sprintf("settlement %s: invalid fee amount: %v", record.ProcessorReference, err))
				continue
			}

			if err := s.AddFee(feeType, feeAmount); err != nil {
				response.FailureCount++
				response.Errors = append(response.Errors, fmt.Sprintf("settlement %s: failed to add fee: %v", record.ProcessorReference, err))
				continue
			}
		}

		// Save to repository
		if err := uc.repo.Create(ctx, s); err != nil {
			response.FailureCount++
			response.Errors = append(response.Errors, fmt.Sprintf("settlement %s: failed to save: %v", record.ProcessorReference, err))
			continue
		}

		response.SuccessCount++
		response.SettlementIDs = append(response.SettlementIDs, s.ID.String())
	}

	return response, nil
}
