package integration

import (
	"context"
	"fmt"
	"testing"

	importServices "maagi/internal/modules/import/application/services"
	importDomain "maagi/internal/modules/import/domain"
	importProcessors "maagi/internal/modules/import/infrastructure/processors"
	"maagi/internal/shared/domain"
)

// ============================================================================
// Integration Tests for Import Processor Registry and Validation Flows
// ============================================================================

// TestProcessorRegistry_Integration tests the complete processor registry workflow
func TestProcessorRegistry_Integration(t *testing.T) {
	// Create registry
	registry := importServices.NewImportProcessorRegistry()

	// Register all three processors
	prospectProcessor := importProcessors.NewProspectImportProcessor(nil)
	ownerProcessor := importProcessors.NewOwnerImportProcessor(nil)
	propertyProcessor := importProcessors.NewPropertyImportProcessor(nil)

	if err := registry.Register(prospectProcessor); err != nil {
		t.Fatalf("Failed to register prospect processor: %v", err)
	}

	if err := registry.Register(ownerProcessor); err != nil {
		t.Fatalf("Failed to register owner processor: %v", err)
	}

	if err := registry.Register(propertyProcessor); err != nil {
		t.Fatalf("Failed to register property processor: %v", err)
	}

	// Verify all processors are registered
	prospectProc, err := registry.GetProcessor(importDomain.EntityTypeProspect)
	if err != nil {
		t.Errorf("Failed to get prospect processor: %v", err)
	}
	if prospectProc.GetEntityType() != importDomain.EntityTypeProspect {
		t.Error("Prospect processor entity type mismatch")
	}

	ownerProc, err := registry.GetProcessor(importDomain.EntityTypeOwner)
	if err != nil {
		t.Errorf("Failed to get owner processor: %v", err)
	}
	if ownerProc.GetEntityType() != importDomain.EntityTypeOwner {
		t.Error("Owner processor entity type mismatch")
	}

	propertyProc, err := registry.GetProcessor(importDomain.EntityTypeProperty)
	if err != nil {
		t.Errorf("Failed to get property processor: %v", err)
	}
	if propertyProc.GetEntityType() != importDomain.EntityTypeProperty {
		t.Error("Property processor entity type mismatch")
	}

	// Test listing templates
	templates := registry.GetAllTemplates()
	if len(templates) != 3 {
		t.Errorf("Expected 3 templates, got %d", len(templates))
	}

	t.Log("✅ All processors registered and retrievable")
}

// TestProspectProcessor_ValidationFlow tests the complete validation workflow for prospects
func TestProspectProcessor_ValidationFlow(t *testing.T) {
	ctx := context.Background()
	processor := importProcessors.NewProspectImportProcessor(nil)

	testCases := []struct {
		name          string
		csvData       string
		expectedValid int
		expectedTotal int
	}{
		{
			name: "all valid prospects",
			csvData: `email,first_name,last_name,phone_number,source
john@example.com,John,Doe,+1-555-0123,website
jane@example.com,Jane,Smith,+1-555-0456,referral`,
			expectedValid: 2,
			expectedTotal: 2,
		},
		{
			name: "mixed valid and invalid",
			csvData: `email,first_name,last_name,phone_number,source
valid@example.com,Valid,User,+1-555-0123,website
invalid-email,Missing,Email,,website
good@example.com,Good,User,+1-555-0789,referral`,
			expectedValid: 2,
			expectedTotal: 3,
		},
		{
			name: "invalid source values",
			csvData: `email,first_name,last_name,source
test@example.com,Test,User,invalid_source`,
			expectedValid: 0,
			expectedTotal: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Parse CSV manually for testing
			lines := parseSimpleCSV(tc.csvData)
			if len(lines) < 2 {
				t.Skip("Not enough CSV data")
			}

			headers := lines[0]
			validCount := 0

			for i := 1; i < len(lines); i++ {
				record := make(map[string]string)
				for j, value := range lines[i] {
					if j < len(headers) {
						record[headers[j]] = value
					}
				}

				errors := processor.ValidateRecord(ctx, record)
				if len(errors) == 0 {
					validCount++
				} else {
					t.Logf("Record %d validation errors:", i)
					for _, err := range errors {
						t.Logf("  - %s: %s", err.Column, err.Message)
					}
				}
			}

			if validCount != tc.expectedValid {
				t.Errorf("Expected %d valid records, got %d", tc.expectedValid, validCount)
			}
		})
	}

	t.Log("✅ Prospect validation flow complete")
}

// TestOwnerProcessor_ValidationFlow tests the complete validation workflow for owners
func TestOwnerProcessor_ValidationFlow(t *testing.T) {
	ctx := context.Background()
	processor := importProcessors.NewOwnerImportProcessor(nil)

	testCases := []struct {
		name          string
		csvData       string
		expectedValid int
	}{
		{
			name: "individual owners",
			csvData: `email,first_name,last_name,owner_type
john@example.com,John,Doe,individual
jane@example.com,Jane,Smith,individual`,
			expectedValid: 2,
		},
		{
			name: "company owners",
			csvData: `email,company_name,owner_type
company1@example.com,ABC Company,company
company2@example.com,XYZ Corporation,company`,
			expectedValid: 2,
		},
		{
			name: "mixed owner types",
			csvData: `email,first_name,last_name,company_name,owner_type
individual@example.com,John,Doe,,individual
company@example.com,,,ABC Company,company
trust@example.com,,,Smith Trust,trust`,
			expectedValid: 3,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			lines := parseSimpleCSV(tc.csvData)
			if len(lines) < 2 {
				t.Skip("Not enough CSV data")
			}

			headers := lines[0]
			validCount := 0

			for i := 1; i < len(lines); i++ {
				record := make(map[string]string)
				for j, value := range lines[i] {
					if j < len(headers) {
						record[headers[j]] = value
					}
				}

				errors := processor.ValidateRecord(ctx, record)
				if len(errors) == 0 {
					validCount++
				}
			}

			if validCount != tc.expectedValid {
				t.Errorf("Expected %d valid records, got %d", tc.expectedValid, validCount)
			}
		})
	}

	t.Log("✅ Owner validation flow complete")
}

// TestPropertyProcessor_ValidationFlow tests the complete validation workflow for properties
func TestPropertyProcessor_ValidationFlow(t *testing.T) {
	ctx := context.Background()
	processor := importProcessors.NewPropertyImportProcessor(nil)

	ownerID := domain.NewID().String()

	testCases := []struct {
		name          string
		csvData       string
		expectedValid int
	}{
		{
			name: "valid residential properties",
			csvData: fmt.Sprintf(`title,property_type,owner_id,country,city,address_street,total_area,bedrooms
Modern Apartment,apartment,%s,Senegal,Dakar,123 Avenue,120,3
Family House,house,%s,Senegal,Dakar,456 Street,200,4`, ownerID, ownerID),
			expectedValid: 2,
		},
		{
			name: "valid commercial properties",
			csvData: fmt.Sprintf(`title,property_type,owner_id,country,city,address_street,total_area
Office Space,office,%s,Senegal,Dakar,789 Boulevard,300
Retail Store,retail,%s,Senegal,Dakar,101 Plaza,150`, ownerID, ownerID),
			expectedValid: 2,
		},
		{
			name: "properties with invalid data",
			csvData: fmt.Sprintf(`title,property_type,owner_id,country,city,address_street,total_area
Valid Property,apartment,%s,Senegal,Dakar,123 Ave,100
Missing Title,,,%s,Senegal,Dakar,456 St,200
Invalid Area,apartment,%s,Senegal,Dakar,789 Rd,not-a-number`, ownerID, ownerID, ownerID),
			expectedValid: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			lines := parseSimpleCSV(tc.csvData)
			if len(lines) < 2 {
				t.Skip("Not enough CSV data")
			}

			headers := lines[0]
			validCount := 0

			for i := 1; i < len(lines); i++ {
				record := make(map[string]string)
				for j, value := range lines[i] {
					if j < len(headers) {
						record[headers[j]] = value
					}
				}

				errors := processor.ValidateRecord(ctx, record)
				if len(errors) == 0 {
					validCount++
				}
			}

			if validCount != tc.expectedValid {
				t.Errorf("Expected %d valid records, got %d", tc.expectedValid, validCount)
			}
		})
	}

	t.Log("✅ Property validation flow complete")
}

// TestAllProcessors_TemplateGeneration tests template generation for all processors
func TestAllProcessors_TemplateGeneration(t *testing.T) {
	registry := importServices.NewImportProcessorRegistry()

	// Register all processors
	registry.Register(importProcessors.NewProspectImportProcessor(nil))
	registry.Register(importProcessors.NewOwnerImportProcessor(nil))
	registry.Register(importProcessors.NewPropertyImportProcessor(nil))

	templates := registry.GetAllTemplates()

	t.Run("template count", func(t *testing.T) {
		if len(templates) != 3 {
			t.Errorf("Expected 3 templates, got %d", len(templates))
		}
	})

	for _, template := range templates {
		t.Run(fmt.Sprintf("template_%s", template.EntityType), func(t *testing.T) {
			// Verify basic template structure
			if template.DisplayName == "" {
				t.Error("Template missing display name")
			}

			if template.Description == "" {
				t.Error("Template missing description")
			}

			if len(template.Fields) == 0 {
				t.Error("Template has no fields")
			}

			if len(template.SampleData) == 0 {
				t.Error("Template has no sample data")
			}

			if len(template.SupportedFormats) == 0 {
				t.Error("Template has no supported formats")
			}

			// Verify required fields exist
			hasRequiredFields := false
			for _, field := range template.Fields {
				if field.Required {
					hasRequiredFields = true
					break
				}
			}
			if !hasRequiredFields {
				t.Error("Template has no required fields")
			}

			t.Logf("Template for %s: %s", template.EntityType, template.DisplayName)
			t.Logf("  - Fields: %d", len(template.Fields))
			t.Logf("  - Sample records: %d", len(template.SampleData))
		})
	}

	t.Log("✅ All templates generated successfully")
}

// TestProcessorOperationSupport tests that all processors support correct operations
func TestProcessorOperationSupport(t *testing.T) {
	processors := []importDomain.ImportProcessor{
		importProcessors.NewProspectImportProcessor(nil),
		importProcessors.NewOwnerImportProcessor(nil),
		importProcessors.NewPropertyImportProcessor(nil),
	}

	for _, processor := range processors {
		t.Run(string(processor.GetEntityType()), func(t *testing.T) {
			// All processors should support create and validate
			if !processor.SupportsOperation(importDomain.OperationCreate) {
				t.Error("Processor should support CREATE operation")
			}

			if !processor.SupportsOperation(importDomain.OperationValidate) {
				t.Error("Processor should support VALIDATE operation")
			}

			// Currently none support update or delete
			if processor.SupportsOperation(importDomain.OperationUpdate) {
				t.Error("Processor should not support UPDATE operation yet")
			}

			if processor.SupportsOperation(importDomain.OperationDelete) {
				t.Error("Processor should not support DELETE operation yet")
			}
		})
	}

	t.Log("✅ All processors have correct operation support")
}

// TestConcurrentProcessorAccess tests thread-safe processor registry access
func TestConcurrentProcessorAccess(t *testing.T) {
	registry := importServices.NewImportProcessorRegistry()

	// Register processors
	registry.Register(importProcessors.NewProspectImportProcessor(nil))
	registry.Register(importProcessors.NewOwnerImportProcessor(nil))
	registry.Register(importProcessors.NewPropertyImportProcessor(nil))

	// Test concurrent access
	done := make(chan bool)
	iterations := 100

	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < iterations; j++ {
				// Alternate between different entity types
				entityTypes := []importDomain.EntityType{
					importDomain.EntityTypeProspect,
					importDomain.EntityTypeOwner,
					importDomain.EntityTypeProperty,
				}

				for _, entityType := range entityTypes {
					processor, err := registry.GetProcessor(entityType)
					if err != nil {
						t.Errorf("Failed to get processor: %v", err)
						done <- false
						return
					}

					if processor.GetEntityType() != entityType {
						t.Error("Entity type mismatch")
						done <- false
						return
					}

					// Also test template access
					_, err = registry.GetTemplate(entityType)
					if err != nil {
						t.Errorf("Failed to get template: %v", err)
						done <- false
						return
					}
				}
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		success := <-done
		if !success {
			t.Fatal("Concurrent access test failed")
		}
	}

	t.Log("✅ Concurrent processor access successful")
}

// ============================================================================
// Legacy Combo Import Processor Integration Tests
// ============================================================================

// TestLegacyComboProcessor_Registration tests that the processor can be registered
func TestLegacyComboProcessor_Registration(t *testing.T) {
	registry := importServices.NewImportProcessorRegistry()

	// Create processor without services (for validation testing)
	processor := importProcessors.NewLegacyComboImportProcessor(nil, nil, nil, nil, nil, nil, nil, nil)

	if err := registry.Register(processor); err != nil {
		t.Fatalf("Failed to register legacy combo processor: %v", err)
	}

	// Verify retrieval
	retrieved, err := registry.GetProcessor(importDomain.EntityTypeLegacyCombo)
	if err != nil {
		t.Errorf("Failed to get legacy combo processor: %v", err)
	}

	if retrieved.GetEntityType() != importDomain.EntityTypeLegacyCombo {
		t.Error("Entity type mismatch for legacy combo processor")
	}

	t.Log("✅ Legacy combo processor registered successfully")
}

// TestLegacyComboProcessor_Template tests that the template is complete
func TestLegacyComboProcessor_Template(t *testing.T) {
	processor := importProcessors.NewLegacyComboImportProcessor(nil, nil, nil, nil, nil, nil, nil, nil)
	template := processor.GetTemplate()

	// Check basic metadata
	if template.EntityType != importDomain.EntityTypeLegacyCombo {
		t.Errorf("Expected entity type legacy_combo, got %s", template.EntityType)
	}

	if template.DisplayName == "" {
		t.Error("Template should have a display name")
	}

	if template.Description == "" {
		t.Error("Template should have a description")
	}

	// Check that template has sample data
	if len(template.SampleData) == 0 {
		t.Error("Template should have sample data")
	}

	// Verify required field categories exist
	requiredFields := []string{
		"legacy_owner_id", "owner_type", "owner_first_name", "owner_last_name",
		"legacy_property_id", "property_title", "property_type", "property_city",
		"renter_phone", "renter_type", "renter_first_name", "renter_last_name",
		"lease_start_date", "lease_end_date", "lease_monthly_rent", "lease_status",
	}

	fieldMap := make(map[string]bool)
	for _, field := range template.Fields {
		fieldMap[field.Name] = true
	}

	for _, required := range requiredFields {
		if !fieldMap[required] {
			t.Errorf("Template missing required field: %s", required)
		}
	}

	t.Log("✅ Legacy combo processor template is complete")
}

// TestLegacyComboProcessor_ValidationFlow tests the validation workflow
func TestLegacyComboProcessor_ValidationFlow(t *testing.T) {
	ctx := context.Background()
	processor := importProcessors.NewLegacyComboImportProcessor(nil, nil, nil, nil, nil, nil, nil, nil)

	testCases := []struct {
		name          string
		csvData       string
		expectedValid int
		expectedTotal int
	}{
		{
			name: "valid full lease record",
			csvData: `legacy_owner_id,owner_type,owner_first_name,owner_last_name,owner_email,legacy_property_id,property_title,property_type,property_city,property_country,renter_phone,renter_type,renter_first_name,renter_last_name,lease_start_date,lease_end_date,lease_monthly_rent,lease_status
OWN-001,individual,John,Doe,john@example.com,PROP-001,Test Property,building,Dakar,Senegal,+221771234567,individual,Jane,Smith,2024-01-01,2024-12-31,50000000,active`,
			expectedValid: 1,
			expectedTotal: 1,
		},
		{
			name: "valid owner-only record",
			csvData: `legacy_owner_id,owner_type,owner_first_name,owner_last_name,owner_email,legacy_property_id,property_title,property_type,property_city,property_country,renter_phone,renter_type,renter_first_name,renter_last_name,lease_start_date,lease_end_date,lease_monthly_rent,lease_status
OWN-002,individual,Alice,Johnson,alice@example.com,,,,,,,,,,,,`,
			expectedValid: 1,
			expectedTotal: 1,
		},
		{
			name: "valid renter-only record",
			csvData: `legacy_owner_id,owner_type,owner_first_name,owner_last_name,owner_email,legacy_property_id,property_title,property_type,property_city,property_country,renter_phone,renter_type,renter_first_name,renter_last_name,lease_start_date,lease_end_date,lease_monthly_rent,lease_status
,,,,,,,,,,+221779998888,individual,Bob,Williams,,,,`,
			expectedValid: 1,
			expectedTotal: 1,
		},
		{
			name: "valid historical lease",
			csvData: `legacy_owner_id,owner_type,owner_first_name,owner_last_name,owner_email,legacy_property_id,property_title,property_type,property_city,property_country,renter_phone,renter_type,renter_first_name,renter_last_name,lease_start_date,lease_end_date,lease_monthly_rent,lease_status
OWN-003,individual,Mike,Brown,mike@example.com,PROP-002,Old Building,house,Dakar,Senegal,+221771112222,individual,Sarah,Davis,2020-01-01,2021-12-31,35000000,expired`,
			expectedValid: 1,
			expectedTotal: 1,
		},
		{
			name: "missing required owner fields",
			csvData: `legacy_owner_id,owner_type,owner_first_name,owner_last_name,owner_email,legacy_property_id,property_title,property_type,property_city,property_country,renter_phone,renter_type,renter_first_name,renter_last_name,lease_start_date,lease_end_date,lease_monthly_rent,lease_status
OWN-004,individual,,,,,,,,,,,,,,,`,
			expectedValid: 0, // Missing first_name, last_name, and contact
			expectedTotal: 1,
		},
		{
			name: "invalid lease dates",
			csvData: `legacy_owner_id,owner_type,owner_first_name,owner_last_name,owner_email,legacy_property_id,property_title,property_type,property_city,property_country,renter_phone,renter_type,renter_first_name,renter_last_name,lease_start_date,lease_end_date,lease_monthly_rent,lease_status
OWN-005,individual,Test,User,test@example.com,PROP-003,Test Prop,building,Dakar,Senegal,+221773334444,individual,Renter,Test,2024-12-31,2024-01-01,50000000,active`,
			expectedValid: 0, // End date before start date
			expectedTotal: 1,
		},
		{
			name: "company owner without company name",
			csvData: `legacy_owner_id,owner_type,owner_first_name,owner_last_name,owner_email,owner_company_name,legacy_property_id,property_title,property_type,property_city,property_country,renter_phone,renter_type,renter_first_name,renter_last_name,lease_start_date,lease_end_date,lease_monthly_rent,lease_status
OWN-006,company,,,company@example.com,,,,,,,,,,,,,`,
			expectedValid: 0, // Missing company_name for company type
			expectedTotal: 1,
		},
		{
			name: "multiple records mixed validity",
			csvData: `legacy_owner_id,owner_type,owner_first_name,owner_last_name,owner_email,legacy_property_id,property_title,property_type,property_city,property_country,renter_phone,renter_type,renter_first_name,renter_last_name,lease_start_date,lease_end_date,lease_monthly_rent,lease_status
OWN-007,individual,Valid,Owner,valid@example.com,,,,,,,,,,,,
OWN-008,individual,,,invalid@example.com,,,,,,,,,,,,
OWN-009,individual,Another,Valid,another@example.com,,,,,,,,,,,,`,
			expectedValid: 2, // First and third are valid
			expectedTotal: 3,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			lines := parseSimpleCSV(tc.csvData)
			if len(lines) < 2 {
				t.Skip("Not enough CSV data")
			}

			headers := lines[0]
			validCount := 0

			for i := 1; i < len(lines); i++ {
				record := make(map[string]string)
				for j, value := range lines[i] {
					if j < len(headers) {
						record[headers[j]] = value
					}
				}

				errors := processor.ValidateRecord(ctx, record)
				if len(errors) == 0 {
					validCount++
				} else {
					t.Logf("Record %d validation errors:", i)
					for _, err := range errors {
						t.Logf("  - %s: %s (value: %s)", err.Column, err.Message, err.Value)
					}
				}
			}

			if validCount != tc.expectedValid {
				t.Errorf("Expected %d valid records, got %d", tc.expectedValid, validCount)
			}
		})
	}

	t.Log("✅ Legacy combo processor validation flow complete")
}

// TestLegacyComboProcessor_RowTypeDetection tests row type detection
func TestLegacyComboProcessor_RowTypeDetection(t *testing.T) {
	processor := importProcessors.NewLegacyComboImportProcessor(nil, nil, nil, nil, nil, nil, nil, nil)

	testCases := []struct {
		name     string
		record   map[string]string
		expected importProcessors.RowType
	}{
		{
			name: "owner only",
			record: map[string]string{
				"legacy_owner_id":  "OWN-001",
				"owner_first_name": "John",
				"owner_last_name":  "Doe",
				"owner_email":      "john@example.com",
			},
			expected: importProcessors.RowTypeOwnerOnly,
		},
		{
			name: "property only",
			record: map[string]string{
				"legacy_owner_id":    "OWN-001",
				"owner_first_name":   "John",
				"owner_last_name":    "Doe",
				"owner_email":        "john@example.com",
				"legacy_property_id": "PROP-001",
				"property_title":     "Test Property",
				"property_type":      "building",
				"property_city":      "Dakar",
				"property_country":   "Senegal",
			},
			expected: importProcessors.RowTypePropertyOnly,
		},
		{
			name: "renter only",
			record: map[string]string{
				"renter_phone":      "+221771234567",
				"renter_first_name": "Jane",
				"renter_last_name":  "Smith",
			},
			expected: importProcessors.RowTypeRenterOnly,
		},
		{
			name: "full lease",
			record: map[string]string{
				"legacy_owner_id":    "OWN-001",
				"legacy_property_id": "PROP-001",
				"renter_phone":       "+221771234567",
				"lease_start_date":   "2024-01-01",
				"lease_end_date":     "2024-12-31",
				"lease_monthly_rent": "50000000",
				"lease_status":       "active",
			},
			expected: importProcessors.RowTypeFullLease,
		},
		{
			name: "historical lease",
			record: map[string]string{
				"legacy_owner_id":    "OWN-001",
				"legacy_property_id": "PROP-001",
				"renter_phone":       "+221771234567",
				"lease_start_date":   "2020-01-01",
				"lease_end_date":     "2021-12-31",
				"lease_monthly_rent": "35000000",
				"lease_status":       "expired",
			},
			expected: importProcessors.RowTypeHistorical,
		},
		{
			name: "terminated historical",
			record: map[string]string{
				"legacy_owner_id":    "OWN-001",
				"legacy_property_id": "PROP-001",
				"renter_phone":       "+221771234567",
				"lease_start_date":   "2022-01-01",
				"lease_end_date":     "2022-06-30",
				"lease_monthly_rent": "40000000",
				"lease_status":       "terminated",
			},
			expected: importProcessors.RowTypeHistorical,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			rowType := processor.DetectRowType(tc.record)
			if rowType != tc.expected {
				t.Errorf("Expected row type %s, got %s", tc.expected, rowType)
			}
		})
	}

	t.Log("✅ Legacy combo processor row type detection complete")
}

// TestLegacyComboProcessor_CacheOperations tests cache behavior
func TestLegacyComboProcessor_CacheOperations(t *testing.T) {
	processor := importProcessors.NewLegacyComboImportProcessor(nil, nil, nil, nil, nil, nil, nil, nil)

	// Initially caches should be empty
	stats := processor.GetCacheStats()
	if stats["owners"] != 0 || stats["properties"] != 0 || stats["units"] != 0 || stats["renters"] != 0 {
		t.Error("Caches should be empty initially")
	}

	// Test that PreProcess clears caches (simulating import start)
	ctx := context.Background()
	if err := processor.PreProcess(ctx, nil); err != nil {
		t.Errorf("PreProcess failed: %v", err)
	}

	// Caches should still be empty after PreProcess
	stats = processor.GetCacheStats()
	if stats["owners"] != 0 || stats["properties"] != 0 {
		t.Error("Caches should be empty after PreProcess")
	}

	// Test ClearCaches
	processor.ClearCaches()
	stats = processor.GetCacheStats()
	if stats["owners"] != 0 || stats["properties"] != 0 || stats["units"] != 0 || stats["renters"] != 0 {
		t.Error("Caches should be empty after ClearCaches")
	}

	t.Log("✅ Legacy combo processor cache operations complete")
}

// TestLegacyComboProcessor_ValidateOnlyMode tests validation-only processing
func TestLegacyComboProcessor_ValidateOnlyMode(t *testing.T) {
	ctx := context.Background()
	processor := importProcessors.NewLegacyComboImportProcessor(nil, nil, nil, nil, nil, nil, nil, nil)

	record := map[string]string{
		"legacy_owner_id":  "OWN-001",
		"owner_type":       "individual",
		"owner_first_name": "John",
		"owner_last_name":  "Doe",
		"owner_email":      "john@example.com",
	}

	options := importDomain.ProcessOptions{
		ValidateOnly: true,
	}

	result, err := processor.ProcessRecord(ctx, record, domain.NewID(), domain.NewID(), options)
	if err != nil {
		t.Fatalf("ProcessRecord failed: %v", err)
	}

	if !result.Success {
		t.Error("Validation-only should succeed for valid record")
	}

	if result.Action != importDomain.ImportActionSkipped {
		t.Errorf("Expected action SKIPPED in validation-only mode, got %s", result.Action)
	}

	if len(result.ValidationErrors) > 0 {
		t.Errorf("Should have no validation errors for valid record, got %d", len(result.ValidationErrors))
	}

	t.Log("✅ Legacy combo processor validation-only mode complete")
}

// TestLegacyComboProcessor_Operations tests operation support
func TestLegacyComboProcessor_Operations(t *testing.T) {
	processor := importProcessors.NewLegacyComboImportProcessor(nil, nil, nil, nil, nil, nil, nil, nil)

	if !processor.SupportsOperation(importDomain.OperationCreate) {
		t.Error("Processor should support CREATE operation")
	}

	if !processor.SupportsOperation(importDomain.OperationValidate) {
		t.Error("Processor should support VALIDATE operation")
	}

	if processor.SupportsOperation(importDomain.OperationUpdate) {
		t.Error("Processor should not support UPDATE operation")
	}

	if processor.SupportsOperation(importDomain.OperationDelete) {
		t.Error("Processor should not support DELETE operation")
	}

	t.Log("✅ Legacy combo processor operations support complete")
}

// ============================================================================
// Helper Functions
// ============================================================================

// parseSimpleCSV is a basic CSV parser for testing
func parseSimpleCSV(csvData string) [][]string {
	var result [][]string
	lines := splitLines(csvData)

	for _, line := range lines {
		if line == "" {
			continue
		}
		fields := splitFields(line)
		result = append(result, fields)
	}

	return result
}

func splitLines(s string) []string {
	var lines []string
	current := ""

	for _, ch := range s {
		if ch == '\n' {
			lines = append(lines, current)
			current = ""
		} else if ch != '\r' {
			current += string(ch)
		}
	}

	if current != "" {
		lines = append(lines, current)
	}

	return lines
}

func splitFields(s string) []string {
	var fields []string
	current := ""

	for _, ch := range s {
		if ch == ',' {
			fields = append(fields, current)
			current = ""
		} else {
			current += string(ch)
		}
	}

	fields = append(fields, current)
	return fields
}

// TestRenterPaymentInvoiceProcessor_Registration verifies the invoice-native
// renter-payment importer (IF-11) registers under its own entity type — so it
// coexists with the legacy renter_payments importer (rollback path).
func TestRenterPaymentInvoiceProcessor_Registration(t *testing.T) {
	registry := importServices.NewImportProcessorRegistry()

	// Nil services are fine for registration/template checks.
	processor := importProcessors.NewRenterPaymentInvoiceImportProcessor(nil, nil, nil)
	if err := registry.Register(processor); err != nil {
		t.Fatalf("Failed to register invoice-native renter-payment processor: %v", err)
	}

	retrieved, err := registry.GetProcessor(importDomain.EntityTypeRenterPaymentsInvoice)
	if err != nil {
		t.Fatalf("Failed to get invoice-native renter-payment processor: %v", err)
	}
	if retrieved.GetEntityType() != importDomain.EntityTypeRenterPaymentsInvoice {
		t.Errorf("Entity type mismatch: got %s, want %s", retrieved.GetEntityType(), importDomain.EntityTypeRenterPaymentsInvoice)
	}

	tmpl := processor.GetTemplate()
	if tmpl.DisplayName == "" || tmpl.Description == "" || len(tmpl.SampleData) == 0 {
		t.Error("Template should have display name, description, and sample data")
	}
	// Key fields the invoice-native flow depends on.
	fieldMap := make(map[string]bool)
	for _, f := range tmpl.Fields {
		fieldMap[f.Name] = true
	}
	for _, required := range []string{"amount_paid", "transaction_reference", "legacy_invoice_id"} {
		if !fieldMap[required] {
			t.Errorf("Template missing required field: %s", required)
		}
	}

	t.Log("✅ Invoice-native renter-payment processor registered (coexists with legacy renter_payments)")
}
