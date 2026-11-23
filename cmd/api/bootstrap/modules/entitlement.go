package modules

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/cmd/api/bootstrap"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	svc "maagi/internal/shared/application/services"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	repos "maagi/internal/shared/infrastructure/repositories"
	"maagi/internal/shared/infrastructure/scheduler/riverjobs"
	sharedHandlers "maagi/internal/shared/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// EntitlementQuotaAdapter adapts *EntitlementService to the per-module count-quota
// ports (all shaped WithinQuota(ctx, tenantID, quotaKey, currentCount) (ok, err)),
// mapping the quota-exceeded sentinel to ok=false so each module returns its own
// domain error. One instance satisfies every module's identically-shaped port.
type EntitlementQuotaAdapter struct{ es *svc.EntitlementService }

// NewEntitlementQuotaAdapter builds the adapter over the shared service.
func NewEntitlementQuotaAdapter(es *svc.EntitlementService) *EntitlementQuotaAdapter {
	return &EntitlementQuotaAdapter{es: es}
}

// WithinQuota reports whether currentCount is below the tenant's plan cap for
// quotaKey (unlimited caps always pass); err is reserved for infrastructural failures.
func (a *EntitlementQuotaAdapter) WithinQuota(ctx context.Context, tenantID sharedDomain.ID, quotaKey string, currentCount int64) (bool, error) {
	err := a.es.CheckQuota(ctx, tenantID, quotaKey, currentCount)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, svc.ErrQuotaExceeded):
		return false, nil
	default:
		return false, err
	}
}

// ModuleEnabled reports whether module_code is enabled for the tenant's plan. Lets the adapter also
// satisfy the custom-role ModuleChecker port (the derived module ceiling — S4.5).
func (a *EntitlementQuotaAdapter) ModuleEnabled(ctx context.Context, tenantID sharedDomain.ID, moduleCode string) (bool, error) {
	return a.es.ModuleEnabled(ctx, tenantID, moduleCode)
}

// EntitlementServiceName is the ServiceRegistry key under which the shared
// EntitlementService is registered. Call-sites resolve it with
// bootstrap.MustGetService[*svc.EntitlementService](app, EntitlementServiceName).
const EntitlementServiceName = "shared.entitlementService"

// PlatformConfigProviderName is the ServiceRegistry key for the L0 config provider
// (config consolidation CFG.1). Resolver call-sites resolve it with
// bootstrap.MustGetService[*customizations.PlatformConfigProvider](app, PlatformConfigProviderName).
const PlatformConfigProviderName = "shared.platformConfigProvider"

// PlatformConfigStoreName is the ServiceRegistry key for the L0 store itself (read + the CFG.6 write
// path: SetOverride/DeleteOverride). The tenant CustomizationsHandler resolves it for PATCH
// /admin/config/platform.
const PlatformConfigStoreName = "shared.platformConfigStore"

// PlatformOverrideValidatorsName is the ServiceRegistry key for the CFG.6 override-validator registry.
// Domains register struct-prefix validators into it at startup (e.g. rental → billing.payment_schedule);
// scalar knobs validate via the config registry by default.
const PlatformOverrideValidatorsName = "shared.platformOverrideValidators"

// EntityConfigStoreName is the ServiceRegistry key for the L3 (entity) override store
// (config.entity_configs — the centralized, entity-generic store, C2). Satisfies
// customizations.EntityConfigReader + EntityConfigWriter; consumers resolve it with
// bootstrap.MustGetService / GetTyped. No consumers yet in C2.1 (behaviour-neutral).
const EntityConfigStoreName = "shared.entityConfigStore"

// EntityOwnershipName is the ServiceRegistry key for the *customizations.EntityOwnership registry
// (entity authorization at the /config boundary). See config consolidation C2.6.
const EntityOwnershipName = "shared.entityOwnership"

// EntitlementModule constructs the shared EntitlementService (subscription-plans
// S3): per-plan count quotas, module toggles, and the atomic storage reserve. It
// owns no routes of its own — enforcement is wired into other modules' call sites
// and via the shared RequireModule middleware — so this module only builds the
// service over the RLS-fenced pilot pool and registers it for cross-module reuse.
type EntitlementModule struct {
	entitlementService *svc.EntitlementService
}

// NewEntitlementModule creates a new entitlement module.
func NewEntitlementModule() *EntitlementModule {
	return &EntitlementModule{}
}

// Name returns the module name for logging.
func (m *EntitlementModule) Name() string {
	return "Entitlement"
}

// Startup builds the EntitlementService over the pilot pgx pool and registers it.
func (m *EntitlementModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	if app.PilotPgxPool == nil {
		return fmt.Errorf("EntitlementModule: PilotPgxPool is required for the entitlement store")
	}

	store := repos.NewPostgresEntitlementStore(app.PilotPgxPool)
	m.entitlementService = svc.NewEntitlementService(store)
	app.ServiceRegistry.MustRegister(EntitlementServiceName, m.entitlementService)

	app.Logger.Info("Entitlement service registered (per-plan quotas, modules, storage)")

	// L0 config provider + the CFG.6 platform-admin write path. config.platform_configs holds explicit
	// admin OVERRIDES only (empty by default) — resolvers fall back to their own Go default-of-record
	// (ResolveL0), so an empty table is behaviour-neutral. The registry Default is NOT auto-seeded: it can
	// legitimately differ from a resolver's L0 floor (e.g. currency "" vs "XOF"), so seeding would change
	// resolved values. Instead platform admins set explicit overrides at runtime via PATCH
	// /admin/config/platform (CFG.6), validated by PlatformOverrideValidators (registry scalars +
	// domain-registered struct-prefix validators, e.g. rental registers billing.payment_schedule).
	platformStore := repos.NewPostgresPlatformConfigStore(app.PilotPgxPool)
	app.ServiceRegistry.MustRegister(PlatformConfigProviderName, customizations.NewPlatformConfigProvider(platformStore))
	app.ServiceRegistry.MustRegister(PlatformConfigStoreName, platformStore)
	app.ServiceRegistry.MustRegister(PlatformOverrideValidatorsName, customizations.NewPlatformOverrideValidators())

	// Record the Go baseline version: the registry defaults-of-record are the L0 floor but live in code, so
	// a deploy can silently change them. If this build's registry fingerprint differs from the latest
	// recorded, snapshot a new version (idempotent + advisory-locked for blue/green). Best-effort — a
	// failure never blocks startup.
	if snapshot, mErr := json.Marshal(customizations.BaselineSnapshot()); mErr == nil {
		if v, recorded, bErr := platformStore.RecordBaselineIfChanged(ctx, customizations.BaselineFingerprint(), snapshot); bErr != nil {
			app.Logger.Warn("L0 Go-baseline version record failed", sharedDomain.Field{Key: "error", Value: bErr.Error()})
		} else if recorded {
			app.Logger.Info("recorded new L0 Go-baseline version", sharedDomain.Field{Key: "version", Value: v})
		}
	}

	// C2.1: register the L3 (entity) override store. config.entity_configs — the centralized,
	// entity-generic per-entity override table. No consumers yet (the first-invoice/renewal resolvers
	// adopt it in C2.2 behind a dual-read), so registering it here is behaviour-neutral.
	app.ServiceRegistry.MustRegister(EntityConfigStoreName, repos.NewPostgresEntityConfigStore(app.PilotPgxPool))

	// C2.6: the entity-ownership registry — authorizes "does entity (kind,id) belong to the caller's
	// tenant?" at the generic /config boundary. 'lease' is a tenant-scoped (RLS) EXISTS on rental.leases
	// (pool-backed; no rental Go import). Adding a kind = one Register call.
	ownership := customizations.NewEntityOwnership()
	ownership.Register(customizations.EntityKindLease, repos.NewLeaseExistsFunc(app.PilotPgxPool))
	app.ServiceRegistry.MustRegister(EntityOwnershipName, ownership)

	// S3b.7: wire the storage-usage reconcile River runtime (safety-net). Non-fatal
	// if it can't start — enforcement (the transactional counter) is unaffected.
	if err := m.wireStorageReconcile(app); err != nil {
		app.Logger.Warn("Storage reconcile not wired — transactional counter still authoritative",
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}
	return nil
}

// wireStorageReconcile builds the all-tenants storage reconcile service and its
// River job on the shared client (daily, idempotent). Mirrors the tasks reminder sweep.
func (m *EntitlementModule) wireStorageReconcile(app *bootstrap.Application) error {
	lister := &entitlementTenantListerAdapter{pool: app.PilotPgxPool}
	service := svc.NewStorageReconcileService(lister, m.entitlementService, app.Logger)

	interval := time.Duration(0)
	if v := os.Getenv("STORAGE_RECONCILE_INTERVAL"); v != "" {
		if d, perr := time.ParseDuration(v); perr == nil && d > 0 {
			interval = d
		}
	}

	host := riverJobHost(app)
	if err := host.Add("entitlement", riverjobs.StorageReconcileJobConfig(host.Workers(), service, interval, riverJobsLogger())); err != nil {
		return err
	}
	app.Logger.Info("Wired storage-usage reconcile (River, daily safety-net)")
	return nil
}

// entitlementTenantListerAdapter enumerates operational tenant IDs for the storage
// reconcile via the existing cross-tenant SECURITY DEFINER function (reused, not
// duplicated — the same enumeration the tasks sweep and invoice generator use).
type entitlementTenantListerAdapter struct {
	pool *pgxpool.Pool
}

func (a *entitlementTenantListerAdapter) ListActiveTenantIDs(ctx context.Context) ([]sharedDomain.ID, error) {
	var ids []sharedDomain.ID
	err := database.RunInSystemTx(ctx, a.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT id::text FROM tenant.list_tenants_for_workflow_reconciler()
			 WHERE status NOT IN ('suspended', 'deleted', 'cancelled', 'archived')`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				return err
			}
			if id, perr := sharedDomain.ParseID(s); perr == nil {
				ids = append(ids, id)
			}
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("list active tenant ids: %w", err)
	}
	return ids, nil
}

// RegisterRoutes mounts the tenant entitlement-usage endpoint
// (GET /api/v1/entitlements/usage), behind auth + tenant context.
func (m *EntitlementModule) RegisterRoutes(app *bootstrap.Application, authMiddle *authMiddleware.AuthMiddleware) error {
	if m.entitlementService == nil {
		app.Logger.Warn("EntitlementModule.RegisterRoutes: service nil — usage endpoint not mounted")
		return nil
	}
	handler := sharedHandlers.NewEntitlementHandler(m.entitlementService)

	grp := app.Router.Group("/api/v1/entitlements")
	grp.Use(authMiddle.RequireAuth())
	grp.Use(sharedMiddleware.TenantContextMiddleware())
	grp.GET("/usage", handler.GetUsage)

	app.Logger.Info("Entitlement routes registered (/api/v1/entitlements/usage)")
	return nil
}

// GetEntitlementService exposes the constructed service for direct wiring.
func (m *EntitlementModule) GetEntitlementService() *svc.EntitlementService {
	return m.entitlementService
}

// entitlementModuleChecker resolves the EntitlementService as a ModuleChecker for
// RequireModule route gates (S3b.5). Returns a true-nil interface when the service
// is unavailable so RequireModule's nil-check fails open (never a non-nil interface
// wrapping a nil pointer).
func entitlementModuleChecker(app *bootstrap.Application) sharedMiddleware.ModuleChecker {
	if entMod, ok := app.ModuleRegistry.GetModule("Entitlement").(*EntitlementModule); ok {
		if es := entMod.GetEntitlementService(); es != nil {
			return es
		}
	}
	return nil
}
