// Package statements adapts the rental module's existing lease + renter
// reads into the shared, party-agnostic statements.Source seam
// (internal/shared/statements). It is a pure read adapter for the LIST/
// summary view: per-lease outstanding comes from the existing
// LeaseArrearsResolver (NOT the full computed ledger — that's
// financial/application/services.RenterAccountStatementReader, used by the
// dedicated account-statement endpoints) — see
// docs/proposals/agency/renter-statements-and-document-culture.md §6 (build
// order step 2, mirroring the owner Source from step 1).
//
// Performance: List() batches its two per-lease reads (renter lookup +
// outstanding computation) into ONE query each — GetByIDs for renters,
// LeaseArrearsResolver.OutstandingForLeases for amounts — instead of the
// original per-lease fan-out, which made the unfiltered GET /api/v1/statements
// load (~283 active leases for a mid-size tenant) issue ~2×N queries. See
// docs/proposals/agency/renter-statements-and-document-culture.md §6 for the
// N+1 write-up.
package statements

import (
	"context"
	"sort"
	"strings"

	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/statements"
)

// RenterStatementSource implements statements.Source over the rental
// module's lease/renter-profile repositories and the LeaseArrearsResolver.
type RenterStatementSource struct {
	leases  rentalDomain.LeaseRepository
	renters rentalDomain.RenterProfileRepository
	arrears *rentalServices.LeaseArrearsResolver
}

// NewRenterStatementSource builds the renter Source adapter. arrears is
// optional — a nil resolver yields AmountDue=0 for every row rather than
// failing the listing.
func NewRenterStatementSource(
	leases rentalDomain.LeaseRepository,
	renters rentalDomain.RenterProfileRepository,
	arrears *rentalServices.LeaseArrearsResolver,
) *RenterStatementSource {
	return &RenterStatementSource{leases: leases, renters: renters, arrears: arrears}
}

// PartyType identifies this source as the renter party type.
func (s *RenterStatementSource) PartyType() statements.PartyType {
	return statements.PartyRenter
}

// List returns one summary row per active lease with a renter attached —
// tenant-wide, or scoped to one renter when f.PartyID is set. Limit/Offset
// are applied in-process (the lease repo's active-lease reads aren't
// themselves paginated).
//
// Both per-lease reads a naive implementation would need (the renter lookup
// and the outstanding computation) are batched across the whole lease set
// FIRST, so this issues ~3 queries total (leases, renters, outstanding)
// instead of ~1+2×N.
func (s *RenterStatementSource) List(ctx context.Context, tenantID sharedDomain.ID, f statements.Filter) (statements.Page, error) {
	var leases []*rentalDomain.Lease
	var err error
	if f.PartyID != nil {
		leases, err = s.leases.FindActiveByRenterID(ctx, *f.PartyID, tenantID)
	} else {
		leases, err = s.leases.FindActiveLeases(ctx, tenantID)
	}
	if err != nil {
		return statements.Page{}, err
	}

	// Drop leases with no renter attached (draft leases) up front, and
	// collect the de-duplicated renter IDs the batch lookup needs.
	valid := make([]*rentalDomain.Lease, 0, len(leases))
	renterIDs := make([]sharedDomain.ID, 0, len(leases))
	seenRenter := make(map[string]bool, len(leases))
	for _, lease := range leases {
		if lease == nil || lease.RenterID == nil || lease.RenterID.IsEmpty() {
			continue
		}
		valid = append(valid, lease)
		rid := *lease.RenterID
		if !seenRenter[rid.String()] {
			seenRenter[rid.String()] = true
			renterIDs = append(renterIDs, rid)
		}
	}

	// Nothing to batch (e.g. every lease was a renter-less draft) — skip the
	// renter/outstanding round trips entirely rather than issuing them with
	// empty ID sets.
	if len(valid) == 0 {
		return statements.Page{Statements: []statements.Statement{}, TotalCount: 0}, nil
	}

	renters, err := s.renters.GetByIDs(ctx, tenantID, renterIDs)
	if err != nil {
		return statements.Page{}, err
	}

	var amounts map[string]sharedDomain.Money
	if s.arrears != nil {
		amounts, err = s.arrears.OutstandingForLeases(ctx, tenantID, valid)
		if err != nil {
			return statements.Page{}, err
		}
	}

	out := make([]statements.Statement, 0, len(valid))
	for _, lease := range valid {
		out = append(out, s.buildStatementFromBatch(lease, renters, amounts))
	}

	// Newest lease first, matching the shared Reader's own merge ordering.
	sort.SliceStable(out, func(i, j int) bool {
		return periodStartUnix(out[i]) > periodStartUnix(out[j])
	})

	// Server-side search (#1): filter on the already-resolved PartyName/
	// PartyCode BEFORE paging, so TotalCount and limit/offset reflect the
	// filtered set. In-adapter (not SQL push-down) is the correct minimal
	// step for now — see statements.Filter.Search.
	out = filterRenterStatementsBySearch(out, f.Search)

	total := int64(len(out))
	out = applyRenterPaging(out, f.Limit, f.Offset)
	return statements.Page{Statements: out, TotalCount: total}, nil
}

// filterRenterStatementsBySearch keeps only statements whose PartyName or
// PartyCode contains search, case-insensitively. An empty/blank search is a
// no-op.
func filterRenterStatementsBySearch(items []statements.Statement, search string) []statements.Statement {
	search = strings.TrimSpace(search)
	if search == "" {
		return items
	}
	needle := strings.ToLower(search)
	out := make([]statements.Statement, 0, len(items))
	for _, item := range items {
		if strings.Contains(strings.ToLower(item.PartyName), needle) ||
			strings.Contains(strings.ToLower(item.PartyCode), needle) {
			out = append(out, item)
		}
	}
	return out
}

// Get fetches one renter statement summary by lease ID. Returns nil, nil when
// the lease does not exist or has no renter attached — same not-found
// convention as the owner adapter (OwnerStatementSource.Get). A single row,
// so the per-lease reads buildStatement makes are the right (and only) shape
// here — List's batching is the one that matters for the N+1 fix.
func (s *RenterStatementSource) Get(ctx context.Context, tenantID, statementID sharedDomain.ID) (*statements.Statement, error) {
	lease, err := s.leases.GetByIDWithTenant(ctx, statementID, tenantID)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			return nil, nil
		}
		return nil, err
	}
	if lease == nil || lease.RenterID == nil || lease.RenterID.IsEmpty() {
		return nil, nil
	}
	stmt, err := s.buildStatement(ctx, tenantID, lease)
	if err != nil {
		return nil, err
	}
	return &stmt, nil
}

// buildStatement projects one lease + its renter into the shared, party-
// agnostic Statement read model, fetching the renter and outstanding amount
// individually. Used only by Get (a single row); List uses
// buildStatementFromBatch against pre-fetched maps instead.
func (s *RenterStatementSource) buildStatement(ctx context.Context, tenantID sharedDomain.ID, lease *rentalDomain.Lease) (statements.Statement, error) {
	renterID := *lease.RenterID

	partyName := ""
	partyCode := ""
	salutation := ""
	if renter, err := s.renters.GetByIDWithTenant(ctx, renterID, tenantID); err == nil && renter != nil {
		partyName = renter.GetFullName()
		salutation = renterSalutation(renter)
		if renter.RenterCode != nil {
			partyCode = *renter.RenterCode
		}
	}

	amountDue := int64(0)
	currency := lease.MonthlyRent.Currency
	if s.arrears != nil {
		outstanding, err := s.arrears.OutstandingForLease(ctx, lease.ID, tenantID)
		if err != nil {
			return statements.Statement{}, err
		}
		amountDue = outstanding.Amount
		if outstanding.Currency != "" {
			currency = outstanding.Currency
		}
	}

	periodStart := lease.StartDate
	return statements.Statement{
		ID:          lease.ID.String(),
		PartyType:   statements.PartyRenter,
		PartyID:     renterID.String(),
		PartyName:   partyName,
		Salutation:  salutation,
		PartyCode:   partyCode,
		PeriodStart: &periodStart,
		Status:      statements.StatusIssued,
		AmountDue:   amountDue,
		Currency:    currency,
	}, nil
}

// buildStatementFromBatch is buildStatement's in-memory counterpart: it
// projects one lease into a Statement using the renter/outstanding maps
// List() already batch-fetched for the whole lease set, making no further
// repository calls.
func (s *RenterStatementSource) buildStatementFromBatch(
	lease *rentalDomain.Lease,
	renters map[string]*rentalDomain.RenterProfile,
	amounts map[string]sharedDomain.Money,
) statements.Statement {
	renterID := *lease.RenterID

	partyName := ""
	partyCode := ""
	salutation := ""
	if renter, ok := renters[renterID.String()]; ok && renter != nil {
		partyName = renter.GetFullName()
		salutation = renterSalutation(renter)
		if renter.RenterCode != nil {
			partyCode = *renter.RenterCode
		}
	}

	amountDue := int64(0)
	currency := lease.MonthlyRent.Currency
	if s.arrears != nil {
		if outstanding, ok := amounts[lease.ID.String()]; ok {
			amountDue = outstanding.Amount
			if outstanding.Currency != "" {
				currency = outstanding.Currency
			}
		}
	}

	periodStart := lease.StartDate
	return statements.Statement{
		ID:          lease.ID.String(),
		PartyType:   statements.PartyRenter,
		PartyID:     renterID.String(),
		PartyName:   partyName,
		Salutation:  salutation,
		PartyCode:   partyCode,
		PeriodStart: &periodStart,
		Status:      statements.StatusIssued,
		AmountDue:   amountDue,
		Currency:    currency,
	}
}

// renterSalutation is the title to print before the renter's name: the
// renter's own when an individual. A company renter's title belongs to its
// contact person, so the company name stands alone.
func renterSalutation(r *rentalDomain.Renter) string {
	if r.Salutation == nil || !r.IsIndividual() {
		return ""
	}
	return *r.Salutation
}

// periodStartUnix yields a sortable key from the statement's period start,
// mirroring the shared Reader's own periodKey helper (unexported there).
func periodStartUnix(s statements.Statement) int64 {
	if s.PeriodStart == nil {
		return 0
	}
	return s.PeriodStart.UnixNano()
}

// applyRenterPaging mirrors the shared Reader's own unexported applyPaging —
// duplicated here (small, pure) so this adapter package doesn't need an
// exported paging helper from internal/shared/statements.
func applyRenterPaging(items []statements.Statement, limit, offset int) []statements.Statement {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(items) {
		return []statements.Statement{}
	}
	items = items[offset:]
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items
}
