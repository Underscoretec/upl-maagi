package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── fakes ────────────────────────────────────────────────────────────────────

type fakeTaxAllocator struct {
	owners      map[sharedDomain.ID]sharedDomain.ID // instalment → owner
	planErr     error
	planned     map[sharedDomain.ID][]PlannedTaxAllocation // disbursement → planned (open)
	held        map[sharedDomain.ID]int64                  // owner → held by other drafts
	sent        []SentTaxAllocation
	sentCalls   int
	released    []sharedDomain.ID
	planCalls   int
	lastPlanReq TaxAllocationPlanRequest
}

func newFakeTaxAllocator() *fakeTaxAllocator {
	return &fakeTaxAllocator{owners: map[sharedDomain.ID]sharedDomain.ID{}, planned: map[sharedDomain.ID][]PlannedTaxAllocation{}, held: map[sharedDomain.ID]int64{}}
}

func (f *fakeTaxAllocator) Plan(_ context.Context, req TaxAllocationPlanRequest) ([]PlannedTaxAllocation, error) {
	f.planCalls++
	f.lastPlanReq = req
	if f.planErr != nil {
		return nil, f.planErr
	}
	out := make([]PlannedTaxAllocation, 0, len(req.Lines))
	for _, l := range req.Lines {
		out = append(out, PlannedTaxAllocation{ID: sharedDomain.NewID(), InstallmentID: l.ObligationID, DossierID: sharedDomain.NewID(),
			OwnerID: f.owners[l.ObligationID], Amount: l.FromReserve + l.Advance, FromReserve: l.FromReserve, Advance: l.Advance, Currency: req.Currency,
			FiscalYear: 2026, InstallmentNumber: 1})
	}
	f.planned[req.DisbursementID] = out
	return out, nil
}

func (f *fakeTaxAllocator) PlannedFromReserve(_ context.Context, _ sharedDomain.ID, _ *sharedDomain.ID, ownerIDs []sharedDomain.ID) (map[sharedDomain.ID]int64, error) {
	out := map[sharedDomain.ID]int64{}
	for _, o := range ownerIDs {
		out[o] = f.held[o]
	}
	return out, nil
}

func (f *fakeTaxAllocator) Open(_ context.Context, _ sharedDomain.ID, id sharedDomain.ID) ([]PlannedTaxAllocation, error) {
	return f.planned[id], nil
}

func (f *fakeTaxAllocator) MarkSent(_ context.Context, _ sharedDomain.ID, id sharedDomain.ID, sent []SentTaxAllocation, _ time.Time, _ sharedDomain.ID) error {
	f.sentCalls++
	f.sent = append(f.sent, sent...)
	delete(f.planned, id)
	return nil
}

func (f *fakeTaxAllocator) Release(_ context.Context, _ sharedDomain.ID, id sharedDomain.ID) error {
	f.released = append(f.released, id)
	delete(f.planned, id)
	return nil
}

func (f *fakeTaxAllocator) ForDisbursements(context.Context, sharedDomain.ID, []sharedDomain.ID) (map[string][]TaxAllocationView, error) {
	return map[string][]TaxAllocationView{}, nil
}

type fakeTaxReserves struct {
	reserve map[sharedDomain.ID]int64
	locked  []sharedDomain.ID
	paid    []TaxReservePayment
	payErr  error
}

func (f *fakeTaxReserves) LockOwnerReserve(_ context.Context, _ sharedDomain.ID, owner sharedDomain.ID) (sharedDomain.Money, error) {
	f.locked = append(f.locked, owner)
	return sharedDomain.NewMoneyFromMinorUnits(f.reserve[owner], "XOF"), nil
}

func (f *fakeTaxReserves) PayFromReserve(_ context.Context, p TaxReservePayment) (*TaxReservePosting, error) {
	if f.payErr != nil {
		return nil, f.payErr
	}
	f.paid = append(f.paid, p)
	return &TaxReservePosting{TransactionID: TaxReservePaymentTransactionID(p.TenantID, p.SourceID)}, nil
}

type fakeDisbPayments struct{ created []*domain.DisbursementPayment }

func (f *fakeDisbPayments) Create(_ context.Context, p *domain.DisbursementPayment) error {
	f.created = append(f.created, p)
	return nil
}

func (f *fakeDisbPayments) ListByDisbursement(context.Context, sharedDomain.ID, sharedDomain.ID) ([]*domain.DisbursementPayment, error) {
	return nil, nil
}

type taxPaymentFixture struct {
	svc       *DisbursementService
	repo      *mockDisbursementRepo
	txSvc     *mockDisbTransactionSvc
	allocator *fakeTaxAllocator
	reserves  *fakeTaxReserves
	payments  *fakeDisbPayments
	ownerA    sharedDomain.ID
	ownerB    sharedDomain.ID
	instA     sharedDomain.ID
	instB     sharedDomain.ID
	tenant    sharedDomain.ID
	user      sharedDomain.ID
}

func newTaxPaymentFixture(t *testing.T) *taxPaymentFixture {
	svc, repo, _, _, txSvc, _ := newDisbursementSvcFixture(t)
	f := &taxPaymentFixture{svc: svc, repo: repo, txSvc: txSvc, allocator: newFakeTaxAllocator(),
		reserves: &fakeTaxReserves{reserve: map[sharedDomain.ID]int64{}}, payments: &fakeDisbPayments{},
		ownerA: sharedDomain.NewID(), ownerB: sharedDomain.NewID(), instA: sharedDomain.NewID(), instB: sharedDomain.NewID(),
		tenant: sharedDomain.NewID(), user: sharedDomain.NewID()}
	f.allocator.owners[f.instA], f.allocator.owners[f.instB] = f.ownerA, f.ownerB
	svc.WithTaxAllocations(f.allocator, f.reserves).WithPaymentRepository(f.payments)
	return f
}

func taxPaymentReq(amount int64, lines ...TaxAllocationLine) CreateDisbursementRequest {
	return CreateDisbursementRequest{PayeeType: "tax_authority", PayeeID: sharedDomain.NewID(),
		Amount: sharedDomain.NewMoneyFromMinorUnits(amount, "XOF"), Method: "bank_transfer", TaxAllocations: lines}
}

// ─── create ───────────────────────────────────────────────────────────────────

func TestTaxPayment_RequiresAllocations(t *testing.T) {
	f := newTaxPaymentFixture(t)
	_, err := f.svc.Create(context.Background(), taxPaymentReq(1000), f.tenant, f.user)
	assert.ErrorIs(t, err, ErrTaxAllocationsRequired, "a payment to the tax authority is made on the owners' behalf")

	owner := validCreateReq()
	owner.TaxAllocations = []TaxAllocationLine{{ObligationID: f.instA, FromReserve: 1}}
	_, err = f.svc.Create(context.Background(), owner, f.tenant, f.user)
	assert.ErrorIs(t, err, ErrTaxAllocationsOnlyForTaxAuthority)
}

func TestTaxPayment_RefusesBadLines(t *testing.T) {
	f := newTaxPaymentFixture(t)
	ctx := context.Background()
	_, err := f.svc.Create(ctx, taxPaymentReq(900, TaxAllocationLine{ObligationID: f.instA, FromReserve: 1000}), f.tenant, f.user)
	assert.ErrorIs(t, err, ErrTaxPaymentAmountMismatch)
	_, err = f.svc.Create(ctx, taxPaymentReq(1000, TaxAllocationLine{ObligationID: f.instA, FromReserve: 500, Advance: 500}), f.tenant, f.user)
	assert.ErrorIs(t, err, ErrTaxPaymentAdvanceNotAvailable, "no advance without the advance service")
	_, err = f.svc.Create(ctx, taxPaymentReq(1000, TaxAllocationLine{ObligationID: f.instA, FromReserve: 500},
		TaxAllocationLine{ObligationID: f.instA, FromReserve: 500}), f.tenant, f.user)
	assert.ErrorIs(t, err, ErrTaxPaymentInvalidAllocation, "an instalment is named once")
	assert.Zero(t, f.allocator.planCalls)
}

func TestTaxPayment_ChecksEachOwnersReserveLessOtherDrafts(t *testing.T) {
	f := newTaxPaymentFixture(t)
	ctx := context.Background()
	f.reserves.reserve[f.ownerA] = 10_000
	f.reserves.reserve[f.ownerB] = 5_000
	f.allocator.held[f.ownerB] = 2_000 // another open draft holds part of B's reserve

	_, err := f.svc.Create(ctx, taxPaymentReq(13_000,
		TaxAllocationLine{ObligationID: f.instA, FromReserve: 9_000},
		TaxAllocationLine{ObligationID: f.instB, FromReserve: 4_000}), f.tenant, f.user)
	assert.ErrorIs(t, err, ErrTaxPaymentReserveInsufficient, "B has 5 000 less 2 000 held elsewhere")

	d, err := f.svc.Create(ctx, taxPaymentReq(12_000,
		TaxAllocationLine{ObligationID: f.instA, FromReserve: 9_000},
		TaxAllocationLine{ObligationID: f.instB, FromReserve: 3_000}), f.tenant, f.user)
	require.NoError(t, err)
	assert.Equal(t, domain.DisbursementStatusDraft, d.Status)
	assert.Equal(t, "tax_payment", d.SourceType)
	assert.Equal(t, d.ID, f.allocator.lastPlanReq.DisbursementID)
	assert.Equal(t, sharedDomain.TaxAuthorityPayeeID(f.tenant, ""), d.PayeeID)
	// Owner accounts are locked in owner id order (after the instalments, locked by the tax module).
	last := f.reserves.locked[len(f.reserves.locked)-2:]
	assert.True(t, last[0].String() < last[1].String())
}

// ─── send, cancel ─────────────────────────────────────────────────────────────

func TestTaxPayment_SendPaysFromReservesAndPostsReservePart(t *testing.T) {
	f := newTaxPaymentFixture(t)
	ctx := context.Background()
	f.reserves.reserve[f.ownerA], f.reserves.reserve[f.ownerB] = 10_000, 10_000
	d, err := f.svc.Create(ctx, taxPaymentReq(7_000,
		TaxAllocationLine{ObligationID: f.instA, FromReserve: 4_000},
		TaxAllocationLine{ObligationID: f.instB, FromReserve: 3_000}), f.tenant, f.user)
	require.NoError(t, err)
	_, err = f.svc.Transition(ctx, d.ID, ActionRequestSignature, TransitionPayload{}, f.tenant, f.user)
	require.NoError(t, err)

	f.svc.WithChannelValidator(func(context.Context, sharedDomain.ID, string) bool { return true })
	_, _, err = f.svc.RecordPayment(ctx, d.ID, domain.PaymentInput{Channel: "bank_transfer"}, f.tenant, f.user)
	assert.ErrorIs(t, err, ErrDisbursementPaysTaxInFull, "a tax payment is sent in one go")

	sent, err := f.svc.Transition(ctx, d.ID, ActionMarkDeposited, TransitionPayload{DepositReference: "VIR-1"}, f.tenant, f.user)
	require.NoError(t, err)
	assert.Equal(t, domain.DisbursementStatusDeposited, sent.Status)
	require.Len(t, f.reserves.paid, 2, "one reserve leg per allocation")
	for _, p := range f.reserves.paid {
		assert.False(t, p.SourceID.IsEmpty(), "sourced on the allocation")
	}
	require.Len(t, f.allocator.sent, 2)
	for _, s := range f.allocator.sent {
		require.NotNil(t, s.LedgerTransactionID)
	}
	assert.Equal(t, int64(7_000), f.txSvc.lastReq.Metadata["from_reserve_amount"], "the projector posts no agency cost for the reserve part")
	assert.Equal(t, domain.CategoryTaxPayment, f.txSvc.lastReq.Category)
	assert.Len(t, f.payments.created, 1)
}

func TestTaxPayment_CancelReleasesAllocations(t *testing.T) {
	f := newTaxPaymentFixture(t)
	ctx := context.Background()
	f.reserves.reserve[f.ownerA] = 10_000
	d, err := f.svc.Create(ctx, taxPaymentReq(4_000, TaxAllocationLine{ObligationID: f.instA, FromReserve: 4_000}), f.tenant, f.user)
	require.NoError(t, err)

	amt := sharedDomain.NewMoneyFromMinorUnits(3_000, "XOF")
	_, err = f.svc.UpdateDraft(ctx, d.ID, UpdateDraftFields{Amount: &amt}, f.tenant, f.user)
	assert.ErrorIs(t, err, ErrTaxPaymentAmountMismatch, "the amount follows the allocations")

	_, err = f.svc.Transition(ctx, d.ID, ActionCancel, TransitionPayload{Reason: "wrong post"}, f.tenant, f.user)
	require.NoError(t, err)
	assert.Equal(t, []sharedDomain.ID{d.ID}, f.allocator.released)
	assert.Empty(t, f.reserves.paid)
}

func TestTaxPayment_LegacyDraftWithoutAllocationsPostsTheOldWay(t *testing.T) {
	f := newTaxPaymentFixture(t)
	ctx := context.Background()
	// A draft made before P0.4b: no allocations. It still sends, the whole amount as the agency's cost.
	d, err := domain.NewDisbursement(f.tenant, f.user, domain.PayeeTypeTaxAuthority, sharedDomain.TaxAuthorityPayeeID(f.tenant, ""),
		[]byte(`{}`), sharedDomain.NewMoneyFromMinorUnits(5_000, "XOF"), domain.DisbursementMethodCash, nil, nil)
	require.NoError(t, err)
	require.NoError(t, f.repo.Create(ctx, d))
	_, err = f.svc.Transition(ctx, d.ID, ActionRequestSignature, TransitionPayload{}, f.tenant, f.user)
	require.NoError(t, err)
	_, err = f.svc.Transition(ctx, d.ID, ActionMarkDeposited, TransitionPayload{DepositReference: "OLD"}, f.tenant, f.user)
	require.NoError(t, err)
	assert.Empty(t, f.reserves.paid)
	assert.Nil(t, f.txSvc.lastReq.Metadata["from_reserve_amount"])
}

func TestTaxPayment_AllocationsDraftThatLostItsAllocationsIsNotSent(t *testing.T) {
	f := newTaxPaymentFixture(t)
	ctx := context.Background()
	// Saved through the allocations path (source tax_payment) but its allocations never committed: sending it
	// must not post the whole amount as the agency's own cost.
	d, err := domain.NewDisbursement(f.tenant, f.user, domain.PayeeTypeTaxAuthority, sharedDomain.TaxAuthorityPayeeID(f.tenant, ""),
		[]byte(`{}`), sharedDomain.NewMoneyFromMinorUnits(5_000, "XOF"), domain.DisbursementMethodCash, nil, nil)
	require.NoError(t, err)
	d.SourceType = "tax_payment"
	require.NoError(t, f.repo.Create(ctx, d))
	_, err = f.svc.Transition(ctx, d.ID, ActionRequestSignature, TransitionPayload{}, f.tenant, f.user)
	require.NoError(t, err)
	_, err = f.svc.Transition(ctx, d.ID, ActionMarkDeposited, TransitionPayload{DepositReference: "LOST"}, f.tenant, f.user)
	assert.ErrorIs(t, err, ErrTaxAllocationsRequired)
	assert.Empty(t, f.reserves.paid)
}

// ─── shortfall advances (P0.4c) ───────────────────────────────────────────────

type fakeTaxAdvances struct {
	byID      map[sharedDomain.ID]*domain.OwnerAdvance
	requested []TaxAdvanceRequest
	paid      []sharedDomain.ID
	withdrawn []sharedDomain.ID
}

func (f *fakeTaxAdvances) RequestTaxAdvanceTx(_ context.Context, req TaxAdvanceRequest) (*domain.OwnerAdvance, error) {
	f.requested = append(f.requested, req)
	a := &domain.OwnerAdvance{OwnerID: req.OwnerID, PrincipalAmount: req.Amount, Status: domain.AdvanceRequested}
	a.ID = TaxAdvanceID(req.TenantID, req.DisbursementID, req.OwnerID)
	f.byID[a.ID] = a
	return a, nil
}

func (f *fakeTaxAdvances) TaxAdvanceTx(_ context.Context, tenantID, disbursementID, ownerID sharedDomain.ID) (*domain.OwnerAdvance, error) {
	a, ok := f.byID[TaxAdvanceID(tenantID, disbursementID, ownerID)]
	if !ok {
		return nil, sharedDomain.NewDomainError("advance_not_found", "not found")
	}
	return a, nil
}

func (f *fakeTaxAdvances) PayTaxAdvanceTx(_ context.Context, a *domain.OwnerAdvance, at time.Time, _ sharedDomain.ID) error {
	f.paid = append(f.paid, a.ID)
	return a.DisburseFromAgencyFunds(at)
}

func (f *fakeTaxAdvances) WithdrawTaxAdvanceTx(_ context.Context, a *domain.OwnerAdvance, by sharedDomain.ID) error {
	f.withdrawn = append(f.withdrawn, a.ID)
	return a.Withdraw(by, "cancelled")
}

func withTaxAdvances(f *taxPaymentFixture) *fakeTaxAdvances {
	adv := &fakeTaxAdvances{byID: map[sharedDomain.ID]*domain.OwnerAdvance{}}
	f.svc.WithTaxAdvances(adv)
	return adv
}

func TestTaxPayment_AdvanceRequestedWithTheDraftOnePerOwner(t *testing.T) {
	f := newTaxPaymentFixture(t)
	adv := withTaxAdvances(f)
	ctx := context.Background()
	f.reserves.reserve[f.ownerA] = 3_000
	// The advance part is not checked against the reserve: only the reserve part is.
	d, err := f.svc.Create(ctx, taxPaymentReq(10_000,
		TaxAllocationLine{ObligationID: f.instA, FromReserve: 3_000, Advance: 5_000},
		TaxAllocationLine{ObligationID: f.instB, Advance: 2_000}), f.tenant, f.user)
	require.NoError(t, err)
	require.Len(t, adv.requested, 2, "one advance per owner")
	byOwner := map[sharedDomain.ID]int64{}
	for _, r := range adv.requested {
		byOwner[r.OwnerID] = r.Amount.Amount
		assert.Equal(t, d.ID, r.DisbursementID)
		assert.Equal(t, "1/2026", r.Instalments)
	}
	assert.Equal(t, map[sharedDomain.ID]int64{f.ownerA: 5_000, f.ownerB: 2_000}, byOwner)
}

func TestTaxPayment_SendWaitsForTheAdvanceThenPaysIt(t *testing.T) {
	f := newTaxPaymentFixture(t)
	adv := withTaxAdvances(f)
	ctx := context.Background()
	f.reserves.reserve[f.ownerA] = 3_000
	d, err := f.svc.Create(ctx, taxPaymentReq(8_000,
		TaxAllocationLine{ObligationID: f.instA, FromReserve: 3_000, Advance: 5_000}), f.tenant, f.user)
	require.NoError(t, err)
	_, err = f.svc.Transition(ctx, d.ID, ActionRequestSignature, TransitionPayload{}, f.tenant, f.user)
	require.NoError(t, err)

	_, err = f.svc.Transition(ctx, d.ID, ActionMarkDeposited, TransitionPayload{DepositReference: "VIR-1"}, f.tenant, f.user)
	assert.ErrorIs(t, err, ErrTaxPaymentAdvancePending, "not sent while the advance waits for approval")
	assert.Empty(t, f.reserves.paid)

	a := adv.byID[TaxAdvanceID(f.tenant, d.ID, f.ownerA)]
	require.NoError(t, a.Approve(f.user))
	sent, err := f.svc.Transition(ctx, d.ID, ActionMarkDeposited, TransitionPayload{DepositReference: "VIR-1"}, f.tenant, f.user)
	require.NoError(t, err)
	assert.Equal(t, domain.DisbursementStatusDeposited, sent.Status)
	assert.Equal(t, []sharedDomain.ID{a.ID}, adv.paid)
	assert.Equal(t, domain.AdvanceDisbursed, a.Status)
	assert.Equal(t, int64(3_000), f.txSvc.lastReq.Metadata["from_reserve_amount"])
	assert.Equal(t, int64(5_000), f.txSvc.lastReq.Metadata["advance_amount"], "the projector posts the advanced part as the agency's")
}

func TestTaxPayment_RejectedAdvanceBlocksTheSend(t *testing.T) {
	f := newTaxPaymentFixture(t)
	adv := withTaxAdvances(f)
	ctx := context.Background()
	d, err := f.svc.Create(ctx, taxPaymentReq(5_000, TaxAllocationLine{ObligationID: f.instA, Advance: 5_000}), f.tenant, f.user)
	require.NoError(t, err)
	_, err = f.svc.Transition(ctx, d.ID, ActionRequestSignature, TransitionPayload{}, f.tenant, f.user)
	require.NoError(t, err)
	require.NoError(t, adv.byID[TaxAdvanceID(f.tenant, d.ID, f.ownerA)].Reject(f.user, "no"))
	_, err = f.svc.Transition(ctx, d.ID, ActionMarkDeposited, TransitionPayload{DepositReference: "VIR-1"}, f.tenant, f.user)
	assert.ErrorIs(t, err, ErrTaxPaymentAdvanceRejected)
}

func TestTaxPayment_CancelWithdrawsTheAdvance(t *testing.T) {
	f := newTaxPaymentFixture(t)
	adv := withTaxAdvances(f)
	ctx := context.Background()
	d, err := f.svc.Create(ctx, taxPaymentReq(5_000, TaxAllocationLine{ObligationID: f.instA, Advance: 5_000}), f.tenant, f.user)
	require.NoError(t, err)
	a := adv.byID[TaxAdvanceID(f.tenant, d.ID, f.ownerA)]
	require.NoError(t, a.Approve(f.user))
	_, err = f.svc.Transition(ctx, d.ID, ActionCancel, TransitionPayload{Reason: "wrong post"}, f.tenant, f.user)
	require.NoError(t, err)
	assert.Equal(t, []sharedDomain.ID{a.ID}, adv.withdrawn)
	assert.Equal(t, domain.AdvanceRejected, a.Status, "an approved advance not paid yet is withdrawn")
	assert.Equal(t, []sharedDomain.ID{d.ID}, f.allocator.released)
}
