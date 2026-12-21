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

// taxable_asset_repository.go — sqlc/pgx implementation of interfaces.TaxableAssetRepository
// (tax.taxable_assets and tax.taxable_asset_properties, both FORCE RLS). Calls run ctx-only via
// database.InTenantTx.

// SqlcTaxableAssetRepository implements interfaces.TaxableAssetRepository.
type SqlcTaxableAssetRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcTaxableAssetRepository creates the repository over the RLS-fenced pgx pool.
func NewSqlcTaxableAssetRepository(pool *pgxpool.Pool) *SqlcTaxableAssetRepository {
	return &SqlcTaxableAssetRepository{pool: pool}
}

var _ interfaces.TaxableAssetRepository = (*SqlcTaxableAssetRepository)(nil)

// Create inserts an asset (without links; use AddProperty).
func (r *SqlcTaxableAssetRepository) Create(ctx context.Context, a *domain.TaxableAsset) error {
	return database.InTenantTx(ctx, r.pool, a.TenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return taxsqlc.NewQuerier(tx).CreateTaxableAsset(ctx, taxdb.CreateTaxableAssetParams{
			ID:                 idToPgUUID(a.ID),
			TenantID:           idToPgUUID(a.TenantID),
			Kind:               string(a.Kind),
			Label:              a.Label,
			AuthorityReference: a.AuthorityReference,
			Status:             string(a.Status),
			CreatedBy:          idToPgUUID(a.CreatedBy),
			CreatedAt:          pgTimestamptz(a.CreatedAt),
			UpdatedBy:          idToPgUUID(a.UpdatedBy),
			UpdatedAt:          pgTimestamptz(a.UpdatedAt),
		})
	})
}

// GetByID returns an asset with its property links.
func (r *SqlcTaxableAssetRepository) GetByID(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.TaxableAsset, error) {
	var out *domain.TaxableAsset
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		q := taxsqlc.NewQuerier(tx)
		row, err := q.GetTaxableAssetByID(ctx, taxdb.GetTaxableAssetByIDParams{ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID)})
		if err != nil {
			return err
		}
		out = rowToTaxableAsset(row)
		links, err := q.ListTaxableAssetProperties(ctx, taxdb.ListTaxableAssetPropertiesParams{
			TenantID: idToPgUUID(tenantID), AssetID: idToPgUUID(id),
		})
		if err != nil {
			return err
		}
		out.Properties = rowsToTaxableAssetProperties(links)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.NewFiscalError(domain.ErrCodeAssetNotFound, "taxable asset "+id.String())
	}
	return out, err
}

// List returns a page of assets with their links, and the total matching count.
func (r *SqlcTaxableAssetRepository) List(ctx context.Context, tenantID sharedDomain.ID, f interfaces.TaxableAssetFilter, offset, limit int) ([]*domain.TaxableAsset, int64, error) {
	var out []*domain.TaxableAsset
	var total int64
	status := pgtype.Text{}
	if f.Status != nil {
		status = pgText(string(*f.Status))
	}
	property := pgtype.UUID{}
	if f.PropertyID != nil {
		property = idToPgUUID(*f.PropertyID)
	}
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		q := taxsqlc.NewQuerier(tx)
		count, err := q.CountTaxableAssets(ctx, taxdb.CountTaxableAssetsParams{
			TenantID: idToPgUUID(tenantID), Status: status, PropertyID: property,
		})
		if err != nil {
			return err
		}
		total = count
		rows, err := q.ListTaxableAssets(ctx, taxdb.ListTaxableAssetsParams{
			TenantID: idToPgUUID(tenantID), Status: status, PropertyID: property,
			Limit: int32(limit), Offset: int32(offset),
		})
		if err != nil {
			return err
		}
		out = make([]*domain.TaxableAsset, len(rows))
		ids := make([]pgtype.UUID, len(rows))
		byID := make(map[sharedDomain.ID]*domain.TaxableAsset, len(rows))
		for i := range rows {
			out[i] = rowToTaxableAsset(rows[i])
			ids[i] = rows[i].ID
			byID[out[i].ID] = out[i]
		}
		if len(ids) == 0 {
			return nil
		}
		links, err := q.ListTaxableAssetPropertiesByAssets(ctx, taxdb.ListTaxableAssetPropertiesByAssetsParams{
			TenantID: idToPgUUID(tenantID), AssetIds: ids,
		})
		if err != nil {
			return err
		}
		for _, l := range rowsToTaxableAssetProperties(links) {
			if a := byID[l.AssetID]; a != nil {
				a.Properties = append(a.Properties, l)
			}
		}
		return nil
	})
	return out, total, err
}

// Update rewrites the asset's descriptive fields.
func (r *SqlcTaxableAssetRepository) Update(ctx context.Context, a *domain.TaxableAsset) error {
	return database.InTenantTx(ctx, r.pool, a.TenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).UpdateTaxableAsset(ctx, taxdb.UpdateTaxableAssetParams{
			ID:                 idToPgUUID(a.ID),
			TenantID:           idToPgUUID(a.TenantID),
			Kind:               string(a.Kind),
			Label:              a.Label,
			AuthorityReference: a.AuthorityReference,
			Status:             string(a.Status),
			UpdatedBy:          idToPgUUID(a.UpdatedBy),
			UpdatedAt:          pgTimestamptz(a.UpdatedAt),
		})
		if err != nil {
			return err
		}
		if rows == 0 {
			return domain.NewFiscalError(domain.ErrCodeAssetNotFound, "taxable asset "+a.ID.String())
		}
		return nil
	})
}

// Delete removes an asset; its property links go with it (ON DELETE CASCADE).
func (r *SqlcTaxableAssetRepository) Delete(ctx context.Context, tenantID, id sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).DeleteTaxableAsset(ctx, taxdb.DeleteTaxableAssetParams{
			ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID),
		})
		if err != nil {
			return err
		}
		if rows == 0 {
			return domain.NewFiscalError(domain.ErrCodeAssetNotFound, "taxable asset "+id.String())
		}
		return nil
	})
}

// AddProperty links a property (or unit) to an asset. Linking the same property or unit twice is a conflict.
func (r *SqlcTaxableAssetRepository) AddProperty(ctx context.Context, l *domain.TaxableAssetProperty) error {
	err := database.InTenantTx(ctx, r.pool, l.TenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return taxsqlc.NewQuerier(tx).CreateTaxableAssetProperty(ctx, taxdb.CreateTaxableAssetPropertyParams{
			ID:         idToPgUUID(l.ID),
			TenantID:   idToPgUUID(l.TenantID),
			AssetID:    idToPgUUID(l.AssetID),
			PropertyID: idToPgUUID(l.PropertyID),
			UnitID:     idPtrToPgUUID(l.UnitID),
			CreatedBy:  idToPgUUID(l.CreatedBy),
			CreatedAt:  pgTimestamptz(l.CreatedAt),
		})
	})
	if database.IsUniqueViolation(err, "") {
		return domain.NewFiscalError(domain.ErrCodeAssetLinkExists, "property is already linked to this asset")
	}
	return err
}

// RemoveProperty unlinks a property from an asset.
func (r *SqlcTaxableAssetRepository) RemoveProperty(ctx context.Context, tenantID, assetID, linkID sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).DeleteTaxableAssetProperty(ctx, taxdb.DeleteTaxableAssetPropertyParams{
			ID: idToPgUUID(linkID), AssetID: idToPgUUID(assetID), TenantID: idToPgUUID(tenantID),
		})
		if err != nil {
			return err
		}
		if rows == 0 {
			return domain.NewFiscalError(domain.ErrCodeAssetLinkNotFound, "link "+linkID.String())
		}
		return nil
	})
}

func rowToTaxableAsset(r taxdb.TaxTaxableAsset) *domain.TaxableAsset {
	return &domain.TaxableAsset{
		ID:                 pgUUIDToID(r.ID),
		TenantID:           pgUUIDToID(r.TenantID),
		Kind:               domain.TaxableAssetKind(r.Kind),
		Label:              r.Label,
		AuthorityReference: r.AuthorityReference,
		Status:             domain.TaxableAssetStatus(r.Status),
		CreatedBy:          pgUUIDToID(r.CreatedBy),
		CreatedAt:          tstzToTime(r.CreatedAt),
		UpdatedBy:          pgUUIDToID(r.UpdatedBy),
		UpdatedAt:          tstzToTime(r.UpdatedAt),
		Properties:         []domain.TaxableAssetProperty{},
	}
}

func rowsToTaxableAssetProperties(rows []taxdb.TaxTaxableAssetProperty) []domain.TaxableAssetProperty {
	out := make([]domain.TaxableAssetProperty, len(rows))
	for i, r := range rows {
		out[i] = domain.TaxableAssetProperty{
			ID:         pgUUIDToID(r.ID),
			TenantID:   pgUUIDToID(r.TenantID),
			AssetID:    pgUUIDToID(r.AssetID),
			PropertyID: pgUUIDToID(r.PropertyID),
			UnitID:     pgUUIDToIDPtr(r.UnitID),
			CreatedBy:  pgUUIDToID(r.CreatedBy),
			CreatedAt:  tstzToTime(r.CreatedAt),
		}
	}
	return out
}
