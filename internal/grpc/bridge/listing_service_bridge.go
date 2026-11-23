package bridge

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/grpc/client"
	"maagi/internal/grpc/metrics"
	"maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
)

// ListingServiceBridge implements traffic splitting between HTTP/REST and gRPC Listing services
type ListingServiceBridge struct {
	// Legacy HTTP/REST service
	httpListingService *services.ListingService

	// gRPC client
	grpcListingClient *client.GRPCListingServiceClient

	// Configuration
	featureFlags *config.FeatureFlags
	logger       domain.Logger

	// Metrics
	metrics *metrics.GRPCMetrics
}

// NewListingServiceBridge creates a new listing service bridge
func NewListingServiceBridge(
	httpListingService *services.ListingService,
	grpcListingClient *client.GRPCListingServiceClient,
	featureFlags *config.FeatureFlags,
	logger domain.Logger,
	metrics *metrics.GRPCMetrics,
) *ListingServiceBridge {
	return &ListingServiceBridge{
		httpListingService: httpListingService,
		grpcListingClient:  grpcListingClient,
		featureFlags:       featureFlags,
		logger:             logger,
		metrics:            metrics,
	}
}

// shouldUseGRPC determines whether to use gRPC based on feature flags and traffic splitting
func (b *ListingServiceBridge) shouldUseGRPC(requestID string) bool {
	if b.featureFlags == nil {
		return false
	}

	// Check if Listing gRPC is enabled
	if !b.featureFlags.UseGRPCForListing {
		return false
	}

	// Check gRPC server availability
	if !b.featureFlags.GRPCServerEnabled {
		return false
	}

	// Apply traffic splitting logic
	return b.featureFlags.ShouldUseGRPC(requestID)
}

// generateRequestID generates a unique request ID for traffic splitting
func (b *ListingServiceBridge) generateRequestID(ctx context.Context, operation string) string {
	return fmt.Sprintf("%s_%d", operation, time.Now().UnixNano())
}

// withFallback wraps gRPC calls with fallback to HTTP/REST on failure
func (b *ListingServiceBridge) withFallback(ctx context.Context, grpcCall func() (interface{}, error), httpCall func() (interface{}, error), operation string) (interface{}, error) {
	requestID := b.generateRequestID(ctx, operation)

	// Determine which service to use
	useGRPC := b.shouldUseGRPC(requestID)

	b.logger.Debug("Listing service routing decision",
		domain.Field{Key: "operation", Value: operation},
		domain.Field{Key: "use_grpc", Value: useGRPC},
		domain.Field{Key: "request_id", Value: requestID},
	)

	// Use gRPC if enabled and conditions are met
	if useGRPC {
		start := time.Now()

		// Try gRPC first
		result, err := grpcCall()
		duration := time.Since(start)

		if err == nil {
			// Success - record metrics
			b.metrics.RecordBridgeRequest("grpc", operation, "success", duration)
			b.logger.Debug("Listing gRPC call succeeded",
				domain.Field{Key: "operation", Value: operation},
				domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
			)
			return result, nil
		}

		// gRPC failed - record failure and check fallback
		b.metrics.RecordBridgeRequest("grpc", operation, "error", duration)
		b.metrics.RecordBridgeError("grpc", operation, "call_failed")
		b.logger.Warn("Listing gRPC call failed, checking fallback",
			domain.Field{Key: "operation", Value: operation},
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
		)

		// Only fallback if enabled
		if !b.featureFlags.EnableFallback {
			return nil, fmt.Errorf("gRPC call failed and fallback disabled: %w", err)
		}

		// Fallback to HTTP/REST
		b.logger.Info("Falling back to HTTP Listing service",
			domain.Field{Key: "operation", Value: operation},
			domain.Field{Key: "grpc_error", Value: err.Error()},
		)

		b.metrics.RecordFallback("listing", operation, "grpc_failure")

		fallbackStart := time.Now()
		result, fallbackErr := httpCall()
		fallbackDuration := time.Since(fallbackStart)

		// Record fallback metrics
		if fallbackErr == nil {
			b.metrics.RecordBridgeRequest("http_fallback", operation, "success", fallbackDuration)
		} else {
			b.metrics.RecordBridgeRequest("http_fallback", operation, "error", fallbackDuration)
			b.metrics.RecordBridgeError("http_fallback", operation, "fallback_failed")
		}

		if fallbackErr != nil {
			return nil, fmt.Errorf("both gRPC and HTTP calls failed - gRPC: %w, HTTP: %v", err, fallbackErr)
		}

		return result, nil
	}

	// Use HTTP/REST service
	start := time.Now()
	result, err := httpCall()
	duration := time.Since(start)

	// Record metrics
	if err == nil {
		b.metrics.RecordBridgeRequest("http", operation, "success", duration)
	} else {
		b.metrics.RecordBridgeRequest("http", operation, "error", duration)
		b.metrics.RecordBridgeError("http", operation, "call_failed")
	}

	if err != nil {
		b.logger.Error("Listing HTTP call failed",
			domain.Field{Key: "operation", Value: operation},
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
		)
	}

	return result, err
}

// Sales Listing Operations

// CreateSalesListing creates a new sales listing with traffic splitting
func (b *ListingServiceBridge) CreateSalesListing(ctx context.Context, req services.CreateSalesListingRequest, listedBy, tenantID domain.ID) (*services.SalesListingResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("CreateSalesListing not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.CreateSalesListing(ctx, req, listedBy, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "create_sales_listing")
	if err != nil {
		return nil, err
	}

	return result.(*services.SalesListingResponse), nil
}

// GetSalesListing retrieves a sales listing by ID with traffic splitting
func (b *ListingServiceBridge) GetSalesListing(ctx context.Context, listingID, userID, tenantID domain.ID) (*services.SalesListingResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("GetSalesListing not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.GetSalesListing(ctx, listingID, userID, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "get_sales_listing")
	if err != nil {
		return nil, err
	}

	return result.(*services.SalesListingResponse), nil
}

// UpdateSalesListing updates an existing sales listing with traffic splitting
func (b *ListingServiceBridge) UpdateSalesListing(ctx context.Context, listingID domain.ID, req services.UpdateSalesListingRequest, userID, tenantID domain.ID) (*services.SalesListingResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("UpdateSalesListing not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.UpdateSalesListing(ctx, listingID, req, userID, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "update_sales_listing")
	if err != nil {
		return nil, err
	}

	return result.(*services.SalesListingResponse), nil
}

// ListActiveSalesListings lists active sales listings with traffic splitting
func (b *ListingServiceBridge) ListActiveSalesListings(ctx context.Context, tenantID domain.ID, limit, offset int) (*services.SalesListingsResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("ListActiveSalesListings not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.ListActiveSalesListings(ctx, tenantID, limit, offset)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "list_active_sales_listings")
	if err != nil {
		return nil, err
	}

	return result.(*services.SalesListingsResponse), nil
}

// SearchSalesListings searches sales listings based on criteria with traffic splitting
func (b *ListingServiceBridge) SearchSalesListings(ctx context.Context, criteria propertyDomain.ListingSearchCriteria) (*services.SalesListingsResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("SearchSalesListings not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.SearchSalesListings(ctx, criteria)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "search_sales_listings")
	if err != nil {
		return nil, err
	}

	return result.(*services.SalesListingsResponse), nil
}

// Rental Listing Operations

// CreateRentalListing creates a new rental listing with traffic splitting
func (b *ListingServiceBridge) CreateRentalListing(ctx context.Context, req services.CreateRentalListingRequest, listedBy, tenantID domain.ID) (*services.RentalListingResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("CreateRentalListing not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.CreateRentalListing(ctx, req, listedBy, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "create_rental_listing")
	if err != nil {
		return nil, err
	}

	return result.(*services.RentalListingResponse), nil
}

// GetRentalListing retrieves a rental listing by ID with traffic splitting
func (b *ListingServiceBridge) GetRentalListing(ctx context.Context, listingID, userID, tenantID domain.ID) (*services.RentalListingResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("GetRentalListing not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.GetRentalListing(ctx, listingID, userID, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "get_rental_listing")
	if err != nil {
		return nil, err
	}

	return result.(*services.RentalListingResponse), nil
}

// UpdateRentalListing updates an existing rental listing with traffic splitting
func (b *ListingServiceBridge) UpdateRentalListing(ctx context.Context, listingID domain.ID, req services.UpdateRentalListingRequest, userID, tenantID domain.ID) (*services.RentalListingResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("UpdateRentalListing not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.UpdateRentalListing(ctx, listingID, req, userID, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "update_rental_listing")
	if err != nil {
		return nil, err
	}

	return result.(*services.RentalListingResponse), nil
}

// ListActiveRentalListings lists active rental listings with traffic splitting
func (b *ListingServiceBridge) ListActiveRentalListings(ctx context.Context, tenantID domain.ID, limit, offset int) (*services.RentalListingsResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("ListActiveRentalListings not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.ListActiveRentalListings(ctx, tenantID, limit, offset)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "list_active_rental_listings")
	if err != nil {
		return nil, err
	}

	return result.(*services.RentalListingsResponse), nil
}

// SearchRentalListings searches rental listings based on criteria with traffic splitting
func (b *ListingServiceBridge) SearchRentalListings(ctx context.Context, criteria propertyDomain.ListingSearchCriteria) (*services.RentalListingsResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("SearchRentalListings not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.SearchRentalListings(ctx, criteria)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "search_rental_listings")
	if err != nil {
		return nil, err
	}

	return result.(*services.RentalListingsResponse), nil
}

// Property Viewing Operations

// ScheduleViewing schedules a property viewing with traffic splitting
func (b *ListingServiceBridge) ScheduleViewing(ctx context.Context, req services.CreateViewingRequest, scheduledBy, tenantID domain.ID) (*services.ViewingResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("ScheduleViewing not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.ScheduleViewing(ctx, req, scheduledBy, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "schedule_viewing")
	if err != nil {
		return nil, err
	}

	return result.(*services.ViewingResponse), nil
}

// GetViewing retrieves a viewing by ID with traffic splitting
func (b *ListingServiceBridge) GetViewing(ctx context.Context, viewingID, userID, tenantID domain.ID) (*services.ViewingResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("GetViewing not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.GetViewing(ctx, viewingID, userID, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "get_viewing")
	if err != nil {
		return nil, err
	}

	return result.(*services.ViewingResponse), nil
}

// ConfirmViewing confirms a property viewing with traffic splitting
func (b *ListingServiceBridge) ConfirmViewing(ctx context.Context, viewingID, userID, tenantID domain.ID) (*services.ViewingResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("ConfirmViewing not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.ConfirmViewing(ctx, viewingID, userID, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "confirm_viewing")
	if err != nil {
		return nil, err
	}

	return result.(*services.ViewingResponse), nil
}

// CompleteViewing marks a viewing as completed with optional rating and feedback
func (b *ListingServiceBridge) CompleteViewing(ctx context.Context, viewingID domain.ID, rating *int, feedback string, userID, tenantID domain.ID) (*services.ViewingResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("CompleteViewing not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.CompleteViewing(ctx, viewingID, rating, feedback, userID, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "complete_viewing")
	if err != nil {
		return nil, err
	}

	return result.(*services.ViewingResponse), nil
}

// CancelViewing cancels a property viewing with traffic splitting
func (b *ListingServiceBridge) CancelViewing(ctx context.Context, viewingID domain.ID, reason string, userID, tenantID domain.ID) (*services.ViewingResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("CancelViewing not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.CancelViewing(ctx, viewingID, reason, userID, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "cancel_viewing")
	if err != nil {
		return nil, err
	}

	return result.(*services.ViewingResponse), nil
}

// ListViewingsByListing lists viewings for a specific listing with traffic splitting
func (b *ListingServiceBridge) ListViewingsByListing(ctx context.Context, listingID, tenantID domain.ID, limit, offset int) (*services.ViewingsResponse, error) {
	grpcCall := func() (interface{}, error) {
		return nil, fmt.Errorf("ListViewingsByListing not implemented in gRPC client")
	}

	httpCall := func() (interface{}, error) {
		return b.httpListingService.ListViewingsByListing(ctx, listingID, tenantID, limit, offset)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "list_viewings_by_listing")
	if err != nil {
		return nil, err
	}

	return result.(*services.ViewingsResponse), nil
}

// GetMetrics returns current traffic split metrics
func (b *ListingServiceBridge) GetMetrics() map[string]interface{} {
	if b.metrics == nil {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"migration_stats": b.metrics.GetMigrationStats(),
		"feature_flags": map[string]interface{}{
			"use_grpc_listing":     b.featureFlags.UseGRPCForListing,
			"grpc_traffic_percent": b.featureFlags.GRPCTrafficPercent,
			"enable_fallback":      b.featureFlags.EnableFallback,
			"grpc_server_enabled":  b.featureFlags.GRPCServerEnabled,
		},
	}
}

// UpdateFeatureFlags updates feature flags at runtime
func (b *ListingServiceBridge) UpdateFeatureFlags(updates map[string]interface{}) {
	b.featureFlags.Update(updates)

	b.logger.Info("Listing service bridge feature flags updated",
		domain.Field{Key: "updates", Value: fmt.Sprintf("%+v", updates)},
	)
}