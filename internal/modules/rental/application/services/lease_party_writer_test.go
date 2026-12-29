package services

import (
	"context"

	rentalDomain "maagi/internal/modules/rental/domain"
)

// memoryLeasePartyWriter keeps the parties the service saves, for the lease service tests.
type memoryLeasePartyWriter struct {
	created []rentalDomain.LeaseParty
	updated []rentalDomain.LeaseParty
}

func (w *memoryLeasePartyWriter) CreateLeaseParty(_ context.Context, p *rentalDomain.LeaseParty) error {
	w.created = append(w.created, *p)
	return nil
}

func (w *memoryLeasePartyWriter) UpdateLeasePartyDetails(_ context.Context, p *rentalDomain.LeaseParty) (bool, error) {
	w.updated = append(w.updated, *p)
	return true, nil
}
