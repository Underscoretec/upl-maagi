package validators

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOwnerValidator_GetRequiredHeaders(t *testing.T) {
	validator := NewOwnerValidator()
	headers := validator.GetRequiredHeaders()

	assert.ElementsMatch(t, []string{"first_name", "last_name", "email"}, headers)
}

func TestOwnerValidator_GetOptionalHeaders(t *testing.T) {
	validator := NewOwnerValidator()
	headers := validator.GetOptionalHeaders()

	expectedHeaders := []string{
		"phone", "address", "city", "province", "postal_code", "tax_id", "preferred_language",
	}
	assert.ElementsMatch(t, expectedHeaders, headers)
}

func TestOwnerValidator_Validate(t *testing.T) {
	validator := NewOwnerValidator()

	tests := []struct {
		name          string
		record        map[string]string
		expectErrors  bool
		errorColumns  []string
		errorMessages map[string]string
	}{
		{
			name: "valid owner record with all required fields",
			record: map[string]string{
				"first_name": "John",
				"last_name":  "Doe",
				"email":      "john.doe@example.com",
			},
			expectErrors: false,
		},
		{
			name: "valid owner record with optional fields",
			record: map[string]string{
				"first_name":        "Jane",
				"last_name":         "Smith",
				"email":             "jane.smith@example.com",
				"phone":             "514-555-1234",
				"address":           "123 Main St",
				"city":              "Montreal",
				"province":          "QC",
				"postal_code":       "H1A 1A1",
				"tax_id":            "123456789",
				"preferred_language": "fr",
			},
			expectErrors: false,
		},
		{
			name: "missing first_name",
			record: map[string]string{
				"first_name": "",
				"last_name":  "Doe",
				"email":      "john.doe@example.com",
			},
			expectErrors: true,
			errorColumns: []string{"first_name"},
			errorMessages: map[string]string{
				"first_name": "first_name is required",
			},
		},
		{
			name: "missing last_name",
			record: map[string]string{
				"first_name": "John",
				"last_name":  "",
				"email":      "john.doe@example.com",
			},
			expectErrors: true,
			errorColumns: []string{"last_name"},
			errorMessages: map[string]string{
				"last_name": "last_name is required",
			},
		},
		{
			name: "missing email",
			record: map[string]string{
				"first_name": "John",
				"last_name":  "Doe",
				"email":      "",
			},
			expectErrors: true,
			errorColumns: []string{"email"},
			errorMessages: map[string]string{
				"email": "email is required",
			},
		},
		{
			name: "invalid email format",
			record: map[string]string{
				"first_name": "John",
				"last_name":  "Doe",
				"email":      "invalid-email",
			},
			expectErrors: true,
			errorColumns: []string{"email"},
			errorMessages: map[string]string{
				"email": "Invalid email format",
			},
		},
		{
			name: "first_name too long",
			record: map[string]string{
				"first_name": string(make([]byte, 101)), // 101 characters
				"last_name":  "Doe",
				"email":      "john.doe@example.com",
			},
			expectErrors: true,
			errorColumns: []string{"first_name"},
		},
		{
			name: "invalid phone number",
			record: map[string]string{
				"first_name": "John",
				"last_name":  "Doe",
				"email":      "john.doe@example.com",
				"phone":      "123", // Too short
			},
			expectErrors: true,
			errorColumns: []string{"phone"},
		},
		{
			name: "valid phone formats",
			record: map[string]string{
				"first_name": "John",
				"last_name":  "Doe",
				"email":      "john.doe@example.com",
				"phone":      "5145551234", // 10 digits
			},
			expectErrors: false,
		},
		{
			name: "valid phone with formatting",
			record: map[string]string{
				"first_name": "John",
				"last_name":  "Doe",
				"email":      "john.doe@example.com",
				"phone":      "(514) 555-1234",
			},
			expectErrors: false,
		},
		{
			name: "invalid province code",
			record: map[string]string{
				"first_name": "John",
				"last_name":  "Doe",
				"email":      "john.doe@example.com",
				"province":   "XX",
			},
			expectErrors: true,
			errorColumns: []string{"province"},
		},
		{
			name: "valid province code",
			record: map[string]string{
				"first_name": "John",
				"last_name":  "Doe",
				"email":      "john.doe@example.com",
				"province":   "ON",
			},
			expectErrors: false,
		},
		{
			name: "invalid postal code",
			record: map[string]string{
				"first_name":  "John",
				"last_name":   "Doe",
				"email":       "john.doe@example.com",
				"postal_code": "12345",
			},
			expectErrors: true,
			errorColumns: []string{"postal_code"},
		},
		{
			name: "valid postal code with space",
			record: map[string]string{
				"first_name":  "John",
				"last_name":   "Doe",
				"email":       "john.doe@example.com",
				"postal_code": "H1A 1A1",
			},
			expectErrors: false,
		},
		{
			name: "valid postal code without space",
			record: map[string]string{
				"first_name":  "John",
				"last_name":   "Doe",
				"email":       "john.doe@example.com",
				"postal_code": "H1A1A1",
			},
			expectErrors: false,
		},
		{
			name: "invalid language",
			record: map[string]string{
				"first_name":         "John",
				"last_name":          "Doe",
				"email":              "john.doe@example.com",
				"preferred_language": "es",
			},
			expectErrors: true,
			errorColumns: []string{"preferred_language"},
		},
		{
			name: "valid language - English",
			record: map[string]string{
				"first_name":         "John",
				"last_name":          "Doe",
				"email":              "john.doe@example.com",
				"preferred_language": "en",
			},
			expectErrors: false,
		},
		{
			name: "valid language - French",
			record: map[string]string{
				"first_name":         "John",
				"last_name":          "Doe",
				"email":              "john.doe@example.com",
				"preferred_language": "fr",
			},
			expectErrors: false,
		},
		{
			name: "multiple validation errors",
			record: map[string]string{
				"first_name": "",
				"last_name":  "",
				"email":      "invalid",
				"phone":      "123",
			},
			expectErrors: true,
			errorColumns: []string{"first_name", "last_name", "email", "phone"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := validator.Validate(1, tt.record)

			if tt.expectErrors {
				assert.NotEmpty(t, errors, "Expected validation errors but got none")

				// Check that expected columns have errors
				foundColumns := make(map[string]bool)
				for _, err := range errors {
					foundColumns[err.Column] = true
				}

				for _, expectedCol := range tt.errorColumns {
					assert.True(t, foundColumns[expectedCol], "Expected error for column %s", expectedCol)
				}

				// Check specific error messages if provided
				for col, expectedMsg := range tt.errorMessages {
					found := false
					for _, err := range errors {
						if err.Column == col && err.Message == expectedMsg {
							found = true
							break
						}
					}
					assert.True(t, found, "Expected error message '%s' for column '%s'", expectedMsg, col)
				}
			} else {
				assert.Empty(t, errors, "Expected no validation errors but got: %v", errors)
			}
		})
	}
}

func TestOwnerValidator_EdgeCases(t *testing.T) {
	validator := NewOwnerValidator()

	t.Run("handles whitespace-only values as empty", func(t *testing.T) {
		record := map[string]string{
			"first_name": "   ",
			"last_name":  "\t",
			"email":      " ",
		}

		errors := validator.Validate(1, record)

		// All three should be marked as required
		assert.Len(t, errors, 3)
		for _, err := range errors {
			assert.Contains(t, err.Message, "is required")
		}
	})

	t.Run("email validation is case-insensitive", func(t *testing.T) {
		record := map[string]string{
			"first_name": "John",
			"last_name":  "Doe",
			"email":      "John.Doe@EXAMPLE.COM",
		}

		errors := validator.Validate(1, record)
		assert.Empty(t, errors)
	})
}
