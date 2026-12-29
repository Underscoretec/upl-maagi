package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	rentalDomain "maagi/internal/modules/rental/domain"
	rentalsqlc "maagi/internal/modules/rental/infrastructure/sqlc"
	rentaldb "maagi/internal/modules/rental/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// RenterPartyRoleRepositoryImpl stores renter representatives (rental.renter_party_roles) with sqlc, in the tenant's
// transaction (row-level security).
type RenterPartyRoleRepositoryImpl struct {
	pool *pgxpool.Pool
}

var _ rentalDomain.RenterPartyRoleRepository = (*RenterPartyRoleRepositoryImpl)(nil)

// NewRenterPartyRoleRepository constructs the repository.
func NewRenterPartyRoleRepository(pool *pgxpool.Pool) *RenterPartyRoleRepositoryImpl {
	return &RenterPartyRoleRepositoryImpl{pool: pool}
}

func (r *RenterPartyRoleRepositoryImpl) run(ctx context.Context, tenantID domain.ID, fn func(q *rentaldb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(rentalsqlc.NewQuerier(tx))
	})
}

func renterPartyRoleFromRow(r rentaldb.ListRenterPartyRolesRow) rentalDomain.RenterPartyRole {
	return rentalDomain.RenterPartyRole{
		ID: pgconv.PgUUIDToID(r.ID), TenantID: pgconv.PgUUIDToID(r.TenantID), RenterID: pgconv.PgUUIDToID(r.RenterID),
		Role: r.Role, Salutation: r.Salutation, FullName: r.FullName, Phone: r.Phone, Email: r.Email,
		IsPrimary: r.IsPrimary, EffectiveFrom: pgconv.DateToTimePtr(r.EffectiveFrom), EffectiveTo: pgconv.DateToTimePtr(r.EffectiveTo),
		VerificationStatus: r.VerificationStatus, EvidenceFileID: pgconv.PgUUIDToIDPtr(r.EvidenceFileID), Notes: r.Notes,
		CreatedAt: r.CreatedAt.Time.UTC(), UpdatedAt: r.UpdatedAt.Time.UTC(),
	}
}

// List returns a renter's representatives: active first, primaries first.
func (r *RenterPartyRoleRepositoryImpl) List(ctx context.Context, tenantID, renterID domain.ID) ([]rentalDomain.RenterPartyRole, error) {
	out := []rentalDomain.RenterPartyRole{}
	err := r.run(ctx, tenantID, func(q *rentaldb.Queries) error {
		rows, err := q.ListRenterPartyRoles(ctx, rentaldb.ListRenterPartyRolesParams{TenantID: pgconv.IDToPgUUID(tenantID), RenterID: pgconv.IDToPgUUID(renterID)})
		for _, row := range rows {
			out = append(out, renterPartyRoleFromRow(row))
		}
		return err
	})
	return out, err
}

// Get returns one representative of a renter (nil when not found).
func (r *RenterPartyRoleRepositoryImpl) Get(ctx context.Context, tenantID, renterID, id domain.ID) (*rentalDomain.RenterPartyRole, error) {
	var out *rentalDomain.RenterPartyRole
	err := r.run(ctx, tenantID, func(q *rentaldb.Queries) error {
		row, err := q.GetRenterPartyRole(ctx, rentaldb.GetRenterPartyRoleParams{TenantID: pgconv.IDToPgUUID(tenantID), RenterID: pgconv.IDToPgUUID(renterID), ID: pgconv.IDToPgUUID(id)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		p := renterPartyRoleFromRow(rentaldb.ListRenterPartyRolesRow(row))
		out = &p
		return nil
	})
	return out, err
}

// Create inserts a representative; a primary one makes the role's other active primary step down. The
// renter's contact mirror follows mirrorRole's primary person.
func (r *RenterPartyRoleRepositoryImpl) Create(ctx context.Context, p *rentalDomain.RenterPartyRole, userID domain.ID, mirrorRole string) error {
	if p.ID.IsEmpty() {
		p.ID = domain.NewID()
	}
	return r.run(ctx, p.TenantID, func(q *rentaldb.Queries) error {
		if p.IsPrimary && p.EffectiveTo == nil {
			if err := q.ClearRenterPartyRolePrimary(ctx, rentaldb.ClearRenterPartyRolePrimaryParams{
				TenantID: pgconv.IDToPgUUID(p.TenantID), RenterID: pgconv.IDToPgUUID(p.RenterID), Role: p.Role, UpdatedBy: pgconv.IDToPgUUID(userID),
			}); err != nil {
				return err
			}
		}
		if err := q.InsertRenterPartyRole(ctx, rentaldb.InsertRenterPartyRoleParams{
			ID: pgconv.IDToPgUUID(p.ID), TenantID: pgconv.IDToPgUUID(p.TenantID), RenterID: pgconv.IDToPgUUID(p.RenterID),
			Role: p.Role, FullName: p.FullName, IsPrimary: p.IsPrimary, VerificationStatus: p.VerificationStatus,
			CreatedBy: pgconv.IDToPgUUID(userID), Salutation: pgconv.PgText(p.Salutation), Phone: pgconv.PgText(p.Phone),
			Email: pgconv.PgText(p.Email), EffectiveFrom: pgconv.PgDatePtr(p.EffectiveFrom), EffectiveTo: pgconv.PgDatePtr(p.EffectiveTo),
			EvidenceFileID: pgconv.IDPtrToPgUUID(p.EvidenceFileID), Notes: pgconv.PgText(p.Notes),
		}); err != nil {
			return err
		}
		return syncRenterContactMirror(ctx, q, p.TenantID, p.RenterID, mirrorRole)
	})
}

// Update replaces a representative's fields (not found → ErrCodeRepresentativeNotFound).
func (r *RenterPartyRoleRepositoryImpl) Update(ctx context.Context, p *rentalDomain.RenterPartyRole, userID domain.ID, mirrorRole string) error {
	return r.run(ctx, p.TenantID, func(q *rentaldb.Queries) error {
		if p.IsPrimary && p.EffectiveTo == nil {
			if err := q.ClearRenterPartyRolePrimary(ctx, rentaldb.ClearRenterPartyRolePrimaryParams{
				TenantID: pgconv.IDToPgUUID(p.TenantID), RenterID: pgconv.IDToPgUUID(p.RenterID), Role: p.Role, UpdatedBy: pgconv.IDToPgUUID(userID),
			}); err != nil {
				return err
			}
		}
		n, err := q.UpdateRenterPartyRole(ctx, rentaldb.UpdateRenterPartyRoleParams{
			TenantID: pgconv.IDToPgUUID(p.TenantID), RenterID: pgconv.IDToPgUUID(p.RenterID), ID: pgconv.IDToPgUUID(p.ID),
			FullName: p.FullName, IsPrimary: p.IsPrimary, VerificationStatus: p.VerificationStatus, UpdatedBy: pgconv.IDToPgUUID(userID),
			Salutation: pgconv.PgText(p.Salutation), Phone: pgconv.PgText(p.Phone), Email: pgconv.PgText(p.Email),
			EffectiveFrom: pgconv.PgDatePtr(p.EffectiveFrom), EffectiveTo: pgconv.PgDatePtr(p.EffectiveTo),
			EvidenceFileID: pgconv.IDPtrToPgUUID(p.EvidenceFileID), Notes: pgconv.PgText(p.Notes),
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.NewDomainError(rentalDomain.ErrCodeRenterRepresentativeNotFound, "representative not found")
		}
		return syncRenterContactMirror(ctx, q, p.TenantID, p.RenterID, mirrorRole)
	})
}

// Delete removes a representative (not found → ErrCodeRepresentativeNotFound).
func (r *RenterPartyRoleRepositoryImpl) Delete(ctx context.Context, tenantID, renterID, id, userID domain.ID, mirrorRole string) error {
	return r.run(ctx, tenantID, func(q *rentaldb.Queries) error {
		n, err := q.DeleteRenterPartyRole(ctx, rentaldb.DeleteRenterPartyRoleParams{TenantID: pgconv.IDToPgUUID(tenantID), RenterID: pgconv.IDToPgUUID(renterID), ID: pgconv.IDToPgUUID(id)})
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.NewDomainError(rentalDomain.ErrCodeRenterRepresentativeNotFound, "representative not found")
		}
		return syncRenterContactMirror(ctx, q, tenantID, renterID, mirrorRole)
	})
}

// syncRenterContactMirror sets the renter's contact_person_name to mirrorRole's active primary person (and,
// for an organisation, whose mirror is the legal representative, salutation to that person's title), or
// clears them when there is none, so naming keeps following the representatives.
func syncRenterContactMirror(ctx context.Context, q *rentaldb.Queries, tenantID, renterID domain.ID, mirrorRole string) error {
	rows, err := q.ListRenterPartyRoles(ctx, rentaldb.ListRenterPartyRolesParams{TenantID: pgconv.IDToPgUUID(tenantID), RenterID: pgconv.IDToPgUUID(renterID)})
	if err != nil {
		return err
	}
	var name, title pgtype.Text
	for _, row := range rows {
		if row.Role == mirrorRole && row.IsPrimary && !row.EffectiveTo.Valid {
			name, title = pgconv.PgText(row.FullName), pgconv.PgText(row.Salutation)
			break
		}
	}
	if mirrorRole == rentalDomain.RenterRoleLegalRepresentative {
		return q.SetRenterContactMirrorWithTitle(ctx, rentaldb.SetRenterContactMirrorWithTitleParams{
			TenantID: pgconv.IDToPgUUID(tenantID), ID: pgconv.IDToPgUUID(renterID), ContactPersonName: name, Salutation: title,
		})
	}
	return q.SetRenterContactMirror(ctx, rentaldb.SetRenterContactMirrorParams{
		TenantID: pgconv.IDToPgUUID(tenantID), ID: pgconv.IDToPgUUID(renterID), ContactPersonName: name,
	})
}
