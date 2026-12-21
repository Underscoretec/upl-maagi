package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// property_fiscal_profile_repository.go — sqlc/pgx implementation of
// interfaces.PropertyFiscalProfileRepository (tax.property_fiscal_profiles, FORCE RLS). Calls run
// ctx-only via database.InTenantTx so they stand alone and enlist in a service's WithinTenantTx
// unit-of-work (close the open version + insert the new one atomically).

// SqlcPropertyFiscalProfileRepository implements interfaces.PropertyFiscalProfileRepository.
type SqlcPropertyFiscalProfileRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcPropertyFiscalProfileRepository creates the repository over the RLS-fenced pgx pool.
func NewSqlcPropertyFiscalProfileRepository(pool *pgxpool.Pool) *SqlcPropertyFiscalProfileRepository {
	return &SqlcPropertyFiscalProfileRepository{pool: pool}
}

var _ interfaces.PropertyFiscalProfileRepository = (*SqlcPropertyFiscalProfileRepository)(nil)

// Create inserts a new fiscal profile version. A second open version for the same property or unit is
// refused by the partial unique index and reported as a conflict.
func (r *SqlcPropertyFiscalProfileRepository) Create(ctx context.Context, p *domain.PropertyFiscalProfile) error {
	err := database.InTenantTx(ctx, r.pool, p.TenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return taxsqlc.NewQuerier(tx).CreatePropertyFiscalProfile(ctx, taxdb.CreatePropertyFiscalProfileParams{
			ID:                       idToPgUUID(p.ID),
			TenantID:                 idToPgUUID(p.TenantID),
			PropertyID:               idToPgUUID(p.PropertyID),
			UnitID:                   idPtrToPgUUID(p.UnitID),
			EffectiveFrom:            pgDate(p.EffectiveFrom),
			EffectiveTo:              pgDateFromPtr(p.EffectiveTo),
			AuthorityFiscalReference: p.AuthorityFiscalReference,
			LandTitleNumber:          p.LandTitleNumber,
			CadastralReference:       p.CadastralReference,
			LandAreaSqm:              pgFloat8FromPtr(p.LandAreaSqm),
			BuiltAreaSqm:             pgFloat8FromPtr(p.BuiltAreaSqm),
			CompletionDate:           pgDateFromPtr(p.CompletionDate),
			DevelopmentStatus:        string(p.DevelopmentStatus),
			PropertyUse:              string(p.Use),
			ExemptionNotes:           p.ExemptionNotes,
			ChangeReason:             p.ChangeReason,
			AssetHolding:             assetHoldingText(p.AssetHolding),
			CreatedBy:                idToPgUUID(p.CreatedBy),
			CreatedAt:                pgTimestamptz(p.CreatedAt),
		})
	})
	if database.IsUniqueViolation(err, "") {
		return domain.NewFiscalError(domain.ErrCodeFiscalProfileConflict, "an open fiscal profile already exists for this property")
	}
	return err
}

// GetByID returns a version by id.
func (r *SqlcPropertyFiscalProfileRepository) GetByID(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.PropertyFiscalProfile, error) {
	var out *domain.PropertyFiscalProfile
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		row, err := taxsqlc.NewQuerier(tx).GetPropertyFiscalProfileByID(ctx, taxdb.GetPropertyFiscalProfileByIDParams{
			ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID),
		})
		if err != nil {
			return err
		}
		out = rowToPropertyFiscalProfile(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.NewFiscalError(domain.ErrCodeFiscalProfileNotFound, "fiscal profile "+id.String())
	}
	return out, err
}

// GetOpen returns the open version for a property or unit (nil, nil when none).
func (r *SqlcPropertyFiscalProfileRepository) GetOpen(ctx context.Context, tenantID, propertyID sharedDomain.ID, unitID *sharedDomain.ID) (*domain.PropertyFiscalProfile, error) {
	var out *domain.PropertyFiscalProfile
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		row, err := taxsqlc.NewQuerier(tx).GetOpenPropertyFiscalProfile(ctx, taxdb.GetOpenPropertyFiscalProfileParams{
			TenantID: idToPgUUID(tenantID), PropertyID: idToPgUUID(propertyID), UnitID: idPtrToPgUUID(unitID),
		})
		if err != nil {
			return err
		}
		out = rowToPropertyFiscalProfile(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// ListByProperty returns every version for a property (its units included), newest first.
func (r *SqlcPropertyFiscalProfileRepository) ListByProperty(ctx context.Context, tenantID, propertyID sharedDomain.ID) ([]*domain.PropertyFiscalProfile, error) {
	var out []*domain.PropertyFiscalProfile
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).ListPropertyFiscalProfilesByProperty(ctx, taxdb.ListPropertyFiscalProfilesByPropertyParams{
			TenantID: idToPgUUID(tenantID), PropertyID: idToPgUUID(propertyID),
		})
		if err != nil {
			return err
		}
		out = make([]*domain.PropertyFiscalProfile, len(rows))
		for i := range rows {
			out[i] = rowToPropertyFiscalProfile(rows[i])
		}
		return nil
	})
	return out, err
}

// Close persists the end date of a superseded version. Only an open version can be closed.
func (r *SqlcPropertyFiscalProfileRepository) Close(ctx context.Context, p *domain.PropertyFiscalProfile) error {
	if p.EffectiveTo == nil || p.ClosedAt == nil {
		return domain.NewFiscalError(domain.ErrCodeFiscalProfileClosed, "version has no end date to persist")
	}
	return database.InTenantTx(ctx, r.pool, p.TenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).ClosePropertyFiscalProfile(ctx, taxdb.ClosePropertyFiscalProfileParams{
			ID:          idToPgUUID(p.ID),
			TenantID:    idToPgUUID(p.TenantID),
			EffectiveTo: pgDate(*p.EffectiveTo),
			ClosedBy:    idPtrToPgUUID(p.ClosedBy),
			ClosedAt:    pgTimestamptz(*p.ClosedAt),
		})
		if err != nil {
			return err
		}
		if rows == 0 {
			return domain.NewFiscalError(domain.ErrCodeFiscalProfileClosed, "version is closed already or does not exist")
		}
		return nil
	})
}

func pgFloat8FromPtr(v *float64) pgtype.Float8 {
	if v == nil {
		return pgtype.Float8{}
	}
	return pgtype.Float8{Float64: *v, Valid: true}
}

func float8Ptr(v pgtype.Float8) *float64 {
	if !v.Valid {
		return nil
	}
	f := v.Float64
	return &f
}

func rowToPropertyFiscalProfile(r taxdb.TaxPropertyFiscalProfile) *domain.PropertyFiscalProfile {
	p := &domain.PropertyFiscalProfile{
		ID:            pgUUIDToID(r.ID),
		TenantID:      pgUUIDToID(r.TenantID),
		PropertyID:    pgUUIDToID(r.PropertyID),
		UnitID:        pgUUIDToIDPtr(r.UnitID),
		EffectiveFrom: r.EffectiveFrom.Time,
		EffectiveTo:   dateToTimePtr(r.EffectiveTo),
		FiscalFacts: domain.FiscalFacts{
			AuthorityFiscalReference: r.AuthorityFiscalReference,
			LandTitleNumber:          r.LandTitleNumber,
			CadastralReference:       r.CadastralReference,
			LandAreaSqm:              float8Ptr(r.LandAreaSqm),
			BuiltAreaSqm:             float8Ptr(r.BuiltAreaSqm),
			CompletionDate:           dateToTimePtr(r.CompletionDate),
			DevelopmentStatus:        domain.DevelopmentStatus(r.DevelopmentStatus),
			Use:                      domain.PropertyUse(r.PropertyUse),
			ExemptionNotes:           r.ExemptionNotes,
			AssetHolding:             domain.AssetHolding(r.AssetHolding.String),
		},
		CreatedBy:    pgUUIDToID(r.CreatedBy),
		CreatedAt:    tstzToTime(r.CreatedAt),
		ClosedBy:     pgUUIDToIDPtr(r.ClosedBy),
		ClosedAt:     tstzToTimePtr(r.ClosedAt),
		ChangeReason: r.ChangeReason,
	}
	return p
}

// assetHoldingText maps the holding to its nullable column: not set is NULL.
func assetHoldingText(h domain.AssetHolding) pgtype.Text {
	if h == "" {
		return pgtype.Text{}
	}
	return pgText(string(h))
}
