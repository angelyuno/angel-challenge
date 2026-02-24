package parsers

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"time"
)

// TransactionCSVRecord represents a transaction from CSV
type TransactionCSVRecord struct {
	MerchantReference  string
	ProcessorReference string
	Type               string
	Amount             float64
	Currency           string
	Country            string
	Processor          string
	Date               time.Time
}

// SettlementCSVRecord represents a settlement from CSV
type SettlementCSVRecord struct {
	ProcessorReference string
	Processor          string
	GrossAmount        float64
	NetAmount          float64
	Currency           string
	SettlementDate     time.Time
	Fees               []FeeRecord
}

type FeeRecord struct {
	Type   string
	Amount float64
}

// TransactionCSVParser parses transaction CSV files
type TransactionCSVParser struct{}

func NewTransactionCSVParser() *TransactionCSVParser {
	return &TransactionCSVParser{}
}

// Parse parses a transaction CSV file
// Expected format: merchant_reference,processor_reference,type,amount,currency,country,processor,date
func (p *TransactionCSVParser) Parse(reader io.Reader) ([]TransactionCSVRecord, error) {
	csvReader := csv.NewReader(reader)

	// Read header
	header, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	// Validate header
	expectedHeaders := []string{"merchant_reference", "processor_reference", "type", "amount", "currency", "country", "processor", "date"}
	if len(header) < len(expectedHeaders) {
		return nil, fmt.Errorf("invalid header: expected %v, got %v", expectedHeaders, header)
	}

	var records []TransactionCSVRecord
	lineNum := 1

	for {
		row, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading line %d: %w", lineNum, err)
		}
		lineNum++

		if len(row) < 8 {
			return nil, fmt.Errorf("invalid row %d: expected 8 columns, got %d", lineNum, len(row))
		}

		// Parse amount
		amount, err := strconv.ParseFloat(row[3], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid amount on line %d: %w", lineNum, err)
		}

		// Parse date
		date, err := time.Parse("2006-01-02", row[7])
		if err != nil {
			// Try alternative format
			date, err = time.Parse(time.RFC3339, row[7])
			if err != nil {
				return nil, fmt.Errorf("invalid date on line %d: %w", lineNum, err)
			}
		}

		records = append(records, TransactionCSVRecord{
			MerchantReference:  row[0],
			ProcessorReference: row[1],
			Type:               row[2],
			Amount:             amount,
			Currency:           row[4],
			Country:            row[5],
			Processor:          row[6],
			Date:               date,
		})
	}

	return records, nil
}

// SettlementCSVParser parses settlement CSV files
type SettlementCSVParser struct{}

func NewSettlementCSVParser() *SettlementCSVParser {
	return &SettlementCSVParser{}
}

// Parse parses a settlement CSV file
// Expected format: processor_reference,processor,gross_amount,net_amount,currency,settlement_date,fee_type,fee_amount
// Multiple rows with same processor_reference = multiple fees
func (p *SettlementCSVParser) Parse(reader io.Reader) ([]SettlementCSVRecord, error) {
	csvReader := csv.NewReader(reader)

	// Read header
	header, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	// Validate header
	expectedHeaders := []string{"processor_reference", "processor", "gross_amount", "net_amount", "currency", "settlement_date", "fee_type", "fee_amount"}
	if len(header) < len(expectedHeaders) {
		return nil, fmt.Errorf("invalid header: expected %v, got %v", expectedHeaders, header)
	}

	// Group by processor_reference
	settlementMap := make(map[string]*SettlementCSVRecord)
	lineNum := 1

	for {
		row, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading line %d: %w", lineNum, err)
		}
		lineNum++

		if len(row) < 8 {
			return nil, fmt.Errorf("invalid row %d: expected 8 columns, got %d", lineNum, len(row))
		}

		processorRef := row[0]

		// Parse amounts
		grossAmount, err := strconv.ParseFloat(row[2], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid gross_amount on line %d: %w", lineNum, err)
		}

		netAmount, err := strconv.ParseFloat(row[3], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid net_amount on line %d: %w", lineNum, err)
		}

		feeAmount, err := strconv.ParseFloat(row[7], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid fee_amount on line %d: %w", lineNum, err)
		}

		// Parse date
		settlementDate, err := time.Parse("2006-01-02", row[5])
		if err != nil {
			settlementDate, err = time.Parse(time.RFC3339, row[5])
			if err != nil {
				return nil, fmt.Errorf("invalid settlement_date on line %d: %w", lineNum, err)
			}
		}

		// Check if settlement already exists
		if existing, exists := settlementMap[processorRef]; exists {
			// Add fee to existing settlement
			existing.Fees = append(existing.Fees, FeeRecord{
				Type:   row[6],
				Amount: feeAmount,
			})
		} else {
			// Create new settlement
			settlementMap[processorRef] = &SettlementCSVRecord{
				ProcessorReference: processorRef,
				Processor:          row[1],
				GrossAmount:        grossAmount,
				NetAmount:          netAmount,
				Currency:           row[4],
				SettlementDate:     settlementDate,
				Fees: []FeeRecord{
					{
						Type:   row[6],
						Amount: feeAmount,
					},
				},
			}
		}
	}

	// Convert map to slice
	var records []SettlementCSVRecord
	for _, record := range settlementMap {
		records = append(records, *record)
	}

	return records, nil
}
