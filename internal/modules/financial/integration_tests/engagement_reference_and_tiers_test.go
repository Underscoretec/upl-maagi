//go:build integration

package integration_tests

// Engagement references and tiered commissions against real Postgres:
//   - each new engagement gets the agency's next reference (ENG-0001, ENG-0002…)
//     reserved on the insert's transaction, one sequence per agency;
//   - a tiered engagement commission (bands + mode) round-trips on the engagement;
//   - a progressive tiered commission rule round-trips through the rule
//     repository (tier_mode) and computes on the lease's monthly rent.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	engagementDomain "maagi/internal/modules/engagement/domain"
	engagementRepos "maagi/internal/modules/engagement/infrastructure/repositories"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	propertyRepos "maagi/internal/modules/property/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

func TestEngagement_ReferenceAndTiers(t *testing.T) {
	ctx := context.Background()
	db := openTransactionTestDB(t)
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	require.NoError(t, dbExec(db,
		`INSERT INTO owner.owners (id, tenant_id, owner_type, company_name, email, created_by) VALUES (?, ?, 'company', 'SCI Test', 'sci@test.ci', ?)`,
		ownerID.String(), tenantID.String(), actorID.String()).Error)
	t.Cleanup(func() { dbExec(db, `DELETE FROM owner.owners WHERE id = ?`, ownerID.String()) })
	property := seedProperty(t, db, propertyRepos.NewPropertyRepository(sharedPilotPool), tenantID, ownerID, actorID)

	repo := engagementRepos.NewEngagementRepository(sharedPilotPool)
	newEngagement := func(engType engagementDomain.EngagementType) *engagementDomain.Engagement {
		e, err := engagementDomain.NewEngagement(property.ID, ownerID, engType, tenantID, actorID)
		require.NoError(t, err)
		t.Cleanup(func() { dbExec(db, `DELETE FROM engagement.engagements WHERE id = ?`, e.ID.String()) })
		return e
	}

	upTo := 500_000.0
	rental := newEngagement(engagementDomain.EngagementTypeRental)
	rental.CommissionType = engagementDomain.CommissionTypeTiered
	rental.CommissionTiers = []engagementDomain.CommissionBand{{UpTo: &upTo, Rate: 8}, {Rate: 5}}
	rental.CommissionTierMode = engagementDomain.CommissionTierProgressive
	require.NoError(t, repo.Create(ctx, rental))
	tax := newEngagement(engagementDomain.EngagementTypeTax)
	require.NoError(t, repo.Create(ctx, tax))

	assert.Equal(t, "ENG-0001", rental.Reference, "first engagement of the agency")
	assert.Equal(t, "ENG-0002", tax.Reference, "the sequence continues across services")

	got, err := repo.FindByID(ctx, rental.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, "ENG-0001", got.Reference)
	assert.Equal(t, engagementDomain.CommissionTypeTiered, got.CommissionType)
	assert.Equal(t, rental.CommissionTiers, got.CommissionTiers)
	assert.Equal(t, engagementDomain.CommissionTierProgressive, got.CommissionTierMode)

	// Another agency starts its own sequence.
	otherTenant := sharedDomain.NewID()
	ensureTenantOrg(t, otherTenant)
	otherOwner := sharedDomain.NewID()
	require.NoError(t, dbExec(db,
		`INSERT INTO owner.owners (id, tenant_id, owner_type, company_name, email, created_by) VALUES (?, ?, 'company', 'SCI Autre', 'autre@test.ci', ?)`,
		otherOwner.String(), otherTenant.String(), actorID.String()).Error)
	t.Cleanup(func() { dbExec(db, `DELETE FROM owner.owners WHERE id = ?`, otherOwner.String()) })
	otherProperty := seedProperty(t, db, propertyRepos.NewPropertyRepository(sharedPilotPool), otherTenant, otherOwner, actorID)
	other, err := engagementDomain.NewEngagement(otherProperty.ID, otherOwner, engagementDomain.EngagementTypeRental, otherTenant, actorID)
	require.NoError(t, err)
	t.Cleanup(func() { dbExec(db, `DELETE FROM engagement.engagements WHERE id = ?`, other.ID.String()) })
	require.NoError(t, repo.Create(ctx, other))
	assert.Equal(t, "ENG-0001", other.Reference)
}

func TestCommissionRule_ProgressiveTiersRoundTrip(t *testing.T) {
	ctx := context.Background()
	repo := financialRepos.NewCommissionRuleRepository(sharedPilotPool)
	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	engagementID := sharedDomain.NewID()

	rule := &financialDomain.CommissionRule{
		TenantID: tenantID, Scope: financialDomain.CommissionScopeEngagement, ScopeID: &engagementID,
		Kind: financialDomain.CommissionKindManagement, CalcType: financialDomain.CommissionCalcTiered,
		Tiers:    []financialDomain.CommissionTier{{UpTo: 500_000, RateBP: 800}, {UpTo: 0, RateBP: 500}},
		TierMode: financialDomain.CommissionTierProgressive,
		Basis:    financialDomain.CommissionBasisMonthlyRent, Trigger: "per_period",
	}
	require.NoError(t, rule.Validate())
	require.NoError(t, repo.Create(ctx, rule))
	t.Cleanup(func() { _ = repo.Delete(ctx, rule.ID, tenantID) })

	got, err := repo.GetByID(ctx, rule.ID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, financialDomain.CommissionTierProgressive, got.TierMode)
	assert.Equal(t, rule.Tiers, got.Tiers)
	// 750 000 monthly rent, paid in full: 500 000 × 8% + 250 000 × 5%.
	assert.Equal(t, int64(52_500), got.Compute(750_000, 750_000))

	// A rule written without a mode reads back as flat_by_band.
	flat := *rule
	flat.ID, flat.TierMode = sharedDomain.ID{}, ""
	require.NoError(t, repo.Create(ctx, &flat))
	t.Cleanup(func() { _ = repo.Delete(ctx, flat.ID, tenantID) })
	gotFlat, err := repo.GetByID(ctx, flat.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.CommissionTierFlatByBand, gotFlat.TierMode)
	assert.Equal(t, int64(37_500), gotFlat.Compute(750_000, 750_000))
}
