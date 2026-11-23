// Package authz contains the Phase 0 (shadow / non-enforcing) Casbin adoption
// scaffolding for MAAGI. It builds a Casbin enforcer from the existing
// role/permission catalog and proves — via the parity test — that Casbin's
// decisions match the current hand-rolled RBAC layer for the seeded roles.
//
// Nothing in this package is wired into request-path middleware. It exists so
// the Phase 0 go/no-go gate can be run. See
// docs/proposals/architecture/authz/casbin-phase0-progress.md.
package authz

import "strings"

// GlobalDomain is the Casbin domain used for system-wide / cross-tenant policies
// (roles whose tenant_id is NULL). It matches any request domain via the
// `p.dom == "*"` clause in the matcher.
const GlobalDomain = "*"

// effectAllow is the only effect emitted in Phase 0 (the current catalog has no
// role-level deny; deny lives only in tenant policy overrides, out of scope
// here). The column exists so the model can grow a deny axis later.
const effectAllow = "allow"

// superuserSlugs are the role slugs the current authorization layer treats as a
// platform administrator, i.e. allowed everything cross-tenant. Mirrors
// UnifiedAuthorizationService.isPlatformAdminUser
// (unified_authorization.go:325-347). platform_admin and system_admin (and
// their *_administrator spellings) are synonymous.
var superuserSlugs = map[string]bool{
	"platform_admin":         true,
	"platform_administrator": true,
	"system_admin":           true,
	"system_administrator":   true,
}

// IsSuperuserRole reports whether a role slug is a platform-admin superuser.
func IsSuperuserRole(slug string) bool { return superuserSlugs[slug] }

// scopeQualifiers is the closed set of slug segment-3 tokens that denote a data
// SCOPE (as opposed to an action qualifier like ":clear" or a team/finance
// facet). Only these are lifted into the Casbin scope column; anything else in
// segment 3 is dropped, exactly as Permission.AfterFind drops it.
var scopeQualifiers = map[string]bool{
	"own":      true,
	"region":   true,
	"office":   true,
	"assigned": true,
}

// splitSlug derives (resource, action, scope) from a permission slug in a way
// that is faithful to the LIVE decision path.
//
// The current oracle reads resource/action via Permission.AfterFind
// (internal/modules/user/domain/role.go:293-302), which takes ONLY segment 0
// and segment 1 and ignores everything after — and CachedPermissions.HasPermission
// then decides on (resource, action) alone, never on scope.
//
// So for parity we must NOT adopt the proposal's taxonomy-aware splitSlug that
// folds segment 3 into a compound action (e.g. "payment:clear"): that would
// make Casbin see act="payment:clear" while the live oracle sees act="payment",
// producing a divergence. We therefore keep action = segment 1 and only lift a
// recognised scope qualifier into the (non-deciding) scope column.
//
//	splitSlug("financial:read")       -> ("financial", "read",    "")
//	splitSlug("properties:read:own")  -> ("properties","read",    "own")
//	splitSlug("lease:payment:clear")  -> ("lease",     "payment", "")   // ":clear" dropped, as AfterFind does
//	splitSlug("*:*")                  -> ("*",         "*",       "")
func splitSlug(slug string) (resource, action, scope string) {
	parts := strings.Split(slug, ":")
	if len(parts) >= 1 {
		resource = parts[0]
	}
	if len(parts) >= 2 {
		action = parts[1]
	}
	if len(parts) >= 3 && scopeQualifiers[parts[2]] {
		scope = parts[2]
	}
	return resource, action, scope
}

// RolePolicy is the flattened catalog entry for a single role: its slug, the
// domain it lives in ("*" for system/global roles), and the set of permission
// slugs it effectively holds (already flattened over parent_role_id by whatever
// CatalogLoader produced it).
type RolePolicy struct {
	RoleSlug string
	// Domain is the tenant UUID string, or GlobalDomain ("*") for system roles.
	Domain string
	// ParentSlug is the parent role slug for hierarchy, or "" if none. When set,
	// a g (grouping) line child->parent is emitted so the child inherits the
	// parent's policies. For catalogs whose permissions are already flattened
	// (e.g. app.list_role_permissions output, or the seed YAML) this is left
	// empty and inheritance is a no-op.
	ParentSlug string
	// PermissionSlugs is the role's effective permission slugs.
	PermissionSlugs []string
}

// CatalogLoader loads the flattened role->permission catalog from some source
// (the seed YAML templates, or the live DB via app.list_role_permissions).
type CatalogLoader interface {
	Load() ([]RolePolicy, error)
}
