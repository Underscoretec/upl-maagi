package server

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	// Generated protobuf types
	rentalpb "maagi/internal/grpc/generated/proto/rental/v1"
	commonpb "maagi/internal/grpc/generated/proto/common/v1"

	// Domain types
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// BulkImportHandler handles streaming bulk import operations
type BulkImportHandler struct {
	server    *RenterManagementServer
	operation *BulkOperation
}

// NewBulkImportHandler creates a new bulk import handler
func NewBulkImportHandler(server *RenterManagementServer, operation *BulkOperation) *BulkImportHandler {
	return &BulkImportHandler{
		server:    server,
		operation: operation,
	}
}

// HandleProspectImportStream handles the streaming prospect import process
func (bih *BulkImportHandler) HandleProspectImportStream(
	stream rentalpb.RenterManagementService_BulkImportProspectsServer,
) error {
	
	ctx := stream.Context()
	
	// Send operation started response
	if err := stream.Send(&rentalpb.BulkImportProspectsResponse{
		ResponseType: &rentalpb.BulkImportProspectsResponse_OperationStarted{
			OperationStarted: &rentalpb.BulkOperationStarted{
				OperationId: bih.operation.ID,
				StartedAt:   timestamppb.New(time.Now()),
			},
		},
	}); err != nil {
		return fmt.Errorf("failed to send operation started: %w", err)
	}

	// Start the operation
	bih.operation.Start()
	
	var importConfig *rentalpb.BulkImportConfig
	var tenantID domain.ID
	var requestedBy domain.ID
	batchResults := make([]*rentalpb.ProspectImportResult, 0)
	
	// Process streaming requests
	for {
		select {
		case <-ctx.Done():
			bih.operation.Cancel("Context cancelled")
			return ctx.Err()
		default:
			// Continue processing
		}
		
		// Check if operation was cancelled
		if bih.operation.IsCancelled() {
			return status.Errorf(codes.Canceled, "operation was cancelled")
		}
		
		req, err := stream.Recv()
		if err == io.EOF {
			// No more data, finalize the import
			break
		}
		if err != nil {
			bih.operation.MarkFailed(fmt.Sprintf("Stream receive error: %v", err))
			return fmt.Errorf("failed to receive request: %w", err)
		}
		
		// Handle different request types
		switch requestType := req.RequestType.(type) {
		case *rentalpb.BulkImportProspectsRequest_ImportConfig:
			// Handle import configuration
			importConfig = requestType.ImportConfig
			var err error
			tenantID, err = domain.ParseID(req.TenantId.Value)
			if err != nil {
				bih.operation.MarkFailed(fmt.Sprintf("Invalid tenant ID: %v", err))
				return status.Errorf(codes.InvalidArgument, "invalid tenant ID: %v", err)
			}
			requestedBy, err = domain.ParseID(req.RequestedBy.Value)
			if err != nil {
				bih.operation.MarkFailed(fmt.Sprintf("Invalid requested by ID: %v", err))
				return status.Errorf(codes.InvalidArgument, "invalid requested by ID: %v", err)
			}
			
			bih.operation.TenantID = tenantID
			bih.operation.RequestedBy = requestedBy
			bih.operation.SetConfiguration("file_format", importConfig.FileFormat)
			bih.operation.SetConfiguration("batch_size", fmt.Sprintf("%d", importConfig.BatchSize))
			bih.operation.SetConfiguration("skip_duplicates", fmt.Sprintf("%t", importConfig.SkipDuplicates))
			bih.operation.SetConfiguration("update_existing", fmt.Sprintf("%t", importConfig.UpdateExisting))
			
			log.Printf("Received import config for operation %s: format=%s, batch_size=%d", 
				bih.operation.ID, importConfig.FileFormat, importConfig.BatchSize)
			
		case *rentalpb.BulkImportProspectsRequest_ProspectData:
			// Handle prospect data batch
			if importConfig == nil {
				bih.operation.MarkFailed("Import configuration not received before data")
				return status.Errorf(codes.FailedPrecondition, "import configuration required before data")
			}
			
			batchResult, err := bih.processBatch(ctx, requestType.ProspectData, importConfig, tenantID, requestedBy)
			if err != nil {
				bih.operation.AddError(fmt.Sprintf("Batch %d processing error: %v", requestType.ProspectData.BatchNumber, err))
				
				// Send error response but continue processing
				errorResponse := &rentalpb.BulkImportProspectsResponse{
					ResponseType: &rentalpb.BulkImportProspectsResponse_Error{
						Error: &commonpb.ErrorInfo{
							Code:    "BATCH_PROCESSING_ERROR",
							Message: fmt.Sprintf("Failed to process batch %d: %v", requestType.ProspectData.BatchNumber, err),
						},
					},
				}
				if sendErr := stream.Send(errorResponse); sendErr != nil {
					return fmt.Errorf("failed to send error response: %w", sendErr)
				}
				continue
			}
			
			batchResults = append(batchResults, batchResult)
			
			// Send batch result
			if err := stream.Send(&rentalpb.BulkImportProspectsResponse{
				ResponseType: &rentalpb.BulkImportProspectsResponse_ImportResult{
					ImportResult: batchResult,
				},
			}); err != nil {
				return fmt.Errorf("failed to send batch result: %w", err)
			}
			
			// Send progress update
			progress := bih.calculateProgress(batchResults)
			if err := stream.Send(&rentalpb.BulkImportProspectsResponse{
				ResponseType: &rentalpb.BulkImportProspectsResponse_ProgressUpdate{
					ProgressUpdate: progress,
				},
			}); err != nil {
				return fmt.Errorf("failed to send progress update: %w", err)
			}
			
		case *rentalpb.BulkImportProspectsRequest_CompleteSignal:
			// Handle completion signal
			log.Printf("Received completion signal for operation %s", bih.operation.ID)
			break
		}
	}
	
	// Calculate final summary
	summary := bih.calculateFinalSummary(batchResults)
	
	// Complete the operation
	resultSummary := fmt.Sprintf("Processed %d records: %d successful, %d failed", 
		summary.TotalRecords, summary.SuccessfulRecords, summary.FailedRecords)
	bih.operation.Complete(resultSummary)
	
	// Send final completion response
	completionResponse := &rentalpb.BulkImportProspectsResponse{
		ResponseType: &rentalpb.BulkImportProspectsResponse_OperationCompleted{
			OperationCompleted: &rentalpb.BulkOperationCompleted{
				OperationId:   bih.operation.ID,
				FinalStatus:   bih.operation.Status,
				CompletedAt:   timestamppb.New(*bih.operation.CompletedAt),
				TotalDuration: convertDurationToProto(*bih.operation.ActualDuration),
				Summary:       summary,
			},
		},
	}
	
	if err := stream.Send(completionResponse); err != nil {
		return fmt.Errorf("failed to send completion response: %w", err)
	}
	
	return nil
}

// processBatch processes a single batch of prospect data
func (bih *BulkImportHandler) processBatch(
	ctx context.Context,
	batchData *rentalpb.ProspectData,
	config *rentalpb.BulkImportConfig,
	tenantID, requestedBy domain.ID,
) (*rentalpb.ProspectImportResult, error) {
	
	result := &rentalpb.ProspectImportResult{
		OperationId:      bih.operation.ID,
		BatchNumber:      batchData.BatchNumber,
		ProcessedCount:   0,
		SuccessfulCount:  0,
		FailedCount:      0,
		Errors:          []*rentalpb.ImportError{},
		CreatedProspectIds: []*commonpb.ID{},
	}
	
	log.Printf("Processing batch %d with %d records", batchData.BatchNumber, len(batchData.Records))
	
	// Process each record in the batch
	for _, record := range batchData.Records {
		result.ProcessedCount++
		
		// Check for cancellation
		if bih.operation.IsCancelled() {
			return result, fmt.Errorf("operation cancelled during batch processing")
		}
		
		// Validate record
		if err := bih.validateProspectRecord(record); err != nil {
			result.FailedCount++
			result.Errors = append(result.Errors, &rentalpb.ImportError{
				RowNumber:    record.RowNumber,
				ErrorCode:    "VALIDATION_ERROR",
				ErrorMessage: err.Error(),
				SuggestedFix: "Please check the required fields and format",
			})
			continue
		}
		
		// Check for duplicates if configured
		if config.SkipDuplicates {
			// TODO: Implement duplicate checking against repository
			// For now, we'll simulate duplicate checking
		}
		
		// Create prospect using domain service
		prospect, err := bih.createProspectFromRecord(record, tenantID, requestedBy)
		if err != nil {
			result.FailedCount++
			result.Errors = append(result.Errors, &rentalpb.ImportError{
				RowNumber:     record.RowNumber,
				ErrorCode:     "CREATION_ERROR",
				ErrorMessage:  err.Error(),
				ProvidedValue: record.Email,
				SuggestedFix:  "Verify the data format and try again",
			})
			continue
		}
		
		// TODO: Save prospect using repository
		// For now, we'll simulate successful creation
		
		result.SuccessfulCount++
		result.CreatedProspectIds = append(result.CreatedProspectIds, 
			&commonpb.ID{Value: prospect.ID.String()})
		
		// Add small delay to simulate processing time
		time.Sleep(10 * time.Millisecond)
	}
	
	// Update operation progress
	bih.operation.UpdateProgress(
		bih.operation.ProcessedRecords + int(result.ProcessedCount),
		bih.operation.SuccessfulRecords + int(result.SuccessfulCount),
		bih.operation.FailedRecords + int(result.FailedCount),
		"processing",
	)
	
	log.Printf("Batch %d completed: %d processed, %d successful, %d failed", 
		batchData.BatchNumber, result.ProcessedCount, result.SuccessfulCount, result.FailedCount)
	
	return result, nil
}

// validateProspectRecord validates a prospect record
func (bih *BulkImportHandler) validateProspectRecord(record *rentalpb.ProspectImportRecord) error {
	if record.Email == "" {
		return fmt.Errorf("email is required")
	}
	
	if record.FirstName == "" {
		return fmt.Errorf("first name is required")
	}
	
	if record.LastName == "" {
		return fmt.Errorf("last name is required")
	}
	
	// Basic email validation
	if !strings.Contains(record.Email, "@") {
		return fmt.Errorf("invalid email format")
	}
	
	return nil
}

// createProspectFromRecord creates a domain prospect from import record
func (bih *BulkImportHandler) createProspectFromRecord(
	record *rentalpb.ProspectImportRecord,
	tenantID, createdBy domain.ID,
) (*rentalDomain.Prospect, error) {
	
	prospect, err := rentalDomain.NewProspect(
		record.Email,
		record.FirstName,
		record.LastName,
		record.PhoneNumber,
		tenantID,
		createdBy,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create prospect: %w", err)
	}
	
	// Set source information
	source := record.Source
	if source == "" {
		source = "bulk_import"
	}
	
	sourceDetails := make(domain.JSONMap)
	sourceDetails["import_operation"] = bih.operation.ID
	sourceDetails["batch_number"] = record.RowNumber
	for k, v := range record.AdditionalFields {
		sourceDetails[k] = v
	}
	
	if err := prospect.SetSource(source, sourceDetails, nil, createdBy); err != nil {
		return nil, fmt.Errorf("failed to set source: %w", err)
	}
	
	// TODO: Handle property references if provided
	// This would require property lookup by ID or name
	
	return prospect, nil
}

// calculateProgress calculates current progress from batch results
func (bih *BulkImportHandler) calculateProgress(batchResults []*rentalpb.ProspectImportResult) *rentalpb.BulkImportProgress {
	totalProcessed := int32(0)
	totalSuccessful := int32(0)
	totalFailed := int32(0)
	
	for _, result := range batchResults {
		totalProcessed += result.ProcessedCount
		totalSuccessful += result.SuccessfulCount
		totalFailed += result.FailedCount
	}
	
	progressPercentage := float64(0)
	if bih.operation.TotalRecords > 0 {
		progressPercentage = float64(totalProcessed) / float64(bih.operation.TotalRecords) * 100
	}
	
	// Calculate records per minute
	recordsPerMinute := int32(0)
	if bih.operation.StartedAt != nil {
		elapsed := time.Since(*bih.operation.StartedAt)
		if elapsed.Minutes() > 0 {
			recordsPerMinute = int32(float64(totalProcessed) / elapsed.Minutes())
		}
	}
	
	// Estimate completion time
	estimatedCompletion := time.Now().Add(time.Hour)
	if recordsPerMinute > 0 && bih.operation.TotalRecords > 0 {
		remainingRecords := int32(bih.operation.TotalRecords) - totalProcessed
		remainingMinutes := float64(remainingRecords) / float64(recordsPerMinute)
		estimatedCompletion = time.Now().Add(time.Duration(remainingMinutes) * time.Minute)
	}
	
	return &rentalpb.BulkImportProgress{
		OperationId:         bih.operation.ID,
		TotalRecords:        int32(bih.operation.TotalRecords),
		ProcessedRecords:    totalProcessed,
		SuccessfulRecords:   totalSuccessful,
		FailedRecords:       totalFailed,
		ProgressPercentage:  progressPercentage,
		CurrentPhase:        "processing",
		EstimatedCompletion: timestamppb.New(estimatedCompletion),
		RecordsPerMinute:    recordsPerMinute,
	}
}

// calculateFinalSummary calculates the final operation summary
func (bih *BulkImportHandler) calculateFinalSummary(batchResults []*rentalpb.ProspectImportResult) *rentalpb.BulkOperationSummary {
	totalProcessed := int32(0)
	totalSuccessful := int32(0)
	totalFailed := int32(0)
	errorBreakdown := make(map[string]int32)
	topErrors := make([]string, 0)
	
	// Aggregate results
	for _, result := range batchResults {
		totalProcessed += result.ProcessedCount
		totalSuccessful += result.SuccessfulCount
		totalFailed += result.FailedCount
		
		// Count error types
		for _, err := range result.Errors {
			errorBreakdown[err.ErrorCode]++
			if len(topErrors) < 5 && !contains(topErrors, err.ErrorMessage) {
				topErrors = append(topErrors, err.ErrorMessage)
			}
		}
	}
	
	// Calculate success rate
	successRate := float64(0)
	if totalProcessed > 0 {
		successRate = float64(totalSuccessful) / float64(totalProcessed) * 100
	}
	
	// Calculate processing rate
	processingRate := int32(0)
	if bih.operation.ActualDuration != nil && totalProcessed > 0 {
		minutes := bih.operation.ActualDuration.Minutes()
		if minutes > 0 {
			processingRate = int32(float64(totalProcessed) / minutes)
		}
	}
	
	return &rentalpb.BulkOperationSummary{
		OperationType:            rentalpb.BulkOperationType_BULK_OPERATION_TYPE_PROSPECT_IMPORT,
		FinalStatus:             bih.operation.Status,
		TotalRecords:            totalProcessed,
		SuccessfulRecords:       totalSuccessful,
		FailedRecords:           totalFailed,
		SkippedRecords:          0, // Not implemented yet
		SuccessRate:             successRate,
		TotalProcessingTime:     convertDurationToProto(*bih.operation.ActualDuration),
		AverageRecordsPerMinute: processingRate,
		TopErrorMessages:        topErrors,
		ErrorBreakdown:          errorBreakdown,
		// TODO: Generate result file URL for detailed results
	}
}

// Helper function to check if slice contains string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// CSVParser provides CSV parsing utilities for bulk imports
type CSVParser struct {
	fieldMappings map[string]string
	headers       []string
}

// NewCSVParser creates a new CSV parser with field mappings
func NewCSVParser(fieldMappings map[string]string) *CSVParser {
	return &CSVParser{
		fieldMappings: fieldMappings,
	}
}

// ParseCSVData parses CSV data into prospect import records
func (cp *CSVParser) ParseCSVData(csvData string) ([]*rentalpb.ProspectImportRecord, error) {
	reader := csv.NewReader(strings.NewReader(csvData))
	
	// Read header
	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV headers: %w", err)
	}
	cp.headers = headers
	
	var records []*rentalpb.ProspectImportRecord
	rowNumber := 1 // Start from 1 (header is row 0)
	
	// Read data rows
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV row %d: %w", rowNumber+1, err)
		}
		
		rowNumber++
		record, err := cp.parseCSVRow(row, rowNumber)
		if err != nil {
			return nil, fmt.Errorf("failed to parse row %d: %w", rowNumber, err)
		}
		
		records = append(records, record)
	}
	
	return records, nil
}

// parseCSVRow parses a single CSV row into a prospect import record
func (cp *CSVParser) parseCSVRow(row []string, rowNumber int) (*rentalpb.ProspectImportRecord, error) {
	if len(row) != len(cp.headers) {
		return nil, fmt.Errorf("row has %d columns but expected %d", len(row), len(cp.headers))
	}
	
	record := &rentalpb.ProspectImportRecord{
		RowNumber:        strconv.Itoa(rowNumber),
		AdditionalFields: make(map[string]string),
		PropertyReferences: []string{},
	}
	
	// Map CSV columns to prospect fields
	for i, value := range row {
		if i >= len(cp.headers) {
			continue
		}
		
		header := cp.headers[i]
		
		// Apply field mapping if configured
		fieldName := header
		if mappedName, exists := cp.fieldMappings[header]; exists {
			fieldName = mappedName
		}
		
		// Map to prospect fields
		switch fieldName {
		case "email":
			record.Email = value
		case "first_name":
			record.FirstName = value
		case "last_name":
			record.LastName = value
		case "phone_number", "phone":
			record.PhoneNumber = value
		case "source":
			record.Source = value
		case "properties", "property_references":
			// Split comma-separated property references
			if value != "" {
				record.PropertyReferences = strings.Split(value, ",")
				// Trim whitespace
				for j, ref := range record.PropertyReferences {
					record.PropertyReferences[j] = strings.TrimSpace(ref)
				}
			}
		default:
			// Store as additional field
			record.AdditionalFields[fieldName] = value
		}
	}
	
	return record, nil
}