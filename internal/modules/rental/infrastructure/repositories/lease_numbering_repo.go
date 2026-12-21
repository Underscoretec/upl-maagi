package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/numbering"
)

// LeaseNumberingRepositoryImpl implements rentalDomain.LeaseNumberingRepository.
//
// Consolidation Phase 0: lease numbering was absorbed into the generic numbering
// framework. This repo now reads/writes the shared tenant.numbering_schemes /
// tenant.numbering_sequence_counters tables with document_type='lease', so lease
// creation (via this repo) and the generic /numbering/lease endpoint share ONE
// store — ending the "numbering defined twice" duplication. The legacy
// tenant.lease_numbering_schemes / _sequence_counters tables are read once, lazily,
// to self-heal a tenant's rows into the new store on first access (no bulk goose
// backfill — the target table is FORCE-RLS, and self-healing runs in the tenant's
// RLS context). They are retired once every tenant has migrated.
//
// All tables are FORCE RLS (tenant_isolation on app.current_tenant()), so every
// method runs inside runInTenantTx which sets the tenant GUC.
type LeaseNumberingRepositoryImpl struct {
	pool *pgxpool.Pool
}

// NewLeaseNumberingRepository creates a new pgx-backed repository instance.
func NewLeaseNumberingRepository(pool *pgxpool.Pool) rentalDomain.LeaseNumberingRepository {
	return &LeaseNumberingRepositoryImpl{pool: pool}
}

// leaseDocType is the generic numbering document_type under which lease schemes +
// counters now live.
const leaseDocType = "lease"

const leaseNumberingSchemeCols = `id::text, tenant_id::text, template, COALESCE(prefix,''),
	seq_reset_mode, seq_padding, effective_from, replaced_at, created_by::text, created_at`

func scanLeaseNumberingScheme(row pgx.Row) (*rentalDomain.LeaseNumberingScheme, error) {
	var (
		idStr, tenantIDStr, createdByStr string
		s                                rentalDomain.LeaseNumberingScheme
		resetMode                        string
		replacedAt                       *time.Time
	)
	if err := row.Scan(&idStr, &tenantIDStr, &s.Template, &s.Prefix, &resetMode,
		&s.SeqPadding, &s.EffectiveFrom, &replacedAt, &createdByStr, &s.CreatedAt); err != nil {
		return nil, err
	}
	var err error
	if s.ID, err = domain.ParseID(idStr); err != nil {
		return nil, err
	}
	if s.TenantID, err = domain.ParseID(tenantIDStr); err != nil {
		return nil, err
	}
	if s.CreatedBy, err = domain.ParseID(createdByStr); err != nil {
		return nil, err
	}
	s.SeqResetMode = rentalDomain.SequenceResetMode(resetMode)
	s.ReplacedAt = replacedAt
	return &s, nil
}

// migrateLeaseNumberingFromLegacy lazily copies a tenant's lease numbering rows
// from the legacy tables into the generic store, but only when the generic store
// has no lease scheme for the tenant yet (idempotent, one-time per tenant). Runs
// inside the caller's tenant tx so FORCE RLS is satisfied. A tenant whose scheme
// is the built-in default needs no copy — generation falls back to the identical
// DefaultScheme(lease) — but copying is harmless and preserves a customized
// scheme + its sequence counters (gap-free continuity).
func migrateLeaseNumberingFromLegacy(ctx context.Context, tx pgx.Tx, tenantID domain.ID) error {
	// 'lease' is inlined as a literal (not a bind parameter): used both as a SELECT
	// output column and in a comparison, a parameter would hit "inconsistent types
	// deduced for parameter" (SQLSTATE 42P08).
	if _, err := tx.Exec(ctx, `
		INSERT INTO tenant.numbering_schemes
			(id, tenant_id, document_type, template, prefix, seq_reset_mode, seq_padding, confirmed, effective_from, replaced_at, created_by, created_at)
		SELECT old.id, old.tenant_id, 'lease', old.template, COALESCE(old.prefix,''),
		       old.seq_reset_mode, old.seq_padding, true, old.effective_from, old.replaced_at, old.created_by, old.created_at
		FROM tenant.lease_numbering_schemes old
		WHERE old.tenant_id = $1
		  AND NOT EXISTS (
		      SELECT 1 FROM tenant.numbering_schemes n
		      WHERE n.tenant_id = $1 AND n.document_type = 'lease')
		ON CONFLICT (id) DO NOTHING`,
		tenantID.String()); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO tenant.numbering_sequence_counters (tenant_id, document_type, scope_key, next_value, updated_at)
		SELECT old.tenant_id, 'lease', old.scope_key, old.next_value, old.updated_at
		FROM tenant.lease_sequence_counters old
		WHERE old.tenant_id = $1
		ON CONFLICT (tenant_id, document_type, scope_key) DO NOTHING`,
		tenantID.String())
	return err
}

// GetActiveScheme returns the current active lease scheme for a tenant, or nil.
// On a miss it self-heals from the legacy tables once, then re-reads.
func (r *LeaseNumberingRepositoryImpl) GetActiveScheme(ctx context.Context, tenantID domain.ID) (*rentalDomain.LeaseNumberingScheme, error) {
	var out *rentalDomain.LeaseNumberingScheme
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		read := func() (*rentalDomain.LeaseNumberingScheme, error) {
			s, e := scanLeaseNumberingScheme(tx.QueryRow(ctx,
				"SELECT "+leaseNumberingSchemeCols+" FROM tenant.numbering_schemes WHERE tenant_id = $1 AND document_type = $2 AND replaced_at IS NULL LIMIT 1",
				tenantID.String(), leaseDocType))
			if e != nil {
				if errors.Is(e, pgx.ErrNoRows) {
					return nil, nil
				}
				return nil, e
			}
			return s, nil
		}
		s, e := read()
		if e != nil {
			return e
		}
		if s == nil {
			// Self-heal legacy rows, then re-read.
			if e := migrateLeaseNumberingFromLegacy(ctx, tx, tenantID); e != nil {
				return e
			}
			if s, e = read(); e != nil {
				return e
			}
		}
		out = s
		return nil
	})
	return out, err
}

// SaveScheme persists a new lease numbering scheme into the generic store.
func (r *LeaseNumberingRepositoryImpl) SaveScheme(ctx context.Context, scheme *rentalDomain.LeaseNumberingScheme) error {
	return runInTenantTx(ctx, r.pool, scheme.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO tenant.numbering_schemes
				(id, tenant_id, document_type, template, prefix, seq_reset_mode, seq_padding, confirmed, effective_from, replaced_at, created_by, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,true,$8,$9,$10,$11)`,
			idToPgUUID(scheme.ID), scheme.TenantID.String(), leaseDocType, scheme.Template, scheme.Prefix,
			string(scheme.SeqResetMode), scheme.SeqPadding, pgTimestamptzOrNow(scheme.EffectiveFrom),
			scheme.ReplacedAt, scheme.CreatedBy.String(), pgTimestamptzOrNow(scheme.CreatedAt))
		return err
	})
}

// ArchiveScheme marks the given lease scheme as replaced (replaced_at = NOW()).
func (r *LeaseNumberingRepositoryImpl) ArchiveScheme(ctx context.Context, schemeID domain.ID) error {
	return runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "UPDATE tenant.numbering_schemes SET replaced_at = now() WHERE id = $1 AND document_type = $2", schemeID.String(), leaseDocType)
		return err
	})
}

// ListSchemeHistory returns all lease schemes for a tenant, newest first.
func (r *LeaseNumberingRepositoryImpl) ListSchemeHistory(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.LeaseNumberingScheme, error) {
	var out []*rentalDomain.LeaseNumberingScheme
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		if e := migrateLeaseNumberingFromLegacy(ctx, tx, tenantID); e != nil {
			return e
		}
		rows, e := tx.Query(ctx,
			"SELECT "+leaseNumberingSchemeCols+" FROM tenant.numbering_schemes WHERE tenant_id = $1 AND document_type = $2 ORDER BY effective_from DESC",
			tenantID.String(), leaseDocType)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			s, e := scanLeaseNumberingScheme(rows)
			if e != nil {
				return e
			}
			out = append(out, s)
		}
		return rows.Err()
	})
	return out, err
}

// NextSequenceValue atomically increments and returns the next sequence value for
// the given tenant + scope key (UPSERT + RETURNING for concurrency safety).
func (r *LeaseNumberingRepositoryImpl) NextSequenceValue(ctx context.Context, tenantID domain.ID, scopeKey string) (int64, error) {
	var val int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		// Ensure any legacy counter is migrated first so sequence continuity holds.
		if e := migrateLeaseNumberingFromLegacy(ctx, tx, tenantID); e != nil {
			return e
		}
		return tx.QueryRow(ctx, `
			INSERT INTO tenant.numbering_sequence_counters (tenant_id, document_type, scope_key, next_value, updated_at)
			VALUES ($1, $2, $3, 2, NOW())
			ON CONFLICT (tenant_id, document_type, scope_key)
			DO UPDATE SET next_value = tenant.numbering_sequence_counters.next_value + 1, updated_at = NOW()
			RETURNING next_value - 1`,
			tenantID.String(), leaseDocType, scopeKey).Scan(&val)
	})
	return val, err
}

// SetSequenceValue sets the lease sequence counter to a specific value.
func (r *LeaseNumberingRepositoryImpl) SetSequenceValue(ctx context.Context, tenantID domain.ID, scopeKey string, value int64) error {
	return runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO tenant.numbering_sequence_counters (tenant_id, document_type, scope_key, next_value, updated_at)
			VALUES ($1, $2, $3, $4, NOW())
			ON CONFLICT (tenant_id, document_type, scope_key)
			DO UPDATE SET next_value = $4, updated_at = NOW()`,
			tenantID.String(), leaseDocType, scopeKey, value)
		return err
	})
}

// FindLeaseNumberConflicts returns the subset of the given lease numbers that
// already exist for the tenant.
func (r *LeaseNumberingRepositoryImpl) FindLeaseNumberConflicts(ctx context.Context, tenantID domain.ID, numbers []string) ([]string, error) {
	if len(numbers) == 0 {
		return nil, nil
	}
	var conflicts []string
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx,
			"SELECT lease_number FROM rental.leases WHERE tenant_id = $1 AND lease_number = ANY($2::text[])",
			tenantID.String(), numbers)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var n string
			if e := rows.Scan(&n); e != nil {
				return e
			}
			conflicts = append(conflicts, n)
		}
		return rows.Err()
	})
	return conflicts, err
}

// ResolveLeaseNumberContext implements rentalDomain.LeaseNumberContextResolver:
// one tenant-scoped read for the agency code, the property code and the owner
// code (derived from the property). A zero propertyID yields only the agency code.
func (r *LeaseNumberingRepositoryImpl) ResolveLeaseNumberContext(ctx context.Context, tenantID, propertyID domain.ID) (rentalDomain.LeaseNumberContext, error) {
	var nc rentalDomain.LeaseNumberContext
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		t, err := numbering.ContextTokens(ctx, tx, tenantID, numbering.DocumentRef{PropertyID: propertyID})
		if err != nil {
			return err
		}
		nc = rentalDomain.LeaseNumberContext{
			PropertyCode: t[numbering.TokenPropCode],
			TenantCode:   t[numbering.TokenTenantCode],
			OwnerCode:    t[numbering.TokenOwnerCode],
		}
		return nil
	})
	return nc, err
}
