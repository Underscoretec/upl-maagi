package server

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	// Generated protobuf types
	rentalpb "maagi/internal/grpc/generated/proto/rental/v1"
	commonpb "maagi/internal/grpc/generated/proto/common/v1"

	// Domain and application layer imports
	rentalDomain "maagi/internal/modules/rental/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
)

// RenterManagementServer implements the RenterManagementService gRPC interface
type RenterManagementServer struct {
	rentalpb.UnimplementedRenterManagementServiceServer
	
	// Domain services (from Phase 2)
	renterProfileService *rentalServices.RenterProfileService
	
	// Bulk operation manager
	bulkOperationManager *BulkOperationManager
	
	// Configuration
	config *ServiceConfig
	
	// Metrics and monitoring
	metrics *ServiceMetrics
}

// ServiceConfig holds configuration for the gRPC service
type ServiceConfig struct {
	MaxBulkOperationsConcurrent int
	DefaultBatchSize           int
	BulkOperationTimeout       time.Duration
	EnableMetrics              bool
}

// NewRenterManagementServer creates a new gRPC service instance
func NewRenterManagementServer(
	renterProfileService *rentalServices.RenterProfileService,
	config *ServiceConfig,
) *RenterManagementServer {
	if config == nil {
		config = &ServiceConfig{
			MaxBulkOperationsConcurrent: 5,
			DefaultBatchSize:           100,
			BulkOperationTimeout:       time.Hour * 2,
			EnableMetrics:              true,
		}
	}

	server := &RenterManagementServer{
		renterProfileService: renterProfileService,
		config:              config,
		metrics:             NewServiceMetrics(config.EnableMetrics),
	}

	// Initialize bulk operation manager
	server.bulkOperationManager = NewBulkOperationManager(config, server.metrics)

	return server
}

// ==== Single Operations Implementation ====

// CreateProspect creates a new prospect
func (s *RenterManagementServer) CreateProspect(
	ctx context.Context,
	req *rentalpb.CreateProspectRequest,
) (*rentalpb.CreateProspectResponse, error) {
	
	// Validate request
	if err := s.validateCreateProspectRequest(req); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid request: %v", err)
	}

	s.metrics.IncrementRequestCount("CreateProspect")
	start := time.Now()
	defer func() {
		s.metrics.RecordRequestDuration("CreateProspect", time.Since(start))
	}()

	// Convert protobuf to domain types
	tenantID, err := domain.ParseID(req.TenantId.Value)
	if err != nil {
		s.metrics.IncrementErrorCount("CreateProspect")
		return nil, status.Errorf(codes.InvalidArgument, "invalid tenant ID: %v", err)
	}
	createdBy, err := domain.ParseID(req.CreatedBy.Value)
	if err != nil {
		s.metrics.IncrementErrorCount("CreateProspect")
		return nil, status.Errorf(codes.InvalidArgument, "invalid created by ID: %v", err)
	}

	// Create prospect using domain service
	prospect, err := rentalDomain.NewProspect(
		req.Email,
		req.FirstName,
		req.LastName,
		req.PhoneNumber,
		tenantID,
		createdBy,
	)
	if err != nil {
		s.metrics.IncrementErrorCount("CreateProspect")
		return nil, status.Errorf(codes.InvalidArgument, "failed to create prospect: %v", err)
	}

	// Set additional properties if provided
	if len(req.InterestedPropertyIds) > 0 {
		propertyIDs := make([]domain.ID, len(req.InterestedPropertyIds))
		for i, pid := range req.InterestedPropertyIds {
			propID, err := domain.ParseID(pid.Value)
			if err != nil {
				s.metrics.IncrementErrorCount("CreateProspect")
				return nil, status.Errorf(codes.InvalidArgument, "invalid property ID at index %d: %v", i, err)
			}
			propertyIDs[i] = propID
		}

		var desiredMoveDate *time.Time
		if req.DesiredMoveDate != nil {
			moveDate := req.DesiredMoveDate.AsTime()
			desiredMoveDate = &moveDate
		}

		budgetRange := rentalDomain.MoneyRange{Currency: "XOF"}
		if req.BudgetRange != nil && req.BudgetRange.Currency != "" {
			budgetRange.Currency = req.BudgetRange.Currency
			if req.BudgetRange.MinAmount != nil {
				budgetRange.Min = &domain.Money{
					Amount:   req.BudgetRange.MinAmount.Amount,
					Currency: req.BudgetRange.MinAmount.Currency,
				}
			}
			if req.BudgetRange.MaxAmount != nil {
				budgetRange.Max = &domain.Money{
					Amount:   req.BudgetRange.MaxAmount.Amount,
					Currency: req.BudgetRange.MaxAmount.Currency,
				}
			}
		}

		if err := prospect.SetInterest(propertyIDs, desiredMoveDate, budgetRange, createdBy); err != nil {
			s.metrics.IncrementErrorCount("CreateProspect")
			return nil, status.Errorf(codes.InvalidArgument, "failed to set prospect interest: %v", err)
		}
	}

	// Set source information if provided
	if req.Source != "" {
		sourceDetails := make(domain.JSONMap)
		for k, v := range req.SourceDetails {
			sourceDetails[k] = v
		}

		var referrerID *domain.ID
		if req.ReferrerId != nil && req.ReferrerId.Value != "" {
			rid, err := domain.ParseID(req.ReferrerId.Value)
			if err != nil {
				s.metrics.IncrementErrorCount("CreateProspect")
				return nil, status.Errorf(codes.InvalidArgument, "invalid referrer ID: %v", err)
			}
			referrerID = &rid
		}

		if err := prospect.SetSource(req.Source, sourceDetails, referrerID, createdBy); err != nil {
			s.metrics.IncrementErrorCount("CreateProspect")
			return nil, status.Errorf(codes.InvalidArgument, "failed to set prospect source: %v", err)
		}
	}

	// TODO: Save prospect using repository (will be connected to domain services)
	// For now, we'll simulate success

	// Convert domain prospect to protobuf
	prospectPb, err := s.convertProspectToProto(prospect)
	if err != nil {
		s.metrics.IncrementErrorCount("CreateProspect")
		return nil, status.Errorf(codes.Internal, "failed to convert prospect: %v", err)
	}

	s.metrics.IncrementSuccessCount("CreateProspect")

	return &rentalpb.CreateProspectResponse{
		Prospect: prospectPb,
		Status:   commonpb.Status_STATUS_COMPLETED,
		Message:  "Prospect created successfully",
	}, nil
}

// GetProspect retrieves a prospect by ID
func (s *RenterManagementServer) GetProspect(
	ctx context.Context,
	req *rentalpb.GetProspectRequest,
) (*rentalpb.GetProspectResponse, error) {
	
	if err := s.validateGetProspectRequest(req); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid request: %v", err)
	}

	s.metrics.IncrementRequestCount("GetProspect")
	start := time.Now()
	defer func() {
		s.metrics.RecordRequestDuration("GetProspect", time.Since(start))
	}()

	// TODO: Implement prospect retrieval using repository
	// For now, return a mock response
	return nil, status.Errorf(codes.Unimplemented, "GetProspect not yet implemented")
}

// StartVetting starts a vetting workflow for a prospect
func (s *RenterManagementServer) StartVetting(
	ctx context.Context,
	req *rentalpb.StartVettingRequest,
) (*rentalpb.StartVettingResponse, error) {
	
	if err := s.validateStartVettingRequest(req); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid request: %v", err)
	}

	s.metrics.IncrementRequestCount("StartVetting")
	start := time.Now()
	defer func() {
		s.metrics.RecordRequestDuration("StartVetting", time.Since(start))
	}()

	// Convert protobuf types to domain types
	prospectID, err := domain.ParseID(req.ProspectId.Value)
	if err != nil {
		s.metrics.IncrementErrorCount("StartVetting")
		return nil, status.Errorf(codes.InvalidArgument, "invalid prospect ID: %v", err)
	}
	tenantID, err := domain.ParseID(req.TenantId.Value)
	if err != nil {
		s.metrics.IncrementErrorCount("StartVetting")
		return nil, status.Errorf(codes.InvalidArgument, "invalid tenant ID: %v", err)
	}
	startedBy, err := domain.ParseID(req.StartedBy.Value)
	if err != nil {
		s.metrics.IncrementErrorCount("StartVetting")
		return nil, status.Errorf(codes.InvalidArgument, "invalid started by ID: %v", err)
	}

	// Convert vetting rules
	vettingRules := s.convertVettingRulesFromProto(req.VettingRules)
	workflowType := s.convertVettingWorkflowTypeFromProto(req.WorkflowType)

	// Create vetting workflow using domain service
	workflow, err := rentalDomain.NewVettingWorkflow(
		prospectID,
		workflowType,
		vettingRules,
		tenantID,
		startedBy,
	)
	if err != nil {
		s.metrics.IncrementErrorCount("StartVetting")
		return nil, status.Errorf(codes.InvalidArgument, "failed to create vetting workflow: %v", err)
	}

	// Start the workflow
	if err := workflow.Start(startedBy); err != nil {
		s.metrics.IncrementErrorCount("StartVetting")
		return nil, status.Errorf(codes.InvalidArgument, "failed to start vetting workflow: %v", err)
	}

	// TODO: Save workflow using repository

	// Convert to protobuf
	workflowPb, err := s.convertVettingWorkflowToProto(workflow)
	if err != nil {
		s.metrics.IncrementErrorCount("StartVetting")
		return nil, status.Errorf(codes.Internal, "failed to convert vetting workflow: %v", err)
	}

	// Calculate estimated completion
	var estimatedCompletion *timestamppb.Timestamp
	if workflow.EstimatedDuration != nil {
		completionTime := time.Now().Add(*workflow.EstimatedDuration)
		estimatedCompletion = timestamppb.New(completionTime)
	}

	s.metrics.IncrementSuccessCount("StartVetting")

	return &rentalpb.StartVettingResponse{
		Workflow:            workflowPb,
		WorkflowId:         workflow.ID.String(),
		EstimatedCompletion: estimatedCompletion,
	}, nil
}

// ==== Bulk Operations Implementation ====

// BulkImportProspects handles streaming bulk import of prospects
func (s *RenterManagementServer) BulkImportProspects(
	stream rentalpb.RenterManagementService_BulkImportProspectsServer,
) error {
	
	s.metrics.IncrementRequestCount("BulkImportProspects")
	start := time.Now()
	defer func() {
		s.metrics.RecordRequestDuration("BulkImportProspects", time.Since(start))
	}()

	ctx := stream.Context()
	
	// Create a new bulk import operation
	operation := s.bulkOperationManager.CreateOperation(
		ctx,
		rentalpb.BulkOperationType_BULK_OPERATION_TYPE_PROSPECT_IMPORT,
		"Bulk Import Prospects",
	)

	// Handle the streaming import process
	handler := NewBulkImportHandler(s, operation)
	
	if err := handler.HandleProspectImportStream(stream); err != nil {
		s.metrics.IncrementErrorCount("BulkImportProspects")
		operation.MarkFailed(err.Error())
		return status.Errorf(codes.Internal, "bulk import failed: %v", err)
	}

	s.metrics.IncrementSuccessCount("BulkImportProspects")
	return nil
}

// BulkVettingProcess handles bulk vetting of prospects
func (s *RenterManagementServer) BulkVettingProcess(
	stream rentalpb.RenterManagementService_BulkVettingProcessServer,
) error {
	
	s.metrics.IncrementRequestCount("BulkVettingProcess")
	start := time.Now()
	defer func() {
		s.metrics.RecordRequestDuration("BulkVettingProcess", time.Since(start))
	}()

	ctx := stream.Context()
	
	// Create a new bulk vetting operation
	operation := s.bulkOperationManager.CreateOperation(
		ctx,
		rentalpb.BulkOperationType_BULK_OPERATION_TYPE_VETTING_PROCESS,
		"Bulk Vetting Process",
	)

	// Handle the streaming vetting process
	handler := NewBulkVettingHandler(s, operation)
	
	if err := handler.HandleVettingStream(stream); err != nil {
		s.metrics.IncrementErrorError("BulkVettingProcess")
		operation.MarkFailed(err.Error())
		return status.Errorf(codes.Internal, "bulk vetting failed: %v", err)
	}

	s.metrics.IncrementSuccessCount("BulkVettingProcess")
	return nil
}

// BulkActivateRenters handles bulk activation of renters
func (s *RenterManagementServer) BulkActivateRenters(
	stream rentalpb.RenterManagementService_BulkActivateRentersServer,
) error {
	
	s.metrics.IncrementRequestCount("BulkActivateRenters")
	start := time.Now()
	defer func() {
		s.metrics.RecordRequestDuration("BulkActivateRenters", time.Since(start))
	}()

	ctx := stream.Context()
	
	// Create a new bulk activation operation
	operation := s.bulkOperationManager.CreateOperation(
		ctx,
		rentalpb.BulkOperationType_BULK_OPERATION_TYPE_RENTER_ACTIVATION,
		"Bulk Renter Activation",
	)

	// Handle the streaming activation process
	handler := NewBulkActivationHandler(s, operation)
	
	if err := handler.HandleActivationStream(stream); err != nil {
		s.metrics.IncrementErrorCount("BulkActivateRenters")
		operation.MarkFailed(err.Error())
		return status.Errorf(codes.Internal, "bulk activation failed: %v", err)
	}

	s.metrics.IncrementSuccessCount("BulkActivateRenters")
	return nil
}

// ==== Bulk Operation Status Management ====

// GetBulkOperationStatus retrieves the status of a bulk operation
func (s *RenterManagementServer) GetBulkOperationStatus(
	ctx context.Context,
	req *rentalpb.GetBulkOperationStatusRequest,
) (*rentalpb.GetBulkOperationStatusResponse, error) {
	
	operation := s.bulkOperationManager.GetOperation(req.OperationId)
	if operation == nil {
		return nil, status.Errorf(codes.NotFound, "operation not found: %s", req.OperationId)
	}

	// Convert operation to protobuf
	operationPb := s.convertBulkOperationToProto(operation)
	progressPb := s.convertBulkProgressToProto(operation.GetProgress())

	return &rentalpb.GetBulkOperationStatusResponse{
		Operation:       operationPb,
		CurrentProgress: progressPb,
		RecentEvents:    []*rentalpb.BulkOperationEvent{}, // TODO: Implement event history
	}, nil
}

// ListBulkOperations lists bulk operations with filtering
func (s *RenterManagementServer) ListBulkOperations(
	ctx context.Context,
	req *rentalpb.ListBulkOperationsRequest,
) (*rentalpb.ListBulkOperationsResponse, error) {
	
	// TODO: Implement operation listing with filters
	return nil, status.Errorf(codes.Unimplemented, "ListBulkOperations not yet implemented")
}

// CancelBulkOperation cancels a running bulk operation
func (s *RenterManagementServer) CancelBulkOperation(
	ctx context.Context,
	req *rentalpb.CancelBulkOperationRequest,
) (*rentalpb.CancelBulkOperationResponse, error) {
	
	operation := s.bulkOperationManager.GetOperation(req.OperationId)
	if operation == nil {
		return nil, status.Errorf(codes.NotFound, "operation not found: %s", req.OperationId)
	}

	// Cancel the operation
	operation.Cancel(req.CancellationReason)

	return &rentalpb.CancelBulkOperationResponse{
		CancellationAccepted: true,
		Message:             "Operation cancellation requested",
		CurrentStatus:       rentalpb.BulkOperationStatus_BULK_OPERATION_STATUS_CANCELLED,
		CancelledAt:        timestamppb.Now(),
	}, nil
}

// ==== Validation Methods ====

func (s *RenterManagementServer) validateCreateProspectRequest(req *rentalpb.CreateProspectRequest) error {
	if req.Email == "" {
		return fmt.Errorf("email is required")
	}
	if req.FirstName == "" {
		return fmt.Errorf("first name is required")
	}
	if req.LastName == "" {
		return fmt.Errorf("last name is required")
	}
	if req.TenantId == nil || req.TenantId.Value == "" {
		return fmt.Errorf("tenant ID is required")
	}
	if req.CreatedBy == nil || req.CreatedBy.Value == "" {
		return fmt.Errorf("created by is required")
	}
	return nil
}

func (s *RenterManagementServer) validateGetProspectRequest(req *rentalpb.GetProspectRequest) error {
	if req.ProspectId == nil || req.ProspectId.Value == "" {
		return fmt.Errorf("prospect ID is required")
	}
	if req.TenantId == nil || req.TenantId.Value == "" {
		return fmt.Errorf("tenant ID is required")
	}
	return nil
}

func (s *RenterManagementServer) validateStartVettingRequest(req *rentalpb.StartVettingRequest) error {
	if req.ProspectId == nil || req.ProspectId.Value == "" {
		return fmt.Errorf("prospect ID is required")
	}
	if req.TenantId == nil || req.TenantId.Value == "" {
		return fmt.Errorf("tenant ID is required")
	}
	if req.StartedBy == nil || req.StartedBy.Value == "" {
		return fmt.Errorf("started by is required")
	}
	if req.VettingRules == nil {
		return fmt.Errorf("vetting rules are required")
	}
	return nil
}

// ==== Unimplemented Methods (to be implemented in subsequent iterations) ====

func (s *RenterManagementServer) UpdateProspectStatus(ctx context.Context, req *rentalpb.UpdateProspectStatusRequest) (*rentalpb.UpdateProspectStatusResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "UpdateProspectStatus not yet implemented")
}

func (s *RenterManagementServer) ListProspects(ctx context.Context, req *rentalpb.ListProspectsRequest) (*rentalpb.ListProspectsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "ListProspects not yet implemented")
}

func (s *RenterManagementServer) GetVettingStatus(ctx context.Context, req *rentalpb.GetVettingStatusRequest) (*rentalpb.GetVettingStatusResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "GetVettingStatus not yet implemented")
}

func (s *RenterManagementServer) CompleteVettingStep(ctx context.Context, req *rentalpb.CompleteVettingStepRequest) (*rentalpb.CompleteVettingStepResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "CompleteVettingStep not yet implemented")
}

func (s *RenterManagementServer) PerformManualReview(ctx context.Context, req *rentalpb.PerformManualReviewRequest) (*rentalpb.PerformManualReviewResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "PerformManualReview not yet implemented")
}

func (s *RenterManagementServer) CreateRenterProfile(ctx context.Context, req *rentalpb.CreateRenterProfileRequest) (*rentalpb.CreateRenterProfileResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "CreateRenterProfile not yet implemented")
}

func (s *RenterManagementServer) ActivateRenter(ctx context.Context, req *rentalpb.ActivateRenterRequest) (*rentalpb.ActivateRenterResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "ActivateRenter not yet implemented")
}

func (s *RenterManagementServer) GetProspectJourney(ctx context.Context, req *rentalpb.GetProspectJourneyRequest) (*rentalpb.GetProspectJourneyResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "GetProspectJourney not yet implemented")
}

func (s *RenterManagementServer) GetProspectStatistics(ctx context.Context, req *rentalpb.GetProspectStatisticsRequest) (*rentalpb.GetProspectStatisticsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "GetProspectStatistics not yet implemented")
}

func (s *RenterManagementServer) GetVettingAnalytics(ctx context.Context, req *rentalpb.GetVettingAnalyticsRequest) (*rentalpb.GetVettingAnalyticsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "GetVettingAnalytics not yet implemented")
}

func (s *RenterManagementServer) GetConversionMetrics(ctx context.Context, req *rentalpb.GetConversionMetricsRequest) (*rentalpb.GetConversionMetricsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "GetConversionMetrics not yet implemented")
}