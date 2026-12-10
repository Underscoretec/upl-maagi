package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/documents/domain"
	documentssqlc "maagi/internal/modules/documents/infrastructure/sqlc"
	documentsdb "maagi/internal/modules/documents/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// render_failure_repository.go — sqlc/pgx implementation of
// domain.RenderFailureRepository. FORCE RLS + tenant_isolation scope every row.

type renderFailureRepository struct {
	pool *pgxpool.Pool
}

// NewRenderFailureRepository creates the render failure repository.
func NewRenderFailureRepository(pool *pgxpool.Pool) domain.RenderFailureRepository {
	return &renderFailureRepository{pool: pool}
}

func (r *renderFailureRepository) inTenant(ctx context.Context, tenantID sharedDomain.ID, fn func(q *documentsdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error { return fn(documentssqlc.NewQuerier(tx)) })
}

// Record stores (or refreshes) the failure of a document's last render attempt.
func (r *renderFailureRepository) Record(ctx context.Context, f domain.RenderFailure) error {
	err := r.inTenant(ctx, f.TenantID, func(q *documentsdb.Queries) error {
		return q.UpsertRenderFailure(ctx, documentsdb.UpsertRenderFailureParams{
			TenantID:  idToPgUUID(f.TenantID),
			Kind:      f.Kind,
			EntityID:  idToPgUUID(f.EntityID),
			Variant:   f.Variant,
			Label:     f.Label,
			ErrorCode: f.ErrorCode,
			Attempts:  int32(f.Attempts),
		})
	})
	if err != nil {
		return fmt.Errorf("record render failure: %w", err)
	}
	return nil
}

// Clear removes a document's failure once it rendered.
func (r *renderFailureRepository) Clear(ctx context.Context, tenantID sharedDomain.ID, kind string, entityID sharedDomain.ID, variant string) error {
	err := r.inTenant(ctx, tenantID, func(q *documentsdb.Queries) error {
		return q.DeleteRenderFailure(ctx, documentsdb.DeleteRenderFailureParams{
			TenantID: idToPgUUID(tenantID), Kind: kind, EntityID: idToPgUUID(entityID), Variant: variant,
		})
	})
	if err != nil {
		return fmt.Errorf("clear render failure: %w", err)
	}
	return nil
}

// List returns the agency's failures, most recent first.
func (r *renderFailureRepository) List(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]domain.RenderFailure, error) {
	var out []domain.RenderFailure
	err := r.inTenant(ctx, tenantID, func(q *documentsdb.Queries) error {
		rows, err := q.ListRenderFailures(ctx, documentsdb.ListRenderFailuresParams{
			TenantID: idToPgUUID(tenantID), Limit: int32(limit),
		})
		if err != nil {
			return err
		}
		out = make([]domain.RenderFailure, 0, len(rows))
		for _, row := range rows {
			out = append(out, renderFailureFromRow(row))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list render failures: %w", err)
	}
	return out, nil
}

// Find returns one failure, or a not-found error.
func (r *renderFailureRepository) Find(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.RenderFailure, error) {
	var f domain.RenderFailure
	err := r.inTenant(ctx, tenantID, func(q *documentsdb.Queries) error {
		row, err := q.FindRenderFailure(ctx, documentsdb.FindRenderFailureParams{
			TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id),
		})
		if err != nil {
			return err
		}
		f = renderFailureFromRow(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("render failure", id.String())
	}
	if err != nil {
		return nil, fmt.Errorf("find render failure: %w", err)
	}
	return &f, nil
}

// MarkRetried records that a retry was queued.
func (r *renderFailureRepository) MarkRetried(ctx context.Context, tenantID, id sharedDomain.ID) error {
	var rows int64
	err := r.inTenant(ctx, tenantID, func(q *documentsdb.Queries) error {
		n, err := q.MarkRenderFailureRetried(ctx, documentsdb.MarkRenderFailureRetriedParams{
			TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id),
		})
		rows = n
		return err
	})
	if err != nil {
		return fmt.Errorf("mark render failure retried: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewNotFoundError("render failure", id.String())
	}
	return nil
}

func renderFailureFromRow(row documentsdb.DocumentsRenderFailure) domain.RenderFailure {
	return domain.RenderFailure{
		ID:        pgUUIDToID(row.ID),
		TenantID:  pgUUIDToID(row.TenantID),
		Kind:      row.Kind,
		EntityID:  pgUUIDToID(row.EntityID),
		Variant:   row.Variant,
		Label:     row.Label,
		ErrorCode: row.ErrorCode,
		Attempts:  int(row.Attempts),
		FailedAt:  tstzToTime(row.FailedAt),
		RetriedAt: tstzToTimePtr(row.RetriedAt),
	}
}
