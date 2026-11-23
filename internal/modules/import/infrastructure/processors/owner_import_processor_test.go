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

func TestOwnerImportProcessor_GetEntityType(t *testing.T) {
	processor := NewOwnerImportProcessor(nil)

	entityType := processor.GetEntityType()

	if entityType != importDomain.EntityTypeOwner {
		t.Errorf("Expected entity type %s, got %s", importDomain.EntityTypeOwner, entityType)
	}
}

func TestOwnerImportProcessor_GetTemplate(t *testing.T) {
	processor := NewOwnerImportProcessor(nil)

	template := processor.GetTemplate()

	// Verify template structure
	if template == nil {
		t.Fatal("Expected template, got nil")
	}

	if template.EntityType != importDomain.EntityTypeOwner {
		t.Errorf("Expected entity type %s, got %s", importDomain.EntityTypeOwner, template.EntityType)
	}

	if template.DisplayName == "" {
		t.Error("Expected non-empty display name")
	}

	if template.Description == "" {
		t.Error("Expected non-empty description")
	}

	// Verify key fields are present
	expectedFields := map[string]bool{
		"email":      true,
		"first_name": true,  // Required for individual owners
		"last_name":  true,  // Required for individual owners
	}

	foundFields := make(map[string]bool)
	for _, field := range template.Fields {
		foundFields[field.Name] = field.Required
	}

	for fieldName, shouldBeRequired := range expectedFields {
		if required, found := foundFields[fieldName]; !found {
			t.Errorf("Expected field %s not found in template", fieldName)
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

func TestOwnerImportProcessor_ValidateRecord(t *testing.T) {
	tests := []struct {
		name           string
		record         map[string]string
		expectedErrors int
		errorFields    []string
	}{
		{
			name: "valid individual owner with all required fields",
			record: map[string]string{
				"email":      "john@example.com",
				"first_name": "John",
				"last_name":  "Doe",
				"owner_type": "individual",
			},
			expectedErrors: 0,
		},
		{
			name: "valid individual owner with optional fields",
			record: map[string]string{
				"email":               "john@example.com",
				"first_name":          "John",
				"last_name":           "Doe",
				"owner_type":          "individual",
				"phone":               "+1-555-0123",
				"address_street":      "123 Main St",
				"address_city":        "New York",
				"address_postal_code": "10001",
				"address_country":     "USA",
			},
			expectedErrors: 0,
		},
		{
			name: "valid company owner",
			record: map[string]string{
				"email":        "contact@company.com",
				"company_name": "ABC Holdings Inc.",
				"owner_type":   "company",
				"manager_name": "Jane Manager",
			},
			expectedErrors: 0,
		},
		{
			name: "valid trust owner",
			record: map[string]string{
				"email":        "trustee@trust.com",
				"company_name": "Smith Family Trust",
				"owner_type":   "trust",
			},
			expectedErrors: 0,
		},
		{
			name: "valid partnership owner",
			record: map[string]string{
				"email":        "partners@partnership.com",
				"company_name": "Doe & Associates Partnership",
				"owner_type":   "partnership",
			},
			expectedErrors: 0,
		},
		{
			name: "default to individual when owner_type not specified",
			record: map[string]string{
				"email":      "john@example.com",
				"first_name": "John",
				"last_name":  "Doe",
			},
			expectedErrors: 0,
		},
		{
			name: "phone without email is invalid (email required)",
			record: map[string]string{
				"first_name": "John",
				"last_name":  "Doe",
				"owner_type": "individual",
				"phone":      "+1-555-0123",
			},
			expectedErrors: 1,
			errorFields:    []string{"email"},
		},
		{
			name: "missing both email and phone",
			record: map[string]string{
				"first_name": "John",
				"last_name":  "Doe",
				"owner_type": "individual",
			},
			expectedErrors: 1,
			errorFields:    []string{"email"},
		},
		{
			name: "empty email and empty phone",
			record: map[string]string{
				"email":      "  ",
				"first_name": "John",
				"last_name":  "Doe",
				"owner_type": "individual",
				"phone":      "  ",
			},
			expectedErrors: 1,
			errorFields:    []string{"email"},
		},
		{
			name: "invalid phone format (too few digits)",
			record: map[string]string{
				"email":      "john@example.com",
				"first_name": "John",
				"last_name":  "Doe",
				"owner_type": "individual",
				"phone":      "12345",
			},
			expectedErrors: 1,
			errorFields:    []string{"phone"},
		},
		{
			name: "invalid email format",
			record: map[string]string{
				"email":      "notanemail",
				"first_name": "John",
				"last_name":  "Doe",
				"owner_type": "individual",
			},
			expectedErrors: 1,
			errorFields:    []string{"email"},
		},
		{
			name: "missing first_name for individual",
			record: map[string]string{
				"email":      "john@example.com",
				"last_name":  "Doe",
				"owner_type": "individual",
			},
			expectedErrors: 1,
			errorFields:    []string{"first_name"},
		},
		{
			name: "missing last_name for individual",
			record: map[string]string{
				"email":      "john@example.com",
				"first_name": "John",
				"owner_type": "individual",
			},
			expectedErrors: 1,
			errorFields:    []string{"last_name"},
		},
		{
			name: "missing company_name for company",
			record: map[string]string{
				"email":      "contact@company.com",
				"owner_type": "company",
			},
			expectedErrors: 1,
			errorFields:    []string{"company_name"},
		},
		{
			name: "missing company_name for trust",
			record: map[string]string{
				"email":      "trustee@trust.com",
				"owner_type": "trust",
			},
			expectedErrors: 1,
			errorFields:    []string{"company_name"},
		},
		{
			name: "missing company_name for partnership",
			record: map[string]string{
				"email":      "partners@partnership.com",
				"owner_type": "partnership",
			},
			expectedErrors: 1,
			errorFields:    []string{"company_name"},
		},
		{
			name: "invalid owner_type",
			record: map[string]string{
				"email":      "john@example.com",
				"first_name": "John",
				"last_name":  "Doe",
				"owner_type": "invalid_type",
			},
			expectedErrors: 1,
			errorFields:    []string{"owner_type"},
		},
		{
			name: "multiple errors - missing email and first_name",
			record: map[string]string{
				"last_name":  "Doe",
				"owner_type": "individual",
			},
			expectedErrors: 2,
			errorFields:    []string{"email", "first_name"},
		},
		{
			name: "multiple errors - invalid email and missing last_name",
			record: map[string]string{
				"email":      "bademail",
				"first_name": "John",
				"owner_type": "individual",
			},
			expectedErrors: 2,
			errorFields:    []string{"email", "last_name"},
		},
		{
			name: "company owner with first_name and last_name should be valid",
			record: map[string]string{
				"email":        "contact@company.com",
				"first_name":   "John",
				"last_name":    "Doe",
				"company_name": "ABC Company",
				"owner_type":   "company",
			},
			expectedErrors: 0,
		},
		{
			name: "valid company owner with owner_-prefixed columns",
			record: map[string]string{
				"legacy_owner_id":       "57",
				"owner_type":            "company",
				"owner_company_name":    "SCI Verts Paturages",
				"owner_email":           "jean-louis.dattie@ci.gt.com",
				"owner_phone":           "+2250709900090",
				"owner_status":          "active",
				"owner_manager_name":    "Dattie Jean-Louis",
				"owner_tax_id":          "1754293C",
				"owner_address_country": "Côte d’Ivoire",
			},
			expectedErrors: 0,
		},
		{
			name: "valid individual owner with owner_-prefixed columns",
			record: map[string]string{
				"legacy_owner_id":    "OWN-001",
				"owner_type":         "individual",
				"owner_first_name":   "John",
				"owner_last_name":    "Doe",
				"owner_email":        "john.doe@example.com",
				"owner_phone":        "+221771234567",
				"owner_status":       "active",
				"owner_address_city": "Dakar",
			},
			expectedErrors: 0,
		},
	}

	processor := NewOwnerImportProcessor(nil)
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

func TestOwnerImportProcessor_ProcessRecord_ValidationOnly(t *testing.T) {
	// Test validate-only mode which doesn't require service
	processor := NewOwnerImportProcessor(nil)

	record := map[string]string{
		"email":      "john@example.com",
		"first_name": "John",
		"last_name":  "Doe",
		"owner_type": "individual",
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

func TestOwnerImportProcessor_ProcessRecord_ValidationErrors(t *testing.T) {
	// Test that validation errors are returned without calling service
	processor := NewOwnerImportProcessor(nil)

	record := map[string]string{
		"first_name": "John",
		"owner_type": "individual",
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

func TestOwnerImportProcessor_PreProcess(t *testing.T) {
	processor := NewOwnerImportProcessor(nil)

	ctx := context.Background()
	job := &importDomain.ImportJob{}

	err := processor.PreProcess(ctx, job)
	if err != nil {
		t.Errorf("Expected no error from PreProcess, got %v", err)
	}
}

// ============================================================================
// Helper Function Tests
// ============================================================================

func TestIsValidPhone(t *testing.T) {
	tests := []struct {
		name     string
		phone    string
		expected bool
	}{
		{
			name:     "valid phone with formatting",
			phone:    "+1-555-012-3456",
			expected: true,
		},
		{
			name:     "valid phone international",
			phone:    "+221 77 123 4567",
			expected: true,
		},
		{
			name:     "valid phone digits only",
			phone:    "5550123456",
			expected: true,
		},
		{
			name:     "valid phone with parentheses",
			phone:    "(555) 012-3456",
			expected: true,
		},
		{
			name:     "exactly 6 digits",
			phone:    "123456",
			expected: true,
		},
		{
			name:     "too few digits (5)",
			phone:    "12345",
			expected: false,
		},
		{
			name:     "empty phone",
			phone:    "",
			expected: false,
		},
		{
			name:     "only formatting no digits",
			phone:    "+-()  ",
			expected: false,
		},
		{
			name:     "letters only",
			phone:    "abcdef",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidPhone(tt.phone)
			if result != tt.expected {
				t.Errorf("isValidPhone(%q) = %v, expected %v", tt.phone, result, tt.expected)
			}
		})
	}
}


// Helper function for test validation
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
