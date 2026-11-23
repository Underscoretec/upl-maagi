package server

import (
	"context"
	"fmt"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	"maagi/internal/shared/domain"
	
	pb "maagi/internal/grpc/generated/proto/financial/v1"
	commonpb "maagi/internal/grpc/generated/proto/common/v1"
	
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// FinancialPaymentServer implements the gRPC PaymentService
type FinancialPaymentServer struct {
	pb.UnimplementedPaymentServiceServer
	paymentService *financialServices.PaymentService
	logger         domain.Logger
}

// NewFinancialPaymentServer creates a new gRPC payment server
func NewFinancialPaymentServer(paymentService *financialServices.PaymentService, logger domain.Logger) *FinancialPaymentServer {
	return &FinancialPaymentServer{
		paymentService: paymentService,
		logger:         logger,
	}
}

// InitiateRentPayment implements the gRPC method
func (s *FinancialPaymentServer) InitiateRentPayment(ctx context.Context, req *pb.InitiateRentPaymentRequest) (*pb.PaymentResponse, error) {
	s.logger.Info("Received InitiateRentPayment gRPC request", 
		domain.Field{Key: "lease_id", Value: req.LeaseId.Value},
		domain.Field{Key: "amount", Value: req.PaymentAmount.Amount},
	)

	// Convert protobuf request to internal service request
	financialRequest := financialServices.InitiatePaymentRequest{
		Amount:        convertPbMoneyToMoney(req.PaymentAmount),
		Description:   req.Description,
		PaymentMethod: financialDomain.PaymentMethod(convertPbPaymentMethodToString(req.PaymentMethod)),
		Provider:      convertPbProviderToString(req.Provider),
		PaymentType:   convertPbPaymentTypeToFinancialType(req.PaymentType),
		Payer: financialDomain.PayerInfo{
			Name:        req.PayerInfo.Name,
			Email:       req.PayerInfo.Email,
			Phone:       req.PayerInfo.Phone,
			Address:     convertPbAddressToString(req.PayerInfo.Address),
			CountryCode: req.PayerInfo.CountryCode,
		},
		ReturnURL: req.ReturnUrl,
		Metadata: map[string]interface{}{
			"lease_id":     req.LeaseId.Value,
			"payment_type": req.PaymentType.String(),
			"due_date":     req.DueDate.AsTime().Format("2006-01-02T15:04:05Z07:00"),
		},
	}

	// Convert protobuf IDs to domain IDs
	tenantID, err := domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid tenant_id: %v", err)
	}

	userID, err := domain.ParseID(req.UserId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user_id: %v", err)
	}

	// Call the internal service
	response, err := s.paymentService.InitiatePayment(ctx, financialRequest, tenantID, userID)
	if err != nil {
		s.logger.Error("Failed to initiate rent payment",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, status.Errorf(codes.Internal, "failed to initiate payment: %v", err)
	}

	// Convert response to protobuf
	return &pb.PaymentResponse{
		PaymentId:   &commonpb.ID{Value: response.Payment.ID.String()},
		Reference:   response.Payment.PaymentReference,
		Status:      convertPaymentStatusToPb(string(response.Payment.Status)),
		Amount:      convertMoneyToPbMoney(response.Payment.Amount),
		RedirectUrl: response.RedirectURL,
		QrCode:      response.QRCode,
		Instructions: response.Instructions,
	}, nil
}

// ProcessSecurityDepositPayment implements the gRPC method
func (s *FinancialPaymentServer) ProcessSecurityDepositPayment(ctx context.Context, req *pb.ProcessSecurityDepositRequest) (*pb.PaymentResponse, error) {
	s.logger.Info("Received ProcessSecurityDepositPayment gRPC request", 
		domain.Field{Key: "lease_id", Value: req.LeaseId.Value},
		domain.Field{Key: "amount", Value: req.Amount.Amount},
	)

	// Convert protobuf request to internal service request
	financialRequest := financialServices.InitiatePaymentRequest{
		Amount:        convertPbMoneyToMoney(req.Amount),
		Description:   req.Description,
		PaymentMethod: financialDomain.PaymentMethod(convertPbPaymentMethodToString(req.PaymentMethod)),
		Provider:      convertPbProviderToString(req.Provider),
		PaymentType:   financialDomain.PaymentTypeDeposit,
		Payer: financialDomain.PayerInfo{
			Name:        req.PayerInfo.Name,
			Email:       req.PayerInfo.Email,
			Phone:       req.PayerInfo.Phone,
			Address:     convertPbAddressToString(req.PayerInfo.Address),
			CountryCode: req.PayerInfo.CountryCode,
		},
		Metadata: map[string]interface{}{
			"lease_id":     req.LeaseId.Value,
			"payment_type": "security_deposit",
		},
	}

	// Convert protobuf IDs to domain IDs
	tenantID, err := domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid tenant_id: %v", err)
	}

	userID, err := domain.ParseID(req.UserId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user_id: %v", err)
	}

	// Call the internal service
	response, err := s.paymentService.InitiatePayment(ctx, financialRequest, tenantID, userID)
	if err != nil {
		s.logger.Error("Failed to process security deposit payment",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, status.Errorf(codes.Internal, "failed to process security deposit: %v", err)
	}

	// Convert response to protobuf
	return &pb.PaymentResponse{
		PaymentId:   &commonpb.ID{Value: response.Payment.ID.String()},
		Reference:   response.Payment.PaymentReference,
		Status:      convertPaymentStatusToPb(string(response.Payment.Status)),
		Amount:      convertMoneyToPbMoney(response.Payment.Amount),
		RedirectUrl: response.RedirectURL,
		QrCode:      response.QRCode,
		Instructions: response.Instructions,
	}, nil
}

// GetPaymentStatus implements the gRPC method
func (s *FinancialPaymentServer) GetPaymentStatus(ctx context.Context, req *pb.GetPaymentStatusRequest) (*pb.PaymentInfo, error) {
	paymentID, err := domain.ParseID(req.PaymentId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid payment_id: %v", err)
	}

	tenantID, err := domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid tenant_id: %v", err)
	}

	payment, err := s.paymentService.GetPayment(ctx, paymentID, tenantID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get payment: %v", err)
	}

	return convertPaymentToPbPaymentInfo(payment), nil
}

// RefundSecurityDeposit implements the gRPC method
func (s *FinancialPaymentServer) RefundSecurityDeposit(ctx context.Context, req *pb.RefundSecurityDepositRequest) (*pb.PaymentResponse, error) {
	paymentID, err := domain.ParseID(req.PaymentId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid payment_id: %v", err)
	}

	tenantID, err := domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid tenant_id: %v", err)
	}

	userID, err := domain.ParseID(req.UserId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user_id: %v", err)
	}

	refundedPayment, err := s.paymentService.RefundPayment(ctx, paymentID, tenantID, userID, 
		convertPbMoneyToMoney(req.Amount), req.Reason)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to refund payment: %v", err)
	}

	return &pb.PaymentResponse{
		PaymentId: &commonpb.ID{Value: refundedPayment.ID.String()},
		Reference: refundedPayment.PaymentReference,
		Status:    convertPaymentStatusToPb(string(refundedPayment.Status)),
		Amount:    req.Amount, // Return the requested refund amount
	}, nil
}

// GetPaymentsByProperty implements the gRPC method
func (s *FinancialPaymentServer) GetPaymentsByProperty(ctx context.Context, req *pb.GetPaymentsByPropertyRequest) (*pb.PaymentListResponse, error) {
	tenantID, err := domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid tenant_id: %v", err)
	}

	// Use list payments with a filter for property ID
	filter := financialServices.PaymentFilter{}
	limit := int(req.Pagination.Limit)
	offset := int(req.Pagination.Offset)

	payments, total, err := s.paymentService.ListPayments(ctx, tenantID, filter, limit, offset)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get payments: %v", err)
	}

	// Filter by property ID
	var filteredPayments []*pb.PaymentInfo
	propertyID, _ := domain.ParseID(req.PropertyId.Value)
	
	for _, payment := range payments {
		if payment.PropertyID != nil && *payment.PropertyID == propertyID {
			filteredPayments = append(filteredPayments, convertPaymentToPbPaymentInfo(payment))
		}
	}

	return &pb.PaymentListResponse{
		Payments: filteredPayments,
		Pagination: &commonpb.PaginationInfo{
			Limit:  req.Pagination.Limit,
			Offset: req.Pagination.Offset,
			Total:  int64(total),
		},
	}, nil
}

// GetPaymentsByLease implements the gRPC method  
func (s *FinancialPaymentServer) GetPaymentsByLease(ctx context.Context, req *pb.GetPaymentsByLeaseRequest) (*pb.PaymentListResponse, error) {
	tenantID, err := domain.ParseID(req.TenantId.Value)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid tenant_id: %v", err)
	}

	// Use list payments with a filter
	filter := financialServices.PaymentFilter{}
	limit := int(req.Pagination.Limit)
	offset := int(req.Pagination.Offset)

	payments, total, err := s.paymentService.ListPayments(ctx, tenantID, filter, limit, offset)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get payments: %v", err)
	}

	// Filter by lease ID in metadata (similar to adapter implementation)
	var filteredPayments []*pb.PaymentInfo
	leaseID := req.LeaseId.Value

	for _, payment := range payments {
		// Check if payment metadata contains the lease ID
		if containsLeaseID(payment.Metadata, leaseID) {
			filteredPayments = append(filteredPayments, convertPaymentToPbPaymentInfo(payment))
		}
	}

	return &pb.PaymentListResponse{
		Payments: filteredPayments,
		Pagination: &commonpb.PaginationInfo{
			Limit:  req.Pagination.Limit,
			Offset: req.Pagination.Offset,
			Total:  total, // Total count from database
		},
	}, nil
}

// Helper functions for type conversions

func convertPbMoneyToMoney(pbMoney *commonpb.Money) domain.Money {
	return domain.Money{
		Amount:   pbMoney.Amount,
		Currency: pbMoney.Currency,
	}
}

func convertMoneyToPbMoney(money domain.Money) *commonpb.Money {
	return &commonpb.Money{
		Amount:   money.Amount,
		Currency: money.Currency,
	}
}

func convertPbPaymentMethodToString(method pb.PaymentMethod) string {
	switch method {
	case pb.PaymentMethod_PAYMENT_METHOD_CREDIT_CARD:
		return "credit_card"
	case pb.PaymentMethod_PAYMENT_METHOD_DEBIT_CARD:
		return "debit_card"
	case pb.PaymentMethod_PAYMENT_METHOD_BANK_TRANSFER:
		return "bank_transfer"
	case pb.PaymentMethod_PAYMENT_METHOD_PAYPAL:
		return "paypal"
	case pb.PaymentMethod_PAYMENT_METHOD_STRIPE:
		return "stripe"
	case pb.PaymentMethod_PAYMENT_METHOD_CASH:
		return "cash"
	case pb.PaymentMethod_PAYMENT_METHOD_CHECK:
		return "check"
	default:
		return "unknown"
	}
}

func convertPbProviderToString(provider pb.PaymentProvider) string {
	switch provider {
	case pb.PaymentProvider_PAYMENT_PROVIDER_STRIPE:
		return "stripe"
	case pb.PaymentProvider_PAYMENT_PROVIDER_PAYPAL:
		return "paypal"
	case pb.PaymentProvider_PAYMENT_PROVIDER_MPESA:
		return "mpesa"
	case pb.PaymentProvider_PAYMENT_PROVIDER_FLUTTERWAVE:
		return "flutterwave"
	case pb.PaymentProvider_PAYMENT_PROVIDER_BANK:
		return "bank"
	default:
		return "unknown"
	}
}

func convertPbPaymentTypeToFinancialType(paymentType pb.PaymentType) financialDomain.PaymentType {
	switch paymentType {
	case pb.PaymentType_PAYMENT_TYPE_RENT:
		return financialDomain.PaymentTypeRent
	case pb.PaymentType_PAYMENT_TYPE_DEPOSIT:
		return financialDomain.PaymentTypeDeposit
	case pb.PaymentType_PAYMENT_TYPE_FEE:
		return financialDomain.PaymentTypeFee
	case pb.PaymentType_PAYMENT_TYPE_MAINTENANCE:
		return financialDomain.PaymentTypeMaintenance
	case pb.PaymentType_PAYMENT_TYPE_UTILITY:
		return financialDomain.PaymentTypeUtility
	default:
		return financialDomain.PaymentTypeOther
	}
}

func convertPaymentStatusToPb(status string) pb.PaymentStatus {
	switch status {
	case "pending":
		return pb.PaymentStatus_PAYMENT_STATUS_PENDING
	case "processing":
		return pb.PaymentStatus_PAYMENT_STATUS_PROCESSING
	case "completed":
		return pb.PaymentStatus_PAYMENT_STATUS_COMPLETED
	case "failed":
		return pb.PaymentStatus_PAYMENT_STATUS_FAILED
	case "cancelled":
		return pb.PaymentStatus_PAYMENT_STATUS_CANCELLED
	case "refunded":
		return pb.PaymentStatus_PAYMENT_STATUS_REFUNDED
	default:
		return pb.PaymentStatus_PAYMENT_STATUS_UNSPECIFIED
	}
}

func convertPbAddressToString(addr *commonpb.Address) string {
	if addr == nil {
		return ""
	}
	return fmt.Sprintf("%s, %s, %s %s, %s", addr.Street, addr.City, addr.State, addr.PostalCode, addr.Country)
}

func convertPaymentToPbPaymentInfo(payment *financialDomain.Payment) *pb.PaymentInfo {
	pbPayment := &pb.PaymentInfo{
		Id:                &commonpb.ID{Value: payment.ID.String()},
		Reference:         payment.PaymentReference,
		ExternalReference: payment.ExternalReference,
		Amount:            convertMoneyToPbMoney(payment.Amount),
		Status:            convertPaymentStatusToPb(string(payment.Status)),
		PaymentMethod:     convertStringToPbPaymentMethod(string(payment.PaymentMethod)),
		Provider:          convertStringToPbProvider(payment.Provider),
		PaymentType:       convertFinancialTypeToPbPaymentType(payment.PaymentType),
		InitiatedAt:       timestamppb.New(payment.InitiatedAt),
		FailureReason:     payment.FailureReason,
	}

	if payment.PropertyID != nil {
		pbPayment.PropertyId = &commonpb.ID{Value: payment.PropertyID.String()}
	}

	if payment.CompletedAt != nil {
		pbPayment.CompletedAt = timestamppb.New(*payment.CompletedAt)
	}

	return pbPayment
}

func convertStringToPbPaymentMethod(method string) pb.PaymentMethod {
	switch method {
	case "credit_card":
		return pb.PaymentMethod_PAYMENT_METHOD_CREDIT_CARD
	case "debit_card":
		return pb.PaymentMethod_PAYMENT_METHOD_DEBIT_CARD
	case "bank_transfer":
		return pb.PaymentMethod_PAYMENT_METHOD_BANK_TRANSFER
	case "paypal":
		return pb.PaymentMethod_PAYMENT_METHOD_PAYPAL
	case "stripe":
		return pb.PaymentMethod_PAYMENT_METHOD_STRIPE
	case "cash":
		return pb.PaymentMethod_PAYMENT_METHOD_CASH
	case "check":
		return pb.PaymentMethod_PAYMENT_METHOD_CHECK
	default:
		return pb.PaymentMethod_PAYMENT_METHOD_UNSPECIFIED
	}
}

func convertStringToPbProvider(provider string) pb.PaymentProvider {
	switch provider {
	case "stripe":
		return pb.PaymentProvider_PAYMENT_PROVIDER_STRIPE
	case "paypal":
		return pb.PaymentProvider_PAYMENT_PROVIDER_PAYPAL
	case "mpesa":
		return pb.PaymentProvider_PAYMENT_PROVIDER_MPESA
	case "flutterwave":
		return pb.PaymentProvider_PAYMENT_PROVIDER_FLUTTERWAVE
	case "bank":
		return pb.PaymentProvider_PAYMENT_PROVIDER_BANK
	default:
		return pb.PaymentProvider_PAYMENT_PROVIDER_UNSPECIFIED
	}
}

func convertFinancialTypeToPbPaymentType(paymentType financialDomain.PaymentType) pb.PaymentType {
	switch paymentType {
	case financialDomain.PaymentTypeRent:
		return pb.PaymentType_PAYMENT_TYPE_RENT
	case financialDomain.PaymentTypeDeposit:
		return pb.PaymentType_PAYMENT_TYPE_DEPOSIT
	case financialDomain.PaymentTypeFee:
		return pb.PaymentType_PAYMENT_TYPE_FEE
	case financialDomain.PaymentTypeMaintenance:
		return pb.PaymentType_PAYMENT_TYPE_MAINTENANCE
	case financialDomain.PaymentTypeUtility:
		return pb.PaymentType_PAYMENT_TYPE_UTILITY
	default:
		return pb.PaymentType_PAYMENT_TYPE_OTHER
	}
}

func containsLeaseID(metadata []byte, leaseID string) bool {
	// This is a simplified implementation - in production, you'd properly parse JSON metadata
	if metadata == nil {
		return false
	}
	metadataStr := string(metadata)
	return fmt.Sprintf("\"lease_id\":\"%s\"", leaseID) == metadataStr || 
		   fmt.Sprintf("lease_id\":\"%s", leaseID) == metadataStr
}