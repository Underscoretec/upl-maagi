package processors

import (
	"context"
	"testing"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// ============================================================================
// Tests
// ============================================================================

func TestProspectImportProcessor_GetEntityType(t *testing.T) {
	processor := NewProspectImportProcessor(nil)

	entityType := processor.GetEntityType()

	if entityType != importDomain.EntityTypeProspect {
		t.Errorf("Expected entity type %s, got %s", importDomain.EntityTypeProspect, entityType)
	}
}

func TestProspectImportProcessor_GetTemplate(t *testing.T) {
	processor := NewProspectImportProcessor(nil)

	template := processor.GetTemplate()

	// Verify template structure
	if template == nil {
		t.Fatal("Expected template, got nil")
	}

	if template.EntityType != importDomain.EntityTypeProspect {
		t.Errorf("Expected entity type %s, got %s", importDomain.EntityTypeProspect, template.EntityType)
	}

	if template.DisplayName == "" {
		t.Error("Expected non-empty display name")
	}

	if template.Description == "" {
		t.Error("Expected non-empty description")
	}

	// Verify required fields are present
	requiredFields := map[string]bool{
		"email":      true,
		"first_name": true,
		"last_name":  true,
	}

	foundFields := make(map[string]bool)
	for _, field := range template.Fields {
		foundFields[field.Name] = field.Required
	}

	for fieldName, shouldBeRequired := range requiredFields {
		if required, found := foundFields[fieldName]; !found {
			t.Errorf("Required field %s not found in template", fieldName)
		} else if required != shouldBeRequired {
			t.Errorf("Field %s required=%v, expected %v", fieldName, required, shouldBeRequired)
		}
	}

	// Verify sample data is provided
	if len(template.SampleData) == 0 {
		t.Error("Expected sample data in template")
	}

	// Verify supported formats
	if len(template.SupportedFormats) == 0 {
		t.Error("Expected supported formats in template")
	}
}

func TestProspectImportProcessor_ValidateRecord(t *testing.T) {
	tests := []struct {
		name           string
		record         map[string]string
		expectedErrors int
		errorFields    []string
	}{
		{
			name: "valid record with all required fields",
			record: map[string]string{
				"email":      "john@example.com",
				"first_name": "John",
				"last_name":  "Doe",
			},
			expectedErrors: 0,
		},
		{
			name: "valid record with optional fields",
			record: map[string]string{
				"email":        "jane@example.com",
				"first_name":   "Jane",
				"last_name":    "Smith",
				"phone_number": "+1-555-0123",
				"source":       "website",
				"tags":         "urgent,vip",
				"notes":        "Looking for 2-bedroom",
			},
			expectedErrors: 0,
		},
		{
			name: "missing email",
			record: map[string]string{
				"first_name": "John",
				"last_name":  "Doe",
			},
			expectedErrors: 1,
			errorFields:    []string{"email"},
		},
		{
			name: "empty email",
			record: map[string]string{
				"email":      "  ",
				"first_name": "John",
				"last_name":  "Doe",
			},
			expectedErrors: 1,
			errorFields:    []string{"email"},
		},
		{
			name: "invalid email format",
			record: map[string]string{
				"email":      "notanemail",
				"first_name": "John",
				"last_name":  "Doe",
			},
			expectedErrors: 1,
			errorFields:    []string{"email"},
		},
		{
			name: "missing first_name",
			record: map[string]string{
				"email":     "john@example.com",
				"last_name": "Doe",
			},
			expectedErrors: 1,
			errorFields:    []string{"first_name"},
		},
		{
			name: "missing last_name",
			record: map[string]string{
				"email":      "john@example.com",
				"first_name": "John",
			},
			expectedErrors: 1,
			errorFields:    []string{"last_name"},
		},
		{
			name: "multiple missing required fields",
			record: map[string]string{
				"phone_number": "+1-555-0123",
			},
			expectedErrors: 3,
			errorFields:    []string{"email", "first_name", "last_name"},
		},
		{
			name: "invalid source value",
			record: map[string]string{
				"email":      "john@example.com",
				"first_name": "John",
				"last_name":  "Doe",
				"source":     "invalid_source",
			},
			expectedErrors: 1,
			errorFields:    []string{"source"},
		},
		{
			name: "valid source values",
			record: map[string]string{
				"email":      "john@example.com",
				"first_name": "John",
				"last_name":  "Doe",
				"source":     "referral",
			},
			expectedErrors: 0,
		},
		{
			name: "empty source is allowed",
			record: map[string]string{
				"email":      "john@example.com",
				"first_name": "John",
				"last_name":  "Doe",
				"source":     "",
			},
			expectedErrors: 0,
		},
	}

	processor := NewProspectImportProcessor(nil)
	ctx := context.Background()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := processor.ValidateRecord(ctx, tt.record)

			if len(errors) != tt.expectedErrors {
				t.Errorf("Expected %d validation errors, got %d", tt.expectedErrors, len(errors))
				for _, err := range errors {
					t.Logf("  Error: column=%s, message=%s", err.Column, err.Message)
				}
			}

			// Verify specific error fields if provided
			if len(tt.errorFields) > 0 {
				foundFields := make(map[string]bool)
				for _, err := range errors {
					foundFields[err.Column] = true
				}

				for _, expectedField := range tt.errorFields {
					if !foundFields[expectedField] {
						t.Errorf("Expected validation error for field '%s', but not found", expectedField)
					}
				}
			}
		})
	}
}

func TestProspectImportProcessor_ProcessRecord_ValidationOnly(t *testing.T) {
	// Test validate-only mode which doesn't require service
	processor := NewProspectImportProcessor(nil)

	record := map[string]string{
		"email":      "john@example.com",
		"first_name": "John",
		"last_name":  "Doe",
	}

	options := importDomain.ProcessOptions{
		ValidateOnly: true,
	}

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	result, err := processor.ProcessRecord(ctx, record, tenantID, userID, options)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}

	if !result.Success {
		t.Error("Expected success=true for validate-only mode")
	}

	if result.Action != importDomain.ImportActionSkipped {
		t.Errorf("Expected action=skipped, got %s", result.Action)
	}
}

func TestProspectImportProcessor_ProcessRecord_ValidationErrors(t *testing.T) {
	// Test that validation errors are returned without calling service
	processor := NewProspectImportProcessor(nil)

	record := map[string]string{
		"first_name": "John",
		// Missing email and last_name
	}

	options := importDomain.ProcessOptions{}

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	result, err := processor.ProcessRecord(ctx, record, tenantID, userID, options)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}

	if result.Success {
		t.Error("Expected success=false for invalid record")
	}

	if result.Action != importDomain.ImportActionFailed {
		t.Errorf("Expected action=failed, got %s", result.Action)
	}

	if len(result.ValidationErrors) == 0 {
		t.Error("Expected validation errors")
	}
}

func TestProspectImportProcessor_PreProcess(t *testing.T) {
	processor := NewProspectImportProcessor(nil)

	ctx := context.Background()
	job := &importDomain.ImportJob{}

	err := processor.PreProcess(ctx, job)

	if err != nil {
		t.Errorf("Expected no error from PreProcess, got: %v", err)
	}
}

func TestProspectImportProcessor_PostProcess(t *testing.T) {
	processor := NewProspectImportProcessor(nil)

	ctx := context.Background()
	job := &importDomain.ImportJob{}
	results := &importDomain.BatchResults{}

	err := processor.PostProcess(ctx, job, results)

	if err != nil {
		t.Errorf("Expected no error from PostProcess, got: %v", err)
	}
}

func TestProspectImportProcessor_SupportsOperation(t *testing.T) {
	processor := NewProspectImportProcessor(nil)

	tests := []struct {
		operation importDomain.Operation
		expected  bool
	}{
		{importDomain.OperationCreate, true},
		{importDomain.OperationValidate, true},
		{importDomain.OperationUpdate, false},
		{importDomain.OperationDelete, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.operation), func(t *testing.T) {
			result := processor.SupportsOperation(tt.operation)

			if result != tt.expected {
				t.Errorf("SupportsOperation(%s) = %v, expected %v", tt.operation, result, tt.expected)
			}
		})
	}
}

func TestIsValidEmail(t *testing.T) {
	tests := []struct {
		email    string
		expected bool
	}{
		{"john@example.com", true},
		{"jane.doe@company.co.uk", true},
		{"user+tag@domain.com", true},
		{"invalid", false},
		{"@domain.com", false}, // Invalid - no local part before @
		{"user@", false},
		{"", false},
		{"user@domain", false}, // Missing dot
		{"user.domain.com", false}, // Missing @
	}

	for _, tt := range tests {
		t.Run(tt.email, func(t *testing.T) {
			result := isValidEmail(tt.email)

			if result != tt.expected {
				t.Errorf("isValidEmail(%s) = %v, expected %v", tt.email, result, tt.expected)
			}
		})
	}
}
