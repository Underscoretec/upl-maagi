package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// vendor_account_sqlc_reader.go holds the sqlc/pgx READ implementations for
// VendorAccountRepository — kept separate from the GORM implementation in
// vendor_account_repository.go so the GORM path can be deleted as one file
// when the reads flag is retired (Batch 0 — Phase 1). Each read runs through
// the generated querier bound to a database.RunInTenantTx (SET LOCAL ROLE +
// app.current_tenant_id), so RLS enforces the same tenant isolation the GORM
// path gets from TenantContextMiddleware. The queries carry no tenant_id
// predicate by design — RLS scopes them, even though the GORM path adds a
// redundant tenant_id filter on top for both — and the not-found semantics
// match the GORM path exactly.
//
// GetByID and GetByVendorID are fixed-shape point reads. AgingReport (the
// aggregates wave — a fixed-predicate GROUP BY as of a given timestamp) is
// also migrated. List (pagination) stays on GORM.

// getByIDSQLC mirrors getByIDGORM over the pilot pool.
func (r *VendorAccountRepository) getByIDSQLC(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.VendorAccount
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetVendorAccountByID(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			result = vendorAccountRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("vendor_account_not_found", "vendor account not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get vendor account: %w", err)
	}
	return result, nil
}

// getByVendorIDSQLC mirrors getByVendorIDGORM over the pilot pool.
func (r *VendorAccountRepository) getByVendorIDSQLC(ctx context.Context, vendorID, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.VendorAccount
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetVendorAccountByVendorID(ctx, idToPgUUID(vendorID))
			if err != nil {
				return err
			}
			result = vendorAccountRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("vendor_account_not_found", "vendor account not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get vendor account by vendor ID: %w", err)
	}
	return result, nil
}

// listSQLC mirrors listGORM over the pilot pool: paginated, no filters, ORDER
// BY created_at DESC matching the GORM .Order(...) call. Tenant-scoped via
// RunInTenantTx; the query carries no tenant_id predicate — RLS scopes it.
func (r *VendorAccountRepository) listSQLC(ctx context.Context, tenantID sharedDomain.ID, page, limit int) ([]*domain.VendorAccount, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	offset := (page - 1) * limit

	var (
		accounts []*domain.VendorAccount
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountVendorAccounts(ctx)
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListVendorAccounts(ctx, financialdb.ListVendorAccountsParams{
				Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			accounts = make([]*domain.VendorAccount, 0, len(rows))
			for _, row := range rows {
				accounts = append(accounts, vendorAccountRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list vendor accounts: %w", err)
	}
	return accounts, total, nil
}

// agingReportSQLC mirrors agingReportGORM over the pilot pool: outstanding
// vendor payables (balance > 0) as of asOf, bucketed by the oldest ledger
// entry age per vendor. The bucketing logic (Add per bucket, accumulate
// Total, currency selection from the first row) is identical to the GORM
// path — only the row source changes.
func (r *VendorAccountRepository) agingReportSQLC(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time) (*domain.VendorAgingReport, error) {
	userRole := database.UserRoleFromContext(ctx)

	var rows []financialdb.VendorAccountAgingReportRow
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			result, err := financialsqlc.NewQuerier(tx).VendorAccountAgingReport(ctx, pgTimestamptzFromTime(asOf))
			if err != nil {
				return err
			}
			rows = result
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("vendor AgingReport: %w", err)
	}

	currency := "XOF"
	if len(rows) > 0 && rows[0].BalanceCurrency != "" {
		currency = rows[0].BalanceCurrency
	}

	report := &domain.VendorAgingReport{
		Current:    sharedDomain.NewMoneyFromMinorUnits(0, currency),
		Days31to60: sharedDomain.NewMoneyFromMinorUnits(0, currency),
		Days61to90: sharedDomain.NewMoneyFromMinorUnits(0, currency),
		Days90Plus: sharedDomain.NewMoneyFromMinorUnits(0, currency),
		Total:      sharedDomain.NewMoneyFromMinorUnits(0, currency),
		ByVendor:   make([]domain.VendorAgingEntry, 0, len(rows)),
	}

	for _, rw := range rows {
		bal := sharedDomain.NewMoneyFromMinorUnits(rw.BalanceAmount, rw.BalanceCurrency)
		ageInDays := int(rw.OldestDays)

		// Bucket the balance
		var err error
		switch {
		case ageInDays <= 30:
			report.Current, err = report.Current.Add(bal)
		case ageInDays <= 60:
			report.Days31to60, err = report.Days31to60.Add(bal)
		case ageInDays <= 90:
			report.Days61to90, err = report.Days61to90.Add(bal)
		default:
			report.Days90Plus, err = report.Days90Plus.Add(bal)
		}
		if err != nil {
			// Currency mismatch: skip bucketing but still accumulate total
			_ = err
		}
		report.Total, _ = report.Total.Add(bal)

		report.ByVendor = append(report.ByVendor, domain.VendorAgingEntry{
			VendorID:       pgUUIDToID(rw.VendorID),
			VendorName:     rw.VendorName,
			Balance:        bal,
			OldestEntryAge: ageInDays,
		})
	}

	return report, nil
}

// vendorAccountRowToDomain maps a generated sqlc row onto the domain entity,
// producing the same shape the GORM path returns. Version is intentionally
// not mapped — the domain carries it via AggregateRoot with gorm:"-"
// (in-memory only), so the GORM read never populates it either.
func vendorAccountRowToDomain(row financialdb.FinancialVendorAccount) *domain.VendorAccount {
	a := &domain.VendorAccount{
		VendorID: pgUUIDToID(row.VendorID),
		Balance:  row.Balance,
		Currency: row.Currency,
		Status:   domain.VendorAccountStatus(row.Status),
	}
	a.ID = pgUUIDToID(row.ID)
	a.TenantID = pgUUIDToID(row.TenantID)
	a.CreatedBy = pgUUIDToID(row.CreatedBy)
	a.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.CreatedAt.Valid {
		a.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		a.UpdatedAt = row.UpdatedAt.Time
	}
	return a
}
