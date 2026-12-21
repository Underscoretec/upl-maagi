//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// Property tax redesign P0.1: validates the sqlc/pgx fiscal profile and taxable asset repositories, the
// taxpayer profile columns on tax.property_tax_accounts and the L1 rule-set load against real Postgres
// with FORCE RLS.

func fiscalTestPool(t *testing.T) (*pgxpool.Pool, func()) {
	t.Helper()
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err)
	return pool, func() { pool.Close(); tb.Close() }
}

func tenantCtx(tenantID sharedDomain.ID) context.Context {
	return sharedb.ContextWithUserRole(sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")
}

func fiscalFacts(use taxDomain.PropertyUse) taxDomain.FiscalFacts {
	built := 85.5
	return taxDomain.FiscalFacts{
		AuthorityFiscalReference: "DGI-42", LandTitleNumber: "TF-1", CadastralReference: "CAD-9",
		BuiltAreaSqm: &built, DevelopmentStatus: taxDomain.DevelopmentStatusBuilt, Use: use,
		ExemptionNotes: "none",
	}
}

func TestSqlcPropertyFiscalProfileRepository_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()

	repo := NewSqlcPropertyFiscalProfileRepository(pool)
	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	propertyID, userID, unitID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	ctx := tenantCtx(tenantID)

	first, err := taxDomain.NewPropertyFiscalProfile(tenantID, propertyID, nil, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), fiscalFacts(taxDomain.PropertyUseResidential), "", userID)
	require.NoError(t, err)
	require.NoError(t, repo.Create(ctx, first))

	// Round trip, including nullable areas and dates.
	got, err := repo.GetByID(ctx, tenantID, first.ID)
	require.NoError(t, err)
	assert.Equal(t, "DGI-42", got.AuthorityFiscalReference)
	assert.Equal(t, taxDomain.PropertyUseResidential, got.Use)
	require.NotNil(t, got.BuiltAreaSqm)
	assert.InDelta(t, 85.5, *got.BuiltAreaSqm, 0.001)
	assert.Nil(t, got.LandAreaSqm)
	assert.Nil(t, got.EffectiveTo)
	assert.Nil(t, got.UnitID)

	open, err := repo.GetOpen(ctx, tenantID, propertyID, nil)
	require.NoError(t, err)
	require.NotNil(t, open)
	assert.Equal(t, first.ID, open.ID)

	// Only one open version per property: a second open row is refused as a conflict.
	dup, _ := taxDomain.NewPropertyFiscalProfile(tenantID, propertyID, nil, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), fiscalFacts(taxDomain.PropertyUseCommercial), "", userID)
	err = repo.Create(ctx, dup)
	var fe *taxDomain.FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxDomain.ErrCodeFiscalProfileConflict, fe.Code)

	// The change: close the open version, then insert the new one.
	next, _ := taxDomain.NewPropertyFiscalProfile(tenantID, propertyID, nil, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), fiscalFacts(taxDomain.PropertyUseCommercial), "", userID)
	require.NoError(t, first.SupersedeWith(next, userID))
	require.NoError(t, repo.Close(ctx, first))
	require.NoError(t, repo.Create(ctx, next))

	closed, err := repo.GetByID(ctx, tenantID, first.ID)
	require.NoError(t, err)
	require.NotNil(t, closed.EffectiveTo)
	assert.Equal(t, "2026-12-31", closed.EffectiveTo.Format("2006-01-02"))
	assert.Equal(t, taxDomain.PropertyUseResidential, closed.Use, "closed version keeps its facts")
	require.NotNil(t, closed.ClosedAt)

	// Closing twice is refused.
	assert.Error(t, repo.Close(ctx, first))

	list, err := repo.ListByProperty(ctx, tenantID, propertyID)
	require.NoError(t, err)
	require.Len(t, list, 2)
	assert.Equal(t, next.ID, list[0].ID, "newest first")

	// A unit has its own open version next to the property's.
	unitProfile, _ := taxDomain.NewPropertyFiscalProfile(tenantID, propertyID, &unitID, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), fiscalFacts(taxDomain.PropertyUseMixed), "", userID)
	require.NoError(t, repo.Create(ctx, unitProfile))
	unitOpen, err := repo.GetOpen(ctx, tenantID, propertyID, &unitID)
	require.NoError(t, err)
	require.NotNil(t, unitOpen)
	assert.Equal(t, unitProfile.ID, unitOpen.ID)

	// RLS: another tenant sees nothing and cannot read by id.
	otherCtx := tenantCtx(otherTenant)
	otherList, err := repo.ListByProperty(otherCtx, otherTenant, propertyID)
	require.NoError(t, err)
	assert.Empty(t, otherList)
	_, err = repo.GetByID(otherCtx, otherTenant, first.ID)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxDomain.ErrCodeFiscalProfileNotFound, fe.Code)
}

func TestSqlcTaxableAssetRepository_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()

	repo := NewSqlcTaxableAssetRepository(pool)
	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	userID, propertyID := sharedDomain.NewID(), sharedDomain.NewID()
	unit1, unit2, otherProperty := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	ctx := tenantCtx(tenantID)

	// One asset covering two units of the same property.
	building, err := taxDomain.NewTaxableAsset(tenantID, taxDomain.TaxableAssetKindBuilding, "Building A", "DGI-B1", userID)
	require.NoError(t, err)
	require.NoError(t, repo.Create(ctx, building))
	for _, u := range []sharedDomain.ID{unit1, unit2} {
		u := u
		link, err := taxDomain.NewTaxableAssetProperty(tenantID, building.ID, propertyID, &u, userID)
		require.NoError(t, err)
		require.NoError(t, repo.AddProperty(ctx, link))
	}

	// A unit also belongs to a larger parcel asset.
	parcel, _ := taxDomain.NewTaxableAsset(tenantID, taxDomain.TaxableAssetKindParcel, "Parcel 1", "", userID)
	require.NoError(t, repo.Create(ctx, parcel))
	parcelLink, _ := taxDomain.NewTaxableAssetProperty(tenantID, parcel.ID, propertyID, &unit1, userID)
	require.NoError(t, repo.AddProperty(ctx, parcelLink))

	got, err := repo.GetByID(ctx, tenantID, building.ID)
	require.NoError(t, err)
	assert.Equal(t, "Building A", got.Label)
	assert.Equal(t, "DGI-B1", got.AuthorityReference)
	assert.Len(t, got.Properties, 2)

	// Linking the same unit twice is a conflict.
	again, _ := taxDomain.NewTaxableAssetProperty(tenantID, building.ID, propertyID, &unit1, userID)
	var fe *taxDomain.FiscalError
	require.ErrorAs(t, repo.AddProperty(ctx, again), &fe)
	assert.Equal(t, taxDomain.ErrCodeAssetLinkExists, fe.Code)

	// Filter by property returns both assets with their links; an unrelated property returns none.
	all, total, err := repo.List(ctx, tenantID, interfaces.TaxableAssetFilter{PropertyID: &propertyID}, 0, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	require.Len(t, all, 2)
	linkCount := 0
	for _, a := range all {
		linkCount += len(a.Properties)
	}
	assert.Equal(t, 3, linkCount)
	none, total, err := repo.List(ctx, tenantID, interfaces.TaxableAssetFilter{PropertyID: &otherProperty}, 0, 10)
	require.NoError(t, err)
	assert.Zero(t, total)
	assert.Empty(t, none)

	// Update, status filter.
	inactive := taxDomain.TaxableAssetStatusInactive
	require.NoError(t, parcel.Update(nil, nil, nil, &inactive, userID))
	require.NoError(t, repo.Update(ctx, parcel))
	active := taxDomain.TaxableAssetStatusActive
	activeOnly, total, err := repo.List(ctx, tenantID, interfaces.TaxableAssetFilter{Status: &active}, 0, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Equal(t, building.ID, activeOnly[0].ID)

	// Unlink one unit.
	require.NoError(t, repo.RemoveProperty(ctx, tenantID, building.ID, got.Properties[0].ID))
	require.ErrorAs(t, repo.RemoveProperty(ctx, tenantID, building.ID, got.Properties[0].ID), &fe)
	assert.Equal(t, taxDomain.ErrCodeAssetLinkNotFound, fe.Code)
	got, err = repo.GetByID(ctx, tenantID, building.ID)
	require.NoError(t, err)
	assert.Len(t, got.Properties, 1)

	// RLS: another tenant cannot see or change the asset, nor unlink its properties.
	otherCtx := tenantCtx(otherTenant)
	_, err = repo.GetByID(otherCtx, otherTenant, building.ID)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxDomain.ErrCodeAssetNotFound, fe.Code)
	require.ErrorAs(t, repo.Delete(otherCtx, otherTenant, building.ID), &fe)
	require.ErrorAs(t, repo.RemoveProperty(otherCtx, otherTenant, building.ID, got.Properties[0].ID), &fe)

	// Delete cascades to the links.
	require.NoError(t, repo.Delete(ctx, tenantID, building.ID))
	var left int
	require.NoError(t, pool.QueryRow(context.Background(),
		`SELECT count(*) FROM tax.taxable_asset_properties WHERE asset_id = $1::uuid`, building.ID.String()).Scan(&left))
	assert.Zero(t, left)
}

func TestPropertyTaxAccountRepository_TaxpayerProfile_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()

	tenantID, userID := sharedDomain.NewID(), sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO owner.owners (id, tenant_id, owner_type, company_name, email, created_by, owner_code)
		VALUES ($1::uuid, $2::uuid, 'company', 'SCI Konan', 'c@example.com', $3::uuid, 'OWN-C')`,
		ownerID.String(), tenantID.String(), userID.String())
	require.NoError(t, err)

	repo := NewSqlcPropertyTaxAccountRepository(pool, nil)
	ctx := tenantCtx(tenantID)

	acct, err := taxDomain.NewPropertyTaxAccount(tenantID, ownerID, userID, "CI", nil)
	require.NoError(t, err)
	// Defaults without any change.
	require.NoError(t, repo.Create(ctx, acct))
	got, err := repo.GetByID(ctx, tenantID, acct.ID)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.TaxpayerTypeUnknown, got.TaxpayerType)
	assert.Equal(t, taxDomain.ProfileOriginManual, got.Origin)
	assert.Nil(t, got.TaxRegime)

	// Reshape in place: same id, new taxpayer type and regime.
	large := taxDomain.TaxpayerType("large_enterprise")
	regime := "real_regime"
	sector := "industrial"
	sets, _, err := NewCountryTaxConfigL1Reader(pool).LoadRuleSets(context.Background())
	require.NoError(t, err)
	cats := taxDomain.CategoriesInForce(sets["CI"], time.Now())
	require.NoError(t, got.SetTaxpayerProfile(cats, "company", &large, &regime, &sector, userID))
	require.NoError(t, repo.Update(ctx, got))
	again, err := repo.GetByID(ctx, tenantID, acct.ID)
	require.NoError(t, err)
	assert.Equal(t, acct.ID, again.ID)
	assert.Equal(t, taxDomain.TaxpayerType("large_enterprise"), again.TaxpayerType)
	assert.Equal(t, "industrial", again.TaxpayerSubcategory)
	require.NotNil(t, again.TaxRegime)
	assert.Equal(t, "real_regime", *again.TaxRegime)

	// The database no longer lists a country's categories: another country's codes are stored as they
	// are (the service checks them against that country's pack). The origin stays a closed list.
	_, err = pool.Exec(context.Background(), `UPDATE tax.property_tax_accounts SET taxpayer_type = 'corporation', taxpayer_subcategory = 'bank' WHERE id = $1::uuid`, acct.ID.String())
	assert.NoError(t, err)
	_, err = pool.Exec(context.Background(), `UPDATE tax.property_tax_accounts SET origin = 'other' WHERE id = $1::uuid`, acct.ID.String())
	assert.Error(t, err)
}

// The Côte d'Ivoire pack ships its rule sets, all unverified, and the reader returns them even though
// the country's legacy tax config is still flagged _needs_review.
func TestCountryTaxConfigL1Reader_LoadRuleSets_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()

	sets, skipped, err := NewCountryTaxConfigL1Reader(pool).LoadRuleSets(context.Background())
	require.NoError(t, err)
	assert.Empty(t, skipped)

	ci := sets["CI"]
	require.Len(t, ci, 3, "rule sets for 2025, 2026 and 2027")
	for _, rs := range ci {
		assert.Equal(t, taxDomain.VerificationUnverified, rs.VerificationStatus, rs.ID)
		assert.False(t, rs.CanDriveAutomation(), rs.ID)
		require.NotNil(t, rs.FeeScale, rs.ID)
		assert.Equal(t, taxDomain.FeeMethodPerSlice, rs.FeeScale.Method)
		assert.Len(t, rs.SupplementaryTriggers, 5)
		assert.Len(t, rs.Calendar.DeclarationWindows, 5)
	}

	// The seeded scale reproduces the section 5.4 figures.
	var rs2027 *taxDomain.RuleSet
	for i := range ci {
		if ci[i].FiscalYear == 2027 {
			rs2027 = &ci[i]
		}
	}
	require.NotNil(t, rs2027)
	fee, err := rs2027.CalculateDeclarationFee(sharedDomain.Money{Amount: 7_200_000, Currency: "XOF"})
	require.NoError(t, err)
	assert.Equal(t, int64(30_600), fee.ExclVAT.Amount)

	// Legacy country tax config behaviour is unchanged: CI is still a placeholder there.
	legacy, err := NewCountryTaxConfigL1Reader(pool).LoadAll(context.Background())
	require.NoError(t, err)
	_, present := legacy["CI"]
	assert.False(t, present)
}
