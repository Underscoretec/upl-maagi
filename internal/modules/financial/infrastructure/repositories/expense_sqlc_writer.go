package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgtype"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// expense_sqlc_writer.go holds the sqlc/pgx WRITE implementations for
// ExpenseRepository (Phase B — Bundle 3, the largest leaf; GORM removed
// entirely). Following the disbursement pilot template: Create/Update/Delete
// each run through database.InTenantTx — which ENLISTS (via SAVEPOINT) in a
// caller's ambient tenant tx when one exists, and opens its own tx otherwise.
// This matters for the bulk import, which runs the whole job in one ambient tx:
// an expense that references a vendor created earlier in the SAME job (also via
// InTenantTx) must see that in-flight vendor for its FK, while a bad row still
// rolls back to its own savepoint without poisoning the job. (Was RunInTenantTx,
// which opened a SEPARATE tx that could not see the in-flight vendor →
// expenses_vendor_id_fkey 23503 on every vendor-bearing expense row.)
// Expense has no BeforeCreate/
// BeforeUpdate GORM hooks and (unlike disbursement) DOES emit domain events
// from its aggregate methods, so the events param on createSQLC/updateSQLC
// lets each write commit ATOMICALLY with its outbox row(s) via
// outbox.SaveEventOnTx, all on ONE pgx transaction — replacing
// ExpenseService's old `database.RunInTransaction(ctx, s.db, ...)` +
// `outboxStore.SaveEvent(txCtx, tx, event)` GORM flow for the ops that have no
// ledger dependency (Create, Submit, Reject; see expense_service.go).
//
// Approve/MarkPaid/Void are different: they also call LedgerService, which is
// NOT yet migrated off GORM (accrual/payment/void posting writes
// financial.ledger_entries + owner/vendor/agency account balances via GORM).
// For those three, expense_service.go keeps a `database.RunInTransaction`
// wrapping ONLY the ledger call, and calls this file's Update as the LAST
// statement inside that still-open GORM closure — mirroring
// disbursement_sqlc_writer.go's documented coexistence trade-off exactly: two
// separate transactions on two separate pools for that one call path, until
// the ledger/transaction writers migrate too. Ordering the pgx write last
// means a ledger failure never reaches this file (the closure returns before
// getting here), and a failure IN this file rolls back the GORM ledger work
// via the closure's returned error — so there is no reachable path that
// persists a status transition without its paired ledger entry. See
// project_account_repos_coupled_to_ledger_projector.md for why this is NOT
// the same shape as the deadlock precedent: financial.expenses shares no rows
// with financial.ledger_entries/owner_accounts/vendor_accounts/agency_accounts,
// so there is no cross-pool row-lock contention — only the same accepted
// "documented, no deadlock" atomicity-loss window already used for
// disbursement and the six Phase B leaf repos.

// createSQLC inserts a new Expense over the pilot pool, saving its domain
// events to the transactional outbox on the SAME pgx transaction.
func (r *ExpenseRepository) createSQLC(ctx context.Context, expense *domain.Expense, events []sharedDomain.DomainEvent) error {
	userRole := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pilotPool, expense.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			params, err := expenseToCreateParams(expense)
			if err != nil {
				return err
			}
			if err := financialsqlc.NewQuerier(tx).CreateExpense(ctx, params); err != nil {
				return err
			}
			for _, event := range events {
				if err := outbox.SaveEventOnTx(ctx, tx, event); err != nil {
					return fmt.Errorf("failed to save event to outbox: %w", err)
				}
			}
			return nil
		})
	if err != nil {
		return sharedDomain.NewDomainError(
			"expense_create_failed",
			fmt.Sprintf("failed to create expense: %s", err.Error()),
		)
	}
	return nil
}

// updateSQLC persists state changes to an existing Expense over the pilot
// pool, stamping updated_at = now() (GORM's autoUpdateTime hook was the only
// mechanism that ever stamped it — see the header comment in
// queries/expense.sql) and saving the passed domain events to the
// transactional outbox on the SAME pgx transaction as the row update. Events
// are only saved when the update actually matched a row — a stale/not-found
// update must not silently emit an event for a state change that never
// happened.
func (r *ExpenseRepository) updateSQLC(ctx context.Context, expense *domain.Expense, events []sharedDomain.DomainEvent) error {
	expense.UpdatedAt = time.Now().UTC()
	userRole := database.UserRoleFromContext(ctx)
	var rows int64
	err := database.InTenantTx(ctx, r.pilotPool, expense.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			params, err := expenseToUpdateParams(expense)
			if err != nil {
				return err
			}
			n, err := financialsqlc.NewQuerier(tx).UpdateExpense(ctx, params)
			if err != nil {
				return err
			}
			rows = n
			if rows == 0 {
				return nil
			}
			for _, event := range events {
				if err := outbox.SaveEventOnTx(ctx, tx, event); err != nil {
					return fmt.Errorf("failed to save event to outbox: %w", err)
				}
			}
			return nil
		})
	if err != nil {
		return fmt.Errorf("failed to update expense: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError("expense_not_found_or_stale", "expense not found or has been modified by another operation")
	}
	return nil
}

// deleteSQLC removes an Expense by id+tenantID over the pilot pool. No events
// — Delete never emitted one on the GORM path either.
func (r *ExpenseRepository) deleteSQLC(ctx context.Context, id, tenantID sharedDomain.ID) error {
	userRole := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).DeleteExpense(ctx, financialdb.DeleteExpenseParams{
				ID:       idToPgUUID(id),
				TenantID: idToPgUUID(tenantID),
			})
		})
	if err != nil {
		return fmt.Errorf("failed to delete expense: %w", err)
	}
	return nil
}

// expenseToCreateParams maps a domain.Expense onto CreateExpense's params,
// mirroring GORM's column set exactly (all 37 columns, version excluded — see
// the queries/expense.sql header comment).
func expenseToCreateParams(e *domain.Expense) (financialdb.CreateExpenseParams, error) {
	receipts, err := encodeExpenseReceipts(e.Receipts)
	if err != nil {
		return financialdb.CreateExpenseParams{}, fmt.Errorf("failed to encode receipts: %w", err)
	}
	return financialdb.CreateExpenseParams{
		ID:           idToPgUUID(e.ID),
		TenantID:     idToPgUUID(e.TenantID),
		Category:     string(e.Category),
		Subcategory:  pgText(e.Subcategory),
		Description:  e.Description,
		Reference:    pgText(e.Reference),
		Amount:       e.Amount,
		TaxAmount:    e.TaxAmount,
		TotalAmount:  e.TotalAmount,
		BearerType:   string(e.BearerType),
		BearerID:     optionalPgUUID(e.BearerID),
		PropertyID:   optionalPgUUID(e.PropertyID),
		UnitID:       optionalPgUUID(e.UnitID),
		LeaseID:      optionalPgUUID(e.LeaseID),
		SourceType:   string(e.SourceType),
		SourceID:     optionalPgUUID(e.SourceID),
		VendorID:     optionalPgUUID(e.VendorID),
		VendorName:   pgText(e.VendorName),
		Status:       string(e.Status),
		IncurredDate: pgDateFromTime(e.IncurredDate),
		DueDate:      pgDateFromPtr(e.DueDate),
		PaidDate:     pgDateFromPtr(e.PaidDate),

		ApprovedBy:    optionalPgUUID(e.ApprovedBy),
		ApprovedAt:    pgTimestamptzFromPtr(e.ApprovedAt),
		RejectedBy:    optionalPgUUID(e.RejectedBy),
		RejectedAt:    pgTimestamptzFromPtr(e.RejectedAt),
		RejectionNote: pgText(e.RejectionNote),

		AccrualTransactionID: optionalPgUUID(e.AccrualTransactionID),
		PaymentTransactionID: optionalPgUUID(e.PaymentTransactionID),
		VoidTransactionID:    optionalPgUUID(e.VoidTransactionID),

		Receipts:            receipts,
		RecurringScheduleID: optionalPgUUID(e.RecurringScheduleID),
		Metadata:            e.Metadata,

		CreatedAt: pgTimestamptzFromTime(e.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(e.UpdatedAt),
		CreatedBy: idToPgUUID(e.CreatedBy),
		UpdatedBy: idToPgUUID(e.UpdatedBy),

		Purpose:          string(expensePurposeOrDefault(e)),
		FundedBy:         pgTextOrNull(string(e.FundedBy)),
		Channel:          pgTextOrNull(e.Channel),
		ChannelDetail:    pgTextOrNull(e.ChannelDetail),
		PaymentReference: pgTextOrNull(e.PaymentReference),
		RecipientType:    pgTextOrNull(string(e.RecipientType)),
		RecipientName:    pgTextOrNull(e.RecipientName),
	}, nil
}

// expenseToUpdateParams maps a domain.Expense onto UpdateExpense's params —
// same field set as Create minus the immutable id/tenant_id (used for the
// WHERE)/created_at/created_by.
func expenseToUpdateParams(e *domain.Expense) (financialdb.UpdateExpenseParams, error) {
	receipts, err := encodeExpenseReceipts(e.Receipts)
	if err != nil {
		return financialdb.UpdateExpenseParams{}, fmt.Errorf("failed to encode receipts: %w", err)
	}
	return financialdb.UpdateExpenseParams{
		ID:           idToPgUUID(e.ID),
		TenantID:     idToPgUUID(e.TenantID),
		Category:     string(e.Category),
		Subcategory:  pgText(e.Subcategory),
		Description:  e.Description,
		Reference:    pgText(e.Reference),
		Amount:       e.Amount,
		TaxAmount:    e.TaxAmount,
		TotalAmount:  e.TotalAmount,
		BearerType:   string(e.BearerType),
		BearerID:     optionalPgUUID(e.BearerID),
		PropertyID:   optionalPgUUID(e.PropertyID),
		UnitID:       optionalPgUUID(e.UnitID),
		LeaseID:      optionalPgUUID(e.LeaseID),
		SourceType:   string(e.SourceType),
		SourceID:     optionalPgUUID(e.SourceID),
		VendorID:     optionalPgUUID(e.VendorID),
		VendorName:   pgText(e.VendorName),
		Status:       string(e.Status),
		IncurredDate: pgDateFromTime(e.IncurredDate),
		DueDate:      pgDateFromPtr(e.DueDate),
		PaidDate:     pgDateFromPtr(e.PaidDate),

		ApprovedBy:    optionalPgUUID(e.ApprovedBy),
		ApprovedAt:    pgTimestamptzFromPtr(e.ApprovedAt),
		RejectedBy:    optionalPgUUID(e.RejectedBy),
		RejectedAt:    pgTimestamptzFromPtr(e.RejectedAt),
		RejectionNote: pgText(e.RejectionNote),

		AccrualTransactionID: optionalPgUUID(e.AccrualTransactionID),
		PaymentTransactionID: optionalPgUUID(e.PaymentTransactionID),
		VoidTransactionID:    optionalPgUUID(e.VoidTransactionID),

		Receipts:            receipts,
		RecurringScheduleID: optionalPgUUID(e.RecurringScheduleID),
		Metadata:            e.Metadata,

		UpdatedAt: pgTimestamptzFromTime(e.UpdatedAt),
		UpdatedBy: idToPgUUID(e.UpdatedBy),

		Purpose:          string(expensePurposeOrDefault(e)),
		FundedBy:         pgTextOrNull(string(e.FundedBy)),
		Channel:          pgTextOrNull(e.Channel),
		ChannelDetail:    pgTextOrNull(e.ChannelDetail),
		PaymentReference: pgTextOrNull(e.PaymentReference),
		RecipientType:    pgTextOrNull(string(e.RecipientType)),
		RecipientName:    pgTextOrNull(e.RecipientName),
	}, nil
}

// encodeExpenseReceipts marshals the domain Receipts slice ([]sharedDomain.ID)
// to the jsonb array GORM's serializer:json produced, the write-direction twin
// of decodeExpenseReceipts in expense_sqlc_reader.go. NewExpense always
// initialises Receipts to a non-nil empty slice, and the column is NOT NULL
// DEFAULT '[]'::jsonb, so this never needs to emit SQL NULL.
// pgTextOrNull writes "" as SQL NULL, so the optional statement-line columns
// stay NULL (and pass their CHECK constraints) when unset.
func pgTextOrNull(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

// expensePurposeOrDefault keeps the NOT NULL purpose column valid for an
// expense built without NewExpense (older call sites and tests).
func expensePurposeOrDefault(e *domain.Expense) domain.LinePurpose {
	if e.Purpose != "" {
		return e.Purpose
	}
	return domain.DefaultPurposeForBearer(e.BearerType)
}

func encodeExpenseReceipts(ids []sharedDomain.ID) (json.RawMessage, error) {
	if ids == nil {
		ids = []sharedDomain.ID{}
	}
	b, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(b), nil
}
