package repositories

import (
	"context"
	"errors"
	"time"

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

// rent_withholding_reader.go — sqlc reads behind renter withholding (property tax redesign §6.2): the
// withheld rent invoices (interfaces.WithheldRentReader) and a lease's withholding period with its
// property owner, for the rent invoice's deduction line.

// SqlcRentWithholdingReader reads withholding data over the RLS-fenced pgx pool.
type SqlcRentWithholdingReader struct {
	pool *pgxpool.Pool
}

// NewSqlcRentWithholdingReader creates the reader.
func NewSqlcRentWithholdingReader(pool *pgxpool.Pool) *SqlcRentWithholdingReader {
	return &SqlcRentWithholdingReader{pool: pool}
}

var _ interfaces.WithheldRentReader = (*SqlcRentWithholdingReader)(nil)

func (r *SqlcRentWithholdingReader) run(ctx context.Context, tenantID sharedDomain.ID, fn func(q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(taxsqlc.NewQuerier(tx))
	})
}

// ListWithheldRent lists the tenant's issued rent invoices with rent_withholding lines.
func (r *SqlcRentWithholdingReader) ListWithheldRent(ctx context.Context, tenantID sharedDomain.ID) ([]domain.WithheldRent, error) {
	var out []domain.WithheldRent
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListWithheldRent(ctx, taxdb.ListWithheldRentParams{TenantID: idToPgUUID(tenantID)})
		if err != nil {
			return err
		}
		out = make([]domain.WithheldRent, 0, len(rows))
		for _, row := range rows {
			out = append(out, domain.WithheldRent{
				InvoiceID: pgUUIDToID(row.InvoiceID), InvoiceNumber: row.InvoiceNumber, LeaseID: pgUUIDToID(row.LeaseID),
				RenterID: pgUUIDToIDPtr(row.RenterID), PropertyID: pgUUIDToIDPtr(row.PropertyID), OwnerID: pgUUIDToID(row.OwnerID),
				OwnerType: row.OwnerType, TaxpayerType: domain.TaxpayerType(row.TaxpayerType),
				PeriodStart: row.PeriodStart.Time.UTC(), PeriodEnd: row.PeriodEnd.Time.UTC(), Amount: row.Amount,
				Currency: row.Currency.String, LeaseNumber: row.LeaseNumber, RenterName: row.RenterName,
				OwnerName: row.OwnerName, PropertyName: row.PropertyName, RenterTaxNumber: row.RenterTaxNumber,
			})
		}
		return nil
	})
	return out, err
}

// LeaseWithholdingOwner is a lease's withholding period and its property owner's type and tax profile
// category and subcategory.
type LeaseWithholdingOwner struct {
	From, To            *time.Time
	OwnerType           string
	TaxpayerType        domain.TaxpayerType
	TaxpayerSubcategory string
}

// GetLeaseWithholdingOwner reads a lease's withholding period and owner (found=false for no lease).
func (r *SqlcRentWithholdingReader) GetLeaseWithholdingOwner(ctx context.Context, tenantID, leaseID sharedDomain.ID) (LeaseWithholdingOwner, bool, error) {
	var out LeaseWithholdingOwner
	found := false
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		row, err := q.GetLeaseWithholdingOwner(ctx, taxdb.GetLeaseWithholdingOwnerParams{ID: idToPgUUID(leaseID), TenantID: idToPgUUID(tenantID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		out = LeaseWithholdingOwner{From: dateToTimePtr(row.WithholdingFrom), To: dateToTimePtr(row.WithholdingTo),
			OwnerType: row.OwnerType, TaxpayerType: domain.TaxpayerType(row.TaxpayerType), TaxpayerSubcategory: row.TaxpayerSubcategory}
		return nil
	})
	return out, found, err
}

// CountryLanguage returns the country pack's language ("" when unknown).
func (r *SqlcRentWithholdingReader) CountryLanguage(ctx context.Context, tenantID sharedDomain.ID, country string) (string, error) {
	var lang string
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		v, err := q.GetCountryLanguage(ctx, pgtype.Text{String: country, Valid: country != ""})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		lang = v.String
		return err
	})
	return lang, err
}
