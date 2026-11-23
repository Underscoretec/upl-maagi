package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/owner/application/interfaces"
	ownerDomain "maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// property_owner_repository.go — sqlc implementation of the property↔owner
// relationship repository (owner GORM-exit; static CRUD → sqlc/ownerdb). All
// methods are static, so all use the generated querier bound to
// database.RunInTenantTx (owner.property_owners is RLS-forced). NOTE: the domain
// PropertyOwner declares TitleDeedNumber + AcquisitionPrice + Documents that have
// no column here — mapped as zero, matching the prior GORM/pgx behaviour.
type propertyOwnerRepository struct {
	pilotPool *pgxpool.Pool
}

// NewPropertyOwnerRepository creates a new property owner repository (sqlc).
func NewPropertyOwnerRepository(pilotPool *pgxpool.Pool) interfaces.PropertyOwnerRepository {
	return &propertyOwnerRepository{pilotPool: pilotPool}
}

func (r *propertyOwnerRepository) tenant(ctx context.Context) string {
	return database.TenantFromContext(ctx)
}

func poFromRow(r ownerdb.GetPropertyOwnerByIDRow) *ownerDomain.PropertyOwner {
	po := &ownerDomain.PropertyOwner{
		OwnerID:             pgconv.PgUUIDToID(r.OwnerID),
		PropertyID:          pgconv.PgUUIDToID(r.PropertyID),
		OwnershipType:       ownerDomain.OwnershipType(pgconv.PgTextVal(r.OwnershipType)),
		OwnershipPercentage: pgconv.NumericToFloat(r.OwnershipPercentage),
		AcquisitionDate:     pgconv.DateToTime(r.StartDate),
		IsPrimary:           pgconv.PgBoolVal(r.IsPrimary),
		Active:              pgconv.PgBoolVal(r.IsActive),
		Notes:               pgconv.PgTextVal(r.Notes),
	}
	po.ID = pgconv.PgUUIDToID(r.ID)
	po.TenantID = pgconv.PgUUIDToID(r.TenantID)
	po.CreatedBy = pgconv.PgUUIDToID(r.CreatedBy)
	po.UpdatedBy = pgconv.PgUUIDToID(r.UpdatedBy)
	po.CreatedAt = pgconv.TimeFromTz(r.CreatedAt)
	po.UpdatedAt = pgconv.TimeFromTz(r.UpdatedAt)
	return po
}

func (r *propertyOwnerRepository) FindByID(ctx context.Context, id domain.ID) (*ownerDomain.PropertyOwner, error) {
	var result *ownerDomain.PropertyOwner
	err := database.RunInTenantTx(ctx, r.pilotPool, r.tenant(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, e := ownerdb.New(tx).GetPropertyOwnerByID(ctx, pgconv.IDToPgUUID(id))
			if errors.Is(e, pgx.ErrNoRows) {
				return nil
			}
			if e != nil {
				return e
			}
			result = poFromRow(row)
			return nil
		})
	return result, err
}

func (r *propertyOwnerRepository) FindByProperty(ctx context.Context, propertyID domain.ID) ([]*ownerDomain.PropertyOwner, error) {
	var out []*ownerDomain.PropertyOwner
	err := database.RunInTenantTx(ctx, r.pilotPool, r.tenant(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).ListPropertyOwnersByProperty(ctx, pgconv.IDToPgUUID(propertyID))
			if e != nil {
				return e
			}
			for _, row := range rows {
				out = append(out, poFromRow(ownerdb.GetPropertyOwnerByIDRow(row)))
			}
			return nil
		})
	return out, err
}

func (r *propertyOwnerRepository) FindByOwner(ctx context.Context, ownerID domain.ID) ([]*ownerDomain.PropertyOwner, error) {
	var out []*ownerDomain.PropertyOwner
	err := database.RunInTenantTx(ctx, r.pilotPool, r.tenant(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).ListPropertyOwnersByOwner(ctx, pgconv.IDToPgUUID(ownerID))
			if e != nil {
				return e
			}
			for _, row := range rows {
				out = append(out, poFromRow(ownerdb.GetPropertyOwnerByIDRow(row)))
			}
			return nil
		})
	return out, err
}

func (r *propertyOwnerRepository) FindByPropertyAndOwner(ctx context.Context, propertyID, ownerID domain.ID) (*ownerDomain.PropertyOwner, error) {
	var result *ownerDomain.PropertyOwner
	err := database.RunInTenantTx(ctx, r.pilotPool, r.tenant(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, e := ownerdb.New(tx).GetPropertyOwnerByPropertyAndOwner(ctx, ownerdb.GetPropertyOwnerByPropertyAndOwnerParams{
				PropertyID: pgconv.IDToPgUUID(propertyID), OwnerID: pgconv.IDToPgUUID(ownerID),
			})
			if errors.Is(e, pgx.ErrNoRows) {
				return nil
			}
			if e != nil {
				return e
			}
			result = poFromRow(ownerdb.GetPropertyOwnerByIDRow(row))
			return nil
		})
	return result, err
}

func (r *propertyOwnerRepository) Create(ctx context.Context, po *ownerDomain.PropertyOwner) error {
	now := time.Now().UTC()
	if po.CreatedAt.IsZero() {
		po.CreatedAt = now
	}
	po.UpdatedAt = now
	updatedBy := po.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = po.CreatedBy
	}
	tenant := po.TenantID.String()
	if tenant == "" {
		tenant = r.tenant(ctx)
	}
	return database.RunInTenantTx(ctx, r.pilotPool, tenant, database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := ownerdb.New(tx).CreatePropertyOwner(ctx, ownerdb.CreatePropertyOwnerParams{
				ID:                  pgconv.IDToPgUUID(po.ID),
				TenantID:            pgconv.IDToPgUUID(po.TenantID),
				CreatedBy:           pgconv.IDToPgUUID(po.CreatedBy),
				UpdatedBy:           pgconv.IDOrNull(updatedBy),
				CreatedAt:           pgconv.PgTimestamptz(po.CreatedAt),
				UpdatedAt:           pgconv.PgTimestamptz(po.UpdatedAt),
				OwnerID:             pgconv.IDToPgUUID(po.OwnerID),
				PropertyID:          pgconv.IDToPgUUID(po.PropertyID),
				OwnershipType:       pgconv.PgText(string(po.OwnershipType)),
				OwnershipPercentage: pgconv.PgNumeric(po.OwnershipPercentage),
				StartDate:           pgconv.PgDate(po.AcquisitionDate),
				IsPrimary:           pgconv.PgBool(po.IsPrimary),
				IsActive:            pgconv.PgBool(po.Active),
				Notes:               pgconv.PgText(po.Notes),
			}); err != nil {
				return fmt.Errorf("create property_owner (sqlc): %w", err)
			}
			return nil
		})
}

func (r *propertyOwnerRepository) Update(ctx context.Context, po *ownerDomain.PropertyOwner) error {
	po.UpdatedAt = time.Now().UTC()
	tenant := po.TenantID.String()
	if tenant == "" {
		tenant = r.tenant(ctx)
	}
	return database.RunInTenantTx(ctx, r.pilotPool, tenant, database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := ownerdb.New(tx).UpdatePropertyOwner(ctx, ownerdb.UpdatePropertyOwnerParams{
				ID:                  pgconv.IDToPgUUID(po.ID),
				UpdatedBy:           pgconv.IDOrNull(po.UpdatedBy),
				UpdatedAt:           pgconv.PgTimestamptz(po.UpdatedAt),
				OwnerID:             pgconv.IDToPgUUID(po.OwnerID),
				PropertyID:          pgconv.IDToPgUUID(po.PropertyID),
				OwnershipType:       pgconv.PgText(string(po.OwnershipType)),
				OwnershipPercentage: pgconv.PgNumeric(po.OwnershipPercentage),
				StartDate:           pgconv.PgDate(po.AcquisitionDate),
				IsPrimary:           pgconv.PgBool(po.IsPrimary),
				IsActive:            pgconv.PgBool(po.Active),
				Notes:               pgconv.PgText(po.Notes),
			}); err != nil {
				return fmt.Errorf("update property_owner (sqlc): %w", err)
			}
			return nil
		})
}

func (r *propertyOwnerRepository) Delete(ctx context.Context, id domain.ID) error {
	return database.RunInTenantTx(ctx, r.pilotPool, r.tenant(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return ownerdb.New(tx).SoftDeletePropertyOwner(ctx, pgconv.IDToPgUUID(id))
		})
}

func (r *propertyOwnerRepository) GetTotalOwnershipPercentage(ctx context.Context, propertyID domain.ID) (float64, error) {
	var total float64
	err := database.RunInTenantTx(ctx, r.pilotPool, r.tenant(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, e := ownerdb.New(tx).SumActiveOwnershipPercentage(ctx, pgconv.IDToPgUUID(propertyID))
			if e != nil {
				return e
			}
			total = pgconv.NumericToFloat(n)
			return nil
		})
	return total, err
}
