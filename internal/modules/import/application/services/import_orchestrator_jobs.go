package services

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// ListSkippedRows returns a job's persisted skip detail for the report. Returns
// an empty slice (no error) when no store is wired.
func (o *ImportOrchestrator) ListSkippedRows(ctx context.Context, tenantID, jobID domain.ID) ([]importDomain.SkippedRow, error) {
	if o.skippedRowStore == nil {
		return nil, nil
	}
	return o.skippedRowStore.ListSkippedRows(ctx, tenantID, jobID)
}

// CreateImportJob creates a new import job and publishes an event
func (o *ImportOrchestrator) CreateImportJob(ctx context.Context, req CreateJobRequest) (*importDomain.ImportJob, error) {
	// Validate entity type is supported
	if !o.processorRegistry.HasProcessor(req.EntityType) {
		return nil, domain.NewValidationError("entity_type",
			fmt.Sprintf("no processor registered for entity type: %s", req.EntityType))
	}

	// Convert EntityType to ImportJobType
	// Note: Using string conversion since ImportJobType may not have all constants defined
	var jobType importDomain.ImportJobType
	switch req.EntityType {
	case importDomain.EntityTypeProspect:
		jobType = importDomain.ImportJobType("prospects")
	case importDomain.EntityTypeOwner:
		jobType = importDomain.ImportJobTypeOwners
	case importDomain.EntityTypeProperty:
		jobType = importDomain.ImportJobTypeProperties
	case importDomain.EntityTypeRenter:
		jobType = importDomain.ImportJobType("renters")
	case importDomain.EntityTypeLease:
		jobType = importDomain.ImportJobTypeLeases
	case importDomain.EntityTypeLeaseOnboarding:
		jobType = importDomain.ImportJobType("lease_onboarding")
	case importDomain.EntityTypePropertyWithUnits:
		jobType = importDomain.ImportJobType("properties_with_units")
	case importDomain.EntityTypeTaxRecords:
		jobType = importDomain.ImportJobType("tax_records")
	case importDomain.EntityTypeLegacyCombo:
		jobType = importDomain.ImportJobType("legacy_combo")
	case importDomain.EntityTypeDocuments:
		jobType = importDomain.ImportJobType("documents")
	case importDomain.EntityTypeRenterPayments:
		jobType = importDomain.ImportJobType("renter_payments")
	case importDomain.EntityTypeRenterPaymentsInvoice:
		jobType = importDomain.ImportJobType("renter_payments_invoice")
	case importDomain.EntityTypeOwnerDisbursements:
		jobType = importDomain.ImportJobType("owner_disbursements")
	case importDomain.EntityTypeExpenses:
		jobType = importDomain.ImportJobType("expenses")
	case importDomain.EntityTypeInvoices:
		jobType = importDomain.ImportJobType("invoices")
	case importDomain.EntityTypeRenterOpeningBalances:
		jobType = importDomain.ImportJobType("renter_opening_balances")
	case importDomain.EntityTypeOwnerOpeningBalances:
		jobType = importDomain.ImportJobType("owner_opening_balances")
	default:
		return nil, domain.NewValidationError("entity_type", "invalid entity type")
	}

	// Create import job using existing domain model
	// Note: NewImportJob automatically adds ImportJobCreatedEvent to the job's event list
	job, err := importDomain.NewImportJob(
		jobType,
		req.FileName,
		req.TotalRows,
		req.TenantID,
		req.CreatedBy,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create import job: %w", err)
	}

	// Set job options (e.g., tax_year for tax imports, zip_temp_path for document imports, dry_run for preview mode)
	if req.TaxYear != nil || req.ZipTempPath != "" || req.DryRun || req.SkipPaymentSchedule || req.GenerateScheduleFromDate != nil ||
		req.LegacyInvoiceIDMode != "" || req.OnNumberCollision != "" {
		if job.Options == nil {
			job.Options = domain.JSONMap{}
		}
		if req.LegacyInvoiceIDMode != "" {
			job.Options["legacy_invoice_id_mode"] = req.LegacyInvoiceIDMode
		}
		if req.OnNumberCollision != "" {
			job.Options["on_number_collision"] = req.OnNumberCollision
		}
		if req.TaxYear != nil {
			job.Options["tax_year"] = *req.TaxYear
		}
		if req.ZipTempPath != "" {
			job.Options["zip_temp_path"] = req.ZipTempPath
		}
		if req.DryRun {
			job.Options["dry_run"] = true
		}
		if req.SkipPaymentSchedule {
			job.Options["skip_payment_schedule"] = true
		}
		if req.GenerateScheduleFromDate != nil {
			// Stored as ISO date string for JSONMap serialization safety.
			job.Options["generate_schedule_from_date"] = req.GenerateScheduleFromDate.Format("2006-01-02")
		}
	}

	// Update the job's event with complete information
	// The domain constructor creates a basic event, we need to enrich it with file metadata
	events := job.GetEvents()
	if len(events) > 0 {
		if createdEvent, ok := events[0].(*importDomain.ImportJobCreatedEvent); ok {
			createdEvent.FileID = req.FileID
			createdEvent.FileSize = req.FileSize
			createdEvent.EntityType = req.EntityType
			createdEvent.SkipDuplicates = req.SkipDuplicates
			createdEvent.ContinueOnError = req.ContinueOnError
			createdEvent.ValidateOnly = req.ValidateOnly
		}
	}

	// Save job to repository using Save method (with outbox pattern)
	// This will atomically save the job and publish events to the outbox
	if err := o.jobRepository.Save(ctx, job); err != nil {
		return nil, fmt.Errorf("failed to save import job: %w", err)
	}

	// Note: Events are now published via outbox pattern, no need for direct event publishing
	// The outbox processor will automatically publish events to NATS in the background

	o.logger.Info("Import job created",
		domain.Field{Key: "job_id", Value: job.ID.String()},
		domain.Field{Key: "entity_type", Value: string(req.EntityType)},
		domain.Field{Key: "total_rows", Value: req.TotalRows})

	return job, nil
}

// ProcessImportJob processes an import job
func (o *ImportOrchestrator) ProcessImportJob(ctx context.Context, jobID, tenantID, fileID domain.ID) error {
	// Fetch job from repository with retry logic to handle eventual consistency
	// The job might not be visible immediately after the event is published due to
	// the race between HTTP transaction commit and async event processing
	var job *importDomain.ImportJob
	var err error
	maxRetries := 5
	baseDelay := 100 * time.Millisecond

	for attempt := 0; attempt < maxRetries; attempt++ {
		job, err = o.jobRepository.FindByID(ctx, jobID, tenantID)
		if err == nil {
			break
		}

		// Check if this is a "not found" error (expected during race condition)
		if domain.IsNotFoundError(err) && attempt < maxRetries-1 {
			delay := baseDelay * time.Duration(1<<attempt) // Exponential backoff: 100ms, 200ms, 400ms, 800ms, 1600ms
			time.Sleep(delay)
			continue
		}

		return fmt.Errorf("failed to fetch job: %w", err)
	}

	if job == nil {
		return fmt.Errorf("failed to fetch job after %d retries: job not found", maxRetries)
	}

	// Check if job can be started
	if !job.CanStart() {
		return domain.NewBusinessLogicError("invalid_status",
			fmt.Sprintf("job cannot be started from status: %s", job.Status))
	}

	// Get processor for entity type
	entityType := o.convertJobTypeToEntityType(job.Type)
	processor, err := o.processorRegistry.GetProcessor(entityType)
	if err != nil {
		return fmt.Errorf("failed to get processor: %w", err)
	}

	// Start processing
	// Note: StartProcessing automatically adds ImportJobStatusChangedEvent to the job's event list
	if err := job.StartProcessing(); err != nil {
		return fmt.Errorf("failed to start processing: %w", err)
	}

	// Save job status using Save method (with outbox pattern)
	// This will atomically update the job and publish status changed events to the outbox
	if err := o.jobRepository.Save(ctx, job); err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	// Process records
	startTime := time.Now()

	// For ZIP-based imports (documents, renter_payments with attachments, etc.),
	// read from local temp file (avoids S3 round-trip).
	// For all other imports, fetch from S3 storage.
	var csvSource io.Reader
	var zipTempPath string // Track for cleanup

	// Check for ZIP temp path in job options (used by documents, renter_payments, owner_disbursements, etc.)
	if job.Options != nil {
		if tp, ok := job.Options["zip_temp_path"].(string); ok {
			zipTempPath = tp
		}
	}

	if zipTempPath != "" {
		// Always clean up the temp file when processing ends (success or failure)
		defer func() {
			if removeErr := os.Remove(zipTempPath); removeErr != nil && !os.IsNotExist(removeErr) {
				o.logger.Warn("Failed to delete ZIP temp file",
					domain.Field{Key: "job_id", Value: job.ID.String()},
					domain.Field{Key: "temp_path", Value: zipTempPath},
					domain.Field{Key: "error", Value: removeErr.Error()})
			} else if removeErr == nil {
				o.logger.Info("Deleted ZIP temp file after processing",
					domain.Field{Key: "job_id", Value: job.ID.String()},
					domain.Field{Key: "temp_path", Value: zipTempPath})
			}
		}()

		o.logger.Info("Reading ZIP from local temp file",
			domain.Field{Key: "job_id", Value: job.ID.String()},
			domain.Field{Key: "temp_path", Value: zipTempPath})

		zipData, readErr := os.ReadFile(zipTempPath)
		if readErr != nil {
			o.logger.Error("Failed to read ZIP temp file",
				domain.Field{Key: "job_id", Value: job.ID.String()},
				domain.Field{Key: "temp_path", Value: zipTempPath},
				domain.Field{Key: "error", Value: readErr.Error()})
			job.FailWithMessage(fmt.Sprintf("failed to read ZIP temp file: %v", readErr))
			o.jobRepository.Save(ctx, job)
			return fmt.Errorf("failed to read ZIP temp file: %w", readErr)
		}

		// Pass ZIP data to the document processor via SetZipData interface
		type zipDataSetter interface {
			SetZipData(data []byte) error
		}
		if setter, ok := processor.(zipDataSetter); ok {
			if setErr := setter.SetZipData(zipData); setErr != nil {
				o.logger.Error("Failed to validate ZIP archive",
					domain.Field{Key: "job_id", Value: job.ID.String()},
					domain.Field{Key: "error", Value: setErr.Error()})
				job.FailWithMessage(fmt.Sprintf("invalid ZIP archive: %v", setErr))
				o.jobRepository.Save(ctx, job)
				return fmt.Errorf("invalid ZIP archive: %w", setErr)
			}
		}

		// Extract manifest.csv from the validated ZIP as the CSV source
		zipExtractor := NewZipExtractor()
		archive, zipErr := zipExtractor.ValidateAndOpen(zipData)
		if zipErr != nil {
			job.FailWithMessage(fmt.Sprintf("failed to open ZIP archive: %v", zipErr))
			o.jobRepository.Save(ctx, job)
			return fmt.Errorf("failed to open ZIP archive: %w", zipErr)
		}
		manifestReader, manifestErr := archive.GetManifestReader()
		if manifestErr != nil {
			job.FailWithMessage(fmt.Sprintf("failed to read manifest.csv: %v", manifestErr))
			o.jobRepository.Save(ctx, job)
			return fmt.Errorf("failed to read manifest.csv: %w", manifestErr)
		}
		defer manifestReader.Close()

		// Read manifest into memory so we can create a CSV reader from it
		manifestData, readManifestErr := io.ReadAll(manifestReader)
		if readManifestErr != nil {
			job.FailWithMessage(fmt.Sprintf("failed to read manifest.csv content: %v", readManifestErr))
			o.jobRepository.Save(ctx, job)
			return fmt.Errorf("failed to read manifest.csv content: %w", readManifestErr)
		}
		csvSource = bytes.NewReader(manifestData)

		o.logger.Info("ZIP archive validated, manifest.csv extracted from temp file",
			domain.Field{Key: "job_id", Value: job.ID.String()},
			domain.Field{Key: "zip_size", Value: len(zipData)})
	} else {
		// CSV imports: fetch from S3 storage
		fileURL := fileID.String()

		o.logger.Info("Fetching import file from storage",
			domain.Field{Key: "job_id", Value: job.ID.String()},
			domain.Field{Key: "file_id", Value: fileID.String()})

		fileReader, err := o.fileService.GetFileReader(ctx, fileURL)
		if err != nil {
			o.logger.Error("Failed to retrieve import file from storage",
				domain.Field{Key: "job_id", Value: job.ID.String()},
				domain.Field{Key: "file_url", Value: fileURL},
				domain.Field{Key: "error", Value: err.Error()})
			job.FailWithMessage(fmt.Sprintf("failed to retrieve file from storage: %v", err))
			o.jobRepository.Save(ctx, job)
			return fmt.Errorf("failed to retrieve file from storage: %w", err)
		}
		defer fileReader.Close()

		csvSource = fileReader
	}

	// Create a streaming CSV reader
	csvReader, mappedHeaders, extractedTaxYear, err := o.newCSVReader(csvSource)
	if err != nil {
		o.logger.Error("Failed to parse CSV headers during processing",
			domain.Field{Key: "job_id", Value: job.ID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		job.FailWithMessage(fmt.Sprintf("failed to parse CSV headers: %v", err))
		o.jobRepository.Save(ctx, job)
		return fmt.Errorf("failed to parse CSV headers: %w", err)
	}

	o.logger.Info("Streaming CSV file for processing",
		domain.Field{Key: "job_id", Value: job.ID.String()},
		domain.Field{Key: "expected_rows", Value: job.TotalRecords})

	results := &importDomain.BatchResults{
		TotalRecords:     job.TotalRecords,
		ProcessedRecords: 0,
		SuccessCount:     0,
		FailedCount:      0,
		SkippedCount:     0,
		Results:          make([]*importDomain.ProcessResult, 0),
	}

	options := importDomain.ProcessOptions{
		SkipDuplicates:  true,
		ContinueOnError: true,
		ValidateOnly:    false,
	}

	// Extract processing options stored on the job (set during CreateImportJob).
	if job.Options != nil {
		// DryRun — preview mode: processors short-circuit before any DB writes.
		if dryRunVal, ok := job.Options["dry_run"]; ok {
			if b, ok2 := dryRunVal.(bool); ok2 {
				options.DryRun = b
			}
		}

		// Legacy-combo payment schedule controls.
		if skipVal, ok := job.Options["skip_payment_schedule"]; ok {
			if b, ok2 := skipVal.(bool); ok2 {
				options.SkipPaymentSchedule = b
			}
		}
		if fromDateVal, ok := job.Options["generate_schedule_from_date"]; ok {
			if s, ok2 := fromDateVal.(string); ok2 && s != "" {
				if t, err := time.Parse("2006-01-02", s); err == nil {
					options.GenerateScheduleFromDate = &t
				}
			}
		}

		// TaxYear override for tax imports.
		if taxYearVal, ok := job.Options["tax_year"]; ok {
			switch v := taxYearVal.(type) {
			case int:
				options.TaxYear = &v
			case float64:
				year := int(v)
				options.TaxYear = &year
			case int64:
				year := int(v)
				options.TaxYear = &year
			}
		}
	}

	// PreProcess hook
	if err := processor.PreProcess(ctx, job); err != nil {
		o.logger.Error("PreProcess hook failed",
			domain.Field{Key: "error", Value: err.Error()})
	}

	// Process each record. Error isolation is per-record: processor.ProcessRecord
	// runs each row in its own tenant-scoped transaction, so a failure (e.g. a
	// duplicate key on a tax account) rolls back only that row. With
	// ContinueOnError the loop records the failure and moves on; otherwise it stops.
	failedErrorSamples := make([]string, 0, 100) // Keep first 100 error samples for API visibility
	// Per-row skip detail (row number + reason) for the report. Capped to bound
	// memory + the eventual insert when a huge file is mostly duplicates; beyond
	// the cap the aggregate skipped_records counter still tells the full story.
	skippedRows := make([]importDomain.SkippedRow, 0, 128)
	const maxSkippedRowSamples = 10000

	dataRowIndex := 0
	for {
		row, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			o.logger.Error("Failed to read CSV row during processing",
				domain.Field{Key: "job_id", Value: job.ID.String()},
				domain.Field{Key: "row", Value: dataRowIndex + 1},
				domain.Field{Key: "error", Value: err.Error()})
			job.FailWithMessage(fmt.Sprintf("failed to read CSV row %d: %v", dataRowIndex+1, err))
			o.jobRepository.Save(ctx, job)
			return fmt.Errorf("failed to read CSV row %d: %w", dataRowIndex+1, err)
		}

		record := make(map[string]string)
		for i, header := range mappedHeaders {
			if i < len(row) {
				record[header] = row[i]
			}
		}
		if extractedTaxYear != "" {
			record["tax_year"] = extractedTaxYear
		}

		result, err := processor.ProcessRecord(ctx, record, job.TenantID, job.CreatedBy, options)
		if err != nil {
			o.logger.Error("Failed to process record",
				domain.Field{Key: "row", Value: dataRowIndex + 1},
				domain.Field{Key: "error", Value: err.Error()})

			if !options.ContinueOnError {
				break
			}
			continue
		}

		results.Results = append(results.Results, result)
		results.ProcessedRecords++

		if result.Action == importDomain.ImportActionSkipped {
			// Intentionally not created (idempotent duplicate or policy-resolved
			// collision). ProcessRecord reports Success=true for a clean skip, so
			// this branch MUST come before the success tally — otherwise skips are
			// counted as successful and successful+failed exceeds the rows actually
			// persisted (the source of the reconciliation gap).
			results.SkippedCount++
			job.IncrementSkipped()

			// Capture the skip detail (row + reason) so the report can list it.
			if len(skippedRows) < maxSkippedRowSamples {
				reason := "skipped"
				identifier := ""
				// Prefer an explicit skip_reason (a couple of processors set one),
				// then fall back to the first ProcessingError message — most
				// processors already attach a human reason there on a clean skip
				// (e.g. "Owner with same identity already exists") — so the report
				// carries a meaningful reason without touching every processor.
				if len(result.ProcessingErrors) > 0 && result.ProcessingErrors[0].Message != "" {
					reason = result.ProcessingErrors[0].Message
				}
				if result.Metadata != nil {
					if r, ok := result.Metadata["skip_reason"].(string); ok && r != "" {
						reason = r
					}
					if id, ok := result.Metadata["identifier"].(string); ok {
						identifier = id
					}
				}
				skippedRows = append(skippedRows, importDomain.SkippedRow{
					RowNumber:  dataRowIndex + 2, // +1 for 1-indexed, +1 for header row
					Identifier: identifier,
					Reason:     reason,
				})
			}
		} else if result.Success {
			results.SuccessCount++
			job.IncrementSuccessful()
		} else {
			results.FailedCount++
			job.IncrementFailed()

			// Collect first 100 failures with details for API visibility
			if len(failedErrorSamples) < 100 {
				var errorMsg string
				if len(result.ProcessingErrors) > 0 {
					errorMsg = fmt.Sprintf("Row %d: %s", dataRowIndex+2, result.ProcessingErrors[0].Message)
				} else if len(result.ValidationErrors) > 0 {
					errorMsg = fmt.Sprintf("Row %d: %s - %s", dataRowIndex+2, result.ValidationErrors[0].Column, result.ValidationErrors[0].Message)
				} else {
					errorMsg = fmt.Sprintf("Row %d: failed (action=%s)", dataRowIndex+2, result.Action)
				}
				failedErrorSamples = append(failedErrorSamples, errorMsg)
			}

			// Persist per-row failures into job.ValidationErrors so
			// GET /api/v1/imports/jobs/:id/report can surface them. Both
			// validation-shape errors and downstream processing errors
			// (e.g. CreateTransaction failures) get a row-numbered entry.
			// Capped to keep the JSONB column bounded when every row fails
			// the same way — beyond the cap the operator already knows
			// "everything failed" from the aggregate counters.
			rowNumber := dataRowIndex + 2 // +1 for 1-indexed, +1 for header row
			for _, ve := range result.ValidationErrors {
				if len(job.ValidationErrors) >= maxJobValidationErrors {
					break
				}
				if ve.Row == 0 {
					ve.Row = rowNumber
				}
				job.ValidationErrors = append(job.ValidationErrors, ve)
			}
			for _, pe := range result.ProcessingErrors {
				if len(job.ValidationErrors) >= maxJobValidationErrors {
					break
				}
				job.ValidationErrors = append(job.ValidationErrors, importDomain.ValidationError{
					Row:     rowNumber,
					Message: pe.Message,
				})
			}
		}

		job.IncrementProcessed()

		// Send progress updates every 100 records
		if results.ProcessedRecords%100 == 0 {
			if err := o.jobRepository.Update(ctx, job); err != nil {
				o.logger.Error("Failed to update job progress",
					domain.Field{Key: "error", Value: err.Error()})
			}
			o.publishProgressEvent(ctx, job)
		}

		dataRowIndex++
	}

	duration := time.Since(startTime)
	results.Duration = duration.Milliseconds()

	// Store error details on the job for API visibility
	if len(failedErrorSamples) > 0 {
		job.ErrorDetails = failedErrorSamples
	}

	// Persist per-row skip detail (best-effort — diagnostic metadata, not
	// business state, so a failure here must not fail the import). Written via
	// the pgx store (import.import_skipped_rows), independent of the
	// GORM job transaction.
	if o.skippedRowStore != nil && len(skippedRows) > 0 {
		if err := o.skippedRowStore.SaveSkippedRows(ctx, job.TenantID, job.ID, skippedRows); err != nil {
			o.logger.Warn("Failed to persist skipped-row detail (import unaffected)",
				domain.Field{Key: "job_id", Value: job.ID.String()},
				domain.Field{Key: "skipped_rows", Value: len(skippedRows)},
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	// If this was a dry-run, build the preview report from per-row WouldCreate
	// payloads and persist it in job.Options["preview_report"] so GetJobReport
	// can surface it without needing an extra DB column.
	if options.DryRun {
		preview := buildPreviewReport(results.Results, true)
		if preview != nil {
			if job.Options == nil {
				job.Options = domain.JSONMap{}
			}
			// Serialise the report as a plain map so it round-trips cleanly
			// through the JSONMap (JSONB) column without custom marshallers.
			job.Options["preview_report"] = map[string]interface{}{
				"dry_run":            preview.DryRun,
				"total_rows":         preview.TotalRows,
				"valid_rows":         preview.ValidRows,
				"rejected_rows":      preview.RejectedRows,
				"rejection_reasons":  preview.RejectionReasons,
				"would_create":       preview.WouldCreate,
				"would_use_existing": preview.WouldUseExisting,
				"payment_schedule":   previewPaymentScheduleToMap(preview.PaymentSchedule),
				"warnings":           previewWarningsToSlice(preview.Warnings),
			}
			o.logger.Info("Dry-run preview report built",
				domain.Field{Key: "job_id", Value: job.ID.String()},
				domain.Field{Key: "total_rows", Value: preview.TotalRows},
				domain.Field{Key: "valid_rows", Value: preview.ValidRows},
				domain.Field{Key: "rejected_rows", Value: preview.RejectedRows})
		}
	}

	// PostProcess hook
	if err := processor.PostProcess(ctx, job, results); err != nil {
		o.logger.Error("PostProcess hook failed",
			domain.Field{Key: "error", Value: err.Error()})
	}

	// Auto-post pending ledger entries when:
	//   1. The job type produces ledger-trackable payment records
	//   2. This is NOT a dry-run or validate-only pass
	//   3. A LedgerPostingService has been wired in
	//
	// PostToLedger is idempotent: rows already at ledger_status="posted" or
	// "skipped" are silently counted in result.Skipped, so a subsequent manual
	// call via POST /jobs/:id/post-ledger will be a no-op. Partial posting
	// failures are non-fatal — the import job itself is still marked completed;
	// the failure details are surfaced via job.Options["ledger_posting_result"].
	if _, eligible := ledgerEligibleJobTypes[job.Type]; eligible &&
		!options.DryRun && !options.ValidateOnly &&
		o.ledgerPostingService != nil {

		postReq := PostToLedgerRequest{PostAll: true}
		postResult, postErr := o.ledgerPostingService.PostToLedger(
			ctx,
			job.ID.String(),
			postReq,
			job.TenantID,
			job.CreatedBy,
		)
		if postErr != nil {
			o.logger.Warn("Auto ledger posting failed (import still marked completed)",
				domain.Field{Key: "job_id", Value: job.ID.String()},
				domain.Field{Key: "error", Value: postErr.Error()})
			if job.Options == nil {
				job.Options = domain.JSONMap{}
			}
			job.Options["ledger_posting_result"] = map[string]interface{}{
				"auto_triggered": true,
				"error":          postErr.Error(),
			}
		} else {
			o.logger.Info("Auto ledger posting completed",
				domain.Field{Key: "job_id", Value: job.ID.String()},
				domain.Field{Key: "posted", Value: postResult.Posted},
				domain.Field{Key: "failed", Value: postResult.Failed},
				domain.Field{Key: "skipped", Value: postResult.Skipped})
			if job.Options == nil {
				job.Options = domain.JSONMap{}
			}
			job.Options["ledger_posting_result"] = map[string]interface{}{
				"auto_triggered":      true,
				"total_requested":     postResult.TotalRequested,
				"posted":              postResult.Posted,
				"failed":              postResult.Failed,
				"skipped":             postResult.Skipped,
				"errors":              postResult.Errors,
				"reconciliation_warn": postResult.ReconciliationWarn,
			}
		}
	}

	// Mark job as completed
	// Note: Complete() automatically adds ImportJobCompletedEvent to the job's event list
	job.Complete()

	// Save job using Save method (with outbox pattern)
	// This will atomically update the job and publish completion events to the outbox
	if err := o.jobRepository.Save(ctx, job); err != nil {
		return fmt.Errorf("failed to update job completion: %w", err)
	}

	// Log completion with error samples if there were failures
	if results.FailedCount > 0 && len(failedErrorSamples) > 0 {
		o.logger.Warn("Import job completed with failures",
			domain.Field{Key: "job_id", Value: job.ID.String()},
			domain.Field{Key: "success_count", Value: results.SuccessCount},
			domain.Field{Key: "failed_count", Value: results.FailedCount},
			domain.Field{Key: "skipped_count", Value: results.SkippedCount},
			domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
			domain.Field{Key: "sample_errors", Value: strings.Join(failedErrorSamples, "; ")})
	} else {
		o.logger.Info("Import job completed",
			domain.Field{Key: "job_id", Value: job.ID.String()},
			domain.Field{Key: "success_count", Value: results.SuccessCount},
			domain.Field{Key: "failed_count", Value: results.FailedCount},
			domain.Field{Key: "duration_ms", Value: duration.Milliseconds()})
	}

	return nil
}

// GetJobStatus retrieves the status of an import job
func (o *ImportOrchestrator) GetJobStatus(ctx context.Context, jobID, tenantID domain.ID) (*importDomain.ImportJob, error) {
	job, err := o.jobRepository.FindByID(ctx, jobID, tenantID)
	if err != nil {
		return nil, err
	}
	return job, nil
}

// ListJobs lists import jobs for a tenant
func (o *ImportOrchestrator) ListJobs(
	ctx context.Context,
	tenantID domain.ID,
	filters importDomain.ImportJobFilters,
) ([]*importDomain.ImportJob, int, error) {
	jobs, err := o.jobRepository.List(ctx, tenantID, filters)
	if err != nil {
		return nil, 0, err
	}
	return jobs, len(jobs), nil
}

// CancelJob cancels an import job
func (o *ImportOrchestrator) CancelJob(ctx context.Context, jobID, tenantID domain.ID) error {
	job, err := o.jobRepository.FindByID(ctx, jobID, tenantID)
	if err != nil {
		return err
	}

	// Check if job is in a final status
	if job.Status == importDomain.ImportJobStatusCompleted ||
		job.Status == importDomain.ImportJobStatusFailed {
		return domain.NewBusinessLogicError("invalid_status",
			"cannot cancel job in final status")
	}

	// TODO: Implement cancellation logic
	// For now, just mark as failed with cancellation message
	job.FailWithMessage("Job cancelled by user")

	// Use Save to publish failure events
	if err := o.jobRepository.Save(ctx, job); err != nil {
		return err
	}

	return nil
}
