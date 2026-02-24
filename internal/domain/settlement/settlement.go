package settlement

import (
	"errors"
	"time"

	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/google/uuid"
)

// Fee represents a fee deducted from settlement
type Fee struct {
	Type   FeeType
	Amount money.Money
}

// Settlement represents a settlement report aggregate root
type Settlement struct {
	// Identity
	ID                 uuid.UUID
	ProcessorReference string // Reference from payment processor
	Processor          string

	// Settlement details
	GrossAmount    money.Money // Original transaction amount
	Fees           []Fee       // All fees deducted
	NetAmount      money.Money // Amount actually settled
	Currency       string
	SettlementDate time.Time

	// Matching
	MatchStatus   MatchStatus
	TransactionID *uuid.UUID // Link to matched transaction
	MatchScore    float64    // Confidence score of the match (0.0 - 1.0)

	// Metadata
	BatchID       string // Settlement batch identifier
	ProcessorData map[string]interface{} // Raw processor data

	// Audit fields
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int // For optimistic locking
}

// NewSettlement creates a new settlement
func NewSettlement(
	processorReference string,
	processor string,
	grossAmount money.Money,
	netAmount money.Money,
	settlementDate time.Time,
) (*Settlement, error) {
	if processorReference == "" {
		return nil, errors.New("processor reference is required")
	}
	if processor == "" {
		return nil, errors.New("processor is required")
	}
	if !grossAmount.IsPositive() {
		return nil, errors.New("gross amount must be positive")
	}
	if !netAmount.IsPositive() {
		return nil, errors.New("net amount must be positive")
	}
	if grossAmount.CurrencyCode != netAmount.CurrencyCode {
		return nil, errors.New("gross and net amounts must have the same currency")
	}

	now := time.Now()
	return &Settlement{
		ID:                 uuid.New(),
		ProcessorReference: processorReference,
		Processor:          processor,
		GrossAmount:        grossAmount,
		NetAmount:          netAmount,
		Currency:           grossAmount.CurrencyCode,
		SettlementDate:     settlementDate,
		MatchStatus:        MatchStatusUnmatched,
		Fees:               []Fee{},
		ProcessorData:      make(map[string]interface{}),
		CreatedAt:          now,
		UpdatedAt:          now,
		Version:            1,
	}, nil
}

// AddFee adds a fee to the settlement
func (s *Settlement) AddFee(feeType FeeType, amount money.Money) error {
	if !feeType.IsValid() {
		return errors.New("invalid fee type")
	}
	if amount.CurrencyCode != s.Currency {
		return errors.New("fee currency must match settlement currency")
	}
	if !amount.IsPositive() {
		return errors.New("fee amount must be positive")
	}

	s.Fees = append(s.Fees, Fee{
		Type:   feeType,
		Amount: amount,
	})
	s.UpdatedAt = time.Now()
	s.Version++
	return nil
}

// TotalFees calculates the total amount of all fees
func (s *Settlement) TotalFees() (money.Money, error) {
	if len(s.Fees) == 0 {
		return money.Zero(s.Currency)
	}

	total, err := money.Zero(s.Currency)
	if err != nil {
		return money.Money{}, err
	}

	for _, fee := range s.Fees {
		total, err = total.Add(fee.Amount)
		if err != nil {
			return money.Money{}, err
		}
	}
	return total, nil
}

// CalculateExpectedNetAmount calculates expected net amount (gross - fees)
func (s *Settlement) CalculateExpectedNetAmount() (money.Money, error) {
	totalFees, err := s.TotalFees()
	if err != nil {
		return money.Money{}, err
	}
	expectedNet, err := s.GrossAmount.Subtract(totalFees)
	if err != nil {
		return money.Money{}, err
	}
	return expectedNet, nil
}

// HasNetAmountDiscrepancy checks if actual net amount differs from expected
func (s *Settlement) HasNetAmountDiscrepancy() bool {
	expectedNet, err := s.CalculateExpectedNetAmount()
	if err != nil {
		return false
	}
	return !expectedNet.Equals(s.NetAmount)
}

// MarkAsMatched marks the settlement as matched with a transaction
func (s *Settlement) MarkAsMatched(transactionID uuid.UUID, matchScore float64) error {
	if s.MatchStatus != MatchStatusUnmatched {
		return errors.New("settlement already matched")
	}
	if matchScore < 0.0 || matchScore > 1.0 {
		return errors.New("match score must be between 0.0 and 1.0")
	}

	s.MatchStatus = MatchStatusMatched
	s.TransactionID = &transactionID
	s.MatchScore = matchScore
	s.UpdatedAt = time.Now()
	s.Version++
	return nil
}

// MarkAsOrphaned marks the settlement as orphaned (no matching transaction)
func (s *Settlement) MarkAsOrphaned() error {
	if s.MatchStatus != MatchStatusUnmatched {
		return errors.New("can only mark unmatched settlements as orphaned")
	}

	s.MatchStatus = MatchStatusOrphaned
	s.UpdatedAt = time.Now()
	s.Version++
	return nil
}

// MarkAsDuplicate marks the settlement as duplicate
func (s *Settlement) MarkAsDuplicate() error {
	s.MatchStatus = MatchStatusDuplicate
	s.UpdatedAt = time.Now()
	s.Version++
	return nil
}

// SetBatchID sets the settlement batch identifier
func (s *Settlement) SetBatchID(batchID string) {
	s.BatchID = batchID
	s.UpdatedAt = time.Now()
	s.Version++
}

// AddProcessorData adds processor-specific metadata
func (s *Settlement) AddProcessorData(key string, value interface{}) {
	if s.ProcessorData == nil {
		s.ProcessorData = make(map[string]interface{})
	}
	s.ProcessorData[key] = value
	s.UpdatedAt = time.Now()
	s.Version++
}

// GetFeesByType returns all fees of a specific type
func (s *Settlement) GetFeesByType(feeType FeeType) []Fee {
	var fees []Fee
	for _, fee := range s.Fees {
		if fee.Type == feeType {
			fees = append(fees, fee)
		}
	}
	return fees
}

// HasFeeType checks if settlement has a fee of specific type
func (s *Settlement) HasFeeType(feeType FeeType) bool {
	for _, fee := range s.Fees {
		if fee.Type == feeType {
			return true
		}
	}
	return false
}
