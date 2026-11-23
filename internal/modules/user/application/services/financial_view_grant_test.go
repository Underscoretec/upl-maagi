package services

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// TestFinancialViewGrantMapping validates that the new financial:view permission
// (Home Overview, Phase 1) is granted to the intended agency finance roles and,
// critically, is NEVER granted to external roles (property_owner/tenant/vendor)
// which must not see agency-wide financials. It parses the real role templates so
// it guards against a regression in configs/roles/*.yaml.
//
// A role "has financial:view" either explicitly or via a covering wildcard
// (financial:* / *:* — and, due to the scope-ignoring matcher, financial:*:<scope>).
func TestFinancialViewGrantMapping(t *testing.T) {
	rolesDir := repoRolesDir(t)

	type expect struct {
		plan         string
		file         string
		mustHaveView []string // roles that must resolve financial:view
		mustNotHave  []string // roles that must NOT resolve financial:view (external)
	}
	cases := []expect{
		{
			plan: "starter", file: "real-estate-starter.yaml",
			mustHaveView: []string{"agency_owner", "agency_admin"},
			mustNotHave:  []string{"property_owner", "tenant"},
		},
		{
			plan: "professional", file: "real-estate-professional.yaml",
			mustHaveView: []string{"agency_owner", "agency_admin", "agency_manager", "finance_manager"},
			mustNotHave:  []string{"property_owner", "tenant", "vendor"},
		},
		{
			plan: "enterprise", file: "real-estate-enterprise.yaml",
			mustHaveView: []string{"agency_owner", "agency_admin", "agency_manager", "office_manager", "finance_manager", "accountant"},
			mustNotHave:  []string{"property_owner", "tenant", "vendor"},
		},
	}

	for _, c := range cases {
		t.Run(c.plan, func(t *testing.T) {
			perms := rolePermissions(t, filepath.Join(rolesDir, c.file))
			for _, r := range c.mustHaveView {
				require.Truef(t, resolvesFinancialView(perms[r]),
					"[%s] role %q should resolve financial:view (perms=%v)", c.plan, r, perms[r])
			}
			for _, r := range c.mustNotHave {
				require.Falsef(t, resolvesFinancialView(perms[r]),
					"[%s] external role %q must NOT resolve financial:view (perms=%v)", c.plan, r, perms[r])
			}
		})
	}
}

// resolvesFinancialView mirrors the runtime matcher (unified_authorization.go): a
// permission grants financial:view when resource is financial|* and action is
// view|* (scope ignored). financial:read / financial:write / financial:read:own do
// NOT grant it; financial:* / *:* / financial:*:own do.
func resolvesFinancialView(perms []string) bool {
	for _, p := range perms {
		parts := splitPerm(p)
		res, act := parts[0], parts[1]
		if (res == "financial" || res == "*") && (act == "view" || act == "*") {
			return true
		}
	}
	return false
}

func splitPerm(slug string) [3]string {
	out := [3]string{"", "", ""}
	i := 0
	start := 0
	for j := 0; j <= len(slug) && i < 3; j++ {
		if j == len(slug) || slug[j] == ':' {
			out[i] = slug[start:j]
			i++
			start = j + 1
		}
	}
	return out
}

// rolePermissions parses a role template YAML into slug -> permission slugs.
func rolePermissions(t *testing.T, path string) map[string][]string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var tmpl struct {
		Roles []struct {
			Slug        string   `yaml:"slug"`
			Permissions []string `yaml:"permissions"`
		} `yaml:"roles"`
	}
	require.NoError(t, yaml.Unmarshal(data, &tmpl))
	out := make(map[string][]string, len(tmpl.Roles))
	for _, r := range tmpl.Roles {
		out[r.Slug] = r.Permissions
	}
	return out
}

func repoRolesDir(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	require.True(t, ok)
	// this file: internal/modules/user/application/services/ -> repo root is 5 up
	root := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", "..", "..", "..", ".."))
	dir := filepath.Join(root, "configs", "roles")
	if _, err := os.Stat(dir); err != nil {
		t.Skipf("roles dir not found at %s: %v", dir, err)
	}
	return dir
}
