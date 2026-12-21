package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// owner_account_sqlc_reader.go holds the sqlc/pgx READ implementations for
// OwnerAccountRepository — kept separate from the GORM implementation in
// owner_account_repository.go so the GORM path can be deleted as one file when
// the reads flag is retired (Track C — Phase 1, extended by the deferred-reads
// phase). Each read runs through the generated querier bound to a
// database.RunInTenantTx (SET LOCAL ROLE + app.current_tenant_id), so RLS
// enforces the same tenant isolation the GORM path gets from
// TenantContextMiddleware. The queries carry no tenant_id predicate by design
// — RLS scopes them — and the not-found semantics match the GORM path exactly
// (a NotFoundError, not a nil result). The fixed-shape reads (GetByID,
// GetByOwnerID, GetActiveByOwner), the aggregates wave (GetTotalOwed,
// CountByStatus, CountAll), and — as of the deferred-reads phase — FindAll,
// FindByStatus (+ FindPendingPayout), and FindFiltered are all migrated here.

// getByIDSQLC mirrors getByIDGORM over the pilot pool.
func (r *OwnerAccountRepository) getByIDSQLC(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.OwnerAccount, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.OwnerAccount
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetOwnerAccountByID(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			result = ownerAccountRowToDomain(row)
			return fillOwnerSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, result)
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("OwnerAccount", id.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get owner account: %w", err)
	}
	return result, nil
}

// getByOwnerIDSQLC mirrors getByOwnerIDGORM over the pilot pool: the owner's
// most-recently-opened account (opened_at DESC, LIMIT 1).
func (r *OwnerAccountRepository) getByOwnerIDSQLC(ctx context.Context, ownerID, tenantID sharedDomain.ID) (*domain.OwnerAccount, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.OwnerAccount
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetOwnerAccountByOwnerID(ctx, idToPgUUID(ownerID))
			if err != nil {
				return err
			}
			result = ownerAccountRowToDomain(row)
			return fillOwnerSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, result)
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("OwnerAccount", ownerID.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get owner account by owner ID: %w", err)
	}
	return result, nil
}

// getActiveByOwnerSQLC mirrors getActiveByOwnerGORM over the pilot pool: the
// owner's open account (closed_at IS NULL).
func (r *OwnerAccountRepository) getActiveByOwnerSQLC(ctx context.Context, ownerID, tenantID sharedDomain.ID) (*domain.OwnerAccount, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.OwnerAccount
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetActiveOwnerAccountByOwnerID(ctx, idToPgUUID(ownerID))
			if err != nil {
				return err
			}
			result = ownerAccountRowToDomain(row)
			return fillOwnerSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, result)
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("OwnerAccount", ownerID.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get active owner account: %w", err)
	}
	return result, nil
}

// getTotalOwedSQLC mirrors getTotalOwedGORM over the pilot pool: the sum of
// positive balances (agency owes owner) for open accounts, in minor units.
func (r *OwnerAccountRepository) getTotalOwedSQLC(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result financialdb.GetOwnerAccountTotalOwedRow
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetOwnerAccountTotalOwed(ctx)
			if err != nil {
				return err
			}
			result = row
			return nil
		})
	if err != nil {
		return sharedDomain.Money{}, fmt.Errorf("failed to get total owed: %w", err)
	}

	cur := result.Currency
	if cur == "" {
		cur = "XOF"
	}
	return sharedDomain.NewMoneyFromMinorUnits(result.Total, cur), nil
}

// countByStatusSQLC mirrors countByStatusGORM over the pilot pool: a count of
// owner accounts grouped by status.
func (r *OwnerAccountRepository) countByStatusSQLC(ctx context.Context, tenantID sharedDomain.ID) (map[domain.OwnerAccountStatus]int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var rows []financialdb.CountOwnerAccountsByStatusRow
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			result, err := financialsqlc.NewQuerier(tx).CountOwnerAccountsByStatus(ctx)
			if err != nil {
				return err
			}
			rows = result
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to count by status: %w", err)
	}

	counts := make(map[domain.OwnerAccountStatus]int64)
	for _, row := range rows {
		counts[domain.OwnerAccountStatus(row.Status)] = row.Count
	}
	return counts, nil
}

// countAllSQLC mirrors countAllGORM over the pilot pool: the total number of
// owner accounts.
func (r *OwnerAccountRepository) countAllSQLC(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var total int64
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			count, err := financialsqlc.NewQuerier(tx).CountOwnerAccountsAll(ctx)
			if err != nil {
				return err
			}
			total = count
			return nil
		})
	if err != nil {
		return 0, fmt.Errorf("failed to count owner accounts: %w", err)
	}
	return total, nil
}

// nullablePgText maps a nil filter pointer to an invalid (SQL NULL)
// pgtype.Text and a set one to its bound value — the shape the
// sqlc.narg("NULL OR =") idiom expects (a NULL narg short-circuits its filter
// branch to TRUE). Shared by the owner_account and renter_account
// FindFiltered dispatches.
func nullablePgText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

// findAllSQLC mirrors findAllGORM over the pilot pool: all of the caller's
// owner accounts, opened_at DESC, paginated. The total reuses
// CountOwnerAccountsAll — RLS already scopes it to the caller's tenant, and it
// is the exact same unfiltered COUNT(*) findAllGORM's Count() would compute.
func (r *OwnerAccountRepository) findAllSQLC(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.OwnerAccount, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		accounts []*domain.OwnerAccount
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountOwnerAccountsAll(ctx)
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListOwnerAccountsForTenant(ctx, financialdb.ListOwnerAccountsForTenantParams{
				Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			accounts = make([]*domain.OwnerAccount, 0, len(rows))
			for _, row := range rows {
				accounts = append(accounts, ownerAccountRowToDomain(row))
			}
			return fillOwnerSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, accounts...)
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find owner accounts: %w", err)
	}
	return accounts, total, nil
}

// findByStatusSQLC mirrors findByStatusGORM over the pilot pool: owner
// accounts with the given status, opened_at DESC, paginated. Also backs
// FindPendingPayout, which calls FindByStatus (and therefore this dispatch)
// with a fixed status value.
func (r *OwnerAccountRepository) findByStatusSQLC(ctx context.Context, status domain.OwnerAccountStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.OwnerAccount, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		accounts []*domain.OwnerAccount
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountOwnerAccountsWhereStatus(ctx, string(status))
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListOwnerAccountsByStatus(ctx, financialdb.ListOwnerAccountsByStatusParams{
				Status: string(status), Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			accounts = make([]*domain.OwnerAccount, 0, len(rows))
			for _, row := range rows {
				accounts = append(accounts, ownerAccountRowToDomain(row))
			}
			return fillOwnerSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, accounts...)
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find owner accounts by status: %w", err)
	}
	return accounts, total, nil
}

// findFilteredSQLC mirrors findFilteredGORM over the pilot pool: the 8
// optional P10b filters, all expressed with sqlc.narg (see
// ListOwnerAccountsFiltered / CountOwnerAccountsFiltered in owner_account.sql)
// — no predicate needed a squirrel/dynamic-builder fallback.
func (r *OwnerAccountRepository) findFilteredSQLC(ctx context.Context, tenantID sharedDomain.ID, filters domain.OwnerAccountFilters, limit, offset int) ([]*domain.OwnerAccount, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var statusArg pgtype.Text
	if filters.Status != nil {
		statusArg = pgtype.Text{String: string(*filters.Status), Valid: true}
	}
	propertyIDArg := optionalPgUUID(filters.PropertyID)
	propertyCodeArg := nullablePgText(filters.PropertyCode)
	qArg := nullablePgText(filters.Q)
	dateFromArg := pgTimestamptzFromPtr(filters.DateFrom)
	dateToArg := pgTimestamptzFromPtr(filters.DateTo)
	amountMinArg := optionalPgInt8(filters.AmountMin)
	amountMaxArg := optionalPgInt8(filters.AmountMax)

	var (
		accounts []*domain.OwnerAccount
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountOwnerAccountsFiltered(ctx, financialdb.CountOwnerAccountsFilteredParams{
				Status: statusArg, PropertyID: propertyIDArg, PropertyCode: propertyCodeArg,
				Q: qArg, DateFrom: dateFromArg, DateTo: dateToArg,
				AmountMin: amountMinArg, AmountMax: amountMaxArg,
			})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListOwnerAccountsFiltered(ctx, financialdb.ListOwnerAccountsFilteredParams{
				Status: statusArg, PropertyID: propertyIDArg, PropertyCode: propertyCodeArg,
				Q: qArg, DateFrom: dateFromArg, DateTo: dateToArg,
				AmountMin: amountMinArg, AmountMax: amountMaxArg,
				Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			accounts = make([]*domain.OwnerAccount, 0, len(rows))
			for _, row := range rows {
				accounts = append(accounts, ownerAccountRowToDomain(row))
			}
			return fillOwnerSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, accounts...)
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find filtered owner accounts: %w", err)
	}
	return accounts, total, nil
}

// ownerAccountRowToDomain maps a generated sqlc row onto the domain entity,
// producing the same shape the GORM path returns. Version is intentionally not
// mapped — the domain carries it gorm:"-" (in-memory only), so the GORM read
// never populates it either.
func ownerAccountRowToDomain(row financialdb.FinancialOwnerAccount) *domain.OwnerAccount {
	acct := &domain.OwnerAccount{
		OwnerID:              pgUUIDToID(row.OwnerID),
		OwnerName:            row.OwnerName.String, // NULL ⇒ "", matching the GORM read
		OwnerEmail:           row.OwnerEmail.String,
		OwnerPhone:           row.OwnerPhone.String,
		Status:               domain.OwnerAccountStatus(row.Status),
		Balance:              row.Balance,
		Currency:             row.Currency,
		CommissionType:       row.CommissionType.String,
		CommissionRate:       numericToFloat(row.CommissionRate),
		PaymentScheduleID:    pgUUIDToIDPtr(row.PaymentScheduleID),
		PrimaryBankAccountID: pgUUIDToIDPtr(row.PrimaryBankAccountID),
		TaxManagement:        row.TaxManagement.String,
		LastStatementID:      pgUUIDToIDPtr(row.LastStatementID),
		LastPayoutDate:       pgTimestamptzPtr(row.LastPayoutDate),
		ClosedAt:             pgTimestamptzPtr(row.ClosedAt),
		Notes:                row.Notes.String,
		Metadata:             sharedDomain.JSONRaw(row.Metadata),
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
