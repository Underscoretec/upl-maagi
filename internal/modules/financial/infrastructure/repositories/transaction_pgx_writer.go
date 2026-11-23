package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// errNoTxInContext is returned by the ctx-only write siblings when they are
// called outside a persistence.TxManager.WithinTenantTx / RunInTenantTx block.
// These methods enlist in the caller's unit-of-work and must never silently open
// a fresh, non-atomic transaction.
var errNoTxInContext = fmt.Errorf("transaction repository: no pgx tx in context (call within WithinTenantTx)")

// CreateTransactionCtx is the ctx-only sibling of CreateTransactionOnTx: it
// resolves the caller's open pgx transaction from ctx and persists on it, so the
// application service posts a transaction inside its unit-of-work without naming
// pgx.Tx. Errors if ctx carries no transaction.
func (r *TransactionRepository) CreateTransactionCtx(ctx context.Context, t *domain.Transaction) error {
	tx := database.PgxTxFromContext(ctx)
	if tx == nil {
		return errNoTxInContext
	}
	return r.CreateTransactionOnTx(ctx, tx, t)
}

// UpdateTransactionCtx is the ctx-only sibling of UpdateTransactionOnTx.
func (r *TransactionRepository) UpdateTransactionCtx(ctx context.Context, t *domain.Transaction) error {
	tx := database.PgxTxFromContext(ctx)
	if tx == nil {
		return errNoTxInContext
	}
	return r.UpdateTransactionOnTx(ctx, tx, t)
}

// FindByIdempotencyKeyCtx is the ctx-only sibling of FindByIdempotencyKeyOnTx.
func (r *TransactionRepository) FindByIdempotencyKeyCtx(ctx context.Context, tenantID sharedDomain.ID, key string) (*domain.Transaction, error) {
	tx := database.PgxTxFromContext(ctx)
	if tx == nil {
		return nil, errNoTxInContext
	}
	return r.FindByIdempotencyKeyOnTx(ctx, tx, tenantID, key)
}

// transaction_pgx_writer.go — Phase B (Bundle 5a-1), ADDITIVE foundation for
// the GORM-exit: pgx write primitives for TransactionRepository, alongside
// (not replacing) the GORM Create/Update/Delete methods in
// transaction_repository.go. Nothing in this file is wired to a live caller
// yet — see application/services/transaction_service.go's
// CreateTransactionOnTx (the pgx twin of CreateTransactionInTx) for the one
// consumer, itself also unwired.
//
// uqTransactionsSourceIdempotent is the IF-14 partial unique index on
// financial.transactions(tenant_id, source_type, source_id) — see migration
// 20260809031929. A violation means a charge/allocation for this exact source
// was already posted (race or event redelivery); callers must treat it as an
// idempotent no-op via domain.IsDuplicateSourcePosting, not a failure. Mirrors
// the GORM-path check in transaction_service.go's CreateTransactionInTx
// (~line 424) and CreateTransaction.
const uqTransactionsSourceIdempotent = "uq_transactions_tenant_source_idempotent"

// isPgUniqueViolation reports whether err is a PostgreSQL unique-violation
// (SQLSTATE 23505) on the named constraint/index, using pgconn's structured
// error (errors.As) rather than string-matching — more precise than
// database.IsUniqueViolation (which greps err.Error()) and the right tool now
// that these writers run entirely on pgx, where a *pgconn.PgError is always
// available undecorated from the generated :exec/:execrows methods.
func isPgUniqueViolation(err error, constraintName string) bool {
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	if pgErr.Code != "23505" {
		return false
	}
	if constraintName == "" {
		return true
	}
	return pgErr.ConstraintName == constraintName
}

// CreateTransactionOnTx inserts a transaction on a pgx transaction — the pgx
// write path for the GORM-exit. It writes EXACTLY the columns the GORM model
// (db.Create, invoked via TransactionRepository.Create /
// TransactionService.CreateTransactionInTx) writes, so a pgx-created row is
// byte-identical to a GORM-created one (proven by the column-by-column parity
// test in internal/shared/integration_tests/sqlc_pilot).
//
// A unique-violation on uq_transactions_tenant_source_idempotent — a
// charge/allocation for this exact source already posted, by a concurrent
// caller or a redelivered event — maps to domain.ErrDuplicateSourcePosting,
// parity with CreateTransactionInTx's GORM error handling.
func (r *TransactionRepository) CreateTransactionOnTx(ctx context.Context, tx pgx.Tx, t *domain.Transaction) error {
	params, err := transactionToCreateParams(t)
	if err != nil {
		return err
	}
	if err := financialsqlc.NewQuerier(tx).CreateTransaction(ctx, params); err != nil {
		if isPgUniqueViolation(err, uqTransactionsSourceIdempotent) {
			return domain.ErrDuplicateSourcePosting
		}
		return fmt.Errorf("create transaction (pgx): %w", err)
	}
	return nil
}

// UpdateTransactionOnTx persists changes to an existing transaction on a pgx
// transaction — mirrors TransactionRepository.Update's GORM Save() exactly
// (every mutable column rewritten; see transactionToUpdateParams). Stamps
// t.UpdatedAt = now() before mapping (mirroring GORM's autoUpdateTime tag on
// Entity.UpdatedAt, the only mechanism that stamped it on the GORM path).
func (r *TransactionRepository) UpdateTransactionOnTx(ctx context.Context, tx pgx.Tx, t *domain.Transaction) error {
	t.UpdatedAt = time.Now().UTC()
	params, err := transactionToUpdateParams(t)
	if err != nil {
		return err
	}
	rows, err := financialsqlc.NewQuerier(tx).UpdateTransaction(ctx, params)
	if err != nil {
		return fmt.Errorf("update transaction (pgx): %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError("transaction_not_found_or_stale", "transaction not found or has been modified by another operation")
	}
	return nil
}

// DeleteTransactionOnTx hard-deletes a transaction on a pgx transaction.
// Mirrors TransactionRepository.Delete (domain.Transaction has no deleted_at
// column, so the GORM path was already a hard delete) — including NOT
// surfacing a not-found error when zero rows match: GORM's
// `.Delete(&domain.Transaction{}, "id = ?", id).Error` never inspects
// RowsAffected, so a no-op delete on a missing/foreign-tenant id is silently
// "successful" on the GORM path too. No tenant_id predicate, matching the
// domain interface's Delete(ctx, id) signature (relies solely on RLS, same as
// GetByID).
func (r *TransactionRepository) DeleteTransactionOnTx(ctx context.Context, tx pgx.Tx, id sharedDomain.ID) error {
	if _, err := financialsqlc.NewQuerier(tx).DeleteTransaction(ctx, idToPgUUID(id)); err != nil {
		return fmt.Errorf("delete transaction (pgx): %w", err)
	}
	return nil
}

// FindByIdempotencyKeyOnTx is the tx-bound idempotency probe backing
// CreateTransactionOnTx's pre-write check — reuses the existing
// FindTransactionByIdempotencyKey query (RLS on the caller's tx scopes it to
// the tenant, same as findByIdempotencyKeySQLC), bound to tx instead of
// opening its own RunInTenantTx. tenantID is accepted for signature parity
// with the GORM-facing FindByIdempotencyKey (and so a future RLS-less caller
// could add an explicit predicate) but is not needed in the query itself —
// RLS on tx already scopes it, exactly as findByIdempotencyKeySQLC's ambient
// scoping does. Returns (nil, nil) when no matching record exists, matching
// the GORM path.
func (r *TransactionRepository) FindByIdempotencyKeyOnTx(ctx context.Context, tx pgx.Tx, tenantID sharedDomain.ID, key string) (*domain.Transaction, error) {
	row, err := financialsqlc.NewQuerier(tx).FindTransactionByIdempotencyKey(ctx, key)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find transaction by idempotency key (pgx): %w", err)
	}
	return transactionRowToDomain(row), nil
}

// transactionToCreateParams maps a domain.Transaction onto the generated
// INSERT params, mirroring GORM's column set exactly (see the query in
// queries/transaction.sql).
func transactionToCreateParams(t *domain.Transaction) (financialdb.CreateTransactionParams, error) {
	commissionRate, err := pgNumericFromFloat(t.CommissionRate)
	if err != nil {
		return financialdb.CreateTransactionParams{}, fmt.Errorf("transaction commission_rate: %w", err)
	}
	taxRate, err := pgNumericFromFloat(t.TaxRate)
	if err != nil {
		return financialdb.CreateTransactionParams{}, fmt.Errorf("transaction tax_rate: %w", err)
	}
	tags, err := marshalJSONSlice(t.Tags)
	if err != nil {
		return financialdb.CreateTransactionParams{}, fmt.Errorf("transaction tags: %w", err)
	}
	importJobID, err := stringPtrToPgUUID(t.ImportJobID)
	if err != nil {
		return financialdb.CreateTransactionParams{}, fmt.Errorf("transaction import_job_id: %w", err)
	}

	return financialdb.CreateTransactionParams{
		ID:        idToPgUUID(t.ID),
		TenantID:  idToPgUUID(t.TenantID),
		CreatedAt: pgTimestamptzFromTime(t.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(t.UpdatedAt),
		CreatedBy: idToPgUUID(t.CreatedBy),
		UpdatedBy: idToPgUUID(t.UpdatedBy),

		TransactionNumber: t.TransactionNumber,
		ExternalReference: pgText(t.ExternalReference),
		TransactionType:   t.TransactionType,
		Description:       t.Description,
		Category:          string(t.Category),

		SourceType:     pgText(t.SourceType),
		SourceID:       optionalPgUUID(t.SourceID),
		IdempotencyKey: optionalPgTextPtr(t.IdempotencyKey),

		Amount:   t.Amount,
		Currency: pgText(t.Currency),

		CommissionAmount: t.CommissionAmount,
		CommissionRate:   commissionRate,

		ClientID:   idToPgUUID(t.ClientID),
		ClientName: pgText(t.ClientName),
		AgentID:    idToPgUUID(t.AgentID),
		AgentName:  pgText(t.AgentName),

		PropertyID:    idToPgUUID(t.PropertyID),
		PropertyTitle: pgText(t.PropertyTitle),
		ContractID:    optionalPgUUID(t.ContractID),
		InvoiceID:     optionalPgUUID(t.InvoiceID),
		PaymentID:     optionalPgUUID(t.PaymentID),

		Status:        pgText(string(t.Status)),
		StatusHistory: json.RawMessage(t.StatusHistory),

		TransactionDate: pgDateFromTime(t.TransactionDate),
		EffectiveDate:   pgTimestamptzFromTime(t.EffectiveDate),
		CompletedAt:     pgTimestamptzFromPtr(t.CompletedAt),
		CancelledAt:     pgTimestamptzFromPtr(t.CancelledAt),

		TaxAmount: t.TaxAmount,
		TaxRate:   taxRate,
		NetAmount: t.NetAmount,

		CommissionStatus:    pgText(string(t.CommissionStatus)),
		CommissionDueDate:   pgTimestamptzFromPtr(t.CommissionDueDate),
		CommissionPaidDate:  pgTimestamptzFromPtr(t.CommissionPaidDate),
		CommissionPaymentID: optionalPgUUID(t.CommissionPaymentID),

		Notes:    pgText(t.Notes),
		Tags:     tags,
		Metadata: json.RawMessage(t.Metadata),

		Source:       pgText(t.Source),
		LedgerStatus: t.LedgerStatus,
		ImportJobID:  importJobID,
		ApprovedBy:   optionalPgUUID(t.ApprovedBy),
		ApprovedAt:   pgTimestamptzFromPtr(t.ApprovedAt),
	}, nil
}

// transactionToUpdateParams maps a domain.Transaction onto UpdateTransaction's
// params — the same column set as transactionToCreateParams, minus the
// immutable id/tenant_id/created_at/created_by (id/tenant_id are used for the
// WHERE).
func transactionToUpdateParams(t *domain.Transaction) (financialdb.UpdateTransactionParams, error) {
	commissionRate, err := pgNumericFromFloat(t.CommissionRate)
	if err != nil {
		return financialdb.UpdateTransactionParams{}, fmt.Errorf("transaction commission_rate: %w", err)
	}
	taxRate, err := pgNumericFromFloat(t.TaxRate)
	if err != nil {
		return financialdb.UpdateTransactionParams{}, fmt.Errorf("transaction tax_rate: %w", err)
	}
	tags, err := marshalJSONSlice(t.Tags)
	if err != nil {
		return financialdb.UpdateTransactionParams{}, fmt.Errorf("transaction tags: %w", err)
	}
	importJobID, err := stringPtrToPgUUID(t.ImportJobID)
	if err != nil {
		return financialdb.UpdateTransactionParams{}, fmt.Errorf("transaction import_job_id: %w", err)
	}

	return financialdb.UpdateTransactionParams{
		ID:        idToPgUUID(t.ID),
		TenantID:  idToPgUUID(t.TenantID),
		UpdatedAt: pgTimestamptzFromTime(t.UpdatedAt),
		UpdatedBy: idToPgUUID(t.UpdatedBy),

		TransactionNumber: t.TransactionNumber,
		ExternalReference: pgText(t.ExternalReference),
		TransactionType:   t.TransactionType,
		Description:       t.Description,
		Category:          string(t.Category),

		SourceType:     pgText(t.SourceType),
		SourceID:       optionalPgUUID(t.SourceID),
		IdempotencyKey: optionalPgTextPtr(t.IdempotencyKey),

		Amount:   t.Amount,
		Currency: pgText(t.Currency),

		CommissionAmount: t.CommissionAmount,
		CommissionRate:   commissionRate,

		ClientID:   idToPgUUID(t.ClientID),
		ClientName: pgText(t.ClientName),
		AgentID:    idToPgUUID(t.AgentID),
		AgentName:  pgText(t.AgentName),

		PropertyID:    idToPgUUID(t.PropertyID),
		PropertyTitle: pgText(t.PropertyTitle),
		ContractID:    optionalPgUUID(t.ContractID),
		InvoiceID:     optionalPgUUID(t.InvoiceID),
		PaymentID:     optionalPgUUID(t.PaymentID),

		Status:        pgText(string(t.Status)),
		StatusHistory: json.RawMessage(t.StatusHistory),

		TransactionDate: pgDateFromTime(t.TransactionDate),
		EffectiveDate:   pgTimestamptzFromTime(t.EffectiveDate),
		CompletedAt:     pgTimestamptzFromPtr(t.CompletedAt),
		CancelledAt:     pgTimestamptzFromPtr(t.CancelledAt),

		TaxAmount: t.TaxAmount,
		TaxRate:   taxRate,
		NetAmount: t.NetAmount,

		CommissionStatus:    pgText(string(t.CommissionStatus)),
		CommissionDueDate:   pgTimestamptzFromPtr(t.CommissionDueDate),
		CommissionPaidDate:  pgTimestamptzFromPtr(t.CommissionPaidDate),
		CommissionPaymentID: optionalPgUUID(t.CommissionPaymentID),

		Notes:    pgText(t.Notes),
		Tags:     tags,
		Metadata: json.RawMessage(t.Metadata),

		Source:       pgText(t.Source),
		LedgerStatus: t.LedgerStatus,
		ImportJobID:  importJobID,
		ApprovedBy:   optionalPgUUID(t.ApprovedBy),
		ApprovedAt:   pgTimestamptzFromPtr(t.ApprovedAt),
	}, nil
}

// stringPtrToPgUUID parses a nullable UUID-shaped *string (domain.Transaction.
// ImportJobID — a *string, not a *sharedDomain.ID, per the type the legacy
// import writer populates) into a pgtype.UUID. nil/empty ⇒ SQL NULL. A
// malformed value is surfaced as an error rather than silently dropped,
// matching how Postgres itself would reject the write GORM's driver produces
// for the same bad value.
func stringPtrToPgUUID(s *string) (pgtype.UUID, error) {
	if s == nil || *s == "" {
		return pgtype.UUID{}, nil
	}
	var u pgtype.UUID
	if err := u.Scan(*s); err != nil {
		return pgtype.UUID{}, fmt.Errorf("invalid uuid %q: %w", *s, err)
	}
	return u, nil
}
