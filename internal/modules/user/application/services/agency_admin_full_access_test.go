package services

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestAgencyOwnerAndAdminHaveFullAccessInEveryPlan: the agency owner and the
// agency admin hold *:* in every plan's role template. The plan limits an
// agency's features (plan modules), not its admin's rights; without *:* a
// Starter or Professional owner was refused every route their explicit grants
// did not cover (owner statements, gated on agency_financials:view).
//
// Both template sources are checked: configs/roles/*.yaml (still read as the
// provisioning fallback) and configs/reference/role_catalog.json (the seed of
// the DB catalog provisioning reads).
func TestAgencyOwnerAndAdminHaveFullAccessInEveryPlan(t *testing.T) {
	rolesDir := repoRolesDir(t)
	plans := []string{"starter", "professional", "enterprise"}
	admins := []string{"agency_owner", "agency_admin"}

	for _, plan := range plans {
		perms := rolePermissions(t, filepath.Join(rolesDir, "real-estate-"+plan+".yaml"))
		for _, role := range admins {
			require.Containsf(t, perms[role], "*:*", "real-estate-%s.yaml: %s must hold *:*", plan, role)
		}
	}

	data, err := os.ReadFile(filepath.Join(rolesDir, "..", "reference", "role_catalog.json"))
	require.NoError(t, err)
	var catalogs []struct {
		PlanType string `json:"plan_type"`
		Roles    []struct {
			Slug        string `json:"slug"`
			Permissions []struct {
				PermissionSlug string `json:"permission_slug"`
				Denied         bool   `json:"denied"`
			} `json:"permissions"`
		} `json:"roles"`
	}
	require.NoError(t, json.Unmarshal(data, &catalogs))

	seen := map[string]bool{}
	for _, c := range catalogs {
		seen[c.PlanType] = true
		for _, r := range c.Roles {
			if !slices.Contains(admins, r.Slug) {
				continue
			}
			full := slices.ContainsFunc(r.Permissions, func(p struct {
				PermissionSlug string `json:"permission_slug"`
				Denied         bool   `json:"denied"`
			}) bool {
				return p.PermissionSlug == "*:*" && !p.Denied
			})
			require.Truef(t, full, "role_catalog.json %s: %s must hold *:*", c.PlanType, r.Slug)
		}
	}
	for _, plan := range plans {
		require.Truef(t, seen[plan], "role_catalog.json has no %s catalog", plan)
	}
}
