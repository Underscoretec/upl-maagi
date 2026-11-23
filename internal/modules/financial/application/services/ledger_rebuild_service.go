package services

// LedgerRebuildService wipes the ledger projection for a tenant and replays
// it from financial.transactions in occurred_at (transaction_date) order.
// Invaluable for recovering from a projection bug or data fix that left the
// ledger out of sync with the source-of-truth transactions table.
//
// IDEMPOTENT: the projector's unique partial index on (transaction_id, leg_index)
// guards against duplicate rows even if the rebuild is interrupted and resumed.

import (
	"context"
	"fmt"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// ledgerRebuildPgx is the narrow ctx-only port RebuildForTenant uses for the
// ledger side of the rebuild — count/delete projector-owned legs and the
// per-transaction before/after tally. Each method enlists in the transaction
// carried by ctx (the ambient WithinTenantTx unit-of-work). Implemented by the
// concrete *repositories.LedgerRepository.
type ledgerRebuildPgx interface {
	CountProjectionLegsByTenant(ctx context.Context, tenantID sharedDomain.ID) (int64, error)
	DeleteProjectionLegsByTenant(ctx context.Context, tenantID sharedDomain.ID) (int64, error)
	CountLegsByTransaction(ctx context.Context, transactionID, tenantID sharedDomain.ID) (int64, error)
}

// transactionRebuildPgx is the narrow ctx-only port RebuildForTenant paginates
// over — all of a tenant's transactions in transaction_date ASC order, enlisting
// in the ctx transaction. Implemented by the concrete
// *repositories.TransactionRepository.
type transactionRebuildPgx interface {
	ListByTenantChronological(ctx context.Context, tenantID sharedDomain.ID, limit, offset int32) ([]*financialDomain.Transaction, error)
}

// rebuildLedgerProjector is the ctx-only inline-projection port: it projects a
// transaction's legs on the pgx transaction carried by ctx (the ambient rebuild
// unit-of-work). Implemented by the concrete *events.LedgerProjector via
// ProjectInlineCtx. Kept local (not the shared LedgerInlineProjector, which names
// pgx.Tx) so this service holds no driver type.
type rebuildLedgerProjector interface {
	ProjectInlineCtx(ctx context.Context, transaction *financialDomain.Transaction) error
}

// LedgerRebuildService replays transactions → ledger entries for a tenant.
type LedgerRebuildService struct {
	transactionRepo financialDomain.TransactionRepository
	projector       rebuildLedgerProjector
	logger          sharedDomain.Logger

	// tx + ledgerPgx + txnPgx back the rebuild unit-of-work: WithinTenantTx opens
	// a single tenant-scoped transaction and stashes it in ctx; the ctx-only
	// ledger/transaction ports (CountProjectionLegsByTenant → DeleteProjectionLegsByTenant
	// → ListByTenantChronological → per-txn CountLegsByTransaction) and the
	// projector's ProjectInlineCtx all enlist in that same tx. Wired via
	// WithTxManager / WithLedgerPgx / WithTransactionPgx; all three must be non-nil
	// for RebuildForTenant to run.
	tx        persistence.TxManager
	ledgerPgx ledgerRebuildPgx
	txnPgx    transactionRebuildPgx
}

// NewLedgerRebuildService wires all dependencies.
// projector is typed as the ctx-only rebuildLedgerProjector interface so that
// unit tests can inject a lightweight mock without depending on the
// infrastructure layer (and so this service holds no driver type).
func NewLedgerRebuildService(
	transactionRepo financialDomain.TransactionRepository,
	projector rebuildLedgerProjector,
	logger sharedDomain.Logger,
) *LedgerRebuildService {
	return &LedgerRebuildService{
		transactionRepo: transactionRepo,
		projector:       projector,
		logger:          logger,
	}
}

// WithTxManager wires the unit-of-work boundary RebuildForTenant runs on.
// Returns the receiver for chaining.
func (s *LedgerRebuildService) WithTxManager(tx persistence.TxManager) *LedgerRebuildService {
	s.tx = tx
	return s
}

// WithLedgerPgx wires the ctx-only ledger port. Returns the receiver.
func (s *LedgerRebuildService) WithLedgerPgx(l ledgerRebuildPgx) *LedgerRebuildService {
	s.ledgerPgx = l
	return s
}

// WithTransactionPgx wires the ctx-only transaction port. Returns the receiver.
func (s *LedgerRebuildService) WithTransactionPgx(t transactionRebuildPgx) *LedgerRebuildService {
	s.txnPgx = t
	return s
}

// RebuildResult summarises the outcome of a single rebuild run.
type RebuildResult struct {
	TenantID             sharedDomain.ID `json:"tenant_id"`
	LedgerRowsDeleted    int64           `json:"ledger_rows_deleted"`
	TransactionsReplayed int64           `json:"transactions_replayed"`
	LedgerRowsCreated    int64           `json:"ledger_rows_created"`
	Errors               []RebuildError  `json:"errors,omitempty"`
	StartedAt            time.Time       `json:"started_at"`
	CompletedAt          time.Time       `json:"completed_at"`
}

// RebuildError captures a per-transaction failure during a rebuild run.
type RebuildError struct {
	TransactionID string `json:"transaction_id"`
	Reason        string `json:"reason"`
}

// RebuildForTenant truncates projector-owned ledger entries for tenantID, then
// iterates all transactions ordered by transaction_date ASC and re-runs the
// projector inline for each.
//
// Only rows with a non-NULL transaction_id are deleted — legacy rows that were
// written before the projector existed (transaction_id IS NULL) are preserved.
//
// The whole operation runs in a single tenant-scoped transaction
// (TxManager.WithinTenantTx) so partial rebuilds are automatically rolled back.
// Per-transaction projector errors are collected and returned in
// RebuildResult.Errors; the outer transaction is still committed (partial rebuild
// beats a total abort for large tenants).
//
// The delete-then-project ordering is load-bearing: the projector's #800
// transaction-level guard short-circuits balance re-application when legs already
// exist, but because the rebuild DELETEs every projector-owned leg first, no legs
// exist when ProjectInlineCtx runs, so it re-derives + re-applies exactly as the
// old GORM ProjectInline did.
func (s *LedgerRebuildService) RebuildForTenant(ctx context.Context, tenantID sharedDomain.ID) (*RebuildResult, error) {
	startedAt := time.Now().UTC()
	result := &RebuildResult{
		TenantID:  tenantID,
		StartedAt: startedAt,
	}

	s.logger.Info("LedgerRebuildService: starting rebuild",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
	)

	// Use a paginated loop to avoid loading all transactions at once for large tenants.
	// Each batch of transactions is processed inside the outer transaction.
	txErr := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		// 1. Count ledger entries with transaction_id IS NOT NULL so we can report
		// how many projection-owned rows were deleted.
		deleteCount, err := s.ledgerPgx.CountProjectionLegsByTenant(txCtx, tenantID)
		if err != nil {
			return fmt.Errorf("ledger_rebuild: failed to count deleteable ledger entries: %w", err)
		}

		// 2. DELETE FROM financial.ledger_entries WHERE tenant_id = ? AND transaction_id IS NOT NULL
		if _, err := s.ledgerPgx.DeleteProjectionLegsByTenant(txCtx, tenantID); err != nil {
			return fmt.Errorf("ledger_rebuild: failed to delete ledger entries: %w", err)
		}
		result.LedgerRowsDeleted = deleteCount

		s.logger.Info("LedgerRebuildService: deleted projection-owned ledger entries",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "deleted_count", Value: deleteCount},
		)

		// 3. Iterate all transactions for tenantID ordered by transaction_date ASC.
		// Paginate in batches of 200 to bound memory usage.
		const batchSize = 200
		offset := 0
		for {
			batch, err := s.txnPgx.ListByTenantChronological(txCtx, tenantID, batchSize, int32(offset))
			if err != nil {
				return fmt.Errorf("ledger_rebuild: failed to fetch transactions (offset %d): %w", offset, err)
			}
			if len(batch) == 0 {
				break
			}

			for _, txn := range batch {
				result.TransactionsReplayed++

				// Count ledger rows before projection so we can tally creations.
				beforeCount, err := s.ledgerPgx.CountLegsByTransaction(txCtx, txn.ID, tenantID)
				if err != nil {
					result.Errors = append(result.Errors, RebuildError{
						TransactionID: txn.ID.String(),
						Reason:        fmt.Sprintf("failed to count pre-projection rows: %v", err),
					})
					continue
				}

				// Run projector inline within the same DB transaction.
				if err := s.projector.ProjectInlineCtx(txCtx, txn); err != nil {
					s.logger.Warn("LedgerRebuildService: projection error for transaction",
						sharedDomain.Field{Key: "transaction_id", Value: txn.ID.String()},
						sharedDomain.Field{Key: "error", Value: err.Error()},
					)
					result.Errors = append(result.Errors, RebuildError{
						TransactionID: txn.ID.String(),
						Reason:        err.Error(),
					})
					continue
				}

				if afterCount, err := s.ledgerPgx.CountLegsByTransaction(txCtx, txn.ID, tenantID); err == nil {
					result.LedgerRowsCreated += afterCount - beforeCount
				}
			}

			offset += batchSize
			if len(batch) < batchSize {
				break
			}
		}

		return nil
	})

	result.CompletedAt = time.Now().UTC()

	if txErr != nil {
		return nil, fmt.Errorf("ledger_rebuild: transaction failed: %w", txErr)
	}

	s.logger.Info("LedgerRebuildService: rebuild complete",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
		sharedDomain.Field{Key: "deleted", Value: result.LedgerRowsDeleted},
		sharedDomain.Field{Key: "replayed", Value: result.TransactionsReplayed},
		sharedDomain.Field{Key: "created", Value: result.LedgerRowsCreated},
		sharedDomain.Field{Key: "errors", Value: len(result.Errors)},
	)

	return result, nil
}
