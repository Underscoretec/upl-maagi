package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// agency_account_pgx_writer.go — Bundle 5a-2 (ADDITIVE — no caller flipped
// yet): the pgx `*OnTx` write primitives for AgencyAccountRepository, added
// ALONGSIDE the existing GORM Create/Update/GetOrCreate in
// agency_account_repository.go (untouched). Nothing in this bundle switches a
// caller to use these methods.
//
// CreateOnTx/UpdateOnTx mirror AgencyAccountRepository.Create (plain
// db.Create(account)) and .Update (db.Save(account), with UpdatedAt stamped at
// call time — neither of AgencyAccount's domain methods (UpdateBalance,
// UpdateStatus) set UpdatedAt themselves; GORM's autoUpdateTime tag was the
// sole stamping mechanism on the GORM path).
//
// GetOrCreateOnTx mirrors AgencyAccountRepository.GetOrCreate's
// read-modify-write, all on the SAME caller tx: look up the
// commission_revenue row via GetAgencyAccountByKind, and on a miss, construct
// + insert a new one. A concurrent request racing to create the same
// (tenant_id, kind) row would normally abort the WHOLE caller transaction on
// the uq_agency_account_tenant_kind unique-violation (Postgres poisons a tx
// after any statement error), so the INSERT runs inside a pgx pseudo-nested
// transaction (tx.Begin — a SAVEPOINT) that can be rolled back in isolation,
// letting the caller's tx continue with a re-read of the now-existing row —
// the pgx equivalent of the GORM path's create-then-reread race guard
// (agency_account_repository.go:91).

const uqAgencyAccountTenantKind = "uq_agency_account_tenant_kind"

// CreateOnTx inserts a new agency account on a pgx transaction. Mirrors
// AgencyAccountRepository.Create's plain db.Create(account) — no GORM hooks
// besides autoCreateTime/autoUpdateTime, both already satisfied by the values
// NewAgencyAccount's/NewCashAgencyAccount's NewAggregateRoot sets at
// construction time.
func (r *AgencyAccountRepository) CreateOnTx(ctx context.Context, tx pgx.Tx, a *domain.AgencyAccount) error {
	if err := financialsqlc.NewQuerier(tx).CreateAgencyAccount(ctx, agencyAccountToCreateParams(a)); err != nil {
		return fmt.Errorf("failed to create agency account (pgx): %w", err)
	}
	return nil
}

// UpdateOnTx persists changes to an existing agency account on a pgx
// transaction. Stamps a.UpdatedAt = now() before mapping (mirroring GORM's
// autoUpdateTime tag) and mutates the caller's aggregate to match what was
// persisted, exactly as GORM's in-place struct mutation would.
func (r *AgencyAccountRepository) UpdateOnTx(ctx context.Context, tx pgx.Tx, a *domain.AgencyAccount) error {
	a.UpdatedAt = time.Now().UTC()
	rows, err := financialsqlc.NewQuerier(tx).UpdateAgencyAccount(ctx, agencyAccountToUpdateParams(a))
	if err != nil {
		return fmt.Errorf("failed to update agency account (pgx): %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError("agency_account_not_found_or_stale", "agency account not found or has been modified by another operation")
	}
	return nil
}

// GetByIDForUpdateOnTx fetches an agency account with a SELECT ... FOR UPDATE
// row lock, scoped by id AND tenant_id (RLS also scopes tenant, but the
// explicit predicate matches the GORM path's Where clause exactly). The lock is
// released automatically when the caller's tx commits or rolls back. This is
// the agency twin of Owner/RenterAccountRepository.GetByIDForUpdateOnTx, the
// deadlock-guard read the LedgerProjector's pgx write path needs so all three
// account types serialize on the same caller transaction.
func (r *AgencyAccountRepository) GetByIDForUpdateOnTx(ctx context.Context, tx pgx.Tx, id, tenantID sharedDomain.ID) (*domain.AgencyAccount, error) {
	row, err := financialsqlc.NewQuerier(tx).GetAgencyAccountByIDForUpdate(ctx, financialdb.GetAgencyAccountByIDForUpdateParams{
		ID:       idToPgUUID(id),
		TenantID: idToPgUUID(tenantID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("AgencyAccount", id.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get agency account for update (pgx): %w", err)
	}
	return agencyAccountRowToDomain(row), nil
}

// GetOrCreateOnTx returns the tenant's commission_revenue agency account,
// creating it on first use. Mirrors AgencyAccountRepository.GetOrCreate
// exactly, but the whole read-modify-write runs on the caller-supplied tx so
// it can commit atomically with whatever else the caller is doing (e.g. the
// first ledger entry posted for a new tenant). See the file-level comment for
// the savepoint-based race guard.
func (r *AgencyAccountRepository) GetOrCreateOnTx(ctx context.Context, tx pgx.Tx, tenantID, createdBy sharedDomain.ID, currency string) (*domain.AgencyAccount, error) {
	q := financialsqlc.NewQuerier(tx)

	row, err := q.GetAgencyAccountByKind(ctx, string(domain.AgencyAccountKindCommissionRevenue))
	if err == nil {
		return agencyAccountRowToDomain(row), nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed to lookup agency account (pgx): %w", err)
	}

	newAccount, domainErr := domain.NewAgencyAccount(tenantID, createdBy, currency)
	if domainErr != nil {
		return nil, domainErr
	}

	// Insert inside a savepoint: if another transaction commits the same
	// (tenant_id, kind) row first, the unique-violation is contained to the
	// savepoint (rolled back) instead of poisoning the caller's whole tx, so
	// the re-read below can still run.
	createErr := pgx.BeginFunc(ctx, tx, func(sp pgx.Tx) error {
		return financialsqlc.NewQuerier(sp).CreateAgencyAccount(ctx, agencyAccountToCreateParams(newAccount))
	})
	if createErr == nil {
		return newAccount, nil
	}
	if !database.IsUniqueViolation(createErr, uqAgencyAccountTenantKind) {
		return nil, fmt.Errorf("failed to create agency account (pgx): %w", createErr)
	}

	// Race lost: another request created it first — re-read within the same tx.
	row, err = q.GetAgencyAccountByKind(ctx, string(domain.AgencyAccountKindCommissionRevenue))
	if err != nil {
		return nil, fmt.Errorf("failed to re-read agency account after create race (pgx): %w", err)
	}
	return agencyAccountRowToDomain(row), nil
}

// ─── ctx-only (driver-free) siblings ──────────────────────────────────────────
//
// These wrap the *OnTx primitives above in database.InTenantTx so the agency
// account writes compose into a caller's unit-of-work (when the ctx already
// carries a pgx tx — the AgencyAccountService WithinTenantTx case) AND stand
// alone (opening their own tenant-scoped tx otherwise). No pgx.Tx appears in
// their signatures, so the calling application service stays driver-free — the
// pattern the disbursement writer established.
//
// Naming: unlike the disbursement repo (100% pgx), *AgencyAccountRepository
// still carries the GORM domain-interface twins Create/Update/GetOrCreate
// (agency_account_repository.go) because the GORM-transaction callers
// LedgerService / LedgerAdjustmentService enlist them in their own GORM
// units-of-work; those three names therefore cannot be reused for the pgx ctx
// siblings (a same-name pgx method would either collide or, if the interface
// bound to the GORM twin, silently break the pgx service's atomicity). Hence the
// Ctx suffix on the colliding three. GetByIDForUpdate has no GORM twin, so it
// keeps the bare name (matching the disbursement writer).

// GetOrCreateCtx is the ctx-only sibling of GetOrCreateOnTx.
func (r *AgencyAccountRepository) GetOrCreateCtx(ctx context.Context, tenantID, createdBy sharedDomain.ID, currency string) (*domain.AgencyAccount, error) {
	var result *domain.AgencyAccount
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			a, gcErr := r.GetOrCreateOnTx(ctx, tx, tenantID, createdBy, currency)
			if gcErr != nil {
				return gcErr
			}
			result = a
			return nil
		})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetByIDForUpdate is the ctx-only sibling of GetByIDForUpdateOnTx (row-locked read).
func (r *AgencyAccountRepository) GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.AgencyAccount, error) {
	var result *domain.AgencyAccount
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			a, lockErr := r.GetByIDForUpdateOnTx(ctx, tx, id, tenantID)
			if lockErr != nil {
				return lockErr
			}
			result = a
			return nil
		})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateCtx is the ctx-only sibling of UpdateOnTx.
func (r *AgencyAccountRepository) UpdateCtx(ctx context.Context, a *domain.AgencyAccount) error {
	return database.InTenantTx(ctx, r.pilotPool, a.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateOnTx(ctx, tx, a)
		})
}

// CreateCashIfAbsentCtx inserts the account inside a pgx savepoint, swallowing
// the (tenant_id, kind) unique violation as an idempotent no-op and reporting
// whether the row was actually created. It moves the savepoint-based race guard
// that AgencyAccountService.EnsureAccountsProvisioned used to run inline (with
// pgx.BeginFunc) into the repository, so the service stays driver-free. created
// == false means the row already existed (no outbox event should be drained).
func (r *AgencyAccountRepository) CreateCashIfAbsentCtx(ctx context.Context, a *domain.AgencyAccount) (bool, error) {
	var created bool
	err := database.InTenantTx(ctx, r.pilotPool, a.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			createErr := pgx.BeginFunc(ctx, tx, func(sp pgx.Tx) error {
				return r.CreateOnTx(ctx, sp, a)
			})
			if createErr != nil {
				if database.IsUniqueViolation(createErr, uqAgencyAccountTenantKind) {
					created = false
					return nil
				}
				return createErr
			}
			created = true
			return nil
		})
	if err != nil {
		return false, err
	}
	return created, nil
}

// agencyAccountToCreateParams maps a domain.AgencyAccount onto
// CreateAgencyAccount's params, mirroring GORM's column set exactly (all
// columns are always sent). `version` is intentionally omitted — it is
// gorm:"-" on AggregateRoot, so GORM never wrote it either.
func agencyAccountToCreateParams(a *domain.AgencyAccount) financialdb.CreateAgencyAccountParams {
	return financialdb.CreateAgencyAccountParams{
		ID:        idToPgUUID(a.ID),
		TenantID:  idToPgUUID(a.TenantID),
		CreatedAt: pgTimestamptzFromTime(a.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(a.UpdatedAt),
		CreatedBy: idToPgUUID(a.CreatedBy),
		UpdatedBy: idToPgUUID(a.UpdatedBy),

		Name:            a.Name,
		Status:          string(a.Status),
		Kind:            string(a.Kind),
		Balance:         a.Balance,
		Currency:        a.Currency,
		FiscalYearStart: int32(a.FiscalYearStart),

		OpenedAt: pgTimestamptzFromTime(a.OpenedAt),
		ClosedAt: pgTimestamptzFromPtr(a.ClosedAt),

		Notes:    pgText(a.Notes),
		Metadata: json.RawMessage(a.Metadata),
	}
}

// agencyAccountToUpdateParams maps a domain.AgencyAccount onto
// UpdateAgencyAccount's params — the same column set as
// agencyAccountToCreateParams, minus the immutable
// id/tenant_id/created_at/created_by (id/tenant_id are used for the WHERE).
func agencyAccountToUpdateParams(a *domain.AgencyAccount) financialdb.UpdateAgencyAccountParams {
	return financialdb.UpdateAgencyAccountParams{
		ID:        idToPgUUID(a.ID),
		TenantID:  idToPgUUID(a.TenantID),
		UpdatedAt: pgTimestamptzFromTime(a.UpdatedAt),
		UpdatedBy: idToPgUUID(a.UpdatedBy),

		Name:            a.Name,
		Status:          string(a.Status),
		Kind:            string(a.Kind),
		Balance:         a.Balance,
		Currency:        a.Currency,
		FiscalYearStart: int32(a.FiscalYearStart),

		OpenedAt: pgTimestamptzFromTime(a.OpenedAt),
		ClosedAt: pgTimestamptzFromPtr(a.ClosedAt),

		Notes:    pgText(a.Notes),
		Metadata: json.RawMessage(a.Metadata),
	}
}
