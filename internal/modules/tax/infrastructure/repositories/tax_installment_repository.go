package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// SqlcTaxInstallmentRepository is the sqlc/pgx implementation of
// interfaces.TaxInstallmentRepository. tax.tax_installments is FORCE ROW LEVEL SECURITY, so the
// tenant-scoped methods run through database.InTenantTx. Money (amount/paid_amount/penalty_amount)
// is jsonb; this repo (un)marshals it to domain.Money inline. The cross-tenant due-sweeper
// (FindPendingDueWithin) runs under RunInSystemTx and reads via the SECURITY DEFINER function
// tax.list_pending_installments_due_within — the runtime app_user role is NOBYPASSRLS, so a direct
// cross-tenant read would return zero rows (this replaces the prior GORM path that only worked
// because it ran as a Bypass-RLS superuser). The domain owns a subset of the wide table's columns;
// the deprecated split *_amount scalars keep their DB defaults.
type SqlcTaxInstallmentRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcTaxInstallmentRepository creates a new sqlc/pgx tax installment repository.
func NewSqlcTaxInstallmentRepository(pool *pgxpool.Pool) *SqlcTaxInstallmentRepository {
	return &SqlcTaxInstallmentRepository{pool: pool}
}

var _ interfaces.TaxInstallmentRepository = (*SqlcTaxInstallmentRepository)(nil)

// Save inserts a new tax installment.
func (r *SqlcTaxInstallmentRepository) Save(ctx context.Context, i *domain.TaxInstallment) error {
	return database.InTenantTx(ctx, r.pool, i.TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			params, err := createInstallmentParams(i)
			if err != nil {
				return err
			}
			return taxsqlc.NewQuerier(tx).CreateTaxInstallment(ctx, params)
		})
}

// Update updates an existing tax installment (updated_at bumped to NOW()).
func (r *SqlcTaxInstallmentRepository) Update(ctx context.Context, i *domain.TaxInstallment) error {
	return database.InTenantTx(ctx, r.pool, i.TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := updateInstallment(ctx, taxsqlc.NewQuerier(tx), i)
			if err != nil {
				return err
			}
			if rows == 0 {
				return sharedDomain.NewNotFoundError("TaxInstallment", i.ID.String())
			}
			return nil
		})
}

// FindByID retrieves a tax installment by ID (RLS-scoped to the ctx tenant).
func (r *SqlcTaxInstallmentRepository) FindByID(ctx context.Context, id sharedDomain.ID) (*domain.TaxInstallment, error) {
	return r.one(ctx, func(q *taxdb.Queries) (taxdb.TaxTaxInstallment, error) {
		return q.GetTaxInstallmentByID(ctx, idToPgUUID(id))
	}, id.String())
}

// Delete deletes a tax installment by ID. The GORM model carries no soft-delete field, so this
// is a hard delete — matching the prior behaviour.
func (r *SqlcTaxInstallmentRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := taxsqlc.NewQuerier(tx).DeleteTaxInstallment(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			if rows == 0 {
				return sharedDomain.NewNotFoundError("TaxInstallment", id.String())
			}
			return nil
		})
}

// FindByTaxAccountID finds installments by tax account ID.
func (r *SqlcTaxInstallmentRepository) FindByTaxAccountID(ctx context.Context, taxAccountID sharedDomain.ID) ([]*domain.TaxInstallment, error) {
	return r.many(ctx, database.TenantFromContext(ctx), func(q *taxdb.Queries) ([]taxdb.TaxTaxInstallment, error) {
		return q.FindTaxInstallmentsByTaxAccountID(ctx, idToPgUUID(taxAccountID))
	})
}

// FindByTaxYear finds installments by tenant and tax year.
func (r *SqlcTaxInstallmentRepository) FindByTaxYear(ctx context.Context, tenantID sharedDomain.ID, taxYear int) ([]*domain.TaxInstallment, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxInstallment, error) {
		return q.FindTaxInstallmentsByTaxYear(ctx, taxdb.FindTaxInstallmentsByTaxYearParams{
			TenantID: idToPgUUID(tenantID), TaxYear: int32(taxYear),
		})
	})
}

// FindByStatus finds installments by payment status.
func (r *SqlcTaxInstallmentRepository) FindByStatus(ctx context.Context, tenantID sharedDomain.ID, status domain.InstallmentStatus) ([]*domain.TaxInstallment, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxInstallment, error) {
		return q.FindTaxInstallmentsByStatus(ctx, taxdb.FindTaxInstallmentsByStatusParams{
			TenantID: idToPgUUID(tenantID), PaymentStatus: pgText(string(status)),
		})
	})
}

// FindOverdue finds overdue installments (status overdue, or pending past the due date).
func (r *SqlcTaxInstallmentRepository) FindOverdue(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.TaxInstallment, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxInstallment, error) {
		return q.FindOverdueTaxInstallments(ctx, idToPgUUID(tenantID))
	})
}

// FindDueSoon finds pending installments due within the next withinDays days.
func (r *SqlcTaxInstallmentRepository) FindDueSoon(ctx context.Context, tenantID sharedDomain.ID, withinDays int) ([]*domain.TaxInstallment, error) {
	now := time.Now().UTC()
	cutoff := now.AddDate(0, 0, withinDays)
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxInstallment, error) {
		return q.FindTaxInstallmentsDueSoon(ctx, taxdb.FindTaxInstallmentsDueSoonParams{
			TenantID: idToPgUUID(tenantID), DueDate: pgTimestamptz(cutoff), DueDate_2: pgTimestamptz(now),
		})
	})
}

// FindNeedingReminders finds pending/overdue installments past due by daysPastDue whose last
// reminder (if any) is older than 7 days.
func (r *SqlcTaxInstallmentRepository) FindNeedingReminders(ctx context.Context, tenantID sharedDomain.ID, daysPastDue int) ([]*domain.TaxInstallment, error) {
	now := time.Now().UTC()
	pastDue := now.AddDate(0, 0, -daysPastDue)
	reminderBefore := now.AddDate(0, 0, -7)
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxInstallment, error) {
		return q.FindTaxInstallmentsNeedingReminders(ctx, taxdb.FindTaxInstallmentsNeedingRemindersParams{
			TenantID: idToPgUUID(tenantID), DueDate: pgTimestamptz(pastDue), LastReminderDate: pgTimestamptz(reminderBefore),
		})
	})
}

// FindPendingDueWithin returns all pending installments (across all tenants) whose due_date is
// on or before now+withinDays. Cross-tenant: routed through the SECURITY DEFINER function under
// RunInSystemTx (app_user is NOBYPASSRLS; tax_installments is FORCE RLS).
func (r *SqlcTaxInstallmentRepository) FindPendingDueWithin(ctx context.Context, withinDays int) ([]*domain.TaxInstallment, error) {
	cutoff := time.Now().UTC().AddDate(0, 0, withinDays)
	var out []*domain.TaxInstallment
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).FindPendingInstallmentsDueWithin(ctx, pgTimestamptz(cutoff))
		if err != nil {
			return err
		}
		out = make([]*domain.TaxInstallment, 0, len(rows))
		for _, row := range rows {
			inst, err := taxInstallmentToDomain(row)
			if err != nil {
				return err
			}
			out = append(out, inst)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// SaveBatch inserts multiple installments in one transaction. The batch is generated for a
// single tax account (one tenant); the tenant scope is taken from the first element.
func (r *SqlcTaxInstallmentRepository) SaveBatch(ctx context.Context, installments []*domain.TaxInstallment) error {
	if len(installments) == 0 {
		return nil
	}
	return database.InTenantTx(ctx, r.pool, installments[0].TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := taxsqlc.NewQuerier(tx)
			for _, i := range installments {
				params, err := createInstallmentParams(i)
				if err != nil {
					return err
				}
				if err := q.CreateTaxInstallment(ctx, params); err != nil {
					return err
				}
			}
			return nil
		})
}

// UpdateBatch updates multiple installments in one transaction (single tenant, taken from the
// first element).
func (r *SqlcTaxInstallmentRepository) UpdateBatch(ctx context.Context, installments []*domain.TaxInstallment) error {
	if len(installments) == 0 {
		return nil
	}
	return database.InTenantTx(ctx, r.pool, installments[0].TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := taxsqlc.NewQuerier(tx)
			for _, i := range installments {
				if _, err := updateInstallment(ctx, q, i); err != nil {
					return err
				}
			}
			return nil
		})
}

// --- shared helpers ---------------------------------------------------------------

func (r *SqlcTaxInstallmentRepository) one(ctx context.Context, get func(*taxdb.Queries) (taxdb.TaxTaxInstallment, error), notFoundKey string) (*domain.TaxInstallment, error) {
	var out *domain.TaxInstallment
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := get(taxsqlc.NewQuerier(tx))
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return sharedDomain.NewNotFoundError("TaxInstallment", notFoundKey)
				}
				return err
			}
			inst, err := taxInstallmentToDomain(row)
			if err != nil {
				return err
			}
			out = inst
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SqlcTaxInstallmentRepository) many(ctx context.Context, tenantID string, list func(*taxdb.Queries) ([]taxdb.TaxTaxInstallment, error)) ([]*domain.TaxInstallment, error) {
	var out []*domain.TaxInstallment
	err := database.InTenantTx(ctx, r.pool, tenantID, role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := list(taxsqlc.NewQuerier(tx))
			if err != nil {
				return err
			}
			out = make([]*domain.TaxInstallment, 0, len(rows))
			for _, row := range rows {
				inst, err := taxInstallmentToDomain(row)
				if err != nil {
					return err
				}
				out = append(out, inst)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// createInstallmentParams builds the INSERT params, marshalling the jsonb Money columns.
func createInstallmentParams(i *domain.TaxInstallment) (taxdb.CreateTaxInstallmentParams, error) {
	amount, err := moneyJSON(i.Amount)
	if err != nil {
		return taxdb.CreateTaxInstallmentParams{}, err
	}
	paid, err := moneyJSON(i.PaidAmount)
	if err != nil {
		return taxdb.CreateTaxInstallmentParams{}, err
	}
	penalty, err := moneyJSON(i.PenaltyAmount)
	if err != nil {
		return taxdb.CreateTaxInstallmentParams{}, err
	}
	return taxdb.CreateTaxInstallmentParams{
		ID:                idToPgUUID(i.ID),
		TenantID:          idToPgUUID(i.TenantID),
		TaxAccountID:      idToPgUUID(i.TaxAccountID),
		InstallmentNumber: int32(i.InstallmentNumber),
		TaxYear:           int32(i.TaxYear),
		DueDate:           pgTimestamptz(i.DueDate),
		Amount:            amount,
		PaidAmount:        paid,
		PaymentStatus:     pgText(string(i.Status)),
		PaymentDate:       pgTimestamptzFromPtr(i.PaymentDate),
		PaymentReference:  pgTextFromPtr(i.PaymentReference),
		PenaltyAmount:     penalty,
		Notes:             pgText(i.Notes),
		MarkedDueAt:       pgTimestamptzFromPtr(i.MarkedDueAt),
		CreatedAt:         pgTimestamptz(i.CreatedAt),
		UpdatedAt:         pgTimestamptz(i.UpdatedAt),
		CreatedBy:         idToPgUUID(i.CreatedBy),
		UpdatedBy:         idToPgUUID(i.UpdatedBy),
	}, nil
}

func updateInstallment(ctx context.Context, q *taxdb.Queries, i *domain.TaxInstallment) (int64, error) {
	amount, err := moneyJSON(i.Amount)
	if err != nil {
		return 0, err
	}
	paid, err := moneyJSON(i.PaidAmount)
	if err != nil {
		return 0, err
	}
	penalty, err := moneyJSON(i.PenaltyAmount)
	if err != nil {
		return 0, err
	}
	return q.UpdateTaxInstallment(ctx, taxdb.UpdateTaxInstallmentParams{
		ID:                idToPgUUID(i.ID),
		TaxAccountID:      idToPgUUID(i.TaxAccountID),
		InstallmentNumber: int32(i.InstallmentNumber),
		TaxYear:           int32(i.TaxYear),
		DueDate:           pgTimestamptz(i.DueDate),
		Amount:            amount,
		PaidAmount:        paid,
		PaymentStatus:     pgText(string(i.Status)),
		PaymentDate:       pgTimestamptzFromPtr(i.PaymentDate),
		PaymentReference:  pgTextFromPtr(i.PaymentReference),
		PenaltyAmount:     penalty,
		Notes:             pgText(i.Notes),
		MarkedDueAt:       pgTimestamptzFromPtr(i.MarkedDueAt),
		UpdatedBy:         idToPgUUID(i.UpdatedBy),
	})
}

// taxInstallmentToDomain maps a row to the domain aggregate, reconstructing the jsonb Money
// value objects (the inline equivalent of the GORM Scan hooks). The deprecated split *_amount
// scalars and the unmapped bookkeeping columns are intentionally skipped.
func taxInstallmentToDomain(row taxdb.TaxTaxInstallment) (*domain.TaxInstallment, error) {
	amount, err := moneyFromJSON(row.Amount)
	if err != nil {
		return nil, err
	}
	paid, err := moneyFromJSON(row.PaidAmount)
	if err != nil {
		return nil, err
	}
	penalty, err := moneyFromJSON(row.PenaltyAmount)
	if err != nil {
		return nil, err
	}

	i := &domain.TaxInstallment{
		TaxAccountID:      pgUUIDToID(row.TaxAccountID),
		InstallmentNumber: int(row.InstallmentNumber),
		TaxYear:           int(row.TaxYear),
		DueDate:           tstzToTime(row.DueDate),
		Amount:            amount,
		PaidAmount:        paid,
		Status:            domain.InstallmentStatus(textVal(row.PaymentStatus)),
		PaymentDate:       tstzToTimePtr(row.PaymentDate),
		PaymentReference:  textPtr(row.PaymentReference),
		PenaltyAmount:     penalty,
		Notes:             textVal(row.Notes),
		MarkedDueAt:       tstzToTimePtr(row.MarkedDueAt),
	}
	i.ID = pgUUIDToID(row.ID)
	i.TenantID = pgUUIDToID(row.TenantID)
	i.CreatedAt = tstzToTime(row.CreatedAt)
	i.UpdatedAt = tstzToTime(row.UpdatedAt)
	i.CreatedBy = pgUUIDToID(row.CreatedBy)
	i.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	return i, nil
}
