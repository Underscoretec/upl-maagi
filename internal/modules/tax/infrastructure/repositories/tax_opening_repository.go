package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// SqlcTaxOpeningRepository serves the opening position import (P0.4e).
type SqlcTaxOpeningRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcTaxOpeningRepository builds the repository over the RLS-subject pool.
func NewSqlcTaxOpeningRepository(pool *pgxpool.Pool) *SqlcTaxOpeningRepository {
	return &SqlcTaxOpeningRepository{pool: pool}
}

var _ interfaces.TaxOpeningRepository = (*SqlcTaxOpeningRepository)(nil)

func (r *SqlcTaxOpeningRepository) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, taxsqlc.NewQuerier(tx))
	})
}

func (r *SqlcTaxOpeningRepository) AssetsForProperty(ctx context.Context, tenantID, propertyID sharedDomain.ID) ([]interfaces.OpeningAsset, error) {
	out := []interfaces.OpeningAsset{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListAssetsForProperty(ctx, taxdb.ListAssetsForPropertyParams{TenantID: idToPgUUID(tenantID), PropertyID: idToPgUUID(propertyID)})
		for _, row := range rows {
			out = append(out, interfaces.OpeningAsset{ID: pgUUIDToID(row.ID), Kind: row.Kind, AuthorityReference: row.AuthorityReference})
		}
		return err
	})
	return out, err
}

func (r *SqlcTaxOpeningRepository) DossierForAsset(ctx context.Context, tenantID, ownerID, assetID, fiscalYearID sharedDomain.ID) (*sharedDomain.ID, error) {
	var out *sharedDomain.ID
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		id, err := q.GetDossierForAsset(ctx, taxdb.GetDossierForAssetParams{TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID),
			AssetID: idToPgUUID(assetID), FiscalYearID: idToPgUUID(fiscalYearID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err == nil {
			d := pgUUIDToID(id)
			out = &d
		}
		return err
	})
	return out, err
}

func (r *SqlcTaxOpeningRepository) DossiersByArticle(ctx context.Context, tenantID sharedDomain.ID, article string) ([]interfaces.ArticleDossier, error) {
	out := []interfaces.ArticleDossier{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListDossiersByArticle(ctx, taxdb.ListDossiersByArticleParams{TenantID: idToPgUUID(tenantID), ArticleNumber: pgText(article)})
		for _, row := range rows {
			out = append(out, interfaces.ArticleDossier{DossierID: pgUUIDToID(row.DossierID), OwnerID: pgUUIDToID(row.TaxpayerOwnerID), FiscalYearID: pgUUIDToID(row.FiscalYearID)})
		}
		return err
	})
	return out, err
}

func (r *SqlcTaxOpeningRepository) OwnerProperties(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]sharedDomain.ID, error) {
	out := []sharedDomain.ID{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListOwnerPropertyIDs(ctx, taxdb.ListOwnerPropertyIDsParams{TenantID: idToPgUUID(tenantID), OwnerIds: pgIDList([]sharedDomain.ID{ownerID})})
		for _, row := range rows {
			out = append(out, pgUUIDToID(row.ID))
		}
		return err
	})
	return out, err
}

func (r *SqlcTaxOpeningRepository) SetOpening(ctx context.Context, tenantID, dossierID sharedDomain.ID, f interfaces.OpeningFigures, by sharedDomain.ID) error {
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		return q.SetDossierOpening(ctx, taxdb.SetDossierOpeningParams{
			CarriedForwardArrears: pgInt8FromPtr(f.CarriedForward), EstimatedTotal: pgInt8FromPtr(f.Estimated), PreviousYearTotal: pgInt8FromPtr(f.PreviousYear),
			InternalNote: pgTextFromPtr(f.InternalNote), UpdatedBy: idToPgUUID(by), TenantID: idToPgUUID(tenantID), ID: idToPgUUID(dossierID),
		})
	})
}

func (r *SqlcTaxOpeningRepository) ImportPenalties(ctx context.Context, tenantID, dossierID sharedDomain.ID) (int64, error) {
	var n int64
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		var err error
		n, err = q.CountImportPenalties(ctx, taxdb.CountImportPenaltiesParams{TenantID: idToPgUUID(tenantID), DossierID: idToPgUUID(dossierID)})
		return err
	})
	return n, err
}

func (r *SqlcTaxOpeningRepository) PropertyTitle(ctx context.Context, tenantID, propertyID sharedDomain.ID) (string, error) {
	var title string
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		t, err := q.GetPropertyTitle(ctx, taxdb.GetPropertyTitleParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(propertyID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		title = t
		return err
	})
	return title, err
}
