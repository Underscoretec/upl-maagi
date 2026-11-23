package modules

import (
	"context"

	messagingNotifications "maagi/internal/modules/messaging/infrastructure/notifications"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// leaseRenterReaderAdapter adapts the rental LeaseRepository to messaging's
// consumer-owned LeaseRenterReader port (WS F). The active-lease filtering lives
// here on the wiring side (which may import rental/domain) so the messaging package
// depends only on its own narrow port, not on rental/domain.
type leaseRenterReaderAdapter struct {
	leaseRepo rentalDomain.LeaseRepository
}

// compile-time assertion that the adapter satisfies the consumer port.
var _ messagingNotifications.LeaseRenterReader = (*leaseRenterReaderAdapter)(nil)

func newLeaseRenterReaderAdapter(leaseRepo rentalDomain.LeaseRepository) *leaseRenterReaderAdapter {
	return &leaseRenterReaderAdapter{leaseRepo: leaseRepo}
}

// ActiveRenterIDsForProperty returns the renter IDs of the property's active leases.
func (a *leaseRenterReaderAdapter) ActiveRenterIDsForProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]domain.ID, error) {
	leases, err := a.leaseRepo.FindByProperty(ctx, propertyID, tenantID)
	if err != nil {
		return nil, err
	}
	ids := make([]domain.ID, 0, len(leases))
	for _, lease := range leases {
		if lease.Status == rentalDomain.LeaseStatusActive && !lease.RenterID.IsEmpty() {
			ids = append(ids, *lease.RenterID)
		}
	}
	return ids, nil
}
