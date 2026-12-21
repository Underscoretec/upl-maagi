package services

// IF-1 — Invoice <-> Ledger Reconciliation Check (read-only).
//
// docs/proposals/agency/financial/invoice/09-invoice-ledger-reconciliation.md
// docs/proposals/agency/financial/invoice/10-target-accounting-model.md
// docs/BACKLOG.md §A IF-1
//
// Proves the invoice-derived balance reproduces the renter_accounts ledger
// balance, per lease, so the invoice_generation_enabled flag can later be
// flipped ON (IF-6) and the schedule feeder eventually retired (IF-9).
//
// The RENTER slice (accrual) compares renter_accounts.Balance against the
// invoice-derived outstanding (Σ billed rent invoice total − allocations).
//
// The OWNER + AGENCY slices (IF-1b, cash-basis) are added by
// WithOwnerAgencySlices. Because those legs post per settlement allocation on
// the rent portion (not at issue), they can't be compared against a whole
// account balance (owner/agency accounts are cross-lease P&L). Instead, per
// lease, the expected split is re-derived from each allocation (owner =
// rentPortion − commission, agency = commission) and compared against the legs
// actually posted for those allocations (Σ ledger entries by source_type +
// source_id), isolating the invoice-first rent slice from all other ledger
// activity.
//
// Read-only by construction: every dependency here is a narrow, read-only
// port (Reconciliation*Reader below) rather than the full
// domain.*Repository — none of them expose a Create/Update/Delete method, so
// this service has no way to write to renter_accounts, invoices,
// payment_allocations, or renter_credit_entries even by mistake.

import (
	"context"
	"fmt"
	"sort"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// defaultReconciliationPageSize bounds a tenant-wide sweep (no LeaseID filter)
// when the caller doesn't specify one.
const defaultReconciliationPageSize = 500

// ---------------------------------------------------------------------------
// Read-only ports
// ---------------------------------------------------------------------------

// ReconciliationRenterAccountReader is the narrow read-only slice of
// domain.RenterAccountRepository this service needs.
type ReconciliationRenterAccountReader interface {
	GetByLeaseID(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*domain.RenterAccount, error)
	FindAll(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error)
}

// ReconciliationInvoiceReader is the narrow read-only port for listing a
// lease's invoices. Satisfied structurally by
// *repositories.InvoiceRepository's GetByLease helper (infra layer) — that
// method is intentionally NOT added to the domain.InvoiceRepository contract
// so it doesn't ripple through every existing mock of that interface.
type ReconciliationInvoiceReader interface {
	GetByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*domain.Invoice, error)
}

// ReconciliationAllocationReader is the narrow read-only slice of
// domain.PaymentAllocationRepository this service needs. SumByInvoice backs the
// renter slice; FindByInvoice backs the owner/agency slices (IF-1b), which need
// each allocation's amount to re-derive the cash-basis rent portion.
type ReconciliationAllocationReader interface {
	SumByInvoice(ctx context.Context, invoiceID sharedDomain.ID) (sharedDomain.Money, error)
	FindByInvoice(ctx context.Context, invoiceID sharedDomain.ID) ([]domain.PaymentAllocation, error)
}

// ReconciliationOwnerAccountReader is the narrow read-only port the owner/agency
// slices need: the owner's commission rate (to re-derive the split) and the
// owner account itself. Satisfied by *repositories.OwnerAccountRepository.
type ReconciliationOwnerAccountReader interface {
	GetByOwnerID(ctx context.Context, ownerID, tenantID sharedDomain.ID) (*domain.OwnerAccount, error)
}

// ReconciliationLedgerReader reads back the owner/agency legs actually posted
// for a settlement allocation (source_id = allocation id), independently of the
// account balances the projector maintains. Satisfied by
// *repositories.LedgerRepository.
type ReconciliationLedgerReader interface {
	SumBySource(ctx context.Context, sourceType string, sourceID, tenantID sharedDomain.ID) (sharedDomain.Money, error)
}

// ReconciliationCreditReader is the narrow read-only slice of
// domain.RenterCreditRepository this service needs.
type ReconciliationCreditReader interface {
	BalanceByClient(ctx context.Context, tenantID, clientID sharedDomain.ID) (sharedDomain.Money, error)
}

// ---------------------------------------------------------------------------
// Result shape
// ---------------------------------------------------------------------------

// ReconciliationStatus classifies a single lease's renter-AR reconciliation.
type ReconciliationStatus string

const (
	// ReconciliationMatch: ledger balance == invoice outstanding (delta 0,
	// same currency).
	ReconciliationMatch ReconciliationStatus = "match"
	// ReconciliationMismatch: the lease has at least one billed rent invoice
	// and the delta is non-zero (or the currencies disagree).
	ReconciliationMismatch ReconciliationStatus = "mismatch"
	// ReconciliationNoInvoice: the lease has no billed rent invoices yet
	// (expected today, flag OFF — coverage grows as IF-4/IF-6 land).
	ReconciliationNoInvoice ReconciliationStatus = "no_invoice"
)

// ReconciliationRow is one lease's renter-AR reconciliation result.
type ReconciliationRow struct {
	LeaseID          sharedDomain.ID `json:"lease_id"`
	RenterAccountID  sharedDomain.ID `json:"renter_account_id"`
	RenterName       string          `json:"renter_name,omitempty"`
	RenterSalutation string          `json:"renter_salutation,omitempty"`

	// LedgerBalance is renter_accounts.Balance (positive = renter owes),
	// maintained by LedgerProjector — the accounting side.
	LedgerBalance sharedDomain.Money `json:"ledger_balance"`

	// InvoiceOutstanding = Σ over the lease's billed RENT invoices of
	// (invoice.TotalAmount - allocations.SumByInvoice(invoice.ID)).
	InvoiceOutstanding sharedDomain.Money `json:"invoice_outstanding"`

	// CreditBalance is informational only (overpayment held separately in
	// renter_credit_entries) — it is reported alongside but NOT subtracted
	// from Delta.
	CreditBalance sharedDomain.Money `json:"credit_balance"`

	// Delta = LedgerBalance.Amount - InvoiceOutstanding.Amount, in minor
	// units. Computed even when currencies disagree (Status is still forced
	// to mismatch in that case) so the raw numbers are always visible.
	Delta int64 `json:"delta"`

	Status ReconciliationStatus `json:"status"`

	// Owner + Agency are the cash-basis rent-collection slices (IF-1b),
	// populated only when the owner/agency readers are wired. nil = not
	// computed (renter-only reconciliation).
	Owner  *AccountSliceReconciliation `json:"owner,omitempty"`
	Agency *AccountSliceReconciliation `json:"agency,omitempty"`
}

// AccountSliceReconciliation is one lease's reconciliation for the owner or
// agency rent slice (IF-1b). The invoice-first owner/agency legs are cash-basis
// (posted per settlement allocation, on the rent portion), so LedgerPosted is
// the Σ of the legs actually written to the ledger for this lease's allocations
// (read by source), and Expected is an independent re-derivation from those
// allocations (owner = Σ rentPortion−commission, agency = Σ commission). A
// delta means a leg was missed, double-posted, or computed differently.
type AccountSliceReconciliation struct {
	LedgerPosted sharedDomain.Money   `json:"ledger_posted"`
	Expected     sharedDomain.Money   `json:"expected"`
	Delta        int64                `json:"delta"`
	Status       ReconciliationStatus `json:"status"`
}

// ReconciliationSummary rolls up the per-lease rows. The Matched/Mismatched/
// NoInvoice/TotalAbsDelta counters cover the renter slice; the Owner* / Agency*
// counters (IF-1b) cover the cash-basis rent slices when wired.
type ReconciliationSummary struct {
	Matched       int   `json:"matched"`
	Mismatched    int   `json:"mismatched"`
	NoInvoice     int   `json:"no_invoice"`
	TotalAbsDelta int64 `json:"total_abs_delta"`

	OwnerMatched     int `json:"owner_matched,omitempty"`
	OwnerMismatched  int `json:"owner_mismatched,omitempty"`
	AgencyMatched    int `json:"agency_matched,omitempty"`
	AgencyMismatched int `json:"agency_mismatched,omitempty"`
}

// ReconciliationResult is the full report returned by Reconcile.
type ReconciliationResult struct {
	Rows    []ReconciliationRow   `json:"rows"`
	Summary ReconciliationSummary `json:"summary"`
}

// ReconciliationFilter scopes a Reconcile call.
type ReconciliationFilter struct {
	// LeaseID, when set, reconciles a single lease.
	LeaseID *sharedDomain.ID
	// Limit > 0 fetches exactly one page (explicit pagination, from Offset).
	// Limit <= 0 (the default) sweeps EVERY renter account for the tenant, so
	// the Summary always covers the whole tenant — never just the first page.
	Limit  int
	Offset int
	// SummaryOnly computes the tenant-wide Summary but omits the per-lease Rows
	// from the result (avoids a multi-thousand-row payload when the caller only
	// wants the counts). The full sweep still runs.
	SummaryOnly bool
}

// ---------------------------------------------------------------------------
// Service
// ---------------------------------------------------------------------------

// InvoiceLedgerReconciliationService is a read-only reconciliation harness
// (IF-1). It never writes to any repository — see the read-only-by-port-shape
// note at the top of this file.
type InvoiceLedgerReconciliationService struct {
	renterAccounts ReconciliationRenterAccountReader
	invoices       ReconciliationInvoiceReader
	allocations    ReconciliationAllocationReader
	credits        ReconciliationCreditReader

	// owners + ledger back the owner/agency slices (IF-1b). Both nil = renter-
	// only reconciliation (back-compat); both set via WithOwnerAgencySlices.
	owners ReconciliationOwnerAccountReader
	ledger ReconciliationLedgerReader

	// engagementReader + commissionResolver let the expected-commission re-derivation
	// use the EXACT same resolution as the poster (resolveRentCommission) — the
	// per-property engagement rate (#1171) and any authored commission_rules rule —
	// so expected and posted never diverge (commission-resolution.md §14). Both
	// nil-safe: unwired → the owner-account rate (prior behaviour).
	engagementReader   ActiveRentalEngagementReader
	commissionResolver *CommissionResolver

	// sweepPageSize is the internal page size for the full-tenant sweep
	// (0 → defaultReconciliationPageSize). Overridable in tests to exercise the
	// multi-page loop without seeding hundreds of accounts.
	sweepPageSize int
}

// WithCommissionResolution wires the engagement repo + commission resolver so the
// expected owner/agency split is re-derived exactly as the poster posts it.
// Chainable; nil-safe — unset keeps the owner-account-rate re-derivation.
func (s *InvoiceLedgerReconciliationService) WithCommissionResolution(
	engagementReader ActiveRentalEngagementReader, resolver *CommissionResolver,
) *InvoiceLedgerReconciliationService {
	s.engagementReader = engagementReader
	s.commissionResolver = resolver
	return s
}

// NewInvoiceLedgerReconciliationService constructs the service from its four
// narrow read-only ports (renter slice). Call WithOwnerAgencySlices to also
// reconcile the owner/agency cash-basis rent slices (IF-1b).
func NewInvoiceLedgerReconciliationService(
	renterAccounts ReconciliationRenterAccountReader,
	invoices ReconciliationInvoiceReader,
	allocations ReconciliationAllocationReader,
	credits ReconciliationCreditReader,
) *InvoiceLedgerReconciliationService {
	return &InvoiceLedgerReconciliationService{
		renterAccounts: renterAccounts,
		invoices:       invoices,
		allocations:    allocations,
		credits:        credits,
	}
}

// WithOwnerAgencySlices wires the owner/agency reconciliation (IF-1b). When set,
// every row also carries Owner + Agency slices comparing the posted cash-basis
// legs against an independent re-derivation from the lease's allocations.
func (s *InvoiceLedgerReconciliationService) WithOwnerAgencySlices(
	owners ReconciliationOwnerAccountReader,
	ledger ReconciliationLedgerReader,
) *InvoiceLedgerReconciliationService {
	s.owners = owners
	s.ledger = ledger
	return s
}

// Reconcile compares the renter-AR ledger balance against the invoice-derived
// outstanding balance, per lease, for the given tenant.
func (s *InvoiceLedgerReconciliationService) Reconcile(ctx context.Context, tenantID sharedDomain.ID, filter ReconciliationFilter) (ReconciliationResult, error) {
	// Seed the tenant into ctx so the ctx-scoped sqlc reads (e.g. allocations
	// SumByInvoice, which takes no tenant argument) run under this tenant's RLS.
	ctx = database.ContextWithTenant(ctx, tenantID.String())

	accounts, err := s.resolveAccounts(ctx, tenantID, filter)
	if err != nil {
		return ReconciliationResult{}, err
	}

	result := ReconciliationResult{}
	if !filter.SummaryOnly {
		result.Rows = make([]ReconciliationRow, 0, len(accounts))
	}
	for _, acct := range accounts {
		row, err := s.reconcileAccount(ctx, tenantID, acct)
		if err != nil {
			return ReconciliationResult{}, err
		}
		if !filter.SummaryOnly {
			result.Rows = append(result.Rows, row)
		}

		switch row.Status {
		case ReconciliationMatch:
			result.Summary.Matched++
		case ReconciliationMismatch:
			result.Summary.Mismatched++
		case ReconciliationNoInvoice:
			result.Summary.NoInvoice++
		}
		result.Summary.TotalAbsDelta += absInt64(row.Delta)

		if row.Owner != nil {
			switch row.Owner.Status {
			case ReconciliationMatch:
				result.Summary.OwnerMatched++
			case ReconciliationMismatch:
				result.Summary.OwnerMismatched++
			}
		}
		if row.Agency != nil {
			switch row.Agency.Status {
			case ReconciliationMatch:
				result.Summary.AgencyMatched++
			case ReconciliationMismatch:
				result.Summary.AgencyMismatched++
			}
		}
	}

	return result, nil
}

func (s *InvoiceLedgerReconciliationService) resolveAccounts(ctx context.Context, tenantID sharedDomain.ID, filter ReconciliationFilter) ([]*domain.RenterAccount, error) {
	if filter.LeaseID != nil {
		acct, err := s.renterAccounts.GetByLeaseID(ctx, *filter.LeaseID, tenantID)
		if err != nil {
			if sharedDomain.IsNotFoundError(err) {
				return nil, nil
			}
			return nil, fmt.Errorf("get renter account for lease %s: %w", filter.LeaseID.String(), err)
		}
		if acct == nil {
			return nil, nil
		}
		return []*domain.RenterAccount{acct}, nil
	}

	// Explicit pagination: a caller-supplied Limit fetches exactly one page.
	if filter.Limit > 0 {
		accounts, _, err := s.renterAccounts.FindAll(ctx, tenantID, filter.Limit, filter.Offset)
		if err != nil {
			return nil, fmt.Errorf("list renter accounts for tenant %s: %w", tenantID.String(), err)
		}
		return accounts, nil
	}

	// Default: sweep EVERY renter account for the tenant, paging internally, so
	// the Summary is tenant-complete (the previous single-page fetch capped the
	// summary at defaultReconciliationPageSize).
	pageSize := s.sweepPageSize
	if pageSize <= 0 {
		pageSize = defaultReconciliationPageSize
	}
	var all []*domain.RenterAccount
	offset := filter.Offset
	for {
		page, total, err := s.renterAccounts.FindAll(ctx, tenantID, pageSize, offset)
		if err != nil {
			return nil, fmt.Errorf("list renter accounts for tenant %s: %w", tenantID.String(), err)
		}
		all = append(all, page...)
		offset += len(page)
		if len(page) == 0 || int64(len(all)) >= total {
			break
		}
	}
	return all, nil
}

// reconcileAccount computes one ReconciliationRow for a renter account.
func (s *InvoiceLedgerReconciliationService) reconcileAccount(ctx context.Context, tenantID sharedDomain.ID, acct *domain.RenterAccount) (ReconciliationRow, error) {
	invoices, err := s.invoices.GetByLease(ctx, acct.LeaseID, tenantID)
	if err != nil {
		return ReconciliationRow{}, fmt.Errorf("lease %s: list invoices: %w", acct.LeaseID.String(), err)
	}

	outstandingCurrency := acct.Balance.Currency
	var outstandingAmount int64
	billedRentInvoiceCount := 0

	for _, inv := range invoices {
		if inv.Type != domain.InvoiceTypeRental {
			continue // out of the rent-billing scope (10-target-accounting-model.md)
		}
		if !isBilledInvoiceStatus(inv.Status) {
			// Draft: not yet issued, so G4's charge leg was never posted to the
			// ledger for it — including it would manufacture a phantom delta.
			// Cancelled: voided, no receivable.
			continue
		}
		billedRentInvoiceCount++

		paid, err := s.allocations.SumByInvoice(ctx, inv.ID)
		if err != nil {
			return ReconciliationRow{}, fmt.Errorf("lease %s: sum allocations for invoice %s: %w", acct.LeaseID.String(), inv.ID.String(), err)
		}
		outstandingAmount += inv.TotalAmount.Amount - paid.Amount
		outstandingCurrency = inv.TotalAmount.Currency
	}

	invoiceOutstanding := sharedDomain.NewMoneyFromMinorUnits(outstandingAmount, outstandingCurrency)

	credit, err := s.credits.BalanceByClient(ctx, tenantID, acct.RenterID)
	if err != nil {
		return ReconciliationRow{}, fmt.Errorf("lease %s: renter credit balance: %w", acct.LeaseID.String(), err)
	}

	delta := acct.Balance.Amount - invoiceOutstanding.Amount
	currencyMismatch := billedRentInvoiceCount > 0 && acct.Balance.Currency != invoiceOutstanding.Currency

	var status ReconciliationStatus
	switch {
	case billedRentInvoiceCount == 0:
		status = ReconciliationNoInvoice
	case delta == 0 && !currencyMismatch:
		status = ReconciliationMatch
	default:
		status = ReconciliationMismatch
	}

	row := ReconciliationRow{
		LeaseID:            acct.LeaseID,
		RenterAccountID:    acct.GetID(),
		RenterName:         acct.RenterName,
		RenterSalutation:   acct.RenterSalutation,
		LedgerBalance:      acct.Balance,
		InvoiceOutstanding: invoiceOutstanding,
		CreditBalance:      credit,
		Delta:              delta,
		Status:             status,
	}

	// IF-1b — owner/agency cash-basis rent slices (only when wired).
	if s.owners != nil && s.ledger != nil {
		owner, agency, err := s.reconcileOwnerAgency(ctx, tenantID, acct, invoices)
		if err != nil {
			return ReconciliationRow{}, err
		}
		row.Owner = owner
		row.Agency = agency
	}

	return row, nil
}

// reconcileOwnerAgency computes the owner + agency rent-collection slices for a
// lease (IF-1b). The invoice-first legs are cash-basis (posted per settlement
// allocation on the rent portion), so for each allocation it re-derives the
// expected split (owner = rentPortion − commission, agency = commission) from
// the invoice composition + the owner's commission rate, and reads back what
// was actually posted (Σ ledger entries by source). A non-zero delta means a
// leg was missed, double-posted, or computed differently.
//
// Returns (nil, nil, nil) when the owner account can't be resolved — the slices
// are simply omitted rather than reported as a mismatch (mirrors the poster,
// which skips the legs on an unresolved owner).
func (s *InvoiceLedgerReconciliationService) reconcileOwnerAgency(
	ctx context.Context, tenantID sharedDomain.ID, acct *domain.RenterAccount, invoices []*domain.Invoice,
) (*AccountSliceReconciliation, *AccountSliceReconciliation, error) {
	ownerAcct, err := s.owners.GetByOwnerID(ctx, acct.OwnerID, tenantID)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			return nil, nil, nil
		}
		return nil, nil, fmt.Errorf("lease %s: resolve owner account: %w", acct.LeaseID.String(), err)
	}
	rate := ownerAcct.CommissionRate

	currency := acct.Balance.Currency
	var expOwner, expAgency, postedOwner, postedAgency int64
	rentAllocations := 0

	for _, inv := range invoices {
		if inv.Type != domain.InvoiceTypeRental || !isBilledInvoiceStatus(inv.Status) {
			continue
		}
		// Opening-balance arrears are owner-side deferred (IF-4-rem / P4) — the
		// poster posts no owner/agency legs for them, so exclude them here too.
		if inv.BillingRole == domain.BillingRoleOpeningBalance {
			continue
		}
		allocs, err := s.allocations.FindByInvoice(ctx, inv.ID)
		if err != nil {
			return nil, nil, fmt.Errorf("lease %s: list allocations for invoice %s: %w", acct.LeaseID.String(), inv.ID.String(), err)
		}
		// Re-derive each allocation's split in the order the poster saw them:
		// each one is applied after the ones created before it (rent first).
		allocs = append([]domain.PaymentAllocation(nil), allocs...)
		sort.SliceStable(allocs, func(x, y int) bool { return allocs[x].CreatedAt.Before(allocs[y].CreatedAt) })
		var applied int64
		for _, a := range allocs {
			before := sharedDomain.NewMoneyFromMinorUnits(applied, a.Amount.Currency)
			applied += a.Amount.Amount
			rentPortion, ok := inv.CommissionablePortion(a.Amount, before)
			if !ok {
				continue // deposit/fee-only allocation — no owner/agency legs
			}
			// Re-derive the expected split through the SAME resolveRentCommission the
			// poster posts with (authored rule → engagement rate → owner-account
			// rate), so expected and posted stay lockstep even once rules are
			// authored. warn=nil: the reconciliation re-derives silently.
			commission := resolveRentCommission(
				ctx, tenantID, inv, rentPortion, rate, a.AppliedAt,
				s.engagementReader, s.commissionResolver, nil,
			).Amount.Amount
			expOwner += rentPortion.Amount - commission
			expAgency += commission
			if currency == "" {
				currency = rentPortion.Currency
			}

			postedO, err := s.ledger.SumBySource(ctx, sourceTypeOwnerRentCollection, a.ID, tenantID)
			if err != nil {
				return nil, nil, fmt.Errorf("lease %s: read owner leg for allocation %s: %w", acct.LeaseID.String(), a.ID.String(), err)
			}
			postedA, err := s.ledger.SumBySource(ctx, sourceTypeAgencyCommission, a.ID, tenantID)
			if err != nil {
				return nil, nil, fmt.Errorf("lease %s: read agency leg for allocation %s: %w", acct.LeaseID.String(), a.ID.String(), err)
			}
			postedOwner += postedO.Amount
			postedAgency += postedA.Amount
			rentAllocations++
		}
	}

	return newAccountSlice(postedOwner, expOwner, currency, rentAllocations),
		newAccountSlice(postedAgency, expAgency, currency, rentAllocations),
		nil
}

// newAccountSlice builds an owner/agency slice result. rentAllocations == 0
// means nothing rent-related has been collected yet (no_invoice — nothing to
// reconcile); otherwise match iff the posted legs equal the re-derivation.
func newAccountSlice(posted, expected int64, currency string, rentAllocations int) *AccountSliceReconciliation {
	delta := posted - expected
	var status ReconciliationStatus
	switch {
	case rentAllocations == 0:
		status = ReconciliationNoInvoice
	case delta == 0:
		status = ReconciliationMatch
	default:
		status = ReconciliationMismatch
	}
	return &AccountSliceReconciliation{
		LedgerPosted: sharedDomain.NewMoneyFromMinorUnits(posted, currency),
		Expected:     sharedDomain.NewMoneyFromMinorUnits(expected, currency),
		Delta:        delta,
		Status:       status,
	}
}

// isBilledInvoiceStatus reports whether an invoice has been issued and not
// voided — i.e. whether G4's charge leg is expected to have posted to the
// ledger for it.
func isBilledInvoiceStatus(status domain.InvoiceStatus) bool {
	switch status {
	case domain.InvoiceStatusDraft, domain.InvoiceStatusCancelled:
		return false
	default:
		return true
	}
}

func absInt64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
