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
)

func seedPropertyFor(t *testing.T, pool *pgxpool.Pool, tenantID, ownerID sharedDomain.ID) sharedDomain.ID {
	t.Helper()
	id := sharedDomain.NewID()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO property.properties (id, tenant_id, title, property_type, city, country, owner_id, created_by)
		VALUES ($1::uuid, $2::uuid, 'P', 'apartment', 'Abidjan', 'CI', $3::uuid, $4::uuid)`,
		id.String(), tenantID.String(), ownerID.String(), sharedDomain.NewID().String())
	require.NoError(t, err)
	return id
}

// The classification is pre-filled from the owner's legal identity and the agency can change it; it only
// feeds estimates, so the only guard is that a legal entity cannot be an individual.
func TestTaxpayerClassification_PrefillAndLegalIdentity_Integration(t *testing.T) {
	pool, closeFn := xFiscalPool(t)
	defer closeFn()
	tenantID, userID := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := xTenantCtx(tenantID)
	svc := services.NewPropertyTaxAccountService(repositories.NewSqlcPropertyTaxAccountRepository(pool, nil), database.NewPgxTxManager(pool), nil, nil)
	svc.SetOwnerTypeReader(repositories.NewSqlcDeclarationFeeReader(pool))

	// A natural person is pre-filled as an individual and can become an individual enterprise.
	person := seedOwner(t, pool, tenantID, "individual", "P-1")
	resp, err := svc.CreateAccount(ctx, services.CreatePropertyTaxAccountRequest{OwnerID: person, JurisdictionCode: "CI"}, userID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, resp.TaxpayerType)
	assert.Equal(t, taxDomain.TaxpayerType("individual"), *resp.TaxpayerType)
	ie := taxDomain.TaxpayerType("individual_enterprise")
	upd, err := svc.UpdateAccount(ctx, resp.ID, tenantID, userID, services.UpdatePropertyTaxAccountRequest{TaxpayerType: &ie})
	require.NoError(t, err)
	assert.Equal(t, ie, *upd.TaxpayerType)

	// Company, trust, partnership and joint tenancy are all pre-filled as legal entities.
	for i, ot := range []string{"company", "trust", "partnership", "joint_tenancy"} {
		owner := seedOwner(t, pool, tenantID, ot, "L-"+string(rune('A'+i)))
		r, err := svc.CreateAccount(ctx, services.CreatePropertyTaxAccountRequest{OwnerID: owner, JurisdictionCode: "CI"}, userID, tenantID)
		require.NoError(t, err, ot)
		require.NotNil(t, r.TaxpayerType, ot)
		assert.Equal(t, taxDomain.TaxpayerType("legal_entity"), *r.TaxpayerType, ot)
	}

	// A legal entity (a joint tenancy too) cannot be an individual or an individual enterprise.
	indiv := taxDomain.TaxpayerType("individual")
	var fe *taxDomain.FiscalError
	for _, ot := range []string{"company", "joint_tenancy"} {
		owner := seedOwner(t, pool, tenantID, ot, "G-"+ot)
		acct, err := svc.CreateAccount(ctx, services.CreatePropertyTaxAccountRequest{OwnerID: owner, JurisdictionCode: "CI"}, userID, tenantID)
		require.NoError(t, err)
		for _, bad := range []taxDomain.TaxpayerType{indiv, ie} {
			bad := bad
			_, err = svc.UpdateAccount(ctx, acct.ID, tenantID, userID, services.UpdatePropertyTaxAccountRequest{TaxpayerType: &bad})
			require.ErrorAs(t, err, &fe, ot+string(bad))
			assert.Equal(t, taxDomain.ErrCodeClassificationLegalIdentity, fe.Code)
		}
		other := seedOwner(t, pool, tenantID, ot, "G2-"+ot)
		_, err = svc.CreateAccount(ctx, services.CreatePropertyTaxAccountRequest{OwnerID: other, JurisdictionCode: "CI", TaxpayerType: &indiv}, userID, tenantID)
		require.ErrorAs(t, err, &fe)
		assert.Equal(t, taxDomain.ErrCodeClassificationLegalIdentity, fe.Code)

		// It can become a large enterprise, with or without a sector.
		large := taxDomain.TaxpayerType("large_enterprise")
		upd, err := svc.UpdateAccount(ctx, acct.ID, tenantID, userID, services.UpdatePropertyTaxAccountRequest{TaxpayerType: &large})
		require.NoError(t, err)
		assert.Equal(t, large, *upd.TaxpayerType)
		assert.Nil(t, upd.TaxpayerSubcategory, "the sector is optional")

		// A sector the pack does not list is refused; one it lists is kept.
		mining, servicesSector := "mining", "services"
		_, err = svc.UpdateAccount(ctx, acct.ID, tenantID, userID, services.UpdatePropertyTaxAccountRequest{TaxpayerSubcategory: &mining})
		require.ErrorAs(t, err, &fe)
		assert.Equal(t, taxDomain.ErrCodeInvalidTaxpayerSubcategory, fe.Code)
		upd, err = svc.UpdateAccount(ctx, acct.ID, tenantID, userID, services.UpdatePropertyTaxAccountRequest{TaxpayerSubcategory: &servicesSector})
		require.NoError(t, err)
		assert.Equal(t, "services", *upd.TaxpayerSubcategory)
	}

	// A category the country's pack does not have is refused, and a country with no categories in its pack
	// accepts none (nothing is assumed from Côte d'Ivoire).
	martian := taxDomain.TaxpayerType("martian")
	person2 := seedOwner(t, pool, tenantID, "individual", "P-2")
	_, err = svc.CreateAccount(ctx, services.CreatePropertyTaxAccountRequest{OwnerID: person2, JurisdictionCode: "CI", TaxpayerType: &martian}, userID, tenantID)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxDomain.ErrCodeInvalidTaxpayerType, fe.Code)
	_, err = svc.CreateAccount(ctx, services.CreatePropertyTaxAccountRequest{OwnerID: person2, JurisdictionCode: "SN", TaxpayerType: &indiv}, userID, tenantID)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxDomain.ErrCodeInvalidTaxpayerType, fe.Code)
	// Without categories nothing is pre-filled either.
	sn, err := svc.CreateAccount(ctx, services.CreatePropertyTaxAccountRequest{OwnerID: person2, JurisdictionCode: "SN"}, userID, tenantID)
	require.NoError(t, err)
	assert.Nil(t, sn.TaxpayerType)
}

// The property's fiscal classification (asset holding) is versioned with the profile, defaults from the
// owner's classification and is persisted.
func TestFiscalProfile_AssetHolding_Integration(t *testing.T) {
	pool, closeFn := xFiscalPool(t)
	defer closeFn()
	tenantID, userID := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := xTenantCtx(tenantID)

	accounts := repositories.NewSqlcPropertyTaxAccountRepository(pool, nil)
	acctSvc := services.NewPropertyTaxAccountService(accounts, database.NewPgxTxManager(pool), nil, nil)
	acctSvc.SetOwnerTypeReader(repositories.NewSqlcDeclarationFeeReader(pool))
	fiscal := services.NewFiscalService(repositories.NewSqlcPropertyFiscalProfileRepository(pool), repositories.NewSqlcTaxableAssetRepository(pool), database.NewPgxTxManager(pool), nil).
		WithFeePolicy(nil, repositories.NewSqlcDeclarationFeeReader(pool), accounts)

	newReq := func(property sharedDomain.ID) services.CreateFiscalProfileRequest {
		return services.CreateFiscalProfileRequest{
			PropertyID: property, EffectiveFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			DevelopmentStatus: taxDomain.DevelopmentStatusBuilt, Use: taxDomain.PropertyUseResidential,
		}
	}
	var fe *taxDomain.FiscalError

	// A company (derived classification: legal entity): the default is an enterprise asset.
	company := seedOwner(t, pool, tenantID, "company", "H-C")
	_, err := acctSvc.CreateAccount(ctx, services.CreatePropertyTaxAccountRequest{OwnerID: company, JurisdictionCode: "CI"}, userID, tenantID)
	require.NoError(t, err)
	p1 := seedPropertyFor(t, pool, tenantID, company)
	v, err := fiscal.CreateFiscalProfileVersion(ctx, tenantID, userID, "CI", newReq(p1))
	require.NoError(t, err)
	require.NotNil(t, v.AssetHolding)
	assert.Equal(t, taxDomain.AssetHoldingEnterprise, *v.AssetHolding)
	p1b := seedPropertyFor(t, pool, tenantID, company)
	req := newReq(p1b)
	req.AssetHolding = taxDomain.AssetHoldingPersonal
	vp, err := fiscal.CreateFiscalProfileVersion(ctx, tenantID, userID, "CI", req)
	require.NoError(t, err, "a company with a personal asset saves: only an estimate reports it")
	assert.Equal(t, taxDomain.AssetHoldingPersonal, *vp.AssetHolding)

	// A natural person (derived classification: individual): personal by default.
	person := seedOwner(t, pool, tenantID, "individual", "H-P")
	_, err = acctSvc.CreateAccount(ctx, services.CreatePropertyTaxAccountRequest{OwnerID: person, JurisdictionCode: "CI"}, userID, tenantID)
	require.NoError(t, err)
	p2 := seedPropertyFor(t, pool, tenantID, person)
	v, err = fiscal.CreateFiscalProfileVersion(ctx, tenantID, userID, "CI", newReq(p2))
	require.NoError(t, err)
	assert.Equal(t, taxDomain.AssetHoldingPersonal, *v.AssetHolding)

	// An entrepreneur (individual enterprise): no default, each property chooses, and a later version
	// can change it with a reason.
	entrepreneur := seedOwner(t, pool, tenantID, "individual", "H-E")
	ie := taxDomain.TaxpayerType("individual_enterprise")
	_, err = acctSvc.CreateAccount(ctx, services.CreatePropertyTaxAccountRequest{OwnerID: entrepreneur, JurisdictionCode: "CI", TaxpayerType: &ie}, userID, tenantID)
	require.NoError(t, err)
	p3 := seedPropertyFor(t, pool, tenantID, entrepreneur)
	p3none := seedPropertyFor(t, pool, tenantID, entrepreneur)
	vNone, err := fiscal.CreateFiscalProfileVersion(ctx, tenantID, userID, "CI", newReq(p3none))
	require.NoError(t, err, "no holding yet: saved, and the estimate will ask for it")
	assert.Nil(t, vNone.AssetHolding)
	r3 := newReq(p3)
	r3.AssetHolding = taxDomain.AssetHoldingPersonal
	v, err = fiscal.CreateFiscalProfileVersion(ctx, tenantID, userID, "CI", r3)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.AssetHoldingPersonal, *v.AssetHolding)

	r3.EffectiveFrom = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	r3.AssetHolding = taxDomain.AssetHoldingEnterprise
	_, err = fiscal.CreateFiscalProfileVersion(ctx, tenantID, userID, "CI", r3)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxDomain.ErrCodeChangeReasonRequired, fe.Code)
	r3.ChangeReason = "Moved into the business"
	v, err = fiscal.CreateFiscalProfileVersion(ctx, tenantID, userID, "CI", r3)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.AssetHoldingEnterprise, *v.AssetHolding)
	list, err := fiscal.ListFiscalProfiles(ctx, tenantID, p3)
	require.NoError(t, err)
	require.Len(t, list, 2)
	require.NotNil(t, list[1].AssetHolding)
	assert.Equal(t, taxDomain.AssetHoldingPersonal, *list[1].AssetHolding, "the closed version keeps its holding")

	// Joint tenancy is a legal entity like a company: an enterprise asset by default.
	joint := seedOwner(t, pool, tenantID, "joint_tenancy", "H-J")
	_, err = acctSvc.CreateAccount(ctx, services.CreatePropertyTaxAccountRequest{OwnerID: joint, JurisdictionCode: "CI"}, userID, tenantID)
	require.NoError(t, err)
	p4 := seedPropertyFor(t, pool, tenantID, joint)
	v, err = fiscal.CreateFiscalProfileVersion(ctx, tenantID, userID, "CI", newReq(p4))
	require.NoError(t, err)
	assert.Equal(t, taxDomain.AssetHoldingEnterprise, *v.AssetHolding)

	// An owner whose classification is unknown (no profile at all) leaves the holding unset, and saves.
	stranger := seedOwner(t, pool, tenantID, "individual", "H-S")
	p5 := seedPropertyFor(t, pool, tenantID, stranger)
	v, err = fiscal.CreateFiscalProfileVersion(ctx, tenantID, userID, "CI", newReq(p5))
	require.NoError(t, err)
	assert.Nil(t, v.AssetHolding)
}
