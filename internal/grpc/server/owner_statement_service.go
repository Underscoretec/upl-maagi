package server

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "maagi/internal/grpc/generated/proto/owner/v1"
	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// OwnerStatementServer implements the gRPC OwnerStatementService
type OwnerStatementServer struct {
	pb.UnimplementedOwnerStatementServiceServer
	statementService *ownerServices.OwnerStatementService
}

// NewOwnerStatementServer creates a new OwnerStatementServer
func NewOwnerStatementServer(statementService *ownerServices.OwnerStatementService) *OwnerStatementServer {
	return &OwnerStatementServer{
		statementService: statementService,
	}
}

// GenerateStatement generates a new statement for an owner
func (s *OwnerStatementServer) GenerateStatement(ctx context.Context, req *pb.GenerateStatementRequest) (*pb.StatementResponse, error) {
	// Validate required fields
	if req.OwnerId == nil || req.OwnerId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "owner_id is required")
	}
	if req.TenantId == nil || req.TenantId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
	}
	if req.UserId == nil || req.UserId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	// Parse IDs
	_, err := domain.ParseID(req.OwnerId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid owner_id format")
	}
	_, err = domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant_id format")
	}
	_, err = domain.ParseID(req.UserId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id format")
	}

	return &pb.StatementResponse{}, status.Error(codes.Unimplemented, "GenerateStatement not yet implemented")
}

// GetStatement retrieves a specific statement
func (s *OwnerStatementServer) GetStatement(ctx context.Context, req *pb.GetStatementRequest) (*pb.StatementInfo, error) {
	// Validate required fields
	if req.StatementId == nil || req.StatementId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "statement_id is required")
	}
	if req.TenantId == nil || req.TenantId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
	}

	// Parse IDs
	_, err := domain.ParseID(req.StatementId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid statement_id format")
	}
	_, err = domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant_id format")
	}

	return &pb.StatementInfo{}, status.Error(codes.Unimplemented, "GetStatement not yet implemented")
}

// ListStatements retrieves all statements for an owner
func (s *OwnerStatementServer) ListStatements(ctx context.Context, req *pb.ListStatementsRequest) (*pb.StatementListResponse, error) {
	// Validate required fields
	if req.OwnerId == nil || req.OwnerId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "owner_id is required")
	}
	if req.TenantId == nil || req.TenantId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
	}

	// Parse IDs
	_, err := domain.ParseID(req.OwnerId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid owner_id format")
	}
	_, err = domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant_id format")
	}

	return &pb.StatementListResponse{}, status.Error(codes.Unimplemented, "ListStatements not yet implemented")
}

// SendStatement sends a statement to the owner
func (s *OwnerStatementServer) SendStatement(ctx context.Context, req *pb.SendStatementRequest) (*pb.SendStatementResponse, error) {
	// Validate required fields
	if req.StatementId == nil || req.StatementId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "statement_id is required")
	}
	if req.TenantId == nil || req.TenantId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
	}
	if req.UserId == nil || req.UserId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if req.RecipientEmail == "" {
		return nil, status.Error(codes.InvalidArgument, "recipient_email is required")
	}

	// Parse IDs
	_, err := domain.ParseID(req.StatementId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid statement_id format")
	}
	_, err = domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant_id format")
	}
	_, err = domain.ParseID(req.UserId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id format")
	}

	return &pb.SendStatementResponse{}, status.Error(codes.Unimplemented, "SendStatement not yet implemented")
}

// ApproveStatement approves a statement
func (s *OwnerStatementServer) ApproveStatement(ctx context.Context, req *pb.ApproveStatementRequest) (*pb.ApproveStatementResponse, error) {
	// Validate required fields
	if req.StatementId == nil || req.StatementId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "statement_id is required")
	}
	if req.TenantId == nil || req.TenantId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
	}
	if req.ApprovedBy == nil || req.ApprovedBy.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "approved_by is required")
	}

	// Parse IDs
	_, err := domain.ParseID(req.StatementId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid statement_id format")
	}
	_, err = domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant_id format")
	}
	_, err = domain.ParseID(req.ApprovedBy.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid approved_by format")
	}

	return &pb.ApproveStatementResponse{}, status.Error(codes.Unimplemented, "ApproveStatement not yet implemented")
}

// GetPendingStatements retrieves all pending statements
func (s *OwnerStatementServer) GetPendingStatements(ctx context.Context, req *pb.GetPendingStatementsRequest) (*pb.StatementListResponse, error) {
	// Validate required fields
	if req.TenantId == nil || req.TenantId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
	}

	// Parse tenant ID
	_, err := domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant_id format")
	}

	return &pb.StatementListResponse{}, status.Error(codes.Unimplemented, "GetPendingStatements not yet implemented")
}

// RecordRentalIncome adds rental income to a statement
func (s *OwnerStatementServer) RecordRentalIncome(ctx context.Context, req *pb.RecordRentalIncomeRequest) (*pb.RentalIncomeResponse, error) {
	return &pb.RentalIncomeResponse{
		Success: false,
		Message: "RecordRentalIncome not yet implemented",
	}, status.Error(codes.Unimplemented, "RecordRentalIncome not yet implemented")
}

// RecordExpense adds an expense to a statement
func (s *OwnerStatementServer) RecordExpense(ctx context.Context, req *pb.RecordExpenseRequest) (*pb.ExpenseResponse, error) {
	return &pb.ExpenseResponse{
		Success: false,
		Message: "RecordExpense not yet implemented",
	}, status.Error(codes.Unimplemented, "RecordExpense not yet implemented")
}

// ApproveExpense approves an expense
func (s *OwnerStatementServer) ApproveExpense(ctx context.Context, req *pb.ApproveExpenseRequest) (*pb.ApproveExpenseResponse, error) {
	return &pb.ApproveExpenseResponse{
		Success: false,
		Message: "ApproveExpense not yet implemented",
	}, status.Error(codes.Unimplemented, "ApproveExpense not yet implemented")
}

// RecordAdjustment adds an adjustment to a statement
func (s *OwnerStatementServer) RecordAdjustment(ctx context.Context, req *pb.RecordAdjustmentRequest) (*pb.AdjustmentResponse, error) {
	return &pb.AdjustmentResponse{
		Success: false,
		Message: "RecordAdjustment not yet implemented",
	}, status.Error(codes.Unimplemented, "RecordAdjustment not yet implemented")
}

// ApproveAdjustment approves an adjustment
func (s *OwnerStatementServer) ApproveAdjustment(ctx context.Context, req *pb.ApproveAdjustmentRequest) (*pb.ApproveAdjustmentResponse, error) {
	return &pb.ApproveAdjustmentResponse{
		Success: false,
		Message: "ApproveAdjustment not yet implemented",
	}, status.Error(codes.Unimplemented, "ApproveAdjustment not yet implemented")
}

// Helper functions for type conversion
// NOTE: convertStatementToProto is currently stubbed out since OwnerStatement domain model
// fields don't match the expected structure. This will be implemented once the domain model is finalized.
func convertStatementToProto(stmt *ownerDomain.OwnerStatement) *pb.StatementInfo {
	// Stub - to be implemented when domain model is finalized
	return &pb.StatementInfo{}
}
