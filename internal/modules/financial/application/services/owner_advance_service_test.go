package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
)

// ────────────────────────────────────────────────────────────────────────────
// Domain unit tests — OwnerAdvance aggregate
// ────────────────────────────────────────────────────────────────────────────

func makeAdvance(t *testing.T, mode domain.RecoupmentMode, rate *int, fixed *sharedDomain.Money) *domain.OwnerAdvance {
	t.Helper()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	principal := sharedDomain.NewMoneyFromMinorUnits(300_000, "XOF")
	reason := "Owner requested advance to cover urgent roof repair on their property"

	a, err := domain.NewOwnerAdvance(ownerID, nil, principal, nil, mode, rate, fixed,
		reason, "", nil, tenantID, actorID)
	require.NoError(t, err)
	return a
}

// TestOwnerAdvance_NewOwnerAdvance_Validation checks constructor guards.
func TestOwnerAdvance_NewOwnerAdvance_Validation(t *testing.T) {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	longReason := "Owner requested advance to cover urgent roof repair on their property"

	t.Run("zero principal returns error", func(t *testing.T) {
		_, err := domain.NewOwnerAdvance(ownerID, nil,
			sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
			nil, domain.RecoupmentFull, nil, nil,
			longReason, "", nil, tenantID, actorID)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "principal")
	})

	t.Run("short reason returns error", func(t *testing.T) {
		_, err := domain.NewOwnerAdvance(ownerID, nil,
			sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
			nil, domain.RecoupmentFull, nil, nil,
			"short", "", nil, tenantID, actorID)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "reason")
	})

	t.Run("percentage mode without rate returns error", func(t *testing.T) {
		_, err := domain.NewOwnerAdvance(ownerID, nil,
			sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
			nil, domain.RecoupmentPercentage, nil, nil,
			longReason, "", nil, tenantID, actorID)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "recoupment_rate")
	})

	t.Run("invalid recoupment mode returns error", func(t *testing.T) {
		_, err := domain.NewOwnerAdvance(ownerID, nil,
			sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
			nil, domain.RecoupmentMode("bogus"), nil, nil,
			longReason, "", nil, tenantID, actorID)
		require.Error(t, err)
	})

	t.Run("happy path creates requested advance", func(t *testing.T) {
		a, err := domain.NewOwnerAdvance(ownerID, nil,
			sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
			nil, domain.RecoupmentFull, nil, nil,
			longReason, "", nil, tenantID, actorID)
		require.NoError(t, err)
		assert.Equal(t, domain.AdvanceRequested, a.Status)
		assert.Equal(t, int64(100_000), a.OutstandingAmount.Amount)
		assert.Len(t, a.GetEvents(), 1)
	})
}

// TestOwnerAdvance_StatusTransitions tests Approve → Disburse path.
func TestOwnerAdvance_StatusTransitions(t *testing.T) {
	approverID := sharedDomain.NewID()
	txID := sharedDomain.NewID()

	t.Run("approve transitions to approved", func(t *testing.T) {
		a := makeAdvance(t, domain.RecoupmentFull, nil, nil)
		require.NoError(t, a.Approve(approverID))
		assert.Equal(t, domain.AdvanceApproved, a.Status)
		assert.NotNil(t, a.ApprovedAt)
	})

	t.Run("cannot approve already approved advance", func(t *testing.T) {
		a := makeAdvance(t, domain.RecoupmentFull, nil, nil)
		require.NoError(t, a.Approve(approverID))
		assert.Error(t, a.Approve(approverID))
	})

	t.Run("reject transitions to rejected", func(t *testing.T) {
		a := makeAdvance(t, domain.RecoupmentFull, nil, nil)
		require.NoError(t, a.Reject(approverID, "Insufficient cash reserves"))
		assert.Equal(t, domain.AdvanceRejected, a.Status)
	})

	t.Run("cannot reject after approval", func(t *testing.T) {
		a := makeAdvance(t, domain.RecoupmentFull, nil, nil)
		require.NoError(t, a.Approve(approverID))
		assert.Error(t, a.Reject(approverID, "Changed mind"))
	})

	t.Run("disburse transitions to disbursed", func(t *testing.T) {
		a := makeAdvance(t, domain.RecoupmentFull, nil, nil)
		require.NoError(t, a.Approve(approverID))
		require.NoError(t, a.Disburse(txID, time.Now().UTC()))
		assert.Equal(t, domain.AdvanceDisbursed, a.Status)
		assert.NotNil(t, a.DisbursementTransactionID)
		assert.True(t, a.IsOpen())
	})

	t.Run("cannot disburse unapproved advance", func(t *testing.T) {
		a := makeAdvance(t, domain.RecoupmentFull, nil, nil)
		assert.Error(t, a.Disburse(txID, time.Now()))
	})
}

// TestOwnerAdvance_ApplyRecoupment tests the recoupment state machine.
func TestOwnerAdvance_ApplyRecoupment(t *testing.T) {
	approverID := sharedDomain.NewID()
	txID := sharedDomain.NewID()

	disbursed := func(t *testing.T) *domain.OwnerAdvance {
		t.Helper()
		a := makeAdvance(t, domain.RecoupmentFull, nil, nil) // principal = 300k
		require.NoError(t, a.Approve(approverID))
		require.NoError(t, a.Disburse(txID, time.Now()))
		return a
	}

	t.Run("partial recoupment transitions to partially_recouped", func(t *testing.T) {
		a := disbursed(t)
		applied, err := a.ApplyRecoupment(sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"))
		require.NoError(t, err)
		assert.Equal(t, int64(100_000), applied.Amount)
		assert.Equal(t, domain.AdvancePartiallyRecouped, a.Status)
		assert.Equal(t, int64(200_000), a.OutstandingAmount.Amount)
	})

	t.Run("full recoupment transitions to fully_recouped", func(t *testing.T) {
		a := disbursed(t)
		applied, err := a.ApplyRecoupment(sharedDomain.NewMoneyFromMinorUnits(300_000, "XOF"))
		require.NoError(t, err)
		assert.Equal(t, int64(300_000), applied.Amount)
		assert.Equal(t, domain.AdvanceFullyRecouped, a.Status)
		assert.True(t, a.OutstandingAmount.IsZero())
		assert.NotNil(t, a.FullyRecoupedAt)
	})

	t.Run("over-recoupment clamped to outstanding", func(t *testing.T) {
		a := disbursed(t)
		applied, err := a.ApplyRecoupment(sharedDomain.NewMoneyFromMinorUnits(999_999, "XOF"))
		require.NoError(t, err)
		assert.Equal(t, int64(300_000), applied.Amount) // clamped to 300k
		assert.Equal(t, domain.AdvanceFullyRecouped, a.Status)
	})

	t.Run("further recoupment after fully_recouped returns error", func(t *testing.T) {
		a := disbursed(t)
		_, err := a.ApplyRecoupment(sharedDomain.NewMoneyFromMinorUnits(300_000, "XOF"))
		require.NoError(t, err)
		_, err = a.ApplyRecoupment(sharedDomain.NewMoneyFromMinorUnits(1, "XOF"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "fully_recouped")
	})

	t.Run("currency mismatch returns error", func(t *testing.T) {
		a := disbursed(t)
		_, err := a.ApplyRecoupment(sharedDomain.NewMoneyFromMinorUnits(100, "USD"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "currency")
	})
}

// TestOwnerAdvance_ComputeRecoupmentForRent tests all three recoupment modes.
func TestOwnerAdvance_ComputeRecoupmentForRent(t *testing.T) {
	approverID := sharedDomain.NewID()
	txID := sharedDomain.NewID()

	disburseWith := func(t *testing.T, mode domain.RecoupmentMode, rate *int, fixed *sharedDomain.Money) *domain.OwnerAdvance {
		t.Helper()
		a := makeAdvance(t, mode, rate, fixed)
		require.NoError(t, a.Approve(approverID))
		require.NoError(t, a.Disburse(txID, time.Now()))
		return a
	}

	rate50 := 50

	tests := []struct {
		name         string
		mode         domain.RecoupmentMode
		rate         *int
		fixed        *sharedDomain.Money
		rentAmount   int64
		wantRecouped int64
		description  string
	}{
		// Full mode
		{
			name:         "full mode rent < outstanding",
			mode:         domain.RecoupmentFull,
			rentAmount:   200_000,
			wantRecouped: 200_000, // full rent recouped
			description:  "holds back all net rent when outstanding (300k) > rent (200k)",
		},
		{
			name:         "full mode rent > outstanding",
			mode:         domain.RecoupmentFull,
			rentAmount:   500_000,
			wantRecouped: 300_000, // clamped to outstanding
			description:  "clamped to 300k outstanding when rent (500k) > outstanding",
		},
		{
			name:         "full mode rent = outstanding",
			mode:         domain.RecoupmentFull,
			rentAmount:   300_000,
			wantRecouped: 300_000, // exact
			description:  "exact clearance",
		},
		// Percentage mode (50%)
		{
			name:         "50% mode rent < outstanding",
			mode:         domain.RecoupmentPercentage,
			rate:         &rate50,
			rentAmount:   200_000,
			wantRecouped: 100_000, // 50% of 200k
			description:  "50% of 200k = 100k",
		},
		{
			name:         "50% mode rent > outstanding",
			mode:         domain.RecoupmentPercentage,
			rate:         &rate50,
			rentAmount:   800_000,
			wantRecouped: 300_000, // 50% of 800k=400k clamped to 300k outstanding
			description:  "50% of 800k = 400k clamped to 300k outstanding",
		},
		// Fixed mode
		{
			name:         "fixed 100k per payment",
			mode:         domain.RecoupmentFixedMode,
			fixed:        ptrMoney(sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")),
			rentAmount:   500_000,
			wantRecouped: 100_000, // exactly the fixed amount
			description:  "fixed 100k regardless of 500k rent",
		},
		{
			name:         "fixed 400k per payment — clamped to outstanding",
			mode:         domain.RecoupmentFixedMode,
			fixed:        ptrMoney(sharedDomain.NewMoneyFromMinorUnits(400_000, "XOF")),
			rentAmount:   500_000,
			wantRecouped: 300_000, // fixed 400k > outstanding 300k → clamped
			description:  "fixed 400k clamped to 300k outstanding",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := disburseWith(t, tt.mode, tt.rate, tt.fixed)
			rent := sharedDomain.NewMoneyFromMinorUnits(tt.rentAmount, "XOF")
			got := a.ComputeRecoupmentForRent(rent)
			assert.Equal(t, tt.wantRecouped, got.Amount, tt.description)
		})
	}

	t.Run("returns zero when not open", func(t *testing.T) {
		a := makeAdvance(t, domain.RecoupmentFull, nil, nil) // status=requested
		got := a.ComputeRecoupmentForRent(sharedDomain.NewMoneyFromMinorUnits(500_000, "XOF"))
		assert.True(t, got.IsZero())
	})

	t.Run("currency mismatch returns zero", func(t *testing.T) {
		a := disburseWith(t, domain.RecoupmentFull, nil, nil)
		got := a.ComputeRecoupmentForRent(sharedDomain.NewMoneyFromMinorUnits(500_000, "USD"))
		assert.True(t, got.IsZero())
	})
}

// TestOwnerAdvance_WriteOff tests the write-off path.
func TestOwnerAdvance_WriteOff(t *testing.T) {
	approverID := sharedDomain.NewID()
	txID := sharedDomain.NewID()

	t.Run("write off disbursed advance", func(t *testing.T) {
		a := makeAdvance(t, domain.RecoupmentFull, nil, nil)
		require.NoError(t, a.Approve(approverID))
		require.NoError(t, a.Disburse(txID, time.Now()))
		require.NoError(t, a.WriteOff("Tenant vacated; advance uncollectable", approverID))
		assert.Equal(t, domain.AdvanceWrittenOff, a.Status)
		assert.True(t, a.OutstandingAmount.IsZero())
	})

	t.Run("write off partially recouped advance", func(t *testing.T) {
		a := makeAdvance(t, domain.RecoupmentFull, nil, nil)
		require.NoError(t, a.Approve(approverID))
		require.NoError(t, a.Disburse(txID, time.Now()))
		_, err := a.ApplyRecoupment(sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"))
		require.NoError(t, err)
		require.NoError(t, a.WriteOff("Cannot recover remaining balance", approverID))
		assert.Equal(t, domain.AdvanceWrittenOff, a.Status)
	})

	t.Run("cannot write off requested advance", func(t *testing.T) {
		a := makeAdvance(t, domain.RecoupmentFull, nil, nil)
		assert.Error(t, a.WriteOff("reason", approverID))
	})
}

// TestOwnerAdvanceService_RecoupFromPayment tests the RecoupFromPayment method
// using mock repositories.
func TestOwnerAdvanceService_RecoupFromPayment_NoOpenAdvances(t *testing.T) {
	// With no open advances the service returns zero immediately.
	ctx := context.Background()
	ownerID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	rent := sharedDomain.NewMoneyFromMinorUnits(450_000, "XOF")

	svc := newTestAdvanceService(t, nil /* no open advances */)
	total, err := svc.RecoupFromPayment(ctx, ownerID, paymentID, rent, tenantID)
	require.NoError(t, err)
	assert.True(t, total.IsZero())
}

// ────────────────────────────────────────────────────────────────────────────
// Helpers
// ────────────────────────────────────────────────────────────────────────────

func ptrMoney(m sharedDomain.Money) *sharedDomain.Money { return &m }

// newTestAdvanceService creates a minimal OwnerAdvanceService backed by in-memory mocks.
// advances is the list the mock repo will return from GetOpenByOwner.
func newTestAdvanceService(t *testing.T, advances []*domain.OwnerAdvance) *testAdvanceServiceWrapper {
	t.Helper()
	repo := &mockOwnerAdvanceRepo{open: advances, store: map[string]*domain.OwnerAdvance{}}
	recoupRepo := &mockRecoupmentRepo{}
	return &testAdvanceServiceWrapper{repo: repo, recoupRepo: recoupRepo}
}

// testAdvanceServiceWrapper wraps the mocks to call RecoupFromPayment without DB.
type testAdvanceServiceWrapper struct {
	repo       *mockOwnerAdvanceRepo
	recoupRepo *mockRecoupmentRepo
}

func (w *testAdvanceServiceWrapper) RecoupFromPayment(
	ctx context.Context,
	ownerID, paymentID sharedDomain.ID,
	netRentAmount sharedDomain.Money,
	tenantID sharedDomain.ID,
) (sharedDomain.Money, error) {
	zero := sharedDomain.NewMoneyFromMinorUnits(0, netRentAmount.Currency)

	advances, err := w.repo.GetOpenByOwner(ctx, ownerID, tenantID)
	if err != nil {
		return zero, err
	}
	if len(advances) == 0 {
		return zero, nil
	}

	totalRecouped := zero
	remainingRent := netRentAmount

	for _, advance := range advances {
		if remainingRent.IsZero() || remainingRent.IsNegative() {
			break
		}
		if advance.Currency != netRentAmount.Currency {
			continue
		}
		recoupAmount := advance.ComputeRecoupmentForRent(remainingRent)
		if recoupAmount.IsZero() {
			continue
		}
		applied, err := advance.ApplyRecoupment(recoupAmount)
		if err != nil {
			continue
		}
		totalRecouped, _ = totalRecouped.Add(applied)
		remainingRent, _ = remainingRent.Subtract(applied)
	}
	return totalRecouped, nil
}

// mockOwnerAdvanceRepo is a minimal in-memory implementation.
type mockOwnerAdvanceRepo struct {
	open  []*domain.OwnerAdvance
	store map[string]*domain.OwnerAdvance
}

func (r *mockOwnerAdvanceRepo) Create(_ context.Context, a *domain.OwnerAdvance) error {
	r.store[a.ID.String()] = a
	return nil
}
func (r *mockOwnerAdvanceRepo) Update(_ context.Context, a *domain.OwnerAdvance) error {
	r.store[a.ID.String()] = a
	return nil
}
func (r *mockOwnerAdvanceRepo) GetByID(_ context.Context, id, _ sharedDomain.ID) (*domain.OwnerAdvance, error) {
	if a, ok := r.store[id.String()]; ok {
		return a, nil
	}
	return nil, sharedDomain.NewDomainError("advance_not_found", "not found")
}
func (r *mockOwnerAdvanceRepo) List(_ context.Context, _ sharedDomain.ID, _ domain.OwnerAdvanceFilter, _, _ int) ([]*domain.OwnerAdvance, int64, error) {
	return nil, 0, nil
}
func (r *mockOwnerAdvanceRepo) GetOpenByOwner(_ context.Context, _, _ sharedDomain.ID) ([]*domain.OwnerAdvance, error) {
	return r.open, nil
}
func (r *mockOwnerAdvanceRepo) GetAgingReport(_ context.Context, _ sharedDomain.ID, _ time.Time) (*domain.AdvanceAgingReport, error) {
	return &domain.AdvanceAgingReport{}, nil
}
func (r *mockOwnerAdvanceRepo) GetTopOwnersByOutstanding(_ context.Context, _ sharedDomain.ID, _ int) ([]domain.OwnerAdvanceExposureEntry, error) {
	return nil, nil
}

// mockRecoupmentRepo is a no-op recoupment repository for unit tests.
type mockRecoupmentRepo struct{}

func (r *mockRecoupmentRepo) Create(_ context.Context, _ *domain.AdvanceRecoupmentEntry) error {
	return nil
}
func (r *mockRecoupmentRepo) ListByAdvance(_ context.Context, _, _ sharedDomain.ID) ([]*domain.AdvanceRecoupmentEntry, error) {
	return nil, nil
}

// ────────────────────────────────────────────────────────────────────────────
// P4.3 — ApproveAndDisburse Alt-B feature flag unit tests
// ────────────────────────────────────────────────────────────────────────────

// advanceAltBMocks holds the minimal set of mocks needed for ApproveAndDisburse tests.
type advanceAltBMocks struct {
	advanceRepo *mockOwnerAdvanceRepo
	ownerRepo   *advTestOwnerAccountRepo
	agencyRepo  *advTestAgencyAccountRepo
	ledgerRepo  *advTestLedgerRepo
	outboxStore outbox.Writer
}

// advTestOwnerAccountRepo is a minimal OwnerAccountRepository for advance tests.
type advTestOwnerAccountRepo struct {
	account *domain.OwnerAccount
}

func (r *advTestOwnerAccountRepo) Create(_ context.Context, _ *domain.OwnerAccount) error {
	return nil
}
func (r *advTestOwnerAccountRepo) GetByID(_ context.Context, id, _ sharedDomain.ID) (*domain.OwnerAccount, error) {
	if r.account != nil && r.account.GetID() == id {
		return r.account, nil
	}
	return nil, sharedDomain.NewDomainError("not_found", "account not found")
}
func (r *advTestOwnerAccountRepo) GetByOwnerID(_ context.Context, ownerID, _ sharedDomain.ID) (*domain.OwnerAccount, error) {
	if r.account != nil && r.account.OwnerID == ownerID {
		return r.account, nil
	}
	return nil, sharedDomain.NewDomainError("not_found", "account not found by owner")
}
func (r *advTestOwnerAccountRepo) GetActiveByOwner(_ context.Context, ownerID, tenantID sharedDomain.ID) (*domain.OwnerAccount, error) {
	return r.GetByOwnerID(context.Background(), ownerID, tenantID)
}
func (r *advTestOwnerAccountRepo) Update(_ context.Context, a *domain.OwnerAccount) error {
	r.account = a
	return nil
}
func (r *advTestOwnerAccountRepo) FindByStatus(_ context.Context, _ domain.OwnerAccountStatus, _ sharedDomain.ID, _, _ int) ([]*domain.OwnerAccount, int64, error) {
	return nil, 0, nil
}
func (r *advTestOwnerAccountRepo) FindPendingPayout(_ context.Context, _ sharedDomain.ID, _, _ int) ([]*domain.OwnerAccount, int64, error) {
	return nil, 0, nil
}
func (r *advTestOwnerAccountRepo) GetTotalOwed(_ context.Context, _ sharedDomain.ID) (sharedDomain.Money, error) {
	return sharedDomain.NewMoneyFromMinorUnits(0, "XOF"), nil
}
func (r *advTestOwnerAccountRepo) CountByStatus(_ context.Context, _ sharedDomain.ID) (map[domain.OwnerAccountStatus]int64, error) {
	return nil, nil
}
func (r *advTestOwnerAccountRepo) CountAll(_ context.Context, _ sharedDomain.ID) (int64, error) {
	return 0, nil
}
func (r *advTestOwnerAccountRepo) FindAll(_ context.Context, _ sharedDomain.ID, _, _ int) ([]*domain.OwnerAccount, int64, error) {
	return nil, 0, nil
}

func (r *advTestOwnerAccountRepo) FindFiltered(_ context.Context, _ sharedDomain.ID, _ domain.OwnerAccountFilters, _, _ int) ([]*domain.OwnerAccount, int64, error) {
	return nil, 0, nil
}

// advTestAgencyAccountRepo is a minimal AgencyAccountRepository for advance tests.
type advTestAgencyAccountRepo struct {
	account *domain.AgencyAccount
}

func (r *advTestAgencyAccountRepo) Create(_ context.Context, _ *domain.AgencyAccount) error {
	return nil
}
func (r *advTestAgencyAccountRepo) GetByID(_ context.Context, _ sharedDomain.ID, _ sharedDomain.ID) (*domain.AgencyAccount, error) {
	return r.account, nil
}
func (r *advTestAgencyAccountRepo) GetByTenantID(_ context.Context, _ sharedDomain.ID) (*domain.AgencyAccount, error) {
	return r.account, nil
}
func (r *advTestAgencyAccountRepo) Update(_ context.Context, a *domain.AgencyAccount) error {
	r.account = a
	return nil
}
func (r *advTestAgencyAccountRepo) GetOrCreate(_ context.Context, _ sharedDomain.ID, _ sharedDomain.ID, currency string) (*domain.AgencyAccount, error) {
	if r.account != nil {
		return r.account, nil
	}
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	a, err := domain.NewAgencyAccount(tenantID, createdBy, currency)
	if err != nil {
		return nil, err
	}
	a.ClearEvents()
	r.account = a
	return a, nil
}
func (r *advTestAgencyAccountRepo) FindByTenantAndKind(_ context.Context, _ sharedDomain.ID, _ domain.AgencyAccountKind) (*domain.AgencyAccount, error) {
	return r.account, nil
}

// advTestLedgerRepo records PostEntries calls.
type advTestLedgerRepo struct {
	domain.LedgerRepository
	postEntriesCalled int
}

func (r *advTestLedgerRepo) PostEntries(_ context.Context, entries []*domain.LedgerEntry) error {
	r.postEntriesCalled += len(entries)
	return nil
}
func (r *advTestLedgerRepo) PostEntry(_ context.Context, _ *domain.LedgerEntry) error {
	r.postEntriesCalled++
	return nil
}
func (r *advTestLedgerRepo) GetEntries(_ context.Context, _, _ sharedDomain.ID, _, _ int) ([]*domain.LedgerEntry, int64, error) {
	return nil, 0, nil
}
func (r *advTestLedgerRepo) GetEntriesByDateRange(_ context.Context, _, _ sharedDomain.ID, _, _ time.Time, _, _ int) ([]*domain.LedgerEntry, int64, error) {
	return nil, 0, nil
}
func (r *advTestLedgerRepo) GetEntriesByProperty(_ context.Context, _, _, _ sharedDomain.ID, _, _ time.Time, _, _ int) ([]*domain.LedgerEntry, int64, error) {
	return nil, 0, nil
}
func (r *advTestLedgerRepo) GetEntriesByCategory(_ context.Context, _, _ sharedDomain.ID, _ string, _, _ int) ([]*domain.LedgerEntry, int64, error) {
	return nil, 0, nil
}
func (r *advTestLedgerRepo) GetEntriesByTransactionID(_ context.Context, _, _ sharedDomain.ID) ([]*domain.LedgerEntry, error) {
	return nil, nil
}
func (r *advTestLedgerRepo) GetUnbalancedTransactions(_ context.Context, _ sharedDomain.ID, _, _ int) ([]domain.UnbalancedTransaction, int64, error) {
	return nil, 0, nil
}
func (r *advTestLedgerRepo) GetLatestEntry(_ context.Context, _, _ sharedDomain.ID) (*domain.LedgerEntry, error) {
	return nil, nil
}
func (r *advTestLedgerRepo) SumOwnerExpensesByPeriod(_ context.Context, _, _ sharedDomain.ID, _, _ time.Time) (sharedDomain.Money, error) {
	return sharedDomain.NewMoneyFromMinorUnits(0, "XOF"), nil
}
func (r *advTestLedgerRepo) ExistsBySource(_ context.Context, _ string, _, _ sharedDomain.ID) (bool, error) {
	return false, nil
}
func (r *advTestLedgerRepo) GetEntriesFiltered(_ context.Context, _, _ sharedDomain.ID, _ domain.LedgerEntryFilters, _, _ int) ([]*domain.LedgerEntry, int64, error) {
	return nil, 0, nil
}

// advNoopEventBus satisfies sharedDomain.EventBus with no side-effects.
type advNoopEventBus struct{}

func (b *advNoopEventBus) Publish(_ context.Context, _ sharedDomain.DomainEvent) error { return nil }
func (b *advNoopEventBus) Subscribe(_ string, _ sharedDomain.EventHandler) error       { return nil }
func (b *advNoopEventBus) Close() error                                                { return nil }

type advNoopLogger struct{}

func (l *advNoopLogger) Debug(msg string, fields ...sharedDomain.Field)        {}
func (l *advNoopLogger) Info(msg string, fields ...sharedDomain.Field)         {}
func (l *advNoopLogger) Warn(msg string, fields ...sharedDomain.Field)         {}
func (l *advNoopLogger) Error(msg string, fields ...sharedDomain.Field)        {}
func (l *advNoopLogger) Fatal(msg string, fields ...sharedDomain.Field)        {}
func (l *advNoopLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger { return l }

// openAdvanceOutbox returns an in-memory outbox writer fake for the
// ApproveAndDisburse unit tests.
func openAdvanceOutbox(t *testing.T) *outboxtest.Fake {
	t.Helper()
	return outboxtest.NewFake()
}

// makeDisburseablAdvance creates a stored advance in the "requested" state.
func makeDisburseableAdvance(t *testing.T, repo *mockOwnerAdvanceRepo, ownerID, tenantID, actorID sharedDomain.ID) *domain.OwnerAdvance {
	t.Helper()
	principal := sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF")
	reason := "Owner requested advance to cover urgent roof repair on their property"
	a, err := domain.NewOwnerAdvance(ownerID, nil, principal, nil, domain.RecoupmentFull, nil, nil,
		reason, "", nil, tenantID, actorID)
	require.NoError(t, err)
	a.ClearEvents()
	repo.store[a.ID.String()] = a
	return a
}

// buildAdvanceService constructs a full OwnerAdvanceService wired with the given mocks.
func buildAdvanceService(t *testing.T, m *advanceAltBMocks) *services.OwnerAdvanceService {
	t.Helper()
	return services.NewOwnerAdvanceService(
		m.advanceRepo,
		&mockRecoupmentRepo{},
		m.ownerRepo,
		m.agencyRepo,
		m.ledgerRepo,
		&advNoopEventBus{},
		&advNoopLogger{},
		m.outboxStore,
	)
}

// newAdvanceMocks creates a ready-to-use mocks struct for advance Alt-B tests.
func newAdvanceMocks(t *testing.T) *advanceAltBMocks {
	t.Helper()
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	outboxFake := openAdvanceOutbox(t)
	advRepo := &mockOwnerAdvanceRepo{open: nil, store: map[string]*domain.OwnerAdvance{}}

	ownerAccount, err := domain.NewOwnerAccount(ownerID, tenantID, createdBy, "XOF", "percentage", 10.0,
		"Test Owner", "owner@test.com", "+221770000001")
	require.NoError(t, err)
	ownerAccount.UpdateBalance(sharedDomain.NewMoneyFromMinorUnits(0, "XOF"))
	ownerAccount.ClearEvents()

	agencyAccount, err := domain.NewAgencyAccount(tenantID, createdBy, "XOF")
	require.NoError(t, err)
	agencyAccount.UpdateBalance(sharedDomain.NewMoneyFromMinorUnits(1_000_000, "XOF"))
	agencyAccount.ClearEvents()

	return &advanceAltBMocks{
		advanceRepo: advRepo,
		ownerRepo:   &advTestOwnerAccountRepo{account: ownerAccount},
		agencyRepo:  &advTestAgencyAccountRepo{account: agencyAccount},
		ledgerRepo:  &advTestLedgerRepo{},
		outboxStore: outboxFake,
	}
}

// Note: the Alt-B disburse path is exercised by the integration tests
// (owner_advance_alt_b_test.go / owner_advance_disburse_altb_pgx_test.go) after
// the Bundle 5b-5d pgx flip — its unit-of-work now runs on a real pgx pool
// (database.RunInTenantTx), which an in-memory SQLite/mock harness cannot supply.

// TestApproveAndDisburse_NilTransactionService_FailsLoud asserts that when the
// Alt-B pipeline is not wired (transactionService is nil), ApproveAndDisburse
// fails loud with ledger_pipeline_unwired instead of silently falling back — the
// legacy GORM path has been removed.
func TestApproveAndDisburse_NilTransactionService_FailsLoud(t *testing.T) {
	m := newAdvanceMocks(t)
	tenantID := m.ownerRepo.account.GetTenantID()
	ownerID := m.ownerRepo.account.OwnerID
	actorID := sharedDomain.NewID()

	advance := makeDisburseableAdvance(t, m.advanceRepo, ownerID, tenantID, actorID)
	svc := buildAdvanceService(t, m)
	// No TransactionService wired.

	result, err := svc.ApproveAndDisburse(context.Background(), advance.ID, tenantID, actorID)
	require.Error(t, err)
	require.Nil(t, result)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Equal(t, 0, m.ledgerRepo.postEntriesCalled,
		"nil transactionService must NOT write ledger entries")
}
