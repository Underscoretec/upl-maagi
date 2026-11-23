package services

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSensitivePermissionGrantMapping guards the permission side of the Phase-1
// authz fixes: external roles must never hold the permissions that gate bulk
// imports or role administration, and agency owner/admin must hold bulk_import.
// Together with the middleware enforcement test (RequirePermission), this proves
// external roles (property owners/renters/vendors) cannot reach /api/v1/imports or
// the role write/assignment endpoints.
func TestSensitivePermissionGrantMapping(t *testing.T) {
	rolesDir := repoRolesDir(t)
	files := []string{"real-estate-starter.yaml", "real-estate-professional.yaml", "real-estate-enterprise.yaml"}
	external := []string{"property_owner", "tenant", "vendor"}

	for _, f := range files {
		t.Run(f, func(t *testing.T) {
			perms := rolePermissions(t, filepath.Join(rolesDir, f))

			// External roles must NOT resolve tenant:bulk_import or role admin.
			for _, r := range external {
				if _, ok := perms[r]; !ok {
					continue // role not in this plan
				}
				require.Falsef(t, resolves(perms[r], "tenant", "bulk_import"),
					"external role %q must NOT hold tenant:bulk_import (perms=%v)", r, perms[r])
				require.Falsef(t, resolves(perms[r], "roles", "create"),
					"external role %q must NOT hold roles:create", r)
				require.Falsef(t, resolves(perms[r], "roles", "assign"),
					"external role %q must NOT hold roles:assign", r)
			}

			// Agency owner/admin must hold bulk_import (imports gate) — they run imports.
			for _, r := range []string{"agency_owner", "agency_admin"} {
				require.Truef(t, resolves(perms[r], "tenant", "bulk_import"),
					"%q should hold tenant:bulk_import (perms=%v)", r, perms[r])
			}
		})
	}
}

// resolves mirrors the runtime matcher (resource==req||"*" && action==req||"*"),
// scope ignored — same semantics as resolvesFinancialView.
func resolves(perms []string, resource, action string) bool {
	for _, p := range perms {
		parts := splitPerm(p)
		if (parts[0] == resource || parts[0] == "*") && (parts[1] == action || parts[1] == "*") {
			return true
		}
	}
	return false
}
