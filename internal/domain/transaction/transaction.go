package transaction

import (
	"errors"
	"time"

	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/angelyuno/angel-challenge/internal/domain/shared"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Transaction represents a payment transaction aggregate root
type Transaction struct {
	// Identity
	ID                 uuid.UUID
	MerchantReference  string // Unique reference from merchant
	ProcessorReference string // Reference from payment processor

	// Transaction details
	Type              Type
	Status            Status
	Amount            money.Money
	Currency          string
	Country           shared.Country
	Processor         string
	AuthorizationDate time.Time
	CaptureDate       *time.Time

	// Expected settlement details
	ExpectedSettlementCurrency string
	ExpectedExchangeRate       *money.ExchangeRate
	ExpectedSettlementAmount   *money.Money

	// Reconciliation
	ReconciliationState ReconciliationState
	SettlementID        *uuid.UUID // Link to matched settlement

	// Audit fields
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int // For optimistic locking
}

// NewTransaction creates a new transaction
func NewTransaction(
	merchantReference string,
	processorReference string,
	txType Type,
	amount money.Money,
	country shared.Country,
	processor string,
) (*Transaction, error) {
	if merchantReference == "" {
		return nil, errors.New("merchant reference is required")
	}
	if processorReference == "" {
		return nil, errors.New("processor reference is required")
	}
	if !txType.IsValid() {
		return nil, errors.New("invalid transaction type")
	}
	if !country.IsValid() {
		return nil, errors.New("invalid country")
	}
	if processor == "" {
		return nil, errors.New("processor is required")
	}
	if !amount.IsPositive() && txType != TypeRefund {
		return nil, errors.New("amount must be positive for non-refund transactions")
	}

	now := time.Now()
	return &Transaction{
		ID:                  uuid.New(),
		MerchantReference:   merchantReference,
		ProcessorReference:  processorReference,
		Type:                txType,
		Status:              StatusPending,
		Amount:              amount,
		Currency:            amount.CurrencyCode,
		Country:             country,
		Processor:           processor,
		AuthorizationDate:   now,
		ReconciliationState: ReconciliationUnmatched,
		CreatedAt:           now,
		UpdatedAt:           now,
		Version:             1,
	}, nil
}

// Authorize transitions the transaction to authorized state
func (t *Transaction) Authorize() error {
	if t.Status != StatusPending {
		return errors.New("can only authorize pending transactions")
	}
	t.Status = StatusAuthorized
	t.UpdatedAt = time.Now()
	t.Version++
	return nil
}

// Capture transitions the transaction to captured state
func (t *Transaction) Capture() error {
	if t.Status != StatusAuthorized && t.Status != StatusPending {
		return errors.New("can only capture authorized or pending transactions")
	}
	now := time.Now()
	t.Status = StatusCaptured
	t.CaptureDate = &now
	t.UpdatedAt = now
	t.Version++
	return nil
}

// Refund transitions the transaction to refunded state
func (t *Transaction) Refund(amount money.Money) error {
	if t.Status != StatusCaptured && t.Status != StatusPartiallyRefunded {
		return errors.New("can only refund captured transactions")
	}
	if amount.CurrencyCode != t.Currency {
		return errors.New("refund currency must match transaction currency")
	}
	cmp, err := amount.Compare(t.Amount)
	if err != nil {
		return err
	}
	if cmp > 0 {
		return errors.New("refund amount cannot exceed transaction amount")
	}

	if amount.Equals(t.Amount) {
		t.Status = StatusRefunded
	} else {
		t.Status = StatusPartiallyRefunded
	}
	t.UpdatedAt = time.Now()
	t.Version++
	return nil
}

// Cancel transitions the transaction to canceled state
func (t *Transaction) Cancel() error {
	if t.Status != StatusAuthorized && t.Status != StatusPending {
		return errors.New("can only cancel authorized or pending transactions")
	}
	t.Status = StatusCanceled
	t.UpdatedAt = time.Now()
	t.Version++
	return nil
}

// Fail transitions the transaction to failed state
func (t *Transaction) Fail() error {
	if t.Status == StatusCaptured || t.Status == StatusRefunded {
		return errors.New("cannot fail captured or refunded transactions")
	}
	t.Status = StatusFailed
	t.UpdatedAt = time.Now()
	t.Version++
	return nil
}

// SetExpectedSettlement sets the expected settlement details
func (t *Transaction) SetExpectedSettlement(
	settlementCurrency string,
	exchangeRate *money.ExchangeRate,
) error {
	if settlementCurrency == t.Currency {
		// Same currency, no exchange rate needed
		t.ExpectedSettlementCurrency = settlementCurrency
		t.ExpectedExchangeRate = nil
		settlementAmount := t.Amount
		t.ExpectedSettlementAmount = &settlementAmount
	} else {
		// Different currency, exchange rate required
		if exchangeRate == nil {
			return errors.New("exchange rate required for cross-currency settlement")
		}
		if exchangeRate.FromCurrency != t.Currency || exchangeRate.ToCurrency != settlementCurrency {
			return errors.New("exchange rate currencies do not match transaction and settlement currencies")
		}

		convertedAmount, err := exchangeRate.Convert(t.Amount)
		if err != nil {
			return err
		}

		t.ExpectedSettlementCurrency = settlementCurrency
		t.ExpectedExchangeRate = exchangeRate
		t.ExpectedSettlementAmount = &convertedAmount
	}

	t.UpdatedAt = time.Now()
	t.Version++
	return nil
}

// MarkAsMatched marks the transaction as matched with a settlement
func (t *Transaction) MarkAsMatched(settlementID uuid.UUID) error {
	if t.ReconciliationState != ReconciliationUnmatched {
		return errors.New("transaction already matched or in final reconciliation state")
	}
	t.ReconciliationState = ReconciliationMatched
	t.SettlementID = &settlementID
	t.UpdatedAt = time.Now()
	t.Version++
	return nil
}

// MarkAsMismatch marks the transaction as matched but with discrepancies
func (t *Transaction) MarkAsMismatch(settlementID uuid.UUID) error {
	if t.ReconciliationState != ReconciliationUnmatched && t.ReconciliationState != ReconciliationMatched {
		return errors.New("cannot mark as mismatch from current state")
	}
	t.ReconciliationState = ReconciliationMismatch
	t.SettlementID = &settlementID
	t.UpdatedAt = time.Now()
	t.Version++
	return nil
}

// MarkAsMissing marks the transaction as missing settlement
func (t *Transaction) MarkAsMissing() error {
	if t.ReconciliationState != ReconciliationUnmatched {
		return errors.New("can only mark unmatched transactions as missing")
	}
	t.ReconciliationState = ReconciliationMissing
	t.UpdatedAt = time.Now()
	t.Version++
	return nil
}

// MarkAsDuplicate marks the transaction as having duplicate settlements
func (t *Transaction) MarkAsDuplicate() error {
	t.ReconciliationState = ReconciliationDuplicate
	t.UpdatedAt = time.Now()
	t.Version++
	return nil
}

// MarkAsReconciled marks the transaction as reconciled
func (t *Transaction) MarkAsReconciled() error {
	if t.ReconciliationState == ReconciliationUnmatched {
		return errors.New("cannot reconcile unmatched transaction")
	}
	t.ReconciliationState = ReconciliationReconciled
	t.UpdatedAt = time.Now()
	t.Version++
	return nil
}

// IsAwaitingSettlement checks if transaction is waiting for settlement
func (t *Transaction) IsAwaitingSettlement(gracePeriod time.Duration) bool {
	if t.ReconciliationState != ReconciliationUnmatched {
		return false
	}

	referenceDate := t.AuthorizationDate
	if t.CaptureDate != nil {
		referenceDate = *t.CaptureDate
	}

	return time.Since(referenceDate) > gracePeriod
}

// CalculateExpectedNetAmount calculates expected net amount after fees
func (t *Transaction) CalculateExpectedNetAmount(feePercentage decimal.Decimal) (money.Money, error) {
	if feePercentage.LessThan(decimal.Zero) || feePercentage.GreaterThan(decimal.NewFromInt(100)) {
		return money.Money{}, errors.New("fee percentage must be between 0 and 100")
	}

	feeMultiplier := decimal.NewFromInt(1).Sub(feePercentage.Div(decimal.NewFromInt(100)))
	netAmount, err := t.Amount.Multiply(feeMultiplier)
	if err != nil {
		return money.Money{}, err
	}
	return netAmount, nil
}
