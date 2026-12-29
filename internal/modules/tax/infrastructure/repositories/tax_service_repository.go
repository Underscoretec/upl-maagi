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

// tax_service_repository.go — the expanded tax service (property tax redesign P0.5e), under the agency's row-level
// security. The time spent on tax tasks is read from the tasks module's table (read only).

// SqlcTaxServiceRepository implements interfaces.TaxServiceRepository.
type SqlcTaxServiceRepository struct{ pool *pgxpool.Pool }

// NewSqlcTaxServiceRepository builds the repository.
func NewSqlcTaxServiceRepository(pool *pgxpool.Pool) *SqlcTaxServiceRepository {
	return &SqlcTaxServiceRepository{pool: pool}
}

var _ interfaces.TaxServiceRepository = (*SqlcTaxServiceRepository)(nil)

func (r *SqlcTaxServiceRepository) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, taxsqlc.NewQuerier(tx))
	})
}

func serviceItemFrom(row taxdb.TaxTaxServiceItem) domain.TaxServiceItem {
	it := domain.TaxServiceItem{ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), OwnerID: pgUUIDToID(row.OwnerID),
		TaxpayerProfileID: pgUUIDToIDPtr(row.TaxpayerProfileID), Service: row.Service, FiscalYear: int(row.FiscalYear), Quantity: int(row.Quantity),
		UnitAmount: row.UnitAmount, Amount: row.Amount, Currency: row.Currency, Description: row.Description, SourceKey: row.SourceKey,
		TransactionID: pgUUIDToIDPtr(row.TransactionID), CreatedBy: pgUUIDToIDPtr(row.CreatedBy), CreatedAt: row.CreatedAt.Time.UTC()}
	if d := dateToTimePtr(row.PerformedOn); d != nil {
		it.PerformedOn = *d
	}
	return it
}

// Prices returns the agency's default prices.
func (r *SqlcTaxServiceRepository) Prices(ctx context.Context, tenantID sharedDomain.ID) ([]interfaces.TaxServicePrice, error) {
	out := []interfaces.TaxServicePrice{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListTaxServicePrices(ctx, idToPgUUID(tenantID))
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.TaxServicePrice{Service: row.Service, Amount: row.Amount, Currency: row.Currency})
		}
		return nil
	})
	return out, err
}

// SetPrices stores the agency's default prices.
func (r *SqlcTaxServiceRepository) SetPrices(ctx context.Context, tenantID sharedDomain.ID, prices []interfaces.TaxServicePrice, by sharedDomain.ID, at time.Time) error {
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		for _, p := range prices {
			if err := q.UpsertTaxServicePrice(ctx, taxdb.UpsertTaxServicePriceParams{TenantID: idToPgUUID(tenantID), Service: p.Service, Amount: p.Amount,
				Currency: p.Currency, UpdatedBy: idToPgUUID(by), UpdatedAt: pgTimestamptz(at)}); err != nil {
				return err
			}
		}
		return nil
	})
}

// OwnerServices returns what the owner signed for.
func (r *SqlcTaxServiceRepository) OwnerServices(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]interfaces.TaxServicePrice, error) {
	out := []interfaces.TaxServicePrice{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListOwnerTaxServices(ctx, taxdb.ListOwnerTaxServicesParams{TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.TaxServicePrice{Service: row.Service, Amount: row.Amount, Currency: row.Currency, SignedOn: dateToTimePtr(row.SignedOn)})
		}
		return nil
	})
	return out, err
}

// ReplaceOwnerServices replaces what the owner signed for, in one transaction.
func (r *SqlcTaxServiceRepository) ReplaceOwnerServices(ctx context.Context, tenantID, ownerID sharedDomain.ID, services []interfaces.TaxServicePrice,
	by sharedDomain.ID, at time.Time) error {
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		if err := q.DeleteOwnerTaxServices(ctx, taxdb.DeleteOwnerTaxServicesParams{TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID)}); err != nil {
			return err
		}
		for _, s := range services {
			if err := q.InsertOwnerTaxService(ctx, taxdb.InsertOwnerTaxServiceParams{TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID),
				Service: s.Service, Amount: s.Amount, Currency: s.Currency, SignedOn: pgDateFromPtr(s.SignedOn), CreatedBy: idToPgUUID(by),
				CreatedAt: pgTimestamptz(at)}); err != nil {
				return err
			}
		}
		return nil
	})
}

// InsertItem records work done once per owner, service and source.
func (r *SqlcTaxServiceRepository) InsertItem(ctx context.Context, it *domain.TaxServiceItem) (bool, error) {
	var n int64
	err := r.inTx(ctx, it.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		var err error
		n, err = q.InsertTaxServiceItem(ctx, taxdb.InsertTaxServiceItemParams{ID: idToPgUUID(it.ID), TenantID: idToPgUUID(it.TenantID),
			OwnerID: idToPgUUID(it.OwnerID), TaxpayerProfileID: idPtrToPgUUID(it.TaxpayerProfileID), Service: it.Service, FiscalYear: int32(it.FiscalYear),
			Quantity: int32(it.Quantity), UnitAmount: it.UnitAmount, Amount: it.Amount, Currency: it.Currency, Description: it.Description,
			SourceKey: it.SourceKey, PerformedOn: pgDateFromPtr(&it.PerformedOn), CreatedBy: idPtrToPgUUID(it.CreatedBy), CreatedAt: pgTimestamptz(it.CreatedAt)})
		return err
	})
	return n > 0, err
}

// SetItemTransaction records the charge of a piece of work.
func (r *SqlcTaxServiceRepository) SetItemTransaction(ctx context.Context, tenantID, id, transactionID sharedDomain.ID) error {
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		return q.SetTaxServiceItemTransaction(ctx, taxdb.SetTaxServiceItemTransactionParams{TransactionID: idToPgUUID(transactionID),
			TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
	})
}

// GetItem returns a piece of work, nil when not found.
func (r *SqlcTaxServiceRepository) GetItem(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.TaxServiceItem, error) {
	var out *domain.TaxServiceItem
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.GetTaxServiceItem(ctx, taxdb.GetTaxServiceItemParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		it := serviceItemFrom(row)
		out = &it
		return nil
	})
	return out, err
}

// DeleteItem removes work not charged.
func (r *SqlcTaxServiceRepository) DeleteItem(ctx context.Context, tenantID, id sharedDomain.ID) (bool, error) {
	var n int64
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		var err error
		n, err = q.DeleteTaxServiceItem(ctx, taxdb.DeleteTaxServiceItemParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		return err
	})
	return n > 0, err
}

// Items returns the work done, of one owner and year when given, newest first.
func (r *SqlcTaxServiceRepository) Items(ctx context.Context, tenantID sharedDomain.ID, ownerID *sharedDomain.ID, fiscalYear *int) ([]domain.TaxServiceItem, error) {
	out := []domain.TaxServiceItem{}
	year := pgtype.Int4{}
	if fiscalYear != nil {
		year = pgtype.Int4{Int32: int32(*fiscalYear), Valid: true}
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListTaxServiceItems(ctx, taxdb.ListTaxServiceItemsParams{TenantID: idToPgUUID(tenantID), OwnerID: idPtrToPgUUID(ownerID), FiscalYear: year})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, serviceItemFrom(row))
		}
		return nil
	})
	return out, err
}

// TaskMinutes returns the time spent on tax tasks of a year, per owner.
func (r *SqlcTaxServiceRepository) TaskMinutes(ctx context.Context, tenantID sharedDomain.ID, fiscalYear int) ([]interfaces.TaxTaskMinutes, error) {
	out := []interfaces.TaxTaskMinutes{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.SumTaxTaskMinutesByOwner(ctx, taxdb.SumTaxTaskMinutesByOwnerParams{TenantID: idToPgUUID(tenantID), FiscalYear: int32(fiscalYear)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.TaxTaskMinutes{OwnerID: row.OwnerID, Minutes: row.Minutes, Done: row.Done})
		}
		return nil
	})
	return out, err
}

// OwnerNames returns owners' names and codes.
func (r *SqlcTaxServiceRepository) OwnerNames(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[sharedDomain.ID]interfaces.ServiceOwner, error) {
	out := map[sharedDomain.ID]interfaces.ServiceOwner{}
	if len(ids) == 0 {
		return out, nil
	}
	pg := make([]pgtype.UUID, 0, len(ids))
	for _, id := range ids {
		pg = append(pg, idToPgUUID(id))
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListOwnerNames(ctx, taxdb.ListOwnerNamesParams{TenantID: idToPgUUID(tenantID), Ids: pg})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out[pgUUIDToID(row.ID)] = interfaces.ServiceOwner{Name: row.Name, Code: row.Code, Salutation: row.Salutation}
		}
		return nil
	})
	return out, err
}

// OwnerTaxProperty returns a property of the owner's tax files, nil when none.
func (r *SqlcTaxServiceRepository) OwnerTaxProperty(ctx context.Context, tenantID, ownerID sharedDomain.ID, profileID *sharedDomain.ID) (*sharedDomain.ID, error) {
	var out *sharedDomain.ID
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		id, err := q.GetOwnerTaxProperty(ctx, taxdb.GetOwnerTaxPropertyParams{TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID),
			ProfileID: idPtrToPgUUID(profileID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		pid := pgUUIDToID(id)
		out = &pid
		return nil
	})
	return out, err
}
