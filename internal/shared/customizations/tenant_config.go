package customizations

import (
	"context"
	"encoding/json"

	sharedDomain "maagi/internal/shared/domain"
)

// tenant_config.go — the L2 (tenant) layer of the config ladder: a per-tenant override store keyed by the
// CANONICAL registry key. The L2 analogue of entity_config.go — the scope key is just the tenant id (no
// entity kind/id, no ownership registry, since the tenant is always the caller's own from the JWT). The
// store only ever moves generic maps (canonical key -> raw JSON); callers project the map into whatever
// typed value a resolver merges. Replaces the struct-tag-keyed tenant.organizations.settings blob.
// See docs/proposals/architecture/tenant-settings-l2-consolidation.md.

// TenantOverrides is one tenant's L2 override map + its current version. Empty (not an error) when the
// tenant has no overrides (no row).
type TenantOverrides struct {
	Overrides map[string]json.RawMessage
	Version   int
}

// Get returns the raw L2 override for a (possibly legacy) key and whether the tenant set it.
func (o TenantOverrides) Get(key string) (json.RawMessage, bool) {
	if o.Overrides == nil {
		return nil, false
	}
	v, ok := o.Overrides[CanonicalKey(key)]
	return v, ok
}

// TenantConfigReader reads one tenant's L2 override map. Implemented in infrastructure
// (PostgresTenantConfigStore); consumed by resolvers/handlers via dependency injection.
type TenantConfigReader interface {
	GetTenantOverrides(ctx context.Context, tenantID sharedDomain.ID) (TenantOverrides, error)
}

// TenantConfigWriter merges validated knob writes into a tenant's override map and appends a version row,
// atomically. A write whose Value is JSON null CLEARS that key (the tenant re-inherits L0→L1).
type TenantConfigWriter interface {
	ApplyTenantOverrides(ctx context.Context, tenantID sharedDomain.ID, actor *sharedDomain.ID, reason string, writes []ConfigKnobWrite) error
}

// TenantConfigStore is both halves of the L2 kv store — the shape the tenant repository depends on when
// the CFG.3 store is enabled (read for the dual-read overlay / decomposition idempotency, write for the
// dual-write). PostgresTenantConfigStore satisfies it.
type TenantConfigStore interface {
	TenantConfigReader
	TenantConfigWriter
}
