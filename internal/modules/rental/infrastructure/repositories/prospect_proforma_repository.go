package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ProspectProformaRepositoryImpl persists proforma versions (rental.prospect_proformas, FORCE RLS) on the
// pilot pool; every statement runs in runInTenantTx (enlist-or-open).
type ProspectProformaRepositoryImpl struct {
	pool *pgxpool.Pool
}

// NewProspectProformaRepository creates the pgx proforma repository.
func NewProspectProformaRepository(pool *pgxpool.Pool) domain.ProspectProformaRepository {
	return &ProspectProformaRepositoryImpl{pool: pool}
}

const proformaColumns = `id, tenant_id, prospect_id, lease_id, version, status, issued_at, valid_until,
	extended_from, extend_reason, accepted_at, agreed_at, justification, approval, snapshot, total_minor,
	currency, note, created_at, updated_at, created_by, updated_by`

func scanProforma(row pgx.Row) (*domain.ProspectProforma, error) {
	var (
		p                                 domain.ProspectProforma
		id, tenantID, prospectID, leaseID string
		createdBy, updatedBy              *string
		approval, snapshot                []byte
		status                            string
	)
	if err := row.Scan(&id, &tenantID, &prospectID, &leaseID, &p.Version, &status, &p.IssuedAt, &p.ValidUntil,
		&p.ExtendedFrom, &p.ExtendReason, &p.AcceptedAt, &p.AgreedAt, &p.Justification, &approval, &snapshot,
		&p.TotalMinor, &p.Currency, &p.Note, &p.CreatedAt, &p.UpdatedAt, &createdBy, &updatedBy); err != nil {
		return nil, err
	}
	var err error
	if p.ID, err = sharedDomain.ParseID(id); err != nil {
		return nil, err
	}
	p.TenantID, _ = sharedDomain.ParseID(tenantID)
	p.ProspectID, _ = sharedDomain.ParseID(prospectID)
	p.LeaseID, _ = sharedDomain.ParseID(leaseID)
	p.Status = domain.ProformaStatus(status)
	p.CreatedBy, p.UpdatedBy = parseIDPtr(createdBy), parseIDPtr(updatedBy)
	if len(approval) > 0 {
		var a domain.ProformaApproval
		if json.Unmarshal(approval, &a) == nil {
			p.Approval = &a
		}
	}
	if len(snapshot) > 0 {
		p.Snapshot = json.RawMessage(snapshot)
	}
	return &p, nil
}

func parseIDPtr(s *string) *sharedDomain.ID {
	if s == nil {
		return nil
	}
	id, err := sharedDomain.ParseID(*s)
	if err != nil {
		return nil
	}
	return &id
}

func idPtrString(id *sharedDomain.ID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

// Current returns the latest version, or (nil, nil) when the prospect has none.
func (r *ProspectProformaRepositoryImpl) Current(ctx context.Context, tenantID, prospectID sharedDomain.ID) (*domain.ProspectProforma, error) {
	var out *domain.ProspectProforma
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		p, err := scanProforma(tx.QueryRow(ctx, `SELECT `+proformaColumns+` FROM rental.prospect_proformas
			WHERE tenant_id = $1 AND prospect_id = $2 ORDER BY version DESC LIMIT 1`, tenantID.String(), prospectID.String()))
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("load current proforma: %w", err)
		}
		out = p
		return nil
	})
	return out, err
}

// History returns every version, newest first.
func (r *ProspectProformaRepositoryImpl) History(ctx context.Context, tenantID, prospectID sharedDomain.ID) ([]*domain.ProspectProforma, error) {
	out := []*domain.ProspectProforma{}
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+proformaColumns+` FROM rental.prospect_proformas
			WHERE tenant_id = $1 AND prospect_id = $2 ORDER BY version DESC`, tenantID.String(), prospectID.String())
		if err != nil {
			return fmt.Errorf("list proformas: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			p, sErr := scanProforma(rows)
			if sErr != nil {
				return fmt.Errorf("scan proforma: %w", sErr)
			}
			out = append(out, p)
		}
		return rows.Err()
	})
	return out, err
}

// ListOverdue returns the tenant's issued / pending-approval versions whose validity ended before now, and
// the drafts left unchanged since draftIdleSince.
func (r *ProspectProformaRepositoryImpl) ListOverdue(ctx context.Context, tenantID sharedDomain.ID, now, draftIdleSince time.Time) ([]*domain.ProspectProforma, error) {
	out := []*domain.ProspectProforma{}
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+proformaColumns+` FROM rental.prospect_proformas
			WHERE tenant_id = $1
			  AND ((status IN ('issued', 'pending_approval') AND valid_until < $2)
			    OR (status = 'draft' AND updated_at < $3))
			ORDER BY updated_at`, tenantID.String(), now, draftIdleSince)
		if err != nil {
			return fmt.Errorf("list overdue proformas: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			p, sErr := scanProforma(rows)
			if sErr != nil {
				return fmt.Errorf("scan proforma: %w", sErr)
			}
			out = append(out, p)
		}
		return rows.Err()
	})
	return out, err
}

// Save upserts one version by id.
func (r *ProspectProformaRepositoryImpl) Save(ctx context.Context, p *domain.ProspectProforma) error {
	var approval []byte
	if p.Approval != nil {
		b, err := json.Marshal(p.Approval)
		if err != nil {
			return fmt.Errorf("approval: %w", err)
		}
		approval = b
	}
	var snapshot []byte
	if len(p.Snapshot) > 0 {
		snapshot = []byte(p.Snapshot)
	}
	if p.UpdatedAt.IsZero() {
		p.UpdatedAt = time.Now().UTC()
	}
	return runInTenantTx(ctx, r.pool, p.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO rental.prospect_proformas (`+proformaColumns+`)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22)
			ON CONFLICT (id) DO UPDATE SET
				lease_id = EXCLUDED.lease_id, status = EXCLUDED.status, issued_at = EXCLUDED.issued_at,
				valid_until = EXCLUDED.valid_until, extended_from = EXCLUDED.extended_from,
				extend_reason = EXCLUDED.extend_reason, accepted_at = EXCLUDED.accepted_at,
				agreed_at = EXCLUDED.agreed_at, justification = EXCLUDED.justification,
				approval = EXCLUDED.approval, snapshot = EXCLUDED.snapshot, total_minor = EXCLUDED.total_minor,
				currency = EXCLUDED.currency, note = EXCLUDED.note, updated_at = EXCLUDED.updated_at,
				updated_by = EXCLUDED.updated_by`,
			p.ID.String(), p.TenantID.String(), p.ProspectID.String(), p.LeaseID.String(), p.Version, string(p.Status),
			p.IssuedAt, p.ValidUntil, p.ExtendedFrom, p.ExtendReason, p.AcceptedAt, p.AgreedAt, p.Justification,
			approval, snapshot, p.TotalMinor, p.Currency, p.Note, p.CreatedAt, p.UpdatedAt,
			idPtrString(p.CreatedBy), idPtrString(p.UpdatedBy))
		if err != nil {
			return fmt.Errorf("save proforma v%d: %w", p.Version, err)
		}
		return nil
	})
}
