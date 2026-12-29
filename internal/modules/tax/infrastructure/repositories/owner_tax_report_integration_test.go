//go:build integration

package repositories_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/encryption"
)

// Property tax redesign P0.5c against real Postgres with FORCE RLS: the owners with a tax file and whether they are
// legal entities, one report per owner and period, the report's document, freeing a failed period.
func TestOwnerTaxReports_Integration(t *testing.T) {
	pool, closeFn := itPool(t)
	defer closeFn()
	keys, err := encryption.NewLocalKeyProvider(nil)
	require.NoError(t, err)
	accounts := repositories.NewSqlcPropertyTaxAccountRepository(pool, encryption.NewFieldEncryptor(keys))
	dossiers := repositories.NewSqlcDossierRepository(pool)
	assets := repositories.NewSqlcTaxableAssetRepository(pool)
	reports := repositories.NewSqlcOwnerTaxReportRepository(pool)
	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := itCtx(tenantID)
	user := sharedDomain.NewID()

	owner := itSeedOwner(t, pool, tenantID, "OWN-REP")
	profile, err := taxDomain.NewPropertyTaxAccount(tenantID, owner, user, "CI", nil)
	require.NoError(t, err)
	entity := taxDomain.TaxpayerType("legal_entity")
	profile.TaxpayerType = entity
	require.NoError(t, accounts.Create(ctx, profile))
	asset, err := taxDomain.NewTaxableAsset(tenantID, taxDomain.TaxableAssetKindParcel, "Report asset", "TF 1", user)
	require.NoError(t, err)
	require.NoError(t, assets.Create(ctx, asset))
	fy, err := taxDomain.NewFiscalYear(tenantID, "CI", 2026, "ci-test", user)
	require.NoError(t, err)
	d, err := taxDomain.NewAnnualDossier(tenantID, fy.ID, asset.ID, owner, &profile.ID, nil, "XOF", 0, taxDomain.DossierOriginManual, user)
	require.NoError(t, err)
	_, err = dossiers.SaveYearDossiers(ctx, fy, true, []*taxDomain.AnnualDossier{d})
	require.NoError(t, err)

	latest, err := reports.LatestTaxFileYear(ctx, tenantID, &owner, 2027)
	require.NoError(t, err)
	assert.Equal(t, 2026, latest, "January 2027 before its tax files: the report opens on 2026")
	latest, err = reports.LatestTaxFileYear(ctx, tenantID, nil, 2025)
	require.NoError(t, err)
	assert.Zero(t, latest, "no tax file up to 2025")

	owners, err := reports.OwnersWithTaxFiles(ctx, tenantID, 2026, []string{"2026-H1"})
	require.NoError(t, err)
	require.Len(t, owners, 1)
	assert.Equal(t, owner, owners[0].OwnerID)
	assert.True(t, owners[0].LegalEntity)
	assert.False(t, owners[0].Reported)

	now := time.Now().UTC()
	rec := interfaces.OwnerTaxReportRecord{ID: sharedDomain.NewID(), TenantID: tenantID, OwnerID: owner, FiscalYear: 2026, PeriodKey: "2026-H1",
		Trigger: interfaces.OwnerTaxReportSchedule, CreatedAt: now}
	ok, err := reports.Claim(ctx, rec)
	require.NoError(t, err)
	assert.True(t, ok)
	again := rec
	again.ID = sharedDomain.NewID()
	ok, err = reports.Claim(ctx, again)
	require.NoError(t, err)
	assert.False(t, ok, "one report per owner and period")
	owners, err = reports.OwnersWithTaxFiles(ctx, tenantID, 2026, []string{"2026-H1"})
	require.NoError(t, err)
	assert.True(t, owners[0].Reported)

	doc := sharedDomain.NewID()
	require.NoError(t, reports.SetDocument(ctx, tenantID, rec.ID, &doc, &now, "owner@example.test"))
	require.NoError(t, reports.Release(ctx, tenantID, rec.ID))
	got, err := reports.Get(ctx, tenantID, rec.ID)
	require.NoError(t, err)
	require.NotNil(t, got, "a printed report is not released")
	assert.Equal(t, doc, *got.DocumentID)
	assert.Equal(t, "owner@example.test", got.SentTo)

	failed := interfaces.OwnerTaxReportRecord{ID: sharedDomain.NewID(), TenantID: tenantID, OwnerID: owner, FiscalYear: 2026, PeriodKey: "2026-H2",
		Trigger: interfaces.OwnerTaxReportSchedule, CreatedAt: now}
	ok, err = reports.Claim(ctx, failed)
	require.NoError(t, err)
	require.True(t, ok)
	require.NoError(t, reports.Release(ctx, tenantID, failed.ID))
	ok, err = reports.Claim(ctx, failed)
	require.NoError(t, err)
	assert.True(t, ok, "a released period can be claimed again")

	list, err := reports.List(ctx, tenantID, owner)
	require.NoError(t, err)
	assert.Len(t, list, 2)
	none, err := reports.List(itCtx(otherTenant), otherTenant, owner)
	require.NoError(t, err)
	assert.Empty(t, none, "row-level security")

	setAsides, err := reports.SetAsidesByMonth(ctx, tenantID, owner, 2026)
	require.NoError(t, err)
	assert.Empty(t, setAsides)
	numbers, err := reports.ReceiptNumbers(ctx, tenantID, []sharedDomain.ID{sharedDomain.NewID()})
	require.NoError(t, err)
	assert.Empty(t, numbers)
}
