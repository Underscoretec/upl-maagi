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

// renter_account_pgx_writer.go — Bundle 5a-2 (ADDITIVE — no caller flipped
// yet): the pgx `*OnTx` write primitives for RenterAccountRepository, added
// ALONGSIDE the existing GORM Create/Update in renter_account_repository.go
// (untouched). Nothing in this bundle switches a caller to use these methods.
//
// CreateOnTx/UpdateOnTx mirror RenterAccountRepository.Create (plain
// db.Create(account)) and .Update (db.Save(account), with UpdatedAt stamped at
// call time — none of RenterAccount's domain methods (UpdateBalance,
// UpdateStatus, InitiateSettlement, CompleteSettlement, Close, WriteOff,
// EscalateToCollections, CheckArrearsStatus) set UpdatedAt themselves; GORM's
// autoUpdateTime tag was the sole stamping mechanism on the GORM path).
//
// IMPORTANT: UpdateOnTx does NOT call a.CheckArrearsStatus(). The caller must
// invoke it before UpdateOnTx when appropriate — exactly as
// ledger_projector.go's persistAccountBalances does today
// (a.UpdateBalance(...); a.CheckArrearsStatus(); repo.Update(...)) — so the
// status-transition domain event fires from the caller's context, not buried
// inside the repository.
//
// GetByIDForUpdateOnTx is the deadlock-guard read the LedgerProjector needs:
// SELECT ... FOR UPDATE scoped by id AND tenant_id, released automatically on
// the caller's tx commit/rollback.

// CreateOnTx inserts a new renter account on a pgx transaction. Mirrors
// RenterAccountRepository.Create's plain db.Create(account) — no GORM hooks
// besides autoCreateTime/autoUpdateTime, both already satisfied by the values
// NewRenterAccount's NewAggregateRoot sets at construction time.
func (r *RenterAccountRepository) CreateOnTx(ctx context.Context, tx pgx.Tx, a *domain.RenterAccount) error {
	params, err := renterAccountToCreateParams(a)
	if err != nil {
		return err
	}
	if err := financialsqlc.NewQuerier(tx).CreateRenterAccount(ctx, params); err != nil {
		return fmt.Errorf("failed to create renter account (pgx): %w", err)
	}
	return nil
}

// GetByIDForUpdateOnTx fetches a renter account with a SELECT ... FOR UPDATE
// row lock, scoped by id AND tenant_id (RLS also scopes tenant, but the
// explicit predicate matches the GORM path's Where clause exactly). The lock
// is released automatically when the caller's tx commits or rolls back.
func (r *RenterAccountRepository) GetByIDForUpdateOnTx(ctx context.Context, tx pgx.Tx, id, tenantID sharedDomain.ID) (*domain.RenterAccount, error) {
	row, err := financialsqlc.NewQuerier(tx).GetRenterAccountByIDForUpdate(ctx, financialdb.GetRenterAccountByIDForUpdateParams{
		ID:       idToPgUUID(id),
		TenantID: idToPgUUID(tenantID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("RenterAccount", id.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get renter account for update (pgx): %w", err)
	}
	return renterAccountRowToDomain(row), nil
}

// UpdateOnTx persists changes to an existing renter account on a pgx
// transaction. Stamps a.UpdatedAt = now() before mapping (mirroring GORM's
// autoUpdateTime tag) and mutates the caller's aggregate to match what was
// persisted, exactly as GORM's in-place struct mutation would. Does NOT call
// a.CheckArrearsStatus() — see the file-level note above.
func (r *RenterAccountRepository) UpdateOnTx(ctx context.Context, tx pgx.Tx, a *domain.RenterAccount) error {
	a.UpdatedAt = time.Now().UTC()
	params, err := renterAccountToUpdateParams(a)
	if err != nil {
		return err
	}
	rows, err := financialsqlc.NewQuerier(tx).UpdateRenterAccount(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to update renter account (pgx): %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError("renter_account_not_found_or_stale", "renter account not found or has been modified by another operation")
	}
	return nil
}

// ─── ctx-only (driver-free) siblings ──────────────────────────────────────────
//
// These wrap the *OnTx primitives above in database.InTenantTx so the renter
// account writes compose into a caller's unit-of-work (when the ctx already
// carries a pgx tx — the RenterAccountService WithinTenantTx case) AND stand
// alone (opening their own tenant-scoped tx otherwise). No pgx.Tx appears in
// their signatures, so the calling application service stays driver-free — the
// pattern the disbursement/agency writers established.
//
// Naming: *RenterAccountRepository still carries the GORM domain-interface twins
// Create/Update (renter_account_repository.go) because the GORM-transaction
// callers enlist them in their own units-of-work; those two names therefore
// cannot be reused for the pgx ctx siblings (a same-name pgx method would either
// collide or, if the interface bound to the GORM twin, silently break the pgx
// service's atomicity). Hence the Ctx suffix on Create/Update.
// GetByIDForUpdate has no GORM twin, so it keeps the bare name (matching the
// agency/disbursement writers).

// CreateCtx is the ctx-only sibling of CreateOnTx.
func (r *RenterAccountRepository) CreateCtx(ctx context.Context, a *domain.RenterAccount) error {
	return database.InTenantTx(ctx, r.pilotPool, a.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateOnTx(ctx, tx, a)
		})
}

// GetByIDForUpdate is the ctx-only sibling of GetByIDForUpdateOnTx (row-locked read).
func (r *RenterAccountRepository) GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.RenterAccount, error) {
	var result *domain.RenterAccount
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

// UpdateCtx is the ctx-only sibling of UpdateOnTx. Like UpdateOnTx it does NOT
// call a.CheckArrearsStatus() — the caller invokes it before UpdateCtx when
// appropriate (see the file-level note above).
func (r *RenterAccountRepository) UpdateCtx(ctx context.Context, a *domain.RenterAccount) error {
	return database.InTenantTx(ctx, r.pilotPool, a.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateOnTx(ctx, tx, a)
		})
}

// renterAccountToCreateParams maps a domain.RenterAccount onto
// CreateRenterAccount's params, mirroring GORM's column set exactly (all
// columns are always sent). `version` is intentionally omitted — it is
// gorm:"-" on AggregateRoot, so GORM never wrote it either.
func renterAccountToCreateParams(a *domain.RenterAccount) (financialdb.CreateRenterAccountParams, error) {
	return financialdb.CreateRenterAccountParams{
		ID:        idToPgUUID(a.ID),
		TenantID:  idToPgUUID(a.TenantID),
		CreatedAt: pgTimestamptzFromTime(a.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(a.UpdatedAt),
		CreatedBy: idToPgUUID(a.CreatedBy),
		UpdatedBy: idToPgUUID(a.UpdatedBy),

		RenterID:    idToPgUUID(a.RenterID),
		RenterName:  pgText(a.RenterName),
		RenterEmail: pgText(a.RenterEmail),
		RenterPhone: pgText(a.RenterPhone),

		LeaseID:      idToPgUUID(a.LeaseID),
		PropertyID:   idToPgUUID(a.PropertyID),
		UnitID:       optionalPgUUID(a.UnitID),
		OwnerID:      idToPgUUID(a.OwnerID),
		EngagementID: optionalPgUUID(a.EngagementID),

		Status:              string(a.Status),
		BillingMode:         string(a.BillingMode),
		Balance:             a.Balance,
		Currency:            a.Currency,
		SecurityDepositHeld: a.SecurityDepositHeld,

		SettlementDueDate:   pgTimestamptzFromPtr(a.SettlementDueDate),
		SettlementInvoiceID: optionalPgUUID(a.SettlementInvoiceID),

		OpenedAt: pgTimestamptzFromTime(a.OpenedAt),
		ClosedAt: pgTimestamptzFromPtr(a.ClosedAt),

		Notes:    pgText(a.Notes),
		Metadata: json.RawMessage(a.Metadata),
	}, nil
}

// renterAccountToUpdateParams maps a domain.RenterAccount onto
// UpdateRenterAccount's params — the same column set as
// renterAccountToCreateParams, minus the immutable
// id/tenant_id/created_at/created_by (id/tenant_id are used for the WHERE).
func renterAccountToUpdateParams(a *domain.RenterAccount) (financialdb.UpdateRenterAccountParams, error) {
	return financialdb.UpdateRenterAccountParams{
		ID:        idToPgUUID(a.ID),
		TenantID:  idToPgUUID(a.TenantID),
		UpdatedAt: pgTimestamptzFromTime(a.UpdatedAt),
		UpdatedBy: idToPgUUID(a.UpdatedBy),

		RenterID:    idToPgUUID(a.RenterID),
		RenterName:  pgText(a.RenterName),
		RenterEmail: pgText(a.RenterEmail),
		RenterPhone: pgText(a.RenterPhone),

		LeaseID:      idToPgUUID(a.LeaseID),
		PropertyID:   idToPgUUID(a.PropertyID),
		UnitID:       optionalPgUUID(a.UnitID),
		OwnerID:      idToPgUUID(a.OwnerID),
		EngagementID: optionalPgUUID(a.EngagementID),

		Status:              string(a.Status),
		BillingMode:         string(a.BillingMode),
		Balance:             a.Balance,
		Currency:            a.Currency,
		SecurityDepositHeld: a.SecurityDepositHeld,

		SettlementDueDate:   pgTimestamptzFromPtr(a.SettlementDueDate),
		SettlementInvoiceID: optionalPgUUID(a.SettlementInvoiceID),

		OpenedAt: pgTimestamptzFromTime(a.OpenedAt),
		ClosedAt: pgTimestamptzFromPtr(a.ClosedAt),

		Notes:    pgText(a.Notes),
		Metadata: json.RawMessage(a.Metadata),
	}, nil
}
