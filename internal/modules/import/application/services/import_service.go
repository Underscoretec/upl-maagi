package services

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"mime/multipart"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/modules/import/domain/validators"
	"maagi/internal/shared/domain"
)

// ImportService handles CSV import operations
type ImportService struct {
	importJobRepo importDomain.ImportJobRepository
	logger        domain.Logger
}

// NewImportService creates a new import service
func NewImportService(
	importJobRepo importDomain.ImportJobRepository,
	logger domain.Logger,
) *ImportService {
	return &ImportService{
		importJobRepo: importJobRepo,
		logger:        logger,
	}
}

// GetTemplates returns all available import templates
func (s *ImportService) GetTemplates() ([]importDomain.ImportTemplate, error) {
	return importDomain.GetAllTemplates(), nil
}

// GetTemplateByType returns a specific template by type
func (s *ImportService) GetTemplateByType(importType string) (*importDomain.ImportTemplate, error) {
	template := importDomain.GetTemplateByType(importType)
	if template == nil {
		return nil, domain.NewValidationError("type", "invalid import type")
	}
	return template, nil
}

// ValidationResult represents the result of CSV validation
type ValidationResult struct {
	IsValid          bool                             `json:"is_valid"`
	TotalRecords     int                              `json:"total_records"`
	ValidationErrors []importDomain.ValidationError   `json:"validation_errors"`
	Preview          []map[string]string              `json:"preview"`
}

// ValidateCSV validates a CSV file
func (s *ImportService) ValidateCSV(ctx context.Context, file multipart.File, importType string, tenantID domain.ID) (*ValidationResult, error) {
	s.logger.Info("Validating CSV file",
		domain.Field{Key: "import_type", Value: importType},
		domain.Field{Key: "tenant_id", Value: tenantID.String()})

	// Get validator for import type
	validator, err := s.getValidator(importType)
	if err != nil {
		return nil, err
	}

	// Parse CSV file
	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true

	// Read header row
	headers, err := reader.Read()
	if err != nil {
		return nil, domain.NewValidationError("file", "failed to read CSV headers")
	}

	// Validate headers
	if err := s.validateHeaders(headers, validator); err != nil {
		return nil, err
	}

	// Read and validate records
	validationErrors := make([]importDomain.ValidationError, 0)
	preview := make([]map[string]string, 0)
	rowNum := 1 // Start at 1 (header is row 0)

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			s.logger.Error("Error reading CSV row",
				domain.Field{Key: "row", Value: rowNum},
				domain.Field{Key: "error", Value: err.Error()})
			validationErrors = append(validationErrors, importDomain.ValidationError{
				Row:     rowNum,
				Message: fmt.Sprintf("Error reading row: %v", err),
			})
			rowNum++
			continue
		}

		// Convert record to map
		recordMap := make(map[string]string)
		for i, header := range headers {
			if i < len(record) {
				recordMap[header] = record[i]
			} else {
				recordMap[header] = ""
			}
		}

		// Validate record
		errors := validator.Validate(rowNum, recordMap)
		if len(errors) > 0 {
			validationErrors = append(validationErrors, errors...)
		}

		// Add to preview (first 5 records)
		if len(preview) < 5 {
			preview = append(preview, recordMap)
		}

		rowNum++
	}

	totalRecords := rowNum - 1
	isValid := len(validationErrors) == 0

	s.logger.Info("CSV validation completed",
		domain.Field{Key: "total_records", Value: totalRecords},
		domain.Field{Key: "validation_errors", Value: len(validationErrors)},
		domain.Field{Key: "is_valid", Value: isValid})

	return &ValidationResult{
		IsValid:          isValid,
		TotalRecords:     totalRecords,
		ValidationErrors: validationErrors,
		Preview:          preview,
	}, nil
}

// CreateImportRequest represents a request to create an import job
type CreateImportRequest struct {
	Type         string    `json:"type" binding:"required"`
	FileName     string    `json:"file_name" binding:"required"`
	TotalRecords int       `json:"total_records" binding:"required"`
	TenantID     domain.ID `json:"-"`
	CreatedBy    domain.ID `json:"-"`
}

// CreateImportJob creates a new import job
func (s *ImportService) CreateImportJob(ctx context.Context, req CreateImportRequest) (*importDomain.ImportJob, error) {
	s.logger.Info("Creating import job",
		domain.Field{Key: "type", Value: req.Type},
		domain.Field{Key: "tenant_id", Value: req.TenantID.String()})

	// Convert type string to ImportJobType
	importType := importDomain.ImportJobType(req.Type)

	// Create import job
	job, err := importDomain.NewImportJob(importType, req.FileName, req.TotalRecords, req.TenantID, req.CreatedBy)
	if err != nil {
		return nil, err
	}

	// Save to database
	if err := s.importJobRepo.Create(ctx, job); err != nil {
		s.logger.Error("Failed to create import job",
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to create import job: %w", err)
	}

	s.logger.Info("Import job created successfully",
		domain.Field{Key: "job_id", Value: job.ID.String()})

	return job, nil
}

// ExecuteImport executes an import job (placeholder for async processing)
func (s *ImportService) ExecuteImport(ctx context.Context, jobID, tenantID domain.ID) error {
	s.logger.Info("Executing import job",
		domain.Field{Key: "job_id", Value: jobID.String()})

	// Get job
	job, err := s.importJobRepo.FindByID(ctx, jobID, tenantID)
	if err != nil {
		return err
	}

	// Check if job can be started
	if !job.CanStart() {
		return domain.NewBusinessLogicError("invalid_status", "job cannot be started in current status")
	}

	// Start processing
	if err := job.StartProcessing(); err != nil {
		return err
	}

	// Update job in database
	if err := s.importJobRepo.Update(ctx, job); err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	// TODO: Trigger async worker to process the import
	// For now, this is a placeholder - actual processing will be done by background worker

	s.logger.Info("Import job started successfully",
		domain.Field{Key: "job_id", Value: jobID.String()})

	return nil
}

// GetJobStatus returns the status of an import job
func (s *ImportService) GetJobStatus(ctx context.Context, jobID, tenantID domain.ID) (*importDomain.ImportJob, error) {
	return s.importJobRepo.FindByID(ctx, jobID, tenantID)
}

// ImportReport represents a detailed report of an import job
type ImportReport struct {
	Job              *importDomain.ImportJob            `json:"job"`
	Progress         float64                            `json:"progress"`
	ValidationErrors []importDomain.ValidationError     `json:"validation_errors"`
	Summary          map[string]interface{}             `json:"summary"`
}

// GetJobReport returns a detailed report for an import job
func (s *ImportService) GetJobReport(ctx context.Context, jobID, tenantID domain.ID) (*ImportReport, error) {
	job, err := s.importJobRepo.FindByID(ctx, jobID, tenantID)
	if err != nil {
		return nil, err
	}

	report := &ImportReport{
		Job:              job,
		Progress:         job.GetProgress(),
		ValidationErrors: job.ValidationErrors,
		Summary: map[string]interface{}{
			"total_records":      job.TotalRecords,
			"processed_records":  job.ProcessedRecords,
			"successful_records": job.SuccessfulRecords,
			"failed_records":     job.FailedRecords,
			"validation_errors":  job.GetValidationErrorCount(),
			"status":             job.Status,
		},
	}

	return report, nil
}

// ListJobs lists import jobs for a tenant
func (s *ImportService) ListJobs(ctx context.Context, tenantID domain.ID, filters importDomain.ImportJobFilters) ([]*importDomain.ImportJob, error) {
	return s.importJobRepo.List(ctx, tenantID, filters)
}

// getValidator returns the appropriate validator for an import type
func (s *ImportService) getValidator(importType string) (validators.CSVValidator, error) {
	switch importType {
	case "owners":
		return validators.NewOwnerValidator(), nil
	case "properties":
		return validators.NewPropertyValidator(), nil
	case "leases":
		return validators.NewLeaseValidator(), nil
	default:
		return nil, domain.NewValidationError("type", "invalid import type")
	}
}

// validateHeaders validates that all required headers are present
func (s *ImportService) validateHeaders(headers []string, validator validators.CSVValidator) error {
	requiredHeaders := validator.GetRequiredHeaders()
	headerMap := make(map[string]bool)

	for _, header := range headers {
		headerMap[header] = true
	}

	missingHeaders := make([]string, 0)
	for _, required := range requiredHeaders {
		if !headerMap[required] {
			missingHeaders = append(missingHeaders, required)
		}
	}

	if len(missingHeaders) > 0 {
		return domain.NewValidationError("headers", fmt.Sprintf("missing required headers: %v", missingHeaders))
	}

	return nil
}
