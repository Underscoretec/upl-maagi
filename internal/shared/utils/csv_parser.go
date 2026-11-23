package utils

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"reflect"
	"strconv"
	"strings"
)

// CSVParser provides utilities for parsing CSV files
type CSVParser struct {
	delimiter    rune
	skipHeader   bool
	fieldMapping map[string]string // Maps CSV header to struct field name
}

// NewCSVParser creates a new CSV parser with default settings
func NewCSVParser() *CSVParser {
	return &CSVParser{
		delimiter:    ',',
		skipHeader:   true,
		fieldMapping: make(map[string]string),
	}
}

// WithDelimiter sets the CSV delimiter
func (p *CSVParser) WithDelimiter(delimiter rune) *CSVParser {
	p.delimiter = delimiter
	return p
}

// WithFieldMapping sets custom field mapping from CSV headers to struct fields
func (p *CSVParser) WithFieldMapping(mapping map[string]string) *CSVParser {
	p.fieldMapping = mapping
	return p
}

// ParseToStructs parses CSV data into a slice of structs
func (p *CSVParser) ParseToStructs(reader io.Reader, structType interface{}) ([]interface{}, []string, error) {
	csvReader := csv.NewReader(reader)
	csvReader.Comma = p.delimiter

	// Read all records
	records, err := csvReader.ReadAll()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) == 0 {
		return nil, nil, fmt.Errorf("CSV file is empty")
	}

	// Get headers
	headers := records[0]
	dataRecords := records[1:]

	if !p.skipHeader {
		dataRecords = records
	}

	// Get the struct type
	structValue := reflect.ValueOf(structType)
	if structValue.Kind() == reflect.Ptr {
		structValue = structValue.Elem()
	}
	structTypeRefl := structValue.Type()

	// Create field mapping from CSV headers to struct fields
	fieldMap := p.createFieldMapping(headers, structTypeRefl)

	// Parse records
	var results []interface{}
	var errors []string

	log.Println("Parsed data records:", dataRecords)
	for i, record := range dataRecords {
		rowNumber := i + 1
		if p.skipHeader {
			rowNumber = i + 2 // Account for header row
		}

		result, err := p.parseRecord(record, headers, fieldMap, structTypeRefl, rowNumber)
		if err != nil {
			errors = append(errors, fmt.Sprintf("Row %d: %s", rowNumber, err.Error()))
			continue
		}

		results = append(results, result)
	}

	return results, errors, nil
}

// createFieldMapping creates a mapping from CSV column indices to struct field names
func (p *CSVParser) createFieldMapping(headers []string, structType reflect.Type) map[int]string {
	fieldMap := make(map[int]string)

	for i, header := range headers {
		header = strings.TrimSpace(header)
		fieldName := p.findStructFieldForHeader(header, structType)
		if fieldName != "" {
			fieldMap[i] = fieldName
		}
	}

	return fieldMap
}

// findStructFieldForHeader finds the struct field that corresponds to a CSV header
func (p *CSVParser) findStructFieldForHeader(header string, structType reflect.Type) string {
	// Check custom mapping first
	if mappedField, exists := p.fieldMapping[header]; exists {
		return mappedField
	}

	headerLower := strings.ToLower(strings.ReplaceAll(header, " ", "_"))

	for i := 0; i < structType.NumField(); i++ {
		field := structType.Field(i)

		// Check csv tag
		if csvTag := field.Tag.Get("csv"); csvTag != "" && csvTag != "-" {
			if strings.ToLower(csvTag) == headerLower {
				return field.Name
			}
		}

		// Check json tag
		if jsonTag := field.Tag.Get("json"); jsonTag != "" && jsonTag != "-" {
			jsonName := strings.Split(jsonTag, ",")[0]
			if strings.ToLower(jsonName) == headerLower {
				return field.Name
			}
		}

		// Check field name
		if strings.ToLower(field.Name) == headerLower {
			return field.Name
		}

		// Check snake_case conversion of field name
		if strings.ToLower(toSnakeCase(field.Name)) == headerLower {
			return field.Name
		}
	}

	return ""
}

// parseRecord parses a single CSV record into a struct
func (p *CSVParser) parseRecord(record []string, headers []string, fieldMap map[int]string, structType reflect.Type, rowNumber int) (interface{}, error) {
	// Create new struct instance
	structValue := reflect.New(structType).Elem()

	// Set RowNumber field if it exists
	if rowNumberField := structValue.FieldByName("RowNumber"); rowNumberField.IsValid() && rowNumberField.CanSet() {
		rowNumberField.SetInt(int64(rowNumber))
	}

	// Parse each field
	for colIndex, value := range record {
		if colIndex >= len(headers) {
			continue
		}

		fieldName, exists := fieldMap[colIndex]
		if !exists {
			continue
		}

		field := structValue.FieldByName(fieldName)
		if !field.IsValid() || !field.CanSet() {
			continue
		}

		if err := p.setFieldValue(field, strings.TrimSpace(value)); err != nil {
			return nil, fmt.Errorf("field %s (%s): %w", fieldName, headers[colIndex], err)
		}
	}

	return structValue.Addr().Interface(), nil
}

// setFieldValue sets the value of a struct field from a string
func (p *CSVParser) setFieldValue(field reflect.Value, value string) error {
	if value == "" {
		return nil // Leave as zero value
	}

	switch field.Kind() {
	case reflect.String:
		field.SetString(value)

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if intVal, err := strconv.ParseInt(value, 10, 64); err != nil {
			return fmt.Errorf("invalid integer: %s", value)
		} else {
			field.SetInt(intVal)
		}

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if uintVal, err := strconv.ParseUint(value, 10, 64); err != nil {
			return fmt.Errorf("invalid unsigned integer: %s", value)
		} else {
			field.SetUint(uintVal)
		}

	case reflect.Float32, reflect.Float64:
		if floatVal, err := strconv.ParseFloat(value, 64); err != nil {
			return fmt.Errorf("invalid float: %s", value)
		} else {
			field.SetFloat(floatVal)
		}

	case reflect.Bool:
		boolVal := parseBoolString(value)
		field.SetBool(boolVal)

	default:
		return fmt.Errorf("unsupported field type: %s", field.Kind())
	}

	return nil
}

// toSnakeCase converts camelCase to snake_case
func toSnakeCase(str string) string {
	var result strings.Builder
	for i, r := range str {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}

// parseBoolString parses a boolean string (true/false, yes/no, 1/0)
func parseBoolString(boolStr string) bool {
	boolStr = strings.ToLower(strings.TrimSpace(boolStr))
	return boolStr == "true" || boolStr == "yes" || boolStr == "1" || boolStr == "y"
}

// CSVHeaders represents the expected headers for each import type
var CSVHeaders = map[string][]string{
	"owners": {
		"owner_type", "first_name", "last_name", "company_name", "manager_name",
		"email", "phone", "profession", "nationality", "date_of_birth", "place_of_birth",
		"address_street", "address_city", "address_postal_code", "address_country",
		"tax_management_preference", "default_commission_type", "default_commission_value",
		"bank_name", "bank_code", "account_number", "account_holder_name", "iban",
		"status", "notes",
	},
	"properties": {
		"title", "description", "property_type", "property_status", "owner_email",
		"address_street", "address_city", "address_region", "address_country",
		"neighborhood", "postal_code", "latitude", "longitude",
		"total_area", "living_area", "land_area", "bedrooms", "bathrooms",
		"floors", "parking_spaces", "year_built", "condition", "furnishing",
		"has_garden", "has_pool", "has_balcony", "has_terrace", "has_elevator",
		"has_security", "has_air_conditioning", "has_central_heating", "has_fireplace",
		"has_storage", "pet_friendly", "accessible_design",
		"electricity_available", "water_available", "gas_available", "internet_available",
		"purchase_price", "purchase_currency", "current_value", "current_currency",
		"title_deed_number", "legal_ownership", "tax_id", "additional_features", "notes",
	},
	"renters": {
		"first_name", "last_name", "email", "phone", "date_of_birth",
		"government_id", "government_id_type",
		"emergency_contact_name", "emergency_contact_relationship",
		"emergency_contact_phone", "emergency_contact_email",
		"employer_name", "job_title", "employment_type", "monthly_income", "income_currency",
		"credit_score", "bank_name", "bank_account_number",
		"max_rent", "rent_currency", "preferred_areas", "min_bedrooms", "min_bathrooms",
		"pet_friendly", "furnished_required", "parking_required", "preferred_move_in",
		"status", "verification_status", "notes",
	},
}

// GenerateCSVTemplate generates a CSV template with headers for the specified import type
func GenerateCSVTemplate(importType string) (string, error) {
	headers, exists := CSVHeaders[importType]
	if !exists {
		return "", fmt.Errorf("unknown import type: %s", importType)
	}

	return strings.Join(headers, ",") + "\n", nil
}
