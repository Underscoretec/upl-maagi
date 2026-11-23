package client

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/rental/application/interfaces"
	financialDomain "maagi/internal/modules/financial/domain"
	"maagi/internal/shared/domain"
	
	pb "maagi/internal/grpc/generated/proto/financial/v1"
	commonpb "maagi/internal/grpc/generated/proto/common/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/protobuf/types/known/timestamppb"
	
	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	grpc_retry "github.com/grpc-ecosystem/go-grpc-middleware/retry"
)

// GRPCPaymentServiceClient implements the rental module's payment interface using gRPC
type GRPCPaymentServiceClient struct {
	conn   *grpc.ClientConn
	client pb.PaymentServiceClient
	logger domain.Logger
}

// NewGRPCPaymentServiceClient creates a new gRPC payment service client
func NewGRPCPaymentServiceClient(address string, logger domain.Logger) (*GRPCPaymentServiceClient, error) {
	// Connection options with production-ready interceptors
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(1024*1024*4), // 4MB
			grpc.MaxCallSendMsgSize(1024*1024*4),
		),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                time.Minute,
			Timeout:             time.Second * 20,
			PermitWithoutStream: true,
		}),
		// Add retry and timeout interceptors
		grpc.WithUnaryInterceptor(grpc_middleware.ChainUnaryClient(
			grpc_retry.UnaryClientInterceptor(
				grpc_retry.WithMax(3),
				grpc_retry.WithBackoff(grpc_retry.BackoffExponential(100*time.Millisecond)),
			),
			func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
				// Logging interceptor
				start := time.Now()
				err := invoker(ctx, method, req, reply, cc, opts...)
				duration := time.Since(start)
				
				if err != nil {
					logger.Error("gRPC client call failed",
						domain.Field{Key: "method", Value: method},
						domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
						domain.Field{Key: "error", Value: err.Error()},
					)
				} else {
					logger.Debug("gRPC client call completed",
						domain.Field{Key: "method", Value: method},
						domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
					)
				}
				return err
			},
		)),
	}

	conn, err := grpc.Dial(address, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to gRPC server at %s: %w", address, err)
	}

	client := pb.NewPaymentServiceClient(conn)

	return &GRPCPaymentServiceClient{
		conn:   conn,
		client: client,
		logger: logger,
	}, nil
}

// InitiateRentPayment initiates a rent payment via gRPC
func (c *GRPCPaymentServiceClient) InitiateRentPayment(ctx context.Context, request interfaces.RentPaymentRequest, tenantID, userID domain.ID) (*interfaces.PaymentResponse, error) {
	c.logger.Info("Initiating rent payment via gRPC",
		domain.Field{Key: "lease_id", Value: request.LeaseID.String()},
		domain.Field{Key: "amount", Value: request.PaymentAmount.Amount},
	)

	// Convert to protobuf request
	pbRequest := &pb.InitiateRentPaymentRequest{
		PaymentAmount: &commonpb.Money{
			Amount:   request.PaymentAmount.Amount,
			Currency: request.PaymentAmount.Currency,
		},
		Description:   request.Description,
		PaymentMethod: convertStringToPbPaymentMethod(string(request.PaymentMethod)),
		Provider:      convertStringToPbProvider(request.Provider),
		PaymentType:   convertRentalTypeToPbPaymentType(string(request.PaymentType)),
		PayerInfo: &commonpb.PayerInfo{
			Name:        request.PayerInfo.Name,
			Email:       request.PayerInfo.Email,
			Phone:       request.PayerInfo.Phone,
			Address:     convertStringToPbAddress(request.PayerInfo.Address),
			CountryCode: request.PayerInfo.CountryCode,
		},
		ReturnUrl: request.ReturnURL,
		LeaseId:   &commonpb.ID{Value: request.LeaseID.String()},
		DueDate:   timestamppb.New(request.DueDate),
		TenantId:  &commonpb.ID{Value: tenantID.String()},
		UserId:    &commonpb.ID{Value: userID.String()},
	}

	// Make gRPC call with timeout
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	response, err := c.client.InitiateRentPayment(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC InitiateRentPayment failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("gRPC payment initiation failed: %w", err)
	}

	// Convert response
	return &interfaces.PaymentResponse{
		PaymentID:    convertPbIDToDomainID(response.PaymentId),
		Reference:    response.Reference,
		Status:       financialDomain.PaymentStatus(convertPbPaymentStatusToString(response.Status)),
		Amount:       convertPbMoneyToMoney(response.Amount),
		RedirectURL:  response.RedirectUrl,
		QRCode:       response.QrCode,
		Instructions: response.Instructions,
	}, nil
}

// ProcessSecurityDepositPayment processes a security deposit payment via gRPC
func (c *GRPCPaymentServiceClient) ProcessSecurityDepositPayment(ctx context.Context, request interfaces.SecurityDepositRequest, tenantID, userID domain.ID) (*interfaces.PaymentResponse, error) {
	c.logger.Info("Processing security deposit payment via gRPC",
		domain.Field{Key: "lease_id", Value: request.LeaseID.String()},
		domain.Field{Key: "amount", Value: request.Amount.Amount},
	)

	// Convert to protobuf request
	pbRequest := &pb.ProcessSecurityDepositRequest{
		Amount: &commonpb.Money{
			Amount:   request.Amount.Amount,
			Currency: request.Amount.Currency,
		},
		Description:   request.Description,
		PaymentMethod: convertStringToPbPaymentMethod(string(request.PaymentMethod)),
		Provider:      convertStringToPbProvider(request.Provider),
		PayerInfo: &commonpb.PayerInfo{
			Name:        request.PayerInfo.Name,
			Email:       request.PayerInfo.Email,
			Phone:       request.PayerInfo.Phone,
			Address:     convertStringToPbAddress(request.PayerInfo.Address),
			CountryCode: request.PayerInfo.CountryCode,
		},
		LeaseId:  &commonpb.ID{Value: request.LeaseID.String()},
		TenantId: &commonpb.ID{Value: tenantID.String()},
		UserId:   &commonpb.ID{Value: userID.String()},
	}

	// Make gRPC call with timeout
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	response, err := c.client.ProcessSecurityDepositPayment(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC ProcessSecurityDepositPayment failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("gRPC security deposit processing failed: %w", err)
	}

	// Convert response
	return &interfaces.PaymentResponse{
		PaymentID:    convertPbIDToDomainID(response.PaymentId),
		Reference:    response.Reference,
		Status:       financialDomain.PaymentStatus(convertPbPaymentStatusToString(response.Status)),
		Amount:       convertPbMoneyToMoney(response.Amount),
		RedirectURL:  response.RedirectUrl,
		QRCode:       response.QrCode,
		Instructions: response.Instructions,
	}, nil
}

// GetPaymentStatus retrieves payment status via gRPC
func (c *GRPCPaymentServiceClient) GetPaymentStatus(ctx context.Context, paymentID, tenantID domain.ID) (*interfaces.PaymentInfo, error) {
	pbRequest := &pb.GetPaymentStatusRequest{
		PaymentId: &commonpb.ID{Value: paymentID.String()},
		TenantId:  &commonpb.ID{Value: tenantID.String()},
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	response, err := c.client.GetPaymentStatus(ctx, pbRequest)
	if err != nil {
		return nil, fmt.Errorf("gRPC get payment status failed: %w", err)
	}

	return convertPbPaymentInfoToInterface(response), nil
}

// RefundSecurityDeposit processes a security deposit refund via gRPC
func (c *GRPCPaymentServiceClient) RefundSecurityDeposit(ctx context.Context, paymentID, tenantID, userID domain.ID, amount domain.Money, reason string) (*interfaces.PaymentResponse, error) {
	pbRequest := &pb.RefundSecurityDepositRequest{
		PaymentId: &commonpb.ID{Value: paymentID.String()},
		TenantId:  &commonpb.ID{Value: tenantID.String()},
		UserId:    &commonpb.ID{Value: userID.String()},
		Amount: &commonpb.Money{
			Amount:   amount.Amount,
			Currency: amount.Currency,
		},
		Reason: reason,
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	response, err := c.client.RefundSecurityDeposit(ctx, pbRequest)
	if err != nil {
		return nil, fmt.Errorf("gRPC refund security deposit failed: %w", err)
	}

	return &interfaces.PaymentResponse{
		PaymentID: convertPbIDToDomainID(response.PaymentId),
		Reference: response.Reference,
		Status:    financialDomain.PaymentStatus(convertPbPaymentStatusToString(response.Status)),
		Amount:    amount,
	}, nil
}

// GetPaymentsByProperty retrieves payments for a specific property via gRPC
func (c *GRPCPaymentServiceClient) GetPaymentsByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*interfaces.PaymentInfo, error) {
	pbRequest := &pb.GetPaymentsByPropertyRequest{
		PropertyId: &commonpb.ID{Value: propertyID.String()},
		TenantId:   &commonpb.ID{Value: tenantID.String()},
		Pagination: &commonpb.PaginationInfo{
			Limit:  100,
			Offset: 0,
		},
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	response, err := c.client.GetPaymentsByProperty(ctx, pbRequest)
	if err != nil {
		return nil, fmt.Errorf("gRPC get payments by property failed: %w", err)
	}

	var payments []*interfaces.PaymentInfo
	for _, pbPayment := range response.Payments {
		payments = append(payments, convertPbPaymentInfoToInterface(pbPayment))
	}

	return payments, nil
}

// GetPaymentsByLease retrieves payments for a specific lease via gRPC
func (c *GRPCPaymentServiceClient) GetPaymentsByLease(ctx context.Context, leaseID, tenantID domain.ID) ([]*interfaces.PaymentInfo, error) {
	pbRequest := &pb.GetPaymentsByLeaseRequest{
		LeaseId:  &commonpb.ID{Value: leaseID.String()},
		TenantId: &commonpb.ID{Value: tenantID.String()},
		Pagination: &commonpb.PaginationInfo{
			Limit:  100,
			Offset: 0,
		},
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	response, err := c.client.GetPaymentsByLease(ctx, pbRequest)
	if err != nil {
		return nil, fmt.Errorf("gRPC get payments by lease failed: %w", err)
	}

	var payments []*interfaces.PaymentInfo
	for _, pbPayment := range response.Payments {
		payments = append(payments, convertPbPaymentInfoToInterface(pbPayment))
	}

	return payments, nil
}

// Close closes the gRPC connection
func (c *GRPCPaymentServiceClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// HealthCheck checks if the gRPC connection is healthy
func (c *GRPCPaymentServiceClient) HealthCheck() error {
	state := c.conn.GetState()
	if state == connectivity.Ready {
		return nil
	}
	return fmt.Errorf("gRPC connection not ready, current state: %s", state.String())
}

// Helper conversion functions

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

func convertRentalTypeToPbPaymentType(paymentType string) pb.PaymentType {
	switch paymentType {
	case "rent":
		return pb.PaymentType_PAYMENT_TYPE_RENT
	case "deposit":
		return pb.PaymentType_PAYMENT_TYPE_DEPOSIT
	case "fee":
		return pb.PaymentType_PAYMENT_TYPE_FEE
	case "maintenance":
		return pb.PaymentType_PAYMENT_TYPE_MAINTENANCE
	case "utility":
		return pb.PaymentType_PAYMENT_TYPE_UTILITY
	default:
		return pb.PaymentType_PAYMENT_TYPE_OTHER
	}
}

func convertStringToPbAddress(address string) *commonpb.Address {
	// Simplified implementation - in production, you'd parse the address properly
	return &commonpb.Address{
		Street: address,
	}
}

func convertPbPaymentStatusToString(status pb.PaymentStatus) string {
	switch status {
	case pb.PaymentStatus_PAYMENT_STATUS_PENDING:
		return "pending"
	case pb.PaymentStatus_PAYMENT_STATUS_PROCESSING:
		return "processing"
	case pb.PaymentStatus_PAYMENT_STATUS_COMPLETED:
		return "completed"
	case pb.PaymentStatus_PAYMENT_STATUS_FAILED:
		return "failed"
	case pb.PaymentStatus_PAYMENT_STATUS_CANCELLED:
		return "cancelled"
	case pb.PaymentStatus_PAYMENT_STATUS_REFUNDED:
		return "refunded"
	default:
		return "unknown"
	}
}

func convertPbMoneyToMoney(pbMoney *commonpb.Money) domain.Money {
	return domain.Money{
		Amount:   pbMoney.Amount,
		Currency: pbMoney.Currency,
	}
}

func convertPbIDToDomainID(pbID *commonpb.ID) domain.ID {
	id, _ := domain.ParseID(pbID.Value)
	return id
}

func convertPbPaymentInfoToInterface(pbPayment *pb.PaymentInfo) *interfaces.PaymentInfo {
	payment := &interfaces.PaymentInfo{
		ID:                convertPbIDToDomainID(pbPayment.Id),
		Reference:         pbPayment.Reference,
		ExternalReference: pbPayment.ExternalReference,
		Amount:            convertPbMoneyToMoney(pbPayment.Amount),
		Status:            financialDomain.PaymentStatus(convertPbPaymentStatusToString(pbPayment.Status)),
		PaymentMethod:     financialDomain.PaymentMethod(convertPbPaymentMethodToString(pbPayment.PaymentMethod)),
		Provider:          convertPbProviderToString(pbPayment.Provider),
		PaymentType:       financialDomain.PaymentType(convertPbPaymentTypeToString(pbPayment.PaymentType)),
		InitiatedAt:       pbPayment.InitiatedAt.AsTime(),
		FailureReason:     pbPayment.FailureReason,
	}

	if pbPayment.PropertyId != nil {
		propertyID := convertPbIDToDomainID(pbPayment.PropertyId)
		payment.PropertyID = &propertyID
	}

	if pbPayment.CompletedAt != nil {
		completedAt := pbPayment.CompletedAt.AsTime()
		payment.CompletedAt = &completedAt
	}

	return payment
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

func convertPbPaymentTypeToString(paymentType pb.PaymentType) string {
	switch paymentType {
	case pb.PaymentType_PAYMENT_TYPE_RENT:
		return "rent"
	case pb.PaymentType_PAYMENT_TYPE_DEPOSIT:
		return "deposit"
	case pb.PaymentType_PAYMENT_TYPE_FEE:
		return "fee"
	case pb.PaymentType_PAYMENT_TYPE_MAINTENANCE:
		return "maintenance"
	case pb.PaymentType_PAYMENT_TYPE_UTILITY:
		return "utility"
	default:
		return "other"
	}
}