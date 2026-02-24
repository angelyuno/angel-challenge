package transaction

// Status represents the current state of a transaction
type Status string

const (
	StatusPending    Status = "PENDING"    // Transaction initiated
	StatusAuthorized Status = "AUTHORIZED" // Funds authorized but not captured
	StatusCaptured   Status = "CAPTURED"   // Funds captured
	StatusRefunded   Status = "REFUNDED"   // Fully refunded
	StatusPartiallyRefunded Status = "PARTIALLY_REFUNDED" // Partially refunded
	StatusFailed     Status = "FAILED"     // Transaction failed
	StatusCanceled   Status = "CANCELED"   // Transaction canceled
)

// Type represents the type of transaction
type Type string

const (
	TypeAuthorization Type = "AUTHORIZATION" // Authorization only
	TypePurchase      Type = "PURCHASE"      // Direct purchase (auth + capture)
	TypeCapture       Type = "CAPTURE"       // Capture of previously authorized amount
	TypeRefund        Type = "REFUND"        // Refund of captured amount
	TypeVoid          Type = "VOID"          // Void of authorized amount
)

// ReconciliationState represents the reconciliation status of a transaction
type ReconciliationState string

const (
	ReconciliationUnmatched   ReconciliationState = "UNMATCHED"   // Not yet matched with settlement
	ReconciliationMatched     ReconciliationState = "MATCHED"     // Successfully matched
	ReconciliationMismatch    ReconciliationState = "MISMATCH"    // Matched but with discrepancies
	ReconciliationMissing     ReconciliationState = "MISSING"     // No settlement found (after grace period)
	ReconciliationDuplicate   ReconciliationState = "DUPLICATE"   // Multiple settlements found
	ReconciliationReconciled  ReconciliationState = "RECONCILED"  // Discrepancies resolved
)

// IsValid checks if the status is valid
func (s Status) IsValid() bool {
	switch s {
	case StatusPending, StatusAuthorized, StatusCaptured, StatusRefunded,
		StatusPartiallyRefunded, StatusFailed, StatusCanceled:
		return true
	default:
		return false
	}
}

// IsValid checks if the type is valid
func (t Type) IsValid() bool {
	switch t {
	case TypeAuthorization, TypePurchase, TypeCapture, TypeRefund, TypeVoid:
		return true
	default:
		return false
	}
}

// IsValid checks if the reconciliation state is valid
func (r ReconciliationState) IsValid() bool {
	switch r {
	case ReconciliationUnmatched, ReconciliationMatched, ReconciliationMismatch,
		ReconciliationMissing, ReconciliationDuplicate, ReconciliationReconciled:
		return true
	default:
		return false
	}
}
