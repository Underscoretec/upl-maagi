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

type fakeServiceRepo struct {
	prices   map[string]interfaces.TaxServicePrice
	owners   map[sharedDomain.ID][]interfaces.TaxServicePrice
	items    []domain.TaxServiceItem
	minutes  []interfaces.TaxTaskMinutes
	property *sharedDomain.ID
}

func (f *fakeServiceRepo) Prices(context.Context, sharedDomain.ID) ([]interfaces.TaxServicePrice, error) {
	var out []interfaces.TaxServicePrice
	for _, p := range f.prices {
		out = append(out, p)
	}
	return out, nil
}
func (f *fakeServiceRepo) SetPrices(_ context.Context, _ sharedDomain.ID, ps []interfaces.TaxServicePrice, _ sharedDomain.ID, _ time.Time) error {
	if f.prices == nil {
		f.prices = map[string]interfaces.TaxServicePrice{}
	}
	for _, p := range ps {
		f.prices[p.Service] = p
	}
	return nil
}
func (f *fakeServiceRepo) OwnerServices(_ context.Context, _, owner sharedDomain.ID) ([]interfaces.TaxServicePrice, error) {
	return f.owners[owner], nil
}
func (f *fakeServiceRepo) ReplaceOwnerServices(_ context.Context, _, owner sharedDomain.ID, s []interfaces.TaxServicePrice, _ sharedDomain.ID, _ time.Time) error {
	if f.owners == nil {
		f.owners = map[sharedDomain.ID][]interfaces.TaxServicePrice{}
	}
	f.owners[owner] = s
	return nil
}
func (f *fakeServiceRepo) InsertItem(_ context.Context, it *domain.TaxServiceItem) (bool, error) {
	for _, ex := range f.items {
		if ex.OwnerID == it.OwnerID && ex.Service == it.Service && ex.SourceKey == it.SourceKey {
			return false, nil
		}
	}
	f.items = append(f.items, *it)
	return true, nil
}
func (f *fakeServiceRepo) SetItemTransaction(_ context.Context, _, id, tx sharedDomain.ID) error {
	for i := range f.items {
		if f.items[i].ID == id {
			f.items[i].TransactionID = &tx
		}
	}
	return nil
}
func (f *fakeServiceRepo) GetItem(_ context.Context, _, id sharedDomain.ID) (*domain.TaxServiceItem, error) {
	for _, it := range f.items {
		if it.ID == id {
			cp := it
			return &cp, nil
		}
	}
	return nil, nil
}
func (f *fakeServiceRepo) DeleteItem(_ context.Context, _, id sharedDomain.ID) (bool, error) {
	for i, it := range f.items {
		if it.ID == id && it.TransactionID == nil {
			f.items = append(f.items[:i], f.items[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeServiceRepo) Items(_ context.Context, _ sharedDomain.ID, owner *sharedDomain.ID, year *int) ([]domain.TaxServiceItem, error) {
	var out []domain.TaxServiceItem
	for _, it := range f.items {
		if (owner == nil || it.OwnerID == *owner) && (year == nil || it.FiscalYear == *year) {
			out = append(out, it)
		}
	}
	return out, nil
}
func (f *fakeServiceRepo) TaskMinutes(context.Context, sharedDomain.ID, int) ([]interfaces.TaxTaskMinutes, error) {
	return f.minutes, nil
}
func (f *fakeServiceRepo) OwnerNames(_ context.Context, _ sharedDomain.ID, ids []sharedDomain.ID) (map[sharedDomain.ID]interfaces.ServiceOwner, error) {
	out := map[sharedDomain.ID]interfaces.ServiceOwner{}
	for _, id := range ids {
		out[id] = interfaces.ServiceOwner{Name: "Owner " + id.String()[:4]}
	}
	return out, nil
}
func (f *fakeServiceRepo) OwnerTaxProperty(context.Context, sharedDomain.ID, sharedDomain.ID, *sharedDomain.ID) (*sharedDomain.ID, error) {
	return f.property, nil
}

type fakeChargePoster struct{ charges []TaxServiceCharge }

func (p *fakeChargePoster) PostTaxServiceCharge(_ context.Context, _ sharedDomain.ID, c TaxServiceCharge) (sharedDomain.ID, error) {
	p.charges = append(p.charges, c)
	return sharedDomain.NewID(), nil
}

func expandedFixture(now time.Time) (*TaxExpandedService, *fakeServiceRepo, *fakeChargePoster) {
	prop := sharedDomain.NewID()
	repo := &fakeServiceRepo{property: &prop}
	poster := &fakeChargePoster{}
	svc := NewTaxExpandedService(repo, func(context.Context, sharedDomain.ID) string { return "CI" }, poster)
	svc.now = func() time.Time { return now }
	return svc, repo, poster
}

func TestTaxExpandedService_PricesStartAtZeroAndOwnersAreChargedWhatTheySigned(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	svc, repo, poster := expandedFixture(now)
	tenant, user, owner := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	prices, err := svc.Prices(ctx, tenant)
	require.NoError(t, err)
	require.Len(t, prices, len(domain.TaxServices))
	for _, p := range prices {
		assert.Zero(t, p.Amount, "RG9: every price starts at zero")
	}
	_, err = svc.SetPrices(ctx, tenant, SetPricesRequest{Prices: []ServicePrice{{Service: "passport", Amount: 1}}}, user)
	assert.ErrorContains(t, err, domain.ErrCodeServiceUnknown)
	_, err = svc.SetPrices(ctx, tenant, SetPricesRequest{Prices: []ServicePrice{{Service: domain.ServiceCertificate, Amount: 15_000}}}, user)
	require.NoError(t, err)

	// Not signed: recorded at zero, nothing charged.
	w, created, err := svc.RecordWork(ctx, tenant, RecordWorkRequest{OwnerID: owner, Service: domain.ServiceRepresentation, Description: "Dégrèvement"}, &user)
	require.NoError(t, err)
	require.True(t, created)
	assert.Zero(t, w.Amount)
	assert.False(t, w.Charged)
	assert.Empty(t, poster.charges)

	// Signed from 1 December: work from then is charged at the signed price, not the agency's.
	_, err = svc.SetOwnerServices(ctx, tenant, SetOwnerServicesRequest{OwnerID: owner, Services: []ServicePrice{{Service: domain.ServiceCertificate, Amount: 10_000}}}, user)
	assert.ErrorContains(t, err, domain.ErrCodeServiceInvalid, "the signing date is required")
	signed := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	os, err := svc.SetOwnerServices(ctx, tenant, SetOwnerServicesRequest{OwnerID: owner, SignedOn: &signed, Services: []ServicePrice{
		{Service: domain.ServiceCertificate, Amount: 10_000}, {Service: domain.ServiceReconstructionYear, Amount: 5_000}}}, user)
	require.NoError(t, err)
	assert.Equal(t, signed, *os.SignedOn)
	for _, s := range os.Services {
		if s.Service == domain.ServiceCertificate {
			assert.True(t, s.Signed)
			assert.Equal(t, int64(10_000), s.Amount)
		}
		if s.Service == domain.ServiceRepresentation {
			assert.False(t, s.Signed)
		}
	}
	before := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	w, _, err = svc.RecordWork(ctx, tenant, RecordWorkRequest{OwnerID: owner, Service: domain.ServiceReconstructionYear, Quantity: 3, PerformedOn: &before}, &user)
	require.NoError(t, err)
	assert.Zero(t, w.Amount, "done before the owner signed")
	w, _, err = svc.RecordWork(ctx, tenant, RecordWorkRequest{OwnerID: owner, Service: domain.ServiceReconstructionYear, Quantity: 3}, &user)
	require.NoError(t, err)
	assert.Equal(t, int64(15_000), w.Amount)
	assert.True(t, w.Charged)
	require.Len(t, poster.charges, 1)
	assert.Equal(t, *repo.property, poster.charges[0].PropertyID)

	// A certificate is recorded once, charged once.
	cert, profile := sharedDomain.NewID(), sharedDomain.NewID()
	require.NoError(t, svc.RecordCertificate(ctx, tenant, owner, profile, cert, "Attestation 2025", nil, &user))
	require.NoError(t, svc.RecordCertificate(ctx, tenant, owner, profile, cert, "Attestation 2025", nil, &user))
	assert.Len(t, poster.charges, 2)

	// A charged piece of work cannot be removed; an uncharged one can.
	assert.ErrorContains(t, svc.DeleteWork(ctx, tenant, w.ID), domain.ErrCodeServiceItemCharged)
	var free sharedDomain.ID
	for _, it := range repo.items {
		if it.TransactionID == nil {
			free = it.ID
		}
	}
	require.NoError(t, svc.DeleteWork(ctx, tenant, free))
	assert.ErrorContains(t, svc.DeleteWork(ctx, tenant, sharedDomain.NewID()), domain.ErrCodeServiceItemNotFound)

	// Without a property on the owner's tax files nothing is charged and the work is not kept.
	repo.property = nil
	_, _, err = svc.RecordWork(ctx, tenant, RecordWorkRequest{OwnerID: owner, Service: domain.ServiceCertificate}, &user)
	assert.ErrorContains(t, err, domain.ErrCodeServiceNoProperty)
}

func TestTaxExpandedService_Report(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	svc, repo, _ := expandedFixture(now)
	tenant, user, a, b := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	signed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	_, err := svc.SetOwnerServices(ctx, tenant, SetOwnerServicesRequest{OwnerID: a, SignedOn: &signed, Services: []ServicePrice{{Service: domain.ServiceCollection, Amount: 6_000}}}, user)
	require.NoError(t, err)
	for _, day := range []int{3, 10} {
		d := time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)
		_, err := svc.RecordVisit(ctx, tenant, a, sharedDomain.NewID(), "908", d, 2, &user)
		require.NoError(t, err)
	}
	created, err := svc.RecordVisit(ctx, tenant, a, sharedDomain.NewID(), "908", time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC), 2, &user)
	require.NoError(t, err)
	assert.False(t, created, "once per owner, post and day")
	_, _, err = svc.RecordWork(ctx, tenant, RecordWorkRequest{OwnerID: b, Service: domain.ServiceRepresentation}, &user)
	require.NoError(t, err)
	repo.minutes = []interfaces.TaxTaskMinutes{{OwnerID: a.String(), Minutes: 120, Done: 2}, {OwnerID: "", Minutes: 90, Done: 1}}

	r, err := svc.Report(ctx, tenant, 2026)
	require.NoError(t, err)
	require.Len(t, r.Rows, 3)
	assert.True(t, r.Rows[2].Unassigned, "tasks naming no owner last")
	var rowA TaxServiceReportRow
	for _, row := range r.Rows {
		if row.OwnerID != nil && *row.OwnerID == a {
			rowA = row
		}
	}
	assert.Equal(t, 2, rowA.Work[domain.ServiceCollection])
	assert.Equal(t, int64(12_000), rowA.Fees)
	assert.Equal(t, int64(120), rowA.Minutes)
	assert.Equal(t, int64(6_000), rowA.FeePerHour)
	assert.Equal(t, int64(12_000), r.Fees)
	assert.Equal(t, int64(210), r.Minutes)
}

func TestTaxDocumentService_CertificatesAndVisitsAreWork(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	docs, repo, _, _ := ownerTestService(now)
	work, srepo, _ := expandedFixture(now)
	docs.WithWork(work)
	tenant, user := sharedDomain.NewID(), sharedDomain.NewID()
	f := repo.facts

	// A certificate without its file is not work yet; with its file it is.
	c, err := docs.CreateCertificate(ctx, tenant, CertificateRequest{TaxpayerProfileID: f.ProfileID, Kind: "tax_compliance", FiscalYear: 2025}, user)
	require.NoError(t, err)
	assert.Empty(t, srepo.items)
	file := sharedDomain.NewID()
	_, err = docs.UpdateCertificate(ctx, tenant, c.ID, CertificateRequest{FileID: &file})
	require.NoError(t, err)
	require.Len(t, srepo.items, 1)
	assert.Equal(t, domain.ServiceCertificate, srepo.items[0].Service)

	// A visit marked done is work for each taxpayer on the post's sheet.
	signed := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	_, err = docs.CreateAuthorization(ctx, tenant, AuthorizationRequest{TaxpayerProfileID: f.ProfileID, Kinds: []string{"statement"}, Source: "contract", ContractSignedOn: &signed}, user)
	require.NoError(t, err)
	_, err = docs.UpdateDocuments(ctx, tenant, f.ProfileID, UpdateDocumentsRequest{Action: "request_at_office", Keys: []string{domain.StatementDocumentKey(2025)}}, user)
	require.NoError(t, err)
	res, err := docs.RecordOfficeVisit(ctx, tenant, RecordOfficeVisitRequest{AccountingPost: "908"}, user)
	require.NoError(t, err)
	assert.Equal(t, 1, res.Taxpayers)
	assert.Equal(t, 1, res.Recorded)
	res, err = docs.RecordOfficeVisit(ctx, tenant, RecordOfficeVisitRequest{AccountingPost: "908"}, user)
	require.NoError(t, err)
	assert.Equal(t, 0, res.Recorded, "the same visit once")
	tomorrow := now.Add(48 * time.Hour)
	_, err = docs.RecordOfficeVisit(ctx, tenant, RecordOfficeVisitRequest{AccountingPost: "908", VisitedOn: &tomorrow}, user)
	assert.ErrorContains(t, err, domain.ErrCodeServiceInvalid)
}
