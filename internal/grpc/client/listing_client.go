package client

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
)

// GRPCListingServiceClient is a minimal implementation that falls back to HTTP
type GRPCListingServiceClient struct {
	logger domain.Logger
}

// NewGRPCListingServiceClient creates a new listing service client
func NewGRPCListingServiceClient(logger domain.Logger) *GRPCListingServiceClient {
	return &GRPCListingServiceClient{
		logger: logger,
	}
}

// Minimal interface that returns errors to force fallback to HTTP client
func (c *GRPCListingServiceClient) CreateListing(ctx context.Context, req interface{}) (interface{}, error) {
	return nil, fmt.Errorf("gRPC CreateListing not implemented - using fallback")
}

func (c *GRPCListingServiceClient) GetListing(ctx context.Context, listingID domain.ID, userID, tenantID domain.ID) (interface{}, error) {
	return nil, fmt.Errorf("gRPC GetListing not implemented - using fallback")
}

func (c *GRPCListingServiceClient) UpdateListing(ctx context.Context, listingID domain.ID, req interface{}, userID, tenantID domain.ID) (interface{}, error) {
	return nil, fmt.Errorf("gRPC UpdateListing not implemented - using fallback")
}

func (c *GRPCListingServiceClient) DeleteListing(ctx context.Context, listingID domain.ID, userID, tenantID domain.ID) error {
	return fmt.Errorf("gRPC DeleteListing not implemented - using fallback")
}

func (c *GRPCListingServiceClient) ListListings(ctx context.Context, tenantID domain.ID, limit, offset int) (interface{}, error) {
	return nil, fmt.Errorf("gRPC ListListings not implemented - using fallback")
}

func (c *GRPCListingServiceClient) SearchListings(ctx context.Context, criteria map[string]interface{}) (interface{}, error) {
	return nil, fmt.Errorf("gRPC SearchListings not implemented - using fallback")
}