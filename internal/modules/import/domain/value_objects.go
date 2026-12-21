package domain

import (
	"fmt"
	"strings"
)

// EntityType represents the type of entity being imported
type EntityType string

const (
	EntityTypeProspect              EntityType = "prospects"
	EntityTypeOwner                 EntityType = "owners"
	EntityTypeProperty              EntityType = "properties"
	EntityTypeRenter                EntityType = "renters"
	EntityTypeLease                 EntityType = "leases"
	EntityTypePropertyWithUnits     EntityType = "properties_with_units"
	EntityTypeLeaseOnboarding       EntityType = "lease_onboarding"
	EntityTypeTaxRecords            EntityType = "tax_records"
	EntityTypeLegacyCombo           EntityType = "legacy_combo"
	EntityTypeDocuments             EntityType = "documents"
	EntityTypeRenterPayments        EntityType = "renter_payments"
	EntityTypeRenterPaymentsInvoice EntityType = "renter_payments_invoice"
	EntityTypeOwnerDisbursements    EntityType = "owner_disbursements"
	EntityTypeExpenses              EntityType = "expenses"
	EntityTypeInvoices              EntityType = "invoices"
	// EntityTypeRenterOpeningBalances seeds each renter-unit's pre-window (e.g.
	// Dec-2025) net balance: a positive balance becomes an opening-balance arrears
	// invoice; a negative balance becomes an on-ledger renter credit (cash +
	// renter_credit). Run AFTER leases/invoices and BEFORE renter_payments.
	EntityTypeRenterOpeningBalances EntityType = "renter_opening_balances"
	// EntityTypeOwnerOpeningBalances seeds each owner's pre-window net balance from
	// the A2 "solde propriétaires" file: a positive balance (owner owes the agency)
	// posts an owner-account debit; a negative balance (agency owes the owner) posts
	// an owner-account credit. Authoritative alternative to the disbursement-derived
	// opening balance. Run AFTER owner disbursements, in the opening-balance phase.
	EntityTypeOwnerOpeningBalances EntityType = "owner_opening_balances"
	// EntityTypeReviewItems holds paid statement lines the rules can't place
	// in the review bucket (money out of trust, charged to no one until decided).
	EntityTypeReviewItems EntityType = "review_items"
	// EntityTypeOwnerAdvances records historical owner advances: loans paid
	// outside a statement and the paybacks that recovered them.
	EntityTypeOwnerAdvances EntityType = "owner_advances"
)

// String returns the string representation
func (e EntityType) String() string {
	return string(e)
}

// IsValid validates the entity type
func (e EntityType) IsValid() bool {
	switch e {
	case EntityTypeProspect, EntityTypeOwner, EntityTypeProperty, EntityTypeRenter, EntityTypeLease, EntityTypePropertyWithUnits, EntityTypeLeaseOnboarding, EntityTypeTaxRecords, EntityTypeLegacyCombo, EntityTypeDocuments, EntityTypeRenterPayments, EntityTypeRenterPaymentsInvoice, EntityTypeOwnerDisbursements, EntityTypeExpenses, EntityTypeInvoices, EntityTypeRenterOpeningBalances, EntityTypeOwnerOpeningBalances,
		EntityTypeReviewItems, EntityTypeOwnerAdvances:
		return true
	default:
		return false
	}
}

// ParseEntityType parses a string into EntityType
func ParseEntityType(s string) (EntityType, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	entityType := EntityType(s)
	if !entityType.IsValid() {
		return "", fmt.Errorf("invalid entity type: %s", s)
	}
	return entityType, nil
}

// ValidEntityTypes returns all valid entity types
func ValidEntityTypes() []EntityType {
	return []EntityType{
		EntityTypeProspect,
		EntityTypeOwner,
		EntityTypeProperty,
		EntityTypeRenter,
		EntityTypeLease,
		EntityTypePropertyWithUnits,
		EntityTypeLeaseOnboarding,
		EntityTypeTaxRecords,
		EntityTypeLegacyCombo,
		EntityTypeDocuments,
		EntityTypeRenterPayments,
		EntityTypeRenterPaymentsInvoice,
		EntityTypeOwnerDisbursements,
		EntityTypeExpenses,
		EntityTypeInvoices,
		EntityTypeRenterOpeningBalances,
		EntityTypeOwnerOpeningBalances,
	}
}

// ImportStatus represents the current status of an import job
type ImportStatus string

const (
	ImportStatusPending    ImportStatus = "pending"
	ImportStatusProcessing ImportStatus = "processing"
	ImportStatusCompleted  ImportStatus = "completed"
	ImportStatusFailed     ImportStatus = "failed"
	ImportStatusCancelled  ImportStatus = "cancelled"
)

// String returns the string representation
func (s ImportStatus) String() string {
	return string(s)
}

// IsValid validates the import status
func (s ImportStatus) IsValid() bool {
	switch s {
	case ImportStatusPending, ImportStatusProcessing, ImportStatusCompleted,
		ImportStatusFailed, ImportStatusCancelled:
		return true
	default:
		return false
	}
}

// IsFinal returns true if the status is a final state
func (s ImportStatus) IsFinal() bool {
	return s == ImportStatusCompleted || s == ImportStatusFailed || s == ImportStatusCancelled
}

// CanTransitionTo checks if transition to new status is valid
func (s ImportStatus) CanTransitionTo(newStatus ImportStatus) bool {
	// Can't transition from final states
	if s.IsFinal() {
		return false
	}

	// Define valid transitions
	validTransitions := map[ImportStatus][]ImportStatus{
		ImportStatusPending: {
			ImportStatusProcessing,
			ImportStatusCancelled,
			ImportStatusFailed,
		},
		ImportStatusProcessing: {
			ImportStatusCompleted,
			ImportStatusFailed,
			ImportStatusCancelled,
		},
	}

	allowed, exists := validTransitions[s]
	if !exists {
		return false
	}

	for _, allowedStatus := range allowed {
		if allowedStatus == newStatus {
			return true
		}
	}
	return false
}

// ImportAction represents the action taken on a record
type ImportAction string

const (
	ImportActionCreated ImportAction = "created"
	ImportActionUpdated ImportAction = "updated"
	ImportActionSkipped ImportAction = "skipped"
	ImportActionFailed  ImportAction = "failed"
)

// String returns the string representation
func (a ImportAction) String() string {
	return string(a)
}

// IsValid validates the import action
func (a ImportAction) IsValid() bool {
	switch a {
	case ImportActionCreated, ImportActionUpdated, ImportActionSkipped, ImportActionFailed:
		return true
	default:
		return false
	}
}

// Operation represents an import operation type
type Operation string

const (
	OperationCreate   Operation = "create"
	OperationUpdate   Operation = "update"
	OperationUpsert   Operation = "upsert"
	OperationDelete   Operation = "delete"
	OperationValidate Operation = "validate"
)

// String returns the string representation
func (o Operation) String() string {
	return string(o)
}

// IsValid validates the operation
func (o Operation) IsValid() bool {
	switch o {
	case OperationCreate, OperationUpdate, OperationUpsert, OperationDelete, OperationValidate:
		return true
	default:
		return false
	}
}

// ValidationErrorCode represents validation error codes
type ValidationErrorCode string

const (
	ValidationErrorRequired      ValidationErrorCode = "REQUIRED_FIELD"
	ValidationErrorInvalidFormat ValidationErrorCode = "INVALID_FORMAT"
	ValidationErrorInvalidValue  ValidationErrorCode = "INVALID_VALUE"
	ValidationErrorDuplicate     ValidationErrorCode = "DUPLICATE"
	ValidationErrorForeignKey    ValidationErrorCode = "FOREIGN_KEY"
	ValidationErrorLength        ValidationErrorCode = "LENGTH"
	ValidationErrorRange         ValidationErrorCode = "RANGE"
)

// String returns the string representation
func (c ValidationErrorCode) String() string {
	return string(c)
}

// ProcessingErrorCode represents processing error codes
type ProcessingErrorCode string

const (
	ProcessingErrorDatabase   ProcessingErrorCode = "DATABASE_ERROR"
	ProcessingErrorDuplicate  ProcessingErrorCode = "DUPLICATE_ENTITY"
	ProcessingErrorNotFound   ProcessingErrorCode = "NOT_FOUND"
	ProcessingErrorPermission ProcessingErrorCode = "PERMISSION_DENIED"
	ProcessingErrorValidation ProcessingErrorCode = "VALIDATION_ERROR"
	ProcessingErrorUnknown    ProcessingErrorCode = "UNKNOWN_ERROR"
)

// String returns the string representation
func (c ProcessingErrorCode) String() string {
	return string(c)
}
