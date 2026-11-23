//go:build integration

// Package integration_tests provides testcontainer-based integration tests for
// the financial module endpoints.
//
// # Pattern
//
// This test mirrors the approach used by
// internal/infrastructure/database/migrations/list_role_permissions_function_test.go:
//   - Spin up postgres:17-alpine via testcontainers-go.
//   - Run the full embedded Goose migration stack.
//   - Seed tenants directly via SQL (region-only, L1 country-pack, L2
//     tenant-override scenarios — Payment Method Catalog Phase 2 Stage B).
//   - Call ListPaymentMethods through the handler, injecting tenant context.
//   - Assert catalog filtering/resolution is correct and the response
//     envelope matches spec.
package integration_tests

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	financialHandlers "maagi/internal/modules/financial/presentation/handlers"
	tenantResolvers "maagi/internal/modules/tenant/application/resolvers"
	tenantInfra "maagi/internal/modules/tenant/infrastructure/repositories"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sharedRepos "maagi/internal/shared/infrastructure/repositories"
)

// TestPaymentMethodsEndpoint_Integration exercises GET /api/v1/payments/methods
// with two real tenants against a fully migrated database.
func TestPaymentMethodsEndpoint_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}

	// Use the package-shared, fully-migrated testcontainer (see main_test.go) —
	// never the local dev DB, and no per-test container/migration cost.
	require.NotNil(t, sharedTestDB, "sharedTestDB must be provisioned by TestMain")
	rawDB := sharedTestDB

	// ---- seed two tenants ----
	westAfricaTenantID := uuid.New()
	euTenantID := uuid.New()
	systemUser := uuid.MustParse("00000000-0000-0000-0000-000000000001")

	insertPaymentMethodTenant(t, rawDB, westAfricaTenantID, systemUser, "west_africa_agency", "west_africa")
	insertPaymentMethodTenant(t, rawDB, euTenantID, systemUser, "eu_agency", "european_union")

	// ---- build catalog + tenant repo ----
	catalog, err := financialServices.NewPaymentMethodCatalog()
	require.NoError(t, err, "load catalog")

	tenantRepo := tenantInfra.NewSqlcTenantRepositoryWithL2Store(sharedPilotPool, sharedRepos.NewPostgresTenantConfigStore(sharedPilotPool))

	// ---- build handler + router factory ----
	gin.SetMode(gin.TestMode)

	westAfricaIDParsed, err := sharedDomain.ParseID(westAfricaTenantID.String())
	require.NoError(t, err)
	euIDParsed, err := sharedDomain.ParseID(euTenantID.String())
	require.NoError(t, err)

	buildRouter := func(tenantID sharedDomain.ID) *gin.Engine {
		r := gin.New()
		userID := sharedDomain.NewID()
		r.Use(func(c *gin.Context) {
			c.Set("tenant_id", tenantID)
			c.Set("user_id", userID)
			c.Next()
		})
		h := financialHandlers.NewPaymentHandler(nil, catalog, tenantRepo)
		r.GET("/api/v1/payments/methods", h.ListPaymentMethods)
		return r
	}

	// ---- West Africa tenant: moov_money must be present ----
	t.Run("WestAfricaTenant_SeesMoovMoney", func(t *testing.T) {
		router := buildRouter(westAfricaIDParsed)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/payments/methods", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)

		var body map[string]interface{}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))

		// Validate envelope shape: {success, message, data: {items: [...]}}
		assert.True(t, body["success"].(bool))
		assert.Equal(t, "Payment methods retrieved successfully", body["message"])
		data, ok := body["data"].(map[string]interface{})
		require.True(t, ok, "data must be a JSON object")
		items, ok := data["items"].([]interface{})
		require.True(t, ok, "items must be a JSON array")
		assert.NotEmpty(t, items)

		// Validate each item carries all 6 required snake_case fields
		for _, raw := range items {
			item := raw.(map[string]interface{})
			assert.Contains(t, item, "code", "item must have code")
			assert.Contains(t, item, "label_en", "item must have label_en")
			assert.Contains(t, item, "label_fr", "item must have label_fr")
			assert.Contains(t, item, "sort_order", "item must have sort_order")
			assert.Contains(t, item, "settles_async", "item must have settles_async")
			assert.Contains(t, item, "requires_fields", "item must have requires_fields")
		}

		codes := pmExtractCodes(items)
		assert.Contains(t, codes, "moov_money", "west_africa tenant must see moov_money")
		assert.Contains(t, codes, "bank_deposit", "all tenants must see bank_deposit")
	})

	// ---- European Union tenant: moov_money must NOT be present ----
	t.Run("EUTenant_DoesNotSeeMoovMoney", func(t *testing.T) {
		router := buildRouter(euIDParsed)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/payments/methods", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)

		var body map[string]interface{}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))

		assert.True(t, body["success"].(bool))
		data := body["data"].(map[string]interface{})
		items := data["items"].([]interface{})

		codes := pmExtractCodes(items)
		assert.NotContains(t, codes, "moov_money",
			"european_union tenant must NOT see moov_money")
		assert.Contains(t, codes, "bank_deposit")
	})
}

// insertPaymentMethodTenant inserts a minimal tenant row with the given
// regulatory profile into tenant.organizations.
func insertPaymentMethodTenant(t *testing.T, db *sql.DB, id, createdBy uuid.UUID, slug, regulatoryProfile string) {
	t.Helper()
	settings := fmt.Sprintf(`{"regulatory_profile": %q}`, regulatoryProfile)
	insertPaymentMethodTenantFull(t, db, id, createdBy, slug, settings, "")
}

// insertPaymentMethodTenantFull inserts a tenant row with an explicit
// settings JSONB payload and an optional ISO country code (drives L1
// country-pack resolution via CountryPackReader.GetCountry). country=""
// leaves the column NULL (pre-backfill rollout window — no L1 contribution).
func insertPaymentMethodTenantFull(t *testing.T, db *sql.DB, id, createdBy uuid.UUID, slug, settingsJSON, country string) {
	t.Helper()
	var countryArg interface{}
	if country != "" {
		countryArg = country
	}
	// tenant.organizations.tenant_id is self-referential (equals id for the
	// org's own row — see 20250930000001_add_system_tenant_support.sql).
	err := dbExec(db, `
		INSERT INTO tenant.organizations
			(id, tenant_id, name, slug, agency_type, status, country,
			 subscription, onboarding_state, company_info,
			 billing_info, payment_methods, localization, integrations,
			 created_by, updated_by, created_at, updated_at)
		VALUES
			($1, $1, $2, $3, 'independent_agency', 'active', $5,
			 '{}'::jsonb, '{}'::jsonb, '{}'::jsonb,
			 '{}'::jsonb, '[]'::jsonb, '{}'::jsonb, '[]'::jsonb,
			 $4, $4, NOW(), NOW())
	`, id, slug+" Agency", slug, createdBy, countryArg).Error
	require.NoError(t, err, "insert tenant %s", slug)

	// CFG.5c+3c: the organizations.settings blob is dropped — L2 config lives in
	// config.tenant_settings. Map the legacy settings keys this test uses to canonical
	// store keys and write them through the store (handles RLS via InTenantTx).
	seedTenantL2FromLegacySettings(t, id, createdBy, settingsJSON)
}

// seedTenantL2FromLegacySettings writes the L2 overrides a test expresses as a legacy
// settings JSON ({regulatory_profile, payment_method_catalog}) into config.tenant_settings
// under their canonical keys. No-op for empty settings.
func seedTenantL2FromLegacySettings(t *testing.T, id, createdBy uuid.UUID, settingsJSON string) {
	t.Helper()
	if settingsJSON == "" || settingsJSON == "{}" {
		return
	}
	var blob map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(settingsJSON), &blob))
	var writes []customizations.ConfigKnobWrite
	if rp, ok := blob["regulatory_profile"]; ok {
		writes = append(writes, customizations.ConfigKnobWrite{Key: "compliance.regulatory_profile", Value: rp})
	}
	if pmc, ok := blob["payment_method_catalog"]; ok {
		writes = append(writes, customizations.ConfigKnobWrite{Key: "payments.methods.available", Value: pmc})
	}
	if len(writes) == 0 {
		return
	}
	tenantID, err := sharedDomain.ParseID(id.String())
	require.NoError(t, err)
	actor, err := sharedDomain.ParseID(createdBy.String())
	require.NoError(t, err)
	store := sharedRepos.NewPostgresTenantConfigStore(sharedPilotPool)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	require.NoError(t, store.ApplyTenantOverrides(ctx, tenantID, &actor, "seed L2", writes))
}

// testTenantOverrideReader implements financialServices.PaymentMethodTenantOverrideReader
// (the L2 port) over the same GormTenantRepository the test already uses for
// L0's regulatory-profile lookup — a minimal stand-in for
// cmd/api/bootstrap/modules.paymentMethodTenantOverrideAdapter (unexported,
// not importable from here).
type testTenantOverrideReader struct {
	tenants *tenantInfra.SqlcTenantRepository
}

func (r testTenantOverrideReader) GetPaymentMethodOverrides(ctx context.Context, tenantID sharedDomain.ID) (customizations.PaymentMethodSet, error) {
	tnt, err := r.tenants.FindByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if tnt == nil || len(tnt.Settings.PaymentMethodCatalog) == 0 {
		return nil, nil
	}
	return customizations.PaymentMethodSet(tnt.Settings.PaymentMethodCatalog), nil
}

// TestPaymentMethodsEndpoint_L1CountryPack_Integration proves the Stage B L1
// layer: a tenant with country=CI and NO tenant.Settings.RegulatoryProfile
// (so the L0 region filter alone would show ONLY universal methods) still
// sees the west_africa regional methods, sourced from the
// tenant.regulatory_profiles seed migration's config.defaults.payment_methods
// via PaymentMethodPackReader — not from the legacy regions: filter.
func TestPaymentMethodsEndpoint_L1CountryPack_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	require.NotNil(t, sharedTestDB, "sharedTestDB must be provisioned by TestMain")
	rawDB := sharedTestDB

	tenantID := uuid.New()
	systemUser := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	// No regulatory_profile in settings — L0 alone would hide every regional
	// method. country=CI drives PostgresCountryPackReader to the
	// west_africa_default / cote_d_ivoire seed migration's payment_methods.
	insertPaymentMethodTenantFull(t, rawDB, tenantID, systemUser, "ci_l1_agency", `{}`, "CI")

	catalog, err := financialServices.NewPaymentMethodCatalog()
	require.NoError(t, err, "load catalog")

	tenantRepo := tenantInfra.NewSqlcTenantRepositoryWithL2Store(sharedPilotPool, sharedRepos.NewPostgresTenantConfigStore(sharedPilotPool))
	profileRepo := sharedRepos.NewCountryProfileRepository(sharedPilotPool)
	countryPack := tenantResolvers.NewPostgresCountryPackReader(tenantRepo, profileRepo)
	catalog.SetResolverPorts(countryPack, nil)

	gin.SetMode(gin.TestMode)
	tenantIDParsed, err := sharedDomain.ParseID(tenantID.String())
	require.NoError(t, err)

	r := gin.New()
	userID := sharedDomain.NewID()
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantIDParsed)
		c.Set("user_id", userID)
		c.Next()
	})
	h := financialHandlers.NewPaymentHandler(nil, catalog, tenantRepo)
	r.GET("/api/v1/payments/methods", h.ListPaymentMethods)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/payments/methods", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	data := body["data"].(map[string]interface{})
	items := data["items"].([]interface{})

	codes := pmExtractCodes(items)
	assert.Contains(t, codes, "orange_money", "L1 country pack must contribute orange_money for a CI tenant")
	assert.Contains(t, codes, "wave", "L1 country pack must contribute wave for a CI tenant")
	assert.Contains(t, codes, "bank_deposit", "universal L0 methods still present")
}

// TestPaymentMethodsEndpoint_L2TenantOverride_Integration proves the Stage B
// L2 layer: a tenant-level override (organizations.settings.payment_method_catalog)
// wins over the platform default — here, disabling "cash" (a universal L0
// method that would otherwise always be present).
func TestPaymentMethodsEndpoint_L2TenantOverride_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	require.NotNil(t, sharedTestDB, "sharedTestDB must be provisioned by TestMain")
	rawDB := sharedTestDB

	tenantID := uuid.New()
	systemUser := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	settingsJSON := `{"payment_method_catalog": [{"code": "cash", "enabled": false}]}`
	insertPaymentMethodTenantFull(t, rawDB, tenantID, systemUser, "l2_override_agency", settingsJSON, "")

	catalog, err := financialServices.NewPaymentMethodCatalog()
	require.NoError(t, err, "load catalog")

	tenantRepo := tenantInfra.NewSqlcTenantRepositoryWithL2Store(sharedPilotPool, sharedRepos.NewPostgresTenantConfigStore(sharedPilotPool))
	catalog.SetResolverPorts(nil, testTenantOverrideReader{tenants: tenantRepo})

	gin.SetMode(gin.TestMode)
	tenantIDParsed, err := sharedDomain.ParseID(tenantID.String())
	require.NoError(t, err)

	r := gin.New()
	userID := sharedDomain.NewID()
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantIDParsed)
		c.Set("user_id", userID)
		c.Next()
	})
	h := financialHandlers.NewPaymentHandler(nil, catalog, tenantRepo)
	r.GET("/api/v1/payments/methods", h.ListPaymentMethods)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/payments/methods", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	data := body["data"].(map[string]interface{})
	items := data["items"].([]interface{})

	codes := pmExtractCodes(items)
	assert.NotContains(t, codes, "cash", "L2 tenant override must hide cash")
	assert.Contains(t, codes, "bank_deposit", "other universal methods remain visible")
}

// pmExtractCodes collects "code" fields from a raw items array.
func pmExtractCodes(items []interface{}) []string {
	codes := make([]string, 0, len(items))
	for _, raw := range items {
		if item, ok := raw.(map[string]interface{}); ok {
			if code, ok := item["code"].(string); ok {
				codes = append(codes, code)
			}
		}
	}
	return codes
}
