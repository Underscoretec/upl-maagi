package interfaces

import (
	"context"

	"maagi/internal/shared/domain"
)

// RentalQueryServiceInterface provides read-only access to rental data for the owner module.
// This follows the cross-module interface pattern — the owner module defines what it needs,
// and the rental module provides an adapter implementation.
type RentalQueryServiceInterface interface {
	// GetLeaseByID returns lease details needed for owner income recording.
	GetLeaseByID(ctx context.Context, leaseID, tenantID domain.ID) (*LeaseInfo, error)

	// GetRenterName returns the display name for a renter.
	GetRenterName(ctx context.Context, renterID, tenantID domain.ID) (string, error)
}

// LeaseInfo contains the subset of lease data needed by the owner module.
type LeaseInfo struct {
	LeaseID     domain.ID
	PropertyID  domain.ID
	RenterID    domain.ID
	MonthlyRent domain.Money
	Status      string
}
