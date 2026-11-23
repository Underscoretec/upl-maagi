package processors

import (
	"context"
	"fmt"
	"strings"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/modules/import/infrastructure/resolvers"
	"maagi/internal/shared/domain"
)

// legacyEntityPrefetcher is the slice of the LegacyEntityResolver the processors need — one prefetch
// per job. Satisfied by *resolvers.PgxLegacyEntityResolver.
type legacyEntityPrefetcher interface {
	Prefetch(ctx context.Context, tenantID domain.ID) (*resolvers.LegacyEntityMaps, error)
}

// legacyLeaseResolution is the shared server-side legacy-id resolution used by the invoice-client
// importers (invoice, renter_payment_invoice, renter_opening_balance) that resolve a lease through
// InvoiceClientResolver.ResolveInvoiceClient(..., leaseIdentifier, renterCode). It prefetches the
// tenant's legacy-id → MAAGI maps once per job and turns a row's legacy ids into the MAAGI lease
// identifier string that resolver already accepts (UUID or lease number) — removing the export/bundle
// round-trip. Held as a NAMED field (not embedded) so it never shadows a processor's own `resolver`
// field. See docs/proposals/agency/bulk-import/legacy-migration/internal-legacy-id-resolution.md.
type legacyLeaseResolution struct {
	resolver legacyEntityPrefetcher
	maps     *resolvers.LegacyEntityMaps
}

// setResolver wires the prefetcher (nil-safe — nil disables legacy resolution).
func (l *legacyLeaseResolution) setResolver(r legacyEntityPrefetcher) { l.resolver = r }

// prefetch loads the tenant's legacy maps once per job. label names the importer in the duplicate
// WARN. No-op (clears maps) when no resolver is wired.
func (l *legacyLeaseResolution) prefetch(ctx context.Context, job *importDomain.ImportJob, label string) error {
	l.maps = nil
	if l.resolver == nil || job == nil {
		return nil
	}
	maps, err := l.resolver.Prefetch(ctx, job.TenantID)
	if err != nil {
		return fmt.Errorf("prefetch legacy entity maps: %w", err)
	}
	l.maps = maps
	if len(maps.Duplicates) > 0 {
		fmt.Printf("WARN: %s import — %d ambiguous legacy id(s) dropped from resolution (rows referencing them will fail): %+v\n",
			label, len(maps.Duplicates), maps.Duplicates)
	}
	return nil
}

// hasLegacyLeaseRef reports whether a row carries any legacy reference the importer can resolve a lease
// from server-side — used by the invoice-client importers' ValidateRecord so a row with only legacy ids
// (the no-bundle flow) is not rejected for lacking an explicit lease_id / renter_code. Does NOT require
// the maps to be prefetched (validation runs before PreProcess in some paths): it only reports that a
// resolvable reference is present; whether it actually resolves is decided at ProcessRecord time.
func hasLegacyLeaseRef(record map[string]string) bool {
	return strings.TrimSpace(record["legacy_lease_id"]) != "" ||
		strings.TrimSpace(record["legacy_lease_number"]) != "" ||
		(strings.TrimSpace(record["legacy_renter_id"]) != "" && strings.TrimSpace(record["legacy_unit_id"]) != "")
}

// effectiveLeaseIdentifier returns the leaseIdentifier to pass to ResolveInvoiceClient. Precedence,
// additive during the bundle→server-side transition:
//   - an explicit lease_id on the row wins (the export/bundle flow is unaffected);
//   - otherwise, if legacy refs are present (legacy_lease_id / legacy_lease_number, or
//     legacy_renter_id + legacy_unit_id), they MUST resolve — a miss is a hard error (reject),
//     never a silent fall-through that could mis-attribute to the wrong renter;
//   - when no legacy refs are present, the (blank) lease_id is returned so the caller's renter_code
//     path runs unchanged.
func (l *legacyLeaseResolution) effectiveLeaseIdentifier(record map[string]string) (string, error) {
	leaseID := strings.TrimSpace(record["lease_id"])
	if leaseID != "" || l.maps == nil {
		return leaseID, nil
	}
	legacyLeaseID := strings.TrimSpace(record["legacy_lease_id"])
	legacyLeaseNumber := strings.TrimSpace(record["legacy_lease_number"])
	legacyRenterID := strings.TrimSpace(record["legacy_renter_id"])
	legacyUnitID := strings.TrimSpace(record["legacy_unit_id"])
	if legacyLeaseID == "" && legacyLeaseNumber == "" && (legacyRenterID == "" || legacyUnitID == "") {
		return leaseID, nil // no legacy refs — unchanged behaviour
	}
	id, ok := l.maps.ResolveLease(legacyLeaseID, legacyLeaseNumber, legacyRenterID, legacyUnitID)
	if !ok {
		return "", fmt.Errorf("legacy ids did not resolve to a lease (legacy_lease_id=%q legacy_lease_number=%q legacy_renter_id=%q legacy_unit_id=%q)",
			legacyLeaseID, legacyLeaseNumber, legacyRenterID, legacyUnitID)
	}
	return id.String(), nil
}
