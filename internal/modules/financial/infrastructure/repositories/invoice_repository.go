package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// InvoiceRepository implements domain.InvoiceRepository entirely on sqlc/pgx
// (Phase B — GORM-exit, Bundle 4; completes the Track C migration). All reads
// (single-row, aggregates, paginated lists + dynamic filters) run through the
// generated querier bound to database.RunInTenantTx (SET LOCAL ROLE +
// app.current_tenant_id), so RLS enforces tenant isolation the same way
// TenantContextMiddleware's GORM tx used to; their bodies + row→domain mapping
// live in invoice_sqlc_reader.go. The tx-bound WRITE methods (*OnTx, for
// callers that already hold a pgx.Tx — InvoiceService, the first-invoice/
// recurring/opening-balance generators) live in invoice_pgx_writer.go. The
// bare (non-tx) domain-interface writes below (Create/Update/Delete/
// FirstInvoiceExists/RecurringInvoiceExists/OpeningBalanceExists/
// BulkUpdateStatus/BulkSend/GetOutstandingAmount) each open their own
// RunInTenantTx — "leaf" writes with no cross-repository atomicity
// requirement (see each method's doc for the one exception: OpenInvoiceRepository.Save,
// called from PaymentCorrelationService inside a GORM tx alongside ledger/
// credit writes — documented trade-off, same precedent as the Phase B leaf
// batch's payment-destination/owner-advance wrappers). There is no GORM
// anywhere in this repository.
type InvoiceRepository struct {
	pilotPool *pgxpool.Pool
}

// FindOpenByClient returns a client's issued, not-fully-paid invoices
// (sent/viewed/partial/overdue), oldest-due first — the FIFO allocation order
// the payment-correlation service settles against. Satisfies
// services.OpenInvoiceRepository together with Save (→ Update).
func (r *InvoiceRepository) FindOpenByClient(ctx context.Context, tenantID, clientID sharedDomain.ID) ([]*domain.Invoice, error) {
	return r.findOpenByClientSQLC(ctx, tenantID, clientID)
}

// FindOpenByClientAndLease returns a client's open invoices for ONE lease, in
// allocation order (penalties last, oldest-due first) — backing the renter
// pay-toward-account flow, which is per-lease so settlement never spans the
// renter's other leases.
func (r *InvoiceRepository) FindOpenByClientAndLease(ctx context.Context, tenantID, clientID, leaseID sharedDomain.ID) ([]*domain.Invoice, error) {
	return r.findOpenByClientAndLeaseSQLC(ctx, tenantID, clientID, leaseID)
}

// Save persists an invoice whose settlement state changed (alias of Update for
// the services.OpenInvoiceRepository port).
//
// KNOWN TRADE-OFF (Bundle 4 — flagged, not fixed here): PaymentCorrelationService
// calls this from INSIDE a GORM transaction (its Transactor port's GORM-backed
// adapter — see cmd/api/bootstrap/modules/financial.go), alongside
// financial.payment_allocations writes and, when wired, the G4
// ledger-payment-leg post + renter-credit AddCredit. Now that Save (via Update)
// opens its own independent pgx tx, it no longer commits/rolls back atomically
// with those GORM writes — a partial-failure window (e.g. ledger post fails
// after the invoice already committed) that did not exist on the GORM path.
// No deadlock risk (the invoice row isn't touched by the ledger/credit writes),
// so this is the same accepted trade-off already documented for the Phase B
// leaf batch's payment-destination/owner-advance-recoupment wrappers — to be
// resolved when PaymentCorrelationService itself migrates to pgx.
func (r *InvoiceRepository) Save(ctx context.Context, invoice *domain.Invoice) error {
	return r.Update(ctx, invoice)
}

// FirstInvoiceExists reports whether a First Invoice already exists for this
// lease + period — the (lease_id, billing_role=first, period_start) idempotency
// key backing the go-forward generator (satisfies services.FirstInvoiceStore and
// the generator's ctx-only writer port). It enlists in the caller's unit-of-work
// when ctx already carries a transaction (e.g. inside a TxManager.WithinTenantTx),
// otherwise opens its own tenant-scoped tx — so the generator's probe, number
// reservation, insert, and invoice.created emission all commit on ONE transaction.
func (r *InvoiceRepository) FirstInvoiceExists(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (bool, error) {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)
	var exists bool
	err := database.InTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			e, err := r.FirstInvoiceExistsOnTx(ctx, tx, leaseID, periodStart)
			exists = e
			return err
		})
	if err != nil {
		return false, fmt.Errorf("failed to check first-invoice existence: %w", err)
	}
	return exists, nil
}

// FindFirstInvoiceByLease returns the lease's existing First Invoice
// (billing_role=first) — the pre-activation DRAFT materialized at create_lease
// (Phase 2 — prospect-to-renter migration), or an already-issued one. Returns
// (nil, nil) when none exists yet (grandfathered leases / importer paths that
// skip create_lease). Satisfies services.FirstInvoicePgxWriter. Reuses
// GetByLease rather than adding a new query — mirrors the same lookup pattern
// firstInvoiceStatusReaderAdapter already uses.
func (r *InvoiceRepository) FindFirstInvoiceByLease(ctx context.Context, tenantID, leaseID sharedDomain.ID) (*domain.Invoice, error) {
	invoices, err := r.GetByLease(ctx, leaseID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("find first invoice for lease %s: %w", leaseID, err)
	}
	for _, inv := range invoices {
		if inv != nil && inv.BillingRole == domain.BillingRoleFirst {
			return inv, nil
		}
	}
	return nil, nil
}

// RecurringInvoiceExists reports whether a recurring invoice already exists for
// this lease + period — the (lease_id, billing_role=recurring, period_start)
// idempotency key backing the rolling generator (satisfies
// services.RecurringInvoiceStore and the generator's ctx-only writer port). Like
// FirstInvoiceExists it enlists in the caller's ambient transaction when present,
// else opens its own — keeping the generator's probe/number/insert/outbox atomic.
func (r *InvoiceRepository) RecurringInvoiceExists(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (bool, error) {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)
	var exists bool
	err := database.InTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			e, err := r.RecurringInvoiceExistsOnTx(ctx, tx, leaseID, periodStart)
			exists = e
			return err
		})
	if err != nil {
		return false, fmt.Errorf("failed to check recurring-invoice existence: %w", err)
	}
	return exists, nil
}

// ListRecurringInvoicePeriodStarts returns the period_start of every issued
// recurring invoice for a lease — the rolling generator's "already issued" set,
// so the sweeper's planner skips periods that exist instead of re-touching them
// (bounding each sweep to genuinely new periods). Not on the domain interface;
// consumed via a narrow port in the sweeper wiring.
func (r *InvoiceRepository) ListRecurringInvoicePeriodStarts(ctx context.Context, leaseID sharedDomain.ID) ([]time.Time, error) {
	return r.listRecurringInvoicePeriodStartsSQLC(ctx, leaseID)
}

// BilledPeriod is the span [Start, End] (inclusive days) one invoice bills.
type BilledPeriod struct {
	Start time.Time
	End   time.Time
}

// ListLeaseBilledPeriods returns the span billed by every recurring or first
// invoice of a lease, imported or generated. The rolling generator's planner
// uses it so a period overlapping an existing invoice is never issued again.
func (r *InvoiceRepository) ListLeaseBilledPeriods(ctx context.Context, leaseID sharedDomain.ID) ([]BilledPeriod, error) {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)

	result := make([]BilledPeriod, 0)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListLeaseBilledPeriods(ctx, idToPgUUID(leaseID))
			if err != nil {
				return err
			}
			for _, row := range rows {
				if row.PeriodStart.Valid && row.PeriodEnd.Valid {
					result = append(result, BilledPeriod{Start: row.PeriodStart.Time, End: row.PeriodEnd.Time})
				}
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("list lease billed periods: %w", err)
	}
	return result, nil
}

// LatestRecurringInvoiceRef pairs a lease with the id of its single most recent
// billing_role=recurring invoice — the "current period" rent notice candidate for the
// rent notice batch (QueueLatestRentNotices). One row per lease.
type LatestRecurringInvoiceRef struct {
	LeaseID   sharedDomain.ID
	InvoiceID sharedDomain.ID
	Number    string
}

// LatestRecurringInvoicesForTenant returns, for every lease in the tenant that
// has at least one issued billing_role=recurring invoice, the single invoice
// with the greatest period_start (DISTINCT ON lease_id). Because the rent
// notice is cumulative (each period's statement carries prior arrears),
// this is exactly the one invoice per lease whose PDF is worth eagerly
// persisting after an import — earlier periods stay lazily rendered on demand.
// billing_role=opening_balance seed rows are excluded by construction (the
// filter is billing_role=recurring, not "not opening_balance"), and leases with
// no recurring invoice (e.g. schedule-mode leases) are simply absent from the
// result. Not on the domain interface; consumed via a narrow port in the
// rent notice batch wiring.
func (r *InvoiceRepository) LatestRecurringInvoicesForTenant(ctx context.Context, tenantID sharedDomain.ID) ([]LatestRecurringInvoiceRef, error) {
	return r.latestRecurringInvoicesForTenantSQLC(ctx, tenantID)
}

// FindRecurringInvoiceForLeasePeriod returns the billing_role=recurring invoice
// for a lease's billing period, matched on the period_start MONTH (mirrors
// RenterStatementRepository.FindByLeasePeriod's month-truncation match so the
// two line up on the same period), or (nil, nil) when none exists. Used by the
// renter-statements handler to resolve a statement's period invoice for
// PDF-generation/document-download. Not on the domain interface; consumed via
// a narrow port at the composition root.
func (r *InvoiceRepository) FindRecurringInvoiceForLeasePeriod(ctx context.Context, tenantID, leaseID sharedDomain.ID, periodStart time.Time) (*domain.Invoice, error) {
	return r.findRecurringInvoiceForLeasePeriodSQLC(ctx, tenantID, leaseID, periodStart)
}

// NewInvoiceRepository creates a new InvoiceRepository bound to the sqlc pilot
// pgx pool. pool must be non-nil in production (see
// cmd/api/bootstrap/modules/financial.go).
func NewInvoiceRepository(pool *pgxpool.Pool) domain.InvoiceRepository {
	return &InvoiceRepository{pilotPool: pool}
}

// Create creates a new invoice + its line items on their own pgx transaction
// (a leaf wrapper around CreateInvoiceOnTx for domain-interface callers that
// don't already hold a tx — the numbered/outboxed path used by InvoiceService
// and the invoice generators calls CreateInvoiceOnTx directly instead).
func (r *InvoiceRepository) Create(ctx context.Context, invoice *domain.Invoice) error {
	userRole := database.UserRoleFromContext(ctx)
	err := database.RunInTenantTx(ctx, r.pilotPool, invoice.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateInvoiceOnTx(ctx, tx, invoice)
		})
	if err != nil {
		return fmt.Errorf("failed to create invoice: %w", err)
	}
	return nil
}

// GetByID retrieves an invoice by ID
func (r *InvoiceRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Invoice, error) {
	return r.getByIDSQLC(ctx, id)
}

// Update updates an existing invoice on its own pgx transaction (a leaf
// wrapper around UpdateInvoiceOnTx). It rewrites the WHOLE invoice aggregate
// from the in-memory struct (mirroring GORM Save), so callers MUST hold a fresh
// invoice — a stale snapshot overwrites concurrent writes. The async PDF-render
// path used to do exactly that (clobbering a settlement's paid state); it now
// uses the column-targeted UpdateMetadata below instead.
func (r *InvoiceRepository) Update(ctx context.Context, invoice *domain.Invoice) error {
	userRole := database.UserRoleFromContext(ctx)
	// InTenantTx (not RunInTenantTx): the import settle path updates an invoice it
	// created earlier in the SAME ambient tx. The optimistic-version UPDATE must run
	// in that tx or it matches 0 rows against the (uncommitted) invoice and fails
	// with invoice_not_found_or_stale. Enlists via savepoint when an ambient tx is
	// present; falls back to a fresh tx for normal API writes.
	err := database.InTenantTx(ctx, r.pilotPool, invoice.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateInvoiceOnTx(ctx, tx, invoice)
		})
	if err != nil {
		return fmt.Errorf("failed to update invoice: %w", err)
	}
	return nil
}

// UpdateMetadata performs a column-targeted metadata-only write (leaf wrapper
// around UpdateInvoiceMetadataOnTx). The async rent notice PDF render uses this to
// record the generated PDF path WITHOUT rewriting the whole aggregate from its
// stale snapshot — so it can never clobber a concurrent settlement's
// status/paid_amount/outstanding (the #6 invoice-settlement lost-update bug).
func (r *InvoiceRepository) UpdateMetadata(ctx context.Context, invoiceID, tenantID, updatedBy sharedDomain.ID, metadata sharedDomain.JSONRaw) error {
	userRole := database.UserRoleFromContext(ctx)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateInvoiceMetadataOnTx(ctx, tx, invoiceID, tenantID, updatedBy, metadata)
		})
	if err != nil {
		return fmt.Errorf("failed to update invoice metadata: %w", err)
	}
	return nil
}

// Delete hard-deletes an invoice by ID on its own pgx transaction.
func (r *InvoiceRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			tid, perr := sharedDomain.ParseID(tenantID)
			if perr != nil {
				return fmt.Errorf("delete invoice: parse tenant id from context: %w", perr)
			}
			return r.DeleteInvoiceOnTx(ctx, tx, tid, id)
		})
	if err != nil {
		return fmt.Errorf("failed to delete invoice: %w", err)
	}
	return nil
}

// GetByTenant retrieves invoices by tenant ID with pagination
func (r *InvoiceRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	return r.getByTenantSQLC(ctx, tenantID, limit, offset)
}

// GetByNumber retrieves an invoice by invoice number
func (r *InvoiceRepository) GetByNumber(ctx context.Context, invoiceNumber string, tenantID sharedDomain.ID) (*domain.Invoice, error) {
	return r.getByNumberSQLC(ctx, invoiceNumber, tenantID)
}

// FindByExternalID returns the invoice with the given external (legacy) id for
// the tenant, or (nil, nil) when none exists. external_id is indexed
// (idx_invoices_external_id). Used by legacy import to correlate a payment to
// the specific legacy invoice it settles.
func (r *InvoiceRepository) FindByExternalID(ctx context.Context, tenantID sharedDomain.ID, externalID string) (*domain.Invoice, error) {
	if externalID == "" {
		return nil, nil
	}
	return r.findByExternalIDSQLC(ctx, tenantID, externalID)
}

// FindByNumber returns the invoice with the given number for the tenant, or
// (nil, nil) when none exists. Unlike GetByNumber (which errors on miss), this
// is a nil-on-miss lookup used for import collision checks (preserve mode).
func (r *InvoiceRepository) FindByNumber(ctx context.Context, tenantID sharedDomain.ID, invoiceNumber string) (*domain.Invoice, error) {
	return r.findByNumberSQLC(ctx, tenantID, invoiceNumber)
}

// FindByID returns a single tenant-scoped invoice by id (with items), or
// (nil, nil) when not found. Used for direct, by-reference payment allocation.
func (r *InvoiceRepository) FindByID(ctx context.Context, tenantID, invoiceID sharedDomain.ID) (*domain.Invoice, error) {
	return r.findByIDSQLC(ctx, tenantID, invoiceID)
}

// GetByClient retrieves invoices by client ID with pagination
func (r *InvoiceRepository) GetByClient(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	return r.getByClientSQLC(ctx, clientID, tenantID, limit, offset)
}

// GetByStatus retrieves invoices by status with pagination
func (r *InvoiceRepository) GetByStatus(ctx context.Context, status domain.InvoiceStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	return r.getByStatusSQLC(ctx, status, tenantID, limit, offset)
}

// GetBySearch pages invoices matching the query on client name or invoice number.
func (r *InvoiceRepository) GetBySearch(ctx context.Context, tenantID sharedDomain.ID, query string, limit, offset int) ([]*domain.Invoice, int64, error) {
	return r.getBySearchSQLC(ctx, tenantID, query, limit, offset)
}

// GetByDateRange retrieves invoices within a date range with pagination
func (r *InvoiceRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Invoice, int64, error) {
	return r.getByDateRangeSQLC(ctx, tenantID, startDate, endDate, limit, offset)
}

// GetOverdueInvoices retrieves overdue invoices with pagination
func (r *InvoiceRepository) GetOverdueInvoices(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	return r.getOverdueInvoicesSQLC(ctx, tenantID, limit, offset)
}

// GetByProperty retrieves invoices by property ID
func (r *InvoiceRepository) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.Invoice, error) {
	return r.getByPropertySQLC(ctx, propertyID, tenantID)
}

// GetByLease returns all invoices billed against a lease — matched on either
// the composition-axes LeaseID or the legacy ContractID pointer (see
// Invoice's "Composition axes" field comment) — most-recent first.
//
// This is a narrow, read-only helper for cross-checking / reconciliation use
// cases (IF-1, docs/proposals/agency/financial/invoice/09-invoice-ledger-reconciliation.md).
// It is intentionally NOT added to the domain.InvoiceRepository interface so
// it doesn't ripple through every existing mock of that interface — callers
// depend on it via a narrow local port instead (see
// application/services/invoice_ledger_reconciliation_service.go's
// ReconciliationInvoiceReader), which *InvoiceRepository satisfies
// structurally.
func (r *InvoiceRepository) GetByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*domain.Invoice, error) {
	return r.getByLeaseSQLC(ctx, leaseID, tenantID)
}

// GetByDocumentID retrieves an invoice by document ID stored in metadata (used when document related_entity is lease:id)
func (r *InvoiceRepository) GetByDocumentID(ctx context.Context, documentID, tenantID sharedDomain.ID) (*domain.Invoice, error) {
	return r.getByDocumentIDSQLC(ctx, documentID, tenantID)
}

// GetInvoiceStats retrieves invoice statistics for a tenant
func (r *InvoiceRepository) GetInvoiceStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.InvoiceStats, error) {
	return r.getInvoiceStatsSQLC(ctx, tenantID, from, to)
}

// GetOutstandingAmount retrieves total outstanding amount for a tenant
// OutstandingByLease sums the outstanding_amount of a lease's billed invoices
// (issued, not draft/cancelled) — the invoice-native arrears for one lease,
// used by the billing-mode-routed arrears reader (IF-7) for invoice-mode
// leases. Matches on lease_id OR contract_id (the two ways an invoice links to
// a lease, as GetByLease does).
func (r *InvoiceRepository) OutstandingByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return r.outstandingByLeaseSQLC(ctx, leaseID, tenantID)
}

// OutstandingByLeases is the batched form of OutstandingByLease: one query's
// worth of outstanding totals for a SET of leases, keyed by lease ID string.
// Same predicate as OutstandingByLease (billed, non-draft/cancelled invoices,
// matched on lease_id OR contract_id), so each lease's total here is
// identical to calling OutstandingByLease for it alone. A lease absent from
// the result has zero billed invoices. Backs the renter-statements List()
// seam's N+1 fix (RenterStatementSource / LeaseArrearsResolver).
func (r *InvoiceRepository) OutstandingByLeases(ctx context.Context, tenantID sharedDomain.ID, leaseIDs []sharedDomain.ID) (map[string]sharedDomain.Money, error) {
	return r.outstandingByLeasesSQLC(ctx, tenantID, leaseIDs)
}

// LeaseArrearsBefore summarises a lease's carried-forward arrears: the total
// still outstanding on billed invoices whose period starts before a cut-off
// month, plus the first/last such period (for the arrears line label). Used by
// the rental invoice assembler (IF-7) to source its arrears line from invoices
// for invoice-mode leases instead of rent_payments.
type LeaseArrearsBefore struct {
	Amount      int64
	FirstPeriod time.Time
	LastPeriod  time.Time
	Count       int
}

// OpenInvoiceRef is one still-open invoice that composes a lease's arrears: the
// itemised drill-down behind the LeaseArrearsBefore aggregate. The renter
// statement snapshots these so its "Impayés" figure is a list of named invoices
// (number + period + outstanding) rather than a lump; their outstanding amounts
// sum to LeaseArrearsBefore.Amount for the same cut-off. See
// docs/proposals/agency/financial/invoice/22-invoice-payment-arrears-model.md §6.
type OpenInvoiceRef struct {
	InvoiceID     sharedDomain.ID
	InvoiceNumber string
	PeriodStart   time.Time
	Outstanding   int64
}

// OwnerStatementLeaseFigures are the per-lease, per-period figures an owner
// statement needs, sourced from the invoice ledger (IF-7): arrears carried in
// from before the period, rent billed in the period, cash recovered in the
// period (from settlement allocations), and the in-period unpaid balance.
type OwnerStatementLeaseFigures struct {
	Arrears   int64
	RentDue   int64
	Recovered int64
	Unpaid    int64
	// Withheld is the rent the renter withheld for the owner's tax on the period's invoices (renter
	// withholding, positive); RentDue is net of it.
	Withheld int64
	// CommissionableRecovered is the commission-eligible share of Recovered
	// (2c): each settlement allocation scaled by its invoice's commissionable
	// fraction (rent/prepaid lines ÷ all lines). The owner statement commissions
	// THIS, not the full Recovered (which includes deposits/fees). Equals
	// Recovered for rent-only invoices.
	CommissionableRecovered int64
	// PostedCommission is the agency commission ACTUALLY posted to the ledger for
	// the period's settlement allocations (Σ of the agency_commission legs keyed
	// by source_id = allocation id). The owner statement sums THIS rather than
	// re-computing (commission-resolution.md §8) so the payout equals what was
	// booked — honouring whatever the posting path resolved (% or fixed, incl.
	// per-unit/per-lease overrides). HasPostedCommission distinguishes a genuine
	// 0 (0%% commission booked) from "no commission leg posted" (legacy / pre-
	// conversion), in which case the statement falls back to re-computing.
	PostedCommission    int64
	HasPostedCommission bool
}

// LeaseInvoiceSummaryFigures is the full figure set for an invoice-mode lease's
// payment-summary card (IF-11 G6). Amounts are minor units; counts are invoice
// counts. The "…ToDate" / Arrears / Overdue figures split the windowed invoice
// set by due date at `asOf`, so the collection rate and arrears reflect what is
// actually due now — future obligations are reported separately as ScheduledAhead.
type LeaseInvoiceSummaryFigures struct {
	Billed          int64
	Collected       int64
	BilledToDate    int64
	CollectedToDate int64
	ArrearsDue      int64
	ScheduledAhead  int64
	Expected        int
	Received        int
	Overdue         int
}

// LeaseInvoiceSummaryFiguresForLease computes the per-lease payment-summary
// figures for an invoice-mode lease. The invoice set is windowed by period_start
// ∈ [periodStart, periodEnd] (matching OwnerStatementFiguresForLease), then split
// by due_date ≤ asOf so collection rate / arrears count only what is due now.
func (r *InvoiceRepository) LeaseInvoiceSummaryFiguresForLease(ctx context.Context, leaseID, tenantID sharedDomain.ID, periodStart, periodEnd, asOf time.Time) (LeaseInvoiceSummaryFigures, error) {
	return r.leaseInvoiceSummaryFiguresForLeaseSQLC(ctx, leaseID, tenantID, periodStart, periodEnd, asOf)
}

// OwnerStatementFiguresForLease computes the invoice-native owner-statement
// figures for one lease and billing period. Arrears reuses ArrearsForLeaseBefore
// (invoices with period before periodStart, still outstanding); RentDue/Unpaid
// come from the period's billed invoices; Recovered is the settlement
// allocations applied in the period (clearance-date attribution).
func (r *InvoiceRepository) OwnerStatementFiguresForLease(ctx context.Context, leaseID, tenantID sharedDomain.ID, periodStart, periodEnd time.Time) (OwnerStatementLeaseFigures, error) {
	return r.ownerStatementFiguresForLeaseSQLC(ctx, leaseID, tenantID, periodStart, periodEnd)
}

// OwnerStatementFiguresForLeaseMonths returns all 12 calendar months of a lease's
// owner-statement figures for a year in a SINGLE query — the batched equivalent of
// 12× OwnerStatementFiguresForLease (index 0 = January). It lets the annual owner
// statement avoid the per-month invoice fan-out (N leases × 12 reads).
func (r *InvoiceRepository) OwnerStatementFiguresForLeaseMonths(ctx context.Context, leaseID, tenantID sharedDomain.ID, year int) ([12]OwnerStatementLeaseFigures, error) {
	return r.ownerStatementFiguresForLeaseMonthsSQLC(ctx, leaseID, tenantID, year)
}

// InvoiceModeTenantTotals are tenant-wide rent figures for INVOICE-MODE leases
// only, over a period — the invoice-native half of the agency financial summary
// (IF-11 G3). Restricting to invoice-mode leases (join rental.leases) avoids
// double-counting the dual-run shadow invoices of schedule-mode leases.
type InvoiceModeTenantTotals struct {
	Collected   int64 // Σ payment_allocations applied in the period
	Billed      int64 // Σ total of invoices whose period falls in the range
	Outstanding int64 // Σ outstanding of invoices whose period falls in the range
}

// InvoiceModeTenantTotalsForPeriod returns the collected + billed rent for a
// tenant's invoice-mode leases over [from,to]. Collected uses allocation
// applied_at (clearance date); billed uses invoice period_start — mirroring the
// per-lease owner-statement figures. Cross-schema (financial → rental) reporting
// read; RLS still applies via tenant_id.
func (r *InvoiceRepository) InvoiceModeTenantTotalsForPeriod(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (InvoiceModeTenantTotals, error) {
	return r.invoiceModeTenantTotalsForPeriodSQLC(ctx, tenantID, from, to)
}

// InvoiceDueRow is a lightweight invoice summary for rent-due / overdue reminders
// (IF-11 G7): enough to build the reminder without loading the full invoice.
type InvoiceDueRow struct {
	InvoiceID sharedDomain.ID
	LeaseID   sharedDomain.ID
	DueDate   time.Time
	Amount    int64 // outstanding (what the renter still owes)
	Currency  string
}

// UpcomingDueInvoicesForLease returns a lease's issued, not-fully-paid invoices
// with a due date on/after today — the invoice-native source for rent-due
// reminders (IF-11 G7). Caller filters by days-until-due.
func (r *InvoiceRepository) UpcomingDueInvoicesForLease(ctx context.Context, leaseID, tenantID sharedDomain.ID, today time.Time) ([]InvoiceDueRow, error) {
	return r.upcomingDueInvoicesForLeaseSQLC(ctx, leaseID, tenantID, today)
}

// OverdueInvoicesForTenant returns issued, not-fully-paid invoices past their due
// date for a tenant's INVOICE-MODE leases only (join rental.leases) — the
// invoice-native source for overdue reminders, so schedule-mode shadow invoices
// (handled by the rent_payments path) aren't double-reminded (IF-11 G7).
func (r *InvoiceRepository) OverdueInvoicesForTenant(ctx context.Context, tenantID sharedDomain.ID, today time.Time) ([]InvoiceDueRow, error) {
	return r.overdueInvoicesForTenantSQLC(ctx, tenantID, today)
}

// AgencyInvoicePaymentRow is a lightweight invoice row for the agency payment
// lists (IF-11 G5b) — enough to render a payment-list line without loading Items.
type AgencyInvoicePaymentRow struct {
	InvoiceID   sharedDomain.ID
	LeaseID     sharedDomain.ID
	DueDate     time.Time
	TotalAmount int64 // billed total
	Outstanding int64 // still owed
	Currency    string
	Status      string
}

// AgencyInvoicePayments lists an invoice-mode tenant's invoices as agency
// payment-list rows (IF-11 G5b), excluding draft/cancelled, paginated + counted,
// ordered by due_date. `filter` selects the list variant:
//
//	"all"       — every non-draft/cancelled invoice
//	"overdue"   — due_date < today  AND outstanding > 0
//	"pending"   — due_date >= today AND outstanding > 0
//	"due_range" — due_date BETWEEN `from` AND `to`
//
// The rental.leases JOIN with billing_mode='invoice' keeps schedule-mode leases'
// dual-run shadow invoices out (the G3/G7 double-count trap); the rental caller
// only reaches this for an all-invoice tenant, so the JOIN is also a safety net.
func (r *InvoiceRepository) AgencyInvoicePayments(ctx context.Context, tenantID sharedDomain.ID, filter string, from, to time.Time, limit, offset int) ([]AgencyInvoicePaymentRow, int64, error) {
	return r.agencyInvoicePaymentsSQLC(ctx, tenantID, filter, from, to, limit, offset)
}

// RenterInvoicePaymentRow is a renter-scoped invoice payment-history row (IF-11
// G2b) — the invoice-native equivalent of a rent_payments history line.
type RenterInvoicePaymentRow struct {
	InvoiceID    string
	LeaseID      string
	PropertyName string
	PeriodStart  time.Time
	PeriodEnd    time.Time
	DueDate      time.Time
	Amount       float64 // billed total (raw stored units)
	Currency     string
	PaidAmount   float64    // total − outstanding
	Balance      float64    // outstanding
	Status       string     // synthetic: paid/overdue/partial/pending
	PaymentDate  *time.Time // latest allocation clearance date
	// PaymentMethod is the latest settling allocation's method (e.g. "wave",
	// "orange_money", "cash"), nil when the invoice has no allocation yet.
	PaymentMethod *string
}

// RenterInvoicePayments returns a renter's invoice-mode leases' invoices as
// payment-history rows (IF-11 G2b), paginated + counted, newest-due first. The
// synthetic status mirrors the rent_payments status vocabulary (paid / overdue /
// partial / pending) so the renter portal renders it identically; `status`
// filters on that synthetic value. Draft/cancelled invoices are excluded. Scoped
// to billing_mode='invoice' leases only, so a mixed renter's schedule-mode rows
// (served from rent_payments) are never double-listed.
func (r *InvoiceRepository) RenterInvoicePayments(ctx context.Context, renterID, tenantID sharedDomain.ID, year int, leaseID *sharedDomain.ID, status string, limit, offset int) ([]RenterInvoicePaymentRow, int64, error) {
	return r.renterInvoicePaymentsSQLC(ctx, renterID, tenantID, year, leaseID, status, limit, offset)
}

// RenterNextDueInvoice returns a renter's earliest still-owed invoice across their
// invoice-mode leases (IF-11 G2c) — the invoice-native "next payment" for the
// renter dashboard. Earliest due date first; nil when nothing is owed. Draft/
// cancelled and fully-paid invoices are excluded.
func (r *InvoiceRepository) RenterNextDueInvoice(ctx context.Context, renterID, tenantID sharedDomain.ID) (*RenterInvoicePaymentRow, error) {
	return r.renterNextDueInvoiceSQLC(ctx, renterID, tenantID)
}

// ArrearsForLeaseBefore sums the outstanding amount of a lease's billed invoices
// with period_start before `before` and outstanding > 0, with the period range.
func (r *InvoiceRepository) ArrearsForLeaseBefore(ctx context.Context, leaseID, tenantID sharedDomain.ID, before time.Time) (LeaseArrearsBefore, error) {
	return r.arrearsForLeaseBeforeSQLC(ctx, leaseID, tenantID, before)
}

// OpenInvoicesForLeaseBefore returns the individual still-open invoices behind
// ArrearsForLeaseBefore — same lease, same cut-off, same predicate — ordered
// oldest period first (the order arrears is paid down and listed on a
// statement). Their Outstanding amounts sum to ArrearsForLeaseBefore.Amount.
func (r *InvoiceRepository) OpenInvoicesForLeaseBefore(ctx context.Context, leaseID, tenantID sharedDomain.ID, before time.Time) ([]OpenInvoiceRef, error) {
	return r.openInvoicesForLeaseBeforeSQLC(ctx, leaseID, tenantID, before)
}

// GetOutstandingAmount sums the outstanding amount of every issued invoice for
// a tenant. Corrected implementation (Phase B, Bundle 4): the historical GORM
// body (`SUM(outstanding_amount)` on the raw jsonb column) always errored
// ("function sum(jsonb) does not exist") — a pre-existing bug, not a
// faithfully-portable behaviour, and has zero production callers (only
// mocks/the domain interface reference it). See TenantOutstandingAmount's sqlc
// doc comment for the same "fix it, nothing faithful to port" precedent
// GetRevenueByPeriod's sqlc version already set.
func (r *InvoiceRepository) GetOutstandingAmount(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	userRole := database.UserRoleFromContext(ctx)
	var amount int64
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			a, err := financialsqlc.NewQuerier(tx).TenantOutstandingAmount(ctx, idToPgUUID(tenantID))
			amount = a
			return err
		})
	if err != nil {
		return sharedDomain.Money{}, fmt.Errorf("failed to get outstanding amount: %w", err)
	}
	return sharedDomain.Money{Amount: amount, Currency: "XOF"}, nil
}

// GetRevenueByPeriod retrieves revenue data grouped by period
func (r *InvoiceRepository) GetRevenueByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, from, to time.Time) ([]*domain.RevenueData, error) {
	return r.getRevenueByPeriodSQLC(ctx, tenantID, period, from, to)
}

// BulkUpdateStatus updates the status of multiple invoices. Mirrors the GORM
// body exactly: no tenant_id predicate (RLS-scoped) and no status-transition
// guard. Tenant scoping for the tx comes from ctx (the domain interface
// carries no tenantID param here — matching the GetByID/dueInvoices
// convention).
func (r *InvoiceRepository) BulkUpdateStatus(ctx context.Context, invoiceIDs []sharedDomain.ID, status domain.InvoiceStatus) error {
	if len(invoiceIDs) == 0 {
		return nil
	}
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)
	ids := make([]pgtype.UUID, len(invoiceIDs))
	for i, id := range invoiceIDs {
		ids[i] = idToPgUUID(id)
	}
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).BulkUpdateInvoiceStatus(ctx, financialdb.BulkUpdateInvoiceStatusParams{
				Status: pgText(string(status)),
				Ids:    ids,
			})
		})
	if err != nil {
		return fmt.Errorf("failed to bulk update invoice status: %w", err)
	}
	return nil
}

// BulkSend marks multiple invoices as sent. Mirrors the GORM body exactly:
// status→sent + sent_date, only for currently-draft invoices, no tenant_id
// predicate (RLS-scoped).
func (r *InvoiceRepository) BulkSend(ctx context.Context, invoiceIDs []sharedDomain.ID, sentBy sharedDomain.ID) error {
	if len(invoiceIDs) == 0 {
		return nil
	}
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)
	ids := make([]pgtype.UUID, len(invoiceIDs))
	for i, id := range invoiceIDs {
		ids[i] = idToPgUUID(id)
	}
	now := time.Now().UTC()
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).BulkSendInvoices(ctx, financialdb.BulkSendInvoicesParams{
				SentDate: pgTimestamptzFromTime(now),
				Ids:      ids,
			})
		})
	if err != nil {
		return fmt.Errorf("failed to bulk send invoices: %w", err)
	}
	return nil
}
