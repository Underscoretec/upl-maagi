package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// owner_tax_portal_repository.go — sqlc reads behind the owner portal's tax files and receipt files (owner_tax_portal.sql).

// SqlcOwnerTaxPortalRepository implements interfaces.OwnerTaxPortalRepository over the RLS-fenced pgx pool.
type SqlcOwnerTaxPortalRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcOwnerTaxPortalRepository creates the repository.
func NewSqlcOwnerTaxPortalRepository(pool *pgxpool.Pool) *SqlcOwnerTaxPortalRepository {
	return &SqlcOwnerTaxPortalRepository{pool: pool}
}

var _ interfaces.OwnerTaxPortalRepository = (*SqlcOwnerTaxPortalRepository)(nil)

func (r *SqlcOwnerTaxPortalRepository) run(ctx context.Context, tenantID sharedDomain.ID, fn func(q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(taxsqlc.NewQuerier(tx))
	})
}

// ListOwnerDossierIDs implements interfaces.OwnerTaxPortalRepository.
func (r *SqlcOwnerTaxPortalRepository) ListOwnerDossierIDs(ctx context.Context, tenantID, ownerID sharedDomain.ID, fiscalYear *int) ([]sharedDomain.ID, error) {
	arg := taxdb.ListOwnerPortalDossiersParams{TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID)}
	if fiscalYear != nil {
		arg.FiscalYear = pgtype.Int4{Int32: int32(*fiscalYear), Valid: true}
	}
	var out []sharedDomain.ID
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListOwnerPortalDossiers(ctx, arg)
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, pgUUIDToID(row.ID))
		}
		return nil
	})
	return out, err
}

// VerifiedReceiptFile implements interfaces.OwnerTaxPortalRepository.
func (r *SqlcOwnerTaxPortalRepository) VerifiedReceiptFile(ctx context.Context, tenantID, ownerID, receiptID sharedDomain.ID) (*interfaces.OwnerReceiptFile, error) {
	var out *interfaces.OwnerReceiptFile
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		row, err := q.GetOwnerVerifiedReceiptFile(ctx, taxdb.GetOwnerVerifiedReceiptFileParams{
			TenantID: idToPgUUID(tenantID), ReceiptID: idToPgUUID(receiptID), OwnerID: idToPgUUID(ownerID),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out = &interfaces.OwnerReceiptFile{ReceiptID: pgUUIDToID(row.ID), FileID: pgUUIDToID(row.FileID), Number: row.Number}
		return nil
	})
	return out, err
}
