package discrepancy

import (
	"errors"
	"time"

	"github.com/angelyuno/angel-challenge/internal/domain/money"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Discrepancy represents a detected discrepancy aggregate root
type Discrepancy struct {
	// Identity
	ID uuid.UUID

	// Classification
	Type      DiscrepancyType
	RootCause RootCause
	Severity  Severity
	Status    Status

	// References
	TransactionID *uuid.UUID // Related transaction (if any)
	SettlementID  *uuid.UUID // Related settlement (if any)

	// Discrepancy details
	ExpectedAmount *money.Money       // What was expected
	ActualAmount   *money.Money       // What was received
	Difference     *money.Money       // Absolute difference
	DifferencePercent decimal.Decimal // Percentage difference

	// Additional context
	Description string
	Evidence    map[string]interface{} // Supporting evidence/data
	Resolution  *Resolution            // Resolution details

	// Audit fields
	DetectedAt time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Version    int // For optimistic locking
}

// Resolution represents the resolution of a discrepancy
type Resolution struct {
	ResolvedAt  time.Time
	ResolvedBy  string // User or system that resolved it
	Notes       string
	ActionTaken string // Description of action taken
}

// NewDiscrepancy creates a new discrepancy
func NewDiscrepancy(
	discType DiscrepancyType,
	rootCause RootCause,
	severity Severity,
) (*Discrepancy, error) {
	if !discType.IsValid() {
		return nil, errors.New("invalid discrepancy type")
	}
	if !rootCause.IsValid() {
		return nil, errors.New("invalid root cause")
	}
	if !severity.IsValid() {
		return nil, errors.New("invalid severity")
	}

	now := time.Now()
	return &Discrepancy{
		ID:         uuid.New(),
		Type:       discType,
		RootCause:  rootCause,
		Severity:   severity,
		Status:     StatusOpen,
		Evidence:   make(map[string]interface{}),
		DetectedAt: now,
		CreatedAt:  now,
		UpdatedAt:  now,
		Version:    1,
	}, nil
}

// SetTransactionReference sets the transaction reference
func (d *Discrepancy) SetTransactionReference(transactionID uuid.UUID) {
	d.TransactionID = &transactionID
	d.UpdatedAt = time.Now()
	d.Version++
}

// SetSettlementReference sets the settlement reference
func (d *Discrepancy) SetSettlementReference(settlementID uuid.UUID) {
	d.SettlementID = &settlementID
	d.UpdatedAt = time.Now()
	d.Version++
}

// SetAmountDiscrepancy sets the amount discrepancy details
func (d *Discrepancy) SetAmountDiscrepancy(expected, actual money.Money) error {
	if expected.CurrencyCode != actual.CurrencyCode {
		return errors.New("expected and actual amounts must have the same currency")
	}

	difference, err := expected.Subtract(actual)
	if err != nil {
		return err
	}
	difference = difference.Abs()

	// Calculate percentage difference
	var percentage decimal.Decimal
	if !expected.Amount.IsZero() {
		percentage = difference.Amount.Div(expected.Amount.Abs()).Mul(decimal.NewFromInt(100))
	}

	d.ExpectedAmount = &expected
	d.ActualAmount = &actual
	d.Difference = &difference
	d.DifferencePercent = percentage.Round(2)
	d.UpdatedAt = time.Now()
	d.Version++

	return nil
}

// SetDescription sets the discrepancy description
func (d *Discrepancy) SetDescription(description string) {
	d.Description = description
	d.UpdatedAt = time.Now()
	d.Version++
}

// AddEvidence adds supporting evidence
func (d *Discrepancy) AddEvidence(key string, value interface{}) {
	if d.Evidence == nil {
		d.Evidence = make(map[string]interface{})
	}
	d.Evidence[key] = value
	d.UpdatedAt = time.Now()
	d.Version++
}

// StartInvestigation transitions the discrepancy to investigating state
func (d *Discrepancy) StartInvestigation() error {
	if d.Status != StatusOpen {
		return errors.New("can only investigate open discrepancies")
	}
	d.Status = StatusInvestigating
	d.UpdatedAt = time.Now()
	d.Version++
	return nil
}

// Resolve resolves the discrepancy
func (d *Discrepancy) Resolve(resolvedBy, notes, actionTaken string) error {
	if d.Status == StatusResolved || d.Status == StatusAccepted {
		return errors.New("discrepancy already resolved or accepted")
	}

	d.Status = StatusResolved
	d.Resolution = &Resolution{
		ResolvedAt:  time.Now(),
		ResolvedBy:  resolvedBy,
		Notes:       notes,
		ActionTaken: actionTaken,
	}
	d.UpdatedAt = time.Now()
	d.Version++
	return nil
}

// Accept accepts the discrepancy as valid
func (d *Discrepancy) Accept(resolvedBy, notes string) error {
	if d.Status == StatusResolved || d.Status == StatusAccepted {
		return errors.New("discrepancy already resolved or accepted")
	}

	d.Status = StatusAccepted
	d.Resolution = &Resolution{
		ResolvedAt:  time.Now(),
		ResolvedBy:  resolvedBy,
		Notes:       notes,
		ActionTaken: "Accepted as valid difference",
	}
	d.UpdatedAt = time.Now()
	d.Version++
	return nil
}

// Escalate escalates the discrepancy
func (d *Discrepancy) Escalate() error {
	if d.Status == StatusResolved || d.Status == StatusAccepted {
		return errors.New("cannot escalate resolved or accepted discrepancies")
	}

	d.Status = StatusEscalated
	d.UpdatedAt = time.Now()
	d.Version++
	return nil
}

// CalculateSeverity calculates the severity based on amount and percentage
func CalculateSeverity(difference money.Money, percentageDiff decimal.Decimal) Severity {
	// Critical: >$1000 OR >10%
	if difference.Amount.GreaterThan(decimal.NewFromInt(1000)) ||
	   percentageDiff.GreaterThan(decimal.NewFromInt(10)) {
		return SeverityCritical
	}

	// High: $500-$1000 OR 5-10%
	if difference.Amount.GreaterThan(decimal.NewFromInt(500)) ||
	   percentageDiff.GreaterThan(decimal.NewFromInt(5)) {
		return SeverityHigh
	}

	// Medium: $100-$500 OR 2-5%
	if difference.Amount.GreaterThan(decimal.NewFromInt(100)) ||
	   percentageDiff.GreaterThan(decimal.NewFromInt(2)) {
		return SeverityMedium
	}

	// Low: <$100 AND <2%
	return SeverityLow
}

// IsResolved checks if the discrepancy is resolved
func (d *Discrepancy) IsResolved() bool {
	return d.Status == StatusResolved || d.Status == StatusAccepted
}

// GetAge returns the age of the discrepancy since detection
func (d *Discrepancy) GetAge() time.Duration {
	return time.Since(d.DetectedAt)
}

// RequiresAttention checks if the discrepancy requires immediate attention
func (d *Discrepancy) RequiresAttention(maxAge time.Duration) bool {
	if d.IsResolved() {
		return false
	}
	return d.Severity == SeverityCritical || d.GetAge() > maxAge
}
