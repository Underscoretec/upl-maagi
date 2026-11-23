package processors

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"testing"

	filesDomain "maagi/internal/modules/files/domain"
	importServices "maagi/internal/modules/import/application/services"
	"maagi/internal/modules/import/application/services/resolvers"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Mock implementations

type mockDocumentFileService struct {
	saveUploadedFile           func(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID) (string, error)
	saveUploadedFileWithEntity func(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID, entityType string, entityID domain.ID, category filesDomain.FileCategory) (string, error)
}

func (m *mockDocumentFileService) SaveUploadedFile(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID) (string, error) {
	if m.saveUploadedFile != nil {
		return m.saveUploadedFile(ctx, file, fileName, contentType, tenantID)
	}
	return domain.NewID().String(), nil
}

func (m *mockDocumentFileService) SaveUploadedFileWithEntity(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID, entityType string, entityID domain.ID, category filesDomain.FileCategory) (string, error) {
	if m.saveUploadedFileWithEntity != nil {
		return m.saveUploadedFileWithEntity(ctx, file, fileName, contentType, tenantID, entityType, entityID, category)
	}
	return domain.NewID().String(), nil
}

type mockLogger struct{}

func (m *mockLogger) Debug(msg string, fields ...domain.Field)  {}
func (m *mockLogger) Info(msg string, fields ...domain.Field)   {}
func (m *mockLogger) Warn(msg string, fields ...domain.Field)   {}
func (m *mockLogger) Error(msg string, fields ...domain.Field)  {}
func (m *mockLogger) Fatal(msg string, fields ...domain.Field)  {}
func (m *mockLogger) With(fields ...domain.Field) domain.Logger { return m }

// Helper functions

func createTestZipWithManifest(files map[string][]byte) []byte {
	buf := new(bytes.Buffer)
	w := zip.NewWriter(buf)
	for name, content := range files {
		f, _ := w.Create(name)
		f.Write(content)
	}
	w.Close()
	return buf.Bytes()
}

func setupTestProcessor(fileService DocumentFileService) *DocumentImportProcessor {
	logger := &mockLogger{}
	zipExtractor := importServices.NewZipExtractor()

	// Create entity resolver registry with UUID fallback
	uuidResolver := resolvers.NewUUIDResolver()
	registry := importServices.NewEntityResolverRegistry(uuidResolver)

	return NewDocumentImportProcessor(fileService, zipExtractor, registry, logger)
}

// Tests

func TestDocumentImportProcessor_GetEntityType(t *testing.T) {
	processor := setupTestProcessor(&mockDocumentFileService{})

	entityType := processor.GetEntityType()

	assert.Equal(t, importDomain.EntityTypeDocuments, entityType)
}

func TestDocumentImportProcessor_GetTemplate(t *testing.T) {
	processor := setupTestProcessor(&mockDocumentFileService{})

	template := processor.GetTemplate()

	assert.NotNil(t, template)
	assert.Equal(t, importDomain.EntityTypeDocuments, template.EntityType)
	assert.Equal(t, "Documents", template.DisplayName)
	assert.Len(t, template.Fields, 6)
	assert.Contains(t, template.SupportedFormats, "zip")

	// Verify required fields
	requiredFields := []string{"file_name", "entity_type", "entity_id"}
	for _, fieldName := range requiredFields {
		found := false
		for _, field := range template.Fields {
			if field.Name == fieldName {
				assert.True(t, field.Required, "field %s should be required", fieldName)
				found = true
				break
			}
		}
		assert.True(t, found, "required field %s not found", fieldName)
	}
}

func TestDocumentImportProcessor_ValidateRecord(t *testing.T) {
	processor := setupTestProcessor(&mockDocumentFileService{})
	ctx := context.Background()

	tests := []struct {
		name          string
		record        map[string]string
		expectedValid bool
		expectedCol   string
	}{
		{
			name: "valid record with all fields",
			record: map[string]string{
				"file_name":               "contract.pdf",
				"entity_type":             "property",
				"entity_id":               "550e8400-e29b-41d4-a716-446655440000",
				"category":                "contract",
				"description":             "Lease contract",
				"security_classification": "sensitive",
			},
			expectedValid: true,
		},
		{
			name: "valid record with only required fields",
			record: map[string]string{
				"file_name":   "document.pdf",
				"entity_type": "lease",
				"entity_id":   "123e4567-e89b-12d3-a456-426614174000",
			},
			expectedValid: true,
		},
		{
			name: "missing file_name",
			record: map[string]string{
				"entity_type": "property",
				"entity_id":   "550e8400-e29b-41d4-a716-446655440000",
			},
			expectedValid: false,
			expectedCol:   "file_name",
		},
		{
			name: "missing entity_type",
			record: map[string]string{
				"file_name": "contract.pdf",
				"entity_id": "550e8400-e29b-41d4-a716-446655440000",
			},
			expectedValid: false,
			expectedCol:   "entity_type",
		},
		{
			name: "missing entity_id",
			record: map[string]string{
				"file_name":   "contract.pdf",
				"entity_type": "property",
			},
			expectedValid: false,
			expectedCol:   "entity_id",
		},
		{
			name: "invalid security_classification",
			record: map[string]string{
				"file_name":               "document.pdf",
				"entity_type":             "property",
				"entity_id":               "550e8400-e29b-41d4-a716-446655440000",
				"security_classification": "top_secret",
			},
			expectedValid: false,
			expectedCol:   "security_classification",
		},
		{
			name: "category too long",
			record: map[string]string{
				"file_name":   "document.pdf",
				"entity_type": "property",
				"entity_id":   "550e8400-e29b-41d4-a716-446655440000",
				"category":    string(make([]byte, 101)),
			},
			expectedValid: false,
			expectedCol:   "category",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := processor.ValidateRecord(ctx, tt.record)

			if tt.expectedValid {
				assert.Empty(t, errors, "expected no validation errors")
			} else {
				assert.NotEmpty(t, errors, "expected validation errors")
				if tt.expectedCol != "" {
					found := false
					for _, err := range errors {
						if err.Column == tt.expectedCol {
							found = true
							break
						}
					}
					assert.True(t, found, "expected error for column %s", tt.expectedCol)
				}
			}
		})
	}
}

func TestDocumentImportProcessor_ProcessRecord_Success(t *testing.T) {
	// Create test ZIP with a PDF file
	testFiles := map[string][]byte{
		"manifest.csv": []byte("file_name,entity_type,entity_id\ncontract.pdf,property,550e8400-e29b-41d4-a716-446655440000\n"),
		"contract.pdf": []byte("%PDF-1.4 test content"),
	}
	zipData := createTestZipWithManifest(testFiles)

	// Mock file service - verify entity metadata is passed through
	var uploadedFileName string
	var uploadedContentType string
	var uploadedEntityType string
	var uploadedEntityID domain.ID
	var uploadedCategory filesDomain.FileCategory
	mockFileService := &mockDocumentFileService{
		saveUploadedFileWithEntity: func(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID, entityType string, entityID domain.ID, category filesDomain.FileCategory) (string, error) {
			uploadedFileName = fileName
			uploadedContentType = contentType
			uploadedEntityType = entityType
			uploadedEntityID = entityID
			uploadedCategory = category
			return "file-id-123", nil
		},
	}

	processor := setupTestProcessor(mockFileService)

	// Set ZIP data
	err := processor.SetZipData(zipData)
	require.NoError(t, err)

	// Process record
	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()
	propertyID, _ := domain.ParseID("550e8400-e29b-41d4-a716-446655440000")

	record := map[string]string{
		"file_name":   "contract.pdf",
		"entity_type": "property",
		"entity_id":   propertyID.String(),
		"category":    "contract",
		"description": "Lease contract",
	}

	result, err := processor.ProcessRecord(ctx, record, tenantID, userID, importDomain.ProcessOptions{})

	// Assertions
	require.NoError(t, err)
	assert.True(t, result.Success)
	assert.Equal(t, importDomain.ImportActionCreated, result.Action)
	assert.NotNil(t, result.EntityID)
	assert.Equal(t, "contract.pdf", uploadedFileName)
	assert.Equal(t, "application/pdf", uploadedContentType)

	// Verify entity metadata was passed to file service
	assert.Equal(t, "property", uploadedEntityType)
	assert.Equal(t, propertyID, uploadedEntityID)
	assert.Equal(t, filesDomain.FileCategoryContractDocument, uploadedCategory)

	// Check metadata
	assert.Equal(t, "file-id-123", result.Metadata["file_id"])
	assert.Equal(t, "contract.pdf", result.Metadata["file_name"])
	assert.Equal(t, "property", result.Metadata["entity_type"])
	assert.Equal(t, propertyID.String(), result.Metadata["entity_id"])
	assert.Equal(t, "contract", result.Metadata["category"])
	assert.Equal(t, "Lease contract", result.Metadata["description"])
}

func TestDocumentImportProcessor_ProcessRecord_FileNotInZip(t *testing.T) {
	// Create test ZIP without the referenced file
	testFiles := map[string][]byte{
		"manifest.csv": []byte("file_name,entity_type,entity_id\ncontract.pdf,property,550e8400-e29b-41d4-a716-446655440000\n"),
		"other.pdf":    []byte("other content"),
	}
	zipData := createTestZipWithManifest(testFiles)

	processor := setupTestProcessor(&mockDocumentFileService{})

	err := processor.SetZipData(zipData)
	require.NoError(t, err)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	record := map[string]string{
		"file_name":   "contract.pdf",
		"entity_type": "property",
		"entity_id":   "550e8400-e29b-41d4-a716-446655440000",
	}

	result, err := processor.ProcessRecord(ctx, record, tenantID, userID, importDomain.ProcessOptions{})

	require.NoError(t, err)
	assert.False(t, result.Success)
	assert.Equal(t, importDomain.ImportActionFailed, result.Action)
	require.NotEmpty(t, result.ProcessingErrors)
	assert.Contains(t, result.ProcessingErrors[0].Message, "contract.pdf")
}

func TestDocumentImportProcessor_ProcessRecord_InvalidFileExtension(t *testing.T) {
	// Create test ZIP with an executable file
	testFiles := map[string][]byte{
		"manifest.csv": []byte("file_name,entity_type,entity_id\nmalware.exe,property,550e8400-e29b-41d4-a716-446655440000\n"),
		"malware.exe":  []byte("executable content"),
	}
	zipData := createTestZipWithManifest(testFiles)

	processor := setupTestProcessor(&mockDocumentFileService{})

	err := processor.SetZipData(zipData)
	require.NoError(t, err)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	record := map[string]string{
		"file_name":   "malware.exe",
		"entity_type": "property",
		"entity_id":   "550e8400-e29b-41d4-a716-446655440000",
	}

	result, err := processor.ProcessRecord(ctx, record, tenantID, userID, importDomain.ProcessOptions{})

	require.NoError(t, err)
	assert.False(t, result.Success)
	assert.Equal(t, importDomain.ImportActionFailed, result.Action)
	require.NotEmpty(t, result.ProcessingErrors)
	assert.Contains(t, result.ProcessingErrors[0].Message, "extension not allowed")
}

func TestDocumentImportProcessor_ProcessRecord_EntityResolutionFailure(t *testing.T) {
	// Create test ZIP
	testFiles := map[string][]byte{
		"manifest.csv": []byte("file_name,entity_type,entity_id\ncontract.pdf,property,invalid-uuid\n"),
		"contract.pdf": []byte("content"),
	}
	zipData := createTestZipWithManifest(testFiles)

	processor := setupTestProcessor(&mockDocumentFileService{})

	err := processor.SetZipData(zipData)
	require.NoError(t, err)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	record := map[string]string{
		"file_name":   "contract.pdf",
		"entity_type": "property",
		"entity_id":   "invalid-uuid",
	}

	result, err := processor.ProcessRecord(ctx, record, tenantID, userID, importDomain.ProcessOptions{})

	require.NoError(t, err)
	assert.False(t, result.Success)
	assert.Equal(t, importDomain.ImportActionFailed, result.Action)
	require.NotEmpty(t, result.ProcessingErrors)
	assert.Contains(t, result.ProcessingErrors[0].Message, "failed to resolve entity")
}

func TestDocumentImportProcessor_ProcessRecord_FileUploadFailure(t *testing.T) {
	// Create test ZIP
	testFiles := map[string][]byte{
		"manifest.csv": []byte("file_name,entity_type,entity_id\ncontract.pdf,property,550e8400-e29b-41d4-a716-446655440000\n"),
		"contract.pdf": []byte("content"),
	}
	zipData := createTestZipWithManifest(testFiles)

	// Mock file service that returns error
	mockFileService := &mockDocumentFileService{
		saveUploadedFileWithEntity: func(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID, entityType string, entityID domain.ID, category filesDomain.FileCategory) (string, error) {
			return "", assert.AnError
		},
	}

	processor := setupTestProcessor(mockFileService)

	err := processor.SetZipData(zipData)
	require.NoError(t, err)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	record := map[string]string{
		"file_name":   "contract.pdf",
		"entity_type": "property",
		"entity_id":   "550e8400-e29b-41d4-a716-446655440000",
	}

	result, err := processor.ProcessRecord(ctx, record, tenantID, userID, importDomain.ProcessOptions{})

	require.NoError(t, err)
	assert.False(t, result.Success)
	assert.Equal(t, importDomain.ImportActionFailed, result.Action)
	require.NotEmpty(t, result.ProcessingErrors)
	assert.Contains(t, result.ProcessingErrors[0].Message, "failed to upload file")
}

func TestDocumentImportProcessor_ProcessRecord_WithSubdirectory(t *testing.T) {
	// Create test ZIP with file in subdirectory
	testFiles := map[string][]byte{
		"manifest.csv":        []byte("file_name,entity_type,entity_id\ncontracts/lease.pdf,property,550e8400-e29b-41d4-a716-446655440000\n"),
		"contracts/lease.pdf": []byte("content"),
	}
	zipData := createTestZipWithManifest(testFiles)

	var uploadedFileName string
	mockFileService := &mockDocumentFileService{
		saveUploadedFileWithEntity: func(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID, entityType string, entityID domain.ID, category filesDomain.FileCategory) (string, error) {
			uploadedFileName = fileName
			return "file-id-123", nil
		},
	}

	processor := setupTestProcessor(mockFileService)

	err := processor.SetZipData(zipData)
	require.NoError(t, err)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	record := map[string]string{
		"file_name":   "contracts/lease.pdf",
		"entity_type": "property",
		"entity_id":   "550e8400-e29b-41d4-a716-446655440000",
	}

	result, err := processor.ProcessRecord(ctx, record, tenantID, userID, importDomain.ProcessOptions{})

	require.NoError(t, err)
	assert.True(t, result.Success)
	// Base name should be extracted
	assert.Equal(t, "lease.pdf", uploadedFileName)
	// But original path should be preserved in metadata
	assert.Equal(t, "contracts/lease.pdf", result.Metadata["original_path"])
}

func TestDocumentImportProcessor_PreProcess_NoZipData(t *testing.T) {
	processor := setupTestProcessor(&mockDocumentFileService{})

	ctx := context.Background()
	job := &importDomain.ImportJob{}
	job.ID = domain.NewID()

	err := processor.PreProcess(ctx, job)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "ZIP archive not set")
}

func TestDocumentImportProcessor_PreProcess_WithZipData(t *testing.T) {
	testFiles := map[string][]byte{
		"manifest.csv": []byte("file_name,entity_type,entity_id\n"),
		"test.pdf":     []byte("content"),
	}
	zipData := createTestZipWithManifest(testFiles)

	processor := setupTestProcessor(&mockDocumentFileService{})

	err := processor.SetZipData(zipData)
	require.NoError(t, err)

	ctx := context.Background()
	job := &importDomain.ImportJob{}
	job.ID = domain.NewID()

	err = processor.PreProcess(ctx, job)

	assert.NoError(t, err)
}

func TestDocumentImportProcessor_PostProcess(t *testing.T) {
	processor := setupTestProcessor(&mockDocumentFileService{})

	ctx := context.Background()
	job := &importDomain.ImportJob{}
	job.ID = domain.NewID()
	results := &importDomain.BatchResults{
		TotalRecords: 10,
		SuccessCount: 8,
		FailedCount:  2,
	}

	err := processor.PostProcess(ctx, job, results)

	assert.NoError(t, err)
}

func TestDocumentImportProcessor_SupportsOperation(t *testing.T) {
	processor := setupTestProcessor(&mockDocumentFileService{})

	tests := []struct {
		operation importDomain.Operation
		supported bool
	}{
		{importDomain.OperationCreate, true},
		{importDomain.OperationUpdate, false},
		{importDomain.OperationDelete, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.operation), func(t *testing.T) {
			result := processor.SupportsOperation(tt.operation)
			assert.Equal(t, tt.supported, result)
		})
	}
}

func TestMapCategoryToFileCategory(t *testing.T) {
	tests := []struct {
		category string
		expected filesDomain.FileCategory
	}{
		{"contract", filesDomain.FileCategoryContractDocument},
		{"Contract", filesDomain.FileCategoryContractDocument},
		{"CONTRACT", filesDomain.FileCategoryContractDocument},
		{"invoice", filesDomain.FileCategoryFinancialDocument},
		{"photo", filesDomain.FileCategoryPropertyImage},
		{"lease", filesDomain.FileCategoryLeaseDocument},
		{"legal", filesDomain.FileCategoryLegalDocument},
		{"maintenance", filesDomain.FileCategoryMaintenancePhoto},
		{"financial", filesDomain.FileCategoryFinancialDocument},
		{"inspection", filesDomain.FileCategoryPropertyInspection},
		{"marketing", filesDomain.FileCategoryMarketingMaterial},
		{"tenant", filesDomain.FileCategoryTenantDocument},
		{"owner", filesDomain.FileCategoryOwnerDocument},
		{"property", filesDomain.FileCategoryPropertyDocument},
		{"user", filesDomain.FileCategoryUserDocument},
		// Empty and unknown default to other
		{"", filesDomain.FileCategoryOther},
		{"unknown_category", filesDomain.FileCategoryOther},
		{"  ", filesDomain.FileCategoryOther},
	}

	for _, tt := range tests {
		t.Run("category_"+tt.category, func(t *testing.T) {
			result := mapCategoryToFileCategory(tt.category)
			assert.Equal(t, tt.expected, result, "category %q should map to %s", tt.category, tt.expected)
		})
	}
}

func TestDocumentImportProcessor_ProcessRecord_EntityMetadataPassedThrough(t *testing.T) {
	// Verify that entity type, entity ID, and category are correctly passed to file service
	testFiles := map[string][]byte{
		"manifest.csv": []byte("file_name,entity_type,entity_id\nphoto.jpg,owner,550e8400-e29b-41d4-a716-446655440000\n"),
		"photo.jpg":    []byte("image content"),
	}
	zipData := createTestZipWithManifest(testFiles)

	ownerID, _ := domain.ParseID("550e8400-e29b-41d4-a716-446655440000")

	var capturedEntityType string
	var capturedEntityID domain.ID
	var capturedCategory filesDomain.FileCategory
	mockFileService := &mockDocumentFileService{
		saveUploadedFileWithEntity: func(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID, entityType string, entityID domain.ID, category filesDomain.FileCategory) (string, error) {
			capturedEntityType = entityType
			capturedEntityID = entityID
			capturedCategory = category
			return "file-id-456", nil
		},
	}

	processor := setupTestProcessor(mockFileService)
	err := processor.SetZipData(zipData)
	require.NoError(t, err)

	ctx := context.Background()
	record := map[string]string{
		"file_name":   "photo.jpg",
		"entity_type": "owner",
		"entity_id":   ownerID.String(),
		"category":    "photo",
	}

	result, err := processor.ProcessRecord(ctx, record, domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})

	require.NoError(t, err)
	assert.True(t, result.Success)
	assert.Equal(t, "owner", capturedEntityType)
	assert.Equal(t, ownerID, capturedEntityID)
	assert.Equal(t, filesDomain.FileCategoryPropertyImage, capturedCategory)
}

func TestDocumentImportProcessor_ProcessRecord_EmptyCategoryDefaultsToOther(t *testing.T) {
	testFiles := map[string][]byte{
		"manifest.csv": []byte("file_name,entity_type,entity_id\ndoc.pdf,lease,550e8400-e29b-41d4-a716-446655440000\n"),
		"doc.pdf":      []byte("content"),
	}
	zipData := createTestZipWithManifest(testFiles)

	var capturedCategory filesDomain.FileCategory
	mockFileService := &mockDocumentFileService{
		saveUploadedFileWithEntity: func(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID, entityType string, entityID domain.ID, category filesDomain.FileCategory) (string, error) {
			capturedCategory = category
			return "file-id-789", nil
		},
	}

	processor := setupTestProcessor(mockFileService)
	err := processor.SetZipData(zipData)
	require.NoError(t, err)

	ctx := context.Background()
	leaseID, _ := domain.ParseID("550e8400-e29b-41d4-a716-446655440000")
	record := map[string]string{
		"file_name":   "doc.pdf",
		"entity_type": "lease",
		"entity_id":   leaseID.String(),
		// No category - should default to other
	}

	result, err := processor.ProcessRecord(ctx, record, domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})

	require.NoError(t, err)
	assert.True(t, result.Success)
	assert.Equal(t, filesDomain.FileCategoryOther, capturedCategory)
}

func TestDocumentImportProcessor_ContentTypeDetection(t *testing.T) {
	tests := []struct {
		fileName            string
		expectedContentType string
	}{
		{"document.pdf", "application/pdf"},
		{"image.jpg", "image/jpeg"},
		{"image.png", "image/png"},
		{"spreadsheet.xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"},
		{"data.txt", "text/plain; charset=utf-8"},
	}

	for _, tt := range tests {
		t.Run(tt.fileName, func(t *testing.T) {
			testFiles := map[string][]byte{
				"manifest.csv": []byte("file_name,entity_type,entity_id\n" + tt.fileName + ",property,550e8400-e29b-41d4-a716-446655440000\n"),
				tt.fileName:    []byte("content"),
			}
			zipData := createTestZipWithManifest(testFiles)

			var uploadedContentType string
			mockFileService := &mockDocumentFileService{
				saveUploadedFileWithEntity: func(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID, entityType string, entityID domain.ID, category filesDomain.FileCategory) (string, error) {
					uploadedContentType = contentType
					return "file-id-123", nil
				},
			}

			processor := setupTestProcessor(mockFileService)

			err := processor.SetZipData(zipData)
			require.NoError(t, err)

			ctx := context.Background()
			tenantID := domain.NewID()
			userID := domain.NewID()

			record := map[string]string{
				"file_name":   tt.fileName,
				"entity_type": "property",
				"entity_id":   "550e8400-e29b-41d4-a716-446655440000",
			}

			result, err := processor.ProcessRecord(ctx, record, tenantID, userID, importDomain.ProcessOptions{})

			require.NoError(t, err)
			assert.True(t, result.Success)
			assert.Equal(t, tt.expectedContentType, uploadedContentType)
		})
	}
}
