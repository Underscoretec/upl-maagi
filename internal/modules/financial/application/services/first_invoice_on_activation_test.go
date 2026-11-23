package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeCompositionResolver struct {
	in    GenerateFirstInvoiceInput
	ok    bool
	err   error
	calls int
}

func (f *fakeCompositionResolver) ResolveFirstInvoice(_ context.Context, _, _, _ sharedDomain.ID) (GenerateFirstInvoiceInput, bool, error) {
	f.calls++
	if f.err != nil {
		return GenerateFirstInvoiceInput{}, false, f.err
	}
	return f.in, f.ok, nil
}

// fakeFirstInvoiceGenerator implements the firstInvoiceGenerator port so these
// unit tests exercise the activation orchestration without the pgx pilot pool
// the concrete *FirstInvoiceGenerator requires (Phase 0 — §5.5a). It records
// how many times Generate/IssueFirstInvoice was called ("an invoice was
// generated/issued") and, separately, how many times GenerateDraft was called
// (Phase 2 — OnLeaseCreated).
type fakeFirstInvoiceGenerator struct {
	calls      int
	draftCalls int
	err        error
	draftErr   error
}

func (f *fakeFirstInvoiceGenerator) Generate(_ context.Context, _ GenerateFirstInvoiceInput) (*domain.Invoice, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return &domain.Invoice{}, nil
}

// IssueFirstInvoice delegates to Generate: OnLeaseActivated/OnLeaseSigned call
// this (Phase 2), so pre-Phase-2 tests asserting on `calls` keep working
// unchanged — the fake doesn't model the draft-vs-fresh-invoice distinction
// IssueFirstInvoice makes on the real generator (that distinction is covered
// by the generator's own integration tests).
func (f *fakeFirstInvoiceGenerator) IssueFirstInvoice(ctx context.Context, in GenerateFirstInvoiceInput) (*domain.Invoice, error) {
	return f.Generate(ctx, in)
}

func (f *fakeFirstInvoiceGenerator) GenerateDraft(_ context.Context, _ GenerateFirstInvoiceInput) (*domain.Invoice, error) {
	f.draftCalls++
	if f.draftErr != nil {
		return nil, f.draftErr
	}
	return &domain.Invoice{}, nil
}

type inlineTenantRunner struct{ gotTenant sharedDomain.ID }

func (r *inlineTenantRunner) RunInTenant(ctx context.Context, tenantID sharedDomain.ID, fn func(context.Context) error) error {
	r.gotTenant = tenantID
	return fn(ctx)
}

func newActivationSvc(resolver LeaseCompositionResolver, gen *fakeFirstInvoiceGenerator, runner TenantScopedRunner, enabled func() bool) *FirstInvoiceOnActivation {
	return NewFirstInvoiceOnActivation(resolver, gen, runner, enabled, nil)
}

func TestOnLeaseActivated_FlagOff_NoOp(t *testing.T) {
	resolver := &fakeCompositionResolver{in: sampleFirstInvoiceInput(), ok: true}
	gen := &fakeFirstInvoiceGenerator{}
	svc := newActivationSvc(resolver, gen, &inlineTenantRunner{}, func() bool { return false })

	err := svc.OnLeaseActivated(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, 0, resolver.calls, "flag off: resolver must not be called")
	assert.Equal(t, 0, gen.calls)
}

func TestOnLeaseActivated_GeneratesWhenResolvable(t *testing.T) {
	in := sampleFirstInvoiceInput()
	resolver := &fakeCompositionResolver{in: in, ok: true}
	gen := &fakeFirstInvoiceGenerator{}
	runner := &inlineTenantRunner{}
	svc := newActivationSvc(resolver, gen, runner, func() bool { return true })

	tenantID := sharedDomain.NewID()
	err := svc.OnLeaseActivated(context.Background(), in.LeaseID, tenantID, in.By)
	require.NoError(t, err)
	assert.Equal(t, 1, resolver.calls)
	assert.Equal(t, 1, gen.calls, "an issued First Invoice should be generated")
	assert.Equal(t, tenantID, runner.gotTenant, "resolve/ensure run in the lease's tenant context (RLS)")
}

func TestOnLeaseActivated_SkipsWhenNotResolvable(t *testing.T) {
	resolver := &fakeCompositionResolver{ok: false} // nothing to bill
	gen := &fakeFirstInvoiceGenerator{}
	svc := newActivationSvc(resolver, gen, &inlineTenantRunner{}, func() bool { return true })

	err := svc.OnLeaseActivated(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, 1, resolver.calls)
	assert.Equal(t, 0, gen.calls, "not resolvable -> no invoice")
}

func TestOnLeaseActivated_PropagatesResolverError(t *testing.T) {
	resolver := &fakeCompositionResolver{err: errors.New("boom")}
	gen := &fakeFirstInvoiceGenerator{}
	svc := newActivationSvc(resolver, gen, &inlineTenantRunner{}, func() bool { return true })

	err := svc.OnLeaseActivated(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID())
	require.Error(t, err)
	assert.Equal(t, 0, gen.calls)
}

// ---------------------------------------------------------------------------
// IF-13 — renter_account ensure-step
// ---------------------------------------------------------------------------

// fakeRenterAccountEnsurer is an in-memory RenterAccountEnsurer for unit
// tests: no DB, just records get/create calls.
type fakeRenterAccountEnsurer struct {
	existing  *RenterAccountResponse
	getErr    error
	createErr error
	created   []CreateRenterAccountRequest
	getCalls  int
}

func (f *fakeRenterAccountEnsurer) GetRenterAccountByLease(_ context.Context, _, _ sharedDomain.ID) (*RenterAccountResponse, error) {
	f.getCalls++
	return f.existing, f.getErr
}

func (f *fakeRenterAccountEnsurer) CreateRenterAccount(_ context.Context, req CreateRenterAccountRequest, _, _ sharedDomain.ID) (*RenterAccountResponse, error) {
	if f.createErr != nil {
		return nil, f.createErr
	}
	f.created = append(f.created, req)
	return &RenterAccountResponse{Account: &domain.RenterAccount{}}, nil
}

// fullFirstInvoiceInput extends sampleFirstInvoiceInput with the IF-13
// renter_account fields the ensure-step needs — a resolver that has fully
// resolved renter/property/owner data (the common, "everything worked" case).
func fullFirstInvoiceInput() GenerateFirstInvoiceInput {
	in := sampleFirstInvoiceInput()
	in.RenterID = sharedDomain.NewID()
	in.RenterPhone = "+2250708837777"
	in.PropertyID = sharedDomain.NewID()
	in.OwnerID = sharedDomain.NewID()
	in.SecurityDeposit = sharedDomain.NewMoneyFromMinorUnits(400_000, "XOF")
	return in
}

func TestOnLeaseActivated_IF13_CreatesAccountWhenMissing(t *testing.T) {
	in := fullFirstInvoiceInput()
	resolver := &fakeCompositionResolver{in: in, ok: true}
	gen := &fakeFirstInvoiceGenerator{}
	accounts := &fakeRenterAccountEnsurer{getErr: sharedDomain.NewNotFoundError("RenterAccount", in.LeaseID.String())}
	svc := newActivationSvc(resolver, gen, &inlineTenantRunner{}, func() bool { return true }).
		WithRenterAccountEnsurer(accounts)

	tenantID := sharedDomain.NewID()
	err := svc.OnLeaseActivated(context.Background(), in.LeaseID, tenantID, in.By)
	require.NoError(t, err)

	require.Len(t, accounts.created, 1, "missing account must be created before the invoice generates")
	got := accounts.created[0]
	assert.Equal(t, in.RenterID, got.RenterID)
	assert.Equal(t, in.LeaseID, got.LeaseID)
	assert.Equal(t, in.PropertyID, got.PropertyID)
	assert.Equal(t, in.OwnerID, got.OwnerID)
	assert.Equal(t, in.SecurityDeposit, got.SecurityDeposit)
	assert.Equal(t, in.Currency, got.Currency)
	assert.Equal(t, in.ClientName, got.RenterName)
	assert.Equal(t, in.ClientEmail, got.RenterEmail)
	assert.Equal(t, in.RenterPhone, got.RenterPhone)

	assert.Equal(t, 1, gen.calls, "the invoice must still generate once the account is ensured")
}

func TestOnLeaseActivated_IF13_IdempotentWhenAccountAlreadyExists(t *testing.T) {
	in := fullFirstInvoiceInput()
	resolver := &fakeCompositionResolver{in: in, ok: true}
	gen := &fakeFirstInvoiceGenerator{}
	accounts := &fakeRenterAccountEnsurer{existing: &RenterAccountResponse{Account: &domain.RenterAccount{}}}
	svc := newActivationSvc(resolver, gen, &inlineTenantRunner{}, func() bool { return true }).
		WithRenterAccountEnsurer(accounts)

	err := svc.OnLeaseActivated(context.Background(), in.LeaseID, sharedDomain.NewID(), in.By)
	require.NoError(t, err)

	assert.Equal(t, 1, accounts.getCalls)
	assert.Empty(t, accounts.created, "an existing account must not be duplicated")
	assert.Equal(t, 1, gen.calls, "the invoice still generates when the account already exists")
}

// TestOnLeaseActivated_IF13_MissingOwner_SkipsInvoiceNonFatally proves the
// non-fatal contract: when the resolved composition is missing the
// renter/property/owner ids the ensure-step needs (e.g. the property has no
// owner assigned), OnLeaseActivated must not error the whole event handler —
// it logs and cleanly skips generating the First Invoice for this activation,
// since an invoice with no renter_account to post against would be a silent
// ledger gap (this is exactly the IF-13 bug being fixed).
func TestOnLeaseActivated_IF13_MissingOwner_SkipsInvoiceNonFatally(t *testing.T) {
	in := sampleFirstInvoiceInput() // RenterID/PropertyID/OwnerID left at zero value
	resolver := &fakeCompositionResolver{in: in, ok: true}
	gen := &fakeFirstInvoiceGenerator{}
	accounts := &fakeRenterAccountEnsurer{getErr: sharedDomain.NewNotFoundError("RenterAccount", in.LeaseID.String())}
	svc := newActivationSvc(resolver, gen, &inlineTenantRunner{}, func() bool { return true }).
		WithRenterAccountEnsurer(accounts)

	err := svc.OnLeaseActivated(context.Background(), in.LeaseID, sharedDomain.NewID(), in.By)

	require.NoError(t, err, "a missing owner/renter must not fail the event handler")
	assert.Empty(t, accounts.created, "no account can be created without renter/property/owner")
	assert.Equal(t, 0, gen.calls, "no invoice must generate when the account could not be ensured")
}

// TestOnLeaseActivated_IF13_CreateAccountFails_SkipsInvoiceNonFatally covers
// the other failure mode: the ensurer's CreateRenterAccount call itself
// errors (e.g. a transient DB error) — same non-fatal contract.
func TestOnLeaseActivated_IF13_CreateAccountFails_SkipsInvoiceNonFatally(t *testing.T) {
	in := fullFirstInvoiceInput()
	resolver := &fakeCompositionResolver{in: in, ok: true}
	gen := &fakeFirstInvoiceGenerator{}
	accounts := &fakeRenterAccountEnsurer{
		getErr:    sharedDomain.NewNotFoundError("RenterAccount", in.LeaseID.String()),
		createErr: errors.New("db unavailable"),
	}
	svc := newActivationSvc(resolver, gen, &inlineTenantRunner{}, func() bool { return true }).
		WithRenterAccountEnsurer(accounts)

	err := svc.OnLeaseActivated(context.Background(), in.LeaseID, sharedDomain.NewID(), in.By)

	require.NoError(t, err)
	assert.Equal(t, 0, gen.calls)
}

// TestOnLeaseActivated_NoAccountsWired_BackCompat: existing callers that never
// wire a RenterAccountEnsurer (nil accounts) keep exactly the pre-IF-13
// behaviour — invoice generated, no account touched, no panic from a nil
// port.
func TestOnLeaseActivated_NoAccountsWired_BackCompat(t *testing.T) {
	in := sampleFirstInvoiceInput()
	resolver := &fakeCompositionResolver{in: in, ok: true}
	gen := &fakeFirstInvoiceGenerator{}
	svc := newActivationSvc(resolver, gen, &inlineTenantRunner{}, func() bool { return true }) // no WithRenterAccountEnsurer

	require.NotPanics(t, func() {
		err := svc.OnLeaseActivated(context.Background(), in.LeaseID, sharedDomain.NewID(), in.By)
		require.NoError(t, err)
	})
	assert.Equal(t, 1, gen.calls)
}

// ─── Phase 8 — OnLeaseSigned (lease-activation-flow design §9) ────────────────
// OnLeaseSigned must be an unchanged reuse of OnLeaseActivated's orchestration
// (same resolver + generator calls) so the First Invoice composition math is
// never duplicated between the sign-time and activation-time trigger points.

func TestOnLeaseSigned_GeneratesWhenResolvable(t *testing.T) {
	in := sampleFirstInvoiceInput()
	resolver := &fakeCompositionResolver{in: in, ok: true}
	gen := &fakeFirstInvoiceGenerator{}
	runner := &inlineTenantRunner{}
	svc := newActivationSvc(resolver, gen, runner, func() bool { return true })

	tenantID := sharedDomain.NewID()
	err := svc.OnLeaseSigned(context.Background(), in.LeaseID, tenantID, in.By)
	require.NoError(t, err)
	assert.Equal(t, 1, resolver.calls)
	assert.Equal(t, 1, gen.calls, "OnLeaseSigned should generate the First Invoice exactly like OnLeaseActivated")
}

// TestOnLeaseSigned_ThenOnLeaseActivated_Idempotent proves the "fires at both
// sign and activation" redundancy (kept intentionally as a safety net — see
// FirstInvoiceOnActivation.OnLeaseSigned godoc) never double-generates: the
// fake generator here just counts calls, but the real generator's own
// (lease, first, period_start) probe is what makes the second call a no-op in
// production — this test documents the expected call-count contract at the
// orchestration layer.
func TestOnLeaseSigned_FlagOff_NoOp(t *testing.T) {
	resolver := &fakeCompositionResolver{in: sampleFirstInvoiceInput(), ok: true}
	gen := &fakeFirstInvoiceGenerator{}
	svc := newActivationSvc(resolver, gen, &inlineTenantRunner{}, func() bool { return false })

	err := svc.OnLeaseSigned(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, 0, resolver.calls, "flag off: resolver must not be called")
	assert.Equal(t, 0, gen.calls)
}

// ─── OnLeaseCreated (prospect-to-renter migration): the First Invoice is ISSUED
// at create_lease (not a draft), reusing the activation path (ensure account +
// issue). The later sign/activate triggers then find it already issued. ───────

func TestOnLeaseCreated_FlagOff_NoOp(t *testing.T) {
	resolver := &fakeCompositionResolver{in: sampleFirstInvoiceInput(), ok: true}
	gen := &fakeFirstInvoiceGenerator{}
	svc := newActivationSvc(resolver, gen, &inlineTenantRunner{}, func() bool { return false })

	err := svc.OnLeaseCreated(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, 0, resolver.calls, "flag off: resolver must not be called")
	assert.Equal(t, 0, gen.calls, "flag off: no invoice")
}

func TestOnLeaseCreated_IssuesWhenResolvable(t *testing.T) {
	in := sampleFirstInvoiceInput()
	resolver := &fakeCompositionResolver{in: in, ok: true}
	gen := &fakeFirstInvoiceGenerator{}
	runner := &inlineTenantRunner{}
	svc := newActivationSvc(resolver, gen, runner, func() bool { return true })

	tenantID := sharedDomain.NewID()
	err := svc.OnLeaseCreated(context.Background(), in.LeaseID, tenantID, in.By)
	require.NoError(t, err)
	assert.Equal(t, 1, resolver.calls)
	assert.Equal(t, 1, gen.calls, "the first invoice is ISSUED at create_lease")
	assert.Equal(t, 0, gen.draftCalls, "create_lease no longer produces a draft")
	assert.Equal(t, tenantID, runner.gotTenant, "resolve runs in the lease's tenant context (RLS)")
}

func TestOnLeaseCreated_SkipsWhenNotResolvable(t *testing.T) {
	resolver := &fakeCompositionResolver{ok: false} // schedule-mode / nothing to bill
	gen := &fakeFirstInvoiceGenerator{}
	svc := newActivationSvc(resolver, gen, &inlineTenantRunner{}, func() bool { return true })

	err := svc.OnLeaseCreated(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, 1, resolver.calls)
	assert.Equal(t, 0, gen.calls, "not resolvable -> no invoice")
}

func TestOnLeaseCreated_PropagatesResolverError(t *testing.T) {
	resolver := &fakeCompositionResolver{err: errors.New("boom")}
	gen := &fakeFirstInvoiceGenerator{}
	svc := newActivationSvc(resolver, gen, &inlineTenantRunner{}, func() bool { return true })

	err := svc.OnLeaseCreated(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID())
	require.Error(t, err)
	assert.Equal(t, 0, gen.calls)
}

// OnLeaseCreated ensures the renter_account before issuing — the issued invoice
// posts the renter-AR charge, so the account must exist first (IF-13).
func TestOnLeaseCreated_EnsuresRenterAccountThenIssues(t *testing.T) {
	in := fullFirstInvoiceInput()
	resolver := &fakeCompositionResolver{in: in, ok: true}
	gen := &fakeFirstInvoiceGenerator{}
	accounts := &fakeRenterAccountEnsurer{getErr: sharedDomain.NewNotFoundError("RenterAccount", in.LeaseID.String())}
	svc := newActivationSvc(resolver, gen, &inlineTenantRunner{}, func() bool { return true }).
		WithRenterAccountEnsurer(accounts)

	err := svc.OnLeaseCreated(context.Background(), in.LeaseID, sharedDomain.NewID(), in.By)
	require.NoError(t, err)
	require.Len(t, accounts.created, 1, "the renter_account must be created before the invoice issues")
	assert.Equal(t, 1, gen.calls, "the first invoice is issued once the account is ensured")
}
