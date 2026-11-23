// Package resolvers — server-side legacy-id resolution for the legacy re-import.
//
// LegacyEntityResolver maps a legacy source id (as it appears in an uploaded file) to the MAAGI entity id
// for the current tenant, via the entity `metadata` JSONB the combo import stamps. This removes the
// export/bundle round-trip the transform used to need — see
// docs/proposals/agency/bulk-import/legacy-migration/internal-legacy-id-resolution.md.
//
// Resolution is PREFETCH-based: one pass per tenant loads every legacy_* → MAAGI-id mapping into memory
// (tenants are bounded — hundreds of leases), so per-row resolution is a map hit, not a query. Duplicate
// legacy ids within a tenant+kind are REJECTED (dropped from the map) and REPORTED, never silently
// resolved to one candidate (product decision).
package resolvers

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// LegacyDuplicate reports a legacy id that appeared more than once within a tenant+kind (so it was dropped
// from the resolution map and any row referencing it fails as ambiguous).
type LegacyDuplicate struct {
	Kind     string // "renter" | "property" | "owner" | "lease_id" | "lease_number" | "lease_renter_unit"
	LegacyID string
	Count    int
}

// LegacyEntityMaps is one tenant's resolved legacy → MAAGI-id lookups, built by Prefetch. All maps exclude
// ambiguous keys (reported in Duplicates). Nil-safe lookups via the Resolve* helpers.
type LegacyEntityMaps struct {
	RenterByLegacyID    map[string]domain.ID
	PropertyByLegacyID  map[string]domain.ID
	OwnerByLegacyID     map[string]domain.ID
	LeaseByLegacyID     map[string]domain.ID
	LeaseByLegacyNumber map[string]domain.ID
	// LeaseByRenterUnit keys on legacyRenterID+"\x1f"+legacyUnitID — the KCRA triangulation path, since
	// leases carry legacy_unit_id but the legacy_renter_id lives on the renter and legacy_lease_id is empty.
	LeaseByRenterUnit map[string]domain.ID
	// RepresentativePropertyByLegacyOwnerID maps a legacy owner id → one deterministic representative
	// property of that owner. Owner disbursements are owner-level statements with NO property in the
	// source; the bundle flow attributed each to the owner's first property in the export, and this
	// mirrors that server-side (deterministic by property created_at, id) so the per-(property,owner,date)
	// idempotency key stays stable. Not an ambiguity even for multi-property owners — any stable choice
	// serves the owner-level payout.
	RepresentativePropertyByLegacyOwnerID map[string]domain.ID
	Duplicates                            []LegacyDuplicate
}

func leaseRenterUnitKey(legacyRenterID, legacyUnitID string) string {
	return legacyRenterID + "\x1f" + legacyUnitID
}

// ResolveRenter returns the MAAGI renter id for a legacy renter id (ok=false when absent/ambiguous).
func (m *LegacyEntityMaps) ResolveRenter(legacyID string) (domain.ID, bool) {
	return lookup(m.RenterByLegacyID, legacyID)
}

// ResolveProperty returns the MAAGI property id for a legacy property id.
func (m *LegacyEntityMaps) ResolveProperty(legacyID string) (domain.ID, bool) {
	return lookup(m.PropertyByLegacyID, legacyID)
}

// ResolveOwner returns the MAAGI owner id for a legacy owner id.
func (m *LegacyEntityMaps) ResolveOwner(legacyID string) (domain.ID, bool) {
	return lookup(m.OwnerByLegacyID, legacyID)
}

// ResolveOwnerRepresentativeProperty returns a deterministic representative property of the owner
// identified by a legacy owner id — used by owner disbursements, which are owner-level and carry no
// property in the source. ok=false when the owner has no property.
func (m *LegacyEntityMaps) ResolveOwnerRepresentativeProperty(legacyOwnerID string) (domain.ID, bool) {
	return lookup(m.RepresentativePropertyByLegacyOwnerID, legacyOwnerID)
}

// ResolveLease resolves a lease, preferring the direct legacy_lease_id, then legacy_lease_number, then the
// (legacy_renter_id, legacy_unit_id) triangulation. Any id may be empty; the first that resolves wins.
func (m *LegacyEntityMaps) ResolveLease(legacyLeaseID, legacyLeaseNumber, legacyRenterID, legacyUnitID string) (domain.ID, bool) {
	if id, ok := lookup(m.LeaseByLegacyID, legacyLeaseID); ok {
		return id, true
	}
	if id, ok := lookup(m.LeaseByLegacyNumber, legacyLeaseNumber); ok {
		return id, true
	}
	if legacyRenterID != "" && legacyUnitID != "" {
		return lookup(m.LeaseByRenterUnit, leaseRenterUnitKey(legacyRenterID, legacyUnitID))
	}
	return domain.ID{}, false
}

func lookup(m map[string]domain.ID, key string) (domain.ID, bool) {
	if m == nil || key == "" {
		return domain.ID{}, false
	}
	id, ok := m[key]
	return id, ok
}

// PgxLegacyEntityResolver builds LegacyEntityMaps from the RLS-fenced pilot pool.
type PgxLegacyEntityResolver struct {
	pool *pgxpool.Pool
}

// NewPgxLegacyEntityResolver constructs the resolver over the pilot pgx pool.
func NewPgxLegacyEntityResolver(pool *pgxpool.Pool) *PgxLegacyEntityResolver {
	return &PgxLegacyEntityResolver{pool: pool}
}

// Prefetch loads all of the tenant's legacy → MAAGI-id mappings in one tenant tx (RLS-scoped). Ambiguous
// legacy ids are dropped and reported in Duplicates (reject + report).
func (r *PgxLegacyEntityResolver) Prefetch(ctx context.Context, tenantID domain.ID) (*LegacyEntityMaps, error) {
	if r == nil || r.pool == nil {
		return nil, fmt.Errorf("legacy resolver: nil pool")
	}
	maps := &LegacyEntityMaps{
		RenterByLegacyID:                      map[string]domain.ID{},
		PropertyByLegacyID:                    map[string]domain.ID{},
		OwnerByLegacyID:                       map[string]domain.ID{},
		LeaseByLegacyID:                       map[string]domain.ID{},
		LeaseByLegacyNumber:                   map[string]domain.ID{},
		LeaseByRenterUnit:                     map[string]domain.ID{},
		RepresentativePropertyByLegacyOwnerID: map[string]domain.ID{},
	}
	// Transient counts so a 2nd occurrence can both remove the entry AND record the duplicate once.
	seen := map[string]int{}
	add := func(dst map[string]domain.ID, kind, legacy, idStr string) error {
		if legacy == "" {
			return nil
		}
		dkey := kind + "\x1f" + legacy
		seen[dkey]++
		if seen[dkey] > 1 {
			delete(dst, legacy) // ambiguous — drop so referencing rows fail, not silently resolve
			if seen[dkey] == 2 {
				maps.Duplicates = append(maps.Duplicates, LegacyDuplicate{Kind: kind, LegacyID: legacy, Count: seen[dkey]})
			} else {
				for i := range maps.Duplicates {
					if maps.Duplicates[i].Kind == kind && maps.Duplicates[i].LegacyID == legacy {
						maps.Duplicates[i].Count = seen[dkey]
					}
				}
			}
			return nil
		}
		id, err := domain.ParseID(idStr)
		if err != nil {
			return fmt.Errorf("parse %s id %q: %w", kind, idStr, err)
		}
		dst[legacy] = id
		return nil
	}

	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			// Renters
			if err := scanLegacy(ctx, tx,
				`SELECT id::text, metadata->>'legacy_renter_id' FROM rental.renters WHERE metadata ? 'legacy_renter_id'`,
				func(idStr, legacy string) error { return add(maps.RenterByLegacyID, "renter", legacy, idStr) }); err != nil {
				return err
			}
			// Properties
			if err := scanLegacy(ctx, tx,
				`SELECT id::text, import_metadata->>'legacy_property_id' FROM property.properties WHERE import_metadata ? 'legacy_property_id'`,
				func(idStr, legacy string) error { return add(maps.PropertyByLegacyID, "property", legacy, idStr) }); err != nil {
				return err
			}
			// Owners
			if err := scanLegacy(ctx, tx,
				`SELECT id::text, metadata->>'legacy_owner_id' FROM owner.owners WHERE metadata ? 'legacy_owner_id'`,
				func(idStr, legacy string) error { return add(maps.OwnerByLegacyID, "owner", legacy, idStr) }); err != nil {
				return err
			}
			// Leases by direct legacy_lease_id / legacy_lease_number
			if err := scanLegacy(ctx, tx,
				`SELECT id::text, metadata->>'legacy_lease_id' FROM rental.leases WHERE metadata ? 'legacy_lease_id'`,
				func(idStr, legacy string) error { return add(maps.LeaseByLegacyID, "lease_id", legacy, idStr) }); err != nil {
				return err
			}
			if err := scanLegacy(ctx, tx,
				`SELECT id::text, metadata->>'legacy_lease_number' FROM rental.leases WHERE metadata ? 'legacy_lease_number'`,
				func(idStr, legacy string) error { return add(maps.LeaseByLegacyNumber, "lease_number", legacy, idStr) }); err != nil {
				return err
			}
			// Owner representative property (for owner disbursements — owner-level, no property in source).
			// DISTINCT ON picks one deterministic property per legacy owner id (by created_at, id), mirroring
			// the bundle's "first property in export" attribution; no dup handling needed.
			if err := scanLegacy(ctx, tx,
				`SELECT DISTINCT ON (o.metadata->>'legacy_owner_id')
				        p.id::text, o.metadata->>'legacy_owner_id'
				 FROM owner.owners o
				 JOIN property.properties p ON p.owner_id = o.id
				 WHERE o.metadata ? 'legacy_owner_id'
				 ORDER BY o.metadata->>'legacy_owner_id', p.created_at, p.id`,
				func(idStr, legacy string) error {
					if legacy == "" {
						return nil
					}
					id, perr := domain.ParseID(idStr)
					if perr != nil {
						return fmt.Errorf("parse representative property id %q: %w", idStr, perr)
					}
					maps.RepresentativePropertyByLegacyOwnerID[legacy] = id
					return nil
				}); err != nil {
				return err
			}

			// Leases by (renter legacy id, lease legacy unit id) triangulation — prefer the active lease so a
			// renter's terminated + active lease on the same unit resolves to the live one.
			return legacyLeaseTriangulate(ctx, tx, maps, add)
		})
	if err != nil {
		return nil, fmt.Errorf("prefetch legacy maps: %w", err)
	}
	return maps, nil
}

// legacyLeaseTriangulate builds LeaseByRenterUnit from (renter.legacy_renter_id, lease.legacy_unit_id),
// preferring an active lease; a (renter,unit) with >1 active lease is ambiguous (reject + report).
func legacyLeaseTriangulate(ctx context.Context, tx pgx.Tx, maps *LegacyEntityMaps, add func(map[string]domain.ID, string, string, string) error) error {
	// Order active-first so the first row for a (renter,unit) is the active lease when one exists; a status
	// rank keeps the preference deterministic.
	rows, err := tx.Query(ctx, `
		SELECT l.id::text,
		       r.metadata->>'legacy_renter_id' AS legacy_renter_id,
		       l.metadata->>'legacy_unit_id'   AS legacy_unit_id,
		       (l.status = 'active') AS is_active
		FROM rental.leases l
		JOIN rental.renters r ON r.id = l.renter_id
		WHERE l.metadata ? 'legacy_unit_id' AND r.metadata ? 'legacy_renter_id'
		ORDER BY (l.status = 'active') DESC, l.created_at DESC`)
	if err != nil {
		return err
	}
	defer rows.Close()

	// Track the chosen lease per key + whether it was active, so a 2nd ACTIVE collision is a real ambiguity
	// while a later non-active lease for an already-chosen key is simply ignored (not a duplicate).
	chosenActive := map[string]bool{}
	for rows.Next() {
		var idStr, legacyRenter, legacyUnit string
		var isActive bool
		if err := rows.Scan(&idStr, &legacyRenter, &legacyUnit, &isActive); err != nil {
			return err
		}
		if legacyRenter == "" || legacyUnit == "" {
			continue
		}
		key := leaseRenterUnitKey(legacyRenter, legacyUnit)
		if _, already := maps.LeaseByRenterUnit[key]; already {
			// Already chosen. Only an additional ACTIVE lease for the same key is a true ambiguity.
			if isActive && chosenActive[key] {
				if err := add(maps.LeaseByRenterUnit, "lease_renter_unit", key, idStr); err != nil {
					return err
				}
			}
			continue
		}
		if err := add(maps.LeaseByRenterUnit, "lease_renter_unit", key, idStr); err != nil {
			return err
		}
		chosenActive[key] = isActive
	}
	return rows.Err()
}

func scanLegacy(ctx context.Context, tx pgx.Tx, sql string, onRow func(idStr, legacy string) error) error {
	rows, err := tx.Query(ctx, sql)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var idStr, legacy string
		if err := rows.Scan(&idStr, &legacy); err != nil {
			return err
		}
		if err := onRow(idStr, legacy); err != nil {
			return err
		}
	}
	return rows.Err()
}
