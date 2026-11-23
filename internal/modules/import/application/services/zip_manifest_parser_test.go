package services

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseManifest_Valid(t *testing.T) {
	csv := "file_name,entity_type,entity_id,category,description,security_classification\n" +
		"documents/invoice.pdf,owner,owner@example.com,financial_document,Tax invoice 2025,sensitive\n" +
		"contracts/lease.pdf,lease,LEASE-001,contract_document,Main lease agreement,standard\n" +
		"photos/property.jpg,property,PROP-123,image,Front view,standard\n"

	entries, err := ParseManifest(strings.NewReader(csv))

	require.NoError(t, err)
	require.Len(t, entries, 3)

	// Verify first entry
	assert.Equal(t, "documents/invoice.pdf", entries[0].FileName)
	assert.Equal(t, "owner", entries[0].EntityType)
	assert.Equal(t, "owner@example.com", entries[0].EntityID)
	assert.Equal(t, "financial_document", entries[0].Category)
	assert.Equal(t, "Tax invoice 2025", entries[0].Description)
	assert.Equal(t, "sensitive", entries[0].SecurityClassification)

	// Verify second entry
	assert.Equal(t, "contracts/lease.pdf", entries[1].FileName)
	assert.Equal(t, "lease", entries[1].EntityType)
	assert.Equal(t, "LEASE-001", entries[1].EntityID)
	assert.Equal(t, "contract_document", entries[1].Category)
	assert.Equal(t, "Main lease agreement", entries[1].Description)
	assert.Equal(t, "standard", entries[1].SecurityClassification)

	// Verify third entry
	assert.Equal(t, "photos/property.jpg", entries[2].FileName)
	assert.Equal(t, "property", entries[2].EntityType)
	assert.Equal(t, "PROP-123", entries[2].EntityID)
	assert.Equal(t, "image", entries[2].Category)
	assert.Equal(t, "Front view", entries[2].Description)
	assert.Equal(t, "standard", entries[2].SecurityClassification)
}

func TestParseManifest_RequiredColumnsOnly(t *testing.T) {
	csv := "file_name,entity_type,entity_id\n" +
		"documents/invoice.pdf,owner,owner@example.com\n" +
		"contracts/lease.pdf,lease,LEASE-001\n"

	entries, err := ParseManifest(strings.NewReader(csv))

	require.NoError(t, err)
	require.Len(t, entries, 2)

	// Verify first entry has required fields and empty optional fields
	assert.Equal(t, "documents/invoice.pdf", entries[0].FileName)
	assert.Equal(t, "owner", entries[0].EntityType)
	assert.Equal(t, "owner@example.com", entries[0].EntityID)
	assert.Equal(t, "", entries[0].Category)
	assert.Equal(t, "", entries[0].Description)
	assert.Equal(t, "", entries[0].SecurityClassification)

	// Verify second entry
	assert.Equal(t, "contracts/lease.pdf", entries[1].FileName)
	assert.Equal(t, "lease", entries[1].EntityType)
	assert.Equal(t, "LEASE-001", entries[1].EntityID)
	assert.Equal(t, "", entries[1].Category)
	assert.Equal(t, "", entries[1].Description)
	assert.Equal(t, "", entries[1].SecurityClassification)
}

func TestParseManifest_MissingRequiredColumns(t *testing.T) {
	// Missing entity_type column
	csv := "file_name,entity_id,category\n" +
		"documents/invoice.pdf,owner@example.com,financial_document\n"

	entries, err := ParseManifest(strings.NewReader(csv))

	require.Error(t, err)
	assert.Nil(t, entries)
	assert.Contains(t, err.Error(), "required column missing: entity_type")
}

func TestParseManifest_MissingMultipleRequiredColumns(t *testing.T) {
	// Missing entity_type and entity_id columns
	csv := "file_name,category\n" +
		"documents/invoice.pdf,financial_document\n"

	entries, err := ParseManifest(strings.NewReader(csv))

	require.Error(t, err)
	assert.Nil(t, entries)
	// Should fail on first missing column check
	assert.Contains(t, err.Error(), "required column missing")
}

func TestParseManifest_EmptyRequiredField(t *testing.T) {
	// Second row has empty file_name
	csv := "file_name,entity_type,entity_id\n" +
		"documents/invoice.pdf,owner,owner@example.com\n" +
		",lease,LEASE-001\n"

	entries, err := ParseManifest(strings.NewReader(csv))

	require.Error(t, err)
	assert.Nil(t, entries)
	assert.Contains(t, err.Error(), "row 2")
	assert.Contains(t, err.Error(), "file_name cannot be empty")
}

func TestParseManifest_EmptyEntityType(t *testing.T) {
	csv := "file_name,entity_type,entity_id\n" +
		"documents/invoice.pdf,,owner@example.com\n"

	entries, err := ParseManifest(strings.NewReader(csv))

	require.Error(t, err)
	assert.Nil(t, entries)
	assert.Contains(t, err.Error(), "row 1")
	assert.Contains(t, err.Error(), "entity_type cannot be empty")
}

func TestParseManifest_EmptyEntityID(t *testing.T) {
	csv := "file_name,entity_type,entity_id\n" +
		"documents/invoice.pdf,owner,\n"

	entries, err := ParseManifest(strings.NewReader(csv))

	require.Error(t, err)
	assert.Nil(t, entries)
	assert.Contains(t, err.Error(), "row 1")
	assert.Contains(t, err.Error(), "entity_id cannot be empty")
}

func TestParseManifest_WithBOM(t *testing.T) {
	// UTF-8 BOM: 0xEF 0xBB 0xBF
	csvWithBOM := "\xEF\xBB\xBF" +
		"file_name,entity_type,entity_id,category\n" +
		"documents/invoice.pdf,owner,owner@example.com,financial_document\n"

	entries, err := ParseManifest(strings.NewReader(csvWithBOM))

	require.NoError(t, err)
	require.Len(t, entries, 1)

	assert.Equal(t, "documents/invoice.pdf", entries[0].FileName)
	assert.Equal(t, "owner", entries[0].EntityType)
	assert.Equal(t, "owner@example.com", entries[0].EntityID)
	assert.Equal(t, "financial_document", entries[0].Category)
}

func TestParseManifest_EmptyFile(t *testing.T) {
	csv := ""

	entries, err := ParseManifest(strings.NewReader(csv))

	require.Error(t, err)
	assert.Nil(t, entries)
	assert.Contains(t, err.Error(), "manifest file is empty")
}

func TestParseManifest_HeadersOnly(t *testing.T) {
	csv := "file_name,entity_type,entity_id,category,description,security_classification\n"

	entries, err := ParseManifest(strings.NewReader(csv))

	require.NoError(t, err)
	assert.NotNil(t, entries)
	assert.Len(t, entries, 0)
}

func TestParseManifest_WhitespaceHandling(t *testing.T) {
	// Test that leading/trailing whitespace in headers and fields is properly trimmed
	csv := " file_name , entity_type , entity_id \n" +
		" documents/invoice.pdf , owner , owner@example.com \n"

	entries, err := ParseManifest(strings.NewReader(csv))

	require.NoError(t, err)
	require.Len(t, entries, 1)

	assert.Equal(t, "documents/invoice.pdf", entries[0].FileName)
	assert.Equal(t, "owner", entries[0].EntityType)
	assert.Equal(t, "owner@example.com", entries[0].EntityID)
}

func TestParseManifest_CaseInsensitiveHeaders(t *testing.T) {
	// Headers in mixed case should be normalized
	csv := "File_Name,ENTITY_TYPE,Entity_Id\n" +
		"documents/invoice.pdf,owner,owner@example.com\n"

	entries, err := ParseManifest(strings.NewReader(csv))

	require.NoError(t, err)
	require.Len(t, entries, 1)

	assert.Equal(t, "documents/invoice.pdf", entries[0].FileName)
	assert.Equal(t, "owner", entries[0].EntityType)
	assert.Equal(t, "owner@example.com", entries[0].EntityID)
}

func TestParseManifest_ExtraColumns(t *testing.T) {
	// CSV with extra columns not in the schema should be ignored
	csv := "file_name,entity_type,entity_id,extra_column,another_column\n" +
		"documents/invoice.pdf,owner,owner@example.com,extra_value,another_value\n"

	entries, err := ParseManifest(strings.NewReader(csv))

	require.NoError(t, err)
	require.Len(t, entries, 1)

	assert.Equal(t, "documents/invoice.pdf", entries[0].FileName)
	assert.Equal(t, "owner", entries[0].EntityType)
	assert.Equal(t, "owner@example.com", entries[0].EntityID)
}

func TestParseManifest_VariableFieldCounts(t *testing.T) {
	// Some rows might have fewer fields than others (FieldsPerRecord = -1)
	csv := "file_name,entity_type,entity_id,category\n" +
		"documents/invoice.pdf,owner,owner@example.com,financial_document\n" +
		"contracts/lease.pdf,lease,LEASE-001\n" // Missing category field

	entries, err := ParseManifest(strings.NewReader(csv))

	require.NoError(t, err)
	require.Len(t, entries, 2)

	assert.Equal(t, "financial_document", entries[0].Category)
	assert.Equal(t, "", entries[1].Category) // Missing field treated as empty
}

func TestParseManifest_QuotedFields(t *testing.T) {
	// Test handling of quoted fields with commas and special characters
	csv := `file_name,entity_type,entity_id,description
"documents/invoice, final.pdf",owner,owner@example.com,"Tax invoice, Q4 2025"
`

	entries, err := ParseManifest(strings.NewReader(csv))

	require.NoError(t, err)
	require.Len(t, entries, 1)

	assert.Equal(t, "documents/invoice, final.pdf", entries[0].FileName)
	assert.Equal(t, "Tax invoice, Q4 2025", entries[0].Description)
}
