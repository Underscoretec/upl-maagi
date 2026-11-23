package modules

import (
	"context"

	"maagi/cmd/api/bootstrap"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ownerRevenueAdapter implements propertyServices.OwnerRevenueReader by summing
// the monthly rent of a property owner's ongoing leases. It backs the owner
// "Monthly Revenue" statistic (bug #254), which was previously hardcoded to 0
// in PropertyService.GetPropertyOwnerStats because the property module has no
// lease data of its own.
//
// It resolves the rental lease repository LAZILY from the repository registry
// at call time, so it is immune to module init ordering — the rental module
// starts after the property module, so the repo is not yet registered when the
// property module wires this adapter, but it always is by the time a request
// calls GetPropertyOwnerStats.
type ownerRevenueAdapter struct {
	repos *bootstrap.RepositoryRegistry
}

func newOwnerRevenueAdapter(repos *bootstrap.RepositoryRegistry) *ownerRevenueAdapter {
	return &ownerRevenueAdapter{repos: repos}
}

// MonthlyRentForProperties sums the monthly rent (minor units) of the ongoing
// leases on the given properties. "Ongoing" = status active or expired (an
// expired-but-not-terminated lease continues month-to-month under tacit
// renewal) — the same filter owner_statement_aggregator uses, so the owner
// Property Statistics panel and the owner statement report agree.
//
// Nil-safe: when the rental repository is not resolvable it returns 0 (not an
// error), preserving the pre-fix behaviour rather than failing the whole stats
// call.
func (a *ownerRevenueAdapter) MonthlyRentForProperties(ctx context.Context, tenantID sharedDomain.ID, propertyIDs []sharedDomain.ID) (int64, error) {
	raw := a.repos.Get("rental.rental")
	if raw == nil {
		return 0, nil
	}
	rentalRepo, ok := raw.(rentalDomain.RentalRepository)
	if !ok {
		return 0, nil
	}
	leaseRepo := rentalRepo.Leases()
	if leaseRepo == nil {
		return 0, nil
	}

	var total int64
	for _, pid := range propertyIDs {
		leases, err := leaseRepo.FindByProperty(ctx, pid, tenantID)
		if err != nil {
			return 0, err
		}
		for _, l := range leases {
			if l == nil {
				continue
			}
			if l.Status == rentalDomain.LeaseStatusActive || l.Status == rentalDomain.LeaseStatusExpired {
				total += l.MonthlyRent.Amount
			}
		}
	}
	return total, nil
}
