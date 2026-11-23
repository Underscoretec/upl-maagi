package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	ownerDomain "maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// owner_statement_pgx_writer.go — sqlc write primitives for owner statements
// (owner GORM-exit). They persist EXACTLY the 43-column set the former GORM path
// wrote (via OwnerStatementDTO). The ~20 statement lifecycle columns
// (opened_for_review_*, finalized_*, sent_*, discarded_*, reopened_*,
// snapshot_line_items, line_item_annotations, deferred_line_item_ids,
// payment_batch_id, revision_number, supersedes_*/superseded_*/supersede_reason)
// are intentionally NOT written here — they are owned by the dedicated statement
// lifecycle writers and fall back to their DB defaults on INSERT (mirroring the
// prior behaviour). The `*Ctx` siblings enlist in a caller's ambient pgx tx when
// present, else open their own tenant-scoped tx.
//
// Money (domain.Money) columns round-trip via sqlc column overrides; the jsonb
// status_history/metadata are json.RawMessage (the domain carries domain.JSONRaw,
// which is []byte — converted at the boundary).

// jsonOrEmpty guarantees a non-empty JSON document for a jsonb column written
// explicitly (an empty []byte would be invalid JSON), matching the prior '[]'/'{}'
// DB defaults.
func jsonOrEmpty(b []byte, empty string) json.RawMessage {
	if len(b) == 0 {
		return json.RawMessage(empty)
	}
	return json.RawMessage(b)
}

// statementCreateParams maps a domain statement to the sqlc CREATE param set.
func statementCreateParams(s *ownerDomain.OwnerStatement) ownerdb.CreateStatementParams {
	return ownerdb.CreateStatementParams{
		ID:                 pgconv.IDToPgUUID(s.ID),
		StatementNumber:    s.StatementNumber,
		StatementType:      string(s.StatementType),
		OwnerID:            pgconv.IDToPgUUID(s.OwnerID),
		OwnerName:          s.OwnerName,
		OwnerEmail:         pgconv.PgText(s.OwnerEmail),
		PeriodStartDate:    pgconv.PgTimestamptz(s.Period.StartDate),
		PeriodEndDate:      pgconv.PgTimestamptz(s.Period.EndDate),
		PeriodMonth:        int32(s.Period.Month),
		PeriodYear:         int32(s.Period.Year),
		PeriodQuarter:      pgconv.PgInt4(s.Period.Quarter),
		Status:             string(s.Status),
		StatusHistory:      jsonOrEmpty(s.StatusHistory, "[]"),
		IssuedDate:         pgconv.PgTimestamptz(s.IssuedDate),
		DueDate:            pgconv.PgTimestamptz(s.DueDate),
		SentDate:           pgconv.PgTimestamptzPtr(s.SentDate),
		PaidDate:           pgconv.PgTimestamptzPtr(s.PaidDate),
		PaymentID:          pgconv.IDPtrToPgUUID(s.PaymentID),
		PaymentMethod:      pgconv.PgText(s.PaymentMethod),
		PaymentReference:   pgconv.PgText(s.PaymentReference),
		DocumentPath:       pgconv.PgText(s.DocumentPath),
		DocumentHash:       pgconv.PgText(s.DocumentHash),
		TaxManagement:      string(s.TaxManagement),
		TaxRate:            pgconv.PgNumeric(s.TaxRate),
		NotificationsSent:  pgconv.PgInt4(s.NotificationsSent),
		LastNotificationAt: pgconv.PgTimestamptzPtr(s.LastNotificationAt),
		Notes:              pgconv.PgText(s.Notes),
		Metadata:           jsonOrEmpty(s.Metadata, "{}"),
		TenantID:           pgconv.IDToPgUUID(s.TenantID),
		CreatedAt:          pgconv.PgTimestamptz(s.CreatedAt),
		UpdatedAt:          pgconv.PgTimestamptz(s.UpdatedAt),
		CreatedBy:          pgconv.IDToPgUUID(s.CreatedBy),
		UpdatedBy:          pgconv.IDOrNull(s.UpdatedBy),
		Version:            pgconv.PgInt4(s.Version),
		GrossRentalIncome:  s.GrossRentalIncome,
		TotalExpenses:      s.TotalExpenses,
		AgencyCommission:   s.AgencyCommission,
		NetAmount:          s.NetAmount,
		TaxWithheld:        s.TaxWithheld,
		AmountDue:          s.AmountDue,
		TaxAmount:          s.TaxAmount,
		DeletedAt:          pgconv.PgTimestamptzPtr(nil),
	}
}

// statementUpdateParams maps a domain statement to the sqlc UPDATE param set
// (created_at/created_by/deleted_at are immutable and not written).
func statementUpdateParams(s *ownerDomain.OwnerStatement) ownerdb.UpdateStatementParams {
	return ownerdb.UpdateStatementParams{
		StatementNumber:    s.StatementNumber,
		StatementType:      string(s.StatementType),
		OwnerID:            pgconv.IDToPgUUID(s.OwnerID),
		OwnerName:          s.OwnerName,
		OwnerEmail:         pgconv.PgText(s.OwnerEmail),
		PeriodStartDate:    pgconv.PgTimestamptz(s.Period.StartDate),
		PeriodEndDate:      pgconv.PgTimestamptz(s.Period.EndDate),
		PeriodMonth:        int32(s.Period.Month),
		PeriodYear:         int32(s.Period.Year),
		PeriodQuarter:      pgconv.PgInt4(s.Period.Quarter),
		Status:             string(s.Status),
		StatusHistory:      jsonOrEmpty(s.StatusHistory, "[]"),
		IssuedDate:         pgconv.PgTimestamptz(s.IssuedDate),
		DueDate:            pgconv.PgTimestamptz(s.DueDate),
		SentDate:           pgconv.PgTimestamptzPtr(s.SentDate),
		PaidDate:           pgconv.PgTimestamptzPtr(s.PaidDate),
		PaymentID:          pgconv.IDPtrToPgUUID(s.PaymentID),
		PaymentMethod:      pgconv.PgText(s.PaymentMethod),
		PaymentReference:   pgconv.PgText(s.PaymentReference),
		DocumentPath:       pgconv.PgText(s.DocumentPath),
		DocumentHash:       pgconv.PgText(s.DocumentHash),
		TaxManagement:      string(s.TaxManagement),
		TaxRate:            pgconv.PgNumeric(s.TaxRate),
		NotificationsSent:  pgconv.PgInt4(s.NotificationsSent),
		LastNotificationAt: pgconv.PgTimestamptzPtr(s.LastNotificationAt),
		Notes:              pgconv.PgText(s.Notes),
		Metadata:           jsonOrEmpty(s.Metadata, "{}"),
		UpdatedAt:          pgconv.PgTimestamptz(s.UpdatedAt),
		UpdatedBy:          pgconv.IDOrNull(s.UpdatedBy),
		Version:            pgconv.PgInt4(s.Version),
		GrossRentalIncome:  s.GrossRentalIncome,
		TotalExpenses:      s.TotalExpenses,
		AgencyCommission:   s.AgencyCommission,
		NetAmount:          s.NetAmount,
		TaxWithheld:        s.TaxWithheld,
		AmountDue:          s.AmountDue,
		TaxAmount:          s.TaxAmount,
		ID:                 pgconv.IDToPgUUID(s.ID),
		TenantID:           pgconv.IDToPgUUID(s.TenantID),
	}
}

// CreateStatementOnTx inserts a statement on a pgx transaction (sqlc).
func (r *OwnerFinancialRepository) CreateStatementOnTx(ctx context.Context, tx pgx.Tx, statement *ownerDomain.OwnerStatement) error {
	if err := statement.Validate(); err != nil {
		return fmt.Errorf("invalid statement: %w", err)
	}
	now := time.Now().UTC()
	if statement.CreatedAt.IsZero() {
		statement.CreatedAt = now
	}
	if statement.UpdatedAt.IsZero() {
		statement.UpdatedAt = now
	}
	if err := ownerdb.New(tx).CreateStatement(ctx, statementCreateParams(statement)); err != nil {
		return fmt.Errorf("create statement (sqlc): %w", err)
	}
	return nil
}

// UpdateStatementOnTx updates a statement's business columns by id on a pgx
// transaction (sqlc). created_at/created_by are immutable; deleted_at is left to
// the dedicated delete path.
func (r *OwnerFinancialRepository) UpdateStatementOnTx(ctx context.Context, tx pgx.Tx, statement *ownerDomain.OwnerStatement) error {
	if err := statement.Validate(); err != nil {
		return fmt.Errorf("invalid statement: %w", err)
	}
	statement.UpdatedAt = time.Now().UTC()
	n, err := ownerdb.New(tx).UpdateStatement(ctx, statementUpdateParams(statement))
	if err != nil {
		return fmt.Errorf("update statement (sqlc): %w", err)
	}
	if n == 0 {
		return fmt.Errorf("statement %s not found for update", statement.ID)
	}
	return nil
}

// CreateStatementCtx is the ctx-only sibling of CreateStatementOnTx.
func (r *OwnerFinancialRepository) CreateStatementCtx(ctx context.Context, statement *ownerDomain.OwnerStatement) error {
	return database.InTenantTx(ctx, r.pilotPool, statement.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateStatementOnTx(ctx, tx, statement)
		})
}

// UpdateStatementCtx is the ctx-only sibling of UpdateStatementOnTx.
func (r *OwnerFinancialRepository) UpdateStatementCtx(ctx context.Context, statement *ownerDomain.OwnerStatement) error {
	return database.InTenantTx(ctx, r.pilotPool, statement.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateStatementOnTx(ctx, tx, statement)
		})
}

// UpdateStatementDocumentPathOnTx sets document_path (+ updated_at) by id (sqlc).
func (r *OwnerFinancialRepository) UpdateStatementDocumentPathOnTx(ctx context.Context, tx pgx.Tx, statementID sharedDomain.ID, documentPath string) error {
	n, err := ownerdb.New(tx).UpdateStatementDocumentPath(ctx, ownerdb.UpdateStatementDocumentPathParams{
		ID: pgconv.IDToPgUUID(statementID), DocumentPath: pgconv.PgText(documentPath),
	})
	if err != nil {
		return fmt.Errorf("update statement document path (sqlc): %w", err)
	}
	if n == 0 {
		return fmt.Errorf("statement not found: %s", statementID)
	}
	return nil
}

// UpdateStatementDocumentPathCtx is the ctx-only sibling (opens/enlists a tenant tx).
func (r *OwnerFinancialRepository) UpdateStatementDocumentPathCtx(ctx context.Context, tenantID, statementID sharedDomain.ID, documentPath string) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateStatementDocumentPathOnTx(ctx, tx, statementID, documentPath)
		})
}
