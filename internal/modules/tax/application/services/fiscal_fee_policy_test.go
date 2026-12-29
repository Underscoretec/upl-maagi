package services

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeAgencyPolicy struct{ p *domain.FeePolicy }

func (f fakeAgencyPolicy) AgencyFeePolicy(context.Context, sharedDomain.ID) (*domain.FeePolicy, error) {
	return f.p, nil
}

type fakeFeeReader struct {
	rows  []interfaces.PropertyRentalValue
	owner sharedDomain.ID
}

func (f fakeFeeReader) PropertyOwnerID(context.Context, sharedDomain.ID, sharedDomain.ID) (sharedDomain.ID, error) {
	return f.owner, nil
}

func (f fakeFeeReader) OwnerNames(context.Context, sharedDomain.ID, []sharedDomain.ID) (map[sharedDomain.ID]interfaces.OwnerName, error) {
	return nil, nil
}

func (f fakeFeeReader) OwnerType(context.Context, sharedDomain.ID, sharedDomain.ID) (string, error) {
	return "", nil
}

func (f fakeFeeReader) OwnerLegalForm(context.Context, sharedDomain.ID, sharedDomain.ID) (string, error) {
	return "", nil
}

// ListRentalValues matches the search on the owner name and the property title, as the query does.
func (f fakeFeeReader) ListRentalValues(_ context.Context, _ sharedDomain.ID, _ int, _, _, search string) ([]interfaces.PropertyRentalValue, error) {
	out := make([]interfaces.PropertyRentalValue, len(f.rows))
	for i, r := range f.rows {
		q := strings.ToLower(search)
		r.MatchesSearch = q == "" || strings.Contains(strings.ToLower(r.OwnerName), q) || strings.Contains(strings.ToLower(r.PropertyTitle), q)
		out[i] = r
	}
	return out, nil
}

// fakeAccounts only answers the owner lookup the preview needs; any other call panics on the nil
// embedded interface, which would flag an unexpected dependency.
type fakeAccounts struct {
	interfaces.PropertyTaxAccountRepository
	byOwner map[sharedDomain.ID]*domain.PropertyTaxAccount
}

func (f fakeAccounts) GetByOwnerAndJurisdiction(_ context.Context, _, owner sharedDomain.ID, _ string) (*domain.PropertyTaxAccount, error) {
	return f.byOwner[owner], nil
}

func TestChangeReasonRequiredForEveryVersionAfterTheFirst(t *testing.T) {
	svc, _, _ := newFiscalSvc()
	ctx := context.Background()
	tenant, user, property := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	first := fiscalReq(property, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), domain.PropertyUseResidential)
	first.ChangeReason = "" // the first version needs no reason
	v1, err := svc.CreateFiscalProfileVersion(ctx, tenant, user, "CI", first)
	require.NoError(t, err)
	assert.Equal(t, user, v1.CreatedBy)
	assert.False(t, v1.CreatedAt.IsZero())

	second := fiscalReq(property, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), domain.PropertyUseCommercial)
	second.ChangeReason = "   "
	_, err = svc.CreateFiscalProfileVersion(ctx, tenant, user, "CI", second)
	assert.Equal(t, domain.ErrCodeChangeReasonRequired, fiscalCode(t, err))

	second.ChangeReason = "Ground floor now a shop"
	v2, err := svc.CreateFiscalProfileVersion(ctx, tenant, user, "CI", second)
	require.NoError(t, err)
	assert.Equal(t, "Ground floor now a shop", v2.ChangeReason)
	got, err := svc.GetFiscalProfile(ctx, tenant, v2.ID)
	require.NoError(t, err)
	assert.Equal(t, "Ground floor now a shop", got.ChangeReason)
	assert.Equal(t, user, got.CreatedBy)
}

func TestFeePreview_PolicyForgoneAndOwnerOverride(t *testing.T) {
	svc, _, _ := newFiscalSvc()
	ctx := context.Background()
	tenant, owner := sharedDomain.NewID(), sharedDomain.NewID()

	// No agency setting: the scale applies, nothing forgone.
	p, err := svc.PreviewDeclarationFee(ctx, tenant, "CI", "ci-2027", 7_200_000, "", nil)
	require.NoError(t, err)
	assert.Equal(t, domain.FeePolicySourceDefault, p.Policy.Source)
	assert.Equal(t, int64(30_600), p.Scale.ExclVAT.Amount)
	assert.Equal(t, int64(30_600), p.Charged.ExclVAT.Amount)
	assert.Equal(t, int64(0), p.Forgone.InclVAT.Amount)

	// Agency discount of 50%.
	half := domain.FeePolicy{Kind: domain.FeePolicyDiscount, DiscountPercent: 50}
	svc.WithFeePolicy(fakeAgencyPolicy{&half}, nil, fakeAccounts{byOwner: map[sharedDomain.ID]*domain.PropertyTaxAccount{}})
	p, err = svc.PreviewDeclarationFee(ctx, tenant, "CI", "ci-2027", 7_200_000, "", &owner)
	require.NoError(t, err)
	assert.Equal(t, domain.FeePolicySourceAgency, p.Policy.Source)
	assert.Equal(t, int64(15_300), p.Charged.ExclVAT.Amount)
	assert.Equal(t, int64(15_300), p.Forgone.ExclVAT.Amount)
	assert.Equal(t, int64(30_600), p.ExclVAT.Amount, "the scale fee stays on the response")

	// The owner's override beats the agency setting.
	waived := domain.FeePolicyWaived
	acct := &domain.PropertyTaxAccount{DeclarationFeePolicy: &waived}
	svc.WithFeePolicy(fakeAgencyPolicy{&half}, nil, fakeAccounts{byOwner: map[sharedDomain.ID]*domain.PropertyTaxAccount{owner: acct}})
	p, err = svc.PreviewDeclarationFee(ctx, tenant, "CI", "ci-2027", 7_200_000, "", &owner)
	require.NoError(t, err)
	assert.Equal(t, domain.FeePolicySourceOwner, p.Policy.Source)
	assert.Equal(t, int64(0), p.Charged.InclVAT.Amount)
	assert.Equal(t, int64(36_108), p.Forgone.InclVAT.Amount)
}

func TestForgoneFeesReport(t *testing.T) {
	svc, _, _ := newFiscalSvc()
	ctx := context.Background()
	tenant := sharedDomain.NewID()
	ownerA, ownerB := sharedDomain.NewID(), sharedDomain.NewID()
	waived := domain.FeePolicy{Kind: domain.FeePolicyWaived}
	rows := []interfaces.PropertyRentalValue{
		{PropertyID: sharedDomain.NewID(), PropertyTitle: "A1", OwnerID: ownerA, OwnerName: "Owner A", AnnualRentalValue: 7_200_000},
		{PropertyID: sharedDomain.NewID(), PropertyTitle: "A2", OwnerID: ownerA, OwnerName: "Owner A", AnnualRentalValue: 2_400_000},
		{PropertyID: sharedDomain.NewID(), PropertyTitle: "B1", OwnerID: ownerB, OwnerName: "Owner B", AnnualRentalValue: 3_000_000, OwnerOverride: &waived},
	}
	half := domain.FeePolicy{Kind: domain.FeePolicyDiscount, DiscountPercent: 50}
	svc.WithFeePolicy(fakeAgencyPolicy{&half}, fakeFeeReader{rows: rows}, nil)

	rep, err := svc.ForgoneFees(ctx, tenant, "CI", 2027, ForgoneFeesOptions{})
	require.NoError(t, err)
	assert.True(t, rep.Projection)
	assert.True(t, rep.UnverifiedRates)
	assert.Equal(t, RentalValueSource, rep.RentalValueSource)
	assert.Equal(t, "XOF", rep.Currency)
	require.Len(t, rep.Owners, 2)

	a := rep.Owners[0]
	assert.Equal(t, "Owner A", a.OwnerName)
	require.Len(t, a.Properties, 2)
	assert.Equal(t, int64(7_200_000), a.Properties[0].AnnualRentalValue.Amount)
	assert.Equal(t, int64(30_600), a.Properties[0].ScaleFee.ExclVAT.Amount)
	assert.Equal(t, int64(15_300), a.Properties[0].ChargedFee.ExclVAT.Amount)
	assert.Equal(t, int64(15_300), a.Properties[0].Forgone.ExclVAT.Amount)
	// 2,400,000 -> 12,000 scale, 6,000 charged at 50%.
	assert.Equal(t, int64(6_000), a.Properties[1].Forgone.ExclVAT.Amount)
	assert.Equal(t, int64(9_600_000), a.Totals.AnnualRentalValue.Amount)
	assert.Equal(t, int64(42_600), a.Totals.ScaleFee.ExclVAT.Amount)
	assert.Equal(t, int64(21_300), a.Totals.Forgone.ExclVAT.Amount)

	b := rep.Owners[1]
	assert.Equal(t, domain.FeePolicySourceOwner, b.Policy.Source)
	assert.Equal(t, int64(15_000), b.Totals.ScaleFee.ExclVAT.Amount)
	assert.Equal(t, int64(0), b.Totals.ChargedFee.ExclVAT.Amount)
	assert.Equal(t, int64(15_000), b.Totals.Forgone.ExclVAT.Amount)

	assert.Equal(t, int64(12_600_000), rep.Totals.AnnualRentalValue.Amount)
	assert.Equal(t, int64(57_600), rep.Totals.ScaleFee.ExclVAT.Amount)
	assert.Equal(t, int64(36_300), rep.Totals.Forgone.ExclVAT.Amount)
	assert.Equal(t, rep.Totals.ScaleFee.InclVAT.Amount, rep.Totals.ChargedFee.InclVAT.Amount+rep.Totals.Forgone.InclVAT.Amount)
	assert.Equal(t, 2, rep.OwnerCount)
	assert.Equal(t, 3, rep.PropertyCount)
	assert.Equal(t, 2, rep.OwnersWithForgone)
	assert.Equal(t, 2, rep.Total)
	assert.False(t, rep.HasNext)

	_, err = svc.ForgoneFees(ctx, tenant, "CI", 2031, ForgoneFeesOptions{})
	assert.Equal(t, domain.ErrCodeRuleSetNotFound, fiscalCode(t, err))
	_, err = svc.ForgoneFees(ctx, tenant, "", 2027, ForgoneFeesOptions{})
	assert.Equal(t, domain.ErrCodeCountryUnknown, fiscalCode(t, err))
}

// Owners come most forgone first, one page at a time; the totals and counts cover every owner.
func TestForgoneFeesReport_Pages(t *testing.T) {
	svc, _, _ := newFiscalSvc()
	ctx := context.Background()
	charged := domain.FeePolicy{Kind: domain.FeePolicyScale}
	waived := domain.FeePolicy{Kind: domain.FeePolicyWaived}
	var rows []interfaces.PropertyRentalValue
	// Five owners: Small, Big and Mid have their fee waived; Paid1 and Paid2 pay the scale.
	for _, o := range []struct {
		name   string
		value  int64
		policy *domain.FeePolicy
	}{{"Small", 1_000_000, &waived}, {"Paid1", 5_000_000, &charged}, {"Big", 9_000_000, &waived}, {"Paid2", 5_000_000, &charged}, {"Mid", 4_000_000, &waived}} {
		rows = append(rows, interfaces.PropertyRentalValue{
			PropertyID: sharedDomain.NewID(), PropertyTitle: o.name, OwnerID: sharedDomain.NewID(), OwnerName: o.name,
			AnnualRentalValue: o.value, OwnerOverride: o.policy,
		})
	}
	svc.WithFeePolicy(fakeAgencyPolicy{}, fakeFeeReader{rows: rows}, nil)
	names := func(r *ForgoneFeesReport) []string {
		out := []string{}
		for _, o := range r.Owners {
			out = append(out, o.OwnerName)
		}
		return out
	}

	all, err := svc.ForgoneFees(ctx, sharedDomain.NewID(), "CI", 2027, ForgoneFeesOptions{PageSize: 100})
	require.NoError(t, err)
	assert.Equal(t, []string{"Big", "Mid", "Small", "Paid1", "Paid2"}, names(all))

	p1, err := svc.ForgoneFees(ctx, sharedDomain.NewID(), "CI", 2027, ForgoneFeesOptions{Page: 1, PageSize: 2})
	require.NoError(t, err)
	assert.Equal(t, []string{"Big", "Mid"}, names(p1))
	assert.Equal(t, 5, p1.Total)
	assert.True(t, p1.HasNext)
	assert.Equal(t, 5, p1.OwnerCount)
	assert.Equal(t, 3, p1.OwnersWithForgone)
	assert.Equal(t, all.Totals, p1.Totals, "totals cover every owner, not the page")

	p3, err := svc.ForgoneFees(ctx, sharedDomain.NewID(), "CI", 2027, ForgoneFeesOptions{Page: 3, PageSize: 2})
	require.NoError(t, err)
	assert.Equal(t, []string{"Paid2"}, names(p3))
	assert.False(t, p3.HasNext)

	gap, err := svc.ForgoneFees(ctx, sharedDomain.NewID(), "CI", 2027, ForgoneFeesOptions{OnlyForgone: true, Page: 2, PageSize: 2})
	require.NoError(t, err)
	assert.Equal(t, []string{"Small"}, names(gap))
	assert.Equal(t, 3, gap.Total)
	assert.Equal(t, 5, gap.OwnerCount)

	past, err := svc.ForgoneFees(ctx, sharedDomain.NewID(), "CI", 2027, ForgoneFeesOptions{Page: 9, PageSize: 2})
	require.NoError(t, err)
	assert.Empty(t, past.Owners)
	assert.NotNil(t, past.Owners, "an empty page is a list, not null")
}

// Inactive owners are left out by default and counted; the status filter shows them with their own
// totals. Search narrows the list, never the totals.
func TestForgoneFeesReport_StatusAndSearch(t *testing.T) {
	svc, _, _ := newFiscalSvc()
	ctx := context.Background()
	row := func(owner, title, status string, value int64) interfaces.PropertyRentalValue {
		return interfaces.PropertyRentalValue{PropertyID: sharedDomain.NewID(), PropertyTitle: title, OwnerID: ownerIDs[owner],
			OwnerName: owner, OwnerStatus: status, AnnualRentalValue: value}
	}
	rows := []interfaces.PropertyRentalValue{
		row("Awa Kone", "Villa Cocody", "active", 7_200_000),
		row("Awa Kone", "Studio Plateau", "active", 2_400_000),
		row("Jean Yao", "Duplex Riviera", "active", 3_000_000),
		row("Ali Traore", "Magasin Adjame", "inactive", 5_000_000),
	}
	svc.WithFeePolicy(fakeAgencyPolicy{}, fakeFeeReader{rows: rows}, nil)
	names := func(r *ForgoneFeesReport) []string {
		out := []string{}
		for _, o := range r.Owners {
			out = append(out, o.OwnerName)
		}
		return out
	}

	active, err := svc.ForgoneFees(ctx, sharedDomain.NewID(), "CI", 2027, ForgoneFeesOptions{})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"Awa Kone", "Jean Yao"}, names(active))
	assert.Equal(t, 2, active.OwnerCount)
	assert.Equal(t, 3, active.PropertyCount)
	assert.Equal(t, 1, active.InactiveOwnerCount)
	assert.Equal(t, int64(12_600_000), active.Totals.AnnualRentalValue.Amount, "the inactive owner is not in the totals")

	inactive, err := svc.ForgoneFees(ctx, sharedDomain.NewID(), "CI", 2027, ForgoneFeesOptions{OwnerStatus: OwnerStatusFilterInactive})
	require.NoError(t, err)
	assert.Equal(t, []string{"Ali Traore"}, names(inactive))
	assert.Equal(t, "inactive", inactive.Owners[0].OwnerStatus)
	assert.Equal(t, int64(5_000_000), inactive.Totals.AnnualRentalValue.Amount)

	all, err := svc.ForgoneFees(ctx, sharedDomain.NewID(), "CI", 2027, ForgoneFeesOptions{OwnerStatus: OwnerStatusFilterAll})
	require.NoError(t, err)
	assert.Equal(t, 3, all.OwnerCount)
	assert.Equal(t, int64(17_600_000), all.Totals.AnnualRentalValue.Amount)

	// A property title finds its owner with every property; the totals stay those of all active owners.
	found, err := svc.ForgoneFees(ctx, sharedDomain.NewID(), "CI", 2027, ForgoneFeesOptions{Search: "plateau"})
	require.NoError(t, err)
	assert.Equal(t, []string{"Awa Kone"}, names(found))
	assert.Len(t, found.Owners[0].Properties, 2)
	assert.Equal(t, 1, found.Total)
	assert.Equal(t, 2, found.OwnerCount)
	assert.Equal(t, active.Totals, found.Totals)

	none, err := svc.ForgoneFees(ctx, sharedDomain.NewID(), "CI", 2027, ForgoneFeesOptions{Search: "traore"})
	require.NoError(t, err)
	assert.Empty(t, none.Owners, "an inactive owner is not found among active owners")
}

var ownerIDs = map[string]sharedDomain.ID{"Awa Kone": sharedDomain.NewID(), "Jean Yao": sharedDomain.NewID(), "Ali Traore": sharedDomain.NewID()}

func TestFiscalProfile_AssetHoldingDefaultsFromTheOwnersClassification(t *testing.T) {
	ctx := context.Background()
	tenant, user := sharedDomain.NewID(), sharedDomain.NewID()
	owner := sharedDomain.NewID()
	date := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

	run := func(class domain.TaxpayerType, holding domain.AssetHolding) (*FiscalProfileResponse, error) {
		svc, _, _ := newFiscalSvc()
		acct := &domain.PropertyTaxAccount{TaxpayerType: class}
		svc.WithFeePolicy(nil, fakeFeeReader{owner: owner}, fakeAccounts{byOwner: map[sharedDomain.ID]*domain.PropertyTaxAccount{owner: acct}})
		req := fiscalReq(sharedDomain.NewID(), date, domain.PropertyUseResidential)
		req.AssetHolding = holding
		return svc.CreateFiscalProfileVersion(ctx, tenant, user, "CI", req)
	}

	for class, want := range map[domain.TaxpayerType]domain.AssetHolding{
		domain.TaxpayerType("legal_entity"):      domain.AssetHoldingEnterprise,
		domain.TaxpayerType("large_enterprise"):  domain.AssetHoldingEnterprise,
		domain.TaxpayerType("medium_enterprise"): domain.AssetHoldingEnterprise,
		domain.TaxpayerType("individual"):        domain.AssetHoldingPersonal,
	} {
		resp, err := run(class, "")
		require.NoError(t, err, string(class))
		require.NotNil(t, resp.AssetHolding, string(class))
		assert.Equal(t, want, *resp.AssetHolding, string(class))
	}

	// An individual enterprise has no default: the holding stays unset and saving is not blocked (the
	// estimate will say it is missing).
	resp, err := run(domain.TaxpayerType("individual_enterprise"), "")
	require.NoError(t, err)
	assert.Nil(t, resp.AssetHolding)
	resp, err = run(domain.TaxpayerType("individual_enterprise"), domain.AssetHoldingPersonal)
	require.NoError(t, err)
	assert.Equal(t, domain.AssetHoldingPersonal, *resp.AssetHolding)

	// A company with a personal asset saves too: only an estimate reports the inconsistency.
	resp, err = run(domain.TaxpayerType("legal_entity"), domain.AssetHoldingPersonal)
	require.NoError(t, err)
	assert.Equal(t, domain.AssetHoldingPersonal, *resp.AssetHolding)

	// An unrecognised holding value is refused.
	_, err = run(domain.TaxpayerType("individual"), domain.AssetHolding("everything"))
	assert.Equal(t, domain.ErrCodeInvalidAssetHolding, fiscalCode(t, err))

	// An unknown classification leaves the holding unset (no guess); an explicit value is kept.
	resp, err = run(domain.TaxpayerTypeUnknown, "")
	require.NoError(t, err)
	assert.Nil(t, resp.AssetHolding)
	resp, err = run(domain.TaxpayerTypeUnknown, domain.AssetHoldingEnterprise)
	require.NoError(t, err)
	assert.Equal(t, domain.AssetHoldingEnterprise, *resp.AssetHolding)
}

func TestListRulesCatalog_VersionHistoryAndYearFilter(t *testing.T) {
	svc, _, _ := newFiscalSvc()

	all, err := svc.ListRulesCatalog("CI", "", 0)
	require.NoError(t, err)
	require.Len(t, all, 3)
	byID := map[string]*RulesCatalogEntryResponse{}
	for _, e := range all {
		byID[e.ID] = e
	}
	assert.Equal(t, "tvha.v2", byID["tvha.v1"].SupersededBy, "the old entry says what replaced it")
	assert.Equal(t, "", byID["tvha.v2"].SupersededBy)
	assert.Nil(t, byID["tvha.v2"].InForce, "no year filter: no in_force flag")

	tvha, err := svc.ListRulesCatalog("CI", "rate.tvha", 0)
	require.NoError(t, err)
	assert.Len(t, tvha, 2)

	y2025, err := svc.ListRulesCatalog("CI", "rate.tvha", 2025)
	require.NoError(t, err)
	require.Len(t, y2025, 1)
	assert.Equal(t, "tvha.v1", y2025[0].ID)
	require.NotNil(t, y2025[0].InForce)
	assert.True(t, *y2025[0].InForce)
	y2026, _ := svc.ListRulesCatalog("CI", "rate.tvha", 2026)
	require.Len(t, y2026, 1)
	assert.Equal(t, "tvha.v2", y2026[0].ID)

	_, err = svc.ListRulesCatalog("", "", 0)
	assert.Equal(t, domain.ErrCodeCountryUnknown, fiscalCode(t, err))
	none, err := svc.ListRulesCatalog("SN", "", 0)
	require.NoError(t, err)
	assert.Empty(t, none)
}

func TestFeePreviewAndReportAreProjectionsWithABasis(t *testing.T) {
	svc, _, _ := newFiscalSvc()
	p, err := svc.PreviewDeclarationFee(context.Background(), sharedDomain.NewID(), "CI", "ci-2027", 3_000_000, "", nil)
	require.NoError(t, err)
	assert.True(t, p.Projection)
	assert.Equal(t, domain.EstimateNoteAuthorityFinal, p.Note)
	assert.NotNil(t, p.Basis, "never null")
}
