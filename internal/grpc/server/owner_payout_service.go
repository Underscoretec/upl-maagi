package server

import (
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "maagi/internal/grpc/generated/proto/owner/v1"
	ownerServices "maagi/internal/modules/owner/application/services"
	"maagi/internal/shared/domain"
)

// OwnerPayoutServer implements the gRPC OwnerPayoutService
type OwnerPayoutServer struct {
	pb.UnimplementedOwnerPayoutServiceServer
	payoutService *ownerServices.OwnerPayoutService
}

// NewOwnerPayoutServer creates a new OwnerPayoutServer
func NewOwnerPayoutServer(payoutService *ownerServices.OwnerPayoutService) *OwnerPayoutServer {
	return &OwnerPayoutServer{
		payoutService: payoutService,
	}
}

// InitiateOwnerPayout initiates a payout to an owner
func (s *OwnerPayoutServer) InitiateOwnerPayout(ctx context.Context, req *pb.InitiateOwnerPayoutRequest) (*pb.PayoutResponse, error) {
	// Validate required fields
	if req.OwnerId == nil || req.OwnerId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "owner_id is required")
	}
	if req.StatementId == nil || req.StatementId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "statement_id is required")
	}
	if req.TenantId == nil || req.TenantId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
	}
	if req.UserId == nil || req.UserId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if req.Amount == nil {
		return nil, status.Error(codes.InvalidArgument, "amount is required")
	}

	// Parse IDs
	_, err := domain.ParseID(req.OwnerId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid owner_id format")
	}
	_, err = domain.ParseID(req.StatementId.Value)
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

	return &pb.PayoutResponse{}, status.Error(codes.Unimplemented, "InitiateOwnerPayout not yet implemented")
}

// GetOwnerPayoutSchedule retrieves the payment schedule for an owner
func (s *OwnerPayoutServer) GetOwnerPayoutSchedule(ctx context.Context, req *pb.GetOwnerPayoutScheduleRequest) (*pb.PayoutScheduleInfo, error) {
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

	return &pb.PayoutScheduleInfo{}, status.Error(codes.Unimplemented, "GetOwnerPayoutSchedule not yet implemented")
}

// UpdateOwnerPayoutSchedule updates the payment schedule for an owner
func (s *OwnerPayoutServer) UpdateOwnerPayoutSchedule(ctx context.Context, req *pb.UpdateOwnerPayoutScheduleRequest) (*pb.UpdatePayoutScheduleResponse, error) {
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

	return &pb.UpdatePayoutScheduleResponse{}, status.Error(codes.Unimplemented, "UpdateOwnerPayoutSchedule not yet implemented")
}

// ProcessPaymentWave processes a batch of owner payouts
func (s *OwnerPayoutServer) ProcessPaymentWave(ctx context.Context, req *pb.ProcessPaymentWaveRequest) (*pb.PaymentWaveResponse, error) {
	// Validate required fields
	if req.TenantId == nil || req.TenantId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
	}
	if req.UserId == nil || req.UserId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	// Parse IDs
	_, err := domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant_id format")
	}
	_, err = domain.ParseID(req.UserId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id format")
	}

	// Parse owner IDs if provided
	if len(req.OwnerIds) > 0 {
		for i, idProto := range req.OwnerIds {
			_, err := domain.ParseID(idProto.Value)
			if err != nil {
				return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("invalid owner_id at index %d: %v", i, err))
			}
		}
	}

	return &pb.PaymentWaveResponse{}, status.Error(codes.Unimplemented, "ProcessPaymentWave not yet implemented")
}

// GetPaymentWaveSchedule retrieves the payment wave schedule
func (s *OwnerPayoutServer) GetPaymentWaveSchedule(ctx context.Context, req *pb.GetPaymentWaveScheduleRequest) (*pb.PaymentWaveScheduleInfo, error) {
	return &pb.PaymentWaveScheduleInfo{
		Waves:      []*pb.PaymentWaveInfo{},
		TotalCount: 0,
	}, status.Error(codes.Unimplemented, "GetPaymentWaveSchedule not yet implemented")
}

// CreateTransferOrders creates bank transfer orders for owner payouts
func (s *OwnerPayoutServer) CreateTransferOrders(ctx context.Context, req *pb.CreateTransferOrdersRequest) (*pb.TransferOrdersResponse, error) {
	return &pb.TransferOrdersResponse{
		Success: false,
		Message: "CreateTransferOrders not yet implemented",
	}, status.Error(codes.Unimplemented, "CreateTransferOrders not yet implemented")
}

// CompleteOwnerPayout marks a payout as completed
func (s *OwnerPayoutServer) CompleteOwnerPayout(ctx context.Context, req *pb.CompleteOwnerPayoutRequest) (*pb.PayoutResponse, error) {
	// Validate required fields
	if req.PayoutId == nil || req.PayoutId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "payout_id is required")
	}
	if req.TenantId == nil || req.TenantId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
	}
	if req.UserId == nil || req.UserId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	// Parse IDs
	_, err := domain.ParseID(req.PayoutId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid payout_id format")
	}
	_, err = domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant_id format")
	}
	_, err = domain.ParseID(req.UserId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id format")
	}

	return &pb.PayoutResponse{}, status.Error(codes.Unimplemented, "CompleteOwnerPayout not yet implemented")
}

// GetOwnerPayoutHistory retrieves payout history for an owner
func (s *OwnerPayoutServer) GetOwnerPayoutHistory(ctx context.Context, req *pb.GetOwnerPayoutHistoryRequest) (*pb.PayoutListResponse, error) {
	return &pb.PayoutListResponse{
		Payouts:    []*pb.PayoutInfo{},
		TotalCount: 0,
	}, status.Error(codes.Unimplemented, "GetOwnerPayoutHistory not yet implemented")
}
