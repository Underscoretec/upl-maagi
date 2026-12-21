package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// tax_credit_repository.go — sqlc/pgx implementation of interfaces.TaxCreditRepository (P1.1 WH-d).

// SqlcTaxCreditRepository persists tax credits.
type SqlcTaxCreditRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcTaxCreditRepository creates the repository over the RLS-fenced pgx pool.
func NewSqlcTaxCreditRepository(pool *pgxpool.Pool) *SqlcTaxCreditRepository {
	return &SqlcTaxCreditRepository{pool: pool}
}

var _ interfaces.TaxCreditRepository = (*SqlcTaxCreditRepository)(nil)

func (r *SqlcTaxCreditRepository) run(ctx context.Context, tenantID sharedDomain.ID, fn func(q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(taxsqlc.NewQuerier(tx))
	})
}

func rowToTaxCredit(row taxdb.TaxTaxCredit) domain.TaxCredit {
	return domain.TaxCredit{
		ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), OwnerID: pgUUIDToID(row.OwnerID),
		PropertyID: pgUUIDToID(row.PropertyID), FiscalYear: int(row.FiscalYear), Source: row.Source,
		SourceID: pgUUIDToID(row.SourceID), Amount: row.Amount, Currency: row.Currency, Components: row.Components,
		Description: row.Description, CreatedBy: pgUUIDToIDPtr(row.CreatedBy), CreatedAt: tstzToTime(row.CreatedAt),
	}
}

// Create stores a credit (ignored when the source already has one for that fiscal year).
func (r *SqlcTaxCreditRepository) Create(ctx context.Context, c *domain.TaxCredit) error {
	if c.ID.IsZero() {
		c.ID = sharedDomain.NewID()
	}
	comps := c.Components
	if comps == nil {
		comps = []string{}
	}
	return r.run(ctx, c.TenantID, func(q *taxdb.Queries) error {
		return q.CreateTaxCredit(ctx, taxdb.CreateTaxCreditParams{
			ID: idToPgUUID(c.ID), TenantID: idToPgUUID(c.TenantID), OwnerID: idToPgUUID(c.OwnerID),
			PropertyID: idToPgUUID(c.PropertyID), FiscalYear: int32(c.FiscalYear), Source: c.Source,
			SourceID: idToPgUUID(c.SourceID), Amount: c.Amount, Currency: c.Currency, Components: comps,
			Description: c.Description, CreatedBy: idPtrToPgUUID(c.CreatedBy),
		})
	})
}

// ListBySource returns the credits of one source, by fiscal year.
func (r *SqlcTaxCreditRepository) ListBySource(ctx context.Context, tenantID sharedDomain.ID, source string, sourceID sharedDomain.ID) ([]domain.TaxCredit, error) {
	var out []domain.TaxCredit
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListTaxCreditsBySource(ctx, taxdb.ListTaxCreditsBySourceParams{TenantID: idToPgUUID(tenantID), Source: source, SourceID: idToPgUUID(sourceID)})
		for _, row := range rows {
			out = append(out, rowToTaxCredit(row))
		}
		return err
	})
	return out, err
}

// ListForDossier returns the credits of a tax file (same year and owner, on a property of its asset).
func (r *SqlcTaxCreditRepository) ListForDossier(ctx context.Context, tenantID, dossierID sharedDomain.ID) ([]domain.TaxCredit, error) {
	var out []domain.TaxCredit
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListTaxCreditsForDossier(ctx, taxdb.ListTaxCreditsForDossierParams{DossierID: idToPgUUID(dossierID), TenantID: idToPgUUID(tenantID)})
		for _, row := range rows {
			out = append(out, rowToTaxCredit(row))
		}
		return err
	})
	return out, err
}
