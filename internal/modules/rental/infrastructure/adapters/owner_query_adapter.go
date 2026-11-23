package adapters

import (
	"context"
	"fmt"

	ownerInterfaces "maagi/internal/modules/owner/application/interfaces"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// OwnerQueryAdapter implements the owner module's RentalQueryServiceInterface by wrapping
// the rental module's existing repositories. It exposes only the narrow subset
// of lease and renter data that the owner module needs, keeping the cross-module
// dependency to a minimum and the coupling direction correct (owner → adapter,
// not owner → rental internals).
type OwnerQueryAdapter struct {
	leaseRepo  rentalDomain.LeaseRepository
	renterRepo rentalDomain.RenterProfileRepository
}

// NewOwnerQueryAdapter creates a new OwnerQueryAdapter.
func NewOwnerQueryAdapter(
	leaseRepo rentalDomain.LeaseRepository,
	renterRepo rentalDomain.RenterProfileRepository,
) *OwnerQueryAdapter {
	return &OwnerQueryAdapter{
		leaseRepo:  leaseRepo,
		renterRepo: renterRepo,
	}
}

// Verify the adapter satisfies the interface at compile time.
var _ ownerInterfaces.RentalQueryServiceInterface = (*OwnerQueryAdapter)(nil)

// GetLeaseByID returns the lease details needed by the owner module, mapped into
// the owner-owned LeaseInfo DTO. An error is returned if the lease does not exist
// or does not belong to the given tenant.
func (a *OwnerQueryAdapter) GetLeaseByID(
	ctx context.Context,
	leaseID, tenantID domain.ID,
) (*ownerInterfaces.LeaseInfo, error) {
	lease, err := a.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("owner query adapter: get lease %s: %w", leaseID, err)
	}

	info := &ownerInterfaces.LeaseInfo{
		LeaseID:     lease.ID,
		PropertyID:  lease.PropertyID,
		MonthlyRent: lease.MonthlyRent,
		Status:      string(lease.Status),
	}

	// RenterID is nullable on draft leases; default to zero value when absent.
	if lease.RenterID != nil {
		info.RenterID = *lease.RenterID
	}

	return info, nil
}

// GetRenterName returns the display name for the renter identified by renterID
// within the given tenant. The name is sourced from RenterProfile.GetFullName().
func (a *OwnerQueryAdapter) GetRenterName(
	ctx context.Context,
	renterID, tenantID domain.ID,
) (string, error) {
	profile, err := a.renterRepo.GetByIDWithTenant(ctx, renterID, tenantID)
	if err != nil {
		return "", fmt.Errorf("owner query adapter: get renter %s: %w", renterID, err)
	}

	return profile.GetFullName(), nil
}
