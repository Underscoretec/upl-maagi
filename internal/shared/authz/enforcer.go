package authz

import (
	_ "embed"
	"fmt"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
)

//go:embed model.conf
var modelConf string

// NewEnforcer builds an in-memory Casbin enforcer from the embedded MAAGI model
// and registers the scopeMatch function. It has NO persistence adapter — the
// caller loads policies with LoadRolePolicies. Phase 0 never mutates the DB
// through Casbin, so an in-memory enforcer is exactly what we want.
//
// It returns a *SyncedEnforcer (Phase 2.1) whose Enforce takes an internal
// RLock, so the request-path enforcement decision (Shadow.Decide) is safe under
// concurrent calls without the caller serialising them. Policy loads at startup
// are single-threaded, so the locked AddPolicy/BuildRoleLinks are equally fine.
func NewEnforcer() (*casbin.SyncedEnforcer, error) {
	m, err := model.NewModelFromString(modelConf)
	if err != nil {
		return nil, fmt.Errorf("authz: parse casbin model: %w", err)
	}
	e, err := casbin.NewSyncedEnforcer(m)
	if err != nil {
		return nil, fmt.Errorf("authz: build casbin enforcer: %w", err)
	}
	// scopeMatch is referenced by the matcher; it must be registered before any
	// Enforce call. Phase 0 keeps scope non-deciding (see scopeMatch below).
	e.AddFunction("scopeMatch", scopeMatchFunc)
	e.EnableAutoBuildRoleLinks(true)
	return e, nil
}

// LoadRolePolicies materialises the flattened catalog into the enforcer:
//   - one `p` line per (role, domain, resource, action, scope) grant
//   - superuser roles get a synthetic `p, <slug>, *, *, *, "", allow` line so
//     they are allowed everything cross-tenant (mirrors the platform-admin
//     short-circuit in evaluateCachedPermissions)
//   - one `g` line per role that declares a ParentSlug (hierarchy inheritance)
//
// It rebuilds role links once at the end.
func LoadRolePolicies(e *casbin.SyncedEnforcer, policies []RolePolicy) error {
	for _, rp := range policies {
		if IsSuperuserRole(rp.RoleSlug) {
			// Cross-tenant allow-all. Domain "*" matches any request domain.
			if _, err := e.AddPolicy(rp.RoleSlug, GlobalDomain, "*", "*", "", effectAllow); err != nil {
				return fmt.Errorf("authz: add superuser policy for %q: %w", rp.RoleSlug, err)
			}
		}

		dom := rp.Domain
		if dom == "" {
			dom = GlobalDomain
		}

		for _, slug := range rp.PermissionSlugs {
			resource, action, scope := splitSlug(slug)
			if resource == "" {
				continue
			}
			if _, err := e.AddPolicy(rp.RoleSlug, dom, resource, action, scope, effectAllow); err != nil {
				return fmt.Errorf("authz: add policy %q for role %q: %w", slug, rp.RoleSlug, err)
			}
		}

		if rp.ParentSlug != "" {
			if _, err := e.AddGroupingPolicy(rp.RoleSlug, rp.ParentSlug); err != nil {
				return fmt.Errorf("authz: add hierarchy %s->%s: %w", rp.RoleSlug, rp.ParentSlug, err)
			}
		}
	}

	if err := e.BuildRoleLinks(); err != nil {
		return fmt.Errorf("authz: build role links: %w", err)
	}
	return nil
}

// scopeMatchFunc implements the model's scopeMatch(reqScope, polScope).
//
// Phase 0 is deliberately NON-DECIDING on scope, because the current oracle
// (CachedPermissions.HasPermission) ignores scope entirely. The function
// returns true whenever the request does not pin a scope (reqScope == ""), or
// the policy is unscoped/wildcard, or the two match exactly. The parity gate
// always calls with reqScope == "", so scope never changes a Phase 0 decision —
// but the column and the matcher hook are in place for a later phase to turn on.
func scopeMatchFunc(args ...interface{}) (interface{}, error) {
	reqScope, _ := args[0].(string)
	polScope, _ := args[1].(string)
	if reqScope == "" || polScope == "" || polScope == "*" || reqScope == "*" {
		return true, nil
	}
	return reqScope == polScope, nil
}
