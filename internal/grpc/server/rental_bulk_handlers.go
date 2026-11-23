package server

import (
	"fmt"
	"io"
	"log"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	// Generated protobuf types
	rentalpb "maagi/internal/grpc/generated/proto/rental/v1"
	commonpb "maagi/internal/grpc/generated/proto/common/v1"
)

// ==== Bulk Vetting Handler ====

// BulkVettingHandler handles streaming bulk vetting operations
type BulkVettingHandler struct {
	server    *RenterManagementServer
	operation *BulkOperation
}

// NewBulkVettingHandler creates a new bulk vetting handler
func NewBulkVettingHandler(server *RenterManagementServer, operation *BulkOperation) *BulkVettingHandler {
	return &BulkVettingHandler{
		server:    server,
		operation: operation,
	}
}

// HandleVettingStream handles the streaming vetting process
func (bvh *BulkVettingHandler) HandleVettingStream(
	stream rentalpb.RenterManagementService_BulkVettingProcessServer,
) error {
	
	ctx := stream.Context()
	
	log.Printf("Starting bulk vetting operation: %s", bvh.operation.ID)
	
	// Start the operation
	bvh.operation.Start()
	
	// Send operation started response
	if err := stream.Send(&rentalpb.BulkVettingProcessResponse{
		ResponseType: &rentalpb.BulkVettingProcessResponse_OperationStarted{
			OperationStarted: &rentalpb.BulkOperationStarted{
				OperationId: bvh.operation.ID,
				StartedAt:   timestamppb.New(*bvh.operation.StartedAt),
			},
		},
	}); err != nil {
		return fmt.Errorf("failed to send operation started: %w", err)
	}
	
	var vettingConfig *rentalpb.BulkVettingConfig
	batchCount := 0
	totalProspects := 0
	
	// Process streaming requests
	for {
		select {
		case <-ctx.Done():
			bvh.operation.Cancel("Context cancelled")
			return ctx.Err()
		default:
			// Continue processing
		}
		
		// Check if operation was cancelled
		if bvh.operation.IsCancelled() {
			return status.Errorf(codes.Canceled, "operation was cancelled")
		}
		
		req, err := stream.Recv()
		if err == io.EOF {
			// No more data, finalize the vetting process
			break
		}
		if err != nil {
			bvh.operation.MarkFailed(fmt.Sprintf("Stream receive error: %v", err))
			return fmt.Errorf("failed to receive request: %w", err)
		}
		
		// Handle different request types
		switch requestType := req.RequestType.(type) {
		case *rentalpb.BulkVettingProcessRequest_VettingConfig:
			// Handle vetting configuration
			vettingConfig = requestType.VettingConfig
			
			bvh.operation.SetConfiguration("workflow_type", vettingConfig.DefaultWorkflowType.String())
			bvh.operation.SetConfiguration("concurrent_workflows", fmt.Sprintf("%d", vettingConfig.ConcurrentWorkflows))
			bvh.operation.SetConfiguration("auto_approve", fmt.Sprintf("%t", vettingConfig.AutoApproveThreshold))
			
			log.Printf("Received vetting config for operation %s: workflow_type=%s, concurrent=%d", 
				bvh.operation.ID, vettingConfig.DefaultWorkflowType.String(), vettingConfig.ConcurrentWorkflows)
			
		case *rentalpb.BulkVettingProcessRequest_BatchData:
			// Handle vetting batch data
			if vettingConfig == nil {
				bvh.operation.MarkFailed("Vetting configuration not received before data")
				return status.Errorf(codes.FailedPrecondition, "vetting configuration required before data")
			}
			
			batchCount++
			batchProspects := len(requestType.BatchData.VettingRequests)
			totalProspects += batchProspects
			
			// TODO: Implement actual vetting logic
			// For now, simulate vetting process
			batchResult := bvh.simulateVettingBatch(requestType.BatchData, vettingConfig)
			
			// Send batch result
			if err := stream.Send(&rentalpb.BulkVettingProcessResponse{
				ResponseType: &rentalpb.BulkVettingProcessResponse_BatchResult{
					BatchResult: batchResult,
				},
			}); err != nil {
				return fmt.Errorf("failed to send batch result: %w", err)
			}
			
			// Send progress update
			progress := bvh.calculateVettingProgress(batchCount, totalProspects)
			if err := stream.Send(&rentalpb.BulkVettingProcessResponse{
				ResponseType: &rentalpb.BulkVettingProcessResponse_ProgressUpdate{
					ProgressUpdate: progress,
				},
			}); err != nil {
				return fmt.Errorf("failed to send progress update: %w", err)
			}
			
		case *rentalpb.BulkVettingProcessRequest_CompleteSignal:
			// Handle completion signal
			log.Printf("Received completion signal for vetting operation %s", bvh.operation.ID)
		}
	}
	
	// Complete the operation
	summary := fmt.Sprintf("Processed %d vetting requests across %d batches", totalProspects, batchCount)
	bvh.operation.Complete(summary)
	
	// Send completion response
	if err := stream.Send(&rentalpb.BulkVettingProcessResponse{
		ResponseType: &rentalpb.BulkVettingProcessResponse_OperationCompleted{
			OperationCompleted: &rentalpb.BulkOperationCompleted{
				OperationId:   bvh.operation.ID,
				FinalStatus:   bvh.operation.Status,
				CompletedAt:   timestamppb.New(*bvh.operation.CompletedAt),
				TotalDuration: convertDurationToProto(*bvh.operation.ActualDuration),
				Summary: &rentalpb.BulkOperationSummary{
					OperationType: rentalpb.BulkOperationType_BULK_OPERATION_TYPE_VETTING_PROCESS,
					FinalStatus:   bvh.operation.Status,
				},
			},
		},
	}); err != nil {
		return fmt.Errorf("failed to send completion response: %w", err)
	}
	
	return nil
}

// simulateVettingBatch simulates processing a vetting batch
func (bvh *BulkVettingHandler) simulateVettingBatch(
	batchData *rentalpb.VettingBatchData,
	config *rentalpb.BulkVettingConfig,
) *rentalpb.VettingBatchResult {
	
	result := &rentalpb.VettingBatchResult{
		OperationId:         bvh.operation.ID,
		BatchNumber:         batchData.BatchNumber,
		Results:             make([]*rentalpb.VettingResult, 0),
		StartedCount:        0,
		FailedToStartCount:  0,
	}
	
	for _, request := range batchData.VettingRequests {
		// TODO: Implement actual vetting workflow creation and start
		// For now, simulate success
		vettingResult := &rentalpb.VettingResult{
			ProspectId:  request.ProspectId,
			WorkflowId:  &commonpb.ID{Value: fmt.Sprintf("workflow-%s", request.ProspectId.Value)},
			Status:      rentalpb.VettingStatus_VETTING_STATUS_IN_PROGRESS,
			Message:     "Vetting workflow started successfully",
			StartedAt:   timestamppb.Now(),
		}
		
		result.Results = append(result.Results, vettingResult)
		result.StartedCount++
	}
	
	// Update operation progress
	bvh.operation.UpdateProgress(
		bvh.operation.ProcessedRecords + len(batchData.VettingRequests),
		bvh.operation.SuccessfulRecords + int(result.StartedCount),
		bvh.operation.FailedRecords + int(result.FailedToStartCount),
		"vetting",
	)
	
	return result
}

// calculateVettingProgress calculates vetting progress
func (bvh *BulkVettingHandler) calculateVettingProgress(batchCount, totalProspects int) *rentalpb.BulkVettingProgress {
	// This is a simplified progress calculation
	// In a real implementation, this would track actual workflow states
	return &rentalpb.BulkVettingProgress{
		OperationId:          bvh.operation.ID,
		TotalProspects:       int32(totalProspects),
		WorkflowsStarted:     int32(bvh.operation.SuccessfulRecords),
		WorkflowsCompleted:   0, // Would be tracked separately
		WorkflowsFailed:      int32(bvh.operation.FailedRecords),
		PendingManualReview:  0, // Would be tracked separately
		ProgressPercentage:   bvh.operation.ProgressPercentage,
		StatusBreakdown:      make(map[string]int32),
		EstimatedCompletion:  timestamppb.New(time.Now().Add(time.Hour)),
	}
}

// ==== Bulk Activation Handler ====

// BulkActivationHandler handles streaming bulk activation operations
type BulkActivationHandler struct {
	server    *RenterManagementServer
	operation *BulkOperation
}

// NewBulkActivationHandler creates a new bulk activation handler
func NewBulkActivationHandler(server *RenterManagementServer, operation *BulkOperation) *BulkActivationHandler {
	return &BulkActivationHandler{
		server:    server,
		operation: operation,
	}
}

// HandleActivationStream handles the streaming activation process
func (bah *BulkActivationHandler) HandleActivationStream(
	stream rentalpb.RenterManagementService_BulkActivateRentersServer,
) error {
	
	ctx := stream.Context()
	
	log.Printf("Starting bulk activation operation: %s", bah.operation.ID)
	
	// Start the operation
	bah.operation.Start()
	
	// Send operation started response
	if err := stream.Send(&rentalpb.BulkActivateRentersResponse{
		ResponseType: &rentalpb.BulkActivateRentersResponse_OperationStarted{
			OperationStarted: &rentalpb.BulkOperationStarted{
				OperationId: bah.operation.ID,
				StartedAt:   timestamppb.New(*bah.operation.StartedAt),
			},
		},
	}); err != nil {
		return fmt.Errorf("failed to send operation started: %w", err)
	}
	
	var activationConfig *rentalpb.BulkActivationConfig
	batchCount := 0
	totalProspects := 0
	
	// Process streaming requests
	for {
		select {
		case <-ctx.Done():
			bah.operation.Cancel("Context cancelled")
			return ctx.Err()
		default:
			// Continue processing
		}
		
		// Check if operation was cancelled
		if bah.operation.IsCancelled() {
			return status.Errorf(codes.Canceled, "operation was cancelled")
		}
		
		req, err := stream.Recv()
		if err == io.EOF {
			// No more data, finalize the activation process
			break
		}
		if err != nil {
			bah.operation.MarkFailed(fmt.Sprintf("Stream receive error: %v", err))
			return fmt.Errorf("failed to receive request: %w", err)
		}
		
		// Handle different request types
		switch requestType := req.RequestType.(type) {
		case *rentalpb.BulkActivateRentersRequest_ActivationConfig:
			// Handle activation configuration
			activationConfig = requestType.ActivationConfig
			
			bah.operation.SetConfiguration("create_user_accounts", fmt.Sprintf("%t", activationConfig.CreateUserAccounts))
			bah.operation.SetConfiguration("send_welcome_emails", fmt.Sprintf("%t", activationConfig.SendWelcomeEmails))
			bah.operation.SetConfiguration("batch_size", fmt.Sprintf("%d", activationConfig.BatchSize))
			
			log.Printf("Received activation config for operation %s", bah.operation.ID)
			
		case *rentalpb.BulkActivateRentersRequest_BatchData:
			// Handle activation batch data
			if activationConfig == nil {
				bah.operation.MarkFailed("Activation configuration not received before data")
				return status.Errorf(codes.FailedPrecondition, "activation configuration required before data")
			}
			
			batchCount++
			batchProspects := len(requestType.BatchData.ActivationRequests)
			totalProspects += batchProspects
			
			// TODO: Implement actual activation logic
			// For now, simulate activation process
			batchResult := bah.simulateActivationBatch(requestType.BatchData, activationConfig)
			
			// Send batch result
			if err := stream.Send(&rentalpb.BulkActivateRentersResponse{
				ResponseType: &rentalpb.BulkActivateRentersResponse_BatchResult{
					BatchResult: batchResult,
				},
			}); err != nil {
				return fmt.Errorf("failed to send batch result: %w", err)
			}
			
			// Send progress update
			progress := bah.calculateActivationProgress(batchCount, totalProspects)
			if err := stream.Send(&rentalpb.BulkActivateRentersResponse{
				ResponseType: &rentalpb.BulkActivateRentersResponse_ProgressUpdate{
					ProgressUpdate: progress,
				},
			}); err != nil {
				return fmt.Errorf("failed to send progress update: %w", err)
			}
			
		case *rentalpb.BulkActivateRentersRequest_CompleteSignal:
			// Handle completion signal
			log.Printf("Received completion signal for activation operation %s", bah.operation.ID)
		}
	}
	
	// Complete the operation
	summary := fmt.Sprintf("Processed %d activation requests across %d batches", totalProspects, batchCount)
	bah.operation.Complete(summary)
	
	// Send completion response
	if err := stream.Send(&rentalpb.BulkActivateRentersResponse{
		ResponseType: &rentalpb.BulkActivateRentersResponse_OperationCompleted{
			OperationCompleted: &rentalpb.BulkOperationCompleted{
				OperationId:   bah.operation.ID,
				FinalStatus:   bah.operation.Status,
				CompletedAt:   timestamppb.New(*bah.operation.CompletedAt),
				TotalDuration: convertDurationToProto(*bah.operation.ActualDuration),
				Summary: &rentalpb.BulkOperationSummary{
					OperationType: rentalpb.BulkOperationType_BULK_OPERATION_TYPE_RENTER_ACTIVATION,
					FinalStatus:   bah.operation.Status,
				},
			},
		},
	}); err != nil {
		return fmt.Errorf("failed to send completion response: %w", err)
	}
	
	return nil
}

// simulateActivationBatch simulates processing an activation batch
func (bah *BulkActivationHandler) simulateActivationBatch(
	batchData *rentalpb.ActivationBatchData,
	config *rentalpb.BulkActivationConfig,
) *rentalpb.ActivationBatchResult {
	
	result := &rentalpb.ActivationBatchResult{
		OperationId:           bah.operation.ID,
		BatchNumber:           batchData.BatchNumber,
		Results:               make([]*rentalpb.ActivationResult, 0),
		SuccessfulActivations: 0,
		FailedActivations:     0,
	}
	
	for _, request := range batchData.ActivationRequests {
		// TODO: Implement actual renter profile creation and activation
		// For now, simulate success
		activationResult := &rentalpb.ActivationResult{
			ProspectId:       request.ProspectId,
			Success:          true,
			RenterProfileId:  &commonpb.ID{Value: fmt.Sprintf("renter-%s", request.ProspectId.Value)},
			Message:          "Renter activated successfully",
			ValidationErrors: []string{},
			ActivatedAt:      timestamppb.Now(),
		}
		
		result.Results = append(result.Results, activationResult)
		if activationResult.Success {
			result.SuccessfulActivations++
		} else {
			result.FailedActivations++
		}
	}
	
	// Update operation progress
	bah.operation.UpdateProgress(
		bah.operation.ProcessedRecords + len(batchData.ActivationRequests),
		bah.operation.SuccessfulRecords + int(result.SuccessfulActivations),
		bah.operation.FailedRecords + int(result.FailedActivations),
		"activation",
	)
	
	return result
}

// calculateActivationProgress calculates activation progress
func (bah *BulkActivationHandler) calculateActivationProgress(batchCount, totalProspects int) *rentalpb.BulkActivationProgress {
	return &rentalpb.BulkActivationProgress{
		OperationId:           bah.operation.ID,
		TotalProspects:        int32(totalProspects),
		ActivationsAttempted:  int32(bah.operation.ProcessedRecords),
		ActivationsCompleted:  int32(bah.operation.SuccessfulRecords),
		ActivationsFailed:     int32(bah.operation.FailedRecords),
		ProgressPercentage:    bah.operation.ProgressPercentage,
		EstimatedCompletion:   timestamppb.New(time.Now().Add(time.Hour)),
		ActivationsPerMinute:  0, // Would be calculated based on actual timing
	}
}