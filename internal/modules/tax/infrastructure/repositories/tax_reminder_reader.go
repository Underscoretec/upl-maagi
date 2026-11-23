package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// TaxReminderReader performs the read/update queries backing TaxReminderService. The scheduler
// runs reminders CROSS-TENANT (no tenant in scope), so the three finders read via the SECURITY
// DEFINER functions (tax.list_installments_for_reminders + tax.list_property_tax_accounts_by_ids)
// under database.RunInSystemTx — tax.tax_installments is FORCE RLS, so a direct read under the
// NOBYPASSRLS app_user role with no tenant GUC would return zero rows. The tenant-scoped payment
// views run under InTenantTx; installment updates delegate to the sqlc installment repo.
type TaxReminderReader struct {
	pool            *pgxpool.Pool
	installmentRepo *SqlcTaxInstallmentRepository
}

// NewTaxReminderReader builds the reader over the RLS-subject pgx pool.
func NewTaxReminderReader(pool *pgxpool.Pool) *TaxReminderReader {
	return &TaxReminderReader{
		pool:            pool,
		installmentRepo: NewSqlcTaxInstallmentRepository(pool),
	}
}

// InstallmentWithAccountRow is an installment plus its tax account's tenant/owner identity.
type InstallmentWithAccountRow struct {
	domain.TaxInstallment
	TenantID sharedDomain.ID
	OwnerID  sharedDomain.ID
}

// FindInstallmentsDueInRange returns installments (with account identity) whose due date is within
// [start, end] and whose status is in statuses. Cross-tenant.
func (r *TaxReminderReader) FindInstallmentsDueInRange(ctx context.Context, start, end time.Time, statuses []string) ([]InstallmentWithAccountRow, error) {
	return r.findForReminders(ctx, statuses, pgTimestamptz(start), pgTimestamptz(end))
}

// FindOverdueInstallments returns installments (with account identity) due on/before today whose
// status is in statuses. Cross-tenant.
func (r *TaxReminderReader) FindOverdueInstallments(ctx context.Context, today time.Time, statuses []string) ([]InstallmentWithAccountRow, error) {
	return r.findForReminders(ctx, statuses, pgtype.Timestamptz{}, pgTimestamptz(today))
}

// FindEscalationInstallments returns overdue installments (with account identity) due on/before the
// cutoff. Cross-tenant.
func (r *TaxReminderReader) FindEscalationInstallments(ctx context.Context, cutoff time.Time) ([]InstallmentWithAccountRow, error) {
	return r.findForReminders(ctx, []string{string(domain.InstallmentStatusOverdue)}, pgtype.Timestamptz{}, pgTimestamptz(cutoff))
}

// findForReminders runs the cross-tenant installment scan + owner-id enrichment via the SECURITY
// DEFINER functions under a system tx.
func (r *TaxReminderReader) findForReminders(ctx context.Context, statuses []string, from, to pgtype.Timestamptz) ([]InstallmentWithAccountRow, error) {
	var out []InstallmentWithAccountRow
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		q := taxsqlc.NewQuerier(tx)
		rows, err := q.FindInstallmentsForReminders(ctx, taxdb.FindInstallmentsForRemindersParams{
			Column1: statuses, PDueFrom: from, PDueTo: to,
		})
		if err != nil {
			return err
		}
		insts := make([]*domain.TaxInstallment, 0, len(rows))
		acctIDs := make([]pgtype.UUID, 0, len(rows))
		seen := make(map[string]bool)
		for _, row := range rows {
			inst, err := taxInstallmentToDomain(row)
			if err != nil {
				return err
			}
			insts = append(insts, inst)
			if k := inst.TaxAccountID.String(); !seen[k] {
				seen[k] = true
				acctIDs = append(acctIDs, idToPgUUID(inst.TaxAccountID))
			}
		}
		ownerByAccount := make(map[string]sharedDomain.ID, len(acctIDs))
		if len(acctIDs) > 0 {
			accounts, err := q.ListPropertyTaxAccountsByIDs(ctx, acctIDs)
			if err != nil {
				return err
			}
			for _, a := range accounts {
				ownerByAccount[pgUUIDToID(a.ID).String()] = pgUUIDToID(a.OwnerID)
			}
		}
		out = make([]InstallmentWithAccountRow, 0, len(insts))
		for _, inst := range insts {
			out = append(out, InstallmentWithAccountRow{
				TaxInstallment: *inst,
				TenantID:       inst.TenantID,
				OwnerID:        ownerByAccount[inst.TaxAccountID.String()],
			})
		}
		return nil
	})
	return out, err
}

// UpdateInstallment persists an installment (used to flip status to overdue). Delegated to the
// sqlc installment repo.
func (r *TaxReminderReader) UpdateInstallment(ctx context.Context, installment *domain.TaxInstallment) error {
	return r.installmentRepo.Update(ctx, installment)
}

// UpcomingPaymentsDue returns a tenant's not-fully-paid installments due within [start, end).
func (r *TaxReminderReader) UpcomingPaymentsDue(ctx context.Context, start, end time.Time, tenantID sharedDomain.ID) ([]*domain.TaxInstallment, error) {
	statuses := []string{string(domain.InstallmentStatusPending), string(domain.InstallmentStatusPartial)}
	return r.tenantInstallments(ctx, tenantID, func(q *taxdb.Queries) ([]taxdb.TaxTaxInstallment, error) {
		return q.FindTenantInstallmentsDueInRange(ctx, taxdb.FindTenantInstallmentsDueInRangeParams{
			TenantID: idToPgUUID(tenantID), Column2: statuses, DueDate: pgTimestamptz(start), DueDate_2: pgTimestamptz(end),
		})
	})
}

// OverduePayments returns a tenant's overdue (not-fully-paid) installments due before today.
func (r *TaxReminderReader) OverduePayments(ctx context.Context, today time.Time, tenantID sharedDomain.ID) ([]*domain.TaxInstallment, error) {
	statuses := []string{
		string(domain.InstallmentStatusPending),
		string(domain.InstallmentStatusPartial),
		string(domain.InstallmentStatusOverdue),
	}
	return r.tenantInstallments(ctx, tenantID, func(q *taxdb.Queries) ([]taxdb.TaxTaxInstallment, error) {
		return q.FindTenantInstallmentsOverdue(ctx, taxdb.FindTenantInstallmentsOverdueParams{
			TenantID: idToPgUUID(tenantID), Column2: statuses, DueDate: pgTimestamptz(today),
		})
	})
}

func (r *TaxReminderReader) tenantInstallments(ctx context.Context, tenantID sharedDomain.ID, list func(*taxdb.Queries) ([]taxdb.TaxTaxInstallment, error)) ([]*domain.TaxInstallment, error) {
	var out []*domain.TaxInstallment
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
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
	return out, err
}
