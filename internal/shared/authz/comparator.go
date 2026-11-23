package authz

import (
	"fmt"

	"github.com/casbin/casbin/v2"

	authsvc "maagi/internal/modules/auth/application/services"
)

// Comparator runs the two authorization engines side by side and reports where
// they disagree. It is the Phase 0 shadow mechanism: it never enforces and never
// mutates anything — it only computes (currentDecision, casbinDecision) pairs.
//
// The CURRENT decision is computed with the real production types
// (authsvc.CachedPermissions / FlatPermission and the same HasPermission +
// platform-admin + tenant-isolation logic that
// UnifiedAuthorizationService.evaluateCachedPermissions runs), so the oracle is
// the live code path, not a re-implementation.
type Comparator struct {
	enforcer *casbin.SyncedEnforcer

	// permsByRole holds each role's flattened FlatPermission list (current-oracle
	// input, derived from the same catalog Casbin was loaded from).
	permsByRole map[string][]authsvc.FlatPermission
	// domainByRole holds each role's domain (tenant UUID or "*").
	domainByRole map[string]string
}

// NewComparator builds a Comparator from a flattened catalog. It constructs the
// Casbin enforcer, loads the policies, and indexes the same catalog for the
// current-decision oracle so both engines see identical inputs.
func NewComparator(policies []RolePolicy) (*Comparator, error) {
	e, err := NewEnforcer()
	if err != nil {
		return nil, err
	}
	if err := LoadRolePolicies(e, policies); err != nil {
		return nil, err
	}

	permsByRole := make(map[string][]authsvc.FlatPermission, len(policies))
	domainByRole := make(map[string]string, len(policies))
	for _, rp := range policies {
		dom := rp.Domain
		if dom == "" {
			dom = GlobalDomain
		}
		domainByRole[rp.RoleSlug] = dom

		flat := make([]authsvc.FlatPermission, 0, len(rp.PermissionSlugs))
		for _, slug := range rp.PermissionSlugs {
			resource, action, scope := splitSlug(slug)
			if resource == "" {
				continue
			}
			flat = append(flat, authsvc.FlatPermission{Resource: resource, Action: action, Scope: scope})
		}
		permsByRole[rp.RoleSlug] = flat
	}

	return &Comparator{enforcer: e, permsByRole: permsByRole, domainByRole: domainByRole}, nil
}

// Decide returns the current-authz decision and the Casbin decision for a user
// holding userRoles, making a (resource, action, scope) request in tenantID.
// Phase 0 only compares them — neither result is enforced.
func (c *Comparator) Decide(userRoles []string, resource, action, scope, tenantID string) (current bool, casbin bool) {
	return c.currentDecision(userRoles, resource, action, tenantID), c.casbinDecision(userRoles, resource, action, scope, tenantID)
}

// currentDecision reproduces evaluateCachedPermissions
// (unified_authorization.go:289-321) at the role level:
//  1. platform-admin short-circuit -> allow everything
//  2. tenant isolation -> non-admin whose tenant != request tenant is denied
//  3. RBAC via CachedPermissions.HasPermission (resource/action, scope ignored)
//
// Tenant-policy overrides (step 2 in the live code) are intentionally out of
// scope for Phase 0 — they are not part of the role/permission catalog.
func (c *Comparator) currentDecision(userRoles []string, resource, action, tenantID string) bool {
	// 1. Platform admin: system-tenant superuser -> allowed everything.
	for _, r := range userRoles {
		if IsSuperuserRole(r) {
			return true
		}
	}

	// 2. Tenant isolation. A user's tenant is the domain of its tenant-scoped
	// roles. If that differs from the request tenant, the live oracle denies
	// (tenant_mismatch) before consulting permissions.
	userTenant := c.userTenant(userRoles)
	if tenantID != "" && userTenant != "" && userTenant != GlobalDomain && userTenant != tenantID {
		return false
	}

	// 3. Standard RBAC — the real production wildcard-matching code.
	var perms []authsvc.FlatPermission
	for _, r := range userRoles {
		perms = append(perms, c.permsByRole[r]...)
	}
	cached := &authsvc.CachedPermissions{Permissions: perms}
	return cached.HasPermission(resource, action)
}

// casbinDecision ORs Enforce over the user's roles. Casbin's matcher enforces
// the tenant domain itself (p.dom == r.dom || p.dom == "*").
func (c *Comparator) casbinDecision(userRoles []string, resource, action, scope, tenantID string) bool {
	dom := tenantID
	if dom == "" {
		dom = GlobalDomain
	}
	for _, r := range userRoles {
		ok, err := c.enforcer.Enforce(r, dom, resource, action, scope)
		if err == nil && ok {
			return true
		}
	}
	return false
}

// userTenant returns the domain shared by the user's non-global roles, or "*"
// if the user only holds global/system roles.
func (c *Comparator) userTenant(userRoles []string) string {
	for _, r := range userRoles {
		if dom, ok := c.domainByRole[r]; ok && dom != GlobalDomain {
			return dom
		}
	}
	return GlobalDomain
}

// Divergence records a single request where the two engines disagreed.
type Divergence struct {
	Roles    []string
	Resource string
	Action   string
	Scope    string
	TenantID string
	Current  bool
	Casbin   bool
}

func (d Divergence) String() string {
	return fmt.Sprintf("roles=%v %s:%s scope=%q dom=%s current=%v casbin=%v",
		d.Roles, d.Resource, d.Action, d.Scope, d.TenantID, d.Current, d.Casbin)
}
