package numbering

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/shared/domain"
)

// PgxRepository reserves numbering counters and reads the active scheme on a
// pgx.Tx, for the sqlc financial pilot's write path (Track C). It is bound to a
// SINGLE transaction — construct one per tx inside database.RunInTenantTx, so the
// reservation runs under the same SET LOCAL ROLE + app.current_tenant_id GUC as
// the write it accompanies. That co-location is the whole point: a gap-free
// official document number MUST be reserved in the same transaction that
// persists the numbered row, so a rollback releases the reservation.
//
// This is the tx-bound reserver used by the financial numberers inside their own
// write tx. The config-management path (numbering.NewService) uses the pool-backed
// PgxPoolRepository, which wraps these same two reads in database.InTenantTx.
//
// The SQL is a single UPSERT + RETURNING (NextSequenceValue) / a tenant-scoped
// SELECT (GetActiveScheme) — concurrent callers each get a distinct value without
// an explicit lock, and a rollback releases the reservation (gap-free).
type PgxRepository struct {
	tx pgx.Tx
}

// NewPgxRepository binds a numbering reserver/reader to a pgx transaction.
//
// tx MUST be a transaction produced by database.RunInTenantTx (it carries SET
// LOCAL ROLE + app.current_tenant_id, so the tenant-scoped RLS on
// tenant.numbering_sequence_counters / tenant.numbering_schemes applies exactly
// as on the GORM path). Binding to a bare pool or connection would escape RLS
// and is deliberately not offered.
func NewPgxRepository(tx pgx.Tx) *PgxRepository {
	return &PgxRepository{tx: tx}
}

// Compile-time proof that the pgx repo satisfies exactly the two capabilities the
// generator and a future unit-of-work need — and can therefore drive the same
// pure TemplateGenerator as the GORM repo.
var (
	_ SequenceReserver = (*PgxRepository)(nil)
	_ SchemeReader     = (*PgxRepository)(nil)
)

// NextSequenceValue atomically reserves and returns the next sequence value for
// (tenant, document_type, scope) on the bound pgx.Tx. Uses the SAME single
// UPSERT + RETURNING as the GORM path: concurrent callers each get a distinct
// value without an explicit lock, and the reservation only becomes permanent
// when the caller's tx commits (a rollback leaves the committed counter
// untouched — gap-free).
func (r *PgxRepository) NextSequenceValue(ctx context.Context, tenantID domain.ID, docType DocumentType, scopeKey string) (int64, error) {
	var next int64
	err := r.tx.QueryRow(ctx, `
		INSERT INTO tenant.numbering_sequence_counters (tenant_id, document_type, scope_key, next_value, updated_at)
		VALUES ($1, $2, $3, 2, NOW())
		ON CONFLICT (tenant_id, document_type, scope_key)
		DO UPDATE SET next_value = tenant.numbering_sequence_counters.next_value + 1, updated_at = NOW()
		RETURNING next_value - 1
	`, tenantID.String(), string(docType), scopeKey).Scan(&next)
	if err != nil {
		return 0, fmt.Errorf("failed to reserve next sequence value: %w", err)
	}
	return next, nil
}

// GetActiveScheme returns the active scheme for (tenant, document_type) on the
// bound pgx.Tx, or (nil, nil) when none is configured (caller falls back to
// DefaultScheme). Same predicate as the GORM path: tenant_id + document_type +
// replaced_at IS NULL.
func (r *PgxRepository) GetActiveScheme(ctx context.Context, tenantID domain.ID, docType DocumentType) (*NumberingScheme, error) {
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

	err := r.tx.QueryRow(ctx, `
		SELECT id, tenant_id, document_type, template, prefix,
		       seq_reset_mode, seq_padding, confirmed, effective_from,
		       replaced_at, created_by, created_at
		FROM tenant.numbering_schemes
		WHERE tenant_id = $1 AND document_type = $2 AND replaced_at IS NULL
		LIMIT 1
	`, tenantID.String(), string(docType)).Scan(
		&id, &tid, &dt, &template, &prefix,
		&seqResetMode, &seqPadding, &confirmed, &effectiveFrom,
		&replacedAt, &createdBy, &createdAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get active numbering scheme: %w", err)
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
