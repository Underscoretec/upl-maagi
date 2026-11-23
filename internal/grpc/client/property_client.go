package client

import (
	"context"
	"fmt"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/modules/property/application/services"
	"maagi/internal/shared/domain"
)

// GRPCPropertyServiceClient is a minimal implementation that falls back to HTTP
type GRPCPropertyServiceClient struct {
	logger domain.Logger
}

// NewGRPCPropertyServiceClient creates a new property service client
func NewGRPCPropertyServiceClient(logger domain.Logger) *GRPCPropertyServiceClient {
	return &GRPCPropertyServiceClient{
		logger: logger,
	}
}

// All methods return errors to force fallback to HTTP client
func (c *GRPCPropertyServiceClient) CreateProperty(ctx context.Context, req services.CreatePropertyRequest, createdBy, tenantID domain.ID) (*services.PropertyResponse, error) {
	return nil, fmt.Errorf("gRPC CreateProperty not implemented - using fallback")
}

func (c *GRPCPropertyServiceClient) GetProperty(ctx context.Context, propertyID domain.ID, userID, tenantID domain.ID) (*services.PropertyResponse, error) {
	return nil, fmt.Errorf("gRPC GetProperty not implemented - using fallback")
}

func (c *GRPCPropertyServiceClient) UpdateProperty(ctx context.Context, propertyID domain.ID, req services.UpdatePropertyRequest, userID, tenantID domain.ID) (*services.PropertyResponse, error) {
	return nil, fmt.Errorf("gRPC UpdateProperty not implemented - using fallback")
}

func (c *GRPCPropertyServiceClient) ChangePropertyStatus(ctx context.Context, propertyID domain.ID, status propertyDomain.PropertyStatus, reason string, userID, tenantID domain.ID) (*services.PropertyResponse, error) {
	return nil, fmt.Errorf("gRPC ChangePropertyStatus not implemented - using fallback")
}

func (c *GRPCPropertyServiceClient) TransferOwnership(ctx context.Context, propertyID, newOwnerID domain.ID, reason string, transferredBy, tenantID domain.ID) (*services.PropertyResponse, error) {
	return nil, fmt.Errorf("gRPC TransferOwnership not implemented - using fallback")
}

func (c *GRPCPropertyServiceClient) DeleteProperty(ctx context.Context, propertyID domain.ID, reason string, userID, tenantID domain.ID) error {
	return fmt.Errorf("gRPC DeleteProperty not implemented - using fallback")
}

func (c *GRPCPropertyServiceClient) ListProperties(ctx context.Context, tenantID domain.ID, limit, offset int, statusFilter *propertyDomain.PropertyStatus) (*services.PropertiesResponse, error) {
	return nil, fmt.Errorf("gRPC ListProperties not implemented - using fallback")
}

func (c *GRPCPropertyServiceClient) FindPropertyByCode(ctx context.Context, propertyCode string) (*services.PropertyResponse, error) {
	return nil, fmt.Errorf("gRPC FindPropertyByCode not implemented - using fallback")
}

func (c *GRPCPropertyServiceClient) GeneratePropertyCode(ctx context.Context, tenantID, propertyID domain.ID) (*services.PropertyCodeResponse, error) {
	return nil, fmt.Errorf("gRPC GeneratePropertyCode not implemented - using fallback")
}

func (c *GRPCPropertyServiceClient) ValidatePropertyCode(ctx context.Context, propertyCode string) (*services.PropertyCodeValidationResponse, error) {
	return nil, fmt.Errorf("gRPC ValidatePropertyCode not implemented - using fallback")
}

func (c *GRPCPropertyServiceClient) ListPropertiesByOwner(ctx context.Context, ownerID, tenantID domain.ID, limit, offset int) (*services.PropertiesResponse, error) {
	return nil, fmt.Errorf("gRPC ListPropertiesByOwner not implemented - using fallback")
}

func (c *GRPCPropertyServiceClient) SearchProperties(ctx context.Context, criteria propertyDomain.PropertySearchCriteria) (*services.PropertiesResponse, error) {
	return nil, fmt.Errorf("gRPC SearchProperties not implemented - using fallback")
}

func (c *GRPCPropertyServiceClient) AddDocument(ctx context.Context, propertyID domain.ID, req services.AddDocumentRequest, uploadedBy, tenantID domain.ID) (*services.PropertyResponse, error) {
	return nil, fmt.Errorf("gRPC AddDocument not implemented - using fallback")
}

func (c *GRPCPropertyServiceClient) AddImage(ctx context.Context, propertyID domain.ID, req services.AddImageRequest, uploadedBy, tenantID domain.ID) (*services.PropertyResponse, error) {
	return nil, fmt.Errorf("gRPC AddImage not implemented - using fallback")
}

func (c *GRPCPropertyServiceClient) SetPrimaryImage(ctx context.Context, propertyID, imageID domain.ID, userID, tenantID domain.ID) (*services.PropertyResponse, error) {
	return nil, fmt.Errorf("gRPC SetPrimaryImage not implemented - using fallback")
}

func (c *GRPCPropertyServiceClient) GetPropertyOwnerStats(ctx context.Context, ownerID, tenantID domain.ID) (map[string]interface{}, error) {
	return nil, fmt.Errorf("gRPC GetPropertyOwnerStats not implemented - using fallback")
}