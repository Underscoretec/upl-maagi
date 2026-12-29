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

// SqlcExpenseLinkRepository stores the links of property tax expenses to tax files (P0.4e).
type SqlcExpenseLinkRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcExpenseLinkRepository builds the repository over the RLS-subject pool.
func NewSqlcExpenseLinkRepository(pool *pgxpool.Pool) *SqlcExpenseLinkRepository {
	return &SqlcExpenseLinkRepository{pool: pool}
}

var _ interfaces.ExpenseLinkRepository = (*SqlcExpenseLinkRepository)(nil)

func (r *SqlcExpenseLinkRepository) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, taxsqlc.NewQuerier(tx))
	})
}

func (r *SqlcExpenseLinkRepository) TaxExpenses(ctx context.Context, tenantID sharedDomain.ID, ownerID, expenseID *sharedDomain.ID) ([]interfaces.TaxExpense, error) {
	out := []interfaces.TaxExpense{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListTaxExpensesForAudit(ctx, taxdb.ListTaxExpensesForAuditParams{
			TenantID: idToPgUUID(tenantID), OwnerID: idPtrToPgUUID(ownerID), ExpenseID: idPtrToPgUUID(expenseID)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			e := interfaces.TaxExpense{
				ExpenseID: pgUUIDToID(row.ExpenseID), OwnerID: pgUUIDToID(row.OwnerID), OwnerName: row.OwnerName,
				OwnerSalutation: row.OwnerSalutation, Description: row.Description, Amount: row.Amount, Currency: row.Currency,
				PaidOn: row.PaidOn.Time.UTC(), PaidWithAdvance: row.PaidWithAdvance,
			}
			if row.LinkID.Valid {
				e.Link = &interfaces.ExpenseLinkView{ID: pgUUIDToID(row.LinkID), Kind: row.LinkKind, DossierID: pgUUIDToID(row.LinkDossierID),
					FiscalYear: int(row.LinkFiscalYear), AssetLabel: row.LinkAssetLabel, Origin: row.LinkOrigin.String, Applied: row.Applied}
			}
			out = append(out, e)
		}
		return nil
	})
	return out, err
}

func pgIDList(ids []sharedDomain.ID) []pgtype.UUID {
	out := make([]pgtype.UUID, 0, len(ids))
	for _, id := range ids {
		out = append(out, idToPgUUID(id))
	}
	return out
}

func (r *SqlcExpenseLinkRepository) OwnerTaxFiles(ctx context.Context, tenantID sharedDomain.ID, ownerIDs []sharedDomain.ID) ([]domain.OwnerTaxFile, error) {
	out := []domain.OwnerTaxFile{}
	if len(ownerIDs) == 0 {
		return out, nil
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListOwnerTaxFilesForExpenses(ctx, taxdb.ListOwnerTaxFilesForExpensesParams{TenantID: idToPgUUID(tenantID), OwnerIds: pgIDList(ownerIDs)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			f := domain.OwnerTaxFile{ID: pgUUIDToID(row.ID), OwnerID: pgUUIDToID(row.OwnerID), FiscalYear: int(row.FiscalYear),
				Open: row.Status != string(domain.DossierClosed) && row.FiscalYearStatus != string(domain.FiscalYearClosed), AssetLabel: row.AssetLabel}
			for _, p := range row.PropertyIds {
				f.PropertyIDs = append(f.PropertyIDs, pgUUIDToID(p))
			}
			out = append(out, f)
		}
		return nil
	})
	return out, err
}

func (r *SqlcExpenseLinkRepository) OwnerProperties(ctx context.Context, tenantID sharedDomain.ID, ownerIDs []sharedDomain.ID) (map[sharedDomain.ID][]sharedDomain.ID, error) {
	out := map[sharedDomain.ID][]sharedDomain.ID{}
	if len(ownerIDs) == 0 {
		return out, nil
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListOwnerPropertyIDs(ctx, taxdb.ListOwnerPropertyIDsParams{TenantID: idToPgUUID(tenantID), OwnerIds: pgIDList(ownerIDs)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			o := pgUUIDToID(row.OwnerID)
			out[o] = append(out[o], pgUUIDToID(row.ID))
		}
		return nil
	})
	return out, err
}

func (r *SqlcExpenseLinkRepository) LegacyInstalmentsWithoutFile(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	var n int64
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		var err error
		n, err = q.CountLegacyInstalmentsWithoutFile(ctx, idToPgUUID(tenantID))
		return err
	})
	return n, err
}

func (r *SqlcExpenseLinkRepository) Insert(ctx context.Context, l *interfaces.ExpenseLink) (bool, error) {
	var n int64
	err := r.inTx(ctx, l.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		var err error
		n, err = q.InsertExpenseLink(ctx, taxdb.InsertExpenseLinkParams{
			ID: idToPgUUID(l.ID), TenantID: idToPgUUID(l.TenantID), ExpenseID: idToPgUUID(l.ExpenseID), Kind: l.Kind, DossierID: idPtrToPgUUID(nonZeroID(l.DossierID)),
			OwnerID: idToPgUUID(l.OwnerID), Amount: l.Amount, Currency: l.Currency, PaidOn: pgDate(l.PaidOn), Origin: l.Origin,
			CreatedBy: idPtrToPgUUID(nonZeroID(l.CreatedBy)),
		})
		return err
	})
	return n > 0, err
}

func nonZeroID(id sharedDomain.ID) *sharedDomain.ID {
	if id.IsEmpty() {
		return nil
	}
	return &id
}

func (r *SqlcExpenseLinkRepository) Get(ctx context.Context, tenantID, id sharedDomain.ID) (*interfaces.ExpenseLink, error) {
	var out *interfaces.ExpenseLink
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.GetExpenseLink(ctx, taxdb.GetExpenseLinkParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out = &interfaces.ExpenseLink{ID: pgUUIDToID(row.ID), TenantID: tenantID, ExpenseID: pgUUIDToID(row.ExpenseID), Kind: row.Kind, DossierID: pgUUIDToID(row.DossierID),
			OwnerID: pgUUIDToID(row.OwnerID), Amount: row.Amount, Currency: row.Currency, PaidOn: row.PaidOn.Time.UTC(), Origin: row.Origin, Status: row.Status}
		return nil
	})
	return out, err
}

func (r *SqlcExpenseLinkRepository) Lock(ctx context.Context, tenantID, id sharedDomain.ID) (bool, error) {
	ok := false
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		_, err := q.LockExpenseLink(ctx, taxdb.LockExpenseLinkParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		ok = err == nil
		return err
	})
	return ok, err
}

func (r *SqlcExpenseLinkRepository) Pending(ctx context.Context, tenantID, dossierID sharedDomain.ID) ([]interfaces.PendingExpenseLink, error) {
	out := []interfaces.PendingExpenseLink{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListPendingExpenseLinks(ctx, taxdb.ListPendingExpenseLinksParams{TenantID: idToPgUUID(tenantID), DossierID: idToPgUUID(dossierID)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.PendingExpenseLink{ID: pgUUIDToID(row.ID), ExpenseID: pgUUIDToID(row.ExpenseID), Amount: row.Amount,
				Currency: row.Currency, PaidOn: row.PaidOn.Time.UTC(), Applied: row.Applied})
		}
		return nil
	})
	return out, err
}

func (r *SqlcExpenseLinkRepository) SetUnlinked(ctx context.Context, tenantID, id, by sharedDomain.ID) error {
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		_, err := q.SetExpenseLinkUnlinked(ctx, taxdb.SetExpenseLinkUnlinkedParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id), UnlinkedBy: idPtrToPgUUID(nonZeroID(by))})
		return err
	})
}
