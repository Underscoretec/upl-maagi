package services

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/config"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Mock: DisbursementRepository ────────────────────────────────────────────

type mockDisbursementRepo struct {
	disbursements map[sharedDomain.ID]*domain.Disbursement
	createErr     error
	findErr       error
	updateErr     error
	createCalled  int
	updateCalled  int
}

func newMockDisbursementRepo() *mockDisbursementRepo {
	return &mockDisbursementRepo{disbursements: make(map[sharedDomain.ID]*domain.Disbursement)}
}

func (m *mockDisbursementRepo) Create(_ context.Context, d *domain.Disbursement) error {
	m.createCalled++
	if m.createErr != nil {
		return m.createErr
	}
	m.disbursements[d.ID] = d
	return nil
}

func (m *mockDisbursementRepo) FindByID(_ context.Context, id, tenantID sharedDomain.ID) (*domain.Disbursement, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	d, ok := m.disbursements[id]
	if !ok || d.TenantID != tenantID {
		return nil, domain.ErrDisbursementNotFound
	}
	// Return a copy so mutations in-test don't affect stored state.
	cp := *d
	return &cp, nil
}

func (m *mockDisbursementRepo) Update(_ context.Context, d *domain.Disbursement) error {
	m.updateCalled++
	if m.updateErr != nil {
		return m.updateErr
	}
	m.disbursements[d.ID] = d
	return nil
}

// GetByIDForUpdate is the ctx-only tx-composable read used by the driver-free
// Transition (disbursementTxWriter port). The mock ignores locking and returns a
// copy — identical semantics to FindByID.
func (m *mockDisbursementRepo) GetByIDForUpdate(_ context.Context, id, tenantID sharedDomain.ID) (*domain.Disbursement, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	d, ok := m.disbursements[id]
	if !ok || d.TenantID != tenantID {
		return nil, domain.ErrDisbursementNotFound
	}
	cp := *d
	return &cp, nil
}

func (m *mockDisbursementRepo) List(_ context.Context, _ domain.DisbursementFilters, tenantID sharedDomain.ID) ([]*domain.Disbursement, int64, error) {
	var out []*domain.Disbursement
	for _, d := range m.disbursements {
		if d.TenantID == tenantID {
			cp := *d
			out = append(out, &cp)
		}
	}
	return out, int64(len(out)), nil
}

// ─── Mock: PartyAccountRepository ──────────────────────────────────────

type mockDestinationRepoForDisb struct {
	destinations map[sharedDomain.ID]*domain.PartyAccount
	findErr      error
}

func newMockDestinationRepoForDisb() *mockDestinationRepoForDisb {
	return &mockDestinationRepoForDisb{destinations: make(map[sharedDomain.ID]*domain.PartyAccount)}
}

func (m *mockDestinationRepoForDisb) Create(_ context.Context, d *domain.PartyAccount) error {
	m.destinations[d.ID] = d
	return nil
}

func (m *mockDestinationRepoForDisb) FindByID(_ context.Context, id, tenantID sharedDomain.ID) (*domain.PartyAccount, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	d, ok := m.destinations[id]
	if !ok || d.TenantID != tenantID {
		return nil, domain.ErrPartyAccountNotFound
	}
	cp := *d
	return &cp, nil
}

func (m *mockDestinationRepoForDisb) Update(_ context.Context, d *domain.PartyAccount) error {
	m.destinations[d.ID] = d
	return nil
}

func (m *mockDestinationRepoForDisb) FindActiveByHolders(_ context.Context, _ domain.HolderType, _ []sharedDomain.ID, _ sharedDomain.ID) ([]*domain.PartyAccount, error) {
	return nil, nil
}

func (m *mockDestinationRepoForDisb) FindActiveByHolder(_ context.Context, _ domain.HolderType, _, _ sharedDomain.ID) ([]*domain.PartyAccount, error) {
	return nil, nil
}

func (m *mockDestinationRepoForDisb) FindPrimaryForHolder(_ context.Context, _ domain.HolderType, holderID sharedDomain.ID, kind domain.DestinationKind, _ sharedDomain.ID) (*domain.PartyAccount, error) {
	for _, d := range m.destinations {
		if d.HolderID == holderID && d.Kind == kind && d.IsPrimary {
			cp := *d
			return &cp, nil
		}
	}
	return nil, domain.ErrPartyAccountNoPrimary
}

func (m *mockDestinationRepoForDisb) SoftDelete(_ context.Context, _, _ sharedDomain.ID, _ sharedDomain.ID) error {
	return nil
}

// ─── Mock: PayeeResolver ──────────────────────────────────────────────────────

type mockPayeeResolver struct {
	resolveErr error
	called     int
}

func (m *mockPayeeResolver) Resolve(_ context.Context, _ domain.PayeeType, _ sharedDomain.ID, _ sharedDomain.ID) (map[string]interface{}, error) {
	m.called++
	if m.resolveErr != nil {
		return nil, m.resolveErr
	}
	return map[string]interface{}{"name": "Test Payee"}, nil
}

// ─── Mock: PayoutTransactionCreator ──────────────────────────────────────────

type mockDisbTransactionSvc struct {
	called  int
	lastReq CreateTransactionRequest
	err     error
}

// CreateTransactionCtx is the driver-free port method the converted
// DisbursementService.Transition calls (disbursementTransactionCreator).
func (m *mockDisbTransactionSvc) CreateTransactionCtx(
	_ context.Context,
	req CreateTransactionRequest,
	_ sharedDomain.ID,
	_ sharedDomain.ID,
) (*domain.Transaction, error) {
	m.called++
	m.lastReq = req
	if m.err != nil {
		return nil, m.err
	}
	tx := &domain.Transaction{}
	tx.AggregateRoot.ID = sharedDomain.NewID()
	return tx, nil
}

// ─── Mock: disbursementLedgerProjector ───────────────────────────────────────

type mockDisbLedgerProjector struct {
	called int
	err    error
}

// ProjectInlineCtx is the driver-free port method Transition calls
// (disbursementLedgerProjector).
func (m *mockDisbLedgerProjector) ProjectInlineCtx(_ context.Context, _ *domain.Transaction) error {
	m.called++
	return m.err
}

// ─── Service factory helper ───────────────────────────────────────────────────

func newDisbursementSvcFixture(t *testing.T) (
	*DisbursementService,
	*mockDisbursementRepo,
	*mockDestinationRepoForDisb,
	*mockPayeeResolver,
	*mockDisbTransactionSvc,
	*mockDisbLedgerProjector,
) {
	t.Helper()

	disbRepo := newMockDisbursementRepo()
	destRepo := newMockDestinationRepoForDisb()
	resolver := &mockPayeeResolver{}
	txSvc := &mockDisbTransactionSvc{}
	projector := &mockDisbLedgerProjector{}

	// Driver-free: the service takes a persistence.TxManager. inlineTxManager
	// (vendor_service_test.go) runs the unit-of-work callback inline against the
	// mocked ctx-only repos, exactly as a real WithinTenantTx would — no pgx pool
	// needed for these application-layer assertions.
	svc := NewDisbursementService(
		disbRepo,
		destRepo,
		txSvc,
		projector,
		&mockLogger{},
		resolver,
	)
	svc.WithDisbursementPgxWriter(disbRepo).WithTxManager(inlineTxManager{})
	return svc, disbRepo, destRepo, resolver, txSvc, projector
}

// ─── Helper ───────────────────────────────────────────────────────────────────

func validCreateReq() CreateDisbursementRequest {
	return CreateDisbursementRequest{
		PayeeType: "owner",
		PayeeID:   sharedDomain.NewID(),
		Amount:    sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		Method:    "bank_transfer",
		Notes:     "monthly payout",
	}
}

// ─── Create tests ─────────────────────────────────────────────────────────────

func TestDisbursementCreate_Success(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	req := validCreateReq()
	d, err := svc.Create(context.Background(), req, tenantID, userID)

	require.NoError(t, err)
	require.NotNil(t, d)
	assert.Equal(t, domain.DisbursementStatusDraft, d.Status)
	assert.Equal(t, domain.PayeeTypeOwner, d.PayeeType)
	assert.Equal(t, domain.DisbursementMethodBankTransfer, d.Method)
	assert.Equal(t, 1, disbRepo.createCalled)
}

func TestDisbursementCreate_InvalidPayeeType(t *testing.T) {
	svc, _, _, _, _, _ := newDisbursementSvcFixture(t)
	req := validCreateReq()
	req.PayeeType = "alien"

	_, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())
	require.Error(t, err)
	de, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok, "expected DomainError")
	assert.Equal(t, "invalid_payee_type", de.Type)
}

func TestDisbursementCreate_InvalidMethod(t *testing.T) {
	svc, _, _, _, _, _ := newDisbursementSvcFixture(t)
	req := validCreateReq()
	req.Method = "telepathy"

	_, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())
	require.Error(t, err)
	de, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok)
	assert.Equal(t, "invalid_disbursement_method", de.Type)
}

func TestDisbursementCreate_DestinationNotFound(t *testing.T) {
	svc, _, _, _, _, _ := newDisbursementSvcFixture(t)
	req := validCreateReq()
	missingID := sharedDomain.NewID()
	req.DestinationID = &missingID

	_, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())
	require.Error(t, err)
}

func TestDisbursementCreate_DestinationPayeeMismatch(t *testing.T) {
	svc, _, destRepo, _, _, _ := newDisbursementSvcFixture(t)
	tenantID := sharedDomain.NewID()

	// Create destination for a DIFFERENT payee.
	otherPayeeID := sharedDomain.NewID()
	dest, err := domain.NewBankAccountDestination(
		tenantID, sharedDomain.NewID(),
		domain.HolderTypeOwner, otherPayeeID, "Other Payee",
		domain.BankAccountDetails{BankName: "Test Bank", AccountNumber: "12345", AccountName: "Other Payee"},
		false, "XOF",
	)
	require.NoError(t, err)
	_ = destRepo.Create(context.Background(), dest)

	req := validCreateReq()
	// req.PayeeID differs from otherPayeeID
	req.DestinationID = &dest.ID

	_, err = svc.Create(context.Background(), req, tenantID, sharedDomain.NewID())
	require.Error(t, err)
	de, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok)
	assert.Equal(t, "destination_payee_id_mismatch", de.Type)
}

func TestDisbursementCreate_CollectionOnlyAccountIsNotAPayoutDestination(t *testing.T) {
	svc, _, destRepo, _, _, _ := newDisbursementSvcFixture(t)
	tenantID := sharedDomain.NewID()
	payeeID := sharedDomain.NewID()

	dest, err := domain.NewBankAccountDestination(
		tenantID, sharedDomain.NewID(),
		domain.HolderTypeOwner, payeeID, "Payee",
		domain.BankAccountDetails{BankName: "Bank", AccountNumber: "999", AccountName: "Payee"},
		false, "XOF",
	)
	require.NoError(t, err)
	dest.Purposes = []domain.AccountPurpose{domain.AccountPurposeCollection}
	_ = destRepo.Create(context.Background(), dest)

	req := validCreateReq()
	req.PayeeID = payeeID
	req.DestinationID = &dest.ID

	_, err = svc.Create(context.Background(), req, tenantID, sharedDomain.NewID())
	require.Error(t, err)
	de, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok)
	assert.Equal(t, "destination_not_for_payout", de.Type)
}

func TestDisbursementCreate_AgencyAccountIsNotAPayeeDestination(t *testing.T) {
	svc, _, destRepo, _, _, _ := newDisbursementSvcFixture(t)
	tenantID := sharedDomain.NewID()

	dest, err := domain.NewBankAccountDestination(
		tenantID, sharedDomain.NewID(),
		domain.HolderTypeAgency, tenantID, "Agency",
		domain.BankAccountDetails{BankName: "Bank", AccountNumber: "999", AccountName: "Agency"},
		true, "XOF",
	)
	require.NoError(t, err)
	_ = destRepo.Create(context.Background(), dest)

	req := validCreateReq()
	req.DestinationID = &dest.ID

	_, err = svc.Create(context.Background(), req, tenantID, sharedDomain.NewID())
	require.Error(t, err)
	de, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok)
	assert.Equal(t, "destination_payee_type_mismatch", de.Type)
}

func TestDisbursementCreate_DestinationCurrencyMismatch(t *testing.T) {
	svc, _, destRepo, _, _, _ := newDisbursementSvcFixture(t)
	tenantID := sharedDomain.NewID()
	payeeID := sharedDomain.NewID()

	dest, err := domain.NewBankAccountDestination(
		tenantID, sharedDomain.NewID(),
		domain.HolderTypeOwner, payeeID, "Payee",
		domain.BankAccountDetails{BankName: "Bank", AccountNumber: "999", AccountName: "Payee"},
		false, "EUR", // destination is EUR
	)
	require.NoError(t, err)
	_ = destRepo.Create(context.Background(), dest)

	req := validCreateReq()
	req.PayeeID = payeeID
	req.Amount = sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF") // request is XOF
	req.DestinationID = &dest.ID

	_, err = svc.Create(context.Background(), req, tenantID, sharedDomain.NewID())
	require.Error(t, err)
	de, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok)
	assert.Equal(t, "destination_currency_mismatch", de.Type)
}

// ─── Transition: pre-tx rejection guards ────────────────────────────────────────
//
// Coverage note (Phase-B pgx flip): the happy-path Transition cases that reach
// RunInTenantTx now require a live pgx pool and were moved to the pgx-wired
// integration suite in
// internal/modules/financial/integration_tests/disbursement_lifecycle_test.go:
//   - TestDisbursementTransition_FullLifecycle                → TestDisbursementLifecycle_HappyPath
//   - TestDisbursementTransition_Cancel_FromDraft             → TestDisbursementLifecycle_Cancel_FromDraft
//   - TestDisbursementTransition_MarkDeposited_EmitsExactlyOne→ TestDisbursementLifecycle_MarkDeposited_AtMostOne_PerDisbursement (+ HappyPath)
//   - TestDisbursementTransition_Cancel_FromPendingSignature  → TestDisbursementLifecycle_Cancel_FromPendingSignature
//   - TestDisbursementTransition_Fail_FromPendingSignature    → TestDisbursementLifecycle_Fail_FromPendingSignature
//   - TestDisbursementTransition_MarkDeposited_RequiresReferenceOrDocument
//                                                             → TestDisbursementLifecycle_MarkDeposited_RequiresReferenceOrDocument
//
// The tests kept below assert application-layer rejections that fire BEFORE the
// transaction is opened, so they need no pool and remain valid unit tests.

func TestDisbursementTransition_Cancel_RejectedFromDeposited(t *testing.T) {
	svc, disbRepo, _, _, txSvc, _ := newDisbursementSvcFixture(t)
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	docID := sharedDomain.NewID()

	d, _ := domain.NewDisbursement(tenantID, userID, domain.PayeeTypeOwner, sharedDomain.NewID(), []byte(`{}`), sharedDomain.NewMoneyFromMinorUnits(1000, "XOF"), domain.DisbursementMethodBankTransfer, nil, nil)
	require.NoError(t, d.RequestSignature(userID))
	require.NoError(t, d.MarkDeposited(time.Now(), &docID, "", userID))
	_ = disbRepo.Create(context.Background(), d)

	// Reset tx counter since we didn't go through the service for deposit.
	txSvc.called = 0

	_, err := svc.Transition(context.Background(), d.ID, ActionCancel, TransitionPayload{Reason: "too late"}, tenantID, userID)
	// The application service enforces that cancel is not allowed once deposited;
	// funds are already in transit and must be handled via the fail action instead.
	require.Error(t, err, "cancel from deposited must be rejected at the application layer")
}

func TestDisbursementTransition_Cancel_RejectedFromPaid(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	docID := sharedDomain.NewID()

	d, _ := domain.NewDisbursement(tenantID, userID, domain.PayeeTypeOwner, sharedDomain.NewID(), []byte(`{}`), sharedDomain.NewMoneyFromMinorUnits(1000, "XOF"), domain.DisbursementMethodBankTransfer, nil, nil)
	require.NoError(t, d.RequestSignature(userID))
	require.NoError(t, d.MarkDeposited(time.Now(), &docID, "", userID))
	require.NoError(t, d.Confirm(time.Now(), &docID, "", userID))
	_ = disbRepo.Create(context.Background(), d)

	_, err := svc.Transition(context.Background(), d.ID, ActionCancel, TransitionPayload{Reason: "too late"}, tenantID, userID)
	require.Error(t, err, "cancel once paid must be rejected")
}

func TestDisbursementTransition_Fail_RejectedFromPaid(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	docID := sharedDomain.NewID()

	d, _ := domain.NewDisbursement(tenantID, userID, domain.PayeeTypeOwner, sharedDomain.NewID(), []byte(`{}`), sharedDomain.NewMoneyFromMinorUnits(1000, "XOF"), domain.DisbursementMethodBankTransfer, nil, nil)
	require.NoError(t, d.RequestSignature(userID))
	require.NoError(t, d.MarkDeposited(time.Now(), &docID, "", userID))
	require.NoError(t, d.Confirm(time.Now(), &docID, "", userID))
	_ = disbRepo.Create(context.Background(), d)

	_, err := svc.Transition(context.Background(), d.ID, ActionFail, TransitionPayload{Reason: "nope"}, tenantID, userID)
	require.Error(t, err)
}

// ─── Clearance gate tests (F2b-B) ────────────────────────────────────────────

// fakeOwnerClearedFundsReader is a minimal fake for the gate's
// OwnerClearedFundsReader dependency — calls records whether the gate ever
// consults it, so tests can assert the OFF / non-owner short-circuits never
// touch the reader.
type fakeOwnerClearedFundsReader struct {
	available sharedDomain.Money
	err       error
	calls     int
}

func (f *fakeOwnerClearedFundsReader) ClearedFundsForOwner(_ context.Context, _, _ sharedDomain.ID) (OwnerClearedFunds, error) {
	f.calls++
	if f.err != nil {
		return OwnerClearedFunds{}, f.err
	}
	return OwnerClearedFunds{Available: f.available}, nil
}

func TestDisbursementCreate_ClearanceGate_FlagOff_ProceedsRegardlessOfBalance(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	reader := &fakeOwnerClearedFundsReader{available: sharedDomain.NewMoneyFromMinorUnits(1, "XOF")} // far below the request
	svc.WithFeatureFlags(&config.FeatureFlags{DisbursementClearanceGateEnabled: false}).
		WithOwnerClearedFundsReader(reader)

	req := validCreateReq() // owner, 100_000 XOF — would fail the gate if it ran
	d, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())

	require.NoError(t, err, "flag OFF must preserve current Create behaviour unconditionally")
	require.NotNil(t, d)
	assert.Equal(t, 1, disbRepo.createCalled)
	assert.Equal(t, 0, reader.calls, "the reader must not be consulted while the gate is OFF")
}

func TestDisbursementCreate_ClearanceGate_FlagOn_InsufficientFunds_Rejected(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	reader := &fakeOwnerClearedFundsReader{available: sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF")}
	svc.WithFeatureFlags(&config.FeatureFlags{DisbursementClearanceGateEnabled: true}).
		WithOwnerClearedFundsReader(reader)

	req := validCreateReq() // owner, 100_000 XOF > 50_000 available
	_, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())

	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInsufficientClearedFunds))
	assert.Equal(t, 1, reader.calls)
	assert.Equal(t, 0, disbRepo.createCalled, "a rejected disbursement must never be persisted")
}

func TestDisbursementCreate_ClearanceGate_FlagOn_SufficientFunds_Proceeds(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	reader := &fakeOwnerClearedFundsReader{available: sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")}
	svc.WithFeatureFlags(&config.FeatureFlags{DisbursementClearanceGateEnabled: true}).
		WithOwnerClearedFundsReader(reader)

	req := validCreateReq() // owner, 100_000 XOF == 100_000 available
	d, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())

	require.NoError(t, err)
	require.NotNil(t, d)
	assert.Equal(t, 1, reader.calls)
	assert.Equal(t, 1, disbRepo.createCalled)
}

func TestDisbursementCreate_ClearanceGate_FlagOn_NonOwnerPayee_Skipped(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	reader := &fakeOwnerClearedFundsReader{available: sharedDomain.NewMoneyFromMinorUnits(1, "XOF")} // far below the request
	svc.WithFeatureFlags(&config.FeatureFlags{DisbursementClearanceGateEnabled: true}).
		WithOwnerClearedFundsReader(reader)

	req := validCreateReq()
	req.PayeeType = "renter"

	d, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())

	require.NoError(t, err, "the gate must only apply to payee_type=owner")
	require.NotNil(t, d)
	assert.Equal(t, 1, disbRepo.createCalled)
	assert.Equal(t, 0, reader.calls, "the reader must not be consulted for non-owner payees")
}

// ─── F2b-A: effective gate / reservation / lock tests ────────────────────────

// fakePendingOwnerDisbursementsReader is a minimal fake for the gate's
// reservation-aware ceiling dependency.
type fakePendingOwnerDisbursementsReader struct {
	pending sharedDomain.Money
	err     error
	calls   int
}

func (f *fakePendingOwnerDisbursementsReader) SumPendingOwnerDisbursements(_ context.Context, _, _ sharedDomain.ID) (sharedDomain.Money, error) {
	f.calls++
	if f.err != nil {
		return sharedDomain.Money{}, f.err
	}
	return f.pending, nil
}

// fakeOwnerGateLocker is a minimal fake for the gate's concurrency-guard
// dependency — it just counts calls; it never actually blocks (tests run
// single-threaded against mocks, so correctness is covered by the real
// pg_advisory_xact_lock-backed implementation in the integration suite).
type fakeOwnerGateLocker struct {
	err   error
	calls int
}

func (f *fakeOwnerGateLocker) LockOwnerGate(_ context.Context, _, _ sharedDomain.ID) error {
	f.calls++
	return f.err
}

// fakeTenantGateFlagReader is a minimal fake for the per-org override
// dependency. overrides maps tenantID -> override value; a tenantID absent
// from the map resolves to nil (no override — fall back to the global flag).
type fakeTenantGateFlagReader struct {
	overrides map[sharedDomain.ID]*bool
	err       error
	calls     int
}

func (f *fakeTenantGateFlagReader) DisbursementClearanceGateEnabled(_ context.Context, tenantID sharedDomain.ID) (*bool, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	if f.overrides == nil {
		return nil, nil
	}
	return f.overrides[tenantID], nil
}

func TestDisbursementCreate_EffectiveGate_PerOrgOn_GlobalOff_Enforced(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	tenantID := sharedDomain.NewID()
	reader := &fakeOwnerClearedFundsReader{available: sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF")}
	tenantFlags := &fakeTenantGateFlagReader{overrides: map[sharedDomain.ID]*bool{tenantID: boolPtr(true)}}

	svc.WithFeatureFlags(&config.FeatureFlags{DisbursementClearanceGateEnabled: false}).
		WithOwnerClearedFundsReader(reader).
		WithTenantGateFlagReader(tenantFlags)

	req := validCreateReq() // owner, 100_000 XOF > 50_000 available
	_, err := svc.Create(context.Background(), req, tenantID, sharedDomain.NewID())

	require.Error(t, err, "per-org override ON must enforce the gate even though the global flag is off")
	assert.True(t, errors.Is(err, ErrInsufficientClearedFunds))
	assert.Equal(t, 0, disbRepo.createCalled)
}

func TestDisbursementCreate_EffectiveGate_GlobalOn_PerOrgFalse_NotEnforced(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	tenantID := sharedDomain.NewID()
	reader := &fakeOwnerClearedFundsReader{available: sharedDomain.NewMoneyFromMinorUnits(1, "XOF")} // far below the request
	tenantFlags := &fakeTenantGateFlagReader{overrides: map[sharedDomain.ID]*bool{tenantID: boolPtr(false)}}

	svc.WithFeatureFlags(&config.FeatureFlags{DisbursementClearanceGateEnabled: true}).
		WithOwnerClearedFundsReader(reader).
		WithTenantGateFlagReader(tenantFlags)

	req := validCreateReq() // owner, 100_000 XOF — would fail the gate if it ran
	d, err := svc.Create(context.Background(), req, tenantID, sharedDomain.NewID())

	require.NoError(t, err, "an explicit per-org false must override the global ON flag")
	require.NotNil(t, d)
	assert.Equal(t, 1, disbRepo.createCalled)
	assert.Equal(t, 0, reader.calls, "the cleared-funds reader must not be consulted once the per-org override resolves the gate OFF")
}

func TestDisbursementCreate_EffectiveGate_BothUnset_NoOverride_FallsBackToGlobal(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	tenantID := sharedDomain.NewID()
	reader := &fakeOwnerClearedFundsReader{available: sharedDomain.NewMoneyFromMinorUnits(1, "XOF")}
	// No override recorded for this tenant: overrides map is non-nil but empty,
	// so DisbursementClearanceGateEnabled returns (nil, nil) for this tenantID.
	tenantFlags := &fakeTenantGateFlagReader{overrides: map[sharedDomain.ID]*bool{}}

	svc.WithFeatureFlags(&config.FeatureFlags{DisbursementClearanceGateEnabled: false}).
		WithOwnerClearedFundsReader(reader).
		WithTenantGateFlagReader(tenantFlags)

	req := validCreateReq()
	d, err := svc.Create(context.Background(), req, tenantID, sharedDomain.NewID())

	require.NoError(t, err, "no per-org override + global off must proceed")
	require.NotNil(t, d)
	assert.Equal(t, 1, disbRepo.createCalled)
	assert.Equal(t, 1, tenantFlags.calls)
}

func TestDisbursementCreate_Reservation_PendingDraftReducesAvailable_Rejected(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	reader := &fakeOwnerClearedFundsReader{available: sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")}
	pending := &fakePendingOwnerDisbursementsReader{pending: sharedDomain.NewMoneyFromMinorUnits(60_000, "XOF")}

	svc.WithFeatureFlags(&config.FeatureFlags{DisbursementClearanceGateEnabled: true}).
		WithOwnerClearedFundsReader(reader).
		WithPendingOwnerDisbursementsReader(pending)

	req := validCreateReq()
	req.Amount = sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF") // cleared 100k - pending 60k = 40k available; 50k > 40k

	_, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())

	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInsufficientClearedFunds))
	assert.Equal(t, 1, pending.calls)
	assert.Equal(t, 0, disbRepo.createCalled)
}

func TestDisbursementCreate_Reservation_PendingDraftReducesAvailable_Passes(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	reader := &fakeOwnerClearedFundsReader{available: sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")}
	pending := &fakePendingOwnerDisbursementsReader{pending: sharedDomain.NewMoneyFromMinorUnits(60_000, "XOF")}

	svc.WithFeatureFlags(&config.FeatureFlags{DisbursementClearanceGateEnabled: true}).
		WithOwnerClearedFundsReader(reader).
		WithPendingOwnerDisbursementsReader(pending)

	req := validCreateReq()
	req.Amount = sharedDomain.NewMoneyFromMinorUnits(40_000, "XOF") // cleared 100k - pending 60k = 40k available; 40k == 40k

	d, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())

	require.NoError(t, err)
	require.NotNil(t, d)
	assert.Equal(t, 1, pending.calls)
	assert.Equal(t, 1, disbRepo.createCalled)
}

func TestDisbursementCreate_Lock_AcquiredBeforeInsert_WhenGateApplies(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	reader := &fakeOwnerClearedFundsReader{available: sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")}
	locker := &fakeOwnerGateLocker{}

	svc.WithFeatureFlags(&config.FeatureFlags{DisbursementClearanceGateEnabled: true}).
		WithOwnerClearedFundsReader(reader).
		WithOwnerGateLocker(locker)

	req := validCreateReq() // 100_000 == 100_000 available
	d, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())

	require.NoError(t, err)
	require.NotNil(t, d)
	assert.Equal(t, 1, locker.calls, "the advisory lock must be taken once when the gate applies and tx is wired")
	assert.Equal(t, 1, disbRepo.createCalled)
}

func TestDisbursementCreate_Lock_NotConsulted_WhenGateDoesNotApply(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	locker := &fakeOwnerGateLocker{}
	svc.WithFeatureFlags(&config.FeatureFlags{DisbursementClearanceGateEnabled: false}).
		WithOwnerGateLocker(locker)

	req := validCreateReq()
	d, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())

	require.NoError(t, err)
	require.NotNil(t, d)
	assert.Equal(t, 0, locker.calls, "the lock must never be taken when the gate is off")
	assert.Equal(t, 1, disbRepo.createCalled)
}

func TestDisbursementCreate_Lock_FailureRejectsCreate(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	reader := &fakeOwnerClearedFundsReader{available: sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")}
	locker := &fakeOwnerGateLocker{err: errors.New("lock timeout")}

	svc.WithFeatureFlags(&config.FeatureFlags{DisbursementClearanceGateEnabled: true}).
		WithOwnerClearedFundsReader(reader).
		WithOwnerGateLocker(locker)

	req := validCreateReq()
	_, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())

	require.Error(t, err)
	assert.Equal(t, 0, disbRepo.createCalled, "a lock failure must prevent the insert")
}

// ─── UpdateDraft tests ────────────────────────────────────────────────────────

func TestDisbursementUpdateDraft_Success(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	d, err := domain.NewDisbursement(tenantID, userID, domain.PayeeTypeOwner, sharedDomain.NewID(), []byte(`{}`), sharedDomain.NewMoneyFromMinorUnits(10_000, "XOF"), domain.DisbursementMethodCash, nil, nil)
	require.NoError(t, err)
	_ = disbRepo.Create(context.Background(), d)

	newNotes := "updated notes"
	newAmount := sharedDomain.NewMoneyFromMinorUnits(20_000, "XOF")
	updated, err := svc.UpdateDraft(context.Background(), d.ID, UpdateDraftFields{
		Amount: &newAmount,
		Notes:  &newNotes,
	}, tenantID, userID)

	require.NoError(t, err)
	assert.Equal(t, int64(20_000), updated.Amount.Amount)
	assert.Equal(t, "updated notes", updated.Notes)
}

func TestDisbursementUpdateDraft_RejectedWhenNotDraft(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	d, _ := domain.NewDisbursement(tenantID, userID, domain.PayeeTypeOwner, sharedDomain.NewID(), []byte(`{}`), sharedDomain.NewMoneyFromMinorUnits(10_000, "XOF"), domain.DisbursementMethodBankTransfer, nil, nil)
	require.NoError(t, d.RequestSignature(userID)) // advance past draft
	_ = disbRepo.Create(context.Background(), d)

	newNotes := "too late"
	_, err := svc.UpdateDraft(context.Background(), d.ID, UpdateDraftFields{Notes: &newNotes}, tenantID, userID)
	require.Error(t, err)
	de, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok)
	assert.Equal(t, "disbursement_not_editable", de.Type)
}

type fakeOwnerAvailableFunds struct {
	available sharedDomain.Money
	calls     int
}

func (f *fakeOwnerAvailableFunds) AvailableForOwner(context.Context, sharedDomain.ID, sharedDomain.ID) (sharedDomain.Money, error) {
	f.calls++
	return f.available, nil
}

// A batch disbursement is checked against the owner funds read model even with the gate off, and
// the cleared-funds reader (collections less payouts only) is not consulted.
func TestDisbursementCreate_EnforceAvailable_UsesOwnerFundsWithGateOff(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)
	cleared := &fakeOwnerClearedFundsReader{available: sharedDomain.NewMoneyFromMinorUnits(1_000_000, "XOF")}
	funds := &fakeOwnerAvailableFunds{available: sharedDomain.NewMoneyFromMinorUnits(60_000, "XOF")}
	svc.WithFeatureFlags(&config.FeatureFlags{DisbursementClearanceGateEnabled: false}).
		WithOwnerClearedFundsReader(cleared).
		WithOwnerAvailableFundsReader(funds)

	req := validCreateReq() // owner, 100_000 XOF > 60_000 available
	req.EnforceAvailable = true
	_, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())
	require.ErrorIs(t, err, ErrInsufficientClearedFunds)
	assert.Equal(t, 0, disbRepo.createCalled)
	assert.Equal(t, 1, funds.calls)
	assert.Equal(t, 0, cleared.calls)

	funds.available = sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")
	d, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	require.NotNil(t, d)
	assert.Equal(t, 1, disbRepo.createCalled)
}

func TestDisbursementCreate_UsesThePayeesDefaultBankAccount(t *testing.T) {
	svc, _, destRepo, _, _, _ := newDisbursementSvcFixture(t)
	req := validCreateReq() // bank transfer, no destination chosen

	d, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Nil(t, d.DestinationID, "no bank account yet: none attached")

	account := &domain.PartyAccount{ID: sharedDomain.NewID(), HolderType: domain.HolderTypeOwner, HolderID: req.PayeeID,
		Kind: domain.DestinationKindBankTransfer, IsPrimary: true, Label: "SGBCI", Currency: "XOF",
		Details:  sharedDomain.JSONRaw(`{"account_number":"003395090008"}`),
		Purposes: []domain.AccountPurpose{domain.AccountPurposePayout}}
	destRepo.destinations[account.ID] = account

	d, err = svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	require.NotNil(t, d.DestinationID)
	assert.Equal(t, account.ID, *d.DestinationID)
	assert.Contains(t, string(d.DestinationSnapshot), "SGBCI")

	var snap map[string]interface{}
	require.NoError(t, json.Unmarshal(d.DestinationSnapshot, &snap))
	assert.Equal(t, "••••0008", snap["number_tail"], "the payment keeps the last 4 digits of the account it went to")
	assert.NotContains(t, string(d.DestinationSnapshot), "003395090008", "never the full number")
	for _, key := range []string{"id", "kind", "label", "currency", "is_primary"} {
		assert.Contains(t, snap, key)
	}
}

// A vendor is paid for approved bills: a vendor disbursement without bills is refused, and bills are
// refused for anyone else.
func TestDisbursementCreate_VendorNeedsBills(t *testing.T) {
	svc, disbRepo, _, _, _, _ := newDisbursementSvcFixture(t)

	req := validCreateReq()
	req.PayeeType = "vendor"
	_, err := svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())
	requireDomainType(t, err, "vendor_bills_required")

	req = validCreateReq()
	req.BillIDs = []sharedDomain.ID{sharedDomain.NewID()}
	_, err = svc.Create(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())
	requireDomainType(t, err, "bills_only_for_vendors")
	assert.Equal(t, 0, disbRepo.createCalled)
}

func TestCheckBills(t *testing.T) {
	vendor := sharedDomain.NewID()
	other := sharedDomain.NewID()
	bill := func(amount int64) BillForPayment {
		return BillForPayment{ID: sharedDomain.NewID(), VendorID: &vendor, Status: "approved", Amount: amount, Currency: "XOF", Accrued: true}
	}
	xof := func(n int64) sharedDomain.Money { return sharedDomain.Money{Amount: n, Currency: "XOF"} }

	require.NoError(t, checkBills([]BillForPayment{bill(85000), bill(240000)}, 2, vendor, xof(325000)))

	cases := map[string]struct {
		bills  []BillForPayment
		want   int
		amount sharedDomain.Money
		code   string
	}{
		"missing":      {[]BillForPayment{bill(1)}, 2, xof(1), "bill_not_found"},
		"not approved": {[]BillForPayment{func() BillForPayment { b := bill(1); b.Status = "paid"; return b }()}, 1, xof(1), "bill_not_approved"},
		"not accrued":  {[]BillForPayment{func() BillForPayment { b := bill(1); b.Accrued = false; return b }()}, 1, xof(1), "bill_not_approved"},
		"in payment":   {[]BillForPayment{func() BillForPayment { b := bill(1); b.InPayment = true; return b }()}, 1, xof(1), "bill_payment_in_progress"},
		"other vendor": {[]BillForPayment{func() BillForPayment { b := bill(1); b.VendorID = &other; return b }()}, 1, xof(1), "bill_vendor_mismatch"},
		"currency":     {[]BillForPayment{func() BillForPayment { b := bill(1); b.Currency = "EUR"; return b }()}, 1, xof(1), "bill_currency_mismatch"},
		"total":        {[]BillForPayment{bill(85000)}, 1, xof(90000), "bill_amount_mismatch"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			requireDomainType(t, checkBills(tc.bills, tc.want, vendor, tc.amount), tc.code)
		})
	}
}

func requireDomainType(t *testing.T, err error, want string) {
	t.Helper()
	de, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok, "expected DomainError, got %v", err)
	assert.Equal(t, want, string(de.Type))
}
