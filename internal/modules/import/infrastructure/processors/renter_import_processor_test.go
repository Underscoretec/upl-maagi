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

func TestRenterImportProcessor_GetEntityType(t *testing.T) {
	processor := NewRenterImportProcessor(nil)

	entityType := processor.GetEntityType()

	if entityType != importDomain.EntityTypeRenter {
		t.Errorf("Expected entity type %s, got %s", importDomain.EntityTypeRenter, entityType)
	}
}

func TestRenterImportProcessor_GetTemplate(t *testing.T) {
	processor := NewRenterImportProcessor(nil)

	template := processor.GetTemplate()

	// Verify template structure
	if template == nil {
		t.Fatal("Expected template, got nil")
	}

	if template.EntityType != importDomain.EntityTypeRenter {
		t.Errorf("Expected entity type %s, got %s", importDomain.EntityTypeRenter, template.EntityType)
	}

	if template.DisplayName == "" {
		t.Error("Expected non-empty display name")
	}

	if template.Description == "" {
		t.Error("Expected non-empty description")
	}

	// Verify required fields are present
	requiredFields := map[string]bool{
		"first_name": true,
		"last_name":  true,
		"phone":      true,
	}

	// Verify optional fields are present
	optionalFields := []string{
		"email",
		"secondary_phone",
		"date_of_birth",
		"id_type",
		"id_number",
		"employer_name",
		"job_title",
		"monthly_income",
		"income_currency",
		"emergency_contact_name",
		"emergency_contact_phone",
		"emergency_contact_relationship",
	}

	foundFields := make(map[string]bool)
	for _, field := range template.Fields {
		foundFields[field.Name] = field.Required
	}

	// Check required fields
	for fieldName, shouldBeRequired := range requiredFields {
		if required, found := foundFields[fieldName]; !found {
			t.Errorf("Required field %s not found in template", fieldName)
		} else if required != shouldBeRequired {
			t.Errorf("Field %s required=%v, expected %v", fieldName, required, shouldBeRequired)
		}
	}

	// Check optional fields exist
	for _, fieldName := range optionalFields {
		if _, found := foundFields[fieldName]; !found {
			t.Errorf("Optional field %s not found in template", fieldName)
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

func TestRenterImportProcessor_ValidateRecord(t *testing.T) {
	tests := []struct {
		name           string
		record         map[string]string
		expectedErrors int
		errorFields    []string
	}{
		{
			name: "valid renter with all required fields",
			record: map[string]string{
				"first_name": "Amadou",
				"last_name":  "Diallo",
				"phone":      "+221771234567",
			},
			expectedErrors: 0,
		},
		{
			name: "valid renter with email",
			record: map[string]string{
				"first_name": "Amadou",
				"last_name":  "Diallo",
				"phone":      "+221771234567",
				"email":      "amadou@example.com",
			},
			expectedErrors: 0,
		},
		{
			name: "valid renter with all optional fields",
			record: map[string]string{
				"first_name":                     "Amadou",
				"last_name":                      "Diallo",
				"phone":                          "+221771234567",
				"email":                          "amadou@example.com",
				"secondary_phone":                "+221338001234",
				"date_of_birth":                  "1985-03-15",
				"id_type":                        "national_id",
				"id_number":                      "SN123456789",
				"employer_name":                  "Sonatel",
				"job_title":                      "Software Engineer",
				"monthly_income":                 "500000",
				"income_currency":                "XOF",
				"emergency_contact_name":         "Fatou Diallo",
				"emergency_contact_phone":        "+221771234568",
				"emergency_contact_relationship": "spouse",
			},
			expectedErrors: 0,
		},
		{
			name: "valid renter with local phone format",
			record: map[string]string{
				"first_name": "Fatou",
				"last_name":  "Sow",
				"phone":      "778765432",
			},
			expectedErrors: 0,
		},
		{
			name: "valid renter without email (phone only)",
			record: map[string]string{
				"first_name": "Moussa",
				"last_name":  "Ndiaye",
				"phone":      "+221776543210",
				"email":      "",
			},
			expectedErrors: 0,
		},
		{
			name: "missing first_name",
			record: map[string]string{
				"last_name": "Diallo",
				"phone":     "+221771234567",
			},
			expectedErrors: 1,
			errorFields:    []string{"first_name"},
		},
		{
			name: "missing last_name",
			record: map[string]string{
				"first_name": "Amadou",
				"phone":      "+221771234567",
			},
			expectedErrors: 1,
			errorFields:    []string{"last_name"},
		},
		{
			name: "missing phone",
			record: map[string]string{
				"first_name": "Amadou",
				"last_name":  "Diallo",
			},
			expectedErrors: 1,
			errorFields:    []string{"phone"},
		},
		{
			name: "invalid phone format",
			record: map[string]string{
				"first_name": "Amadou",
				"last_name":  "Diallo",
				"phone":      "123",
			},
			expectedErrors: 1,
			errorFields:    []string{"phone"},
		},
		{
			name: "invalid email format",
			record: map[string]string{
				"first_name": "Amadou",
				"last_name":  "Diallo",
				"phone":      "+221771234567",
				"email":      "invalid-email",
			},
			expectedErrors: 1,
			errorFields:    []string{"email"},
		},
		{
			name: "invalid date_of_birth format",
			record: map[string]string{
				"first_name":    "Amadou",
				"last_name":     "Diallo",
				"phone":         "+221771234567",
				"date_of_birth": "15-03-1985",
			},
			expectedErrors: 1,
			errorFields:    []string{"date_of_birth"},
		},
		{
			name: "invalid id_type",
			record: map[string]string{
				"first_name": "Amadou",
				"last_name":  "Diallo",
				"phone":      "+221771234567",
				"id_type":    "invalid_type",
			},
			expectedErrors: 1,
			errorFields:    []string{"id_type"},
		},
		{
			name: "invalid monthly_income format",
			record: map[string]string{
				"first_name":     "Amadou",
				"last_name":      "Diallo",
				"phone":          "+221771234567",
				"monthly_income": "not_a_number",
			},
			expectedErrors: 1,
			errorFields:    []string{"monthly_income"},
		},
		{
			name: "negative monthly_income",
			record: map[string]string{
				"first_name":     "Amadou",
				"last_name":      "Diallo",
				"phone":          "+221771234567",
				"monthly_income": "-50000",
			},
			expectedErrors: 1,
			errorFields:    []string{"monthly_income"},
		},
		{
			name: "invalid emergency_contact_relationship",
			record: map[string]string{
				"first_name":                     "Amadou",
				"last_name":                      "Diallo",
				"phone":                          "+221771234567",
				"emergency_contact_relationship": "invalid_relationship",
			},
			expectedErrors: 1,
			errorFields:    []string{"emergency_contact_relationship"},
		},
		{
			name: "multiple validation errors",
			record: map[string]string{
				"email":          "invalid-email",
				"monthly_income": "not_a_number",
			},
			expectedErrors: 5, // first_name, last_name, phone, email (invalid format), monthly_income
			errorFields:    []string{"first_name", "last_name", "phone", "email", "monthly_income"},
		},
	}

	processor := NewRenterImportProcessor(nil)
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

func TestRenterImportProcessor_ProcessRecord_ValidationOnly(t *testing.T) {
	processor := NewRenterImportProcessor(nil)

	record := map[string]string{
		"first_name": "Amadou",
		"last_name":  "Diallo",
		"phone":      "+221771234567",
		"email":      "amadou@example.com",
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

func TestRenterImportProcessor_ProcessRecord_ValidationErrors(t *testing.T) {
	processor := NewRenterImportProcessor(nil)

	record := map[string]string{
		"first_name": "Amadou",
		// Missing last_name and phone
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

func TestRenterImportProcessor_PreProcess(t *testing.T) {
	processor := NewRenterImportProcessor(nil)

	ctx := context.Background()
	job := &importDomain.ImportJob{}

	err := processor.PreProcess(ctx, job)

	if err != nil {
		t.Errorf("Expected no error from PreProcess, got: %v", err)
	}
}

func TestRenterImportProcessor_PostProcess(t *testing.T) {
	processor := NewRenterImportProcessor(nil)

	ctx := context.Background()
	job := &importDomain.ImportJob{}
	results := &importDomain.BatchResults{}

	err := processor.PostProcess(ctx, job, results)

	if err != nil {
		t.Errorf("Expected no error from PostProcess, got: %v", err)
	}
}

func TestRenterImportProcessor_SupportsOperation(t *testing.T) {
	processor := NewRenterImportProcessor(nil)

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

func TestRenterImportProcessor_ConvertToCreateRequest(t *testing.T) {
	processor := NewRenterImportProcessor(nil)
	userID := domain.NewID()

	tests := []struct {
		name        string
		record      map[string]string
		expectError bool
		checkEmail  bool // whether to check that email is set
	}{
		{
			name: "valid renter with email",
			record: map[string]string{
				"first_name": "Amadou",
				"last_name":  "Diallo",
				"phone":      "+221771234567",
				"email":      "amadou@example.com",
			},
			expectError: false,
			checkEmail:  true,
		},
		{
			name: "valid renter without email - generates placeholder",
			record: map[string]string{
				"first_name": "Fatou",
				"last_name":  "Sow",
				"phone":      "+221778765432",
			},
			expectError: false,
			checkEmail:  true, // Should generate placeholder email
		},
		{
			name: "valid renter with all fields",
			record: map[string]string{
				"first_name":      "Moussa",
				"last_name":       "Ndiaye",
				"phone":           "+221776543210",
				"email":           "moussa@example.com",
				"secondary_phone": "+221338001234",
				"date_of_birth":   "1985-03-15",
			},
			expectError: false,
			checkEmail:  true,
		},
		{
			name: "invalid date_of_birth format",
			record: map[string]string{
				"first_name":    "Amadou",
				"last_name":     "Diallo",
				"phone":         "+221771234567",
				"date_of_birth": "invalid-date",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := processor.convertToCreateRequest(context.Background(), tt.record, userID)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}

				// Basic validation
				if req.FirstName == "" {
					t.Error("Expected non-empty first_name")
				}
				if req.LastName == "" {
					t.Error("Expected non-empty last_name")
				}
				if req.Phone == "" {
					t.Error("Expected non-empty phone")
				}
				if tt.checkEmail && req.Email == "" {
					t.Error("Expected non-empty email (either provided or generated)")
				}
			}
		})
	}
}

func TestIsValidRenterPhone(t *testing.T) {
	tests := []struct {
		phone    string
		expected bool
	}{
		// International format with +221
		{"+221771234567", true},
		{"+221778765432", true},

		// Local mobile format (starts with 7)
		{"771234567", true},
		{"778765432", true},

		// Local landline format (starts with 3)
		{"338001234", true},

		// International format without +
		{"221771234567", true},

		// Invalid formats
		{"123", false},      // Too short
		{"12345678", true},  // 8+ digits is acceptable
		{"+1234567890", true}, // Different country code but 8+ digits
	}

	for _, tt := range tests {
		t.Run(tt.phone, func(t *testing.T) {
			result := isValidRenterPhone(tt.phone)
			if result != tt.expected {
				t.Errorf("isValidRenterPhone(%s) = %v, expected %v", tt.phone, result, tt.expected)
			}
		})
	}
}

func TestNormalizePhone(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		// Already normalized
		{"+221771234567", "+221771234567"},

		// Local format - should add country code
		{"771234567", "+221771234567"},

		// 221 prefix without + - should add +
		{"221771234567", "+221771234567"},

		// With spaces and dashes
		{"+221 77 123 45 67", "+221771234567"},
		{"+221-77-123-45-67", "+221771234567"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := normalizePhone(tt.input)
			if result != tt.expected {
				t.Errorf("normalizePhone(%s) = %s, expected %s", tt.input, result, tt.expected)
			}
		})
	}
}

func TestNormalizePhoneForEmail(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"+221771234567", "221771234567"},
		{"+221 77 123 45 67", "221771234567"},
		{"77-123-4567", "771234567"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := normalizePhoneForEmail(tt.input)
			if result != tt.expected {
				t.Errorf("normalizePhoneForEmail(%s) = %s, expected %s", tt.input, result, tt.expected)
			}
		})
	}
}

func TestIsDuplicateError(t *testing.T) {
	tests := []struct {
		errMsg   string
		expected bool
	}{
		{"email address already exists", true},
		{"phone number already in use", true},
		{"duplicate key value", true},
		{"record not found", false},
		{"validation error", false},
	}

	for _, tt := range tests {
		t.Run(tt.errMsg, func(t *testing.T) {
			err := &testError{msg: tt.errMsg}
			result := isDuplicateError(err)
			if result != tt.expected {
				t.Errorf("isDuplicateError(%s) = %v, expected %v", tt.errMsg, result, tt.expected)
			}
		})
	}
}

// testError is a simple error type for testing
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
