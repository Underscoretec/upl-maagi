package repositories

import (
	"context"
	"errors"
	"strings"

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

// declaration_fee_reader.go — read side of the declaration fee features (tenant-scoped, RLS):
// the owner type that seeds a taxpayer profile's type, and the annual rental value of every property
// for a fiscal year in one query.

// SqlcDeclarationFeeReader implements interfaces.DeclarationFeeReader.
type SqlcDeclarationFeeReader struct {
	pool *pgxpool.Pool
}

// NewSqlcDeclarationFeeReader creates the reader over the RLS-fenced pgx pool.
func NewSqlcDeclarationFeeReader(pool *pgxpool.Pool) *SqlcDeclarationFeeReader {
	return &SqlcDeclarationFeeReader{pool: pool}
}

var _ interfaces.DeclarationFeeReader = (*SqlcDeclarationFeeReader)(nil)

// OwnerLegalForm returns the owner's legal form ("" when none or when the owner is not found).
func (r *SqlcDeclarationFeeReader) OwnerLegalForm(ctx context.Context, tenantID, ownerID sharedDomain.ID) (string, error) {
	var out string
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		lf, err := taxsqlc.NewQuerier(tx).GetOwnerLegalFormByID(ctx, taxdb.GetOwnerLegalFormByIDParams{
			ID: idToPgUUID(ownerID), TenantID: idToPgUUID(tenantID),
		})
		out = lf
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return out, err
}

// OwnerType returns the owner's type ("" when the owner is not found).
func (r *SqlcDeclarationFeeReader) OwnerType(ctx context.Context, tenantID, ownerID sharedDomain.ID) (string, error) {
	var out string
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		t, err := taxsqlc.NewQuerier(tx).GetOwnerTypeByID(ctx, taxdb.GetOwnerTypeByIDParams{
			ID: idToPgUUID(ownerID), TenantID: idToPgUUID(tenantID),
		})
		if err != nil {
			return err
		}
		out = t
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return out, err
}

// OwnerNames returns the names of the given owners, keyed by owner ID, in one query.
func (r *SqlcDeclarationFeeReader) OwnerNames(ctx context.Context, tenantID sharedDomain.ID, ownerIDs []sharedDomain.ID) (map[sharedDomain.ID]interfaces.OwnerName, error) {
	out := make(map[sharedDomain.ID]interfaces.OwnerName, len(ownerIDs))
	if len(ownerIDs) == 0 {
		return out, nil
	}
	ids := make([]pgtype.UUID, len(ownerIDs))
	for i, id := range ownerIDs {
		ids[i] = idToPgUUID(id)
	}
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).ListOwnerNamesByIDs(ctx, taxdb.ListOwnerNamesByIDsParams{
			TenantID: idToPgUUID(tenantID), Ids: ids,
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out[pgUUIDToID(row.ID)] = interfaces.OwnerName{Name: row.OwnerName, Salutation: row.OwnerSalutation, OwnerType: row.OwnerType}
		}
		return nil
	})
	return out, err
}

// PropertyOwnerID returns the owner of a property (the zero ID when the property is not found).
func (r *SqlcDeclarationFeeReader) PropertyOwnerID(ctx context.Context, tenantID, propertyID sharedDomain.ID) (sharedDomain.ID, error) {
	var out sharedDomain.ID
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		id, err := taxsqlc.NewQuerier(tx).GetPropertyOwnerID(ctx, taxdb.GetPropertyOwnerIDParams{
			ID: idToPgUUID(propertyID), TenantID: idToPgUUID(tenantID),
		})
		if err != nil {
			return err
		}
		out = pgUUIDToID(id)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return sharedDomain.ID{}, nil
	}
	return out, err
}

// ListRentalValues returns, for every property with rent in the year, its annual rental value in minor
// units of the currency, its owner's fee override and status, and whether it matches the search text.
func (r *SqlcDeclarationFeeReader) ListRentalValues(ctx context.Context, tenantID sharedDomain.ID, year int, currency, jurisdictionCode, search string) ([]interfaces.PropertyRentalValue, error) {
	var q pgtype.Text
	if search = strings.TrimSpace(search); search != "" {
		q = pgtype.Text{String: search, Valid: true}
	}
	var out []interfaces.PropertyRentalValue
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).ListPropertyRentalValuesForYear(ctx, taxdb.ListPropertyRentalValuesForYearParams{
			TenantID: idToPgUUID(tenantID), Year: int32(year), Currency: currency, JurisdictionCode: jurisdictionCode, Search: q,
		})
		if err != nil {
			return err
		}
		out = make([]interfaces.PropertyRentalValue, len(rows))
		for i, row := range rows {
			v := interfaces.PropertyRentalValue{
				PropertyID:        pgUUIDToID(row.PropertyID),
				PropertyTitle:     row.PropertyTitle,
				PropertyCode:      textVal(row.PropertyCode),
				OwnerID:           pgUUIDToID(row.OwnerID),
				OwnerName:         row.OwnerName,
				OwnerSalutation:   row.OwnerSalutation,
				OwnerCode:         textVal(row.OwnerCode),
				OwnerStatus:       row.OwnerStatus,
				MatchesSearch:     row.MatchesSearch,
				TaxpayerType:      domain.TaxpayerType(row.TaxpayerType.String),
				AnnualRentalValue: row.AnnualRentalValue,
			}
			if row.DeclarationFeePolicy.Valid {
				kind := domain.FeePolicyKind(row.DeclarationFeePolicy.String)
				p := domain.FeePolicy{Kind: kind}
				if row.DeclarationFeeDiscountPercent.Valid {
					p.DiscountPercent = int(row.DeclarationFeeDiscountPercent.Int16)
				}
				v.OwnerOverride = &p
			}
			out[i] = v
		}
		return nil
	})
	return out, err
}
