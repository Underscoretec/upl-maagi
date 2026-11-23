package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// agency_account_sqlc_reader.go holds the sqlc/pgx READ implementations for
// AgencyAccountRepository — kept separate from the GORM implementation in
// agency_account_repository.go so the GORM path can be deleted as one file when
// the reads flag is retired (Track C — Phase 1). Each read runs through the
// generated querier bound to a database.RunInTenantTx (SET LOCAL ROLE +
// app.current_tenant_id), so RLS enforces the same tenant isolation the GORM
// path gets from TenantContextMiddleware. The queries carry no tenant_id
// predicate by design — RLS scopes them — and the not-found semantics match the
// GORM path exactly (a NotFoundError, not a nil result).

// getByIDSQLC mirrors getByIDGORM over the pilot pool.
func (r *AgencyAccountRepository) getByIDSQLC(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.AgencyAccount, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.AgencyAccount
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetAgencyAccountByID(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			result = agencyAccountRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("AgencyAccount", id.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get agency account: %w", err)
	}
	return result, nil
}

// getByKindSQLC backs both getByTenantIDSQLC and findByTenantAndKindSQLC. RLS
// scopes the tenant; kind selects the row. notFoundID is the identifier the GORM
// path puts in its NotFoundError, so the two callers report the same message.
func (r *AgencyAccountRepository) getByKindSQLC(ctx context.Context, tenantID sharedDomain.ID, kind domain.AgencyAccountKind, notFoundID string) (*domain.AgencyAccount, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.AgencyAccount
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetAgencyAccountByKind(ctx, string(kind))
			if err != nil {
				return err
			}
			result = agencyAccountRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("AgencyAccount", notFoundID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get agency account by kind: %w", err)
	}
	return result, nil
}

// agencyAccountRowToDomain maps a generated sqlc row onto the domain entity,
// producing the same shape the GORM path returns. Version is intentionally not
// mapped — the domain carries it gorm:"-" (in-memory only), so the GORM read
// never populates it either.
func agencyAccountRowToDomain(row financialdb.FinancialAgencyAccount) *domain.AgencyAccount {
	acct := &domain.AgencyAccount{
		Name:            row.Name,
		Status:          domain.AgencyAccountStatus(row.Status),
		Kind:            domain.AgencyAccountKind(row.Kind),
		Balance:         row.Balance,
		Currency:        row.Currency,
		FiscalYearStart: int(row.FiscalYearStart),
		Notes:           row.Notes.String, // NULL ⇒ "", matching the GORM read
		Metadata:        sharedDomain.JSONRaw(row.Metadata),
	}
	acct.ID = pgUUIDToID(row.ID)
	acct.TenantID = pgUUIDToID(row.TenantID)
	acct.CreatedBy = pgUUIDToID(row.CreatedBy)
	acct.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.OpenedAt.Valid {
		acct.OpenedAt = row.OpenedAt.Time
	}
	acct.ClosedAt = pgTimestamptzPtr(row.ClosedAt)
	if row.CreatedAt.Valid {
		acct.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		acct.UpdatedAt = row.UpdatedAt.Time
	}
	return acct
}
