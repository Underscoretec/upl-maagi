//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Property tax redesign P0.3: the funding plan repository against real Postgres with FORCE RLS: round trip,
// the one-in-negotiation and one-active constraints, the optimistic status guard, the tax mandate read and
// isolation between tenants.

func planTerms(from time.Time) taxDomain.PlanTerms {
	amt := int64(75_000)
	cap := int64(900_000)
	to := from.AddDate(1, 0, 0)
	return taxDomain.PlanTerms{
		Frequency: taxDomain.PlanFrequencyMonthly, AmountMethod: taxDomain.PlanMethodFixed, FixedAmount: &amt,
		CoversAllProperties: false, PropertyIDs: []sharedDomain.ID{sharedDomain.NewID(), sharedDomain.NewID()},
		EffectiveFrom: from, EffectiveTo: &to, CapPerFiscalYear: &cap,
		ShortfallRule: taxDomain.PlanShortfallCarryForward, TerminationHandling: taxDomain.PlanTerminationApplyToObligations,
		Notes: "first plan",
	}
}

func TestSqlcFundingPlanRepository_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()
	repo := NewSqlcFundingPlanRepository(pool)

	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	ownerID, mandateID, userID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	ctx := tenantCtx(tenantID)

	plan, err := taxDomain.NewFundingPlan(tenantID, ownerID, mandateID, "XOF", userID)
	require.NoError(t, err)
	require.NoError(t, repo.CreatePlan(ctx, plan))

	// One plan per owner and mandate.
	dup, _ := taxDomain.NewFundingPlan(tenantID, ownerID, mandateID, "XOF", userID)
	assert.Error(t, repo.CreatePlan(ctx, dup))

	found, err := repo.FindPlan(ctx, tenantID, ownerID, mandateID)
	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, plan.ID, found.ID)
	none, err := repo.FindPlan(ctx, tenantID, ownerID, sharedDomain.NewID())
	require.NoError(t, err)
	assert.Nil(t, none)

	from := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	n, err := repo.NextVersionNumber(ctx, tenantID, plan.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	v1, err := taxDomain.NewFundingPlanDraft(plan, n, planTerms(from), userID)
	require.NoError(t, err)
	require.NoError(t, repo.CreateVersion(ctx, v1))

	// Round trip of every term.
	got, err := repo.GetVersion(ctx, tenantID, v1.ID)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.PlanStatusDraft, got.Status)
	assert.Equal(t, int64(75_000), *got.FixedAmount)
	assert.Equal(t, int64(900_000), *got.CapPerFiscalYear)
	assert.Nil(t, got.CapPerPeriod)
	assert.Nil(t, got.PercentBps)
	assert.False(t, got.CoversAllProperties)
	assert.ElementsMatch(t, v1.PropertyIDs, got.PropertyIDs)
	assert.Equal(t, "2027-01-01", got.EffectiveFrom.Format("2006-01-02"))
	require.NotNil(t, got.EffectiveTo)
	assert.Equal(t, taxDomain.PlanTerminationApplyToObligations, got.TerminationHandling)

	// A second version while one is in negotiation is refused.
	v2, _ := taxDomain.NewFundingPlanDraft(plan, 2, planTerms(from), userID)
	err = repo.CreateVersion(ctx, v2)
	var fe *taxDomain.FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxDomain.ErrCodePlanInNegotiation, fe.Code)

	// Propose, then the optimistic guard: writing with a stale expected status conflicts.
	require.NoError(t, v1.Propose(userID, from))
	require.NoError(t, repo.UpdateVersion(ctx, v1, taxDomain.PlanStatusDraft))
	err = repo.UpdateVersion(ctx, v1, taxDomain.PlanStatusDraft)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxDomain.ErrCodePlanConflict, fe.Code)

	// Approve with the sign-off record: portal user, time, IP.
	approver := sharedDomain.NewID()
	activated, err := v1.Approve(approver, "203.0.113.9", from.Add(time.Hour))
	require.NoError(t, err)
	require.True(t, activated)
	require.NoError(t, repo.UpdateVersion(ctx, v1, taxDomain.PlanStatusProposed))

	got, err = repo.GetVersion(ctx, tenantID, v1.ID)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.PlanStatusActive, got.Status)
	require.NotNil(t, got.DecidedBy)
	assert.Equal(t, approver, *got.DecidedBy)
	assert.Equal(t, "203.0.113.9", got.DecidedIP)
	require.NotNil(t, got.DecidedAt)
	require.NotNil(t, got.ActivatedAt)

	active, err := repo.GetActiveVersion(ctx, tenantID, plan.ID)
	require.NoError(t, err)
	require.NotNil(t, active)
	assert.Equal(t, v1.ID, active.ID)

	// Only one active version per plan.
	v2b, _ := taxDomain.NewFundingPlanDraft(plan, 2, planTerms(from.AddDate(0, 6, 0)), userID)
	require.NoError(t, repo.CreateVersion(ctx, v2b))
	require.NoError(t, v2b.Propose(userID, from))
	require.NoError(t, repo.UpdateVersion(ctx, v2b, taxDomain.PlanStatusDraft))
	_, err = v2b.Approve(approver, "", from.AddDate(0, 6, 1))
	require.NoError(t, err)
	assert.Error(t, repo.UpdateVersion(ctx, v2b, taxDomain.PlanStatusProposed), "a second active version violates the one-active index")

	list, err := repo.ListVersions(ctx, tenantID, plan.ID)
	require.NoError(t, err)
	require.Len(t, list, 2)
	assert.Equal(t, 2, list[0].VersionNumber, "newest first")

	byPlan, err := repo.ListVersionsByPlans(ctx, tenantID, []sharedDomain.ID{plan.ID})
	require.NoError(t, err)
	assert.Len(t, byPlan[plan.ID], 2)

	plans, total, err := repo.ListPlans(ctx, tenantID, interfaces.FundingPlanFilter{OwnerID: &ownerID}, 0, 10)
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	require.Len(t, plans, 1)
	otherOwner := sharedDomain.NewID()
	_, total, err = repo.ListPlans(ctx, tenantID, interfaces.FundingPlanFilter{OwnerID: &otherOwner}, 0, 10)
	require.NoError(t, err)
	assert.EqualValues(t, 0, total)

	// RLS: another tenant sees nothing, whatever it asks for, and cannot lock or change the plan.
	otherCtx := tenantCtx(otherTenant)
	_, err = repo.GetPlan(otherCtx, otherTenant, plan.ID)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxDomain.ErrCodePlanNotFound, fe.Code)
	_, err = repo.GetVersion(otherCtx, otherTenant, v1.ID)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxDomain.ErrCodePlanVersionNotFound, fe.Code)
	_, total, err = repo.ListPlans(otherCtx, otherTenant, interfaces.FundingPlanFilter{}, 0, 10)
	require.NoError(t, err)
	assert.EqualValues(t, 0, total)
	vs, err := repo.ListVersionsByPlans(otherCtx, otherTenant, []sharedDomain.ID{plan.ID})
	require.NoError(t, err)
	assert.Empty(t, vs[plan.ID])
	assert.Error(t, repo.LockPlan(otherCtx, otherTenant, plan.ID))
}

func TestSqlcFundingPlanRepository_ApprovedDueAndMandate_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()
	repo := NewSqlcFundingPlanRepository(pool)
	tenantID, userID := sharedDomain.NewID(), sharedDomain.NewID()
	ownerID, mandateID, rentalID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	ctx := tenantCtx(tenantID)

	// A tax engagement and an owner account (superuser inserts bypass the owner and property FKs).
	conn, err := pool.Acquire(context.Background())
	require.NoError(t, err)
	defer conn.Release()
	_, err = conn.Exec(context.Background(), `SET session_replication_role = replica`)
	require.NoError(t, err)
	for _, e := range []struct {
		id  sharedDomain.ID
		typ string
	}{{mandateID, "tax"}, {rentalID, "rental"}} {
		_, err = conn.Exec(context.Background(), `
			INSERT INTO engagement.engagements (id, tenant_id, property_id, owner_id, engagement_type, status, created_by, updated_by)
			VALUES ($1::uuid, $2::uuid, gen_random_uuid(), $3::uuid, $4, 'active', $5::uuid, $5::uuid)`,
			e.id.String(), tenantID.String(), ownerID.String(), e.typ, userID.String())
		require.NoError(t, err)
	}
	_, err = conn.Exec(context.Background(), `
		INSERT INTO financial.owner_accounts (id, tenant_id, created_by, updated_by, owner_id, currency)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, $2::uuid, $3::uuid, 'XOF')`,
		tenantID.String(), userID.String(), ownerID.String())
	require.NoError(t, err)

	m, err := repo.GetTaxMandate(ctx, tenantID, mandateID)
	require.NoError(t, err)
	require.NotNil(t, m)
	assert.Equal(t, ownerID, m.OwnerID)
	assert.Equal(t, "XOF", m.OwnerCurrency)
	notTax, err := repo.GetTaxMandate(ctx, tenantID, rentalID)
	require.NoError(t, err)
	assert.Nil(t, notTax, "only tax engagements are mandates")
	otherTenantMandate, err := repo.GetTaxMandate(tenantCtx(sharedDomain.NewID()), sharedDomain.NewID(), mandateID)
	require.NoError(t, err)
	assert.Nil(t, otherTenantMandate)

	plan, _ := taxDomain.NewFundingPlan(tenantID, ownerID, mandateID, "XOF", userID)
	require.NoError(t, repo.CreatePlan(ctx, plan))
	future := time.Date(2027, 9, 1, 0, 0, 0, 0, time.UTC)
	v, _ := taxDomain.NewFundingPlanDraft(plan, 1, planTerms(future), userID)
	require.NoError(t, repo.CreateVersion(ctx, v))
	require.NoError(t, v.Propose(userID, future.AddDate(0, -3, 0)))
	require.NoError(t, repo.UpdateVersion(ctx, v, taxDomain.PlanStatusDraft))
	activated, err := v.Approve(sharedDomain.NewID(), "", future.AddDate(0, -2, 0))
	require.NoError(t, err)
	require.False(t, activated)
	require.NoError(t, repo.UpdateVersion(ctx, v, taxDomain.PlanStatusProposed))

	due, err := repo.ListApprovedDue(ctx, tenantID, future.AddDate(0, 0, -1))
	require.NoError(t, err)
	assert.Empty(t, due)
	due, err = repo.ListApprovedDue(ctx, tenantID, future)
	require.NoError(t, err)
	require.Len(t, due, 1)
	assert.Equal(t, v.ID, due[0].ID)

	// The tenant guard of the plan itself.
	assert.NoError(t, repo.LockPlan(ctx, tenantID, plan.ID))
}
