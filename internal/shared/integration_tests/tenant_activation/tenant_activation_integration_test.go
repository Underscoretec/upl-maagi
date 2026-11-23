//go:build integration

// Package tenant_activation checks, on a freshly Goose-migrated database, that a
// new agency leaves onboarding once its owner has access
// (TenantService.ActivateIfOnboarding, called after the owner activates their
// account or is auto-approved at a wizard signup), and that a suspended agency
// is never re-activated that way.
package tenant_activation

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tenantServices "maagi/internal/modules/tenant/application/services"
	tenantDomain "maagi/internal/modules/tenant/domain"
	tenantRepos "maagi/internal/modules/tenant/infrastructure/repositories"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sharedLogger "maagi/internal/shared/infrastructure/logger"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	sit "maagi/internal/shared/integration_tests"
)

var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("tenant_activation integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}

func TestActivateIfOnboardingIntegration(t *testing.T) {
	ctx := context.Background()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(ctx, id.DSN)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	repo := tenantRepos.NewSqlcTenantRepository(pool)
	svc := tenantServices.NewTenantService(repo, tenantRepos.NewSqlcOnboardingRepository(pool), nil, nil,
		sharedLogger.NewTestDomainLogger(), database.NewPgxTxManager(pool), repo, outbox.NewOutboxStorePgx(pool))

	create := func(name, email string) domain.ID {
		resp, err := svc.CreateTenantExpress(ctx, tenantServices.ExpressTenantRequest{
			OrganizationName: name, AdminEmail: email, PlanType: "starter", Template: "real-estate",
		})
		require.NoError(t, err)
		tid, err := domain.ParseID(resp.TenantID)
		require.NoError(t, err)
		return tid
	}
	statusOf := func(tid domain.ID) tenantDomain.TenantStatus {
		tn, err := repo.FindByID(database.ContextWithTenant(ctx, tid.String()), tid)
		require.NoError(t, err)
		require.NotNil(t, tn)
		return tn.Status
	}

	// A new agency starts in onboarding and is activated once.
	tid := create("Agence Plateau", "owner@plateau.test")
	scoped := database.ContextWithTenant(ctx, tid.String())
	assert.Equal(t, tenantDomain.TenantStatusOnboarding, statusOf(tid))

	activated, err := svc.ActivateIfOnboarding(scoped, tid)
	require.NoError(t, err)
	assert.True(t, activated)
	assert.Equal(t, tenantDomain.TenantStatusActive, statusOf(tid))

	activated, err = svc.ActivateIfOnboarding(scoped, tid)
	require.NoError(t, err)
	assert.False(t, activated, "already active: nothing to do")

	// The activation is announced (tenant.activated), which clears the status cache.
	var announced int
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM messaging.event_outbox WHERE event_type = 'tenant.activated' AND aggregate_id = $1`, tid.String()).Scan(&announced))
	assert.Equal(t, 1, announced)

	// An agency created with a country gets it (it selects the country settings).
	resp, err := svc.CreateTenantExpress(ctx, tenantServices.ExpressTenantRequest{
		OrganizationName: "Agence Treichville", AdminEmail: "owner@treichville.test", PlanType: "starter",
		Template: "real-estate", Country: "ci",
	})
	require.NoError(t, err)
	cid, err := domain.ParseID(resp.TenantID)
	require.NoError(t, err)
	country, err := repo.GetCountry(database.ContextWithTenant(ctx, cid.String()), cid)
	require.NoError(t, err)
	assert.Equal(t, "CI", country)

	// The full create (POST /tenants) takes the country too: a body like KCRA's,
	// with a top-level "country", used to lose it when decoded.
	var createReq tenantServices.CreateTenantRequest
	require.NoError(t, json.Unmarshal([]byte(`{
		"name": "KCRA Homes Test", "domain": "kcra-test", "agency_type": "independent_agency",
		"subscription_plan": "enterprise", "admin_email": "king@kcra-test.test", "country": "CI",
		"company_info": {"legal_name": "KCRA Home LLC",
			"address": {"street": "200 Rue des jardin", "city": "Abidjan", "country": "Côte d'Ivoire"}}
	}`), &createReq))
	full, err := svc.CreateTenant(ctx, createReq)
	require.NoError(t, err)
	fid, err := domain.ParseID(full.ID)
	require.NoError(t, err)
	country, err = repo.GetCountry(database.ContextWithTenant(ctx, fid.String()), fid)
	require.NoError(t, err)
	assert.Equal(t, "CI", country)

	// A suspended agency is never re-activated by its owner's activation.
	sid := create("Agence Cocody", "owner@cocody.test")
	sctx := database.ContextWithTenant(ctx, sid.String())
	require.NoError(t, svc.SuspendTenant(sctx, sid, "unpaid"))
	activated, err = svc.ActivateIfOnboarding(sctx, sid)
	require.NoError(t, err)
	assert.False(t, activated)
	assert.Equal(t, tenantDomain.TenantStatusSuspended, statusOf(sid))
}
