//go:build integration

// Package integration_tests — owner_disbursement_import_c7_test.go
//
// C7 (Payment Method Catalog Phase 2, Stage C): proves the owner-disbursement
// CSV import processor accepts a tenant-custom payment_method code once it is
// wired with the catalog (WithCatalog), against a REAL Postgres-backed L2
// tenant override — not a fake. Before this switch, ValidateRecord rejected
// any code absent from the static financialDomain.PaymentMethod enum
// (the Stage A "KCRA bug" pattern); Stage C decision #2 lets a tenant add a
// brand-new method code that only exists in its own
// tenant.organizations.settings.payment_method_catalog, so the enum check
// must be replaced by a tenant-aware catalog lookup for this validator.
//
// Reuses the SAME testcontainer (sharedTestDB) and seed helpers
// (insertPaymentMethodTenantFull, testTenantOverrideReader) that
// payment_methods_endpoint_test.go already established for Payment Method
// Catalog Phase 2 Stage B — deliberately NOT a new parallel harness.
package integration_tests

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	importDomain "maagi/internal/modules/import/domain"
	importProcessors "maagi/internal/modules/import/infrastructure/processors"
	tenantInfra "maagi/internal/modules/tenant/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	sharedRepos "maagi/internal/shared/infrastructure/repositories"
)

// validC7DisbursementRecord returns the minimal set of fields
// OwnerDisbursementImportProcessor.ValidateRecord requires, independent of
// payment_method (set by each test).
func validC7DisbursementRecord() map[string]string {
	return map[string]string{
		"property_id":       "550e8400-e29b-41d4-a716-446655440000",
		"owner_email":       "owner@example.com",
		"amount":            "500000",
		"currency":          "XOF",
		"disbursement_date": "2024-01-15",
		"status":            "completed",
	}
}

// TestOwnerDisbursementImport_TenantCustomPaymentMethod_AcceptedAfterC7 seeds
// a tenant with an L2 payment-method-catalog override introducing a code NOT
// present in L0 (platform default) or the domain enum, wires the processor
// with the real catalog + a real GormTenantRepository-backed L2 reader, and
// asserts ValidateRecord no longer rejects that code.
func TestOwnerDisbursementImport_TenantCustomPaymentMethod_AcceptedAfterC7(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	require.NotNil(t, sharedTestDB, "sharedTestDB must be provisioned by TestMain")
	rawDB := sharedTestDB

	const customCode = "agency_mobile_wallet"

	tenantUUID := uuid.New()
	systemUser := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	settingsJSON := `{"payment_method_catalog": [{"code": "` + customCode + `", "label_en": "Agency Mobile Wallet", "label_fr": "Portefeuille mobile de l'agence", "enabled": true}]}`
	insertPaymentMethodTenantFull(t, rawDB, tenantUUID, systemUser, "c7_custom_method_agency", settingsJSON, "")

	tenantID, err := sharedDomain.ParseID(tenantUUID.String())
	require.NoError(t, err)

	catalog, err := financialServices.NewPaymentMethodCatalog()
	require.NoError(t, err, "load catalog")

	tenantRepo := tenantInfra.NewSqlcTenantRepositoryWithL2Store(sharedPilotPool, sharedRepos.NewPostgresTenantConfigStore(sharedPilotPool))
	catalog.SetResolverPorts(nil, testTenantOverrideReader{tenants: tenantRepo})

	// Minimal processor: only ValidateRecord is exercised, so every DB/domain
	// dependency besides the catalog can stay nil.
	processor := importProcessors.NewOwnerDisbursementImportProcessor(
		nil, // transactionRepo
		nil, // ledgerService
		nil, // ownerAccountSvc
		nil, // resolveProperty
		nil, // resolveOwner
		nil, // fileService
		nil, // zipExtractor
	).WithCatalog(catalog, func(_ context.Context, tid sharedDomain.ID) string {
		t2, err := tenantRepo.FindByID(context.Background(), tid)
		if err != nil || t2 == nil {
			return ""
		}
		return t2.Settings.RegulatoryProfile
	})

	job := &importDomain.ImportJob{}
	job.TenantID = tenantID
	require.NoError(t, processor.PreProcess(context.Background(), job))

	rec := validC7DisbursementRecord()
	rec["payment_method"] = customCode

	errs := processor.ValidateRecord(context.Background(), rec)
	for _, e := range errs {
		if e.Column == "payment_method" {
			t.Errorf("tenant-custom payment_method %q must be accepted post-C7; got: %s", customCode, e.Message)
		}
	}
}

// TestOwnerDisbursementImport_OtherTenantCustomCode_StillRejected proves the
// custom-code acceptance is scoped to the OWNING tenant only — a different
// tenant with no such L2 entry must still have the code rejected.
func TestOwnerDisbursementImport_OtherTenantCustomCode_StillRejected(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	require.NotNil(t, sharedTestDB, "sharedTestDB must be provisioned by TestMain")
	rawDB := sharedTestDB

	ownerTenantUUID := uuid.New()
	otherTenantUUID := uuid.New()
	systemUser := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	const customCode = "other_agency_only_wallet"
	settingsJSON := `{"payment_method_catalog": [{"code": "` + customCode + `", "label_en": "X", "label_fr": "X", "enabled": true}]}`
	insertPaymentMethodTenantFull(t, rawDB, ownerTenantUUID, systemUser, "c7_owner_agency", settingsJSON, "")
	insertPaymentMethodTenant(t, rawDB, otherTenantUUID, systemUser, "c7_other_agency", "")

	otherTenantID, err := sharedDomain.ParseID(otherTenantUUID.String())
	require.NoError(t, err)

	catalog, err := financialServices.NewPaymentMethodCatalog()
	require.NoError(t, err)
	tenantRepo := tenantInfra.NewSqlcTenantRepositoryWithL2Store(sharedPilotPool, sharedRepos.NewPostgresTenantConfigStore(sharedPilotPool))
	catalog.SetResolverPorts(nil, testTenantOverrideReader{tenants: tenantRepo})

	processor := importProcessors.NewOwnerDisbursementImportProcessor(
		nil, nil, nil, nil, nil, nil, nil,
	).WithCatalog(catalog, func(_ context.Context, _ sharedDomain.ID) string { return "" })

	job := &importDomain.ImportJob{}
	job.TenantID = otherTenantID
	require.NoError(t, processor.PreProcess(context.Background(), job))

	rec := validC7DisbursementRecord()
	rec["payment_method"] = customCode

	errs := processor.ValidateRecord(context.Background(), rec)
	found := false
	for _, e := range errs {
		if e.Column == "payment_method" {
			found = true
		}
	}
	require.True(t, found, "a code custom to a DIFFERENT tenant must still be rejected")
}
