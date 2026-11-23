package customizations

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"

	sharedDomain "maagi/internal/shared/domain"
)

// entity_config.go — the L3 (entity) layer of the config ladder: a centralized, entity-generic override
// store. One mechanism for per-entity overrides across ALL entity kinds (lease, property, owner, …),
// mirroring how the registry centralizes key definitions and scope centralizes governance. The store
// only ever moves generic maps (canonical key -> raw JSON); per-domain projectors turn a map into the
// typed struct a given resolver merges. See docs/proposals/architecture/l3-entity-config-generic-override-map.md.

// Entity kinds — the allowlist of entity_type values the store accepts. Adding a kind is a one-line
// constant here (no schema change); the write boundary rejects anything not listed.
const (
	EntityKindLease    = "lease"
	EntityKindProperty = "property"
	EntityKindOwner    = "owner"
	EntityKindUnit     = "unit"
)

// DefaultEntityKind is the kind an Entity-scoped key applies to when its scope declares no explicit
// EntityKinds — today everything Entity-scoped is lease-level (billing).
const DefaultEntityKind = EntityKindLease

// knownEntityKinds is the accepted set; KnownEntityKind guards the write boundary.
var knownEntityKinds = map[string]bool{
	EntityKindLease:    true,
	EntityKindProperty: true,
	EntityKindOwner:    true,
	EntityKindUnit:     true,
}

// KnownEntityKind reports whether kind is an accepted entity_type.
func KnownEntityKind(kind string) bool { return knownEntityKinds[kind] }

// EntityRef identifies one entity's override row: its tenant, kind, and id.
type EntityRef struct {
	TenantID sharedDomain.ID
	Type     string
	ID       sharedDomain.ID
}

// EntityOverrides is one entity's L3 override map + its current version. Empty (not an error) when the
// entity has no overrides.
type EntityOverrides struct {
	Overrides map[string]json.RawMessage
	Version   int
}

// Get returns the raw L3 override for a (possibly legacy) key and whether the entity set it.
func (o EntityOverrides) Get(key string) (json.RawMessage, bool) {
	if o.Overrides == nil {
		return nil, false
	}
	v, ok := o.Overrides[CanonicalKey(key)]
	return v, ok
}

// EntityConfigReader reads one entity's L3 override map. Implemented in infrastructure
// (PostgresEntityConfigStore); consumed by any domain's resolver via dependency injection.
type EntityConfigReader interface {
	GetEntityOverrides(ctx context.Context, ref EntityRef) (EntityOverrides, error)
}

// EntityConfigWriter merges validated knob writes into an entity's override map and appends a version
// row, atomically. A write whose Value is JSON null CLEARS that key (the entity re-inherits).
type EntityConfigWriter interface {
	ApplyEntityOverrides(ctx context.Context, ref EntityRef, actor *sharedDomain.ID, reason string, writes []ConfigKnobWrite) error
}

// ConfigKnobWrite is one validated knob change for an entity (or tenant) config write: the canonical key
// + its raw JSON value. A nil/`null` Value clears the override.
type ConfigKnobWrite struct {
	Key   string
	Value json.RawMessage
}

// MergeOverrides applies writes onto a copy of base and returns the result. A write with a nil or JSON
// `null` value removes the key (clear → inherit); any other value sets it. Keys are canonicalized. Pure.
func MergeOverrides(base map[string]json.RawMessage, writes []ConfigKnobWrite) map[string]json.RawMessage {
	out := make(map[string]json.RawMessage, len(base)+len(writes))
	for k, v := range base {
		out[k] = v
	}
	for _, w := range writes {
		key := CanonicalKey(w.Key)
		if isJSONNull(w.Value) {
			delete(out, key)
			continue
		}
		out[key] = w.Value
	}
	return out
}

func isJSONNull(v json.RawMessage) bool {
	t := bytes.TrimSpace(v)
	return len(t) == 0 || string(t) == "null"
}

// ─── EntityOwnership registry ──────────────────────────────────────────────────
//
// Authorizing an entity read/write at the generic /config boundary needs, for ANY kind, "does entity
// (type,id) belong to the caller's tenant?". The caller's tenant is always known (JWT), so the check is a
// tenant-scoped (RLS) existence read — no cross-tenant lookup. Kinds register their check here at
// bootstrap; the boundary looks it up, keeping the generic API kind-agnostic.

// EntityExistsFunc reports whether entity id exists within tenantID's scope — an RLS-scoped read that
// doubles as the ownership/authorization check (a foreign or absent id → false).
type EntityExistsFunc func(ctx context.Context, tenantID, id sharedDomain.ID) (bool, error)

// EntityOwnership maps entity_type -> its existence/ownership check. Safe for concurrent use.
type EntityOwnership struct {
	mu    sync.RWMutex
	kinds map[string]EntityExistsFunc
}

// NewEntityOwnership builds an empty ownership registry.
func NewEntityOwnership() *EntityOwnership {
	return &EntityOwnership{kinds: map[string]EntityExistsFunc{}}
}

// Register wires the existence check for one entity kind (idempotent; last write wins). Panics on an
// unknown kind so a typo fails loudly at bootstrap rather than silently never authorizing.
func (r *EntityOwnership) Register(kind string, fn EntityExistsFunc) {
	if !KnownEntityKind(kind) {
		panic(fmt.Sprintf("EntityOwnership.Register: unknown entity kind %q", kind))
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.kinds[kind] = fn
}

// Registered reports the kinds that have a check, sorted — for diagnostics.
func (r *EntityOwnership) Registered() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.kinds))
	for k := range r.kinds {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Exists reports whether entity (kind, id) belongs to tenantID. known=false when the kind has no
// registered check (the boundary should then refuse the kind rather than assume ownership).
func (r *EntityOwnership) Exists(ctx context.Context, kind string, tenantID, id sharedDomain.ID) (exists bool, known bool, err error) {
	r.mu.RLock()
	fn, has := r.kinds[kind]
	r.mu.RUnlock()
	if !has {
		return false, false, nil
	}
	ok, err := fn(ctx, tenantID, id)
	return ok, true, err
}
