package domain

import (
	"testing"
)

func TestEntityType_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		entity   EntityType
		expected bool
	}{
		{"valid prospects", EntityTypeProspect, true},
		{"valid owners", EntityTypeOwner, true},
		{"valid properties", EntityTypeProperty, true},
		{"valid renters", EntityTypeRenter, true},
		{"valid leases", EntityTypeLease, true},
		{"valid properties_with_units", EntityTypePropertyWithUnits, true},
		{"valid documents", EntityTypeDocuments, true},
		{"invalid empty", EntityType(""), false},
		{"invalid unknown", EntityType("invalid"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.entity.IsValid(); got != tt.expected {
				t.Errorf("EntityType.IsValid() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestParseEntityType(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    EntityType
		wantErr bool
	}{
		{"valid prospects", "prospects", EntityTypeProspect, false},
		{"valid prospects uppercase", "PROSPECTS", EntityTypeProspect, false},
		{"valid prospects with spaces", " prospects ", EntityTypeProspect, false},
		{"valid owners", "owners", EntityTypeOwner, false},
		{"valid properties", "properties", EntityTypeProperty, false},
		{"valid renters", "renters", EntityTypeRenter, false},
		{"valid leases", "leases", EntityTypeLease, false},
		{"valid properties_with_units", "properties_with_units", EntityTypePropertyWithUnits, false},
		{"valid documents", "documents", EntityTypeDocuments, false},
		{"invalid empty", "", "", true},
		{"invalid unknown", "invalid", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseEntityType(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseEntityType() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ParseEntityType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestImportStatus_IsFinal(t *testing.T) {
	tests := []struct {
		name     string
		status   ImportStatus
		expected bool
	}{
		{"pending not final", ImportStatusPending, false},
		{"processing not final", ImportStatusProcessing, false},
		{"completed is final", ImportStatusCompleted, true},
		{"failed is final", ImportStatusFailed, true},
		{"cancelled is final", ImportStatusCancelled, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.status.IsFinal(); got != tt.expected {
				t.Errorf("ImportStatus.IsFinal() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestImportStatus_CanTransitionTo(t *testing.T) {
	tests := []struct {
		name      string
		current   ImportStatus
		next      ImportStatus
		canChange bool
	}{
		// Valid transitions from pending
		{"pending to processing", ImportStatusPending, ImportStatusProcessing, true},
		{"pending to cancelled", ImportStatusPending, ImportStatusCancelled, true},
		{"pending to failed", ImportStatusPending, ImportStatusFailed, true},

		// Invalid transitions from pending
		{"pending to completed", ImportStatusPending, ImportStatusCompleted, false},
		{"pending to pending", ImportStatusPending, ImportStatusPending, false},

		// Valid transitions from processing
		{"processing to completed", ImportStatusProcessing, ImportStatusCompleted, true},
		{"processing to failed", ImportStatusProcessing, ImportStatusFailed, true},
		{"processing to cancelled", ImportStatusProcessing, ImportStatusCancelled, true},

		// Invalid transitions from processing
		{"processing to pending", ImportStatusProcessing, ImportStatusPending, false},
		{"processing to processing", ImportStatusProcessing, ImportStatusProcessing, false},

		// No transitions from final states
		{"completed to processing", ImportStatusCompleted, ImportStatusProcessing, false},
		{"completed to failed", ImportStatusCompleted, ImportStatusFailed, false},
		{"failed to processing", ImportStatusFailed, ImportStatusProcessing, false},
		{"failed to completed", ImportStatusFailed, ImportStatusCompleted, false},
		{"cancelled to processing", ImportStatusCancelled, ImportStatusProcessing, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.current.CanTransitionTo(tt.next); got != tt.canChange {
				t.Errorf("ImportStatus.CanTransitionTo() = %v, want %v", got, tt.canChange)
			}
		})
	}
}

func TestImportAction_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		action   ImportAction
		expected bool
	}{
		{"valid created", ImportActionCreated, true},
		{"valid updated", ImportActionUpdated, true},
		{"valid skipped", ImportActionSkipped, true},
		{"valid failed", ImportActionFailed, true},
		{"invalid empty", ImportAction(""), false},
		{"invalid unknown", ImportAction("unknown"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.action.IsValid(); got != tt.expected {
				t.Errorf("ImportAction.IsValid() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestOperation_IsValid(t *testing.T) {
	tests := []struct {
		name      string
		operation Operation
		expected  bool
	}{
		{"valid create", OperationCreate, true},
		{"valid update", OperationUpdate, true},
		{"valid upsert", OperationUpsert, true},
		{"valid delete", OperationDelete, true},
		{"valid validate", OperationValidate, true},
		{"invalid empty", Operation(""), false},
		{"invalid unknown", Operation("unknown"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.operation.IsValid(); got != tt.expected {
				t.Errorf("Operation.IsValid() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestValidEntityTypes(t *testing.T) {
	types := ValidEntityTypes()

	if len(types) != 17 {
		t.Errorf("ValidEntityTypes() returned %d types, want 17", len(types))
	}

	expectedTypes := map[EntityType]bool{
		EntityTypeProspect:              true,
		EntityTypeOwner:                 true,
		EntityTypeProperty:              true,
		EntityTypeRenter:                true,
		EntityTypeLease:                 true,
		EntityTypePropertyWithUnits:     true,
		EntityTypeLeaseOnboarding:       true,
		EntityTypeTaxRecords:            true,
		EntityTypeLegacyCombo:           true,
		EntityTypeDocuments:             true,
		EntityTypeRenterPayments:        true,
		EntityTypeRenterPaymentsInvoice: true,
		EntityTypeOwnerDisbursements:    true,
		EntityTypeExpenses:              true,
		EntityTypeInvoices:              true,
		EntityTypeRenterOpeningBalances: true,
		EntityTypeOwnerOpeningBalances:  true,
	}

	for _, typ := range types {
		if !expectedTypes[typ] {
			t.Errorf("ValidEntityTypes() contains unexpected type: %v", typ)
		}
		delete(expectedTypes, typ)
	}

	if len(expectedTypes) > 0 {
		t.Errorf("ValidEntityTypes() missing types: %v", expectedTypes)
	}
}
