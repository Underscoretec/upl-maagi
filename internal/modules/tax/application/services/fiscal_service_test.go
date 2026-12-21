package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeTx struct{}

func (fakeTx) WithinTenantTx(ctx context.Context, _ string, fn func(context.Context) error) error {
	return fn(ctx)
}

type fakeProfiles struct {
	rows []*domain.PropertyFiscalProfile
}

func (f *fakeProfiles) Create(_ context.Context, p *domain.PropertyFiscalProfile) error {
	for _, r := range f.rows {
		if r.IsOpen() && p.IsOpen() && r.PropertyID == p.PropertyID {
			return domain.NewFiscalError(domain.ErrCodeFiscalProfileConflict, "")
		}
	}
	f.rows = append(f.rows, p)
	return nil
}
func (f *fakeProfiles) GetByID(_ context.Context, _, id sharedDomain.ID) (*domain.PropertyFiscalProfile, error) {
	for _, r := range f.rows {
		if r.ID == id {
			return r, nil
		}
	}
	return nil, domain.NewFiscalError(domain.ErrCodeFiscalProfileNotFound, "")
}
func (f *fakeProfiles) GetOpen(_ context.Context, _, property sharedDomain.ID, _ *sharedDomain.ID) (*domain.PropertyFiscalProfile, error) {
	for _, r := range f.rows {
		if r.IsOpen() && r.PropertyID == property {
			return r, nil
		}
	}
	return nil, nil
}
func (f *fakeProfiles) ListByProperty(_ context.Context, _, property sharedDomain.ID) ([]*domain.PropertyFiscalProfile, error) {
	var out []*domain.PropertyFiscalProfile
	for _, r := range f.rows {
		if r.PropertyID == property {
			out = append(out, r)
		}
	}
	return out, nil
}
func (f *fakeProfiles) Close(context.Context, *domain.PropertyFiscalProfile) error { return nil }

type fakeAssets struct {
	assets map[sharedDomain.ID]*domain.TaxableAsset
}

func (f *fakeAssets) Create(_ context.Context, a *domain.TaxableAsset) error {
	f.assets[a.ID] = a
	return nil
}
func (f *fakeAssets) GetByID(_ context.Context, _, id sharedDomain.ID) (*domain.TaxableAsset, error) {
	if a, ok := f.assets[id]; ok {
		return a, nil
	}
	return nil, domain.NewFiscalError(domain.ErrCodeAssetNotFound, "")
}
func (f *fakeAssets) List(context.Context, sharedDomain.ID, interfaces.TaxableAssetFilter, int, int) ([]*domain.TaxableAsset, int64, error) {
	return nil, 0, nil
}
func (f *fakeAssets) Update(context.Context, *domain.TaxableAsset) error { return nil }
func (f *fakeAssets) Delete(_ context.Context, _, id sharedDomain.ID) error {
	delete(f.assets, id)
	return nil
}
func (f *fakeAssets) AddProperty(_ context.Context, l *domain.TaxableAssetProperty) error {
	a := f.assets[l.AssetID]
	for _, e := range a.Properties {
		sameUnit := (e.UnitID == nil && l.UnitID == nil) || (e.UnitID != nil && l.UnitID != nil && *e.UnitID == *l.UnitID)
		if e.PropertyID == l.PropertyID && sameUnit {
			return domain.NewFiscalError(domain.ErrCodeAssetLinkExists, "")
		}
	}
	a.Properties = append(a.Properties, *l)
	return nil
}
func (f *fakeAssets) RemoveProperty(_ context.Context, _, assetID, linkID sharedDomain.ID) error {
	a := f.assets[assetID]
	for i, e := range a.Properties {
		if e.ID == linkID {
			a.Properties = append(a.Properties[:i], a.Properties[i+1:]...)
			return nil
		}
	}
	return domain.NewFiscalError(domain.ErrCodeAssetLinkNotFound, "")
}

type fakeRuleSets map[string][]domain.RuleSet

func (f fakeRuleSets) List(c string) []domain.RuleSet { return f[c] }

// Catalog returns a small catalog with the TVHA history (version 1 for 2025, version 2 from 2026).
func (f fakeRuleSets) Catalog(c string) []domain.CatalogEntry {
	if c != "CI" {
		return nil
	}
	to := 2025
	return []domain.CatalogEntry{
		{ID: "tvha.v2", RuleKey: "rate.tvha", Version: 2, EffectiveFromFiscalYear: 2026, Supersedes: "tvha.v1"},
		{ID: "tvha.v1", RuleKey: "rate.tvha", Version: 1, EffectiveFromFiscalYear: 2025, EffectiveToFiscalYear: &to},
		{ID: "irf.v1", RuleKey: "rate.irf", Version: 1, EffectiveFromFiscalYear: 2025},
	}
}
func (f fakeRuleSets) Get(c, id string) (*domain.RuleSet, bool) {
	for _, r := range f[c] {
		if r.ID == id {
			r := r
			return &r, true
		}
	}
	return nil, false
}

func newFiscalSvc() (*FiscalService, *fakeProfiles, *fakeAssets) {
	p := &fakeProfiles{}
	a := &fakeAssets{assets: map[sharedDomain.ID]*domain.TaxableAsset{}}
	m1, m2 := sharedDomain.Money{Amount: 3_000_000, Currency: "XOF"}, sharedDomain.Money{Amount: 6_000_000, Currency: "XOF"}
	rs := domain.RuleSet{
		ID: "ci-2027", FiscalYear: 2027, EffectiveFrom: "2027-01-01", VerificationStatus: domain.VerificationUnverified,
		FeeScale: &domain.FeeScale{Method: domain.FeeMethodPerSlice, VATApplies: true, VATRate: 0.18, Brackets: []domain.FeeBracket{
			{UpTo: &m1, Rate: 0.005}, {UpTo: &m2, Rate: 0.004}, {Rate: 0.003},
		}},
		TaxpayerCategories: ciTestCategories(),
	}
	return NewFiscalService(p, a, fakeTx{}, fakeRuleSets{"CI": {rs}}), p, a
}

func fiscalReq(property sharedDomain.ID, from time.Time, use domain.PropertyUse) CreateFiscalProfileRequest {
	return CreateFiscalProfileRequest{
		PropertyID: property, EffectiveFrom: from, ChangeReason: "test change",
		DevelopmentStatus: domain.DevelopmentStatusBuilt, Use: use,
	}
}

func fiscalCode(t *testing.T, err error) string {
	t.Helper()
	var fe *domain.FiscalError
	require.True(t, errors.As(err, &fe), "got %v", err)
	return fe.Code
}

func TestCreateFiscalProfileVersion_ClosesPreviousAndNeverEditsFacts(t *testing.T) {
	svc, repo, _ := newFiscalSvc()
	ctx := context.Background()
	tenant, user, property := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	first, err := svc.CreateFiscalProfileVersion(ctx, tenant, user, "CI", fiscalReq(property, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), domain.PropertyUseResidential))
	require.NoError(t, err)
	assert.True(t, first.IsCurrent)

	second, err := svc.CreateFiscalProfileVersion(ctx, tenant, user, "CI", fiscalReq(property, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), domain.PropertyUseCommercial))
	require.NoError(t, err)
	assert.True(t, second.IsCurrent)

	require.Len(t, repo.rows, 2)
	old, err := svc.GetFiscalProfile(ctx, tenant, first.ID)
	require.NoError(t, err)
	assert.False(t, old.IsCurrent)
	require.NotNil(t, old.EffectiveTo)
	assert.Equal(t, "2026-12-31", *old.EffectiveTo)
	assert.Equal(t, domain.PropertyUseResidential, old.Use, "previous version keeps its facts")

	list, err := svc.ListFiscalProfiles(ctx, tenant, property)
	require.NoError(t, err)
	assert.Len(t, list, 2)
}

func TestCreateFiscalProfileVersion_RejectsBackdatedAndInvalid(t *testing.T) {
	svc, repo, _ := newFiscalSvc()
	ctx := context.Background()
	tenant, user, property := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	_, err := svc.CreateFiscalProfileVersion(ctx, tenant, user, "CI", fiscalReq(property, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), domain.PropertyUseResidential))
	require.NoError(t, err)

	_, err = svc.CreateFiscalProfileVersion(ctx, tenant, user, "CI", fiscalReq(property, time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), domain.PropertyUseCommercial))
	assert.Equal(t, domain.ErrCodeEffectiveFromNotAfter, fiscalCode(t, err))
	assert.Len(t, repo.rows, 1)
	assert.True(t, repo.rows[0].IsOpen(), "a refused change leaves the open version untouched")

	_, err = svc.CreateFiscalProfileVersion(ctx, tenant, user, "CI", fiscalReq(property, time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC), "industrial"))
	assert.Equal(t, domain.ErrCodeInvalidPropertyUse, fiscalCode(t, err))
}

func TestTaxableAssetLifecycle_OneAssetSeveralUnits(t *testing.T) {
	svc, _, _ := newFiscalSvc()
	ctx := context.Background()
	tenant, user, property := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	u1, u2 := sharedDomain.NewID(), sharedDomain.NewID()

	asset, err := svc.CreateTaxableAsset(ctx, tenant, user, CreateTaxableAssetRequest{
		Kind: domain.TaxableAssetKindBuilding, Label: "Building A",
		Properties: []TaxablePropertyLinkInput{{PropertyID: property, UnitID: &u1}, {PropertyID: property, UnitID: &u2}},
	})
	require.NoError(t, err)
	assert.Len(t, asset.Properties, 2)

	_, err = svc.LinkProperty(ctx, tenant, user, asset.ID, TaxablePropertyLinkInput{PropertyID: property, UnitID: &u1})
	assert.Equal(t, domain.ErrCodeAssetLinkExists, fiscalCode(t, err))

	require.NoError(t, svc.UnlinkProperty(ctx, tenant, asset.ID, asset.Properties[0].ID))
	got, err := svc.GetTaxableAsset(ctx, tenant, asset.ID)
	require.NoError(t, err)
	assert.Len(t, got.Properties, 1)

	assert.Equal(t, domain.ErrCodeAssetLinkNotFound, fiscalCode(t, svc.UnlinkProperty(ctx, tenant, asset.ID, sharedDomain.NewID())))

	_, err = svc.CreateTaxableAsset(ctx, tenant, user, CreateTaxableAssetRequest{Kind: "castle", Label: "x"})
	assert.Equal(t, domain.ErrCodeInvalidAssetKind, fiscalCode(t, err))
}

func TestRuleSetsAndFeePreview(t *testing.T) {
	svc, _, _ := newFiscalSvc()

	list, err := svc.ListRuleSets(context.Background(), sharedDomain.NewID(), "CI")
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, domain.VerificationUnverified, list[0].VerificationStatus)
	assert.False(t, list[0].CanDriveAutomation)
	assert.True(t, list[0].ShowsUnverifiedFlag)
	assert.NotNil(t, list[0].Categories, "empty lists serialize as arrays")

	_, err = svc.ListRuleSets(context.Background(), sharedDomain.NewID(), "")
	assert.Equal(t, domain.ErrCodeCountryUnknown, fiscalCode(t, err))
	empty, err := svc.ListRuleSets(context.Background(), sharedDomain.NewID(), "SN")
	require.NoError(t, err)
	assert.Empty(t, empty)

	_, err = svc.GetRuleSet(context.Background(), sharedDomain.NewID(), "CI", "nope")
	assert.Equal(t, domain.ErrCodeRuleSetNotFound, fiscalCode(t, err))

	preview, err := svc.PreviewDeclarationFee(context.Background(), sharedDomain.NewID(), "CI", "ci-2027", 7_200_000, "", nil)
	require.NoError(t, err)
	assert.True(t, preview.Projection)
	assert.True(t, preview.UnverifiedRates)
	assert.Equal(t, int64(30_600), preview.ExclVAT.Amount)
	assert.Equal(t, int64(5_508), preview.VAT.Amount)

	_, err = svc.PreviewDeclarationFee(context.Background(), sharedDomain.NewID(), "CI", "ci-2027", -5, "", nil)
	assert.Equal(t, domain.ErrCodeInvalidAnnualRentalValue, fiscalCode(t, err))
	_, err = svc.PreviewDeclarationFee(context.Background(), sharedDomain.NewID(), "CI", "ci-2027", 100, "EUR", nil)
	assert.Equal(t, domain.ErrCodeFeeCurrencyMismatch, fiscalCode(t, err))
}
