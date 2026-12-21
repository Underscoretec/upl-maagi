package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// renter_account_sqlc_reader.go holds the sqlc/pgx READ implementations for
// RenterAccountRepository — kept separate from the GORM implementation in
// renter_account_repository.go so the GORM path can be deleted as one file
// when the reads flag is retired (Track C — Phase 1, extended by the
// deferred-reads phase). Each read runs through the generated querier bound
// to a database.RunInTenantTx (SET LOCAL ROLE + app.current_tenant_id), so
// RLS enforces the same tenant isolation the GORM path gets from
// TenantContextMiddleware. Every query ALSO carries an explicit tenant_id
// predicate (mirroring the GORM path's `WHERE tenant_id = ?`) as defense-in-depth
// — so a read stays correctly tenant-scoped even on a connection where RLS is
// bypassed (a superuser/BYPASSRLS role, or a pool that has not SET ROLE
// app_user). The not-found semantics match the GORM path exactly (a
// NotFoundError, not a nil result). The fixed-shape reads (GetByID,
// GetByRenterID, GetByLeaseID, GetActiveByRenter), the aggregates wave
// (GetTotalOutstanding, CountByStatus, CountAll), and — as of the
// deferred-reads phase — FindAll, FindByStatus (+ FindInArrears /
// FindAwaitingRefund), FindByProperty, FindOverdueRefunds, and FindFiltered
// are all migrated here.

// getByIDSQLC mirrors getByIDGORM over the pilot pool.
func (r *RenterAccountRepository) getByIDSQLC(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.RenterAccount, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.RenterAccount
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetRenterAccountByID(ctx, financialdb.GetRenterAccountByIDParams{
				ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			result = renterAccountRowToDomain(row)
			return fillRenterSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, result)
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("RenterAccount", id.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get renter account: %w", err)
	}
	return result, nil
}

// getByRenterIDSQLC mirrors getByRenterIDGORM over the pilot pool: the
// renter's most-recently-opened account (opened_at DESC, LIMIT 1).
func (r *RenterAccountRepository) getByRenterIDSQLC(ctx context.Context, renterID, tenantID sharedDomain.ID) (*domain.RenterAccount, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.RenterAccount
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetRenterAccountByRenterID(ctx, financialdb.GetRenterAccountByRenterIDParams{
				RenterID: idToPgUUID(renterID), TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			result = renterAccountRowToDomain(row)
			return fillRenterSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, result)
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("RenterAccount", renterID.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get renter account by renter ID: %w", err)
	}
	return result, nil
}

// getByLeaseIDSQLC mirrors getByLeaseIDGORM over the pilot pool.
func (r *RenterAccountRepository) getByLeaseIDSQLC(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*domain.RenterAccount, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.RenterAccount
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetRenterAccountByLeaseID(ctx, financialdb.GetRenterAccountByLeaseIDParams{
				LeaseID: idToPgUUID(leaseID), TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			result = renterAccountRowToDomain(row)
			return fillRenterSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, result)
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("RenterAccount", leaseID.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get renter account by lease ID: %w", err)
	}
	return result, nil
}

// getActiveByRenterSQLC mirrors getActiveByRenterGORM over the pilot pool: the
// renter's open account (closed_at IS NULL).
func (r *RenterAccountRepository) getActiveByRenterSQLC(ctx context.Context, renterID, tenantID sharedDomain.ID) (*domain.RenterAccount, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.RenterAccount
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetActiveRenterAccountByRenterID(ctx, financialdb.GetActiveRenterAccountByRenterIDParams{
				RenterID: idToPgUUID(renterID), TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			result = renterAccountRowToDomain(row)
			return fillRenterSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, result)
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("RenterAccount", renterID.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get active renter account: %w", err)
	}
	return result, nil
}

// getTotalOutstandingSQLC mirrors getTotalOutstandingGORM over the pilot pool:
// the sum of positive balances (renter owes) for open accounts, in minor units.
func (r *RenterAccountRepository) getTotalOutstandingSQLC(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result financialdb.GetRenterAccountTotalOutstandingRow
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetRenterAccountTotalOutstanding(ctx, idToPgUUID(tenantID))
			if err != nil {
				return err
			}
			result = row
			return nil
		})
	if err != nil {
		return sharedDomain.Money{}, fmt.Errorf("failed to get total outstanding: %w", err)
	}

	cur := result.Currency
	if cur == "" {
		cur = "XOF"
	}
	return sharedDomain.NewMoneyFromMinorUnits(result.Total, cur), nil
}

// countByStatusSQLC mirrors countByStatusGORM over the pilot pool: a count of
// renter accounts grouped by status.
func (r *RenterAccountRepository) countByStatusSQLC(ctx context.Context, tenantID sharedDomain.ID) (map[domain.RenterAccountStatus]int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var rows []financialdb.CountRenterAccountsByStatusRow
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			result, err := financialsqlc.NewQuerier(tx).CountRenterAccountsByStatus(ctx, idToPgUUID(tenantID))
			if err != nil {
				return err
			}
			rows = result
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to count by status: %w", err)
	}

	counts := make(map[domain.RenterAccountStatus]int64)
	for _, row := range rows {
		counts[domain.RenterAccountStatus(row.Status)] = row.Count
	}
	return counts, nil
}

// countAllSQLC mirrors countAllGORM over the pilot pool: the total number of
// renter accounts.
func (r *RenterAccountRepository) countAllSQLC(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var total int64
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			count, err := financialsqlc.NewQuerier(tx).CountRenterAccountsAll(ctx, idToPgUUID(tenantID))
			if err != nil {
				return err
			}
			total = count
			return nil
		})
	if err != nil {
		return 0, fmt.Errorf("failed to count renter accounts: %w", err)
	}
	return total, nil
}

// findAllSQLC mirrors findAllGORM over the pilot pool: all of the caller's
// renter accounts, opened_at DESC, paginated. The total reuses
// CountRenterAccountsAll — RLS already scopes it to the caller's tenant, and
// it is the exact same unfiltered COUNT(*) findAllGORM's Count() would
// compute.
func (r *RenterAccountRepository) findAllSQLC(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		accounts []*domain.RenterAccount
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountRenterAccountsAll(ctx, idToPgUUID(tenantID))
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListRenterAccountsForTenant(ctx, financialdb.ListRenterAccountsForTenantParams{
				TenantID: idToPgUUID(tenantID), Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			accounts = make([]*domain.RenterAccount, 0, len(rows))
			for _, row := range rows {
				accounts = append(accounts, renterAccountRowToDomain(row))
			}
			return fillRenterSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, accounts...)
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find renter accounts: %w", err)
	}
	return accounts, total, nil
}

// findByStatusSQLC mirrors findByStatusGORM over the pilot pool: renter
// accounts with the given status, opened_at DESC, paginated. Also backs
// FindInArrears / FindAwaitingRefund, which call FindByStatus (and therefore
// this dispatch) with a fixed status value.
func (r *RenterAccountRepository) findByStatusSQLC(ctx context.Context, status domain.RenterAccountStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		accounts []*domain.RenterAccount
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountRenterAccountsWhereStatus(ctx, financialdb.CountRenterAccountsWhereStatusParams{TenantID: idToPgUUID(tenantID), Status: string(status)})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListRenterAccountsByStatus(ctx, financialdb.ListRenterAccountsByStatusParams{
				TenantID: idToPgUUID(tenantID), Status: string(status), Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			accounts = make([]*domain.RenterAccount, 0, len(rows))
			for _, row := range rows {
				accounts = append(accounts, renterAccountRowToDomain(row))
			}
			return fillRenterSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, accounts...)
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find renter accounts by status: %w", err)
	}
	return accounts, total, nil
}

// findByPropertySQLC mirrors findByPropertyGORM over the pilot pool: renter
// accounts on the given property, opened_at DESC, paginated.
func (r *RenterAccountRepository) findByPropertySQLC(ctx context.Context, propertyID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		accounts []*domain.RenterAccount
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountRenterAccountsByProperty(ctx, financialdb.CountRenterAccountsByPropertyParams{TenantID: idToPgUUID(tenantID), PropertyID: idToPgUUID(propertyID)})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListRenterAccountsByProperty(ctx, financialdb.ListRenterAccountsByPropertyParams{
				TenantID: idToPgUUID(tenantID), PropertyID: idToPgUUID(propertyID), Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			accounts = make([]*domain.RenterAccount, 0, len(rows))
			for _, row := range rows {
				accounts = append(accounts, renterAccountRowToDomain(row))
			}
			return fillRenterSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, accounts...)
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find renter accounts by property: %w", err)
	}
	return accounts, total, nil
}

// findOverdueRefundsSQLC mirrors findOverdueRefundsGORM over the pilot pool:
// accounts awaiting refund whose settlement_due_date is before the caller-
// supplied `now` (bound as a parameter, not the SQL now() function — the same
// contract as the GORM path), settlement_due_date ASC, paginated.
func (r *RenterAccountRepository) findOverdueRefundsSQLC(ctx context.Context, tenantID sharedDomain.ID, now time.Time, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	asOf := pgTimestamptzFromTime(now)
	var (
		accounts []*domain.RenterAccount
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountRenterAccountsOverdueRefunds(ctx, financialdb.CountRenterAccountsOverdueRefundsParams{TenantID: idToPgUUID(tenantID), AsOf: asOf})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListRenterAccountsOverdueRefunds(ctx, financialdb.ListRenterAccountsOverdueRefundsParams{
				TenantID: idToPgUUID(tenantID), AsOf: asOf, Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			accounts = make([]*domain.RenterAccount, 0, len(rows))
			for _, row := range rows {
				accounts = append(accounts, renterAccountRowToDomain(row))
			}
			return fillRenterSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, accounts...)
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find overdue refunds: %w", err)
	}
	return accounts, total, nil
}

// findFilteredSQLC mirrors findFilteredGORM over the pilot pool: the optional
// P10b filters, all expressed with sqlc.narg (see ListRenterAccountsFiltered /
// CountRenterAccountsFiltered in renter_account.sql) — no predicate needed a
// squirrel/dynamic-builder fallback.
func (r *RenterAccountRepository) findFilteredSQLC(ctx context.Context, tenantID sharedDomain.ID, filters domain.RenterAccountFilters, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var statusArg pgtype.Text
	if filters.Status != nil {
		statusArg = pgtype.Text{String: string(*filters.Status), Valid: true}
	}
	propertyIDArg := optionalPgUUID(filters.PropertyID)
	propertyCodeArg := nullablePgText(filters.PropertyCode)
	renterCodeArg := nullablePgText(filters.RenterCode)
	qArg := nullablePgText(filters.Q)
	dateFromArg := pgTimestamptzFromPtr(filters.DateFrom)
	dateToArg := pgTimestamptzFromPtr(filters.DateTo)
	amountMinArg := optionalPgInt8(filters.AmountMin)
	amountMaxArg := optionalPgInt8(filters.AmountMax)

	var (
		accounts []*domain.RenterAccount
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountRenterAccountsFiltered(ctx, financialdb.CountRenterAccountsFilteredParams{
				TenantID: idToPgUUID(tenantID),
				Status:   statusArg, PropertyID: propertyIDArg, PropertyCode: propertyCodeArg,
				RenterCode: renterCodeArg, Q: qArg, DateFrom: dateFromArg, DateTo: dateToArg,
				AmountMin: amountMinArg, AmountMax: amountMaxArg,
			})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListRenterAccountsFiltered(ctx, financialdb.ListRenterAccountsFilteredParams{
				TenantID: idToPgUUID(tenantID),
				Status:   statusArg, PropertyID: propertyIDArg, PropertyCode: propertyCodeArg,
				RenterCode: renterCodeArg, Q: qArg, DateFrom: dateFromArg, DateTo: dateToArg,
				AmountMin: amountMinArg, AmountMax: amountMaxArg,
				Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			accounts = make([]*domain.RenterAccount, 0, len(rows))
			for _, row := range rows {
				accounts = append(accounts, renterAccountRowToDomain(row))
			}
			return fillRenterSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, accounts...)
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find filtered renter accounts: %w", err)
	}
	return accounts, total, nil
}

// renterAccountRowToDomain maps a generated sqlc row onto the domain entity,
// producing the same shape the GORM path returns. Version is intentionally
// not mapped from the row struct's Version field even though the table does
// carry a `version` column — the domain's Version field is “ (see
// sharedDomain.AggregateRoot) and the GORM read never populates it either, so
// leaving it unset here preserves parity.
func renterAccountRowToDomain(row financialdb.FinancialRenterAccount) *domain.RenterAccount {
	acct := &domain.RenterAccount{
		RenterID:            pgUUIDToID(row.RenterID),
		RenterName:          row.RenterName.String, // NULL ⇒ "", matching the GORM read
		RenterEmail:         row.RenterEmail.String,
		RenterPhone:         row.RenterPhone.String,
		LeaseID:             pgUUIDToID(row.LeaseID),
		PropertyID:          pgUUIDToID(row.PropertyID),
		UnitID:              pgUUIDToIDPtr(row.UnitID),
		OwnerID:             pgUUIDToID(row.OwnerID),
		EngagementID:        pgUUIDToIDPtr(row.EngagementID),
		Status:              domain.RenterAccountStatus(row.Status),
		BillingMode:         domain.BillingMode(row.BillingMode),
		Balance:             row.Balance,
		Currency:            row.Currency,
		SecurityDepositHeld: row.SecurityDepositHeld,
		SettlementDueDate:   pgTimestamptzPtr(row.SettlementDueDate),
		SettlementInvoiceID: pgUUIDToIDPtr(row.SettlementInvoiceID),
		ClosedAt:            pgTimestamptzPtr(row.ClosedAt),
		Notes:               row.Notes.String,
		Metadata:            sharedDomain.JSONRaw(row.Metadata),
	}
	acct.ID = pgUUIDToID(row.ID)
	acct.TenantID = pgUUIDToID(row.TenantID)
	acct.CreatedBy = pgUUIDToID(row.CreatedBy)
	acct.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.OpenedAt.Valid {
		acct.OpenedAt = row.OpenedAt.Time
	}
	if row.CreatedAt.Valid {
		acct.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		acct.UpdatedAt = row.UpdatedAt.Time
	}
	return acct
}
