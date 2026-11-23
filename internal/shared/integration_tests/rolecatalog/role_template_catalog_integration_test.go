//go:build integration

// Role-template catalog burn-in (plans/RBAC S4.4): proves the DB-first catalog (config.role_template_*,
// seeded verbatim by the S4.3 migration present in the clone) assembles a template IDENTICAL to the YAML
// loader for every (template_type, plan_type). Since ProvisionRoles.createRoleFromDefinition is unchanged
// and deterministic given a template, identical templates ⇒ identical roles/role_permissions — i.e. the
// provisioning flip is behaviour-neutral.
package rolecatalog

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	userServices "maagi/internal/modules/user/application/services"
	userRepos "maagi/internal/modules/user/infrastructure/repositories"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/logger"
	sit "maagi/internal/shared/integration_tests"
)

var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("rolecatalog integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}

// rolesDir resolves the repo's configs/roles from this test file's location (CWD is the package dir
// under test). This file sits at internal/shared/integration_tests/rolecatalog → repo root is 4 up.
func rolesDir(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	require.True(t, ok, "runtime.Caller")
	return filepath.Join(filepath.Dir(thisFile), "..", "..", "..", "..", "configs", "roles")
}

// normRole is the behaviour-relevant projection of a template role (metadata is intentionally excluded —
// it is free-form and not consumed by authz/provisioning).
type normRole struct {
	perms             []string
	category          string
	uiProfile         string
	organizationLevel int
	department        string
	isSystemRole      bool
}

func normalize(tmpl *userServices.RoleTemplate) (map[string]normRole, map[string]string) {
	roles := make(map[string]normRole, len(tmpl.Roles))
	for _, r := range tmpl.Roles {
		perms := append([]string(nil), r.Permissions...)
		sort.Strings(perms)
		roles[r.Slug] = normRole{
			perms:             perms,
			category:          r.Category,
			uiProfile:         r.UIProfile,
			organizationLevel: r.OrganizationLevel,
			department:        r.Department,
			isSystemRole:      r.IsSystemRole,
		}
	}
	assigns := map[string]string{
		"tenant_creator_role":     tmpl.DefaultAssignments.TenantCreatorRole,
		"default_internal_role":   tmpl.DefaultAssignments.DefaultInternalRole,
		"default_manager_role":    tmpl.DefaultAssignments.DefaultManagerRole,
		"default_finance_role":    tmpl.DefaultAssignments.DefaultFinanceRole,
		"default_owner_role":      tmpl.DefaultAssignments.DefaultOwnerRole,
		"default_vendor_role":     tmpl.DefaultAssignments.DefaultVendorRole,
		"default_tenant_role":     tmpl.DefaultAssignments.DefaultTenantRole,
		"default_compliance_role": tmpl.DefaultAssignments.DefaultComplianceRole,
	}
	return roles, assigns
}

func TestCatalogMatchesYAML_PerPlan(t *testing.T) {
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err, "open pgx pool over migrated clone")
	t.Cleanup(pool.Close)

	prev := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	t.Cleanup(func() { database.SetExecutionRole(prev) })

	reader := userRepos.NewPostgresRoleTemplateCatalogReader(pool)

	// YAML-only service (no catalog wired) — its LoadTemplate reads configs/roles/*.yaml.
	yamlSvc := userServices.NewRoleTemplateService(nil, nil, logger.NewTestDomainLogger())
	yamlSvc.SetTemplateBaseDir(rolesDir(t))

	ctx := context.Background()
	for _, plan := range []string{"starter", "professional", "enterprise"} {
		plan := plan
		t.Run(plan, func(t *testing.T) {
			catTmpl, err := reader.LoadTemplate(ctx, "real-estate", plan)
			require.NoError(t, err, "catalog LoadTemplate(%s)", plan)
			yamlTmpl, err := yamlSvc.LoadTemplate("real-estate", plan)
			require.NoError(t, err, "yaml LoadTemplate(%s)", plan)

			catRoles, catAssigns := normalize(catTmpl)
			yamlRoles, yamlAssigns := normalize(yamlTmpl)

			require.Equal(t, yamlRoles, catRoles, "role set (perms+attrs) must be identical for plan %s", plan)
			require.Equal(t, yamlAssigns, catAssigns, "default assignments must be identical for plan %s", plan)
		})
	}
}
