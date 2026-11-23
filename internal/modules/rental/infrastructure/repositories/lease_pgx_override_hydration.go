package repositories

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
)

// lease_pgx_override_hydration.go — the L3 (entity) config reader for leases, post CFG.C3.5.
//
// A lease's payment-profile override lives SOLELY in the centralized store (config.entity_configs) — the
// rental.leases.settings JSONB column was dropped by C3.5. This helper hydrates the store's override map
// onto each read lease's l.Settings.PaymentProfile; it always runs (there is no column fallback left, and
// no reversibility gate). The query runs INSIDE the caller's existing InTenantTx, so it is RLS-fenced to
// the same tenant and composes with an ambient unit-of-work — no extra connection.
//
// Semantics (delta model, config consolidation A): the store holds only the fields that DIFFER from the
// lease's inherited default, so this overlay merges the sparse delta over a ZERO base — l.Settings.
// PaymentProfile ends up carrying ONLY the overridden fields (the rest stay zero). The full profile is
// reconstructed downstream by the non-zero-wins resolver (lease_effective_profile_resolver / the lease
// settings resolver), which fills the zero fields from L0→L1→L2. A lease WITHOUT a store row has NO L3
// override (l.Settings stays nil) and inherits entirely. Consumers must resolve — never read the sparse
// repo-level PaymentProfile directly.

// hydrateLeaseOverridesFromStore overlays config.entity_configs PaymentProfile overrides onto the given
// leases, in one batched query over the supplied tx. No-op when the flag is off or there is nothing to do.
func (r *LeaseRepositoryImpl) hydrateLeaseOverridesFromStore(ctx context.Context, tx pgx.Tx, leases []*rentalDomain.Lease) error {
	// CFG.C3.5: rental.leases.settings is dropped, so the store (config.entity_configs) is the SOLE source
	// of a lease's L3 override — hydration always runs (the hydrateOverridesFromStore gate is retired; a
	// lease with no store row simply has no L3 override and inherits L0→L2 at the resolver).
	if len(leases) == 0 {
		return nil
	}
	ids := make([]string, 0, len(leases))
	for _, l := range leases {
		if l != nil {
			ids = append(ids, l.ID.String())
		}
	}
	if len(ids) == 0 {
		return nil
	}

	rows, err := tx.Query(ctx,
		`SELECT entity_id::text, overrides
		   FROM config.entity_configs
		  WHERE entity_type = 'lease' AND entity_id = ANY($1)`,
		ids)
	if err != nil {
		return fmt.Errorf("hydrate lease overrides (pgx): %w", err)
	}

	// id -> the raw L3 override delta (only the keys that differ from the inherited default).
	byID := make(map[string]customizations.EntityOverrides, len(ids))
	func() {
		defer rows.Close()
		for rows.Next() {
			var id string
			var raw []byte
			if sErr := rows.Scan(&id, &raw); sErr != nil {
				err = sErr
				return
			}
			m := map[string]json.RawMessage{}
			if len(raw) > 0 {
				if json.Unmarshal(raw, &m) != nil {
					continue // skip a malformed row rather than fail the whole read
				}
			}
			byID[id] = customizations.EntityOverrides{Overrides: m}
		}
		if err == nil {
			err = rows.Err()
		}
	}()
	if err != nil {
		return fmt.Errorf("hydrate lease overrides scan (pgx): %w", err)
	}

	for _, l := range leases {
		if l == nil {
			continue
		}
		o, ok := byID[l.ID.String()]
		if !ok {
			continue // no store row → column fallback (leave Settings as-is)
		}
		// Merge the sparse delta over the column base: keys the store sets win; the rest keep the column
		// value (base). A lease whose column Settings is nil starts from a zero profile.
		var base rentalDomain.PaymentProfile
		if l.Settings != nil && l.Settings.PaymentProfile != nil {
			base = *l.Settings.PaymentProfile
		}
		merged := rentalDomain.ApplyEntityOverridesOnto(base, o)
		if l.Settings == nil {
			l.Settings = &rentalDomain.LeaseSettings{}
		}
		l.Settings.PaymentProfile = &merged
		// Per-lease first-payment inputs (fee quantity/amount overrides, direct-lease skip) share the row.
		l.Settings.FirstPayment = rentalDomain.EntityOverridesToFirstPaymentInputs(o)
	}
	return nil
}
