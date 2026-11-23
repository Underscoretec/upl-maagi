package services

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

// ManifestEntry represents a single row in the manifest.csv
type ManifestEntry struct {
	FileName               string // Required: path to file within ZIP (e.g., "documents/invoice.pdf")
	EntityType             string // Required: type of entity to link to (e.g., "owner", "renter", "property", "lease")
	EntityID               string // Required: human-readable identifier OR UUID
	Category               string // Optional: file category (e.g., "financial_document", "contract_document")
	Description            string // Optional: file description
	SecurityClassification string // Optional: "standard", "sensitive", "highly_sensitive"
}

// ParseManifest reads a manifest CSV from the given reader and returns parsed entries
func ParseManifest(reader io.Reader) ([]ManifestEntry, error) {
	// Read all content to handle BOM and create clean reader
	content, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest content: %w", err)
	}

	// Strip UTF-8 BOM if present (0xEF 0xBB 0xBF)
	if len(content) >= 3 && content[0] == 0xEF && content[1] == 0xBB && content[2] == 0xBF {
		content = content[3:]
	}

	// Create CSV reader from cleaned content
	csvReader := csv.NewReader(bytes.NewReader(content))
	csvReader.LazyQuotes = true
	csvReader.TrimLeadingSpace = true
	csvReader.FieldsPerRecord = -1 // Allow variable number of fields

	// Read header row
	headers, err := csvReader.Read()
	if err != nil {
		if err == io.EOF {
			return nil, fmt.Errorf("manifest file is empty: no header row found")
		}
		return nil, fmt.Errorf("failed to read header row: %w", err)
	}

	// Normalize headers to lowercase and trim whitespace
	normalizedHeaders := make([]string, len(headers))
	for i, header := range headers {
		normalizedHeaders[i] = strings.ToLower(strings.TrimSpace(header))
	}

	// Validate required columns exist and map column indices
	requiredColumns := []string{"file_name", "entity_type", "entity_id"}
	columnIndices := make(map[string]int)

	for _, required := range requiredColumns {
		found := false
		for i, header := range normalizedHeaders {
			if header == required {
				columnIndices[required] = i
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("required column missing: %s", required)
		}
	}

	// Map optional column indices
	optionalColumns := []string{"category", "description", "security_classification"}
	for _, optional := range optionalColumns {
		for i, header := range normalizedHeaders {
			if header == optional {
				columnIndices[optional] = i
				break
			}
		}
	}

	// Read data rows
	entries := make([]ManifestEntry, 0)
	rowNumber := 0 // Data rows start at 1

	for {
		row, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		rowNumber++
		if err != nil {
			return nil, fmt.Errorf("failed to read row %d: %w", rowNumber, err)
		}

		// Helper function to safely get field value
		getField := func(fieldName string) string {
			idx, exists := columnIndices[fieldName]
			if !exists || idx >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[idx])
		}

		// Extract fields
		fileName := getField("file_name")
		entityType := getField("entity_type")
		entityID := getField("entity_id")
		category := getField("category")
		description := getField("description")
		securityClassification := getField("security_classification")

		// Validate required fields
		if fileName == "" {
			return nil, fmt.Errorf("row %d: file_name cannot be empty", rowNumber)
		}
		if entityType == "" {
			return nil, fmt.Errorf("row %d: entity_type cannot be empty", rowNumber)
		}
		if entityID == "" {
			return nil, fmt.Errorf("row %d: entity_id cannot be empty", rowNumber)
		}

		// Create entry
		entry := ManifestEntry{
			FileName:               fileName,
			EntityType:             entityType,
			EntityID:               entityID,
			Category:               category,
			Description:            description,
			SecurityClassification: securityClassification,
		}

		entries = append(entries, entry)
	}

	return entries, nil
}
