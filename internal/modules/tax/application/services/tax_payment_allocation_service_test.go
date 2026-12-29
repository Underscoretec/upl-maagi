package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeAllocationRepo struct {
	installments map[sharedDomain.ID]interfaces.InstallmentForAllocation
	planned      map[sharedDomain.ID]int64
	plan         *sharedDomain.ID
	version      *sharedDomain.ID
	saved        []*domain.TaxPaymentAllocation
	recomputed   []sharedDomain.ID
	released     int
	reserveHeld  map[sharedDomain.ID]int64
}

func (f *fakeAllocationRepo) LockInstallmentsForAllocation(_ context.Context, _ sharedDomain.ID, ids []sharedDomain.ID) ([]interfaces.InstallmentForAllocation, error) {
	var out []interfaces.InstallmentForAllocation
	for _, id := range ids {
		if i, ok := f.installments[id]; ok {
			out = append(out, i)
		}
	}
	return out, nil
}
func (f *fakeAllocationRepo) PlannedForInstallments(context.Context, sharedDomain.ID, []sharedDomain.ID) (map[sharedDomain.ID]int64, error) {
	return f.planned, nil
}
func (f *fakeAllocationRepo) FindPlanForAsset(context.Context, sharedDomain.ID, sharedDomain.ID, sharedDomain.ID) (*sharedDomain.ID, *sharedDomain.ID, error) {
	return f.plan, f.version, nil
}
func (f *fakeAllocationRepo) Insert(_ context.Context, a []*domain.TaxPaymentAllocation) error {
	f.saved = append(f.saved, a...)
	return nil
}
func (f *fakeAllocationRepo) ListByDisbursement(_ context.Context, _, d sharedDomain.ID, status domain.TaxPaymentAllocationStatus) ([]*domain.TaxPaymentAllocation, error) {
	var out []*domain.TaxPaymentAllocation
	for _, a := range f.saved {
		if a.DisbursementID == d && (status == "" || a.Status == status) {
			out = append(out, a)
		}
	}
	return out, nil
}
func (f *fakeAllocationRepo) MarkSent(_ context.Context, _, id sharedDomain.ID, tx *sharedDomain.ID, at time.Time) (bool, error) {
	for _, a := range f.saved {
		if a.ID == id && a.Status == domain.AllocationPlanned {
			a.Status, a.LedgerTransactionID, a.SentAt = domain.AllocationSent, tx, &at
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeAllocationRepo) ReleaseByDisbursement(_ context.Context, _, d sharedDomain.ID, _ time.Time) (int64, error) {
	var n int64
	for _, a := range f.saved {
		if a.DisbursementID == d && a.Status == domain.AllocationPlanned {
			a.Status = domain.AllocationReleased
			n++
		}
	}
	f.released += int(n)
	return n, nil
}
func (f *fakeAllocationRepo) RecomputeInstallmentPaid(_ context.Context, _, id sharedDomain.ID) error {
	f.recomputed = append(f.recomputed, id)
	return nil
}
func (f *fakeAllocationRepo) PlannedFromReserve(context.Context, sharedDomain.ID, *sharedDomain.ID, []sharedDomain.ID) (map[sharedDomain.ID]int64, error) {
	if f.reserveHeld == nil {
		return map[sharedDomain.ID]int64{}, nil
	}
	return f.reserveHeld, nil
}
func (f *fakeAllocationRepo) ListViews(context.Context, sharedDomain.ID, interfaces.TaxPaymentAllocationViewFilter) ([]interfaces.TaxPaymentAllocationView, error) {
	return nil, nil
}

type fakePlanRecorder struct{ recorded []PlanReservePayment }

func (f *fakePlanRecorder) RecordReservePayment(_ context.Context, p PlanReservePayment) (bool, error) {
	f.recorded = append(f.recorded, p)
	return true, nil
}

func allocationFixture() (*TaxPaymentAllocationService, *fakeAllocationRepo, *fakePlanRecorder, *fakePlanEvents, sharedDomain.ID) {
	inst := sharedDomain.NewID()
	plan, version := sharedDomain.NewID(), sharedDomain.NewID()
	repo := &fakeAllocationRepo{
		installments: map[sharedDomain.ID]interfaces.InstallmentForAllocation{inst: {
			ID: inst, DossierID: sharedDomain.NewID(), Number: 2, Status: "pending", Amount: 100_000, Paid: 20_000, Currency: "XOF",
			OwnerID: sharedDomain.NewID(), AssetID: sharedDomain.NewID(), FiscalYear: 2026,
		}},
		planned: map[sharedDomain.ID]int64{inst: 30_000}, plan: &plan, version: &version,
	}
	rec, events := &fakePlanRecorder{}, &fakePlanEvents{}
	return NewTaxPaymentAllocationService(repo, fakeTx{}, rec, events), repo, rec, events, inst
}

func TestTaxPaymentAllocation_PlanChecks(t *testing.T) {
	svc, repo, _, _, inst := allocationFixture()
	ctx := context.Background()
	base := PlanTaxAllocationsRequest{TenantID: sharedDomain.NewID(), DisbursementID: sharedDomain.NewID(), Currency: "XOF", CreatedBy: sharedDomain.NewID()}

	req := base
	req.Lines = []TaxAllocationLine{{InstallmentID: inst, FromReserve: 50_001}}
	_, err := svc.Plan(ctx, req)
	assert.Equal(t, domain.ErrCodePaymentOverallocated, fiscalCode(t, err), "100 000 − 20 000 paid − 30 000 held by another draft")

	req.Lines = []TaxAllocationLine{{InstallmentID: sharedDomain.NewID(), FromReserve: 1}}
	_, err = svc.Plan(ctx, req)
	assert.Equal(t, domain.ErrCodePaymentObligationNotFound, fiscalCode(t, err))

	// An advance part is planned with the reserve part (P0.4c): the financial module requests the owner's advance.
	req.Lines = []TaxAllocationLine{{InstallmentID: inst, FromReserve: 1, Advance: 1}}
	planned, err := svc.Plan(ctx, req)
	require.NoError(t, err)
	require.Len(t, planned, 1)
	assert.Equal(t, int64(1), planned[0].Advance)
	assert.Equal(t, int64(2), planned[0].Amount)

	req = base
	req.Currency = "EUR"
	req.Lines = []TaxAllocationLine{{InstallmentID: inst, FromReserve: 1}}
	_, err = svc.Plan(ctx, req)
	assert.Equal(t, domain.ErrCodePaymentCurrencyMismatch, fiscalCode(t, err))

	req = base
	req.AccountingPost = "PC-X"
	req.Lines = []TaxAllocationLine{{InstallmentID: inst, FromReserve: 1}}
	_, err = svc.Plan(ctx, req)
	assert.Equal(t, domain.ErrCodePaymentMixedPosts, fiscalCode(t, err), "the instalment pays the authority itself")

	i := repo.installments[inst]
	i.Status = "paid"
	repo.installments[inst] = i
	req = base
	req.Lines = []TaxAllocationLine{{InstallmentID: inst, FromReserve: 1}}
	_, err = svc.Plan(ctx, req)
	assert.Equal(t, domain.ErrCodePaymentObligationNotPayable, fiscalCode(t, err))
	assert.Len(t, repo.saved, 1, "only the plan with an advance part was saved; every refused plan saved nothing")
}

func TestTaxPaymentAllocation_PlanSendRelease(t *testing.T) {
	svc, repo, rec, events, inst := allocationFixture()
	ctx := context.Background()
	tenant, disb := sharedDomain.NewID(), sharedDomain.NewID()
	planned, err := svc.Plan(ctx, PlanTaxAllocationsRequest{TenantID: tenant, DisbursementID: disb, Currency: "XOF",
		Lines: []TaxAllocationLine{{InstallmentID: inst, FromReserve: 50_000}}, CreatedBy: sharedDomain.NewID()})
	require.NoError(t, err)
	require.Len(t, planned, 1)
	a := planned[0]
	assert.Equal(t, domain.TaxPaymentAllocationID(tenant, disb, inst), a.ID, "derived: saving again inserts nothing")
	assert.Equal(t, domain.AllocationPlanned, a.Status)
	assert.Equal(t, int64(50_000), a.Amount)

	ledger := sharedDomain.NewID()
	require.NoError(t, svc.MarkSent(ctx, tenant, disb, []SentTaxAllocation{{AllocationID: a.ID, LedgerTransactionID: &ledger}}, time.Now(), sharedDomain.NewID()))
	assert.Equal(t, domain.AllocationSent, repo.saved[0].Status)
	assert.Equal(t, []sharedDomain.ID{inst}, repo.recomputed, "the instalment's paid amount is recomputed")
	require.Len(t, rec.recorded, 1, "the plan records the reserve payment")
	assert.Equal(t, ledger, rec.recorded[0].LedgerTransactionID)
	assert.Equal(t, []string{domain.EventTypeTaxPaymentRecorded}, events.types)

	// A replay changes nothing.
	require.NoError(t, svc.MarkSent(ctx, tenant, disb, nil, time.Now(), sharedDomain.NewID()))
	assert.Len(t, rec.recorded, 1)
	assert.Len(t, events.types, 1)

	// Release only touches planned allocations.
	require.NoError(t, svc.Release(ctx, tenant, disb))
	assert.Zero(t, repo.released)
}

func TestDossierPaymentFunding_ProposesPerOwnerInOrder(t *testing.T) {
	owner := sharedDomain.NewID()
	other := sharedDomain.NewID()
	repo := &fakeAllocationRepo{reserveHeld: map[sharedDomain.ID]int64{owner: 10_000}}
	svc := (&DossierService{}).WithPaymentFunding(repo, fakeReserves{owner: 60_000})
	m := func(v int64) sharedDomain.Money { return sharedDomain.Money{Amount: v, Currency: "XOF"} }
	rows := []ObligationResponse{
		{Amount: m(30_000), Payable: m(30_000), Taxpayer: DossierPartyResponse{OwnerID: owner}},
		{Amount: m(40_000), Payable: m(40_000), Taxpayer: DossierPartyResponse{OwnerID: owner}},
		{Amount: m(5_000), Payable: m(5_000), Taxpayer: DossierPartyResponse{OwnerID: other}},
	}
	require.NoError(t, svc.addPaymentFunding(context.Background(), sharedDomain.NewID(), "CI", rows))
	assert.Equal(t, int64(30_000), rows[0].ProposedFromReserve.Amount)
	assert.Equal(t, int64(20_000), rows[1].ProposedFromReserve.Amount, "60 000 − 10 000 held − 30 000 above")
	assert.Equal(t, int64(20_000), rows[1].Shortfall.Amount)
	assert.Equal(t, int64(60_000), rows[1].ReserveAvailable.Amount)
	assert.Equal(t, int64(10_000), rows[1].ReserveCommitted.Amount)
	assert.Equal(t, int64(5_000), rows[2].Shortfall.Amount, "no reserve")
}

type fakeReserves map[sharedDomain.ID]int64

func (f fakeReserves) ReservedForOwners(context.Context, sharedDomain.ID, []sharedDomain.ID) (map[sharedDomain.ID]int64, error) {
	return f, nil
}
