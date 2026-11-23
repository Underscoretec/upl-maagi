package processors

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"path/filepath"
	"strings"

	filesDomain "maagi/internal/modules/files/domain"
	importServices "maagi/internal/modules/import/application/services"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// DocumentFileService defines the interface for uploading document files
// This is satisfied by the fileServiceAdapter in bootstrap
type DocumentFileService interface {
	SaveUploadedFile(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID) (string, error)
	SaveUploadedFileWithEntity(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID, entityType string, entityID domain.ID, category filesDomain.FileCategory) (string, error)
}

// DocumentImportProcessor handles importing documents from ZIP archives
type DocumentImportProcessor struct {
	fileService    DocumentFileService
	zipExtractor   *importServices.ZipExtractor
	entityResolver *importServices.EntityResolverRegistry
	logger         domain.Logger
	zipArchive     *importServices.ZipArchive // set before processing begins
}

// NewDocumentImportProcessor creates a new document import processor
func NewDocumentImportProcessor(
	fileService DocumentFileService,
	zipExtractor *importServices.ZipExtractor,
	entityResolver *importServices.EntityResolverRegistry,
	logger domain.Logger,
) *DocumentImportProcessor {
	return &DocumentImportProcessor{
		fileService:    fileService,
		zipExtractor:   zipExtractor,
		entityResolver: entityResolver,
		logger:         logger,
	}
}

// SetZipData validates and opens the ZIP archive. Must be called before ProcessRecord.
func (p *DocumentImportProcessor) SetZipData(data []byte) error {
	archive, err := p.zipExtractor.ValidateAndOpen(data)
	if err != nil {
		return fmt.Errorf("invalid ZIP archive: %w", err)
	}
	p.zipArchive = archive
	return nil
}

// GetEntityType returns the entity type this processor handles
func (p *DocumentImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeDocuments
}

// GetTemplate returns the processor template with field definitions
func (p *DocumentImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:  importDomain.EntityTypeDocuments,
		DisplayName: "Documents",
		Description: "Import documents from a ZIP archive with manifest.csv",
		Fields: []importDomain.TemplateField{
			{
				Name:        "file_name",
				DisplayName: "File Name",
				DataType:    "string",
				Required:    true,
				Description: "Name of the file in the ZIP archive (can include subdirectory path)",
			},
			{
				Name:        "entity_type",
				DisplayName: "Entity Type",
				DataType:    "string",
				Required:    true,
				Description: "Type of entity to link document to (e.g., property, lease, owner)",
			},
			{
				Name:        "entity_id",
				DisplayName: "Entity ID",
				DataType:    "string",
				Required:    true,
				Description: "Identifier of the entity (UUID or external reference)",
			},
			{
				Name:        "category",
				DisplayName: "Category",
				DataType:    "string",
				Required:    false,
				Description: "Document category (e.g., contract, invoice, photo)",
			},
			{
				Name:        "description",
				DisplayName: "Description",
				DataType:    "string",
				Required:    false,
				Description: "Optional description of the document",
			},
			{
				Name:        "security_classification",
				DisplayName: "Security Classification",
				DataType:    "string",
				Required:    false,
				Description: "Security level: standard, sensitive, or highly_sensitive",
			},
		},
		SupportedFormats: []string{"zip"},
	}
}

// ValidateRecord validates a single record from the manifest
func (p *DocumentImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
	var errors []importDomain.ValidationError

	// Validate file_name
	fileName := strings.TrimSpace(record["file_name"])
	if fileName == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "file_name",
			Message: "file_name is required",
		})
	}

	// Validate entity_type
	entityType := strings.TrimSpace(record["entity_type"])
	if entityType == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "entity_type",
			Message: "entity_type is required",
		})
	}

	// Validate entity_id
	entityID := strings.TrimSpace(record["entity_id"])
	if entityID == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "entity_id",
			Message: "entity_id is required",
		})
	}

	// Validate security_classification if provided
	securityClassification := strings.TrimSpace(record["security_classification"])
	if securityClassification != "" {
		validClassifications := map[string]bool{
			"standard":         true,
			"sensitive":        true,
			"highly_sensitive": true,
		}
		if !validClassifications[securityClassification] {
			errors = append(errors, importDomain.ValidationError{
				Column:  "security_classification",
				Value:   securityClassification,
				Message: "security_classification must be one of: standard, sensitive, highly_sensitive",
			})
		}
	}

	// Validate category if provided
	category := strings.TrimSpace(record["category"])
	if category != "" {
		if len(category) > 100 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "category",
				Value:   category,
				Message: "category must not exceed 100 characters",
			})
		}
	}

	return errors
}

// ProcessRecord processes a single document record
func (p *DocumentImportProcessor) ProcessRecord(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	// Extract field values
	fileName := strings.TrimSpace(record["file_name"])
	entityType := strings.TrimSpace(record["entity_type"])
	entityID := strings.TrimSpace(record["entity_id"])
	category := strings.TrimSpace(record["category"])
	description := strings.TrimSpace(record["description"])
	securityClassification := strings.TrimSpace(record["security_classification"])

	// Check if file exists in ZIP archive
	if !p.zipArchive.HasFile(fileName) {
		return &importDomain.ProcessResult{
			Success: false,
			Action:  importDomain.ImportActionFailed,
			ProcessingErrors: []importDomain.ProcessingError{
				importDomain.NewProcessingError(importDomain.ProcessingErrorNotFound, fmt.Sprintf("file '%s' not found in ZIP archive", fileName)).
					WithDetails("field", "file_name"),
			},
		}, nil
	}

	// Check if file extension is allowed
	if !p.zipExtractor.IsAllowedExtension(fileName) {
		return &importDomain.ProcessResult{
			Success: false,
			Action:  importDomain.ImportActionFailed,
			ProcessingErrors: []importDomain.ProcessingError{
				importDomain.NewProcessingError(importDomain.ProcessingErrorValidation, fmt.Sprintf("file extension not allowed: %s", filepath.Ext(fileName))).
					WithDetails("field", "file_name"),
			},
		}, nil
	}

	// Resolve entity ID
	resolvedEntityID, err := p.entityResolver.Resolve(ctx, entityType, entityID, tenantID)
	if err != nil {
		return &importDomain.ProcessResult{
			Success: false,
			Action:  importDomain.ImportActionFailed,
			ProcessingErrors: []importDomain.ProcessingError{
				importDomain.NewProcessingError(importDomain.ProcessingErrorNotFound, fmt.Sprintf("failed to resolve entity: %v", err)).
					WithDetails("field", "entity_id"),
			},
		}, nil
	}

	// Open file from ZIP (GetFile returns 3 values: reader, *zip.File, error)
	fileReader, _, err := p.zipArchive.GetFile(fileName)
	if err != nil {
		return &importDomain.ProcessResult{
			Success: false,
			Action:  importDomain.ImportActionFailed,
			ProcessingErrors: []importDomain.ProcessingError{
				importDomain.NewProcessingError(importDomain.ProcessingErrorDatabase, fmt.Sprintf("failed to read file from ZIP: %v", err)).
					WithDetails("field", "file_name"),
			},
		}, nil
	}
	defer fileReader.Close()

	// Read file content into bytes
	fileContent, err := io.ReadAll(fileReader)
	if err != nil {
		return &importDomain.ProcessResult{
			Success: false,
			Action:  importDomain.ImportActionFailed,
			ProcessingErrors: []importDomain.ProcessingError{
				importDomain.NewProcessingError(importDomain.ProcessingErrorDatabase, fmt.Sprintf("failed to read file content: %v", err)).
					WithDetails("field", "file_name"),
			},
		}, nil
	}

	// Determine content type from filename extension
	contentType := mime.TypeByExtension(filepath.Ext(fileName))
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// Get the base filename (without path) for upload
	baseName := filepath.Base(fileName)

	// Map manifest category to file category
	fileCategory := mapCategoryToFileCategory(category)

	// Upload file with entity metadata
	fileID, err := p.fileService.SaveUploadedFileWithEntity(
		ctx,
		bytes.NewReader(fileContent),
		baseName,
		contentType,
		tenantID,
		entityType,
		resolvedEntityID,
		fileCategory,
	)
	if err != nil {
		return &importDomain.ProcessResult{
			Success: false,
			Action:  importDomain.ImportActionFailed,
			ProcessingErrors: []importDomain.ProcessingError{
				importDomain.NewProcessingError(importDomain.ProcessingErrorDatabase, fmt.Sprintf("failed to upload file: %v", err)).
					WithDetails("field", "file_name"),
			},
		}, nil
	}

	// Build metadata
	metadata := map[string]interface{}{
		"file_id":       fileID,
		"file_name":     baseName,
		"original_path": fileName,
		"content_type":  contentType,
		"entity_type":   entityType,
		"entity_id":     resolvedEntityID.String(),
	}

	if category != "" {
		metadata["category"] = category
	}
	if description != "" {
		metadata["description"] = description
	}
	if securityClassification != "" {
		metadata["security_classification"] = securityClassification
	}

	p.logger.Info("document uploaded successfully",
		domain.Field{Key: "file_name", Value: baseName},
		domain.Field{Key: "file_id", Value: fileID},
		domain.Field{Key: "entity_type", Value: entityType},
		domain.Field{Key: "entity_id", Value: resolvedEntityID.String()},
	)

	// Parse file ID to domain.ID for result
	parsedFileID, _ := domain.ParseID(fileID)

	return &importDomain.ProcessResult{
		Success:  true,
		Action:   importDomain.ImportActionCreated,
		EntityID: &parsedFileID,
		Metadata: metadata,
	}, nil
}

// PreProcess validates that ZIP archive is set before processing begins
func (p *DocumentImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	if p.zipArchive == nil {
		return fmt.Errorf("ZIP archive not set - call SetZipData before processing")
	}
	p.logger.Info("document import pre-process check completed",
		domain.Field{Key: "job_id", Value: job.ID.String()},
	)
	return nil
}

// PostProcess logs summary after all records are processed
func (p *DocumentImportProcessor) PostProcess(
	ctx context.Context,
	job *importDomain.ImportJob,
	results *importDomain.BatchResults,
) error {
	p.logger.Info("document import completed",
		domain.Field{Key: "job_id", Value: job.ID.String()},
		domain.Field{Key: "total_records", Value: results.TotalRecords},
		domain.Field{Key: "successful", Value: results.SuccessCount},
		domain.Field{Key: "failed", Value: results.FailedCount},
	)
	return nil
}

// SupportsOperation indicates which operations this processor supports
func (p *DocumentImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	return operation == importDomain.OperationCreate
}

// mapCategoryToFileCategory maps a manifest category string to a FileCategory domain value
func mapCategoryToFileCategory(category string) filesDomain.FileCategory {
	switch strings.ToLower(strings.TrimSpace(category)) {
	case "contract":
		return filesDomain.FileCategoryContractDocument
	case "invoice":
		return filesDomain.FileCategoryFinancialDocument
	case "photo":
		return filesDomain.FileCategoryPropertyImage
	case "lease":
		return filesDomain.FileCategoryLeaseDocument
	case "legal":
		return filesDomain.FileCategoryLegalDocument
	case "maintenance":
		return filesDomain.FileCategoryMaintenancePhoto
	case "financial":
		return filesDomain.FileCategoryFinancialDocument
	case "inspection":
		return filesDomain.FileCategoryPropertyInspection
	case "marketing":
		return filesDomain.FileCategoryMarketingMaterial
	case "tenant":
		return filesDomain.FileCategoryTenantDocument
	case "owner":
		return filesDomain.FileCategoryOwnerDocument
	case "property":
		return filesDomain.FileCategoryPropertyDocument
	case "user":
		return filesDomain.FileCategoryUserDocument
	default:
		return filesDomain.FileCategoryOther
	}
}
