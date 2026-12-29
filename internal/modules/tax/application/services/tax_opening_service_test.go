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

// --- fakes ---------------------------------------------------------------------------------------------------

type openingFake struct {
	year       *domain.FiscalYear
	props      []sharedDomain.ID
	assets     map[sharedDomain.ID][]interfaces.OpeningAsset
	dossiers   map[sharedDomain.ID]*interfaces.DossierDetail
	byAsset    map[sharedDomain.ID]sharedDomain.ID
	figures    map[sharedDomain.ID]interfaces.OpeningFigures
	penalties  []interfaces.NewObligation
	notices    []RecordNoticeRequest
	paid       []RecordPaidToDateRequest
	account    *PropertyTaxAccountResponse
	setAccount []string
}

func newOpeningFake() *openingFake {
	return &openingFake{assets: map[sharedDomain.ID][]interfaces.OpeningAsset{}, dossiers: map[sharedDomain.ID]*interfaces.DossierDetail{},
		byAsset: map[sharedDomain.ID]sharedDomain.ID{}, figures: map[sharedDomain.ID]interfaces.OpeningFigures{},
		account: &PropertyTaxAccountResponse{}}
}

// repo
func (f *openingFake) AssetsForProperty(_ context.Context, _, p sharedDomain.ID) ([]interfaces.OpeningAsset, error) {
	return f.assets[p], nil
}
func (f *openingFake) DossierForAsset(_ context.Context, _, _, asset, _ sharedDomain.ID) (*sharedDomain.ID, error) {
	if d, ok := f.byAsset[asset]; ok {
		return &d, nil
	}
	return nil, nil
}
func (f *openingFake) DossiersByArticle(context.Context, sharedDomain.ID, string) ([]interfaces.ArticleDossier, error) {
	return nil, nil
}
func (f *openingFake) OwnerProperties(context.Context, sharedDomain.ID, sharedDomain.ID) ([]sharedDomain.ID, error) {
	return f.props, nil
}
func (f *openingFake) SetOpening(_ context.Context, _, d sharedDomain.ID, fig interfaces.OpeningFigures, _ sharedDomain.ID) error {
	f.figures[d] = fig
	return nil
}
func (f *openingFake) PropertyTitle(context.Context, sharedDomain.ID, sharedDomain.ID) (string, error) {
	return "Villa", nil
}
func (f *openingFake) ImportPenalties(_ context.Context, _, d sharedDomain.ID) (int64, error) {
	var n int64
	for _, p := range f.penalties {
		if p.DossierID == d {
			n++
		}
	}
	return n, nil
}

// dossiers
func (f *openingFake) GetFiscalYear(context.Context, sharedDomain.ID, string, int) (*domain.FiscalYear, error) {
	return f.year, nil
}
func (f *openingFake) SaveYearDossiers(_ context.Context, _ *domain.FiscalYear, _ bool, ds []*domain.AnnualDossier) (int, error) {
	for _, d := range ds {
		f.dossiers[d.ID] = &interfaces.DossierDetail{Dossier: *d, FiscalYear: 2026}
		f.byAsset[d.TaxableAssetID] = d.ID
	}
	return len(ds), nil
}
func (f *openingFake) GetDossier(_ context.Context, _, id sharedDomain.ID) (*interfaces.DossierDetail, error) {
	return f.dossiers[id], nil
}
func (f *openingFake) AddObligation(_ context.Context, o interfaces.NewObligation) error {
	f.penalties = append(f.penalties, o)
	return nil
}

// assets
type openingAssetsFake struct{ f *openingFake }

func (a openingAssetsFake) Create(context.Context, *domain.TaxableAsset) error { return nil }
func (a openingAssetsFake) AddProperty(_ context.Context, l *domain.TaxableAssetProperty) error {
	a.f.assets[l.PropertyID] = append(a.f.assets[l.PropertyID], interfaces.OpeningAsset{ID: l.AssetID})
	return nil
}

// profiles
func (f *openingFake) EnsureTaxpayerProfile(context.Context, sharedDomain.ID, sharedDomain.ID, string, sharedDomain.ID) (sharedDomain.ID, error) {
	return sharedDomain.IDFromName("profile"), nil
}
func (f *openingFake) GetAccount(context.Context, sharedDomain.ID, sharedDomain.ID) (*PropertyTaxAccountResponse, error) {
	return f.account, nil
}
func (f *openingFake) SetAccountNumber(_ context.Context, _, _, _ sharedDomain.ID, req SetAccountNumberRequest) (*PropertyTaxAccountResponse, error) {
	f.setAccount = append(f.setAccount, req.AccountNumber)
	f.account.HasAccountNumber, f.account.AccountNumberLast4 = true, req.AccountNumber[len(req.AccountNumber)-4:]
	return f.account, nil
}
func (f *openingFake) UpdateAccount(context.Context, sharedDomain.ID, sharedDomain.ID, sharedDomain.ID, UpdatePropertyTaxAccountRequest) (*PropertyTaxAccountResponse, error) {
	return f.account, nil
}

// notices and payments
func (f *openingFake) RecordNotice(_ context.Context, tenant sharedDomain.ID, req RecordNoticeRequest, _ sharedDomain.ID) (*RecordNoticeResponse, error) {
	f.notices = append(f.notices, req)
	a, _ := domain.NewNotice(domain.NoticeInput{TenantID: tenant, DossierID: req.DossierID, ProfileID: sharedDomain.IDFromName("profile"),
		NoticeNumber: req.NoticeNumber, IssueDate: req.IssueDate, TotalOnly: true, Total: req.Total, Currency: "XOF", Source: domain.AssessmentSourceManual, CreatedBy: sharedDomain.NewID()})
	f.dossiers[req.DossierID].Assessments = append(f.dossiers[req.DossierID].Assessments, a)
	return &RecordNoticeResponse{Warnings: []string{}}, nil
}
func (f *openingFake) RecordPaidToDate(_ context.Context, _, _ sharedDomain.ID, req RecordPaidToDateRequest, _ sharedDomain.ID) (*RecordedPaymentResponse, error) {
	f.paid = append(f.paid, req)
	id := sharedDomain.NewID()
	return &RecordedPaymentResponse{PaymentID: &id}, nil
}

func openingSvc(f *openingFake) *TaxOpeningService {
	return NewTaxOpeningService(f, f, openingAssetsFake{f}, f, f, f, func(context.Context, sharedDomain.ID) string { return "XOF" }, passTx{})
}

func i64(v int64) *int64 { return &v }

// --- tests -----------------------------------------------------------------------------------------------------

func TestTaxOpening_FullEntryArrearsPaidFirstAndRunAgain(t *testing.T) {
	f := newOpeningFake()
	f.year = &domain.FiscalYear{ID: sharedDomain.NewID(), Year: 2026, Status: domain.FiscalYearOpen}
	property := sharedDomain.NewID()
	f.props = []sharedDomain.ID{property}
	svc := openingSvc(f)
	ctx, tenant, owner, user := context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	on := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	row := OpeningRow{OwnerID: owner, Country: "ci", FiscalYear: 2026, TaxpayerAccount: "1234567 a", NoticeTotal: i64(288_000),
		EstimatedTotal: i64(250_000), PreviousYearTotal: i64(240_000), Arrears: i64(60_000), Penalties: i64(5_000),
		PaidToDate: i64(80_000), PaidToDateOn: &on, Balance: i64(273_000), InternalNotes: "Notice requested"}

	res, err := svc.ApplyRow(ctx, tenant, row, user)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"taxable_asset", "tax_file", "notice", "penalty", "paid_to_date"}, res.Created, "the owner's single property; everything created")
	assert.Equal(t, []string{"1234567A"}, f.setAccount, "the account as printed on the notice")
	require.Len(t, f.notices, 1)
	assert.Equal(t, int64(288_000), f.notices[0].Total)
	assert.Contains(t, f.notices[0].NoticeNumber, "OPENING-2026-", "a number of its own per tax file when none is printed")
	assert.NotEqual(t, "OPENING-2026", f.notices[0].NoticeNumber)
	fig := f.figures[res.DossierID]
	assert.Equal(t, int64(0), *fig.CarriedForward, "the paid amount settles the 60 000 of arrears first")
	assert.Equal(t, int64(250_000), *fig.Estimated)
	assert.Equal(t, int64(240_000), *fig.PreviousYear)
	assert.Equal(t, "Notice requested", *fig.InternalNote)
	require.Len(t, f.paid, 1)
	assert.Equal(t, int64(20_000), f.paid[0].Amount, "the rest pays the year's instalments")
	assert.Equal(t, on, f.paid[0].Date)

	// Applied again: nothing new (the paid to date is recorded as a total, so it writes nothing more).
	res2, err := svc.ApplyRow(ctx, tenant, row, user)
	require.NoError(t, err)
	assert.Equal(t, res.DossierID, res2.DossierID)
	assert.Len(t, f.notices, 1)
	assert.Len(t, f.penalties, 1)
	assert.Empty(t, res2.Warnings)
}

func TestTaxOpening_Refusals(t *testing.T) {
	f := newOpeningFake()
	svc := openingSvc(f)
	ctx, tenant, owner, user := context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	code := func(err error) string { c, _, _, _ := OpeningErrorDetails(err); return c }

	_, err := svc.ApplyRow(ctx, tenant, OpeningRow{OwnerID: owner, FiscalYear: 2026, Arrears: i64(10), NoticeTotal: i64(100), Balance: i64(50)}, user)
	assert.Equal(t, ErrCodeOpeningBalanceMismatch, code(err))
	_, err = svc.ApplyRow(ctx, tenant, OpeningRow{OwnerID: owner, FiscalYear: 2026, NoticeTotal: i64(100), PaidToDate: i64(150)}, user)
	assert.Equal(t, ErrCodeOpeningPaidTooMuch, code(err))
	_, err = svc.ApplyRow(ctx, tenant, OpeningRow{OwnerID: owner, FiscalYear: 2026}, user)
	assert.Equal(t, ErrCodeOpeningYearNotOpen, code(err))

	f.year = &domain.FiscalYear{ID: sharedDomain.NewID(), Year: 2026, Status: domain.FiscalYearOpen}
	f.props = []sharedDomain.ID{sharedDomain.NewID(), sharedDomain.NewID()}
	_, err = svc.ApplyRow(ctx, tenant, OpeningRow{OwnerID: owner, FiscalYear: 2026}, user)
	assert.Equal(t, ErrCodeOpeningPropertyNeeded, code(err), "several properties: name one")

	// Two lots on one property and no reference: say which.
	property := sharedDomain.NewID()
	f.assets[property] = []interfaces.OpeningAsset{{ID: sharedDomain.NewID(), AuthorityReference: "Lot 2800"}, {ID: sharedDomain.NewID(), AuthorityReference: "Lot 2802"}}
	_, err = svc.ApplyRow(ctx, tenant, OpeningRow{OwnerID: owner, PropertyID: &property, FiscalYear: 2026}, user)
	assert.Equal(t, ErrCodeOpeningAssetAmbiguous, code(err))
	res, err := svc.ApplyRow(ctx, tenant, OpeningRow{OwnerID: owner, PropertyID: &property, FiscalYear: 2026, CadastralReference: "lot  2802"}, user)
	require.NoError(t, err)
	assert.Equal(t, []string{"tax_file"}, res.Created, "the lot's asset exists; a row without amounts creates the entry")

	// A profile with another account keeps it, with a warning.
	f.account = &PropertyTaxAccountResponse{HasAccountNumber: true, AccountNumberLast4: "999Z"}
	res, err = svc.ApplyRow(ctx, tenant, OpeningRow{OwnerID: owner, PropertyID: &property, FiscalYear: 2026, CadastralReference: "Lot 2802", TaxpayerAccount: "1234567A"}, user)
	require.NoError(t, err)
	assert.Equal(t, []string{WarnOpeningAccountDiffers}, res.Warnings)

	// A notice with another total is corrected on the tax file, not by the import.
	_, err = svc.ApplyRow(ctx, tenant, OpeningRow{OwnerID: owner, PropertyID: &property, FiscalYear: 2026, CadastralReference: "Lot 2802", NoticeTotal: i64(100)}, user)
	require.NoError(t, err)
	_, err = svc.ApplyRow(ctx, tenant, OpeningRow{OwnerID: owner, PropertyID: &property, FiscalYear: 2026, CadastralReference: "Lot 2802", NoticeTotal: i64(200)}, user)
	assert.Equal(t, ErrCodeOpeningNoticeDiffers, code(err))
}
