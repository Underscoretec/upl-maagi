package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	ownerDomain "maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// SqlcSuccessionCaseRepository stores succession cases (owner.succession_cases) with sqlc, in the tenant's
// transaction (row-level security); a case and its events are written together through the outbox.
type SqlcSuccessionCaseRepository struct {
	pool   *pgxpool.Pool
	outbox outbox.Writer
}

var _ ownerDomain.SuccessionCaseRepository = (*SqlcSuccessionCaseRepository)(nil)

// NewSqlcSuccessionCaseRepository constructs the repository.
func NewSqlcSuccessionCaseRepository(pool *pgxpool.Pool, outboxStore outbox.Writer) *SqlcSuccessionCaseRepository {
	return &SqlcSuccessionCaseRepository{pool: pool, outbox: outboxStore}
}

func successionCaseFromRow(r ownerdb.GetOwnerSuccessionCaseRow) *ownerDomain.SuccessionCase {
	c := &ownerDomain.SuccessionCase{
		ID: pgconv.PgUUIDToID(r.ID), TenantID: pgconv.PgUUIDToID(r.TenantID), OwnerID: pgconv.PgUUIDToID(r.OwnerID),
		DeceasedSalutation: r.DeceasedSalutation, DeceasedName: r.DeceasedName, DeathDate: pgconv.DateToTimePtr(r.DeathDate),
		Status: r.Status, Notes: r.Notes, CreatedAt: r.CreatedAt.Time.UTC(), UpdatedAt: r.UpdatedAt.Time.UTC(),
	}
	if d := pgconv.DateToTimePtr(r.ReportedOn); d != nil {
		c.ReportedOn = *d
	}
	if r.HeirCount.Valid {
		n := int(r.HeirCount.Int32)
		c.HeirCount = &n
	}
	if r.StatusChangedAt.Valid {
		t := r.StatusChangedAt.Time.UTC()
		c.StatusChangedAt = &t
	}
	return c
}

func (r *SqlcSuccessionCaseRepository) run(ctx context.Context, tenantID domain.ID, fn func(ctx context.Context, q *ownerdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, ownerdb.New(tx))
	})
}

// Get returns the owner's case (nil when none).
func (r *SqlcSuccessionCaseRepository) Get(ctx context.Context, tenantID, ownerID domain.ID) (*ownerDomain.SuccessionCase, error) {
	var out *ownerDomain.SuccessionCase
	err := r.run(ctx, tenantID, func(ctx context.Context, q *ownerdb.Queries) error {
		row, err := q.GetOwnerSuccessionCase(ctx, ownerdb.GetOwnerSuccessionCaseParams{TenantID: pgconv.IDToPgUUID(tenantID), OwnerID: pgconv.IDToPgUUID(ownerID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out = successionCaseFromRow(row)
		return nil
	})
	return out, err
}

// Save opens the owner's case or replaces its fields, and writes events in the same transaction.
func (r *SqlcSuccessionCaseRepository) Save(ctx context.Context, c *ownerDomain.SuccessionCase, userID domain.ID, events ...domain.DomainEvent) error {
	if c.ID.IsEmpty() {
		c.ID = domain.NewID()
	}
	params := ownerdb.UpsertOwnerSuccessionCaseParams{
		ID: pgconv.IDToPgUUID(c.ID), TenantID: pgconv.IDToPgUUID(c.TenantID), OwnerID: pgconv.IDToPgUUID(c.OwnerID),
		ReportedOn: pgconv.PgDatePtr(&c.ReportedOn), Status: c.Status, CreatedBy: pgconv.IDToPgUUID(userID),
		DeceasedSalutation: pgconv.PgText(c.DeceasedSalutation), DeceasedName: pgconv.PgText(c.DeceasedName),
		DeathDate: pgconv.PgDatePtr(c.DeathDate), Notes: pgconv.PgText(c.Notes),
	}
	if c.HeirCount != nil {
		params.HeirCount = pgtype.Int4{Int32: int32(*c.HeirCount), Valid: true}
	}
	if c.StatusChangedAt != nil {
		params.StatusChangedAt = pgtype.Timestamptz{Time: c.StatusChangedAt.UTC(), Valid: true}
		params.StatusChangedBy = pgconv.IDToPgUUID(userID)
	}
	return r.run(ctx, c.TenantID, func(ctx context.Context, q *ownerdb.Queries) error {
		if err := q.UpsertOwnerSuccessionCase(ctx, params); err != nil {
			return err
		}
		for _, e := range events {
			if err := r.outbox.SaveEventCtx(ctx, e); err != nil {
				return fmt.Errorf("failed to save event %s to outbox: %w", e.GetEventType(), err)
			}
		}
		return nil
	})
}

// ListOpen returns the tenant's cases that are not verified.
func (r *SqlcSuccessionCaseRepository) ListOpen(ctx context.Context, tenantID domain.ID) ([]ownerDomain.SuccessionCase, error) {
	out := []ownerDomain.SuccessionCase{}
	err := r.run(ctx, tenantID, func(ctx context.Context, q *ownerdb.Queries) error {
		rows, err := q.ListOpenOwnerSuccessionCases(ctx, pgconv.IDToPgUUID(tenantID))
		for _, row := range rows {
			out = append(out, *successionCaseFromRow(ownerdb.GetOwnerSuccessionCaseRow(row)))
		}
		return err
	})
	return out, err
}

// ListSuccessionOwners returns the tenant's succession owners (id and label).
func (r *SqlcSuccessionCaseRepository) ListSuccessionOwners(ctx context.Context, tenantID domain.ID) ([]ownerDomain.SuccessionOwner, error) {
	out := []ownerDomain.SuccessionOwner{}
	err := r.run(ctx, tenantID, func(ctx context.Context, q *ownerdb.Queries) error {
		rows, err := q.ListSuccessionOwners(ctx, pgconv.IDToPgUUID(tenantID))
		for _, row := range rows {
			out = append(out, ownerDomain.SuccessionOwner{OwnerID: pgconv.PgUUIDToID(row.ID), Label: row.CompanyName})
		}
		return err
	})
	return out, err
}

