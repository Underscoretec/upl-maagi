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

func TestPropertyImportProcessor_GetEntityType(t *testing.T) {
	processor := NewPropertyImportProcessor(nil)

	entityType := processor.GetEntityType()

	if entityType != importDomain.EntityTypeProperty {
		t.Errorf("Expected entity type %s, got %s", importDomain.EntityTypeProperty, entityType)
	}
}

func TestPropertyImportProcessor_GetTemplate(t *testing.T) {
	processor := NewPropertyImportProcessor(nil)

	template := processor.GetTemplate()

	// Verify template structure
	if template == nil {
		t.Fatal("Expected template, got nil")
	}

	if template.EntityType != importDomain.EntityTypeProperty {
		t.Errorf("Expected entity type %s, got %s", importDomain.EntityTypeProperty, template.EntityType)
	}

	if template.DisplayName == "" {
		t.Error("Expected non-empty display name")
	}

	if template.Description == "" {
		t.Error("Expected non-empty description")
	}

	// Verify required fields are present
	// Note: address_street and total_area are now optional (flexible location rules, defaults to 0)
	// country is now required
	requiredFields := map[string]bool{
		"title":          true,
		"property_type":  true,
		"owner_id":       false, // One-of: owner_id OR owner_code OR owner_email
		"city":           true,
		"country":        true,
		"address_street": false, // Optional: flexible location rules
		"total_area":     false, // Optional: defaults to 0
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

func TestPropertyImportProcessor_NormalizeRecord_PropertyPrefixed(t *testing.T) {
	processor := NewPropertyImportProcessor(nil)

	record := map[string]string{
		"legacy_property_id":           "187",
		"property_title":               "Villa duplex",
		"property_type":                "villa",
		"property_status":              "available",
		"property_address_street":      "01 Bp 12721 Abidjan 01",
		"property_city":                "Abidjan",
		"property_country":             "Côte d’Ivoire",
		"property_total_area":          "120.5",
		"property_district":            "Plateau",
		"property_postal_code":         "10200",
		"property_cadastral_reference": "TF 1234/DK",
		"property_address_description": "Near marché",
	}

	n := processor.normalizeRecord(record)

	if n["title"] != "Villa duplex" {
		t.Fatalf("expected title normalized, got %q", n["title"])
	}
	if n["property_type"] != "villa" {
		t.Fatalf("expected property_type normalized, got %q", n["property_type"])
	}
	if n["country"] != "Côte d’Ivoire" {
		t.Fatalf("expected country normalized, got %q", n["country"])
	}
	if n["address_street"] != "01 Bp 12721 Abidjan 01" {
		t.Fatalf("expected address_street normalized, got %q", n["address_street"])
	}
	if n["district"] != "Plateau" || n["address_district"] != "Plateau" {
		t.Fatalf("expected district and address_district normalized, got district=%q address_district=%q", n["district"], n["address_district"])
	}
}

func TestPropertyImportProcessor_ValidateRecord(t *testing.T) {
	tests := []struct {
		name           string
		record         map[string]string
		expectedErrors int
		errorFields    []string
	}{
		{
			name: "valid property with all required fields",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "apartment",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue Bourguiba",
				"total_area":     "120.5",
			},
			expectedErrors: 0,
		},
		{
			name: "valid property with optional fields",
			record: map[string]string{
				"title":               "Modern Apartment",
				"property_type":       "apartment",
				"owner_id":            "550e8400-e29b-41d4-a716-446655440000",
				"city":                "Dakar",
				"country":             "Senegal",
				"address_street":      "123 Avenue Bourguiba",
				"address_district":    "Plateau",
				"address_postal_code": "10200",
				"total_area":          "120.5",
				"bedrooms":            "3",
				"bathrooms":           "2",
				"floors":              "1",
				"parking_spaces":      "2",
				"year_built":          "2020",
				"condition":           "excellent",
				"furnishing":          "semi_furnished",
				"description":         "Beautiful apartment",
				"region":              "Dakar Region",
				"neighborhood":        "Point E",
			},
			expectedErrors: 0,
		},
		{
			name: "valid commercial property",
			record: map[string]string{
				"title":          "Office Space",
				"property_type":  "office",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440001",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "456 Rue de la République",
				"total_area":     "250",
			},
			expectedErrors: 0,
		},
		{
			name: "missing title",
			record: map[string]string{
				"property_type":  "apartment",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue",
				"total_area":     "120",
			},
			expectedErrors: 1,
			errorFields:    []string{"title"},
		},
		{
			name: "missing property_type",
			record: map[string]string{
				"title":          "Modern Apartment",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue",
				"total_area":     "120",
			},
			expectedErrors: 1,
			errorFields:    []string{"property_type"},
		},
		{
			name: "invalid property_type",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "invalid_type",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue",
				"total_area":     "120",
			},
			expectedErrors: 1,
			errorFields:    []string{"property_type"},
		},
		{
			name: "missing owner_id",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "apartment",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue",
				"total_area":     "120",
			},
			expectedErrors: 1,
			errorFields:    []string{"owner_id"},
		},
		{
			name: "invalid owner_id UUID format",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "apartment",
				"owner_id":       "invalid-uuid",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue",
				"total_area":     "120",
			},
			expectedErrors: 1,
			errorFields:    []string{"owner_id"},
		},
		{
			name: "missing city",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "apartment",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"country":        "Senegal",
				"address_street": "123 Avenue",
				"total_area":     "120",
			},
			expectedErrors: 1,
			errorFields:    []string{"city"},
		},
		{
			name: "missing country",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "apartment",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"city":           "Dakar",
				"address_street": "123 Avenue",
				"total_area":     "120",
			},
			expectedErrors: 1,
			errorFields:    []string{"country"},
		},
		{
			name: "missing address_street - should require alternative location identifier",
			record: map[string]string{
				"title":         "Modern Apartment",
				"property_type": "apartment",
				"owner_id":      "550e8400-e29b-41d4-a716-446655440000",
				"city":          "Dakar",
				"country":       "Senegal",
				"total_area":    "120",
			},
			expectedErrors: 1,
			errorFields:    []string{"address_street"},
		},
		{
			name: "valid without total_area - defaults to 0",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "apartment",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue",
			},
			expectedErrors: 0,
		},
		{
			name: "invalid total_area format",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "apartment",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue",
				"total_area":     "not_a_number",
			},
			expectedErrors: 1,
			errorFields:    []string{"total_area"},
		},
		{
			name: "zero total_area - valid (defaults allowed)",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "apartment",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue",
				"total_area":     "0",
			},
			expectedErrors: 0,
		},
		{
			name: "negative total_area",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "apartment",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue",
				"total_area":     "-50",
			},
			expectedErrors: 1,
			errorFields:    []string{"total_area"},
		},
		{
			name: "invalid bedrooms format",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "apartment",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue",
				"total_area":     "120",
				"bedrooms":       "three",
			},
			expectedErrors: 1,
			errorFields:    []string{"bedrooms"},
		},
		{
			name: "negative bedrooms",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "apartment",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue",
				"total_area":     "120",
				"bedrooms":       "-1",
			},
			expectedErrors: 1,
			errorFields:    []string{"bedrooms"},
		},
		{
			name: "invalid year_built range",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "apartment",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue",
				"total_area":     "120",
				"year_built":     "1500",
			},
			expectedErrors: 1,
			errorFields:    []string{"year_built"},
		},
		{
			name: "invalid condition value",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "apartment",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue",
				"total_area":     "120",
				"condition":      "brand_new",
			},
			expectedErrors: 1,
			errorFields:    []string{"condition"},
		},
		{
			name: "invalid furnishing value",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "apartment",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue",
				"total_area":     "120",
				"furnishing":     "luxury",
			},
			expectedErrors: 1,
			errorFields:    []string{"furnishing"},
		},
		{
			name: "multiple validation errors",
			record: map[string]string{
				"property_type": "invalid_type",
				"owner_id":      "invalid-uuid",
				"total_area":    "not_a_number",
			},
			expectedErrors: 7, // title, property_type, owner_id, city, country, address_street, total_area
			errorFields:    []string{"title", "property_type", "owner_id", "city", "country", "address_street", "total_area"},
		},
	}

	processor := NewPropertyImportProcessor(nil)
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

func TestPropertyImportProcessor_ProcessRecord_ValidationOnly(t *testing.T) {
	// Test validate-only mode which doesn't require service
	processor := NewPropertyImportProcessor(nil)

	record := map[string]string{
		"title":          "Modern Apartment",
		"property_type":  "apartment",
		"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
		"city":           "Dakar",
		"country":        "Senegal",
		"address_street": "123 Avenue Bourguiba",
		"total_area":     "120.5",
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

func TestPropertyImportProcessor_ProcessRecord_ValidationErrors(t *testing.T) {
	// Test that validation errors are returned without calling service
	processor := NewPropertyImportProcessor(nil)

	record := map[string]string{
		"title":         "Modern Apartment",
		"property_type": "apartment",
		// Missing required fields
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

func TestPropertyImportProcessor_PreProcess(t *testing.T) {
	processor := NewPropertyImportProcessor(nil)

	ctx := context.Background()
	job := &importDomain.ImportJob{}

	err := processor.PreProcess(ctx, job)

	if err != nil {
		t.Errorf("Expected no error from PreProcess, got: %v", err)
	}
	if processor.seenLegacyPropertyIDs == nil {
		t.Errorf("Expected seenLegacyPropertyIDs to be initialized")
	}
}

func TestPropertyImportProcessor_PostProcess(t *testing.T) {
	processor := NewPropertyImportProcessor(nil)

	ctx := context.Background()
	job := &importDomain.ImportJob{}
	results := &importDomain.BatchResults{}

	err := processor.PostProcess(ctx, job, results)

	if err != nil {
		t.Errorf("Expected no error from PostProcess, got: %v", err)
	}
}

func TestPropertyImportProcessor_SupportsOperation(t *testing.T) {
	processor := NewPropertyImportProcessor(nil)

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

func TestPropertyImportProcessor_ConvertToCreateRequest(t *testing.T) {
	processor := NewPropertyImportProcessor(nil)

	tests := []struct {
		name        string
		record      map[string]string
		expectError bool
	}{
		{
			name: "valid apartment with all fields",
			record: map[string]string{
				"title":               "Modern Apartment",
				"property_type":       "apartment",
				"owner_id":            "550e8400-e29b-41d4-a716-446655440000",
				"city":                "Dakar",
				"country":             "Senegal",
				"address_street":      "123 Avenue Bourguiba",
				"address_district":    "Plateau",
				"address_postal_code": "10200",
				"total_area":          "120.5",
				"bedrooms":            "3",
				"bathrooms":           "2",
				"floors":              "1",
				"parking_spaces":      "2",
				"year_built":          "2020",
				"condition":           "excellent",
				"furnishing":          "semi_furnished",
				"description":         "Beautiful apartment",
				"region":              "Dakar Region",
				"neighborhood":        "Point E",
			},
			expectError: false,
		},
		{
			name: "valid minimal property",
			record: map[string]string{
				"title":          "Office Space",
				"property_type":  "office",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440001",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "456 Rue",
				"total_area":     "250",
			},
			expectError: false,
		},
		// Note: "invalid owner_id" test removed - owner ID is now resolved
		// before convertToCreateRequest via resolveOwnerID(), so invalid
		// owner_id format is caught during owner resolution, not during
		// request conversion.
		{
			name: "invalid total_area",
			record: map[string]string{
				"title":          "Modern Apartment",
				"property_type":  "apartment",
				"owner_id":       "550e8400-e29b-41d4-a716-446655440000",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "123 Avenue",
				"total_area":     "not_a_number",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Parse owner ID from record (or use empty ID if invalid - test will handle error)
			var ownerID domain.ID
			if ownerIDStr := tt.record["owner_id"]; ownerIDStr != "" {
				parsedID, _ := domain.ParseID(ownerIDStr)
				ownerID = parsedID
			}

			req, err := processor.convertToCreateRequest(tt.record, ownerID)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}

				// Basic validation
				if req.Title == "" {
					t.Error("Expected non-empty title")
				}
				if req.City == "" {
					t.Error("Expected non-empty city")
				}
				// Note: TotalArea can now be 0 (defaults allowed)
				if req.Characteristics.TotalArea < 0 {
					t.Errorf("Expected non-negative total_area, got %f", req.Characteristics.TotalArea)
				}
			}
		})
	}
}
