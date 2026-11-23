package modules

import (
	"context"
	"fmt"
	"strings"

	maintenanceServices "maagi/internal/modules/maintenance/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	rentalRepos "maagi/internal/modules/rental/infrastructure/repositories"
	"maagi/internal/shared/domain"
)

// renterScopeAdapter implements maintenance's RenterScope port over the rental
// module (renter profile repository + lease reader). It lives in the wiring layer
// so the maintenance module never imports rental.
type renterScopeAdapter struct {
	renters rentalDomain.RenterProfileRepository
	leases  *rentalRepos.RenterLeaseUnitReader
}

var _ maintenanceServices.RenterScope = (*renterScopeAdapter)(nil)

func newRenterScopeAdapter(renters rentalDomain.RenterProfileRepository, leases *rentalRepos.RenterLeaseUnitReader) *renterScopeAdapter {
	return &renterScopeAdapter{renters: renters, leases: leases}
}

// ResolveRenter maps the authenticated user to their renter profile.
func (a *renterScopeAdapter) ResolveRenter(ctx context.Context, tenantID, userID domain.ID) (*maintenanceServices.RenterIdentity, error) {
	profile, err := a.renters.GetByUserID(ctx, userID, tenantID)
	if err != nil {
		if domain.IsNotFoundError(err) {
			return nil, maintenanceServices.ErrRenterNotLinked
		}
		return nil, fmt.Errorf("failed to resolve renter profile: %w", err)
	}
	if profile == nil {
		return nil, maintenanceServices.ErrRenterNotLinked
	}
	name := strings.TrimSpace(profile.FullName)
	if name == "" {
		var parts []string
		if profile.FirstName != nil {
			parts = append(parts, *profile.FirstName)
		}
		if profile.LastName != nil {
			parts = append(parts, *profile.LastName)
		}
		name = strings.TrimSpace(strings.Join(parts, " "))
	}
	phone := profile.Phone
	if phone == "" {
		phone = profile.PhoneNumber
	}
	return &maintenanceServices.RenterIdentity{ProfileID: profile.ID, Name: name, Email: profile.Email, Phone: phone}, nil
}

// LeaseUnits returns the renter's active and pending leases.
func (a *renterScopeAdapter) LeaseUnits(ctx context.Context, tenantID, renterProfileID domain.ID) ([]maintenanceServices.RenterLeaseUnit, error) {
	rows, err := a.leases.ListActiveAndPending(ctx, tenantID, renterProfileID)
	if err != nil {
		return nil, err
	}
	out := make([]maintenanceServices.RenterLeaseUnit, 0, len(rows))
	for _, r := range rows {
		out = append(out, maintenanceServices.RenterLeaseUnit{
			LeaseID: r.LeaseID, PropertyID: r.PropertyID, UnitID: r.UnitID, Status: r.Status,
		})
	}
	return out, nil
}
