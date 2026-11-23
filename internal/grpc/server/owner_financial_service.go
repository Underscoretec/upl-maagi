package server

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonpb "maagi/internal/grpc/generated/proto/common/v1"
	pb "maagi/internal/grpc/generated/proto/owner/v1"
	ownerServices "maagi/internal/modules/owner/application/services"
	"maagi/internal/shared/domain"
)

// OwnerFinancialServer implements the gRPC OwnerFinancialService
type OwnerFinancialServer struct {
	pb.UnimplementedOwnerFinancialServiceServer
	integrationService *ownerServices.FinancialIntegrationService
}

// NewOwnerFinancialServer creates a new OwnerFinancialServer
func NewOwnerFinancialServer(integrationService *ownerServices.FinancialIntegrationService) *OwnerFinancialServer {
	return &OwnerFinancialServer{
		integrationService: integrationService,
	}
}

// GetOwnerBalance retrieves the current balance for an owner
func (s *OwnerFinancialServer) GetOwnerBalance(ctx context.Context, req *pb.GetOwnerBalanceRequest) (*pb.OwnerBalanceInfo, error) {
	// Validate required fields
	if req.OwnerId == nil || req.OwnerId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "owner_id is required")
	}
	if req.TenantId == nil || req.TenantId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
	}

	// Parse IDs
	ownerID, err := domain.ParseID(req.OwnerId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid owner_id format")
	}
	tenantID, err := domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant_id format")
	}

	// Get balance from service
	balance, err := s.integrationService.GetOwnerBalance(ctx, ownerID, tenantID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to get owner balance: %v", err))
	}

	// Calculate available balance (current balance - pending expenses)
	availableBalance := balance.CurrentBalance - balance.PendingExpenses

	return &pb.OwnerBalanceInfo{
		OwnerId:          &commonpb.ID{Value: ownerID.String()},
		CurrentBalance:   convertFloat64ToMoneyProto(balance.CurrentBalance, balance.Currency),
		PendingIncome:    convertFloat64ToMoneyProto(balance.PendingIncome, balance.Currency),
		PendingExpenses:  convertFloat64ToMoneyProto(balance.PendingExpenses, balance.Currency),
		AvailableBalance: convertFloat64ToMoneyProto(availableBalance, balance.Currency),
		AsOfDate:         timestamppb.Now(),
	}, nil
}

// GetOwnerFinancialSummary retrieves a financial summary for an owner
func (s *OwnerFinancialServer) GetOwnerFinancialSummary(ctx context.Context, req *pb.GetOwnerFinancialSummaryRequest) (*pb.OwnerFinancialSummary, error) {
	// Validate required fields
	if req.OwnerId == nil || req.OwnerId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "owner_id is required")
	}
	if req.TenantId == nil || req.TenantId.Value == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
	}

	// Parse IDs
	ownerID, err := domain.ParseID(req.OwnerId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid owner_id format")
	}
	tenantID, err := domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tenant_id format")
	}

	// Convert dates
	startDate := req.StartDate.AsTime()
	endDate := req.EndDate.AsTime()

	// Get financial summary from service (does not accept property IDs parameter)
	summary, err := s.integrationService.GetOwnerFinancialSummary(ctx, ownerID, tenantID, startDate, endDate)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to get financial summary: %v", err))
	}

	// Calculate net income (rent collected - expenses - commissions)
	netIncome := summary.TotalRentCollected - summary.TotalExpenses - summary.TotalCommissions

	// Note: Domain model doesn't have TotalAdjustments, OccupiedProperties, OccupancyRate, or AverageRent
	// These would need to be calculated or retrieved from other sources if needed

	return &pb.OwnerFinancialSummary{
		OwnerId:            &commonpb.ID{Value: ownerID.String()},
		PeriodStart:        timestamppb.New(startDate),
		PeriodEnd:          timestamppb.New(endDate),
		TotalRentalIncome:  convertFloat64ToMoneyProto(summary.TotalRentCollected, summary.Currency),
		TotalExpenses:      convertFloat64ToMoneyProto(summary.TotalExpenses, summary.Currency),
		TotalCommission:    convertFloat64ToMoneyProto(summary.TotalCommissions, summary.Currency),
		TotalAdjustments:   convertFloat64ToMoneyProto(0, summary.Currency), // Not available in domain model
		NetIncome:          convertFloat64ToMoneyProto(netIncome, summary.Currency),
		TotalPayouts:       convertFloat64ToMoneyProto(summary.TotalPaymentsMade, summary.Currency),
		CurrentBalance:     convertFloat64ToMoneyProto(summary.CurrentBalance, summary.Currency),
		TotalProperties:    int32(summary.PropertiesManaged),
		OccupiedProperties: 0,    // Not available in domain model
		OccupancyRate:      0.0,  // Not available in domain model
		AverageRent:        0.0,  // Not available in domain model
	}, nil
}

// GetOwnerTransactionHistory retrieves transaction history for an owner
func (s *OwnerFinancialServer) GetOwnerTransactionHistory(ctx context.Context, req *pb.GetOwnerTransactionHistoryRequest) (*pb.TransactionListResponse, error) {
	return &pb.TransactionListResponse{
		Transactions: []*pb.TransactionInfo{},
		TotalCount:   0,
	}, status.Error(codes.Unimplemented, "GetOwnerTransactionHistory not yet implemented")
}

// ReconcileOwnerAccount reconciles an owner's account
func (s *OwnerFinancialServer) ReconcileOwnerAccount(ctx context.Context, req *pb.ReconcileOwnerAccountRequest) (*pb.ReconciliationResponse, error) {
	return &pb.ReconciliationResponse{
		Success: false,
		Message: "ReconcileOwnerAccount not yet implemented",
	}, status.Error(codes.Unimplemented, "ReconcileOwnerAccount not yet implemented")
}

// GenerateOwnerFinancialReport generates a financial report for an owner
func (s *OwnerFinancialServer) GenerateOwnerFinancialReport(ctx context.Context, req *pb.GenerateOwnerFinancialReportRequest) (*pb.FinancialReportResponse, error) {
	return &pb.FinancialReportResponse{
		Success: false,
		Message: "GenerateOwnerFinancialReport not yet implemented",
	}, status.Error(codes.Unimplemented, "GenerateOwnerFinancialReport not yet implemented")
}

// GetOwnerPropertyPerformance retrieves performance metrics for an owner's properties
func (s *OwnerFinancialServer) GetOwnerPropertyPerformance(ctx context.Context, req *pb.GetOwnerPropertyPerformanceRequest) (*pb.PropertyPerformanceResponse, error) {
	return &pb.PropertyPerformanceResponse{
		Properties: []*pb.PropertyPerformanceInfo{},
	}, status.Error(codes.Unimplemented, "GetOwnerPropertyPerformance not yet implemented")
}

// UpdateOwnerBankAccount updates or adds bank account information
func (s *OwnerFinancialServer) UpdateOwnerBankAccount(ctx context.Context, req *pb.UpdateOwnerBankAccountRequest) (*pb.BankAccountResponse, error) {
	return &pb.BankAccountResponse{
		Success: false,
		Message: "UpdateOwnerBankAccount not yet implemented",
	}, status.Error(codes.Unimplemented, "UpdateOwnerBankAccount not yet implemented")
}

// GetOwnerTaxSummary retrieves tax summary for an owner
func (s *OwnerFinancialServer) GetOwnerTaxSummary(ctx context.Context, req *pb.GetOwnerTaxSummaryRequest) (*pb.TaxSummaryInfo, error) {
	return &pb.TaxSummaryInfo{
		OwnerId: &commonpb.ID{Value: req.OwnerId.Value},
		TaxYear: req.TaxYear,
	}, status.Error(codes.Unimplemented, "GetOwnerTaxSummary not yet implemented")
}
