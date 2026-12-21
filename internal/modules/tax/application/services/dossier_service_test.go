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

// fakeDossierRepo keeps the year, its tax files and the recorded notices in memory. ON CONFLICT DO NOTHING is
// mirrored by keying tax files on taxpayer and asset.
type fakeDossierRepo struct {
	year      *domain.FiscalYear
	mandates  []interfaces.TaxMandate
	dossiers  map[string]*domain.AnnualDossier
	detail    *interfaces.DossierDetail
	active    int64
	recorded  *domain.Assessment
	lines     []domain.ObligationLine
	notices   map[sharedDomain.ID]*domain.Assessment
	cancelled []sharedDomain.ID
}

func newFakeDossierRepo() *fakeDossierRepo {
	return &fakeDossierRepo{dossiers: map[string]*domain.AnnualDossier{}, notices: map[sharedDomain.ID]*domain.Assessment{}}
}

func (f *fakeDossierRepo) GetFiscalYear(context.Context, sharedDomain.ID, string, int) (*domain.FiscalYear, error) {
	return f.year, nil
}
func (f *fakeDossierRepo) GetFiscalYearByID(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.FiscalYear, error) {
	return f.year, nil
}
func (f *fakeDossierRepo) ListFiscalYears(context.Context, sharedDomain.ID, string) ([]interfaces.FiscalYearSummary, error) {
	if f.year == nil {
		return nil, nil
	}
	return []interfaces.FiscalYearSummary{{FiscalYear: *f.year, DossierCount: int64(len(f.dossiers))}}, nil
}
func (f *fakeDossierRepo) ListTaxMandates(context.Context, sharedDomain.ID, string, int) ([]interfaces.TaxMandate, error) {
	return f.mandates, nil
}
func (f *fakeDossierRepo) SaveYearDossiers(_ context.Context, fy *domain.FiscalYear, isNew bool, ds []*domain.AnnualDossier) (int, error) {
	if isNew {
		f.year = fy
	}
	created := 0
	for _, d := range ds {
		key := d.TaxpayerOwnerID.String() + "/" + d.TaxableAssetID.String()
		if _, ok := f.dossiers[key]; !ok {
			f.dossiers[key] = d
			created++
		}
	}
	return created, nil
}
func (f *fakeDossierRepo) ListDossiers(context.Context, sharedDomain.ID, interfaces.DossierFilter) ([]interfaces.DossierSummary, int64, error) {
	return []interfaces.DossierSummary{{ID: sharedDomain.NewID()}}, 1, nil
}
func (f *fakeDossierRepo) GetDossier(context.Context, sharedDomain.ID, sharedDomain.ID) (*interfaces.DossierDetail, error) {
	return f.detail, nil
}
func (f *fakeDossierRepo) CountActiveAssessments(context.Context, sharedDomain.ID, sharedDomain.ID) (int64, error) {
	return f.active, nil
}
func (f *fakeDossierRepo) RecordAssessment(_ context.Context, a *domain.Assessment, _ int, lines []domain.ObligationLine) error {
	f.recorded, f.lines = a, lines
	f.notices[a.ID] = a
	return nil
}
func (f *fakeDossierRepo) GetAssessment(_ context.Context, _, id sharedDomain.ID) (*domain.Assessment, error) {
	return f.notices[id], nil
}
func (f *fakeDossierRepo) CancelAssessment(_ context.Context, _, id, _ sharedDomain.ID) (int, error) {
	f.cancelled = append(f.cancelled, id)
	return len(f.lines), nil
}
func (f *fakeDossierRepo) ListObligations(_ context.Context, _ sharedDomain.ID, filter interfaces.ObligationFilter) ([]interfaces.ObligationView, int64, error) {
	out := []interfaces.ObligationView{}
	if f.recorded == nil {
		return out, 0, nil
	}
	for _, l := range f.lines {
		id := f.recorded.ID
		out = append(out, interfaces.ObligationView{ID: sharedDomain.NewID(), DossierID: f.recorded.DossierID, AssessmentID: &id,
			Number: l.Number, Quarter: l.Quarter, DueDate: l.DueDate, Status: "pending", Amount: l.Amount, Currency: f.recorded.Currency})
	}
	return out, int64(len(out)), nil
}

type fakeTaxpayerProfiles struct {
	calls int
	fail  map[sharedDomain.ID]bool
}

func (f *fakeTaxpayerProfiles) EnsureTaxpayerProfile(_ context.Context, _, owner sharedDomain.ID, _ string, _ sharedDomain.ID) (sharedDomain.ID, error) {
	f.calls++
	if f.fail[owner] {
		return sharedDomain.ID{}, errors.New("boom")
	}
	return sharedDomain.NewID(), nil
}

func dossierRuleSets() fakeRuleSets {
	m := sharedDomain.Money{Amount: 3_000_000, Currency: "XOF"}
	return fakeRuleSets{"CI": {{
		ID: "ci-2027", FiscalYear: 2027, EffectiveFrom: "2027-01-01", VerificationStatus: domain.VerificationUnverified,
		Categories: []domain.RuleCategory{{Code: "irf", Label: "IRF"}, {Code: "ipf", Label: "IPF"}, {Code: "tvha", Label: "TVHA"}},
		FeeScale:   &domain.FeeScale{Method: domain.FeeMethodPerSlice, Brackets: []domain.FeeBracket{{UpTo: &m, Rate: 0.005}, {Rate: 0.003}}},
		Calendar: domain.RuleCalendar{InstalmentSplits: []domain.InstalmentSplit{
			{TaxpayerCategory: "individual", Percentages: []int{25, 25, 25, 25}, Dates: []string{"2027-03-15", "2027-06-15", "2027-09-15", "2027-12-15"}},
			{TaxpayerCategory: "legal_entity", Percentages: []int{50, 50}, Dates: []string{"2027-03-15", "2027-06-15"}},
		}},
		TaxpayerCategories: ciTestCategories(),
	}}}
}

func TestOpenFiscalYear_CreatesWhatEachMandateNeedsOnce(t *testing.T) {
	repo := newFakeDossierRepo()
	assets := &fakeAssets{assets: map[sharedDomain.ID]*domain.TaxableAsset{}}
	profiles := &fakeTaxpayerProfiles{fail: map[sharedDomain.ID]bool{}}
	svc := NewDossierService(repo, assets, profiles, dossierRuleSets()).WithCurrencies(ciCurrency)

	awa, sci, broken := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	villa, shop, studio := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	existingProfile, existingAsset := sharedDomain.NewID(), sharedDomain.NewID()
	profiles.fail[broken] = true
	repo.mandates = []interfaces.TaxMandate{
		{EngagementID: sharedDomain.NewID(), PropertyID: villa, OwnerID: awa, PropertyLabel: "Villa", TaxpayerProfileID: &existingProfile, TaxableAssetID: &existingAsset},
		{EngagementID: sharedDomain.NewID(), PropertyID: shop, OwnerID: sci, PropertyLabel: "Magasin"},
		{EngagementID: sharedDomain.NewID(), PropertyID: studio, OwnerID: sci, PropertyLabel: "Studio"},
		{EngagementID: sharedDomain.NewID(), PropertyID: sharedDomain.NewID(), OwnerID: broken, PropertyLabel: "Lot"},
	}

	res, err := svc.OpenFiscalYear(context.Background(), sharedDomain.NewID(), "ci", 2027, sharedDomain.NewID())
	require.NoError(t, err)
	assert.True(t, res.Created)
	assert.Equal(t, 3, res.DossiersCreated)
	assert.Equal(t, 1, res.ProfilesCreated, "SCI gets one profile for its two properties")
	assert.Equal(t, 2, res.AssetsCreated, "a parcel for the shop and one for the studio; the villa keeps its asset")
	assert.Equal(t, 2, profiles.calls, "SCI once, and the owner whose profile could not be created")
	require.Len(t, res.Skipped, 1)
	assert.Equal(t, broken, res.Skipped[0].OwnerID)
	assert.Equal(t, domain.ErrCodeDossierTaxpayerRequired, res.Skipped[0].Reason)
	assert.Equal(t, "CI", res.FiscalYear.CountryCode)
	assert.Equal(t, "ci-2027", res.FiscalYear.RuleSetID)
	assert.True(t, res.FiscalYear.UnverifiedRates)
	for _, d := range repo.dossiers {
		assert.Equal(t, "XOF", d.Currency, "the currency of the country")
		assert.Equal(t, domain.DossierOriginFiscalYearOpen, d.Origin)
	}

	// Opening again: the year exists, nothing new is created.
	res, err = svc.OpenFiscalYear(context.Background(), sharedDomain.NewID(), "CI", 2027, sharedDomain.NewID())
	require.NoError(t, err)
	assert.False(t, res.Created)

	// A closed year cannot be refreshed; a year without rules cannot be opened.
	repo.year.Status = domain.FiscalYearClosed
	_, err = svc.OpenFiscalYear(context.Background(), sharedDomain.NewID(), "CI", 2027, sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeFiscalYearClosed, fiscalCode(t, err))
	_, err = svc.OpenFiscalYear(context.Background(), sharedDomain.NewID(), "CI", 2031, sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeRuleSetNotFound, fiscalCode(t, err))
	_, err = svc.OpenFiscalYear(context.Background(), sharedDomain.NewID(), "", 2027, sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeCountryUnknown, fiscalCode(t, err))
}

func dossierDetail(taxpayerType string) *interfaces.DossierDetail {
	profile := sharedDomain.NewID()
	return &interfaces.DossierDetail{
		Dossier:    domain.AnnualDossier{ID: sharedDomain.NewID(), TaxpayerProfileID: &profile, Status: domain.DossierOpen, Currency: "XOF"},
		FiscalYear: 2027, CountryCode: "CI", RuleSetID: "ci-2027", FiscalYearStatus: "open", TaxpayerType: taxpayerType,
	}
}

func noticeReq(d *interfaces.DossierDetail) RecordNoticeRequest {
	return RecordNoticeRequest{DossierID: d.Dossier.ID, NoticeNumber: "AV-1", IssueDate: time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC),
		Lines: []NoticeLineInput{{Component: "irf", Amount: 300_000}, {Component: "TVHA", Amount: 20_002}}}
}

func TestRecordNotice_SchedulesInstalmentsFromTheCalendar(t *testing.T) {
	ctx := context.Background()
	repo := newFakeDossierRepo()
	svc := NewDossierService(repo, nil, nil, dossierRuleSets()).WithCurrencies(ciCurrency)

	repo.detail = dossierDetail("individual")
	res, err := svc.RecordNotice(ctx, sharedDomain.NewID(), noticeReq(repo.detail), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Empty(t, res.Warnings)
	assert.Equal(t, int64(320_002), res.Notice.Total.Amount)
	assert.Equal(t, "XOF", res.Notice.Total.Currency, "the tax file's currency when none is given")
	require.Len(t, res.Obligations, 4)
	assert.Equal(t, int64(80_000), res.Obligations[0].Amount.Amount)
	assert.Equal(t, int64(80_002), res.Obligations[3].Amount.Amount)

	repo.detail = dossierDetail("legal_entity")
	res, err = svc.RecordNotice(ctx, sharedDomain.NewID(), noticeReq(repo.detail), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Len(t, res.Obligations, 2, "a company pays in two")

	// Unknown taxpayer type: the notice is kept, the instalments wait.
	repo.detail = dossierDetail("")
	res, err = svc.RecordNotice(ctx, sharedDomain.NewID(), noticeReq(repo.detail), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, []string{domain.ErrCodeObligationsNeedTaxpayer}, res.Warnings)
	assert.Empty(t, res.Obligations)
	assert.Empty(t, repo.lines)
}

func TestRecordNotice_Refusals(t *testing.T) {
	ctx := context.Background()
	repo := newFakeDossierRepo()
	svc := NewDossierService(repo, nil, nil, dossierRuleSets()).WithCurrencies(ciCurrency)

	_, err := svc.RecordNotice(ctx, sharedDomain.NewID(), RecordNoticeRequest{DossierID: sharedDomain.NewID()}, sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeDossierNotFound, fiscalCode(t, err))

	repo.detail = dossierDetail("individual")
	repo.active = 1
	_, err = svc.RecordNotice(ctx, sharedDomain.NewID(), noticeReq(repo.detail), sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeAssessmentExists, fiscalCode(t, err), "one notice at a time")

	repo.active = 0
	repo.detail.FiscalYearStatus = "closed"
	_, err = svc.RecordNotice(ctx, sharedDomain.NewID(), noticeReq(repo.detail), sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeDossierClosed, fiscalCode(t, err))

	repo.detail = dossierDetail("individual")
	repo.detail.Dossier.TaxpayerProfileID = nil
	_, err = svc.RecordNotice(ctx, sharedDomain.NewID(), noticeReq(repo.detail), sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeDossierTaxpayerRequired, fiscalCode(t, err))

	repo.detail = dossierDetail("individual")
	bad := noticeReq(repo.detail)
	bad.Lines = []NoticeLineInput{{Component: "irf", Amount: 0}}
	_, err = svc.RecordNotice(ctx, sharedDomain.NewID(), bad, sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeInvalidAmount, fiscalCode(t, err))

	// A tax the year's rules do not have (here another country's) is refused; penalties are always allowed.
	foreign := noticeReq(repo.detail)
	foreign.Lines = []NoticeLineInput{{Component: "council_tax", Amount: 1_000}}
	_, err = svc.RecordNotice(ctx, sharedDomain.NewID(), foreign, sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeUnknownComponent, fiscalCode(t, err))
	withPenalties := noticeReq(repo.detail)
	withPenalties.Lines = append(withPenalties.Lines, NoticeLineInput{Component: "penalties", Amount: 5_000})
	res, err := svc.RecordNotice(ctx, sharedDomain.NewID(), withPenalties, sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, int64(325_002), res.Notice.Total.Amount)
	assert.Len(t, res.Notice.Lines, 3)

	_, err = svc.CancelNotice(ctx, sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeAssessmentNotFound, fiscalCode(t, err))
}

func TestGetDossier_ListsTheYearsTaxesAsComponents(t *testing.T) {
	repo := newFakeDossierRepo()
	repo.detail = dossierDetail("individual")
	svc := NewDossierService(repo, nil, nil, dossierRuleSets()).WithCurrencies(ciCurrency)
	d, err := svc.GetDossier(context.Background(), sharedDomain.NewID(), repo.detail.Dossier.ID)
	require.NoError(t, err)
	codes := []string{}
	for _, c := range d.Components {
		codes = append(codes, c.Code)
	}
	assert.Equal(t, []string{"irf", "ipf", "tvha", "penalties"}, codes)
	assert.Equal(t, "TVHA", d.Components[2].Label, "labels come from the country pack")
}

func TestListDossiers_YearNotOpenIsEmpty(t *testing.T) {
	svc := NewDossierService(newFakeDossierRepo(), nil, nil, dossierRuleSets()).WithCurrencies(ciCurrency)
	items, total, err := svc.ListDossiers(context.Background(), sharedDomain.NewID(), "CI", DossierListQuery{FiscalYear: 2027})
	require.NoError(t, err)
	assert.NotNil(t, items)
	assert.Empty(t, items)
	assert.Equal(t, int64(0), total)
	_, _, err = svc.ListDossiers(context.Background(), sharedDomain.NewID(), "", DossierListQuery{FiscalYear: 2027})
	assert.Equal(t, domain.ErrCodeCountryUnknown, fiscalCode(t, err))
}

func TestDossierDetail_TotalsIgnoreCancelledLines(t *testing.T) {
	d := dossierDetail("individual")
	d.Dossier.CarriedForwardArrears = 5_000
	n1 := &domain.Assessment{Status: domain.AssessmentStatusRecorded, Lines: []domain.AssessmentLine{{Component: "irf", Amount: 100_000}}, Currency: "XOF"}
	n2 := &domain.Assessment{Status: domain.AssessmentStatusCancelled, Lines: []domain.AssessmentLine{{Component: "irf", Amount: 999_000}}, Currency: "XOF"}
	d.Assessments = []*domain.Assessment{n1, n2}
	march, june := time.Date(2027, 3, 15, 0, 0, 0, 0, time.UTC), time.Date(2027, 6, 15, 0, 0, 0, 0, time.UTC)
	d.Obligations = []interfaces.ObligationView{
		{DueDate: march, Status: "paid", Amount: 50_000, Paid: 50_000, Currency: "XOF"},
		{DueDate: june, Status: "overdue", Amount: 50_000, Currency: "XOF"},
		{DueDate: march, Status: "cancelled", Amount: 499_500, Currency: "XOF"},
	}
	r := detailResponse(d)
	assert.Equal(t, int64(100_000), r.Totals.Assessed.Amount)
	assert.Equal(t, int64(1), r.Totals.NoticeCount)
	assert.Equal(t, int64(100_000), r.Totals.Obligations.Amount)
	assert.Equal(t, int64(55_000), r.Totals.Outstanding.Amount, "unpaid instalment plus arrears carried in")
	assert.Equal(t, int64(1), r.Totals.OverdueCount)
	require.NotNil(t, r.Totals.NextDueDate)
	assert.Equal(t, june, *r.Totals.NextDueDate)
	assert.Equal(t, int64(0), r.Obligations[2].Outstanding.Amount, "a cancelled instalment is owed by nobody")
}

// ciCurrency is Côte d'Ivoire's currency as its pack gives it.
func ciCurrency(country string) (string, bool) {
	if country == "CI" {
		return "XOF", true
	}
	return "", false
}

// Tax files are in the country's currency from its pack; a country without one cannot open a year, and
// nothing falls back to another country's currency.
func TestOpenFiscalYear_UsesTheCountryCurrency(t *testing.T) {
	repo := newFakeDossierRepo()
	owner, villa := sharedDomain.NewID(), sharedDomain.NewID()
	profile, asset := sharedDomain.NewID(), sharedDomain.NewID()
	repo.mandates = []interfaces.TaxMandate{{EngagementID: sharedDomain.NewID(), PropertyID: villa, OwnerID: owner, PropertyLabel: "Villa", TaxpayerProfileID: &profile, TaxableAssetID: &asset}}

	ghs := func(string) (string, bool) { return "GHS", true }
	svc := NewDossierService(repo, nil, nil, dossierRuleSets()).WithCurrencies(ghs)
	_, err := svc.OpenFiscalYear(context.Background(), sharedDomain.NewID(), "CI", 2027, sharedDomain.NewID())
	require.NoError(t, err)
	for _, d := range repo.dossiers {
		assert.Equal(t, "GHS", d.Currency, "the currency of the country, not of the fee scale")
	}

	none := func(string) (string, bool) { return "", false }
	_, err = NewDossierService(newFakeDossierRepo(), nil, nil, dossierRuleSets()).WithCurrencies(none).
		OpenFiscalYear(context.Background(), sharedDomain.NewID(), "CI", 2027, sharedDomain.NewID())
	var fe *domain.FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, domain.ErrCodeCountryCurrencyUnknown, fe.Code)
}
