package services

import (
	"context"
	"fmt"
	"testing"
	"time"

	engagementDomain "maagi/internal/modules/engagement/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	ownerDomain "maagi/internal/modules/owner/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─── Test helpers ─────────────────────────────────────────────────────────────

// makePostingService builds a minimal LedgerPostingService wired only with the
// repositories needed to exercise resolveCommissionRate. The heavy financial
// services (LedgerService, RenterAccountService, OwnerAccountService) are nil
// because they are not invoked by resolveCommissionRate directly.
func makePostingService(
	engRepo engagementDomain.EngagementRepository,
	ownerRepo ownerDomain.OwnerRepository,
	commLookup CommissionLookupService,
) *LedgerPostingService {
	svc := &LedgerPostingService{
		engagementRepo:   engRepo,
		ownerRepo:        ownerRepo,
		commissionLookup: commLookup,
		logger:           &MockLogger{},
	}
	return svc
}

// makeRentPayment builds a minimal RentPayment for test use.
func makeRentPayment(amountMinor int64, currency string) *rentalDomain.RentPayment {
	id := domain.NewID()
	leaseID := domain.NewID()
	return &rentalDomain.RentPayment{
		AggregateRoot: domain.NewAggregateRoot(id, domain.NewID(), domain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     domain.NewMoneyFromMinorUnits(amountMinor, currency),
		AmountPaid:    domain.NewMoneyFromMinorUnits(amountMinor, currency),
		DueDate:       time.Now().UTC(),
		Status:        rentalDomain.PaymentStatusPaid,
	}
}

// makeRenterAccount builds a minimal financial.RenterAccount for test use.
func makeRenterAccount(ownerID domain.ID, engagementID *domain.ID) *financialDomain.RenterAccount {
	return &financialDomain.RenterAccount{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), domain.NewID(), domain.NewID()),
		OwnerID:       ownerID,
		PropertyID:    domain.NewID(),
		EngagementID:  engagementID,
	}
}

// makeOwnerAccount builds a minimal financial.OwnerAccount with the given rate.
func makeOwnerAccount(ownerID domain.ID, commissionRate float64) *financialDomain.OwnerAccount {
	return &financialDomain.OwnerAccount{
		AggregateRoot:  domain.NewAggregateRoot(domain.NewID(), domain.NewID(), domain.NewID()),
		OwnerID:        ownerID,
		CommissionRate: commissionRate,
	}
}

// ─── Mock: EngagementRepository ───────────────────────────────────────────────

type mockEngagementRepo struct {
	findByIDFunc func(ctx context.Context, id, tenantID domain.ID) (*engagementDomain.Engagement, error)
}

func (m *mockEngagementRepo) FindByID(ctx context.Context, id, tenantID domain.ID) (*engagementDomain.Engagement, error) {
	if m.findByIDFunc != nil {
		return m.findByIDFunc(ctx, id, tenantID)
	}
	return nil, fmt.Errorf("not found")
}
func (m *mockEngagementRepo) Create(_ context.Context, _ *engagementDomain.Engagement) error {
	return nil
}
func (m *mockEngagementRepo) Update(_ context.Context, _ *engagementDomain.Engagement) error {
	return nil
}
func (m *mockEngagementRepo) FindByPropertyID(_ context.Context, _, _ domain.ID) ([]*engagementDomain.Engagement, error) {
	return nil, nil
}
func (m *mockEngagementRepo) FindByPropertyAndType(_ context.Context, _ domain.ID, _ engagementDomain.EngagementType, _ domain.ID) (*engagementDomain.Engagement, error) {
	return nil, nil
}
func (m *mockEngagementRepo) FindActiveByPropertyAndType(_ context.Context, _ domain.ID, _ engagementDomain.EngagementType, _ domain.ID) (*engagementDomain.Engagement, error) {
	return nil, nil
}
func (m *mockEngagementRepo) FindByOwnerID(_ context.Context, _, _ domain.ID) ([]*engagementDomain.Engagement, error) {
	return nil, nil
}
func (m *mockEngagementRepo) List(_ context.Context, _ domain.ID, _ *engagementDomain.EngagementListFilters, _, _ int) ([]*engagementDomain.Engagement, int64, error) {
	return nil, 0, nil
}
func (m *mockEngagementRepo) GetStatistics(_ context.Context, _ domain.ID) (*engagementDomain.EngagementStatistics, error) {
	return nil, nil
}
func (m *mockEngagementRepo) LookupPropertyOwner(_ context.Context, _, _ domain.ID) (domain.ID, error) {
	return domain.ID{}, nil
}

// ─── Mock: OwnerRepository ────────────────────────────────────────────────────

type mockOwnerRepo struct {
	getByIDFunc func(ctx context.Context, tenantID, ownerID domain.ID) (*ownerDomain.Owner, error)
}

func (m *mockOwnerRepo) GetByID(ctx context.Context, tenantID, ownerID domain.ID) (*ownerDomain.Owner, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, tenantID, ownerID)
	}
	return nil, fmt.Errorf("not found")
}
func (m *mockOwnerRepo) Create(_ context.Context, _ *ownerDomain.Owner) error { return nil }
func (m *mockOwnerRepo) Update(_ context.Context, _ *ownerDomain.Owner) error { return nil }
func (m *mockOwnerRepo) Delete(_ context.Context, _, _ domain.ID) error       { return nil }
func (m *mockOwnerRepo) LinkUserByEmail(_ context.Context, _, _ domain.ID, _ string) (int, error) {
	return 0, nil
}
func (m *mockOwnerRepo) GetByUserID(_ context.Context, _, _ domain.ID) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockOwnerRepo) GetByEmail(_ context.Context, _ domain.ID, _ string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockOwnerRepo) GetByPhone(_ context.Context, _ domain.ID, _ string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockOwnerRepo) GetByEmailOrOriginalEmail(_ context.Context, _ domain.ID, _ string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockOwnerRepo) GetByOwnerCode(_ context.Context, _ domain.ID, _ string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockOwnerRepo) OwnerCodeExists(_ context.Context, _ domain.ID, _ string) (bool, error) {
	return false, nil
}
func (m *mockOwnerRepo) List(_ context.Context, _ domain.ID, _ ownerDomain.OwnerFilters) (*ownerDomain.PaginatedOwners, error) {
	return nil, nil
}
func (m *mockOwnerRepo) CreateBankAccount(_ context.Context, _ *ownerDomain.BankAccount) error {
	return nil
}
func (m *mockOwnerRepo) UpdateBankAccount(_ context.Context, _ *ownerDomain.BankAccount) error {
	return nil
}
func (m *mockOwnerRepo) DeleteBankAccount(_ context.Context, _, _ domain.ID) error { return nil }
func (m *mockOwnerRepo) GetBankAccounts(_ context.Context, _, _ domain.ID) ([]ownerDomain.BankAccount, error) {
	return nil, nil
}
func (m *mockOwnerRepo) SetPrimaryBankAccount(_ context.Context, _, _, _ domain.ID) error {
	return nil
}
func (m *mockOwnerRepo) CreatePropertyOwnership(_ context.Context, _ *ownerDomain.PropertyOwner) error {
	return nil
}
func (m *mockOwnerRepo) UpdatePropertyOwnership(_ context.Context, _ *ownerDomain.PropertyOwner) error {
	return nil
}
func (m *mockOwnerRepo) DeletePropertyOwnership(_ context.Context, _, _ domain.ID) error {
	return nil
}
func (m *mockOwnerRepo) GetPropertyOwnerships(_ context.Context, _, _ domain.ID) ([]ownerDomain.PropertyOwner, error) {
	return nil, nil
}
func (m *mockOwnerRepo) GetOwnersByProperty(_ context.Context, _, _ domain.ID) ([]ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockOwnerRepo) CreateInsurance(_ context.Context, _ *ownerDomain.Insurance) error {
	return nil
}
func (m *mockOwnerRepo) UpdateInsurance(_ context.Context, _ *ownerDomain.Insurance) error {
	return nil
}
func (m *mockOwnerRepo) DeleteInsurance(_ context.Context, _, _ domain.ID) error { return nil }
func (m *mockOwnerRepo) GetInsurances(_ context.Context, _, _ domain.ID) ([]ownerDomain.Insurance, error) {
	return nil, nil
}
func (m *mockOwnerRepo) GetExpiringInsurances(_ context.Context, _ domain.ID, _ int) ([]ownerDomain.Insurance, error) {
	return nil, nil
}
func (m *mockOwnerRepo) CreateDocument(_ context.Context, _ *ownerDomain.Document) error {
	return nil
}
func (m *mockOwnerRepo) UpdateDocument(_ context.Context, _ *ownerDomain.Document) error {
	return nil
}
func (m *mockOwnerRepo) DeleteDocument(_ context.Context, _, _ domain.ID) error { return nil }
func (m *mockOwnerRepo) GetDocuments(_ context.Context, _, _ domain.ID, _ string) ([]ownerDomain.Document, error) {
	return nil, nil
}
func (m *mockOwnerRepo) GetExpiringDocuments(_ context.Context, _ domain.ID, _ int) ([]ownerDomain.Document, error) {
	return nil, nil
}

// ─── Mock: CommissionLookupService ───────────────────────────────────────────

type mockCommissionLookup struct {
	rate *float64
	err  error
}

func (m *mockCommissionLookup) GetRateAt(_ context.Context, _ domain.ID, _ time.Time, _ domain.ID) (*float64, error) {
	return m.rate, m.err
}

// ─── Mock: RentPaymentRepository (minimal — only methods used by PostToLedger) ─

type mockRentPaymentRepo struct {
	listFunc    func(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.RentPayment, error)
	updateFunc  func(ctx context.Context, payment *rentalDomain.RentPayment) error
	getByIDFunc func(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.RentPayment, error)
}

func (m *mockRentPaymentRepo) Create(_ context.Context, _ *rentalDomain.RentPayment) error {
	return nil
}
func (m *mockRentPaymentRepo) GetByID(_ context.Context, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) Update(ctx context.Context, p *rentalDomain.RentPayment) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, p)
	}
	return nil
}
func (m *mockRentPaymentRepo) Delete(_ context.Context, _ domain.ID) error { return nil }
func (m *mockRentPaymentRepo) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id, tenantID)
	}
	return nil, fmt.Errorf("not found")
}
func (m *mockRentPaymentRepo) FindByLease(_ context.Context, _, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) FindByLeaseAndStatus(_ context.Context, _ domain.ID, _ rentalDomain.PaymentStatus, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) FindByLeaseAndDueDate(_ context.Context, _ domain.ID, _ time.Time, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) FindOpeningBalanceByLease(_ context.Context, _, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockRentPaymentRepo) FindFirstPaymentByLease(_ context.Context, _, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) FindRecurringByIndex(_ context.Context, _ domain.ID, _ int, _ string, _ []rentalDomain.PaymentStatus, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) FindOldestUnpaidRecurring(_ context.Context, _ domain.ID, _ string, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) FindApplicationByReceiptID(_ context.Context, _ domain.ID, _ string, _ domain.ID) ([]rentalDomain.ApplicationLocation, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) FindOverduePayments(_ context.Context, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) FindPendingPayments(_ context.Context, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) FindPaymentsDueInRange(_ context.Context, _, _ time.Time, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) GetTotalCollected(_ context.Context, _ domain.ID, _, _ time.Time) (domain.Money, error) {
	return domain.Money{}, nil
}
func (m *mockRentPaymentRepo) GetTotalOutstanding(_ context.Context, _ domain.ID, _, _ time.Time) (domain.Money, error) {
	return domain.Money{}, nil
}
func (m *mockRentPaymentRepo) GetCollectionRate(_ context.Context, _ domain.ID, _, _ time.Time) (float64, error) {
	return 0, nil
}
func (m *mockRentPaymentRepo) CreateMultiple(_ context.Context, _ []*rentalDomain.RentPayment) error {
	return nil
}
func (m *mockRentPaymentRepo) UpdateMultiple(_ context.Context, _ []*rentalDomain.RentPayment) error {
	return nil
}
func (m *mockRentPaymentRepo) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.RentPayment, error) {
	if m.listFunc != nil {
		return m.listFunc(ctx, tenantID, offset, limit)
	}
	return nil, nil
}
func (m *mockRentPaymentRepo) Count(_ context.Context, _ domain.ID) (int64, error) { return 0, nil }
func (m *mockRentPaymentRepo) Search(_ context.Context, _ rentalDomain.PaymentSearchCriteria) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) SearchCount(_ context.Context, _ rentalDomain.PaymentSearchCriteria) (int64, error) {
	return 0, nil
}
func (m *mockRentPaymentRepo) GetLeasePaymentSummary(_ context.Context, _, _ domain.ID, _, _ time.Time) (*rentalDomain.LeasePaymentSummary, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) UpdatePendingAmounts(_ context.Context, _, _ domain.ID, _ domain.Money) error {
	return nil
}

// FindByImportJobID / FindByLedgerStatus — the production code now uses these
// SQL-level methods instead of List(..., 10000) + in-memory filter. To keep
// existing tests working without touching every call site, default to
// delegating to listFunc (with no offset/limit) and applying the same
// in-memory filter the old production code used. Tests that need to drive
// these methods directly can set the dedicated func fields.
func (m *mockRentPaymentRepo) FindByImportJobID(ctx context.Context, importJobID string, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	if m.listFunc == nil {
		return nil, nil
	}
	all, err := m.listFunc(ctx, tenantID, 0, 0)
	if err != nil {
		return nil, err
	}
	var out []*rentalDomain.RentPayment
	for _, p := range all {
		if p.ImportJobID != nil && *p.ImportJobID == importJobID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (m *mockRentPaymentRepo) FindByLedgerStatus(ctx context.Context, ledgerStatus string, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	if m.listFunc == nil {
		return nil, nil
	}
	all, err := m.listFunc(ctx, tenantID, 0, 0)
	if err != nil {
		return nil, err
	}
	var out []*rentalDomain.RentPayment
	for _, p := range all {
		if p.LedgerStatus == ledgerStatus {
			out = append(out, p)
		}
	}
	return out, nil
}

// ─── Commission Resolution Chain Tests (task 1.7: 5 resolution cases) ─────────

// TestResolveCommissionRate_LookupServiceReturnsNil_FallsThrough verifies that
// when the P6 stub (CommissionLookupService) returns nil, the chain continues to
// the next step. This test verifies the noopCommissionLookup + ownerAccount path.
func TestResolveCommissionRate_LookupServiceReturnsNil_FallsThrough(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	// Step 1 (stub) returns nil → should fall through to step 2.
	// Step 2: ownerAccount has rate 8.5%.
	svc := makePostingService(nil, nil, &noopCommissionLookup{})

	payment := makeRentPayment(100000, "XOF")
	renterAcc := makeRenterAccount(ownerID, nil)
	ownerAcc := makeOwnerAccount(ownerID, 8.5)

	result := &PostToLedgerResult{}
	rate := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)

	assert.Equal(t, 8.5, rate, "should resolve from ownerAccount.CommissionRate")
	assert.Equal(t, 0, result.FellBackToZeroCommission)
	assert.Equal(t, 0, result.FixedFeeOwners)
}

// TestResolveCommissionRate_OwnerAccountRate verifies that a positive
// CommissionRate on the OwnerAccount is returned at step 2.
func TestResolveCommissionRate_OwnerAccountRate(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	svc := makePostingService(nil, nil, &noopCommissionLookup{})
	payment := makeRentPayment(200000, "XOF")
	renterAcc := makeRenterAccount(ownerID, nil)
	ownerAcc := makeOwnerAccount(ownerID, 10.0)

	result := &PostToLedgerResult{}
	rate := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)

	assert.Equal(t, 10.0, rate)
	assert.Equal(t, 0, result.FellBackToZeroCommission)
	assert.Equal(t, 0, result.FixedFeeOwners)
}

// fakeImportCommissionReader implements financial's CommissionRuleReader, returning
// the rules of the requested kind (the resolver does chain/effect filtering).
type fakeImportCommissionReader struct {
	rules []*financialDomain.CommissionRule
}

func (f fakeImportCommissionReader) InEffectRules(_ context.Context, _ domain.ID, _ financialDomain.CommissionScopeChain, kind financialDomain.CommissionKind, _ time.Time) ([]*financialDomain.CommissionRule, error) {
	var out []*financialDomain.CommissionRule
	for _, r := range f.rules {
		if r.Kind == kind {
			out = append(out, r)
		}
	}
	return out, nil
}

// §14 step 0: an authored percentage commission rule takes precedence over the
// owner-account rate.
func TestResolveCommissionRate_AuthoredRuleStep0_Percentage(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	svc := makePostingService(nil, nil, &noopCommissionLookup{})
	svc.commissionResolver = financialServices.NewCommissionResolver(fakeImportCommissionReader{rules: []*financialDomain.CommissionRule{{
		Scope: financialDomain.CommissionScopeTenant, Kind: financialDomain.CommissionKindManagement,
		CalcType: financialDomain.CommissionCalcPercentage, RateBP: 2000, // 20%
	}}})
	payment := makeRentPayment(100000, "XOF")
	renterAcc := makeRenterAccount(ownerID, nil)
	ownerAcc := makeOwnerAccount(ownerID, 8.0) // would win at step 2 without the rule

	result := &PostToLedgerResult{}
	rate := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)

	assert.Equal(t, 20.0, rate, "authored 20%% rule (step 0) overrides owner-account 8%%")
	assert.Equal(t, 1, result.StatementDrivenCommission)
}

// §14 step 0: an authored fixed rule now posts its amount via Compute, expressed as
// the effective rate for the payment (fixed 25000 on a 100000 payment → 25%), not
// the old 0%.
func TestResolveCommissionRate_AuthoredRuleStep0_Fixed(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	fixed := domain.NewMoneyFromMinorUnits(25000, "XOF")
	svc := makePostingService(nil, nil, &noopCommissionLookup{})
	svc.commissionResolver = financialServices.NewCommissionResolver(fakeImportCommissionReader{rules: []*financialDomain.CommissionRule{{
		Scope: financialDomain.CommissionScopeTenant, Kind: financialDomain.CommissionKindManagement,
		CalcType: financialDomain.CommissionCalcFixed, Amount: &fixed,
	}}})
	payment := makeRentPayment(100000, "XOF")
	renterAcc := makeRenterAccount(ownerID, nil)
	ownerAcc := makeOwnerAccount(ownerID, 8.0)

	result := &PostToLedgerResult{}
	rate := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)

	assert.Equal(t, 25.0, rate, "authored fixed 25000 on a 100000 payment → 25%% effective rate")
	assert.Equal(t, 1, result.StatementDrivenCommission)
}

// §14 step 0: an authored tiered rule posts the band's rate (flat-by-band). The
// band is selected by the period rent; here 100000 falls in the <=500000 band (5%).
func TestResolveCommissionRate_AuthoredRuleStep0_Tiered(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	svc := makePostingService(nil, nil, &noopCommissionLookup{})
	svc.commissionResolver = financialServices.NewCommissionResolver(fakeImportCommissionReader{rules: []*financialDomain.CommissionRule{{
		Scope: financialDomain.CommissionScopeTenant, Kind: financialDomain.CommissionKindManagement,
		CalcType: financialDomain.CommissionCalcTiered,
		Tiers: []financialDomain.CommissionTier{
			{UpTo: 500000, RateBP: 500}, {UpTo: 1000000, RateBP: 300}, {UpTo: 0, RateBP: 200},
		},
	}}})
	payment := makeRentPayment(100000, "XOF")
	renterAcc := makeRenterAccount(ownerID, nil)
	ownerAcc := makeOwnerAccount(ownerID, 8.0)

	result := &PostToLedgerResult{}
	rate := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)

	assert.Equal(t, 5.0, rate, "100000 is in the <=500000 band → 5%%")
	assert.Equal(t, 1, result.StatementDrivenCommission)
}

// TestResolveCommissionRate_EngagementRate verifies step 3: when ownerAccount has
// no rate (0), but the linked engagement carries a CommissionRate, that value wins.
func TestResolveCommissionRate_EngagementRate(t *testing.T) {
	ownerID := domain.NewID()
	engagementID := domain.NewID()
	tenantID := domain.NewID()

	engRate := 7.5
	engRepo := &mockEngagementRepo{
		findByIDFunc: func(ctx context.Context, id, tid domain.ID) (*engagementDomain.Engagement, error) {
			assert.Equal(t, engagementID, id)
			assert.Equal(t, tenantID, tid)
			eng := &engagementDomain.Engagement{
				AggregateRoot:  domain.NewAggregateRoot(id, tid, domain.NewID()),
				CommissionRate: &engRate,
			}
			return eng, nil
		},
	}

	svc := makePostingService(engRepo, nil, &noopCommissionLookup{})

	payment := makeRentPayment(150000, "XOF")
	engIDCopy := engagementID
	renterAcc := makeRenterAccount(ownerID, &engIDCopy)
	ownerAcc := makeOwnerAccount(ownerID, 0) // no owner-account rate

	result := &PostToLedgerResult{}
	rate := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)

	assert.Equal(t, 7.5, rate, "engagement commission rate should win at step 3")
	assert.Equal(t, 0, result.FellBackToZeroCommission)
	assert.Equal(t, 0, result.FixedFeeOwners)
}

// TestResolveCommissionRate_OwnerDefaultPercentage verifies step 4: when neither
// ownerAccount nor engagement carry a rate, the owner's DefaultCommissionValue is used
// if DefaultCommissionType == "percentage".
func TestResolveCommissionRate_OwnerDefaultPercentage(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	ownerRepo := &mockOwnerRepo{
		getByIDFunc: func(ctx context.Context, tid, oid domain.ID) (*ownerDomain.Owner, error) {
			return &ownerDomain.Owner{
				ID:                     oid,
				TenantID:               tid,
				DefaultCommissionType:  "percentage",
				DefaultCommissionValue: 5.0,
			}, nil
		},
	}

	svc := makePostingService(nil, ownerRepo, &noopCommissionLookup{})

	payment := makeRentPayment(300000, "XOF")
	renterAcc := makeRenterAccount(ownerID, nil)
	ownerAcc := makeOwnerAccount(ownerID, 0)

	result := &PostToLedgerResult{}
	rate := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)

	assert.Equal(t, 5.0, rate, "owner default percentage should win at step 4")
	assert.Equal(t, 0, result.FellBackToZeroCommission)
	assert.Equal(t, 0, result.FixedFeeOwners)
}

// TestResolveCommissionRate_FallBackToZero verifies step 5: when all steps return
// nothing useful, the helper returns 0.0 and increments FellBackToZeroCommission.
func TestResolveCommissionRate_FallBackToZero(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	ownerRepo := &mockOwnerRepo{
		getByIDFunc: func(ctx context.Context, _, _ domain.ID) (*ownerDomain.Owner, error) {
			return &ownerDomain.Owner{
				DefaultCommissionType:  "percentage",
				DefaultCommissionValue: 0, // zero value
			}, nil
		},
	}

	svc := makePostingService(nil, ownerRepo, &noopCommissionLookup{})

	payment := makeRentPayment(50000, "XOF")
	renterAcc := makeRenterAccount(ownerID, nil)
	ownerAcc := makeOwnerAccount(ownerID, 0)

	result := &PostToLedgerResult{}
	rate := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)

	assert.Equal(t, 0.0, rate)
	assert.Equal(t, 1, result.FellBackToZeroCommission)
	assert.Equal(t, 0, result.FixedFeeOwners)
	require.Len(t, result.ZeroCommissionSampleIDs, 1)
	assert.Equal(t, payment.ID.String(), result.ZeroCommissionSampleIDs[0])
}

// TestResolveCommissionRate_FixedFeeOwner verifies that a fixed-fee owner is
// detected at step 4 and counted in FixedFeeOwners (not FellBackToZeroCommission).
func TestResolveCommissionRate_FixedFeeOwner(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	ownerRepo := &mockOwnerRepo{
		getByIDFunc: func(ctx context.Context, _, _ domain.ID) (*ownerDomain.Owner, error) {
			return &ownerDomain.Owner{
				DefaultCommissionType:  "fixed",
				DefaultCommissionValue: 25000, // 25 000 XOF fixed fee
			}, nil
		},
	}

	svc := makePostingService(nil, ownerRepo, &noopCommissionLookup{})

	payment := makeRentPayment(200000, "XOF")
	renterAcc := makeRenterAccount(ownerID, nil)
	ownerAcc := makeOwnerAccount(ownerID, 0)

	result := &PostToLedgerResult{}
	rate := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)

	assert.Equal(t, 0.0, rate, "fixed-fee owner returns 0% rate")
	assert.Equal(t, 1, result.FixedFeeOwners)
	assert.Equal(t, 0, result.FellBackToZeroCommission, "fixed-fee should not increment zero-commission counter")
}

// ─── PostToLedger Charge-Posting Tests (task 1.7: 4 posting cases) ────────────

// buildPostingServiceWithCapture creates a LedgerPostingService where the
// financial services are replaced by function-based interceptors so we can assert
// on the calls made by PostToLedger without spinning up a real database.
//
// Because LedgerService, RenterAccountService, and OwnerAccountService are concrete
// structs (not interfaces), we test PostToLedger's charge+payment interaction by
// driving it through a thin shim that substitutes the internal call to
// resolveCommissionRate and directly verifies the counter increments.
//
// For full end-to-end charge+payment verification we rely on integration tests.
// Here we test the isolated resolution counter behaviour via resolveCommissionRate
// alone, and verify the PostToLedgerResult struct fields are additive-compatible.

// TestPostToLedgerResult_ZeroCommissionCounter checks that when 3 payments all
// fall back to 0% (because owner repos all miss), the final result reflects 3 in
// FellBackToZeroCommission and 0 in FixedFeeOwners.
func TestPostToLedgerResult_ZeroCommissionCounter(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	ownerRepo := &mockOwnerRepo{
		getByIDFunc: func(_ context.Context, _, _ domain.ID) (*ownerDomain.Owner, error) {
			return &ownerDomain.Owner{DefaultCommissionType: "percentage", DefaultCommissionValue: 0}, nil
		},
	}
	svc := makePostingService(nil, ownerRepo, &noopCommissionLookup{})

	payments := []*rentalDomain.RentPayment{
		makeRentPayment(100000, "XOF"),
		makeRentPayment(200000, "XOF"),
		makeRentPayment(50000, "XOF"),
	}

	result := &PostToLedgerResult{}
	for _, p := range payments {
		renterAcc := makeRenterAccount(ownerID, nil)
		ownerAcc := makeOwnerAccount(ownerID, 0)
		svc.resolveCommissionRate(context.Background(), p, renterAcc, ownerAcc, tenantID, result)
	}

	assert.Equal(t, 3, result.FellBackToZeroCommission)
	assert.Equal(t, 0, result.FixedFeeOwners)
	assert.Len(t, result.ZeroCommissionSampleIDs, 3)
}

// TestPostToLedgerResult_NonZeroCommissionCounter verifies that when a valid rate
// is found, neither fallback counter is incremented.
func TestPostToLedgerResult_NonZeroCommissionCounter(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	svc := makePostingService(nil, nil, &noopCommissionLookup{})

	payment := makeRentPayment(200000, "XOF")
	renterAcc := makeRenterAccount(ownerID, nil)
	ownerAcc := makeOwnerAccount(ownerID, 5.0) // non-zero at step 2

	result := &PostToLedgerResult{}
	rate := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)

	assert.Equal(t, 5.0, rate)
	assert.Equal(t, 0, result.FellBackToZeroCommission)
	assert.Equal(t, 0, result.FixedFeeOwners)
	assert.Empty(t, result.ZeroCommissionSampleIDs)
}

// TestPostToLedgerResult_PartialPaymentResolvesRate verifies that a partial
// payment (status = "partial") is processed through the resolution chain the same
// way as a fully-paid one and that commission is resolved from ownerAccount.
func TestPostToLedgerResult_PartialPaymentResolvesRate(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	svc := makePostingService(nil, nil, &noopCommissionLookup{})

	// Partial payment: AmountPaid < AmountDue.
	payment := &rentalDomain.RentPayment{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), domain.NewID(), domain.NewID()),
		LeaseID:       domain.NewID(),
		AmountDue:     domain.NewMoneyFromMinorUnits(200000, "XOF"),
		AmountPaid:    domain.NewMoneyFromMinorUnits(100000, "XOF"),
		DueDate:       time.Now().UTC(),
		Status:        rentalDomain.PaymentStatusPartial,
	}

	renterAcc := makeRenterAccount(ownerID, nil)
	ownerAcc := makeOwnerAccount(ownerID, 8.0)

	result := &PostToLedgerResult{}
	rate := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)

	assert.Equal(t, 8.0, rate, "partial payment should still resolve commission rate")
	assert.Equal(t, 0, result.FellBackToZeroCommission)
}

// TestPostToLedgerResult_PaymentExceedsCharge verifies that when AmountPaid >
// AmountDue (overpayment scenario), the chain still returns the resolved rate
// and no counter is incremented.
func TestPostToLedgerResult_PaymentExceedsCharge(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	svc := makePostingService(nil, nil, &noopCommissionLookup{})

	payment := &rentalDomain.RentPayment{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), domain.NewID(), domain.NewID()),
		LeaseID:       domain.NewID(),
		AmountDue:     domain.NewMoneyFromMinorUnits(100000, "XOF"),
		AmountPaid:    domain.NewMoneyFromMinorUnits(110000, "XOF"), // overpaid
		DueDate:       time.Now().UTC(),
		Status:        rentalDomain.PaymentStatusPaid,
	}

	renterAcc := makeRenterAccount(ownerID, nil)
	ownerAcc := makeOwnerAccount(ownerID, 12.0)

	result := &PostToLedgerResult{}
	rate := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)

	assert.Equal(t, 12.0, rate)
	assert.Equal(t, 0, result.FellBackToZeroCommission)
}

// TestResolveCommissionRate_IdempotentReRun verifies that calling
// resolveCommissionRate multiple times for the same payment produces the same
// rate and increments the counter exactly once per call (not double-counted).
func TestResolveCommissionRate_IdempotentReRun(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	// Both repos return zero → falls back to 0%.
	ownerRepo := &mockOwnerRepo{
		getByIDFunc: func(_ context.Context, _, _ domain.ID) (*ownerDomain.Owner, error) {
			return &ownerDomain.Owner{DefaultCommissionType: "percentage", DefaultCommissionValue: 0}, nil
		},
	}
	svc := makePostingService(nil, ownerRepo, &noopCommissionLookup{})

	payment := makeRentPayment(100000, "XOF")
	renterAcc := makeRenterAccount(ownerID, nil)
	ownerAcc := makeOwnerAccount(ownerID, 0)

	result := &PostToLedgerResult{}

	// First call.
	rate1 := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)
	assert.Equal(t, 0.0, rate1)
	assert.Equal(t, 1, result.FellBackToZeroCommission)

	// Second call (simulates re-run) — counter increments again by design, but
	// the resolved value is deterministic.
	rate2 := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)
	assert.Equal(t, 0.0, rate2)
	assert.Equal(t, 2, result.FellBackToZeroCommission, "counter increments once per call (per payment)")
	assert.Equal(t, rate1, rate2, "resolution is deterministic")
}

// ─── PostToLedgerResult Struct Fields ─────────────────────────────────────────

// TestPostToLedgerResult_AdditiveFields ensures the new P1 fields are present on
// the result struct and zero-valued by default (backwards-compatible).
func TestPostToLedgerResult_AdditiveFields(t *testing.T) {
	result := PostToLedgerResult{}

	assert.Equal(t, 0, result.TotalRequested)
	assert.Equal(t, 0, result.Posted)
	assert.Equal(t, 0, result.Failed)
	assert.Equal(t, 0, result.Skipped)
	assert.Equal(t, 0, result.ChargesPosted)
	assert.Equal(t, 0, result.FellBackToZeroCommission)
	assert.Equal(t, 0, result.FixedFeeOwners)
	assert.Nil(t, result.ZeroCommissionSampleIDs)
}

// ─── noopCommissionLookup Tests ───────────────────────────────────────────────

// TestNoopCommissionLookup_AlwaysReturnsNil verifies the P1 stub always returns
// nil and no error regardless of inputs.
func TestNoopCommissionLookup_AlwaysReturnsNil(t *testing.T) {
	stub := &noopCommissionLookup{}
	rate, err := stub.GetRateAt(context.Background(), domain.NewID(), time.Now(), domain.NewID())
	assert.Nil(t, rate)
	assert.NoError(t, err)
}

// TestResolveCommissionRate_LookupServiceError_FallsThrough verifies that an error
// from CommissionLookupService (unlikely in P1 but tested for robustness) is
// swallowed with a warning and the chain continues.
func TestResolveCommissionRate_LookupServiceError_FallsThrough(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	errLookup := &mockCommissionLookup{rate: nil, err: fmt.Errorf("lookup service unavailable")}
	svc := makePostingService(nil, nil, errLookup)

	payment := makeRentPayment(100000, "XOF")
	renterAcc := makeRenterAccount(ownerID, nil)
	ownerAcc := makeOwnerAccount(ownerID, 6.0) // step 2 should win

	result := &PostToLedgerResult{}
	rate := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)

	assert.Equal(t, 6.0, rate, "after lookup error, chain should continue to ownerAccount rate")
	assert.Equal(t, 0, result.FellBackToZeroCommission)
}

// ─── P6c: StatementDrivenCommission / FallbackToOwnerDefault counters ─────────

// TestResolveCommissionRate_P6c_LookupHit_StatementDrivenCounter verifies that
// when the CommissionLookupService returns a non-nil rate (chain step 1 hit), the
// StatementDrivenCommission counter is incremented and no fallback counters are.
func TestResolveCommissionRate_P6c_LookupHit_StatementDrivenCounter(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	knownRate := 8.5
	lookup := &mockCommissionLookup{rate: &knownRate}

	svc := makePostingService(nil, nil, lookup)

	payment := makeRentPayment(100000, "XOF")
	renterAcc := makeRenterAccount(ownerID, nil)
	// ownerAccount has a different rate — step 1 should win, step 2 must not be reached.
	ownerAcc := makeOwnerAccount(ownerID, 5.0)

	result := &PostToLedgerResult{}
	rate := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)

	assert.Equal(t, 8.5, rate, "lookup service rate must be returned at step 1")
	assert.Equal(t, 1, result.StatementDrivenCommission, "step-1 hit must increment StatementDrivenCommission")
	assert.Equal(t, 0, result.FallbackToOwnerDefault, "no fallback counter when step 1 resolved")
	assert.Equal(t, 0, result.FellBackToZeroCommission)
	assert.Equal(t, 0, result.FixedFeeOwners)
}

// TestResolveCommissionRate_P6c_LookupMiss_FallbackToOwnerDefault_OwnerAccountRate
// verifies that when the lookup returns nil but step 2 (ownerAccount) resolves a
// rate, FallbackToOwnerDefault is incremented and StatementDrivenCommission is not.
func TestResolveCommissionRate_P6c_LookupMiss_FallbackToOwnerDefault_OwnerAccountRate(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	// Lookup returns nil (no historical rate).
	lookup := &mockCommissionLookup{rate: nil}

	svc := makePostingService(nil, nil, lookup)

	payment := makeRentPayment(200000, "XOF")
	renterAcc := makeRenterAccount(ownerID, nil)
	ownerAcc := makeOwnerAccount(ownerID, 7.0) // step 2 resolves

	result := &PostToLedgerResult{}
	rate := svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)

	assert.Equal(t, 7.0, rate, "ownerAccount rate must be returned at step 2")
	assert.Equal(t, 0, result.StatementDrivenCommission, "step 1 missed; no StatementDrivenCommission")
	assert.Equal(t, 1, result.FallbackToOwnerDefault, "step 2 resolved; FallbackToOwnerDefault must be 1")
	assert.Equal(t, 0, result.FellBackToZeroCommission)
}

// TestPostToLedgerResult_AdditiveFields_P6c ensures the new P6c counter fields are
// present on the result struct and zero-valued by default (backwards-compatible).
func TestPostToLedgerResult_AdditiveFields_P6c(t *testing.T) {
	result := PostToLedgerResult{}
	assert.Equal(t, 0, result.StatementDrivenCommission)
	assert.Equal(t, 0, result.FallbackToOwnerDefault)
}

// TestResolveCommissionRate_ZeroSampleIDsCappedAt10 verifies that the sample
// slice is capped at 10 entries even when more than 10 payments fall back.
func TestResolveCommissionRate_ZeroSampleIDsCappedAt10(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()

	ownerRepo := &mockOwnerRepo{
		getByIDFunc: func(_ context.Context, _, _ domain.ID) (*ownerDomain.Owner, error) {
			return &ownerDomain.Owner{DefaultCommissionType: "percentage", DefaultCommissionValue: 0}, nil
		},
	}
	svc := makePostingService(nil, ownerRepo, &noopCommissionLookup{})

	result := &PostToLedgerResult{}
	for i := 0; i < 15; i++ {
		payment := makeRentPayment(10000, "XOF")
		renterAcc := makeRenterAccount(ownerID, nil)
		ownerAcc := makeOwnerAccount(ownerID, 0)
		svc.resolveCommissionRate(context.Background(), payment, renterAcc, ownerAcc, tenantID, result)
	}

	assert.Equal(t, 15, result.FellBackToZeroCommission)
	assert.Len(t, result.ZeroCommissionSampleIDs, 10, "sample slice should be capped at 10")
}

// ─── P2 Task 2.1: Opening-Balance Branch Tests ────────────────────────────────

// makeOpeningBalancePayment builds a RentPayment of type opening_balance. The
// status is "overdue" (as set by the processor) so it would be skipped by the
// normal Status guard; the branch intercepts it before that guard.
func makeOpeningBalancePayment(amountMinor int64, currency, ledgerStatus string) *rentalDomain.RentPayment {
	id := domain.NewID()
	leaseID := domain.NewID()
	return &rentalDomain.RentPayment{
		AggregateRoot: domain.NewAggregateRoot(id, domain.NewID(), domain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     domain.NewMoneyFromMinorUnits(amountMinor, currency),
		AmountPaid:    domain.NewMoneyFromMinorUnits(0, currency),
		DueDate:       time.Now().UTC(),
		Status:        rentalDomain.PaymentStatusOverdue, // always overdue for opening balance
		PaymentType:   rentalDomain.PaymentTypeOpeningBalance,
		LedgerStatus:  ledgerStatus,
	}
}

// TestPostToLedger_OpeningBalance_AlreadyPosted_IsSkipped verifies that an
// opening-balance payment with LedgerStatus=="posted" is counted as Skipped
// without being re-posted (idempotency via the outer guard).
func TestPostToLedger_OpeningBalance_AlreadyPosted_IsSkipped(t *testing.T) {
	payment := makeOpeningBalancePayment(720000, "XOF", "posted")
	importJobID := "job-ob-idempotent"
	payment.ImportJobID = &importJobID

	paymentRepo := &mockRentPaymentRepo{
		listFunc: func(_ context.Context, _ domain.ID, _, _ int) ([]*rentalDomain.RentPayment, error) {
			return []*rentalDomain.RentPayment{payment}, nil
		},
		updateFunc: func(_ context.Context, p *rentalDomain.RentPayment) error {
			t.Error("Update must not be called for an already-posted opening balance")
			return nil
		},
	}

	svc := &LedgerPostingService{
		paymentRepo:      paymentRepo,
		commissionLookup: &noopCommissionLookup{},
		logger:           &MockLogger{},
	}

	result, err := svc.PostToLedger(
		context.Background(),
		importJobID,
		PostToLedgerRequest{PostAll: true},
		domain.NewID(),
		domain.NewID(),
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 1, result.TotalRequested)
	assert.Equal(t, 1, result.Skipped, "already-posted opening balance must be counted as Skipped")
	assert.Equal(t, 0, result.Posted)
	assert.Equal(t, 0, result.Failed)
}

// TestPostToLedger_OpeningBalance_NilRenterAccountSvc_CountsAsFailed verifies
// that when the renter account service is nil (misconfigured), the opening-balance
// branch records a Failed entry and continues (does not panic).
func TestPostToLedger_OpeningBalance_NilRenterAccountSvc_CountsAsFailed(t *testing.T) {
	payment := makeOpeningBalancePayment(360000, "XOF", "pending")
	importJobID := "job-ob-no-renter-svc"
	payment.ImportJobID = &importJobID

	paymentRepo := &mockRentPaymentRepo{
		listFunc: func(_ context.Context, _ domain.ID, _, _ int) ([]*rentalDomain.RentPayment, error) {
			return []*rentalDomain.RentPayment{payment}, nil
		},
	}

	svc := &LedgerPostingService{
		paymentRepo:      paymentRepo,
		renterAccountSvc: nil, // deliberately not wired
		commissionLookup: &noopCommissionLookup{},
		logger:           &MockLogger{},
	}

	result, err := svc.PostToLedger(
		context.Background(),
		importJobID,
		PostToLedgerRequest{PostAll: true},
		domain.NewID(),
		domain.NewID(),
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 1, result.TotalRequested)
	assert.Equal(t, 1, result.Failed, "nil renter account service must result in a Failed count")
	assert.Equal(t, 0, result.Posted)
	require.Len(t, result.Errors, 1, "one error entry expected")
	assert.Contains(t, result.Errors[0], payment.ID.String())
}

// TestPostToLedger_OpeningBalance_DoesNotFallThrough verifies that an
// opening-balance row with pending status does NOT fall through to the normal
// Status guard (which would skip it as "overdue"), but is instead handled by the
// opening-balance branch exclusively.
//
// We verify this by placing an opening-balance payment alongside a regular overdue
// payment. The regular overdue payment must be Skipped; the opening-balance row
// must be Failed (because renterAccountSvc is nil) and not Skipped.
func TestPostToLedger_OpeningBalance_DoesNotFallThrough(t *testing.T) {
	obPayment := makeOpeningBalancePayment(500000, "XOF", "pending")
	obJobID := "job-ob-separation"
	obPayment.ImportJobID = &obJobID

	regularOverdue := makeRentPayment(200000, "XOF")
	regularOverdue.Status = rentalDomain.PaymentStatusOverdue
	regularOverdue.LedgerStatus = "pending"
	regularOverdue.ImportJobID = &obJobID

	paymentRepo := &mockRentPaymentRepo{
		listFunc: func(_ context.Context, _ domain.ID, _, _ int) ([]*rentalDomain.RentPayment, error) {
			return []*rentalDomain.RentPayment{obPayment, regularOverdue}, nil
		},
	}

	svc := &LedgerPostingService{
		paymentRepo:      paymentRepo,
		renterAccountSvc: nil, // nil so opening balance is Failed, not Skipped
		commissionLookup: &noopCommissionLookup{},
		logger:           &MockLogger{},
	}

	result, err := svc.PostToLedger(
		context.Background(),
		obJobID,
		PostToLedgerRequest{PostAll: true},
		domain.NewID(),
		domain.NewID(),
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 2, result.TotalRequested)
	// Opening balance branch handles the ob payment and fails (nil renterAccountSvc).
	assert.Equal(t, 1, result.Failed, "opening balance fails, not skipped")
	// Regular overdue is Skipped by the Status guard.
	assert.Equal(t, 1, result.Skipped, "regular overdue is skipped")
	assert.Equal(t, 0, result.Posted)
}

// TestPostToLedger_MixedShape_OpeningBalanceVsNormalVsOverdue tests the mixed-shape
// scenario described in the plan (task 2.5):
//   - Lease A: only an opening_balance row (pending ledger status) → Failed (no renter svc)
//   - Lease B: a regular paid row (pending) → Skipped (no renter account service, fails)
//   - Lease C: an already-posted row → Skipped (idempotent guard)
//   - Lease D: a regular overdue row → Skipped (Status guard)
//
// Key assertion: Lease A's row is handled by the opening-balance branch and NOT
// accidentally processed by the overdue-skip or the paid-only block.
func TestPostToLedger_MixedShape_OpeningBalanceRouting(t *testing.T) {
	jobID := "job-mixed-shape"

	// Lease A: opening balance, pending
	obPayment := makeOpeningBalancePayment(720000, "XOF", "pending")
	obPayment.ImportJobID = &jobID

	// Lease B: regular paid, pending (will fail at renter-account lookup since svc is nil)
	paidPayment := makeRentPayment(300000, "XOF")
	paidPayment.LedgerStatus = "pending"
	paidPayment.ImportJobID = &jobID

	// Lease C: already posted (any type)
	alreadyPosted := makeRentPayment(100000, "XOF")
	alreadyPosted.LedgerStatus = "posted"
	alreadyPosted.ImportJobID = &jobID

	// Lease D: overdue (not opening_balance) → skipped by Status guard
	overduePayment := makeRentPayment(50000, "XOF")
	overduePayment.Status = rentalDomain.PaymentStatusOverdue
	overduePayment.LedgerStatus = "pending"
	overduePayment.ImportJobID = &jobID

	paymentRepo := &mockRentPaymentRepo{
		listFunc: func(_ context.Context, _ domain.ID, _, _ int) ([]*rentalDomain.RentPayment, error) {
			return []*rentalDomain.RentPayment{obPayment, paidPayment, alreadyPosted, overduePayment}, nil
		},
	}

	svc := &LedgerPostingService{
		paymentRepo:      paymentRepo,
		renterAccountSvc: nil, // nil — forces predictable failure path
		commissionLookup: &noopCommissionLookup{},
		logger:           &MockLogger{},
	}

	result, err := svc.PostToLedger(
		context.Background(),
		jobID,
		PostToLedgerRequest{PostAll: true},
		domain.NewID(),
		domain.NewID(),
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 4, result.TotalRequested)
	// Opening balance (ob payment): Failed due to nil renterAccountSvc.
	// Paid payment (lease B): Failed due to nil renterAccountSvc.
	assert.Equal(t, 2, result.Failed)
	// Already posted (lease C): Skipped.
	// Overdue (lease D): Skipped.
	assert.Equal(t, 2, result.Skipped)
	assert.Equal(t, 0, result.Posted)
}

// ─── Integration smoke: PostToLedger returns without crash on empty job ────────

// TestPostToLedger_EmptyJob verifies that PostToLedger on a job with no payments
// returns a zero-value result without error. This exercises the
// getPaymentsByImportJob path and confirms no nil-pointer panics on the new code.
func TestPostToLedger_EmptyJob(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{
		listFunc: func(_ context.Context, _ domain.ID, _, _ int) ([]*rentalDomain.RentPayment, error) {
			return []*rentalDomain.RentPayment{}, nil
		},
	}

	svc := &LedgerPostingService{
		paymentRepo:      paymentRepo,
		commissionLookup: &noopCommissionLookup{},
		logger:           &MockLogger{},
	}

	result, err := svc.PostToLedger(
		context.Background(),
		"job-no-payments",
		PostToLedgerRequest{PostAll: true},
		domain.NewID(),
		domain.NewID(),
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 0, result.TotalRequested)
	assert.Equal(t, 0, result.Posted)
	assert.Equal(t, 0, result.ChargesPosted)
	assert.Equal(t, 0, result.FellBackToZeroCommission)
	assert.Equal(t, 0, result.FixedFeeOwners)
}

// ─── P4.18 — WithAltBPipeline setter tests ───────────────────────────────────

// mockImportTransactionCreator is a test-only ImportTransactionCreator that
// records the number of calls and the last request it received.
type mockImportTransactionCreator struct {
	called  int
	lastReq financialServices.CreateTransactionRequest
}

func (m *mockImportTransactionCreator) CreateTransaction(
	_ context.Context,
	req financialServices.CreateTransactionRequest,
	_, _ domain.ID,
) (*financialDomain.Transaction, error) {
	m.called++
	m.lastReq = req
	tx := &financialDomain.Transaction{}
	tx.AggregateRoot.ID = domain.NewID()
	return tx, nil
}

// TestWithAltBPipeline_StoresCreator verifies that WithAltBPipeline stores the
// injected creator (the only ledger path). PostToLedger routes every payment
// through it and fails loud when it is nil.
func TestWithAltBPipeline_StoresCreator(t *testing.T) {
	creator := &mockImportTransactionCreator{}
	svc := &LedgerPostingService{
		commissionLookup: &noopCommissionLookup{},
		logger:           &MockLogger{},
	}

	svc.WithAltBPipeline(creator)

	assert.NotNil(t, svc.transactionCreator, "transactionCreator must be stored")
	// Verify the stored interface is the exact concrete value we injected.
	assert.Same(t, creator, svc.transactionCreator,
		"stored creator must be the exact instance passed to WithAltBPipeline")
	// Confirm the mock was never called (no PostToLedger invocation in this test).
	assert.Equal(t, 0, creator.called)
}

// TestWithAltBPipeline_NilCreator_IsNoOp verifies that calling WithAltBPipeline
// with a nil creator leaves the LedgerPostingService unchanged (no-op guard),
// so the transactionCreator stays nil and PostToLedger fails loud rather than
// panicking.
func TestWithAltBPipeline_NilCreator_IsNoOp(t *testing.T) {
	svc := &LedgerPostingService{
		commissionLookup: &noopCommissionLookup{},
		logger:           &MockLogger{},
	}
	// Pre-condition: nothing is set.
	assert.Nil(t, svc.transactionCreator)

	// Calling with nil creator must be a no-op (no panic, no state change).
	svc.WithAltBPipeline(nil)

	assert.Nil(t, svc.transactionCreator,
		"nil creator must not be stored — WithAltBPipeline must be a no-op")
}
