package adapters

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/rental/application/interfaces"
	"maagi/internal/modules/rental/infrastructure/monitoring"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/config"
	"maagi/internal/grpc/client"

	"github.com/google/uuid"
)

// PaymentServiceBridge provides dual interface support for gradual migration
type PaymentServiceBridge struct {
	legacyAdapter       *PaymentServiceAdapter
	grpcClient          *client.GRPCPaymentServiceClient
	flags               *config.FeatureFlags
	logger              domain.Logger
	metrics             *BridgeMetrics
	performanceMonitor  *monitoring.PerformanceMonitor
}

// BridgeMetrics tracks usage and performance of both interfaces
type BridgeMetrics struct {
	LegacyCalls   int64
	GRPCCalls     int64
	LegacyErrors  int64
	GRPCErrors    int64
	LegacyLatency time.Duration
	GRPCLatency   time.Duration
}

// NewPaymentServiceBridge creates a bridge that supports both legacy and gRPC
func NewPaymentServiceBridge(
	legacyAdapter *PaymentServiceAdapter,
	grpcClient *client.GRPCPaymentServiceClient,
	flags *config.FeatureFlags,
	logger domain.Logger,
) *PaymentServiceBridge {
	return &PaymentServiceBridge{
		legacyAdapter:      legacyAdapter,
		grpcClient:         grpcClient,
		flags:              flags,
		logger:             logger,
		metrics:            &BridgeMetrics{},
		performanceMonitor: monitoring.NewPerformanceMonitor(logger),
	}
}

// InitiateRentPayment routes to either legacy or gRPC based on feature flags
func (b *PaymentServiceBridge) InitiateRentPayment(ctx context.Context, request interfaces.RentPaymentRequest, tenantID, userID domain.ID) (*interfaces.PaymentResponse, error) {
	requestID := generateRequestID()
	
	b.logger.Info("Processing rent payment request",
		domain.Field{Key: "request_id", Value: requestID},
		domain.Field{Key: "lease_id", Value: request.LeaseID.String()},
		domain.Field{Key: "amount", Value: request.PaymentAmount.Amount},
	)

	// Determine which implementation to use
	useGRPC := b.shouldUseGRPC(requestID)
	
	if useGRPC && b.grpcClient != nil {
		return b.initiateRentPaymentGRPC(ctx, request, tenantID, userID, requestID)
	}
	
	return b.initiateRentPaymentLegacy(ctx, request, tenantID, userID, requestID)
}

// ProcessSecurityDepositPayment routes to either legacy or gRPC
func (b *PaymentServiceBridge) ProcessSecurityDepositPayment(ctx context.Context, request interfaces.SecurityDepositRequest, tenantID, userID domain.ID) (*interfaces.PaymentResponse, error) {
	requestID := generateRequestID()
	
	b.logger.Info("Processing security deposit payment request",
		domain.Field{Key: "request_id", Value: requestID},
		domain.Field{Key: "lease_id", Value: request.LeaseID.String()},
		domain.Field{Key: "amount", Value: request.Amount.Amount},
	)

	useGRPC := b.shouldUseGRPC(requestID)
	
	if useGRPC && b.grpcClient != nil {
		return b.processSecurityDepositGRPC(ctx, request, tenantID, userID, requestID)
	}
	
	return b.processSecurityDepositLegacy(ctx, request, tenantID, userID, requestID)
}

// GetPaymentStatus routes to either legacy or gRPC
func (b *PaymentServiceBridge) GetPaymentStatus(ctx context.Context, paymentID, tenantID domain.ID) (*interfaces.PaymentInfo, error) {
	requestID := generateRequestID()
	
	useGRPC := b.shouldUseGRPC(requestID)
	
	if useGRPC && b.grpcClient != nil {
		return b.getPaymentStatusGRPC(ctx, paymentID, tenantID, requestID)
	}
	
	return b.getPaymentStatusLegacy(ctx, paymentID, tenantID, requestID)
}

// RefundSecurityDeposit routes to either legacy or gRPC
func (b *PaymentServiceBridge) RefundSecurityDeposit(ctx context.Context, paymentID, tenantID, userID domain.ID, amount domain.Money, reason string) (*interfaces.PaymentResponse, error) {
	requestID := generateRequestID()
	
	useGRPC := b.shouldUseGRPC(requestID)
	
	if useGRPC && b.grpcClient != nil {
		return b.refundSecurityDepositGRPC(ctx, paymentID, tenantID, userID, amount, reason, requestID)
	}
	
	return b.refundSecurityDepositLegacy(ctx, paymentID, tenantID, userID, amount, reason, requestID)
}

// GetPaymentsByProperty routes to either legacy or gRPC
func (b *PaymentServiceBridge) GetPaymentsByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*interfaces.PaymentInfo, error) {
	requestID := generateRequestID()
	
	useGRPC := b.shouldUseGRPC(requestID)
	
	if useGRPC && b.grpcClient != nil {
		return b.getPaymentsByPropertyGRPC(ctx, propertyID, tenantID, requestID)
	}
	
	return b.getPaymentsByPropertyLegacy(ctx, propertyID, tenantID, requestID)
}

// GetPaymentsByLease routes to either legacy or gRPC
func (b *PaymentServiceBridge) GetPaymentsByLease(ctx context.Context, leaseID, tenantID domain.ID) ([]*interfaces.PaymentInfo, error) {
	requestID := generateRequestID()
	
	useGRPC := b.shouldUseGRPC(requestID)
	
	if useGRPC && b.grpcClient != nil {
		return b.getPaymentsByLeaseGRPC(ctx, leaseID, tenantID, requestID)
	}
	
	return b.getPaymentsByLeaseLegacy(ctx, leaseID, tenantID, requestID)
}

// Private methods for gRPC implementations

func (b *PaymentServiceBridge) initiateRentPaymentGRPC(ctx context.Context, request interfaces.RentPaymentRequest, tenantID, userID domain.ID, requestID string) (*interfaces.PaymentResponse, error) {
	start := time.Now()
	var success bool
	defer func() {
		latency := time.Since(start)
		b.metrics.GRPCLatency = latency
		b.metrics.GRPCCalls++
		
		// Record performance metrics
		b.performanceMonitor.RecordRequest(true, latency, success)
	}()

	b.logger.Info("Using gRPC for rent payment",
		domain.Field{Key: "request_id", Value: requestID},
		domain.Field{Key: "implementation", Value: "grpc"},
	)

	response, err := b.grpcClient.InitiateRentPayment(ctx, request, tenantID, userID)
	if err != nil {
		b.metrics.GRPCErrors++
		success = false
		
		// Fallback to legacy on error if enabled
		if b.flags.EnableFallback {
			b.logger.Warn("gRPC call failed, falling back to legacy",
				domain.Field{Key: "request_id", Value: requestID},
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "latency", Value: time.Since(start).String()},
			)
			return b.initiateRentPaymentLegacy(ctx, request, tenantID, userID, requestID)
		}
		
		return nil, fmt.Errorf("gRPC rent payment failed: %w", err)
	}

	success = true
	return response, nil
}

func (b *PaymentServiceBridge) processSecurityDepositGRPC(ctx context.Context, request interfaces.SecurityDepositRequest, tenantID, userID domain.ID, requestID string) (*interfaces.PaymentResponse, error) {
	start := time.Now()
	defer func() {
		b.metrics.GRPCLatency = time.Since(start)
		b.metrics.GRPCCalls++
	}()

	b.logger.Info("Using gRPC for security deposit",
		domain.Field{Key: "request_id", Value: requestID},
		domain.Field{Key: "implementation", Value: "grpc"},
	)

	response, err := b.grpcClient.ProcessSecurityDepositPayment(ctx, request, tenantID, userID)
	if err != nil {
		b.metrics.GRPCErrors++
		
		if b.flags.EnableFallback {
			b.logger.Warn("gRPC call failed, falling back to legacy",
				domain.Field{Key: "request_id", Value: requestID},
				domain.Field{Key: "error", Value: err.Error()},
			)
			return b.processSecurityDepositLegacy(ctx, request, tenantID, userID, requestID)
		}
		
		return nil, fmt.Errorf("gRPC security deposit failed: %w", err)
	}

	return response, nil
}

func (b *PaymentServiceBridge) getPaymentStatusGRPC(ctx context.Context, paymentID, tenantID domain.ID, requestID string) (*interfaces.PaymentInfo, error) {
	start := time.Now()
	defer func() {
		b.metrics.GRPCLatency = time.Since(start)
		b.metrics.GRPCCalls++
	}()

	response, err := b.grpcClient.GetPaymentStatus(ctx, paymentID, tenantID)
	if err != nil {
		b.metrics.GRPCErrors++
		
		if b.flags.EnableFallback {
			return b.getPaymentStatusLegacy(ctx, paymentID, tenantID, requestID)
		}
		
		return nil, fmt.Errorf("gRPC get payment status failed: %w", err)
	}

	return response, nil
}

func (b *PaymentServiceBridge) refundSecurityDepositGRPC(ctx context.Context, paymentID, tenantID, userID domain.ID, amount domain.Money, reason string, requestID string) (*interfaces.PaymentResponse, error) {
	start := time.Now()
	defer func() {
		b.metrics.GRPCLatency = time.Since(start)
		b.metrics.GRPCCalls++
	}()

	response, err := b.grpcClient.RefundSecurityDeposit(ctx, paymentID, tenantID, userID, amount, reason)
	if err != nil {
		b.metrics.GRPCErrors++
		
		if b.flags.EnableFallback {
			return b.refundSecurityDepositLegacy(ctx, paymentID, tenantID, userID, amount, reason, requestID)
		}
		
		return nil, fmt.Errorf("gRPC refund failed: %w", err)
	}

	return response, nil
}

func (b *PaymentServiceBridge) getPaymentsByPropertyGRPC(ctx context.Context, propertyID, tenantID domain.ID, requestID string) ([]*interfaces.PaymentInfo, error) {
	start := time.Now()
	defer func() {
		b.metrics.GRPCLatency = time.Since(start)
		b.metrics.GRPCCalls++
	}()

	response, err := b.grpcClient.GetPaymentsByProperty(ctx, propertyID, tenantID)
	if err != nil {
		b.metrics.GRPCErrors++
		
		if b.flags.EnableFallback {
			return b.getPaymentsByPropertyLegacy(ctx, propertyID, tenantID, requestID)
		}
		
		return nil, fmt.Errorf("gRPC get payments by property failed: %w", err)
	}

	return response, nil
}

func (b *PaymentServiceBridge) getPaymentsByLeaseGRPC(ctx context.Context, leaseID, tenantID domain.ID, requestID string) ([]*interfaces.PaymentInfo, error) {
	start := time.Now()
	defer func() {
		b.metrics.GRPCLatency = time.Since(start)
		b.metrics.GRPCCalls++
	}()

	response, err := b.grpcClient.GetPaymentsByLease(ctx, leaseID, tenantID)
	if err != nil {
		b.metrics.GRPCErrors++
		
		if b.flags.EnableFallback {
			return b.getPaymentsByLeaseLegacy(ctx, leaseID, tenantID, requestID)
		}
		
		return nil, fmt.Errorf("gRPC get payments by lease failed: %w", err)
	}

	return response, nil
}

// Private methods for legacy implementations

func (b *PaymentServiceBridge) initiateRentPaymentLegacy(ctx context.Context, request interfaces.RentPaymentRequest, tenantID, userID domain.ID, requestID string) (*interfaces.PaymentResponse, error) {
	start := time.Now()
	var success bool
	defer func() {
		latency := time.Since(start)
		b.metrics.LegacyLatency = latency
		b.metrics.LegacyCalls++
		
		// Record performance metrics
		b.performanceMonitor.RecordRequest(false, latency, success)
	}()

	b.logger.Info("Using legacy adapter for rent payment",
		domain.Field{Key: "request_id", Value: requestID},
		domain.Field{Key: "implementation", Value: "legacy"},
	)

	response, err := b.legacyAdapter.InitiateRentPayment(ctx, request, tenantID, userID)
	if err != nil {
		b.metrics.LegacyErrors++
		success = false
		return nil, fmt.Errorf("legacy rent payment failed: %w", err)
	}

	success = true
	return response, nil
}

func (b *PaymentServiceBridge) processSecurityDepositLegacy(ctx context.Context, request interfaces.SecurityDepositRequest, tenantID, userID domain.ID, requestID string) (*interfaces.PaymentResponse, error) {
	start := time.Now()
	defer func() {
		b.metrics.LegacyLatency = time.Since(start)
		b.metrics.LegacyCalls++
	}()

	b.logger.Info("Using legacy adapter for security deposit",
		domain.Field{Key: "request_id", Value: requestID},
		domain.Field{Key: "implementation", Value: "legacy"},
	)

	response, err := b.legacyAdapter.ProcessSecurityDepositPayment(ctx, request, tenantID, userID)
	if err != nil {
		b.metrics.LegacyErrors++
		return nil, fmt.Errorf("legacy security deposit failed: %w", err)
	}

	return response, nil
}

func (b *PaymentServiceBridge) getPaymentStatusLegacy(ctx context.Context, paymentID, tenantID domain.ID, requestID string) (*interfaces.PaymentInfo, error) {
	start := time.Now()
	defer func() {
		b.metrics.LegacyLatency = time.Since(start)
		b.metrics.LegacyCalls++
	}()

	response, err := b.legacyAdapter.GetPaymentStatus(ctx, paymentID, tenantID)
	if err != nil {
		b.metrics.LegacyErrors++
		return nil, fmt.Errorf("legacy get payment status failed: %w", err)
	}

	return response, nil
}

func (b *PaymentServiceBridge) refundSecurityDepositLegacy(ctx context.Context, paymentID, tenantID, userID domain.ID, amount domain.Money, reason string, requestID string) (*interfaces.PaymentResponse, error) {
	start := time.Now()
	defer func() {
		b.metrics.LegacyLatency = time.Since(start)
		b.metrics.LegacyCalls++
	}()

	response, err := b.legacyAdapter.RefundSecurityDeposit(ctx, paymentID, tenantID, userID, amount, reason)
	if err != nil {
		b.metrics.LegacyErrors++
		return nil, fmt.Errorf("legacy refund failed: %w", err)
	}

	return response, nil
}

func (b *PaymentServiceBridge) getPaymentsByPropertyLegacy(ctx context.Context, propertyID, tenantID domain.ID, requestID string) ([]*interfaces.PaymentInfo, error) {
	start := time.Now()
	defer func() {
		b.metrics.LegacyLatency = time.Since(start)
		b.metrics.LegacyCalls++
	}()

	response, err := b.legacyAdapter.GetPaymentsByProperty(ctx, propertyID, tenantID)
	if err != nil {
		b.metrics.LegacyErrors++
		return nil, fmt.Errorf("legacy get payments by property failed: %w", err)
	}

	return response, nil
}

func (b *PaymentServiceBridge) getPaymentsByLeaseLegacy(ctx context.Context, leaseID, tenantID domain.ID, requestID string) ([]*interfaces.PaymentInfo, error) {
	start := time.Now()
	defer func() {
		b.metrics.LegacyLatency = time.Since(start)
		b.metrics.LegacyCalls++
	}()

	response, err := b.legacyAdapter.GetPaymentsByLease(ctx, leaseID, tenantID)
	if err != nil {
		b.metrics.LegacyErrors++
		return nil, fmt.Errorf("legacy get payments by lease failed: %w", err)
	}

	return response, nil
}

// Helper methods

func (b *PaymentServiceBridge) shouldUseGRPC(requestID string) bool {
	return b.flags.ShouldUseGRPC(requestID)
}

func generateRequestID() string {
	return uuid.New().String()
}

// GetMetrics returns current bridge metrics
func (b *PaymentServiceBridge) GetMetrics() BridgeMetrics {
	return *b.metrics
}

// ResetMetrics resets the bridge metrics
func (b *PaymentServiceBridge) ResetMetrics() {
	b.metrics = &BridgeMetrics{}
}

// GetPerformanceComparison returns detailed performance analysis
func (b *PaymentServiceBridge) GetPerformanceComparison() *monitoring.PerformanceComparison {
	return b.performanceMonitor.GetComparison()
}

// GetPerformanceMetrics returns current performance metrics
func (b *PaymentServiceBridge) GetPerformanceMetrics() (legacy, grpc *monitoring.PerformanceMetrics) {
	return b.performanceMonitor.GetMetrics()
}

// ResetPerformanceMetrics resets performance tracking
func (b *PaymentServiceBridge) ResetPerformanceMetrics() {
	b.performanceMonitor.Reset()
}

// Close closes both legacy and gRPC connections
func (b *PaymentServiceBridge) Close() error {
	if b.grpcClient != nil {
		return b.grpcClient.Close()
	}
	return nil
}