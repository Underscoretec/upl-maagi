package handlers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"maagi/internal/modules/import/application/services"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// FileService defines the interface for file storage operations
type FileService interface {
	SaveUploadedFile(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID) (string, error)
	GetFileReader(ctx context.Context, fileURL string) (io.ReadCloser, error)
}

// ImportHandlerV2 handles CSV import HTTP requests with async processing
// This handler returns HTTP 202 Accepted and processes jobs via NATS events
type ImportHandlerV2 struct {
	orchestrator         *services.ImportOrchestrator
	registry             *services.ImportProcessorRegistry
	fileService          FileService
	logger               domain.Logger
	ledgerPostingService *services.LedgerPostingService // Optional, set via setter
}

// NewImportHandlerV2 creates a new V2 import handler
func NewImportHandlerV2(
	orchestrator *services.ImportOrchestrator,
	registry *services.ImportProcessorRegistry,
	fileService FileService,
	logger domain.Logger,
) *ImportHandlerV2 {
	return &ImportHandlerV2{
		orchestrator: orchestrator,
		registry:     registry,
		fileService:  fileService,
		logger:       logger,
	}
}

// CreateImportJob handles POST /api/v1/imports/jobs
// Returns HTTP 202 Accepted with job details and polling URL
func (h *ImportHandlerV2) CreateImportJob(c *gin.Context) {
	// CRITICAL: Extract tenant_id from JWT context
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}

	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	// Extract user_id from JWT context
	userIDValue, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User ID not found in context", nil)
		return
	}

	userID, ok := userIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid user ID type", nil)
		return
	}

	// Get file from form first to detect ZIP vs CSV
	fileHeader, err := c.FormFile("file")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Import file is required", err)
		return
	}

	// Detect if this is a ZIP upload based on filename extension or content type
	isZipUpload := strings.HasSuffix(strings.ToLower(fileHeader.Filename), ".zip") ||
		fileHeader.Header.Get("Content-Type") == "application/zip" ||
		fileHeader.Header.Get("Content-Type") == "application/x-zip-compressed"

	// Get import type from form (supports both 'entity_type' and 'type' for backward compatibility)
	importTypeStr := c.PostForm("entity_type")
	if importTypeStr == "" {
		// Fallback to 'type' for backward compatibility
		importTypeStr = c.PostForm("type")
	}

	// Auto-detect entity type for ZIP uploads
	if importTypeStr == "" && isZipUpload {
		importTypeStr = "documents"
	}

	if importTypeStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Import type is required (use 'entity_type' or 'type' field)", nil)
		return
	}

	// Parse and validate entity type
	entityType, err := importDomain.ParseEntityType(importTypeStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid import type", err)
		return
	}

	// Check if processor exists for this entity type
	if !h.registry.HasProcessor(entityType) {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			fmt.Sprintf("No processor registered for entity type: %s", entityType), nil)
		return
	}

	// Validate file size - ZIP files get a higher limit (200MB) vs CSV (50MB)
	maxFileSize := int64(50 * 1024 * 1024) // 50MB default for CSV
	if isZipUpload {
		maxFileSize = int64(200 * 1024 * 1024) // 200MB for ZIP
	}
	if v := os.Getenv("IMPORT_MAX_CSV_SIZE_BYTES"); v != "" {
		if parsed, err := strconv.ParseInt(v, 10, 64); err == nil && parsed > 0 {
			maxFileSize = parsed
		}
	}
	if fileHeader.Size > maxFileSize {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			fmt.Sprintf("File size exceeds maximum of %d bytes", maxFileSize), nil)
		return
	}

	// Open file to count rows
	file, err := fileHeader.Open()
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to open file", err)
		return
	}
	defer file.Close()

	var rowCount int
	if isZipUpload {
		// For ZIP files, read into memory to extract manifest.csv and count rows
		zipData, readErr := io.ReadAll(file)
		if readErr != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to read ZIP file", readErr)
			return
		}

		zipExtractor := services.NewZipExtractor()
		archive, zipErr := zipExtractor.ValidateAndOpen(zipData)
		if zipErr != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid ZIP archive: "+zipErr.Error(), zipErr)
			return
		}

		manifestReader, manifestErr := archive.GetManifestReader()
		if manifestErr != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to read manifest.csv from ZIP", manifestErr)
			return
		}
		defer manifestReader.Close()

		rowCount, err = h.orchestrator.CountCSVRows(c.Request.Context(), manifestReader)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to parse manifest.csv", err)
			return
		}
	} else {
		// Count CSV rows without loading the full file into memory
		rowCount, err = h.orchestrator.CountCSVRows(c.Request.Context(), file)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to parse CSV file", err)
			return
		}
	}

	if rowCount == 0 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Import file contains no data rows", nil)
		return
	}

	// Get import options
	skipDuplicates := c.DefaultPostForm("skip_duplicates", "true") == "true"
	continueOnError := c.DefaultPostForm("continue_on_error", "true") == "true"
	validateOnly := c.DefaultPostForm("validate_only", "false") == "true"
	dryRun := c.DefaultPostForm("dry_run", "false") == "true"

	// Legacy-combo specific payment-schedule controls. Safely ignored by other
	// processors. Without this extraction the wizard's choice is silently
	// dropped before reaching ProcessOptions — observed bug: setting "generate
	// from 2026-01-01" still produced 2023 payments.
	skipPaymentSchedule := c.DefaultPostForm("skip_payment_schedule", "false") == "true"

	// Legacy-invoice controls for invoice-creating imports (standalone invoices,
	// renter_payments inline block, legacy_combo). Empty => processor defaults
	// (regenerate / error). Validation of the values happens in each processor's
	// PreProcess; unknown values fall back to the default there.
	legacyInvoiceIDMode := strings.TrimSpace(c.PostForm("legacy_invoice_id_mode"))
	onNumberCollision := strings.TrimSpace(c.PostForm("on_number_collision"))

	var generateScheduleFromDate *time.Time
	if s := strings.TrimSpace(c.PostForm("generate_schedule_from_date")); s != "" {
		t, err := time.Parse("2006-01-02", s)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest,
				"generate_schedule_from_date must be YYYY-MM-DD", err)
			return
		}
		generateScheduleFromDate = &t
	}

	// Get optional tax_year for tax imports
	var taxYear *int
	if taxYearStr := c.PostForm("tax_year"); taxYearStr != "" {
		if year, err := strconv.Atoi(taxYearStr); err == nil && year >= 2000 && year <= 2100 {
			taxYear = &year
		}
	}

	var fileID domain.ID
	var zipTempPath string

	if isZipUpload {
		// For ZIP imports: write to local temp file instead of uploading to S3.
		// The async processor will read directly from the temp file, avoiding a
		// wasteful S3 round-trip (upload ZIP → download ZIP → extract → re-upload docs).
		file2, err := fileHeader.Open()
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to reopen file", err)
			return
		}
		defer file2.Close()

		tmpFile, tmpErr := os.CreateTemp("", "import-zip-*.zip")
		if tmpErr != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create temp file for ZIP", tmpErr)
			return
		}

		if _, copyErr := io.Copy(tmpFile, file2); copyErr != nil {
			tmpFile.Close()
			os.Remove(tmpFile.Name())
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to write ZIP to temp file", copyErr)
			return
		}
		tmpFile.Close()

		zipTempPath = tmpFile.Name()
		fileID = domain.NewID() // Placeholder ID (not in S3)

		h.logger.Info("ZIP saved to temp file for async processing",
			domain.Field{Key: "temp_path", Value: zipTempPath},
			domain.Field{Key: "filename", Value: fileHeader.Filename},
			domain.Field{Key: "file_size", Value: fileHeader.Size})
	} else {
		// For CSV imports: upload to S3 storage as before
		file2, err := fileHeader.Open()
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to reopen file for upload", err)
			return
		}
		defer file2.Close()

		fileURL, err := h.fileService.SaveUploadedFile(c.Request.Context(), file2, fileHeader.Filename, "text/csv", tenantID)
		if err != nil {
			h.logger.Error("Failed to save uploaded file",
				domain.Field{Key: "filename", Value: fileHeader.Filename},
				domain.Field{Key: "error", Value: err.Error()})
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to save uploaded file", err)
			return
		}

		parsedID, parseErr := domain.ParseID(fileURL)
		if parseErr != nil {
			h.logger.Error("Failed to parse file ID from URL",
				domain.Field{Key: "file_url", Value: fileURL},
				domain.Field{Key: "error", Value: parseErr.Error()})
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to save file metadata", parseErr)
			return
		}
		fileID = parsedID

		h.logger.Info("File uploaded successfully",
			domain.Field{Key: "file_id", Value: fileID.String()},
			domain.Field{Key: "filename", Value: fileHeader.Filename})
	}

	jobReq := services.CreateJobRequest{
		EntityType:               entityType,
		FileName:                 fileHeader.Filename,
		FileSize:                 fileHeader.Size,
		FileID:                   fileID,
		TenantID:                 tenantID,
		CreatedBy:                userID,
		TotalRows:                rowCount,
		SkipDuplicates:           skipDuplicates,
		ContinueOnError:          continueOnError,
		ValidateOnly:             validateOnly,
		DryRun:                   dryRun,
		SkipPaymentSchedule:      skipPaymentSchedule,
		GenerateScheduleFromDate: generateScheduleFromDate,
		TaxYear:                  taxYear,
		ZipTempPath:              zipTempPath,
		LegacyInvoiceIDMode:      legacyInvoiceIDMode,
		OnNumberCollision:        onNumberCollision,
	}

	job, err := h.orchestrator.CreateImportJob(c.Request.Context(), jobReq)
	if err != nil {
		h.handleError(c, err)
		return
	}

	// Return HTTP 202 Accepted immediately
	// The job will be processed asynchronously via NATS events
	presentation.SendSuccessResponse(c, http.StatusAccepted,
		"Import job created and queued for processing",
		gin.H{
			"job": gin.H{
				"id":                job.ID.String(),
				"type":              string(entityType),
				"file_name":         fileHeader.Filename,
				"file_size":         fileHeader.Size,
				"total_rows":        rowCount,
				"status":            string(job.Status),
				"skip_duplicates":   skipDuplicates,
				"continue_on_error": continueOnError,
				"validate_only":     validateOnly,
				"created_at":        job.CreatedAt,
			},
			"message":     "Import processing will begin shortly. Use the polling URL to check status.",
			"polling_url": fmt.Sprintf("/api/v1/imports/jobs/%s", job.ID.String()),
		})

	h.logger.Info("Import job created via API",
		domain.Field{Key: "job_id", Value: job.ID.String()},
		domain.Field{Key: "entity_type", Value: string(entityType)},
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "user_id", Value: userID.String()},
		domain.Field{Key: "total_rows", Value: rowCount})
}

// GetImportJob handles GET /api/v1/imports/jobs/:id
// Returns the current status and progress of an import job
func (h *ImportHandlerV2) GetImportJob(c *gin.Context) {
	// CRITICAL: Extract tenant_id from JWT context
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}

	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	// Parse job ID
	jobIDStr := c.Param("id")
	jobID, err := domain.ParseID(jobIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid job ID format", err)
		return
	}

	// Get job status
	job, err := h.orchestrator.GetJobStatus(c.Request.Context(), jobID, tenantID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	// Return job details.
	//
	// The job fields are returned FLAT under `data` (not nested under
	// `data.job`) so the status shape matches the list + report responses.
	// See docs/proposals/api-simplification/jobs-endpoints-consolidation.md
	// (§Rollout) — the previous `data.job` nesting is what repeatedly broke
	// importApi.getJobStatus and reimport.sh's poller.
	presentation.SendSuccessResponse(c, http.StatusOK,
		"Import job retrieved successfully",
		gin.H{
			"id":                 job.ID.String(),
			"type":               string(job.Type),
			"file_name":          job.FileName,
			"status":             string(job.Status),
			"total_records":      job.TotalRecords,
			"processed_records":  job.ProcessedRecords,
			"successful_records": job.SuccessfulRecords,
			"failed_records":     job.FailedRecords,
			"skipped_records":    job.SkippedRecords,
			"progress_percent":   job.GetProgress(),
			"has_errors":         job.HasValidationErrors(),
			"error_count":        job.GetValidationErrorCount(),
			"validation_errors":  job.ValidationErrors,
			"error_details":      job.ErrorDetails,
			"created_at":         job.CreatedAt,
			"started_at":         job.StartedAt,
			"completed_at":       job.CompletedAt,
		})
}

// GetJobReport handles GET /api/v1/imports/jobs/:id/report
// Returns a detailed report for a completed import job including error details
func (h *ImportHandlerV2) GetJobReport(c *gin.Context) {
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}

	tenantID, err := presentation.ParseIDFromContext(tenantIDValue)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	jobID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid job ID format", err)
		return
	}

	job, err := h.orchestrator.GetJobStatus(c.Request.Context(), jobID, tenantID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	// Build error report entries from validation errors and error details
	var errorEntries []gin.H
	for _, ve := range job.ValidationErrors {
		errorEntries = append(errorEntries, gin.H{
			"row":     ve.Row,
			"column":  ve.Column,
			"message": ve.Message,
			"value":   ve.Value,
		})
	}
	for _, ed := range job.ErrorDetails {
		errorEntries = append(errorEntries, gin.H{
			"message": ed,
		})
	}

	// Build skipped-row entries (intentionally-not-created rows + reasons),
	// surfaced so the UI can view/download them the way it does failed rows.
	skippedRows, skipErr := h.orchestrator.ListSkippedRows(c.Request.Context(), tenantID, jobID)
	if skipErr != nil {
		// Non-fatal: the report is still useful without skip detail.
		h.logger.Warn("Failed to load skipped-row detail for report",
			domain.Field{Key: "job_id", Value: jobID.String()},
			domain.Field{Key: "error", Value: skipErr.Error()})
	}
	skippedEntries := make([]gin.H, 0, len(skippedRows))
	for _, sr := range skippedRows {
		skippedEntries = append(skippedEntries, gin.H{
			"row":        sr.RowNumber,
			"identifier": sr.Identifier,
			"reason":     sr.Reason,
		})
	}

	// Determine whether this job ran in dry-run mode and, if so, surface the
	// preview report stored by the orchestrator in job.Options["preview_report"].
	responseBody := gin.H{
		"job_id": job.ID.String(),
		"status": string(job.Status),
		"summary": gin.H{
			"total_records":      job.TotalRecords,
			"processed_records":  job.ProcessedRecords,
			"successful_records": job.SuccessfulRecords,
			"failed_records":     job.FailedRecords,
			"skipped_records":    job.SkippedRecords,
			"progress":           job.GetProgress(),
		},
		"errors":        errorEntries,
		"error_count":   len(errorEntries),
		"skipped":       skippedEntries,
		"skipped_count": len(skippedEntries),
		"started_at":    job.StartedAt,
		"completed_at":  job.CompletedAt,
	}

	// Include the preview section only when the job was a dry run and the
	// orchestrator has stored a preview report.  The omitempty pattern is
	// achieved by only setting the key when the data is present, keeping the
	// response shape unchanged for regular (non-dry-run) jobs.
	if job.Options != nil {
		if isDryRun, ok := job.Options["dry_run"].(bool); ok && isDryRun {
			if previewRaw, hasPreview := job.Options["preview_report"]; hasPreview && previewRaw != nil {
				responseBody["preview"] = previewRaw
			}
		}

		// Include the ledger_posting_result section when the orchestrator's
		// end-of-job auto-trigger ran (renter_payments / owner_disbursements /
		// expenses with skip_ledger=false). Tells the operator whether ledger
		// entries posted, failed, or were skipped, and surfaces per-payment
		// error messages so partial failures (e.g., missing renter accounts)
		// are visible without spelunking the application logs.
		if lprRaw, hasLPR := job.Options["ledger_posting_result"]; hasLPR && lprRaw != nil {
			responseBody["ledger_posting_result"] = lprRaw
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Job report retrieved successfully", responseBody)
}

// ListImportJobs handles GET /api/v1/imports/jobs
// Returns a list of import jobs for the tenant with optional filters
func (h *ImportHandlerV2) ListImportJobs(c *gin.Context) {
	// CRITICAL: Extract tenant_id from JWT context
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}

	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	// Parse query parameters
	filters := importDomain.ImportJobFilters{
		Limit:  10,
		Offset: 0,
	}

	// Status filter
	if statusStr := c.Query("status"); statusStr != "" {
		status := importDomain.ImportJobStatus(statusStr)
		filters.Status = &status
	}

	// Type filter
	if typeStr := c.Query("type"); typeStr != "" {
		importType := importDomain.ImportJobType(typeStr)
		filters.Type = &importType
	}

	// Pagination
	if limit := c.DefaultQuery("limit", "10"); limit != "" {
		var limitInt int
		if _, err := fmt.Sscanf(limit, "%d", &limitInt); err == nil && limitInt > 0 && limitInt <= 100 {
			filters.Limit = limitInt
		}
	}

	if offset := c.DefaultQuery("offset", "0"); offset != "" {
		var offsetInt int
		if _, err := fmt.Sscanf(offset, "%d", &offsetInt); err == nil && offsetInt >= 0 {
			filters.Offset = offsetInt
		}
	}

	// List jobs
	jobs, total, err := h.orchestrator.ListJobs(c.Request.Context(), tenantID, filters)
	if err != nil {
		h.handleError(c, err)
		return
	}

	// Build response
	jobsResponse := make([]gin.H, len(jobs))
	for i, job := range jobs {
		jobsResponse[i] = gin.H{
			"id":                 job.ID.String(),
			"type":               string(job.Type),
			"file_name":          job.FileName,
			"status":             string(job.Status),
			"total_records":      job.TotalRecords,
			"processed_records":  job.ProcessedRecords,
			"successful_records": job.SuccessfulRecords,
			"failed_records":     job.FailedRecords,
			"skipped_records":    job.SkippedRecords,
			"progress_percent":   job.GetProgress(),
			"created_by":         job.CreatedBy.String(),
			"created_at":         job.CreatedAt,
			"started_at":         job.StartedAt,
			"completed_at":       job.CompletedAt,
		}
	}

	// Emit the shared paginated envelope (data.items + total/page/page_size/
	// total_pages/has_next/has_previous) instead of the hand-rolled data.jobs
	// shape, so the list matches every other paginated MAAGI endpoint. The
	// list is offset/limit driven; derive the 1-based page from them.
	page := (filters.Offset / filters.Limit) + 1
	presentation.SendPaginatedResponse(c,
		"Import jobs retrieved successfully",
		jobsResponse, int64(total), page, filters.Limit)
}

// CancelImportJob handles DELETE /api/v1/imports/jobs/:id
// Cancels a pending or processing import job
func (h *ImportHandlerV2) CancelImportJob(c *gin.Context) {
	// CRITICAL: Extract tenant_id from JWT context
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}

	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	// Parse job ID
	jobIDStr := c.Param("id")
	jobID, err := domain.ParseID(jobIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid job ID format", err)
		return
	}

	// Cancel job
	if err := h.orchestrator.CancelJob(c.Request.Context(), jobID, tenantID); err != nil {
		h.handleError(c, err)
		return
	}

	// Return 204 No Content for successful DELETE per REST guidelines
	c.Status(http.StatusNoContent)
}

// GetTemplate handles GET /api/v1/imports/templates/:entity_type
// Returns the import template for a specific entity type
func (h *ImportHandlerV2) GetTemplate(c *gin.Context) {
	entityTypeStr := c.Param("entity_type")

	// Parse entity type
	entityType, err := importDomain.ParseEntityType(entityTypeStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid entity type", err)
		return
	}

	// Get template from registry
	template, err := h.registry.GetTemplate(entityType)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound,
			fmt.Sprintf("No template found for entity type: %s", entityType), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Template retrieved successfully",
		gin.H{
			"template": template,
		})
}

// DownloadTemplate handles GET /api/v1/imports/templates/:entity_type/download
// Returns a CSV file with headers and sample data for the specified entity type
func (h *ImportHandlerV2) DownloadTemplate(c *gin.Context) {
	entityTypeStr := c.Param("entity_type")

	// Parse entity type
	entityType, err := importDomain.ParseEntityType(entityTypeStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid entity type", err)
		return
	}

	// Get template from registry
	template, err := h.registry.GetTemplate(entityType)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound,
			fmt.Sprintf("No template found for entity type: %s", entityType), err)
		return
	}

	// Generate CSV content
	csvContent := generateCSVFromTemplate(template)

	// Set headers for file download
	filename := fmt.Sprintf("%s_template.csv", entityTypeStr)
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Transfer-Encoding", "binary")

	c.String(http.StatusOK, csvContent)
}

// generateCSVFromTemplate converts a ProcessorTemplate to a CSV string
func generateCSVFromTemplate(template *importDomain.ProcessorTemplate) string {
	var builder strings.Builder

	// Write header row with field names
	var headers []string
	for _, field := range template.Fields {
		headers = append(headers, field.Name)
	}
	builder.WriteString(strings.Join(headers, ","))
	builder.WriteString("\n")

	// Write sample data rows if available
	for _, sampleRow := range template.SampleData {
		var values []string
		for _, field := range template.Fields {
			value := sampleRow[field.Name]
			// Escape values that contain commas, quotes, or newlines
			if strings.ContainsAny(value, ",\"\n") {
				value = "\"" + strings.ReplaceAll(value, "\"", "\"\"") + "\""
			}
			values = append(values, value)
		}
		builder.WriteString(strings.Join(values, ","))
		builder.WriteString("\n")
	}

	return builder.String()
}

// ListTemplates handles GET /api/v1/imports/templates
// Returns all available import templates
func (h *ImportHandlerV2) ListTemplates(c *gin.Context) {
	templates := h.registry.GetAllTemplates()

	templatesList := make([]gin.H, 0, len(templates))
	for entityType, template := range templates {
		templatesList = append(templatesList, gin.H{
			"entity_type": string(entityType),
			"template":    template,
		})
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Templates retrieved successfully",
		gin.H{
			"templates": templatesList,
			"count":     len(templatesList),
		})
}

// SetLedgerPostingService sets the optional ledger posting service for Phase B operations.
func (h *ImportHandlerV2) SetLedgerPostingService(svc *services.LedgerPostingService) {
	h.ledgerPostingService = svc
}

// setLedgerActionDeprecationHeaders annotates the legacy action-verb ledger
// routes so callers migrate to PATCH /api/v1/imports/jobs/:id { action }.
// Mirrors internal/modules/tenant/presentation/handlers/deprecation.go.
func setLedgerActionDeprecationHeaders(c *gin.Context, action string) {
	c.Header("Deprecation", "true")
	c.Header("Sunset", "Thu, 01 Oct 2026 00:00:00 GMT")
	c.Header("Link", `</api/v1/imports/jobs/{id}>; rel="successor-version"`)
	c.Header("X-Deprecation-Message",
		`Use PATCH /api/v1/imports/jobs/:id with {"action":"`+action+`"} instead.`)
}

// PostToLedger handles POST /api/v1/imports/jobs/:id/post-ledger
//
// Deprecated: use PATCH /api/v1/imports/jobs/:id with {"action":"post-ledger"}.
// Posts selected imported records to the financial ledger.
func (h *ImportHandlerV2) PostToLedger(c *gin.Context) {
	setLedgerActionDeprecationHeaders(c, "post-ledger")
	if h.ledgerPostingService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Ledger posting service not configured", nil)
		return
	}

	tenantID, userID, err := h.extractTenantAndUser(c)
	if err != nil {
		return // error already sent
	}

	importJobID := c.Param("id")
	if _, err := domain.ParseID(importJobID); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid job ID format", err)
		return
	}

	var req services.PostToLedgerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Allow empty body (defaults to post all pending)
		req = services.PostToLedgerRequest{PostAll: true}
	}

	result, err := h.ledgerPostingService.PostToLedger(c.Request.Context(), importJobID, req, tenantID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger posting completed", result)
}

// SkipLedger handles PATCH /api/v1/imports/jobs/:id/skip-ledger
//
// Deprecated: use PATCH /api/v1/imports/jobs/:id with {"action":"skip-ledger"}.
// Marks selected imported records as skipped (will never be posted to ledger).
func (h *ImportHandlerV2) SkipLedger(c *gin.Context) {
	setLedgerActionDeprecationHeaders(c, "skip-ledger")
	if h.ledgerPostingService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Ledger posting service not configured", nil)
		return
	}

	tenantID, _, err := h.extractTenantAndUser(c)
	if err != nil {
		return
	}

	importJobID := c.Param("id")
	if _, err := domain.ParseID(importJobID); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid job ID format", err)
		return
	}

	var req services.SkipLedgerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	result, err := h.ledgerPostingService.SkipLedger(c.Request.Context(), importJobID, req, tenantID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger skip completed", result)
}

// GetLedgerStatus handles GET /api/v1/imports/jobs/:id/ledger-status
// Returns ledger posting status counts for an import job.
func (h *ImportHandlerV2) GetLedgerStatus(c *gin.Context) {
	if h.ledgerPostingService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Ledger posting service not configured", nil)
		return
	}

	tenantID, _, err := h.extractTenantAndUser(c)
	if err != nil {
		return
	}

	importJobID := c.Param("id")
	if _, err := domain.ParseID(importJobID); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid job ID format", err)
		return
	}

	summary, err := h.ledgerPostingService.GetLedgerStatus(c.Request.Context(), importJobID, tenantID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger status retrieved", summary)
}

// patchLedgerRequest is the body for the PATCH-with-action ledger dispatcher.
type patchLedgerRequest struct {
	Action     string   `json:"action" binding:"required"` // post-ledger | skip-ledger
	PaymentIDs []string `json:"payment_ids"`
	PostAll    bool     `json:"post_all"` // post-ledger only
	Reason     string   `json:"reason"`   // skip-ledger only
}

// PatchLedger handles PATCH /api/v1/imports/jobs/:id
//
// Single PATCH-with-action endpoint for ledger operations, replacing the
// action-verb routes POST .../post-ledger and PATCH .../skip-ledger (per the
// no-action-verbs-in-URLs convention). The `action` field selects the operation.
func (h *ImportHandlerV2) PatchLedger(c *gin.Context) {
	if h.ledgerPostingService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Ledger posting service not configured", nil)
		return
	}

	tenantID, userID, err := h.extractTenantAndUser(c)
	if err != nil {
		return // error already sent
	}

	importJobID := c.Param("id")
	if _, err := domain.ParseID(importJobID); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid job ID format", err)
		return
	}

	var req patchLedgerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	switch req.Action {
	case "post-ledger":
		postReq := services.PostToLedgerRequest{PaymentIDs: req.PaymentIDs, PostAll: req.PostAll}
		// Preserve the legacy default: no explicit selection posts all pending.
		if !postReq.PostAll && len(postReq.PaymentIDs) == 0 {
			postReq.PostAll = true
		}
		result, err := h.ledgerPostingService.PostToLedger(c.Request.Context(), importJobID, postReq, tenantID, userID)
		if err != nil {
			h.handleError(c, err)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "Ledger posting completed", result)
	case "skip-ledger":
		skipReq := services.SkipLedgerRequest{PaymentIDs: req.PaymentIDs, Reason: req.Reason}
		result, err := h.ledgerPostingService.SkipLedger(c.Request.Context(), importJobID, skipReq, tenantID)
		if err != nil {
			h.handleError(c, err)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "Ledger skip completed", result)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected 'post-ledger' or 'skip-ledger'", nil)
	}
}

// extractTenantAndUser extracts tenant and user IDs from the Gin context.
func (h *ImportHandlerV2) extractTenantAndUser(c *gin.Context) (domain.ID, domain.ID, error) {
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return domain.ID{}, domain.ID{}, fmt.Errorf("tenant_id not found")
	}
	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return domain.ID{}, domain.ID{}, fmt.Errorf("invalid tenant_id type")
	}

	userIDValue, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User ID not found in context", nil)
		return domain.ID{}, domain.ID{}, fmt.Errorf("user_id not found")
	}
	userID, ok := userIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid user ID type", nil)
		return domain.ID{}, domain.ID{}, fmt.Errorf("invalid user_id type")
	}

	return tenantID, userID, nil
}

// handleError handles errors and sends appropriate HTTP responses
func (h *ImportHandlerV2) handleError(c *gin.Context, err error) {
	switch err.(type) {
	case *domain.ValidationError:
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
	case *domain.NotFoundError:
		presentation.SendErrorResponse(c, http.StatusNotFound, err.Error(), err)
	case *domain.BusinessLogicError:
		presentation.SendErrorResponse(c, http.StatusUnprocessableEntity, err.Error(), err)
	case *domain.AuthorizationError:
		presentation.SendErrorResponse(c, http.StatusForbidden, err.Error(), err)
	default:
		h.logger.Error("Unexpected error in import handler",
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "An unexpected error occurred", err)
	}
}
