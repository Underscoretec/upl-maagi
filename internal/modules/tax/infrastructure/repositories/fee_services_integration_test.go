//go:build integration

package repositories_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/services"
	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// Service-level integration tests for the fiscal features. They live in the external test package
// because the tax services import the repositories package.

func xFiscalPool(t *testing.T) (*pgxpool.Pool, func()) {
	t.Helper()
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err)
	// The services read the country rules from the in-memory registry, as the API loads it at startup.
	sets, _, err := repositories.NewCountryTaxConfigL1Reader(pool).LoadRuleSets(context.Background())
	require.NoError(t, err)
	taxDomain.SetCountryRuleSets(sets)
	return pool, func() { pool.Close(); tb.Close() }
}

func xTenantCtx(tenantID sharedDomain.ID) context.Context {
	return database.ContextWithUserRole(database.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")
}

func seedOwner(t *testing.T, pool *pgxpool.Pool, tenantID sharedDomain.ID, ownerType, code string) sharedDomain.ID {
	t.Helper()
	id := sharedDomain.NewID()
	var err error
	if ownerType == "individual" {
		_, err = pool.Exec(context.Background(), `
			INSERT INTO owner.owners (id, tenant_id, owner_type, first_name, last_name, email, created_by, owner_code)
			VALUES ($1::uuid, $2::uuid, 'individual', 'Awa', 'Kone', $3, $4::uuid, $5)`,
			id.String(), tenantID.String(), code+"@example.com", sharedDomain.NewID().String(), code)
	} else {
		_, err = pool.Exec(context.Background(), `
			INSERT INTO owner.owners (id, tenant_id, owner_type, company_name, email, created_by, owner_code)
			VALUES ($1::uuid, $2::uuid, $3, 'SCI Konan', $4, $5::uuid, $6)`,
			id.String(), tenantID.String(), ownerType, code+"@example.com", sharedDomain.NewID().String(), code)
	}
	require.NoError(t, err)
	return id
}

// The taxpayer type of a new profile comes from the owner's type; one that does not map stays unknown.
func TestPropertyTaxAccountService_TaxpayerTypeFromOwner_Integration(t *testing.T) {
	pool, closeFn := xFiscalPool(t)
	defer closeFn()
	tenantID, userID := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := xTenantCtx(tenantID)

	svc := services.NewPropertyTaxAccountService(repositories.NewSqlcPropertyTaxAccountRepository(pool, nil), database.NewPgxTxManager(pool), nil, nil)
	svc.SetOwnerTypeReader(repositories.NewSqlcDeclarationFeeReader(pool))

	type want struct {
		ownerType string
		expected  *taxDomain.TaxpayerType
	}
	legal, indiv := taxDomain.TaxpayerType("legal_entity"), taxDomain.TaxpayerType("individual")
	for i, w := range []want{
		{"individual", &indiv}, {"company", &legal}, {"trust", &legal}, {"partnership", &legal}, {"joint_tenancy", &legal},
	} {
		owner := seedOwner(t, pool, tenantID, w.ownerType, "OWN-"+string(rune('A'+i)))
		resp, err := svc.CreateAccount(ctx, services.CreatePropertyTaxAccountRequest{OwnerID: owner, JurisdictionCode: "CI"}, userID, tenantID)
		require.NoError(t, err, w.ownerType)
		if w.expected == nil {
			assert.Nil(t, resp.TaxpayerType, w.ownerType)
		} else {
			require.NotNil(t, resp.TaxpayerType, w.ownerType)
			assert.Equal(t, *w.expected, *resp.TaxpayerType, w.ownerType)
		}
		assert.Equal(t, taxDomain.ProfileOriginManual, resp.Origin)
	}

	// An explicit type in the request wins over the owner's type; an import-created account is flagged.
	owner := seedOwner(t, pool, tenantID, "company", "OWN-X")
	large := taxDomain.TaxpayerType("large_enterprise")
	sector := "services"
	resp, err := svc.CreateAccount(ctx, services.CreatePropertyTaxAccountRequest{OwnerID: owner, JurisdictionCode: "CI", TaxpayerType: &large, TaxpayerSubcategory: &sector}, userID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, large, *resp.TaxpayerType)
	require.NotNil(t, resp.TaxpayerSubcategory)
	assert.Equal(t, "services", *resp.TaxpayerSubcategory)

	// A DGE taxpayer saves without a sector (it is optional: the general company deadline applies).
	other := seedOwner(t, pool, tenantID, "company", "OWN-Y")
	noSector, err := svc.CreateAccount(ctx, services.CreatePropertyTaxAccountRequest{OwnerID: other, JurisdictionCode: "CI", TaxpayerType: &large}, userID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, large, *noSector.TaxpayerType)
	assert.Nil(t, noSector.TaxpayerSubcategory)

	// An import names no country: without the agency's country the account is refused (no country is
	// assumed); with it, the account is in the agency's country.
	imported := seedOwner(t, pool, tenantID, "individual", "OWN-I")
	_, _, err = svc.GetOrCreateByOwnerCode(ctx, services.LookupOrCreateRequest{OwnerCode: "OWN-I", OwnerID: &imported}, userID, tenantID)
	var fe *taxDomain.FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxDomain.ErrCodeCountryUnknown, fe.Code)
	svc.SetTenantCountry(func(context.Context, sharedDomain.ID) string { return "ci" })
	impResp, created, err := svc.GetOrCreateByOwnerCode(ctx, services.LookupOrCreateRequest{OwnerCode: "OWN-I", OwnerID: &imported}, userID, tenantID)
	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, "CI", impResp.JurisdictionCode)
	assert.Equal(t, taxDomain.ProfileOriginImport, impResp.Origin)
	require.NotNil(t, impResp.TaxpayerType)
	assert.Equal(t, indiv, *impResp.TaxpayerType)

	// The owner's fee override is set and cleared through the update.
	policy, pct := "discount", 30
	upd, err := svc.UpdateAccount(ctx, impResp.ID, tenantID, userID, services.UpdatePropertyTaxAccountRequest{DeclarationFeePolicy: &policy, DeclarationFeeDiscountPercent: &pct})
	require.NoError(t, err)
	require.NotNil(t, upd.DeclarationFeePolicy)
	assert.Equal(t, taxDomain.FeePolicyDiscount, *upd.DeclarationFeePolicy)
	require.NotNil(t, upd.DeclarationFeeDiscountPercent)
	assert.Equal(t, 30, *upd.DeclarationFeeDiscountPercent)
	inherit := "inherit"
	upd, err = svc.UpdateAccount(ctx, impResp.ID, tenantID, userID, services.UpdatePropertyTaxAccountRequest{DeclarationFeePolicy: &inherit})
	require.NoError(t, err)
	assert.Nil(t, upd.DeclarationFeePolicy)
	assert.Nil(t, upd.DeclarationFeeDiscountPercent)
	bad := 150
	_, err = svc.UpdateAccount(ctx, impResp.ID, tenantID, userID, services.UpdatePropertyTaxAccountRequest{DeclarationFeePolicy: &policy, DeclarationFeeDiscountPercent: &bad})
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxDomain.ErrCodeInvalidDiscountPercent, fe.Code)
}

func TestFiscalProfile_ChangeReasonStored_Integration(t *testing.T) {
	pool, closeFn := xFiscalPool(t)
	defer closeFn()
	tenantID, propertyID, userID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	ctx := xTenantCtx(tenantID)
	svc := services.NewFiscalService(repositories.NewSqlcPropertyFiscalProfileRepository(pool), repositories.NewSqlcTaxableAssetRepository(pool), database.NewPgxTxManager(pool), nil)

	req := services.CreateFiscalProfileRequest{
		PropertyID: propertyID, EffectiveFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		DevelopmentStatus: taxDomain.DevelopmentStatusBuilt, Use: taxDomain.PropertyUseResidential,
	}
	_, err := svc.CreateFiscalProfileVersion(ctx, tenantID, userID, "CI", req)
	require.NoError(t, err, "no reason needed for the first version")

	req.EffectiveFrom = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	req.Use = taxDomain.PropertyUseCommercial
	_, err = svc.CreateFiscalProfileVersion(ctx, tenantID, userID, "CI", req)
	var fe *taxDomain.FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxDomain.ErrCodeChangeReasonRequired, fe.Code)

	req.ChangeReason = "Converted to a shop"
	v2, err := svc.CreateFiscalProfileVersion(ctx, tenantID, userID, "CI", req)
	require.NoError(t, err)
	got, err := svc.GetFiscalProfile(ctx, tenantID, v2.ID)
	require.NoError(t, err)
	assert.Equal(t, "Converted to a shop", got.ChangeReason)
	assert.Equal(t, userID, got.CreatedBy)
	assert.False(t, got.CreatedAt.IsZero())

	list, err := svc.ListFiscalProfiles(ctx, tenantID, propertyID)
	require.NoError(t, err)
	require.Len(t, list, 2)
	assert.Equal(t, "", list[1].ChangeReason)
}
