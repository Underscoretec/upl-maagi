package validators

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPropertyValidator_GetRequiredHeaders(t *testing.T) {
	validator := NewPropertyValidator()
	headers := validator.GetRequiredHeaders()

	expectedHeaders := []string{
		"name", "property_type", "address", "city", "province", "postal_code",
	}
	assert.ElementsMatch(t, expectedHeaders, headers)
}

func TestPropertyValidator_GetOptionalHeaders(t *testing.T) {
	validator := NewPropertyValidator()
	headers := validator.GetOptionalHeaders()

	expectedHeaders := []string{
		"bedrooms", "bathrooms", "square_feet", "purchase_price", "purchase_date", "owner_email",
	}
	assert.ElementsMatch(t, expectedHeaders, headers)
}

func TestPropertyValidator_Validate(t *testing.T) {
	validator := NewPropertyValidator()

	tests := []struct {
		name          string
		record        map[string]string
		expectErrors  bool
		errorColumns  []string
		errorMessages map[string]string
	}{
		{
			name: "valid property record with required fields",
			record: map[string]string{
				"name":          "123 Main St Property",
				"property_type": "single_family",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
			},
			expectErrors: false,
		},
		{
			name: "valid property record with all fields",
			record: map[string]string{
				"name":           "Luxury Condo",
				"property_type":  "condo",
				"address":        "456 Bay St",
				"city":           "Toronto",
				"province":       "ON",
				"postal_code":    "M5H2Y4",
				"bedrooms":       "2",
				"bathrooms":      "2",
				"square_feet":    "1200",
				"purchase_price": "550000.00",
				"purchase_date":  "2024-01-15",
				"owner_email":    "owner@example.com",
			},
			expectErrors: false,
		},
		{
			name: "missing name",
			record: map[string]string{
				"name":          "",
				"property_type": "condo",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
			},
			expectErrors: true,
			errorColumns: []string{"name"},
			errorMessages: map[string]string{
				"name": "name is required",
			},
		},
		{
			name: "missing property_type",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
			},
			expectErrors: true,
			errorColumns: []string{"property_type"},
		},
		{
			name: "invalid property_type",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "invalid_type",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
			},
			expectErrors: true,
			errorColumns: []string{"property_type"},
		},
		{
			name: "all valid property types",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "multi_family",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
			},
			expectErrors: false,
		},
		{
			name: "valid townhouse type",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "townhouse",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
			},
			expectErrors: false,
		},
		{
			name: "valid commercial type",
			record: map[string]string{
				"name":          "Office Building",
				"property_type": "commercial",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
			},
			expectErrors: false,
		},
		{
			name: "valid land type",
			record: map[string]string{
				"name":          "Vacant Lot",
				"property_type": "land",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
			},
			expectErrors: false,
		},
		{
			name: "valid other type",
			record: map[string]string{
				"name":          "Mixed Use",
				"property_type": "other",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
			},
			expectErrors: false,
		},
		{
			name: "missing address",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "condo",
				"address":       "",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
			},
			expectErrors: true,
			errorColumns: []string{"address"},
		},
		{
			name: "missing city",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "condo",
				"address":       "123 Main St",
				"city":          "",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
			},
			expectErrors: true,
			errorColumns: []string{"city"},
		},
		{
			name: "missing province",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "condo",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "",
				"postal_code":   "M5A 1A1",
			},
			expectErrors: true,
			errorColumns: []string{"province"},
		},
		{
			name: "invalid province",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "condo",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "XX",
				"postal_code":   "M5A 1A1",
			},
			expectErrors: true,
			errorColumns: []string{"province"},
		},
		{
			name: "missing postal_code",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "condo",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "",
			},
			expectErrors: true,
			errorColumns: []string{"postal_code"},
		},
		{
			name: "invalid postal_code",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "condo",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "12345",
			},
			expectErrors: true,
			errorColumns: []string{"postal_code"},
		},
		{
			name: "invalid bedrooms - not a number",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "condo",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
				"bedrooms":      "abc",
			},
			expectErrors: true,
			errorColumns: []string{"bedrooms"},
		},
		{
			name: "invalid bedrooms - negative number",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "condo",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
				"bedrooms":      "-1",
			},
			expectErrors: true,
			errorColumns: []string{"bedrooms"},
		},
		{
			name: "invalid bathrooms - not a number",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "condo",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
				"bathrooms":     "two",
			},
			expectErrors: true,
			errorColumns: []string{"bathrooms"},
		},
		{
			name: "invalid square_feet",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "condo",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
				"square_feet":   "abc",
			},
			expectErrors: true,
			errorColumns: []string{"square_feet"},
		},
		{
			name: "invalid purchase_price",
			record: map[string]string{
				"name":           "Test Property",
				"property_type":  "condo",
				"address":        "123 Main St",
				"city":           "Toronto",
				"province":       "ON",
				"postal_code":    "M5A 1A1",
				"purchase_price": "abc",
			},
			expectErrors: true,
			errorColumns: []string{"purchase_price"},
		},
		{
			name: "valid purchase_price formats",
			record: map[string]string{
				"name":           "Test Property",
				"property_type":  "condo",
				"address":        "123 Main St",
				"city":           "Toronto",
				"province":       "ON",
				"postal_code":    "M5A 1A1",
				"purchase_price": "500000.50",
			},
			expectErrors: false,
		},
		{
			name: "invalid purchase_date",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "condo",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
				"purchase_date": "01/15/2024",
			},
			expectErrors: true,
			errorColumns: []string{"purchase_date"},
		},
		{
			name: "valid purchase_date",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "condo",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
				"purchase_date": "2024-01-15",
			},
			expectErrors: false,
		},
		{
			name: "invalid owner_email",
			record: map[string]string{
				"name":          "Test Property",
				"property_type": "condo",
				"address":       "123 Main St",
				"city":          "Toronto",
				"province":      "ON",
				"postal_code":   "M5A 1A1",
				"owner_email":   "not-an-email",
			},
			expectErrors: true,
			errorColumns: []string{"owner_email"},
		},
		{
			name: "multiple validation errors",
			record: map[string]string{
				"name":          "",
				"property_type": "invalid",
				"address":       "",
				"city":          "",
				"province":      "XX",
				"postal_code":   "12345",
				"bedrooms":      "-1",
				"purchase_date": "invalid",
			},
			expectErrors: true,
			errorColumns: []string{"name", "property_type", "address", "city", "province", "postal_code", "bedrooms", "purchase_date"},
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
