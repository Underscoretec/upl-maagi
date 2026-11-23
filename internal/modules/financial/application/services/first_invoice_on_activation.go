package services

import (
	"context"
	"fmt"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// firstInvoiceGenerator is the narrow port FirstInvoiceOnActivation needs from
// the first-invoice generator. Kept an interface so activation unit tests can
// fake it — the concrete *FirstInvoiceGenerator persists via the pgx pilot pool
// (Phase 0 — §5.5a), which unit tests don't wire.
type firstInvoiceGenerator interface {
	Generate(ctx context.Context, in GenerateFirstInvoiceInput) (*domain.Invoice, error)

	// GenerateDraft creates the pre-activation DRAFT First Invoice at
	// create_lease (Phase 2 — prospect-to-renter migration): status stays
	// draft, no invoice.created event, nothing posts to the ledger. Used by
	// OnLeaseCreated.
	GenerateDraft(ctx context.Context, in GenerateFirstInvoiceInput) (*domain.Invoice, error)

	// IssueFirstInvoice issues the lease's existing draft (created by
	// GenerateDraft), falling back to Generate when no draft exists. Used by
	// OnLeaseActivated/OnLeaseSigned (Phase 2 replaces their direct Generate
	// call with this).
	IssueFirstInvoice(ctx context.Context, in GenerateFirstInvoiceInput) (*domain.Invoice, error)
}

// LeaseCompositionResolver resolves a newly-activated lease into the First
// Invoice composition. Implemented by a bootstrap adapter that reads the lease +
// fee catalog (rental + tenant) — kept a port so the financial handler stays a
// leaf. ok=false means "nothing to generate" (e.g. no billable composition).
type LeaseCompositionResolver interface {
	ResolveFirstInvoice(ctx context.Context, leaseID, tenantID, activatedBy sharedDomain.ID) (GenerateFirstInvoiceInput, bool, error)
}

// TenantScopedRunner runs a function inside a tenant's RLS context (real adapter
// wraps database.RunInBackgroundRLSContext; tests run inline). Event handlers
// run outside HTTP middleware, so RLS tenant context must be set explicitly or
// queries filter to zero rows.
type TenantScopedRunner interface {
	RunInTenant(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context) error) error
}

// RenterAccountEnsurer is the narrow port FirstInvoiceOnActivation uses to
// guarantee a financial.renter_accounts row exists for the lease before the
// First Invoice is generated (IF-13). Without an account, the invoice's
// downstream invoice.created -> InvoiceLedgerPoster charge leg has nothing to
// post against (InvoiceLedgerPoster.resolveRenterAccount no-ops silently), so
// an invoice-mode lease would produce a billable invoice that never reaches
// the ledger.
//
// Satisfied structurally by *RenterAccountService (same package — no adapter
// needed in production); tests substitute a fake.
type RenterAccountEnsurer interface {
	GetRenterAccountByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*RenterAccountResponse, error)
	CreateRenterAccount(ctx context.Context, req CreateRenterAccountRequest, tenantID, userID sharedDomain.ID) (*RenterAccountResponse, error)
}

// FirstInvoiceOnActivation is the application orchestration for go-forward First
// Invoice generation: on lease activation, resolve the composition, ensure the
// renter_account the invoice will post against exists, and generate the
// invoice — flag-gated, in the tenant's RLS context. The event plumbing
// (subscribing to rental.lease.activated) is a thin infrastructure adapter over
// OnLeaseActivated.
type FirstInvoiceOnActivation struct {
	resolver  LeaseCompositionResolver
	generator firstInvoiceGenerator
	runner    TenantScopedRunner
	enabled   func() bool
	logger    sharedDomain.Logger

	// accounts is optional (nil-safe) so existing callers/tests that don't
	// care about IF-13 keep working unchanged — nil skips the ensure-account
	// step entirely, preserving pre-IF-13 behaviour.
	accounts RenterAccountEnsurer
}

// NewFirstInvoiceOnActivation wires the orchestration. enabled gates the whole
// flow (default-OFF feature flag); logger may be nil.
func NewFirstInvoiceOnActivation(
	resolver LeaseCompositionResolver,
	generator firstInvoiceGenerator,
	runner TenantScopedRunner,
	enabled func() bool,
	logger sharedDomain.Logger,
) *FirstInvoiceOnActivation {
	return &FirstInvoiceOnActivation{resolver: resolver, generator: generator, runner: runner, enabled: enabled, logger: logger}
}

// WithRenterAccountEnsurer wires the IF-13 get-or-create step. Optional:
// callers that never wire it keep the pre-IF-13 behaviour (invoice generated,
// no account touched).
func (s *FirstInvoiceOnActivation) WithRenterAccountEnsurer(accounts RenterAccountEnsurer) *FirstInvoiceOnActivation {
	s.accounts = accounts
	return s
}

// OnLeaseActivated generates the First Invoice for a newly-activated lease.
// No-op when the flag is off or the lease has no billable composition;
// idempotent via the generator. When a RenterAccountEnsurer is wired (IF-13),
// it also ensures the renter_account the invoice will post against exists
// before generating — and, if that can't be done (e.g. the lease/property is
// missing renter or owner data), skips invoice generation for this activation
// cleanly rather than erroring the event handler or producing an invoice
// nothing can post against. A real lease reactivation, or an ops backfill,
// can retry once the missing data is fixed.
func (s *FirstInvoiceOnActivation) OnLeaseActivated(ctx context.Context, leaseID, tenantID, activatedBy sharedDomain.ID) error {
	if s.enabled != nil && !s.enabled() {
		return nil
	}
	// pgx-only write path (Phase 0 — §5.5a). The resolver read + renter-account
	// ensure stay in a GORM RLS tx; the invoice WRITE runs on the generator's own
	// pgx RunInTenantTx (its own RLS context — never nested in the GORM tx).
	return s.onLeaseActivatedPgx(ctx, leaseID, tenantID, activatedBy)
}

// OnLeaseSigned materializes the pre-activation First Invoice for a newly
// signed lease (Phase 8 — lease-activation-flow design §9: "move invoice-mode
// off on-activation" so the initial obligation exists as a payable before
// activation in both billing modes). Deliberately an unchanged reuse of
// OnLeaseActivated's resolve + ensure-account + generate orchestration — the
// trigger moment is the only thing that differs, so the composition math is
// never duplicated. Satisfies rentalServices.FirstInvoiceOnSign.
//
// Safe to also still be invoked from OnLeaseActivated (the pre-existing
// rental.lease.activated subscription stays wired as a redundant safety net,
// e.g. for grandfathered/legacy leases that skip the normal sign step): the
// generator's own (lease, first, period_start) idempotency probe means a
// second call for the same lease is a clean no-op, never a duplicate invoice.
func (s *FirstInvoiceOnActivation) OnLeaseSigned(ctx context.Context, leaseID, tenantID, signedBy sharedDomain.ID) error {
	return s.OnLeaseActivated(ctx, leaseID, tenantID, signedBy)
}

// OnLeaseCreated materializes and ISSUES the First Invoice at create_lease
// (prospect-to-renter migration): the first invoice is the real, settleable
// obligation the renter signs the contract against and pays — so it is issued
// here (not a draft), ensuring the renter_account and posting the renter-AR
// charge, exactly as the activation path does. Reuses onLeaseActivatedPgx so
// the resolve + ensure-account + issue orchestration (and the composition math)
// is never duplicated; only the trigger moment (create_lease) differs.
//
// The later sign/activate triggers (OnLeaseSigned/OnLeaseActivated) find the
// invoice already issued and no-op via the generator's (lease, first,
// period_start) idempotency probe — the invoice is issued exactly once, at
// create_lease. Flag-gated and mode-aware via the resolver's own gates.
// Best-effort from the caller's side — callers treat an error as a warning,
// not a transition failure. Satisfies rentalServices.FirstInvoiceDraftGenerator
// (via a thin bootstrap adapter — see cmd/api/bootstrap/modules).
func (s *FirstInvoiceOnActivation) OnLeaseCreated(ctx context.Context, leaseID, tenantID, createdBy sharedDomain.ID) error {
	if s.enabled != nil && !s.enabled() {
		return nil
	}
	return s.onLeaseActivatedPgx(ctx, leaseID, tenantID, createdBy)
}

// onLeaseActivatedPgx is the pgx-write-path variant: the resolver read + the
// renter-account ensure stay in a GORM RLS tx (they are GORM/RLS reads/writes),
// then the invoice WRITE runs on the generator's own pgx RunInTenantTx (which
// carries its own RLS context — it must NOT be nested in the GORM tx). The two
// steps are separately idempotent (ensure = upsert; Generate is probe-guarded),
// so the transitional cross-driver split self-heals on redelivery; once the
// account ensure also moves to pgx they collapse back into one atomic tx.
func (s *FirstInvoiceOnActivation) onLeaseActivatedPgx(ctx context.Context, leaseID, tenantID, activatedBy sharedDomain.ID) error {
	var in GenerateFirstInvoiceInput
	var billable bool

	if err := s.runner.RunInTenant(ctx, tenantID, func(rlsCtx context.Context) error {
		resolved, ok, err := s.resolver.ResolveFirstInvoice(rlsCtx, leaseID, tenantID, activatedBy)
		if err != nil {
			return err
		}
		if !ok {
			return nil // nothing billable — skip
		}
		if s.accounts != nil {
			if err := s.ensureRenterAccount(rlsCtx, resolved, tenantID, activatedBy); err != nil {
				if s.logger != nil {
					s.logger.Warn("Skipping First Invoice: could not ensure renter account",
						sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
						sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
						sharedDomain.Field{Key: "error", Value: err.Error()})
				}
				return nil // non-fatal: skip this activation cleanly
			}
		}
		in, billable = resolved, true
		return nil
	}); err != nil {
		return err
	}
	if !billable {
		return nil
	}

	// Phase 2 — issue the lease's existing pre-activation draft (materialized
	// at create_lease by OnLeaseCreated) rather than always creating a fresh
	// invoice; falls back to Generate when no draft exists (grandfathered
	// leases / importer paths), so this call stays safe for every lease.
	inv, err := s.generator.IssueFirstInvoice(ctx, in) // pgx path — its own RunInTenantTx
	if err != nil {
		return err
	}
	if s.logger != nil && inv != nil {
		s.logger.Info("Generated First Invoice on lease activation (pgx)",
			sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
			sharedDomain.Field{Key: "invoice_id", Value: inv.ID.String()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()})
	} else if s.logger != nil && inv == nil {
		s.logger.Info("First Invoice already existed for lease (idempotent skip)",
			sharedDomain.Field{Key: "lease_id", Value: leaseID.String()})
	}
	return nil
}

// ensureRenterAccount is the IF-13 get-or-create step. Idempotent: a second
// activation (e.g. re-delivery of rental.lease.activated) finds the existing
// account and is a clean no-op — it never creates a duplicate.
func (s *FirstInvoiceOnActivation) ensureRenterAccount(ctx context.Context, in GenerateFirstInvoiceInput, tenantID, activatedBy sharedDomain.ID) error {
	existing, err := s.accounts.GetRenterAccountByLease(ctx, in.LeaseID, tenantID)
	if err == nil && existing != nil && existing.Account != nil {
		return nil // already exists — idempotent no-op
	}
	if err != nil && !sharedDomain.IsNotFoundError(err) {
		return fmt.Errorf("look up renter account for lease %s: %w", in.LeaseID, err)
	}

	if in.RenterID.IsEmpty() || in.PropertyID.IsEmpty() || in.OwnerID.IsEmpty() {
		return fmt.Errorf("cannot create renter account for lease %s: missing renter (%s), property (%s), or owner (%s)",
			in.LeaseID, in.RenterID, in.PropertyID, in.OwnerID)
	}

	_, err = s.accounts.CreateRenterAccount(ctx, CreateRenterAccountRequest{
		RenterID:        in.RenterID,
		LeaseID:         in.LeaseID,
		PropertyID:      in.PropertyID,
		OwnerID:         in.OwnerID,
		UnitID:          in.UnitID,
		EngagementID:    in.EngagementID,
		SecurityDeposit: in.SecurityDeposit,
		Currency:        in.Currency,
		RenterName:      in.ClientName,
		RenterEmail:     in.ClientEmail,
		RenterPhone:     in.RenterPhone,
	}, tenantID, activatedBy)
	if err != nil {
		return fmt.Errorf("create renter account for lease %s: %w", in.LeaseID, err)
	}
	return nil
}
