//go:build integration

// Package authz_reconciliation is a DB-backed parity harness that reconciles
// the THREE authorization decision paths that coexist in MAAGI today:
//
//  1. Casbin (Phase 0/1 shadow)         — internal/shared/authz, fed from the
//     live catalog via app.list_role_permissions (SECURITY DEFINER, RLS-bypass).
//  2. CanAccessResource (ENFORCED)      — AuthorizationService.CheckPermission,
//     reached from AuthMiddleware.RequirePermission(resource, action). Loads
//     user.Roles / role.Permissions through GORM Preload — but crucially the
//     AuthorizationService is wired to the SUPERUSER connection (app.SuperDB),
//     see cmd/api/bootstrap/modules/auth.go:92-98, so the catalog read BYPASSES
//     RLS in production exactly like Casbin does. (auth.go comment: "Auth repos
//     use SuperDB (superuser) because login … happen before authentication — no
//     tenant context is available, so the RLS-subject app connection would
//     return 0 rows.")
//  3. evaluateCachedPermissions (ORACLE)— the Phase-0 gate's oracle, reached via
//     UnifiedAuthorizationService.Authorize. Also GORM-Preload backed.
//
// Phase 0 proved (1) == (3) at 100% over the seeded matrix with FULL permission
// data. Phase 1 discovered the actually enforced decision is (2), a different
// code path. An earlier revision of this harness wrongly modelled (2) on an
// app_user (RLS-subject) connection and concluded it was "RLS-starved" — but
// that is NOT how the app wires it. In production (2) reads via SuperDB, and a
// behavioural check confirmed it: with DB_EXECUTION_ROLE=app_user active in dev
// AND on the older prod build, an agency user gets HTTP 200 on an enforced
// RequirePermission GET (e.g. GET /api/v1/invoices) — the enforced path sees the
// global catalog. So this harness answers, against a REAL migrated database:
//
//   - Does Casbin match the ENFORCED path (2) under its real (SuperDB) wiring?
//   - Do the two current paths (2) and (3) agree, and where do they diverge?
//
// It runs the matrix twice on purpose:
//
//   - PRODUCTION WIRING (authz via SuperDB / RLS-bypass) — every path sees full
//     permission data, exactly as the app reads it. This is the production-
//     representative parity run; remaining mismatches are pure DECISION-ALGORITHM
//     differences (platform-admin short-circuit, UIProfile admin, tenant isolation).
//   - INVARIANT GUARD (enforced service wired to an app_user RLS-subject handle)
//     — a COUNTERFACTUAL, not production. It proves that IF the AuthorizationService
//     were ever wired to the RLS-subject app connection, the global catalog would
//     be invisible and it would deny granted perms. This documents WHY auth.go
//     wires authz to SuperDB and guards against a regression that swaps it.
//
// Non-enforcing: this package changes no runtime behavior. It is analysis + a
// regression harness. It logs match rates and enumerates every divergence so the
// go/no-go for an enforcement shim is evidence-based.
package authz_reconciliation

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" sql driver
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	pgmod "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	authsvc "maagi/internal/modules/auth/application/services"
	authrepos "maagi/internal/modules/auth/infrastructure/repositories"
	userDomain "maagi/internal/modules/user/domain"
	userrepos "maagi/internal/modules/user/infrastructure/repositories"
	"maagi/internal/shared/authz"
	"maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
	sharedrepos "maagi/internal/shared/repositories"
)

const (
	pgImage      = "postgres:17-alpine"
	pgUser       = "postgres"
	pgPass       = "postgres"
	pgDBName     = "maagi_test"
	maagiAppPass = "maagi_password" // set by 20260201160000_enable_rls_tenant_isolation.sql
	zeroUUID     = "00000000-0000-0000-0000-000000000000"
)

// systemTenant is the platform/system tenant. Matches shared/domain.SystemTenantID
// and unified_authorization.SystemTenantID.
var systemTenant = domain.SystemTenantID // "00000000-0000-0000-0000-000000000001"

// ---------- fixture: a curated catalog mirroring configs/roles templates ----------

// seedRole is one role in the fixture. permSlugs are attached via direct
// role_permissions inserts (mirrors RoleTemplateService, which bypasses GORM
// many2many UPSERT — see Bug #461). All permission rows are seeded GLOBAL
// (tenant_id = zero-UUID), exactly as the production catalog is: that is what
// makes the RLS data-loading divergence real.
type seedRole struct {
	slug      string
	uiProfile string
	category  string
	isSystem  bool
	tenant    string
	permSlugs []string

	// populated at seed time
	id     uuid.UUID
	userID uuid.UUID
	email  string
}

func fixtureRoles(agencyTenant string) []*seedRole {
	return []*seedRole{
		{slug: "agency_owner", uiProfile: "agency_dashboard", category: "agency", tenant: agencyTenant,
			permSlugs: []string{"*:*"}},
		{slug: "agency_admin", uiProfile: "agency_dashboard", category: "agency", tenant: agencyTenant,
			permSlugs: []string{
				"properties:read", "properties:write", "properties:delete",
				"users:read", "users:write",
				"financial:read", "invoices:create", "invoices:read", "reports:generate",
			}},
		{slug: "agent", uiProfile: "property_dashboard", category: "agency", tenant: agencyTenant,
			permSlugs: []string{"properties:read", "properties:write", "lease:read", "maintenance:read", "maintenance:update"}},
		{slug: "owner", uiProfile: "owner_portal", category: "external", tenant: agencyTenant,
			permSlugs: []string{"properties:read:own", "financial:read:own", "reports:read:own"}},
		{slug: "renter", uiProfile: "renter_portal", category: "external", tenant: agencyTenant,
			permSlugs: []string{"lease:read", "maintenance:read", "maintenance:create"}},
		{slug: "finance_manager", uiProfile: "financial_dashboard", category: "agency", tenant: agencyTenant,
			permSlugs: []string{"financial:read", "financial:update", "invoices:create", "invoices:read", "commissions:read"}},
		// System-tenant superuser: has *:* AND matches the platform-admin slug.
		{slug: "platform_admin", uiProfile: "admin_dashboard", category: "system", isSystem: true, tenant: systemTenant,
			permSlugs: []string{"*:*"}},
		// System-tenant NON-superuser whose role carries the admin_dashboard UI
		// profile but only a narrow permission. The oracle's isPlatformAdminUser
		// has a UIProfile short-circuit — but it compares against the UPPERCASE
		// literal "ADMIN_DASHBOARD" while the DB constraint stores lowercase
		// 'admin_dashboard', so the branch is DEAD in practice. This fixture pins
		// that: the oracle does NOT allow-all here; it, the enforced path, and
		// Casbin all resolve to the role's single real grant (properties:read).
		{slug: "readonly_dashboard", uiProfile: "admin_dashboard", category: "system", isSystem: true, tenant: systemTenant,
			permSlugs: []string{"properties:read"}},
	}
}

// agencyRoleSlugs are the tenant-scoped roles exercised in the RLS-context run.
var agencyRoleSlugs = map[string]bool{
	"agency_owner": true, "agency_admin": true, "agent": true,
	"owner": true, "renter": true, "finance_manager": true,
}

// representativeChecks mirrors the Phase-0 gate matrix (same style): a mix of
// resource/action pairs that some roles hold and some do not, so both allow and
// deny paths are exercised.
var representativeChecks = []struct{ resource, action string }{
	{"properties", "read"},
	{"properties", "write"},
	{"properties", "delete"},
	{"financial", "read"},
	{"financial", "update"},
	{"invoices", "create"},
	{"invoices", "read"},
	{"users", "read"},
	{"users", "write"},
	{"users", "delete"},
	{"roles", "assign"},
	{"lease", "read"},
	{"maintenance", "read"},
	{"maintenance", "update"},
	{"reports", "generate"},
	{"commissions", "read"},
	{"tenants", "manage"},
	{"system", "configure"},
	{"nonexistent", "frobnicate"},
}

// TestAuthzPathReconciliationIntegration is the reconciliation harness.
func TestAuthzPathReconciliationIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	ctx := context.Background()

	container, superDSN := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	superSQL, err := sql.Open("pgx", superDSN)
	require.NoError(t, err)
	t.Cleanup(func() { _ = superSQL.Close() })

	agencyTenant := uuid.New().String()
	roles := fixtureRoles(agencyTenant)

	seedCatalog(ctx, t, superSQL, roles)

	// --- Build the Casbin enforcer from the LIVE catalog (RLS-bypass loader) ---
	// This is exactly the Phase-0/1 production loader path.
	superPool, err := sharedb.NewPilotPgxPool(ctx, superDSN)
	require.NoError(t, err)
	t.Cleanup(superPool.Close)
	sharedRoleRepo := userrepos.NewRoleRepository(superPool) // has ListRolePermissionsBypassRLS (SECURITY DEFINER)
	casbinCmp := buildCasbin(t, sharedRoleRepo, roles)

	// ================== RUN 1: PRODUCTION WIRING (authz via SuperDB) ==================
	// The AuthorizationService is wired to the SUPERUSER connection in production
	// (cmd/api/bootstrap/modules/auth.go:92-98), so its catalog read bypasses RLS —
	// exactly like Casbin's SECURITY DEFINER reader. Building it on superGorm here
	// mirrors that wiring: all three paths see FULL permission data, so any mismatch
	// is a pure decision-ALGORITHM difference (platform-admin short-circuit,
	// UIProfile admin, tenant isolation), not a data-loading gap. THIS is the
	// production-representative parity run.
	t.Run("ProductionWiring_AuthzViaSuperDB", func(t *testing.T) {
		// Production wires auth's user/role repos to the RLS-bypass super pool
		// (GORM-exit Phase 2: userrepos super constructors on SuperPgxPool).
		userRepo := userrepos.NewSuperUserRepository(superPool)
		roleRepo := userrepos.NewSuperRoleRepository(superPool)
		policyRepo := authrepos.NewPolicyRepository(superPool)
		enforced := authsvc.NewAuthorizationService(userRepo, roleRepo, policyRepo)
		oracle := authsvc.NewUnifiedAuthorizationService(userRepo, roleRepo, nil, nil, nil, nil)

		runMatrix(ctx, t, "prod-wiring", roles, casbinCmp, enforced, oracle, false)
	})

	// ================ RUN 2: INVARIANT GUARD (counterfactual, NOT prod) ================
	// This does NOT reproduce production. It deliberately MIS-wires the enforced
	// AuthorizationService to the RLS-subject app connection (maagi_app + SET ROLE
	// app_user + pinned app.current_tenant_id) to prove the load-bearing invariant:
	// IF authz ever read the catalog through the tenant RLS context, the global
	// catalog (zero-UUID) would be invisible to GORM Preload and it would deny
	// perms the role genuinely holds. Production avoids this by wiring authz to
	// SuperDB (auth.go:92-98); this guard fails loudly if that wiring regresses.
	// The Casbin↔enforced "divergence" asserted here is EXPECTED and is the proof
	// of the counterfactual — it is not a production defect.
	t.Run("InvariantGuard_AuthzMustNotUseRLSSubjectConn", func(t *testing.T) {
		appDSN := dsnAs(container, ctx, t, "maagi_app", maagiAppPass, pgDBName)
		appGorm := openGormPinned(t, appDSN, agencyTenant)
		appPool, err := sharedb.NewPilotPgxPool(ctx, appDSN)
		require.NoError(t, err)
		t.Cleanup(appPool.Close)

		// RLS-subject (maagi_app) user/role repos — the COUNTERFACTUAL mis-wiring.
		// The pinned ctx below drives their tenant scoping (RunInTenantTx), mirroring
		// openGormPinned: they see agencyTenant rows but RLS hides the global (zero-
		// UUID) permission catalog, so enforced authz denies granted perms.
		userRepo := userrepos.NewUserRepository(appPool)
		roleRepo := userrepos.NewRoleRepository(appPool)
		policyRepo := authrepos.NewPolicyRepository(superPool)
		enforced := authsvc.NewAuthorizationService(userRepo, roleRepo, policyRepo)
		oracle := authsvc.NewUnifiedAuthorizationService(userRepo, roleRepo, nil, nil, nil, nil)

		// Sanity: prove RLS actually hides the catalog on this connection, so a
		// green run can't silently mean "RLS was off".
		assertRLSHidesCatalog(ctx, t, appGorm, roles, agencyTenant)

		pinnedCtx := sharedb.ContextWithTenant(ctx, agencyTenant)
		runMatrix(pinnedCtx, t, "rls-guard", filterAgency(roles), casbinCmp, enforced, oracle, true)
	})

	// ============================ Cross-tenant probe ==========================
	// CanAccessResource takes NO tenant argument, so it cannot enforce tenant
	// isolation; the oracle denies a foreign-tenant request (tenant_mismatch).
	t.Run("CrossTenant_EnforcedIsTenantBlind", func(t *testing.T) {
		userRepo := userrepos.NewSuperUserRepository(superPool)
		roleRepo := userrepos.NewSuperRoleRepository(superPool)
		policyRepo := authrepos.NewPolicyRepository(superPool)
		enforced := authsvc.NewAuthorizationService(userRepo, roleRepo, policyRepo)
		oracle := authsvc.NewUnifiedAuthorizationService(userRepo, roleRepo, nil, nil, nil, nil)

		foreign := uuid.New().String()
		var admin *seedRole
		for _, r := range roles {
			if r.slug == "agency_admin" {
				admin = r
			}
		}
		require.NotNil(t, admin)

		uid := domain.MustParseID(admin.userID.String())
		enfOK, _ := enforced.CanAccessResource(ctx, uid, "properties", "read")
		oracleRes, _ := oracle.Authorize(ctx, authsvc.AuthorizationRequest{
			UserID: uid, TenantID: domain.MustParseID(foreign), Resource: "properties", Action: "read",
		})
		t.Logf("[cross-tenant] agency_admin properties:read in FOREIGN tenant: enforced=%v oracle=%v",
			enfOK, oracleRes.Allowed)
		require.True(t, enfOK, "enforced CanAccessResource is tenant-blind — allows foreign-tenant access when perm present")
		require.False(t, oracleRes.Allowed, "oracle denies foreign-tenant access (tenant_mismatch)")
	})
}

// runMatrix drives all three paths over every (role, check) and reports the two
// match rates the task asks for. When expectCasbinEnforcedDivergence is true the
// harness asserts the (deliberately mis-wired) enforced path is crippled by RLS
// (denies a granted perm) while Casbin still allows — the COUNTERFACTUAL that
// proves why production wires authz to SuperDB. It is NOT a production divergence.
func runMatrix(
	ctx context.Context, t *testing.T, label string, roles []*seedRole,
	casbinCmp *authz.Comparator, enforced *authsvc.AuthorizationService, oracle *authsvc.UnifiedAuthorizationService,
	expectCasbinEnforcedDivergence bool,
) {
	sorted := append([]*seedRole(nil), roles...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].slug < sorted[j].slug })

	var totCE, matchCE int // casbin vs enforced
	var totEO, matchEO int // enforced vs oracle
	var divCE, divEO []string
	var sawCasbinAllowEnforcedDeny bool

	for _, r := range sorted {
		dom := r.tenant
		uid := domain.MustParseID(r.userID.String())
		for _, chk := range representativeChecks {
			// Casbin (RLS-bypass catalog).
			_, cas := casbinCmp.Decide([]string{r.slug}, chk.resource, chk.action, "", dom)

			// Enforced path — the real production decider.
			enf, enfErr := enforced.CanAccessResource(ctx, uid, chk.resource, chk.action)
			enfAllow := enfErr == nil && enf

			// Oracle path — the Phase-0 gate's oracle, driven end-to-end.
			oRes, _ := oracle.Authorize(ctx, authsvc.AuthorizationRequest{
				UserID: uid, TenantID: domain.MustParseID(dom), Resource: chk.resource, Action: chk.action,
			})
			oracleAllow := oRes.Allowed

			totCE++
			if cas == enfAllow {
				matchCE++
			} else {
				divCE = append(divCE, fmt.Sprintf("role=%s %s:%s casbin=%v enforced=%v",
					r.slug, chk.resource, chk.action, cas, enfAllow))
			}
			if cas && !enfAllow {
				sawCasbinAllowEnforcedDeny = true
			}

			totEO++
			if enfAllow == oracleAllow {
				matchEO++
			} else {
				divEO = append(divEO, fmt.Sprintf("role=%s %s:%s enforced=%v oracle=%v (%s)",
					r.slug, chk.resource, chk.action, enfAllow, oracleAllow, oRes.Reason))
			}
		}
	}

	reportRate(t, label, "Casbin ↔ ENFORCED", matchCE, totCE, divCE)
	reportRate(t, label, "ENFORCED ↔ ORACLE", matchEO, totEO, divEO)

	if expectCasbinEnforcedDivergence {
		require.True(t, sawCasbinAllowEnforcedDeny,
			"[%s] counterfactual guard: when the enforced service is mis-wired to the RLS-subject "+
				"connection, it must be starved of the global catalog and deny a grant Casbin (bypass) "+
				"allows. If this no longer fires, either RLS is off or authz stopped reading the catalog "+
				"under tenant RLS — re-check the SuperDB wiring invariant (auth.go:92-98)", label)
	} else {
		// Production-wiring run: authz reads via SuperDB (bypass), so it must match
		// Casbin on the catalog. Any residual mismatch is an algorithm difference,
		// surfaced via the divergence log above, not a data-loading gap.
		require.False(t, sawCasbinAllowEnforcedDeny,
			"[%s] production wiring: enforced authz reads the global catalog via SuperDB, so it must "+
				"not be starved relative to Casbin; a casbin=allow/enforced=deny here is unexpected", label)
	}
}

func reportRate(t *testing.T, label, pair string, match, total int, divs []string) {
	rate := 100.0
	if total > 0 {
		rate = float64(match) / float64(total) * 100
	}
	t.Logf("[%s] %-20s %d/%d matched (%.2f%%), %d divergences", label, pair, match, total, rate, len(divs))
	fmt.Printf("RECONCILE %-12s %-20s match=%d/%d (%.2f%%) divergences=%d\n", label, pair, match, total, rate, len(divs))
	for _, d := range divs {
		t.Logf("    DIVERGENCE [%s %s]: %s", label, pair, d)
	}
}

// ---------- Casbin construction (reuses the Phase-0 loader + comparator) ----------

// buildCasbin loads each seeded role through the shared RoleRepository and hands
// them to the Phase-0 RepoCatalogLoader, which flattens permissions via
// app.list_role_permissions (SECURITY DEFINER, RLS-bypass) — the exact
// production catalog path. The resulting Comparator gives the Casbin decision.
func buildCasbin(t *testing.T, roleRepo sharedrepos.RoleRepository, roles []*seedRole) *authz.Comparator {
	t.Helper()
	ctx := context.Background()
	loaded := make([]*userDomain.Role, 0, len(roles))
	for _, r := range roles {
		role, err := roleRepo.FindByID(ctx, domain.MustParseID(r.id.String()))
		require.NoError(t, err, "load role %s for Casbin catalog", r.slug)
		loaded = append(loaded, role)
	}
	loader := &authz.RepoCatalogLoader{Repo: roleRepo, Roles: loaded}
	policies, err := loader.Load()
	require.NoError(t, err, "RepoCatalogLoader.Load")
	cmp, err := authz.NewComparator(policies)
	require.NoError(t, err, "NewComparator")
	return cmp
}

// ---------- seeding (as superuser) ----------

func seedCatalog(ctx context.Context, t *testing.T, db *sql.DB, roles []*seedRole) {
	t.Helper()
	system := systemTenant

	// 1. GLOBAL permission catalog (tenant_id = zero-UUID), one row per distinct slug.
	slugSet := map[string]bool{}
	for _, r := range roles {
		for _, s := range r.permSlugs {
			slugSet[s] = true
		}
	}
	for slug := range slugSet {
		id := uuid.New()
		category := "user_management"
		// scope column is decorative for the decision paths (all three key on
		// resource/action, never on the permissions.scope value). It only has to
		// satisfy check_permissions_scope IN ('tenant','own','all').
		scope := "tenant"
		switch {
		case slug == "*:*":
			category, scope = "system", "all"
		case strings.HasSuffix(slug, ":own"):
			scope = "own"
		}
		_, err := db.ExecContext(ctx, `
			INSERT INTO identity.permissions
				(id, slug, name, description, category, scope, tenant_id, created_by, updated_by, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7::uuid, $8::uuid, $8::uuid, NOW(), NOW())
			ON CONFLICT (slug) DO NOTHING
		`, id, slug, "perm "+slug, slug, category, scope, zeroUUID, system)
		require.NoError(t, err, "insert permission %s", slug)
	}

	// 2. Roles + role_permissions + one user per role + user_roles.
	//
	// Some system-tenant roles (e.g. platform_admin) are already seeded by the
	// migrations. Get-or-create by (tenant_id, slug) so we reuse the REAL seeded
	// role — more faithful than a shadow copy — and attach permissions
	// idempotently. Agency roles live in a fresh random tenant and never collide.
	for _, r := range roles {
		newID := uuid.New()
		_, err := db.ExecContext(ctx, `
			INSERT INTO identity.roles
				(id, name, slug, description, is_system_role, category, ui_profile,
				 organization_level, department, metadata, tenant_id, created_by, updated_by, created_at, updated_at)
			VALUES ($1, $2, $3, '', $4, $5, $6, 1, '', '{}'::jsonb, $7::uuid, $8::uuid, $8::uuid, NOW(), NOW())
			ON CONFLICT (tenant_id, slug) DO NOTHING
		`, newID, r.slug, r.slug, r.isSystem, r.category, r.uiProfile, r.tenant, system)
		require.NoError(t, err, "insert role %s", r.slug)

		var roleID uuid.UUID
		require.NoError(t, db.QueryRowContext(ctx,
			`SELECT id FROM identity.roles WHERE tenant_id = $1::uuid AND slug = $2`,
			r.tenant, r.slug).Scan(&roleID), "resolve role id for %s", r.slug)
		r.id = roleID

		for _, slug := range r.permSlugs {
			_, err := db.ExecContext(ctx, `
				INSERT INTO identity.role_permissions (role_id, permission_id, granted_at)
				SELECT $1, p.id, NOW() FROM identity.permissions p WHERE p.slug = $2
				ON CONFLICT (role_id, permission_id) DO NOTHING
			`, r.id, slug)
			require.NoError(t, err, "attach %s to %s", slug, r.slug)
		}

		r.userID = uuid.New()
		r.email = fmt.Sprintf("%s+%s@recon.test", r.slug, uuid.New().String()[:8])
		_, err = db.ExecContext(ctx, `
			INSERT INTO identity.users
				(id, tenant_id, email, password_hash, first_name, last_name, status, created_at, updated_at)
			VALUES ($1, $2::uuid, $3, 'x', 'Test', $4, 'active', NOW(), NOW())
		`, r.userID, r.tenant, r.email, r.slug)
		require.NoError(t, err, "insert user for %s", r.slug)

		_, err = db.ExecContext(ctx, `
			INSERT INTO identity.user_roles (user_id, role_id, assigned_at)
			VALUES ($1, $2, NOW())
			ON CONFLICT (user_id, role_id) DO NOTHING
		`, r.userID, r.id)
		require.NoError(t, err, "assign role %s to user", r.slug)
	}
}

// assertRLSHidesCatalog proves the bug precondition on the app connection: from
// inside the agency tenant's RLS context, a plain join to the global permission
// catalog returns nothing for a role that only holds global grants.
func assertRLSHidesCatalog(ctx context.Context, t *testing.T, g *sql.DB, roles []*seedRole, agencyTenant string) {
	t.Helper()
	var owner *seedRole
	for _, r := range roles {
		if r.slug == "agency_owner" {
			owner = r
		}
	}
	require.NotNil(t, owner)

	var cnt int64
	err := g.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM identity.role_permissions rp
		JOIN identity.permissions p ON p.id = rp.permission_id
		WHERE rp.role_id = $1`, owner.id.String()).Scan(&cnt)
	require.NoError(t, err)
	require.Equal(t, int64(0), cnt,
		"RLS must hide the global catalog from tenant context — if this fires, RLS is off and "+
			"the tenant-context divergence cannot be reproduced (testcontainer running as superuser?)")
}

// ---------- container + connection helpers (mirrors list_role_permissions test) ----------

func startMigratedPostgres(ctx context.Context, t *testing.T) (testcontainers.Container, string) {
	t.Helper()
	pgC, err := pgmod.Run(ctx, pgImage,
		pgmod.WithDatabase(pgDBName),
		pgmod.WithUsername(pgUser),
		pgmod.WithPassword(pgPass),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(2*time.Minute),
		),
	)
	require.NoError(t, err, "start postgres testcontainer")

	dsn, err := pgC.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	db, err := sql.Open("pgx", dsn)
	require.NoError(t, err)
	defer db.Close()
	require.Eventually(t, func() bool { return db.PingContext(ctx) == nil },
		30*time.Second, 500*time.Millisecond, "postgres not ready")

	require.NoError(t, sit.PrepareFreshSchema(ctx, db, pgDBName), "prepare fresh schema")
	return pgC, dsn
}

func dsnAs(c testcontainers.Container, ctx context.Context, t *testing.T, user, pass, dbName string) string {
	t.Helper()
	host, err := c.Host(ctx)
	require.NoError(t, err)
	port, err := c.MappedPort(ctx, "5432/tcp")
	require.NoError(t, err)
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port.Port(), user, pass, dbName)
}

func openGorm(t *testing.T, dsn string) *sql.DB {
	t.Helper()
	// pgx stdlib accepts both URL and key=value DSN forms our helpers use.
	g, err := sql.Open("pgx", dsn)
	require.NoError(t, err)
	return g
}

// openGormPinned opens a *sql.DB pinned to a single connection (MaxOpenConns=1)
// with SET ROLE app_user + app.current_tenant_id set, so RLS is in force for
// every subsequent query on this handle (matches the production request
// transaction). The single-connection pin keeps the session-level SET ROLE and
// GUC alive across queries.
func openGormPinned(t *testing.T, dsn, tenantID string) *sql.DB {
	t.Helper()
	g := openGorm(t, dsn)
	g.SetMaxOpenConns(1)
	g.SetMaxIdleConns(1)
	g.SetConnMaxLifetime(time.Hour)
	_, err := g.Exec("SET ROLE app_user")
	require.NoError(t, err, "SET ROLE app_user")
	_, err = g.Exec("SELECT set_config('app.current_tenant_id', $1, false)", tenantID)
	require.NoError(t, err, "pin tenant context")
	// Verify the session actually took the settings.
	var got string
	require.NoError(t, g.QueryRow("SELECT current_setting('app.current_tenant_id', true)").Scan(&got))
	require.Equal(t, tenantID, got, "tenant GUC must stick on the pinned connection")
	return g
}

// ---------- small utilities ----------

func filterAgency(roles []*seedRole) []*seedRole {
	out := make([]*seedRole, 0)
	for _, r := range roles {
		if agencyRoleSlugs[r.slug] {
			out = append(out, r)
		}
	}
	return out
}
