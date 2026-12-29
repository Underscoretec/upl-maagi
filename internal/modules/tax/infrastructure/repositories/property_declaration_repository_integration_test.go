//go:build integration

package repositories

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Property declarations on the tax files against real Postgres with FORCE RLS (property tax P1.3): one annual
// declaration per tax file, the campaign candidates, the list and its search, and what the form reads.
func TestSqlcPropertyDeclarationRepository_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()
	dossiers := NewSqlcDossierRepository(pool)
	assets := NewSqlcTaxableAssetRepository(pool)
	repo := NewSqlcPropertyDeclarationRepository(pool)
	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := tenantCtx(tenantID)
	user := sharedDomain.NewID()

	sci := seedOwner(t, pool, tenantID, "company", "OWN-DECL")
	shop := seedProperty(t, pool, tenantID, sci, "Magasin Adjamé")
	seedTaxEngagement(t, pool, tenantID, shop, sci, "active")
	seedLease(t, pool, tenantID, shop, "active", "2026-04-01", "2028-03-31", 300_000, "XOF")
	seedLease(t, pool, tenantID, shop, "terminated", "2024-01-01", "2026-02-28", 250_000, "XOF")
	seedLease(t, pool, tenantID, shop, "draft", "2026-01-01", "2026-12-31", 999_000, "XOF")
	seedLease(t, pool, tenantID, shop, "active", "2025-01-01", "2025-12-31", 100_000, "XOF") // not in 2026

	_, created := openYear(t, ctx, dossiers, assets, tenantID, 2027)
	require.Equal(t, 1, created)
	cands, err := repo.CampaignDossiers(ctx, tenantID, 2027)
	require.NoError(t, err)
	require.Len(t, cands, 1)
	assert.False(t, cands[0].HasAnnual)
	country, ruleSetID, err := repo.FiscalYearRuleSet(ctx, tenantID, 2027)
	require.NoError(t, err)
	assert.Equal(t, "CI", country)
	assert.Equal(t, "ci-test", ruleSetID)
	_, none, err := repo.FiscalYearRuleSet(ctx, tenantID, 2030)
	require.NoError(t, err)
	assert.Empty(t, none, "a year not open has no rule set")

	dd, err := repo.Dossier(ctx, tenantID, cands[0].ID)
	require.NoError(t, err)
	require.NotNil(t, dd)
	assert.Equal(t, 2027, dd.FiscalYear)
	assert.Equal(t, "Magasin Adjamé", dd.AssetLabel)

	due := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)
	filing := time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)
	d := &taxDomain.PropertyDeclaration{
		ID: sharedDomain.NewID(), TenantID: tenantID, DossierID: dd.ID, TaxableAssetID: dd.AssetID, OwnerID: dd.OwnerID,
		FiscalYear: 2027, Kind: taxDomain.DeclarationKindAnnual, Status: taxDomain.DeclStatusReviewScheduled,
		DeclarationCategory: "legal_entity", StatutoryDueDate: &due, Targets: taxDomain.DeclarationTargets{Filing: &filing},
		Currency: "XOF", SubmissionMethod: taxDomain.SubmissionPaper, CreatedBy: &user,
	}
	require.NoError(t, repo.Create(ctx, d))
	twice := *d
	twice.ID = sharedDomain.NewID()
	var fe *taxDomain.FiscalError
	require.ErrorAs(t, repo.Create(ctx, &twice), &fe)
	assert.Equal(t, taxDomain.ErrCodeDeclarationExists, fe.Code, "one annual declaration per tax file")
	supp := twice
	supp.Kind, supp.Status = taxDomain.DeclarationKindSupplementary, taxDomain.DeclStatusRequired
	require.NoError(t, repo.Create(ctx, &supp), "supplementary declarations as needed")

	cands, err = repo.CampaignDossiers(ctx, tenantID, 2027)
	require.NoError(t, err)
	assert.True(t, cands[0].HasAnnual)

	// The form: the taxpayer, the parcel's property, the leases in force during 2026 (drafts and other years out).
	tp, err := repo.FormTaxpayer(ctx, tenantID, sci)
	require.NoError(t, err)
	assert.Equal(t, "SCI Konan", tp.Name)
	assert.Equal(t, "OWN-DECL", tp.OwnerCode)
	props, err := repo.FormProperties(ctx, tenantID, dd.AssetID)
	require.NoError(t, err)
	require.Len(t, props, 1)
	assert.Equal(t, "Magasin Adjamé", props[0].Title)
	leases, err := repo.FormLeases(ctx, tenantID, dd.AssetID, 2026, "XOF")
	require.NoError(t, err)
	require.Len(t, leases, 2)
	assert.Equal(t, 2, leases[0].MonthsInYear, "the lease ended in February")
	assert.Equal(t, int64(3_000_000), leases[0].AnnualRent, "annualised from the monthly rent")
	assert.Equal(t, 9, leases[1].MonthsInYear)
	assert.Equal(t, int64(3_600_000), leases[1].AnnualRent)

	// Save the workflow fields and read them back.
	form := taxDomain.DeclarationForm{ReferenceYear: 2026, Currency: "XOF", Taxpayer: tp, AssetLabel: dd.AssetLabel, Properties: props, Leases: leases}
	require.NoError(t, d.RecordReview(taxDomain.ReviewOutcomeRequired, "", true, time.Now()))
	require.NoError(t, d.Prepare(form, form.AnnualRentalValue(), "XOF", taxDomain.DeclarationFeeCharge{Scale: 40_000, ExclVAT: 33_000, VAT: 5_940, Total: 38_940, Policy: "scale"}, time.Now()))
	require.NoError(t, repo.Save(ctx, d))
	got, err := repo.Get(ctx, tenantID, d.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, taxDomain.DeclStatusInPreparation, got.Status)
	assert.Equal(t, int64(6_600_000), got.AnnualRentalValue)
	assert.Equal(t, int64(38_940), got.Fee.Total)
	require.Len(t, got.Form.Leases, 2)
	require.NotNil(t, got.Targets.Filing)
	assert.True(t, got.Targets.Filing.Equal(filing))

	// The list, its search and filters.
	year := 2027
	items, err := repo.List(ctx, tenantID, interfaces.DeclarationListFilter{FiscalYear: &year, Search: "adjame"})
	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, "SCI Konan", items[0].OwnerName)
	assert.Equal(t, taxDomain.DeclarationKindAnnual, items[0].Declaration.Kind, "the declaration with a statutory deadline first")
	items, err = repo.List(ctx, tenantID, interfaces.DeclarationListFilter{Kind: taxDomain.DeclarationKindSupplementary})
	require.NoError(t, err)
	assert.Len(t, items, 1)

	// Another agency sees none of it.
	other, err := repo.List(tenantCtx(otherTenant), otherTenant, interfaces.DeclarationListFilter{})
	require.NoError(t, err)
	assert.Empty(t, other)
	gone, err := repo.Get(tenantCtx(otherTenant), otherTenant, d.ID)
	require.NoError(t, err)
	assert.Nil(t, gone)
}
