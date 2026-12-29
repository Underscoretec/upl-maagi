package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	ownerDomain "maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// SqlcPartyRoleRepository stores owner representatives (owner.party_roles) with sqlc, in the tenant's
// transaction (row-level security).
type SqlcPartyRoleRepository struct {
	pool *pgxpool.Pool
}

var _ ownerDomain.PartyRoleRepository = (*SqlcPartyRoleRepository)(nil)

// NewSqlcPartyRoleRepository constructs the repository.
func NewSqlcPartyRoleRepository(pool *pgxpool.Pool) *SqlcPartyRoleRepository {
	return &SqlcPartyRoleRepository{pool: pool}
}

func (r *SqlcPartyRoleRepository) run(ctx context.Context, tenantID domain.ID, fn func(q *ownerdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ownerdb.New(tx))
	})
}

func partyRoleFromRow(r ownerdb.ListOwnerPartyRolesRow) ownerDomain.PartyRole {
	return ownerDomain.PartyRole{
		ID: pgconv.PgUUIDToID(r.ID), TenantID: pgconv.PgUUIDToID(r.TenantID), OwnerID: pgconv.PgUUIDToID(r.OwnerID),
		Role: r.Role, Salutation: r.Salutation, FullName: r.FullName, Phone: r.Phone, Email: r.Email,
		IsPrimary: r.IsPrimary, EffectiveFrom: pgconv.DateToTimePtr(r.EffectiveFrom), EffectiveTo: pgconv.DateToTimePtr(r.EffectiveTo),
		VerificationStatus: r.VerificationStatus, EvidenceFileID: pgconv.PgUUIDToIDPtr(r.EvidenceFileID), Notes: r.Notes,
		Capacity: r.Capacity, CreatedAt: r.CreatedAt.Time.UTC(), UpdatedAt: r.UpdatedAt.Time.UTC(),
	}
}

// List returns an owner's representatives: active first, primaries first.
func (r *SqlcPartyRoleRepository) List(ctx context.Context, tenantID, ownerID domain.ID) ([]ownerDomain.PartyRole, error) {
	out := []ownerDomain.PartyRole{}
	err := r.run(ctx, tenantID, func(q *ownerdb.Queries) error {
		rows, err := q.ListOwnerPartyRoles(ctx, ownerdb.ListOwnerPartyRolesParams{TenantID: pgconv.IDToPgUUID(tenantID), OwnerID: pgconv.IDToPgUUID(ownerID)})
		for _, row := range rows {
			out = append(out, partyRoleFromRow(row))
		}
		return err
	})
	return out, err
}

// Get returns one representative of an owner (nil when not found).
func (r *SqlcPartyRoleRepository) Get(ctx context.Context, tenantID, ownerID, id domain.ID) (*ownerDomain.PartyRole, error) {
	var out *ownerDomain.PartyRole
	err := r.run(ctx, tenantID, func(q *ownerdb.Queries) error {
		row, err := q.GetOwnerPartyRole(ctx, ownerdb.GetOwnerPartyRoleParams{TenantID: pgconv.IDToPgUUID(tenantID), OwnerID: pgconv.IDToPgUUID(ownerID), ID: pgconv.IDToPgUUID(id)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		p := partyRoleFromRow(ownerdb.ListOwnerPartyRolesRow(row))
		out = &p
		return nil
	})
	return out, err
}

// Create inserts a representative; a primary one makes the role's other active primary step down. The
// owner's manager mirror follows mirrorRole's primary person.
func (r *SqlcPartyRoleRepository) Create(ctx context.Context, p *ownerDomain.PartyRole, userID domain.ID, mirrorRole string) error {
	if p.ID.IsEmpty() {
		p.ID = domain.NewID()
	}
	return r.run(ctx, p.TenantID, func(q *ownerdb.Queries) error {
		if p.IsPrimary && p.EffectiveTo == nil {
			if err := q.ClearOwnerPartyRolePrimary(ctx, ownerdb.ClearOwnerPartyRolePrimaryParams{
				TenantID: pgconv.IDToPgUUID(p.TenantID), OwnerID: pgconv.IDToPgUUID(p.OwnerID), Role: p.Role, UpdatedBy: pgconv.IDToPgUUID(userID),
			}); err != nil {
				return err
			}
		}
		if err := q.InsertOwnerPartyRole(ctx, ownerdb.InsertOwnerPartyRoleParams{
			ID: pgconv.IDToPgUUID(p.ID), TenantID: pgconv.IDToPgUUID(p.TenantID), OwnerID: pgconv.IDToPgUUID(p.OwnerID),
			Role: p.Role, FullName: p.FullName, IsPrimary: p.IsPrimary, VerificationStatus: p.VerificationStatus,
			CreatedBy: pgconv.IDToPgUUID(userID), Salutation: pgconv.PgText(p.Salutation), Phone: pgconv.PgText(p.Phone),
			Email: pgconv.PgText(p.Email), EffectiveFrom: pgconv.PgDatePtr(p.EffectiveFrom), EffectiveTo: pgconv.PgDatePtr(p.EffectiveTo),
			EvidenceFileID: pgconv.IDPtrToPgUUID(p.EvidenceFileID), Notes: pgconv.PgText(p.Notes),
			Capacity: pgconv.PgText(p.Capacity),
		}); err != nil {
			return err
		}
		return syncManagerMirror(ctx, q, p.TenantID, p.OwnerID, mirrorRole)
	})
}

// Update replaces a representative's fields (not found → ErrCodeRepresentativeNotFound).
func (r *SqlcPartyRoleRepository) Update(ctx context.Context, p *ownerDomain.PartyRole, userID domain.ID, mirrorRole string) error {
	return r.run(ctx, p.TenantID, func(q *ownerdb.Queries) error {
		if p.IsPrimary && p.EffectiveTo == nil {
			if err := q.ClearOwnerPartyRolePrimary(ctx, ownerdb.ClearOwnerPartyRolePrimaryParams{
				TenantID: pgconv.IDToPgUUID(p.TenantID), OwnerID: pgconv.IDToPgUUID(p.OwnerID), Role: p.Role, UpdatedBy: pgconv.IDToPgUUID(userID),
			}); err != nil {
				return err
			}
		}
		n, err := q.UpdateOwnerPartyRole(ctx, ownerdb.UpdateOwnerPartyRoleParams{
			TenantID: pgconv.IDToPgUUID(p.TenantID), OwnerID: pgconv.IDToPgUUID(p.OwnerID), ID: pgconv.IDToPgUUID(p.ID),
			FullName: p.FullName, IsPrimary: p.IsPrimary, VerificationStatus: p.VerificationStatus, UpdatedBy: pgconv.IDToPgUUID(userID),
			Salutation: pgconv.PgText(p.Salutation), Phone: pgconv.PgText(p.Phone), Email: pgconv.PgText(p.Email),
			EffectiveFrom: pgconv.PgDatePtr(p.EffectiveFrom), EffectiveTo: pgconv.PgDatePtr(p.EffectiveTo),
			EvidenceFileID: pgconv.IDPtrToPgUUID(p.EvidenceFileID), Notes: pgconv.PgText(p.Notes),
			Capacity: pgconv.PgText(p.Capacity),
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.NewDomainError(ownerDomain.ErrCodeRepresentativeNotFound, "representative not found")
		}
		return syncManagerMirror(ctx, q, p.TenantID, p.OwnerID, mirrorRole)
	})
}

// Delete removes a representative (not found → ErrCodeRepresentativeNotFound).
func (r *SqlcPartyRoleRepository) Delete(ctx context.Context, tenantID, ownerID, id, userID domain.ID, mirrorRole string) error {
	return r.run(ctx, tenantID, func(q *ownerdb.Queries) error {
		n, err := q.DeleteOwnerPartyRole(ctx, ownerdb.DeleteOwnerPartyRoleParams{TenantID: pgconv.IDToPgUUID(tenantID), OwnerID: pgconv.IDToPgUUID(ownerID), ID: pgconv.IDToPgUUID(id)})
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.NewDomainError(ownerDomain.ErrCodeRepresentativeNotFound, "representative not found")
		}
		return syncManagerMirror(ctx, q, tenantID, ownerID, mirrorRole)
	})
}

// syncManagerMirror sets the owner's manager_name / manager_salutation to mirrorRole's active primary
// person, or clears them when there is none, so naming keeps following the representatives.
func syncManagerMirror(ctx context.Context, q *ownerdb.Queries, tenantID, ownerID domain.ID, mirrorRole string) error {
	rows, err := q.ListOwnerPartyRoles(ctx, ownerdb.ListOwnerPartyRolesParams{TenantID: pgconv.IDToPgUUID(tenantID), OwnerID: pgconv.IDToPgUUID(ownerID)})
	if err != nil {
		return err
	}
	params := ownerdb.SetOwnerManagerMirrorParams{TenantID: pgconv.IDToPgUUID(tenantID), ID: pgconv.IDToPgUUID(ownerID)}
	for _, row := range rows {
		if row.Role == mirrorRole && row.IsPrimary && !row.EffectiveTo.Valid {
			params.ManagerName = pgconv.PgText(row.FullName)
			params.ManagerSalutation = pgconv.PgText(row.Salutation)
			break
		}
	}
	return q.SetOwnerManagerMirror(ctx, params)
}
