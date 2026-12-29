package modules

import (
	"context"

	"maagi/cmd/api/bootstrap"
	financialServices "maagi/internal/modules/financial/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// leasePropertyAdapter implements the financial module's LeasePropertyReader over the rental module's lease
// repository. The repository is looked up on each call because the rental module registers it after the
// financial module starts.
type leasePropertyAdapter struct {
	app *bootstrap.Application
}

func (a leasePropertyAdapter) LeasePropertyID(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*sharedDomain.ID, error) {
	rentalRepo, ok := bootstrap.GetTypedRepo[rentalDomain.RentalRepository](a.app.RepositoryRegistry, "rental.rental")
	if !ok || rentalRepo == nil {
		return nil, nil
	}
	lease, err := rentalRepo.Leases().GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil || lease == nil || lease.PropertyID.IsEmpty() {
		return nil, err
	}
	id := lease.PropertyID
	return &id, nil
}

var _ financialServices.LeasePropertyReader = leasePropertyAdapter{}
