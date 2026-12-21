package numbering

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PgxPoolRepository is the pool-backed pgx implementation of the full Repository
// interface — the runtime path for numbering CONFIG management (numbering.NewService).
//
// Every method runs through database.InTenantTx: it enlists in the request's ambient
// tenant tx when one is present, otherwise opens a fresh tenant-scoped tx (SET LOCAL
// ROLE + app.current_tenant_id) so the tenant-forced RLS on tenant.numbering_schemes /
// tenant.numbering_sequence_counters applies exactly as it did on the GORM path (whose
// tenant-context callback always scoped the connection). This replaces GormRepository.
//
// For the financial numberers that MUST reserve a gap-free number inside their own
// write tx, use PgxRepository(tx) directly (tx-bound) — not this pool-backed type.
type PgxPoolRepository struct {
	pool *pgxpool.Pool
}

// NewPgxPoolRepository builds the pool-backed numbering repository.
func NewPgxPoolRepository(pool *pgxpool.Pool) *PgxPoolRepository {
	return &PgxPoolRepository{pool: pool}
}

var _ Repository = (*PgxPoolRepository)(nil)

func (r *PgxPoolRepository) role(ctx context.Context) string {
	return database.UserRoleFromContext(ctx)
}

// GetActiveScheme delegates to the tx-bound reader inside a tenant tx.
func (r *PgxPoolRepository) GetActiveScheme(ctx context.Context, tenantID domain.ID, docType DocumentType) (*NumberingScheme, error) {
	var out *NumberingScheme
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), r.role(ctx), func(txCtx context.Context, tx pgx.Tx) error {
		s, err := NewPgxRepository(tx).GetActiveScheme(txCtx, tenantID, docType)
		out = s
		return err
	})
	return out, err
}

// NextSequenceValue delegates to the tx-bound reserver inside a tenant tx.
func (r *PgxPoolRepository) NextSequenceValue(ctx context.Context, tenantID domain.ID, docType DocumentType, scopeKey string) (int64, error) {
	var out int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), r.role(ctx), func(txCtx context.Context, tx pgx.Tx) error {
		v, err := NewPgxRepository(tx).NextSequenceValue(txCtx, tenantID, docType, scopeKey)
		out = v
		return err
	})
	return out, err
}

// SaveScheme inserts a new scheme row. id/confirmed/effective_from/created_at use their
// column defaults (as the GORM Create did) and are read back into scheme via RETURNING.
func (r *PgxPoolRepository) SaveScheme(ctx context.Context, scheme *NumberingScheme) error {
	return database.InTenantTx(ctx, r.pool, scheme.TenantID.String(), r.role(ctx), func(txCtx context.Context, tx pgx.Tx) error {
		var id string
		err := tx.QueryRow(txCtx, `
			INSERT INTO tenant.numbering_schemes
				(tenant_id, document_type, template, prefix, seq_reset_mode, seq_padding, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, confirmed, effective_from, created_at
		`, scheme.TenantID.String(), string(scheme.DocumentType), scheme.Template, scheme.Prefix,
			string(scheme.SeqResetMode), scheme.SeqPadding, scheme.CreatedBy.String()).
			Scan(&id, &scheme.Confirmed, &scheme.EffectiveFrom, &scheme.CreatedAt)
		if err != nil {
			return fmt.Errorf("failed to save numbering scheme: %w", err)
		}
		parsed, err := domain.ParseID(id)
		if err != nil {
			return fmt.Errorf("parse scheme id: %w", err)
		}
		scheme.ID = parsed
		return nil
	})
}

// ArchiveScheme marks a scheme as replaced (soft-versioning). It carries no tenantID,
// so it relies on the request's tenant context — the RLS policy scopes the UPDATE.
func (r *PgxPoolRepository) ArchiveScheme(ctx context.Context, schemeID domain.ID) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), r.role(ctx), func(txCtx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(txCtx,
			`UPDATE tenant.numbering_schemes SET replaced_at = NOW() WHERE id = $1::uuid`,
			schemeID.String()); err != nil {
			return fmt.Errorf("failed to archive numbering scheme: %w", err)
		}
		return nil
	})
}

// ListSchemeHistory returns all schemes for (tenant, document_type), newest first.
func (r *PgxPoolRepository) ListSchemeHistory(ctx context.Context, tenantID domain.ID, docType DocumentType) ([]*NumberingScheme, error) {
	var out []*NumberingScheme
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), r.role(ctx), func(txCtx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(txCtx, `
			SELECT id, tenant_id, document_type, template, prefix, seq_reset_mode, seq_padding,
			       confirmed, effective_from, replaced_at, created_by, created_at
			FROM tenant.numbering_schemes
			WHERE tenant_id = $1 AND document_type = $2
			ORDER BY created_at DESC
		`, tenantID.String(), string(docType))
		if err != nil {
			return fmt.Errorf("failed to list numbering scheme history: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			s, err := scanNumberingScheme(rows)
			if err != nil {
				return err
			}
			out = append(out, s)
		}
		return rows.Err()
	})
	return out, err
}

// SetConfirmed flips the confirmed flag on the active scheme for (tenant, document_type).
func (r *PgxPoolRepository) SetConfirmed(ctx context.Context, tenantID domain.ID, docType DocumentType, confirmed bool) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), r.role(ctx), func(txCtx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(txCtx, `
			UPDATE tenant.numbering_schemes SET confirmed = $3
			WHERE tenant_id = $1 AND document_type = $2 AND replaced_at IS NULL
		`, tenantID.String(), string(docType), confirmed); err != nil {
			return fmt.Errorf("failed to set numbering scheme confirmed flag: %w", err)
		}
		return nil
	})
}

// SetSequenceValue sets the next sequence value explicitly (e.g. a starting number).
func (r *PgxPoolRepository) SetSequenceValue(ctx context.Context, tenantID domain.ID, docType DocumentType, scopeKey string, value int64) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), r.role(ctx), func(txCtx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(txCtx, `
			INSERT INTO tenant.numbering_sequence_counters (tenant_id, document_type, scope_key, next_value, updated_at)
			VALUES ($1, $2, $3, $4, NOW())
			ON CONFLICT (tenant_id, document_type, scope_key)
			DO UPDATE SET next_value = EXCLUDED.next_value, updated_at = NOW()
		`, tenantID.String(), string(docType), scopeKey, value); err != nil {
			return fmt.Errorf("failed to set sequence value: %w", err)
		}
		return nil
	})
}

// scanNumberingScheme scans one tenant.numbering_schemes row (full column list) into a
// NumberingScheme. Works with pgx.Row and pgx.Rows.
func scanNumberingScheme(row interface{ Scan(...any) error }) (*NumberingScheme, error) {
	var (
		id            string
		tid           string
		dt            string
		template      string
		prefix        string
		seqResetMode  string
		seqPadding    int
		confirmed     bool
		effectiveFrom time.Time
		replacedAt    *time.Time
		createdBy     string
		createdAt     time.Time
	)
	if err := row.Scan(&id, &tid, &dt, &template, &prefix, &seqResetMode, &seqPadding,
		&confirmed, &effectiveFrom, &replacedAt, &createdBy, &createdAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("scan numbering scheme: %w", err)
	}
	schemeID, err := domain.ParseID(id)
	if err != nil {
		return nil, fmt.Errorf("parse scheme id: %w", err)
	}
	schemeTenantID, err := domain.ParseID(tid)
	if err != nil {
		return nil, fmt.Errorf("parse scheme tenant_id: %w", err)
	}
	schemeCreatedBy, err := domain.ParseID(createdBy)
	if err != nil {
		return nil, fmt.Errorf("parse scheme created_by: %w", err)
	}
	return &NumberingScheme{
		ID:            schemeID,
		TenantID:      schemeTenantID,
		DocumentType:  DocumentType(dt),
		Template:      template,
		Prefix:        prefix,
		SeqResetMode:  ResetMode(seqResetMode),
		SeqPadding:    seqPadding,
		Confirmed:     confirmed,
		EffectiveFrom: effectiveFrom,
		ReplacedAt:    replacedAt,
		CreatedBy:     schemeCreatedBy,
		CreatedAt:     createdAt,
	}, nil
}

// AgencyCode returns the agency's effective code ({TENANT_CODE}): its
// company_info.short_code, or the deterministic default when unset.
func (r *PgxPoolRepository) AgencyCode(ctx context.Context, tenantID domain.ID) (string, error) {
	var code string
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), r.role(ctx), func(txCtx context.Context, tx pgx.Tx) error {
		c, err := AgencyCode(txCtx, tx, tenantID)
		code = c
		return err
	})
	return code, err
}
