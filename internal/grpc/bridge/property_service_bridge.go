package bridge

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/grpc/client"
	"maagi/internal/grpc/metrics"
	"maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/modules/property/presentation/handlers"
	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
)

// PropertyServiceBridge implements traffic splitting between HTTP/REST and gRPC Property services
type PropertyServiceBridge struct {
	// Legacy HTTP/REST service
	httpPropertyService handlers.PropertyServiceInterface

	// gRPC client
	grpcPropertyClient *client.GRPCPropertyServiceClient

	// Configuration
	featureFlags *config.FeatureFlags
	logger       domain.Logger

	// Metrics
	metrics *metrics.GRPCMetrics
}

// NewPropertyServiceBridge creates a new property service bridge
func NewPropertyServiceBridge(
	httpPropertyService handlers.PropertyServiceInterface,
	grpcPropertyClient *client.GRPCPropertyServiceClient,
	featureFlags *config.FeatureFlags,
	logger domain.Logger,
	metrics *metrics.GRPCMetrics,
) *PropertyServiceBridge {
	return &PropertyServiceBridge{
		httpPropertyService: httpPropertyService,
		grpcPropertyClient:  grpcPropertyClient,
		featureFlags:        featureFlags,
		logger:              logger,
		metrics:             metrics,
	}
}

// shouldUseGRPC determines whether to use gRPC based on feature flags and traffic splitting
func (b *PropertyServiceBridge) shouldUseGRPC(requestID string) bool {
	if b.featureFlags == nil {
		return false
	}

	// Check if Property gRPC is enabled
	if !b.featureFlags.UseGRPCForProperty {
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
func (b *PropertyServiceBridge) generateRequestID(ctx context.Context, operation string) string {
	return fmt.Sprintf("%s_%d", operation, time.Now().UnixNano())
}

// withFallback wraps gRPC calls with fallback to HTTP/REST on failure
func (b *PropertyServiceBridge) withFallback(ctx context.Context, grpcCall func() (interface{}, error), httpCall func() (interface{}, error), operation string) (interface{}, error) {
	requestID := b.generateRequestID(ctx, operation)

	// Determine which service to use
	useGRPC := b.shouldUseGRPC(requestID)

	b.logger.Debug("Property service routing decision",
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
			b.logger.Debug("Property gRPC call succeeded",
				domain.Field{Key: "operation", Value: operation},
				domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
			)
			return result, nil
		}

		// gRPC failed - record failure and check fallback
		b.metrics.RecordBridgeRequest("grpc", operation, "error", duration)
		b.metrics.RecordBridgeError("grpc", operation, "call_failed")
		b.logger.Warn("Property gRPC call failed, checking fallback",
			domain.Field{Key: "operation", Value: operation},
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
		)

		// Only fallback if enabled
		if !b.featureFlags.EnableFallback {
			return nil, fmt.Errorf("gRPC call failed and fallback disabled: %w", err)
		}

		// Fallback to HTTP/REST
		b.logger.Info("Falling back to HTTP Property service",
			domain.Field{Key: "operation", Value: operation},
			domain.Field{Key: "grpc_error", Value: err.Error()},
		)

		b.metrics.RecordFallback("property", operation, "grpc_failure")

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
		b.logger.Error("Property HTTP call failed",
			domain.Field{Key: "operation", Value: operation},
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
		)
	}

	return result, err
}

// Property CRUD Operations

// CreateProperty creates a new property with traffic splitting
func (b *PropertyServiceBridge) CreateProperty(ctx context.Context, req services.CreatePropertyRequest, createdBy, tenantID domain.ID) (*services.PropertyResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcPropertyClient.CreateProperty(ctx, req, createdBy, tenantID)
	}

	httpCall := func() (interface{}, error) {
		return b.httpPropertyService.CreateProperty(ctx, req, createdBy, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "create_property")
	if err != nil {
		return nil, err
	}

	return result.(*services.PropertyResponse), nil
}

// GetProperty retrieves a property by ID with traffic splitting
func (b *PropertyServiceBridge) GetProperty(ctx context.Context, propertyID, userID, tenantID domain.ID) (*services.PropertyResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcPropertyClient.GetProperty(ctx, propertyID, userID, tenantID)
	}

	httpCall := func() (interface{}, error) {
		return b.httpPropertyService.GetProperty(ctx, propertyID, userID, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "get_property")
	if err != nil {
		return nil, err
	}

	return result.(*services.PropertyResponse), nil
}

// UpdateProperty updates an existing property with traffic splitting
func (b *PropertyServiceBridge) UpdateProperty(ctx context.Context, propertyID domain.ID, req services.UpdatePropertyRequest, userID, tenantID domain.ID) (*services.PropertyResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcPropertyClient.UpdateProperty(ctx, propertyID, req, userID, tenantID)
	}

	httpCall := func() (interface{}, error) {
		return b.httpPropertyService.UpdateProperty(ctx, propertyID, req, userID, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "update_property")
	if err != nil {
		return nil, err
	}

	return result.(*services.PropertyResponse), nil
}

// ChangePropertyStatus changes the status of a property with traffic splitting
func (b *PropertyServiceBridge) ChangePropertyStatus(ctx context.Context, propertyID domain.ID, status propertyDomain.PropertyStatus, reason string, userID, tenantID domain.ID) (*services.PropertyResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcPropertyClient.ChangePropertyStatus(ctx, propertyID, status, reason, userID, tenantID)
	}

	httpCall := func() (interface{}, error) {
		return b.httpPropertyService.ChangePropertyStatus(ctx, propertyID, status, reason, userID, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "change_property_status")
	if err != nil {
		return nil, err
	}

	return result.(*services.PropertyResponse), nil
}

// TransferOwnership transfers property ownership with traffic splitting
func (b *PropertyServiceBridge) TransferOwnership(ctx context.Context, propertyID, newOwnerID domain.ID, reason string, transferredBy, tenantID domain.ID) (*services.PropertyResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcPropertyClient.TransferOwnership(ctx, propertyID, newOwnerID, reason, transferredBy, tenantID)
	}

	httpCall := func() (interface{}, error) {
		return b.httpPropertyService.TransferOwnership(ctx, propertyID, newOwnerID, reason, transferredBy, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "transfer_ownership")
	if err != nil {
		return nil, err
	}

	return result.(*services.PropertyResponse), nil
}

// DeleteProperty soft deletes a property with traffic splitting
func (b *PropertyServiceBridge) DeleteProperty(ctx context.Context, propertyID domain.ID, reason string, userID, tenantID domain.ID) error {
	grpcCall := func() (interface{}, error) {
		return nil, b.grpcPropertyClient.DeleteProperty(ctx, propertyID, reason, userID, tenantID)
	}

	httpCall := func() (interface{}, error) {
		return nil, b.httpPropertyService.DeleteProperty(ctx, propertyID, reason, userID, tenantID)
	}

	_, err := b.withFallback(ctx, grpcCall, httpCall, "delete_property")
	return err
}

// FindPropertyByCode finds a property by its code with traffic splitting
func (b *PropertyServiceBridge) FindPropertyByCode(ctx context.Context, propertyCode string) (*services.PropertyResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcPropertyClient.FindPropertyByCode(ctx, propertyCode)
	}

	httpCall := func() (interface{}, error) {
		return b.httpPropertyService.FindPropertyByCode(ctx, propertyCode)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "find_property_by_code")
	if err != nil {
		return nil, err
	}

	return result.(*services.PropertyResponse), nil
}

// GeneratePropertyCode generates a unique property code with traffic splitting
func (b *PropertyServiceBridge) GeneratePropertyCode(ctx context.Context, tenantID, propertyID domain.ID) (*services.PropertyCodeResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcPropertyClient.GeneratePropertyCode(ctx, tenantID, propertyID)
	}

	httpCall := func() (interface{}, error) {
		return b.httpPropertyService.GeneratePropertyCode(ctx, tenantID, propertyID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "generate_property_code")
	if err != nil {
		return nil, err
	}

	return result.(*services.PropertyCodeResponse), nil
}

// ValidatePropertyCode validates a property code with traffic splitting
func (b *PropertyServiceBridge) ValidatePropertyCode(ctx context.Context, propertyCode string) (*services.PropertyCodeValidationResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcPropertyClient.ValidatePropertyCode(ctx, propertyCode)
	}

	httpCall := func() (interface{}, error) {
		return b.httpPropertyService.ValidatePropertyCode(ctx, propertyCode)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "validate_property_code")
	if err != nil {
		return nil, err
	}

	return result.(*services.PropertyCodeValidationResponse), nil
}

// Property Listing Operations

// ListProperties lists properties with pagination and filtering using traffic splitting
func (b *PropertyServiceBridge) ListProperties(ctx context.Context, tenantID domain.ID, limit, offset int, statusFilter *propertyDomain.PropertyStatus, hasActiveEngagementType *string, hasAvailableUnit *bool) (*services.PropertiesResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcPropertyClient.ListProperties(ctx, tenantID, limit, offset, statusFilter)
	}

	httpCall := func() (interface{}, error) {
		return b.httpPropertyService.ListProperties(ctx, tenantID, limit, offset, statusFilter, hasActiveEngagementType, hasAvailableUnit)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "list_properties")
	if err != nil {
		return nil, err
	}

	return result.(*services.PropertiesResponse), nil
}

// ListPropertiesByOwner lists properties for a specific owner with traffic splitting
func (b *PropertyServiceBridge) ListPropertiesByOwner(ctx context.Context, ownerID, tenantID domain.ID, limit, offset int) (*services.PropertiesResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcPropertyClient.ListPropertiesByOwner(ctx, ownerID, tenantID, limit, offset)
	}

	httpCall := func() (interface{}, error) {
		return b.httpPropertyService.ListPropertiesByOwner(ctx, ownerID, tenantID, limit, offset)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "list_properties_by_owner")
	if err != nil {
		return nil, err
	}

	return result.(*services.PropertiesResponse), nil
}

// SearchProperties searches properties based on criteria with traffic splitting
func (b *PropertyServiceBridge) SearchProperties(ctx context.Context, criteria propertyDomain.PropertySearchCriteria) (*services.PropertiesResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcPropertyClient.SearchProperties(ctx, criteria)
	}

	httpCall := func() (interface{}, error) {
		return b.httpPropertyService.SearchProperties(ctx, criteria)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "search_properties")
	if err != nil {
		return nil, err
	}

	return result.(*services.PropertiesResponse), nil
}

// Property Media Operations

// AddDocument adds a document to a property with traffic splitting
func (b *PropertyServiceBridge) AddDocument(ctx context.Context, propertyID domain.ID, req services.AddDocumentRequest, uploadedBy, tenantID domain.ID) (*services.PropertyResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcPropertyClient.AddDocument(ctx, propertyID, req, uploadedBy, tenantID)
	}

	httpCall := func() (interface{}, error) {
		return b.httpPropertyService.AddDocument(ctx, propertyID, req, uploadedBy, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "add_document")
	if err != nil {
		return nil, err
	}

	return result.(*services.PropertyResponse), nil
}

// AddImage adds an image to a property with traffic splitting
func (b *PropertyServiceBridge) AddImage(ctx context.Context, propertyID domain.ID, req services.AddImageRequest, uploadedBy, tenantID domain.ID) (*services.PropertyResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcPropertyClient.AddImage(ctx, propertyID, req, uploadedBy, tenantID)
	}

	httpCall := func() (interface{}, error) {
		return b.httpPropertyService.AddImage(ctx, propertyID, req, uploadedBy, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "add_image")
	if err != nil {
		return nil, err
	}

	return result.(*services.PropertyResponse), nil
}

// SetPrimaryImage sets an image as the primary image with traffic splitting
func (b *PropertyServiceBridge) SetPrimaryImage(ctx context.Context, propertyID, imageID domain.ID, userID, tenantID domain.ID) (*services.PropertyResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcPropertyClient.SetPrimaryImage(ctx, propertyID, imageID, userID, tenantID)
	}

	httpCall := func() (interface{}, error) {
		return b.httpPropertyService.SetPrimaryImage(ctx, propertyID, imageID, userID, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "set_primary_image")
	if err != nil {
		return nil, err
	}

	return result.(*services.PropertyResponse), nil
}

// GetPropertyOwnerStats returns statistics for a property owner with traffic splitting
func (b *PropertyServiceBridge) GetPropertyOwnerStats(ctx context.Context, ownerID, tenantID domain.ID) (map[string]interface{}, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcPropertyClient.GetPropertyOwnerStats(ctx, ownerID, tenantID)
	}

	httpCall := func() (interface{}, error) {
		return b.httpPropertyService.GetPropertyOwnerStats(ctx, ownerID, tenantID)
	}

	result, err := b.withFallback(ctx, grpcCall, httpCall, "get_property_owner_stats")
	if err != nil {
		return nil, err
	}

	return result.(map[string]interface{}), nil
}

// GetMetrics returns current traffic split metrics
func (b *PropertyServiceBridge) GetMetrics() map[string]interface{} {
	if b.metrics == nil {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"migration_stats": b.metrics.GetMigrationStats(),
		"feature_flags": map[string]interface{}{
			"use_grpc_property":    b.featureFlags.UseGRPCForProperty,
			"grpc_traffic_percent": b.featureFlags.GRPCTrafficPercent,
			"enable_fallback":      b.featureFlags.EnableFallback,
			"grpc_server_enabled":  b.featureFlags.GRPCServerEnabled,
		},
	}
}

// UpdateFeatureFlags updates feature flags at runtime
func (b *PropertyServiceBridge) UpdateFeatureFlags(updates map[string]interface{}) {
	b.featureFlags.Update(updates)

	b.logger.Info("Property service bridge feature flags updated",
		domain.Field{Key: "updates", Value: fmt.Sprintf("%+v", updates)},
	)
}