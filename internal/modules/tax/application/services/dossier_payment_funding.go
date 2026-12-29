package services

import (
	"context"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// dossier_payment_funding.go — property tax redesign P0.4b: how each instalment can be paid from its owner's tax
// reserve, for the Pay tax dialog (GET /tax/obligations) and the tax file.

// OwnerReserveReader reads owners' tax reserves from the ledger (implemented in bootstrap over the financial
// module). An owner without an account holds no reserve.
type OwnerReserveReader interface {
	ReservedForOwners(ctx context.Context, tenantID sharedDomain.ID, ownerIDs []sharedDomain.ID) (map[sharedDomain.ID]int64, error)
}

// WithPaymentFunding wires the allocations (what payments not yet sent hold) and the owners' reserves. Without
// them the funding fields stay at zero and the tax file lists no payments.
func (s *DossierService) WithPaymentFunding(allocations interfaces.TaxPaymentAllocationRepository, reserves OwnerReserveReader) *DossierService {
	s.allocations, s.reserves = allocations, reserves
	return s
}

// payableOf is what is left to allocate on an instalment: what it still owes less what open payments hold.
func payableOf(outstanding, allocated int64) int64 {
	if p := outstanding - allocated; p > 0 {
		return p
	}
	return 0
}

// addPaymentFunding maps each row's accounting post to the country pack's code and fills the owner's reserve, the
// part of it held by open payments and the proposed split: rows are taken in list order (past years first, then
// by due date, on the Pay tax list), each up to what it still lets allocate, until the owner's free reserve is
// used. The rest is the shortfall.
func (s *DossierService) addPaymentFunding(ctx context.Context, tenantID sharedDomain.ID, countryCode string, rows []ObligationResponse) error {
	for i := range rows {
		rows[i].AccountingPost = domain.PackAccountingPost(countryCode, rows[i].AccountingPost)
	}
	if len(rows) == 0 || s.allocations == nil || s.reserves == nil {
		for i := range rows {
			rows[i].Shortfall = rows[i].Payable
		}
		return nil
	}
	seen := map[sharedDomain.ID]bool{}
	var owners []sharedDomain.ID
	for _, r := range rows {
		if !seen[r.Taxpayer.OwnerID] {
			seen[r.Taxpayer.OwnerID] = true
			owners = append(owners, r.Taxpayer.OwnerID)
		}
	}
	reserved, err := s.reserves.ReservedForOwners(ctx, tenantID, owners)
	if err != nil {
		return err
	}
	committed, err := s.allocations.PlannedFromReserve(ctx, tenantID, nil, owners)
	if err != nil {
		return err
	}
	free := make(map[sharedDomain.ID]int64, len(owners))
	for _, o := range owners {
		free[o] = reserved[o] - committed[o]
		if free[o] < 0 {
			free[o] = 0
		}
	}
	for i := range rows {
		r := &rows[i]
		o := r.Taxpayer.OwnerID
		cur := r.Amount.Currency
		proposed := r.Payable.Amount
		if proposed > free[o] {
			proposed = free[o]
		}
		free[o] -= proposed
		r.ReserveAvailable = sharedDomain.Money{Amount: reserved[o], Currency: cur}
		r.ReserveCommitted = sharedDomain.Money{Amount: committed[o], Currency: cur}
		r.ProposedFromReserve = sharedDomain.Money{Amount: proposed, Currency: cur}
		r.Shortfall = sharedDomain.Money{Amount: r.Payable.Amount - proposed, Currency: cur}
	}
	return nil
}
