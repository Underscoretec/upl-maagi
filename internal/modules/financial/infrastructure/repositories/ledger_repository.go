package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// LedgerRepository implements domain.LedgerRepository on pgx/sqlc.
//
// Reads run on the sqlc siblings in ledger_sqlc_reader.go; writes run on the pgx
// primitives in ledger_pgx_writer.go (PostEntriesCtx and the *OnTx primitives),
// each enlisting in the ambient unit-of-work via database.InTenantTx. GORM has
// been removed: the pilot pool is mandatory (cmd/api/main.go fatals without it),
// so the old nil-pool GORM fallback was dead code.
type LedgerRepository struct {
	pilotPool *pgxpool.Pool
}

// NewLedgerRepository creates a new pgx-backed ledger repository.
func NewLedgerRepository(pilotPool *pgxpool.Pool) domain.LedgerRepository {
	return &LedgerRepository{pilotPool: pilotPool}
}

// uqLedgerEntriesSourceIdempotent is the IF-14 partial unique index on
// financial.ledger_entries(tenant_id, source_type, source_id) — see migration
// 20260809031929. A violation means a charge/allocation for this exact source
// was already posted (race or event redelivery); callers must treat it as an
// idempotent no-op via domain.IsDuplicateSourcePosting, not a failure.
// (Referenced by the pgx writer's savepoint dedup in ledger_pgx_writer.go.)
const uqLedgerEntriesSourceIdempotent = "uq_ledger_entries_tenant_source_idempotent"

// PostEntry posts a single ledger entry (opens or enlists in the ambient tx).
func (r *LedgerRepository) PostEntry(ctx context.Context, entry *domain.LedgerEntry) error {
	return database.InTenantTx(ctx, r.pilotPool, entry.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.PostEntryOnTx(ctx, tx, entry)
		})
}

// PostEntries posts a batch of ledger entries atomically (double-entry).
func (r *LedgerRepository) PostEntries(ctx context.Context, entries []*domain.LedgerEntry) error {
	return r.PostEntriesCtx(ctx, entries)
}

// GetEntries returns paginated entries for an account.
func (r *LedgerRepository) GetEntries(ctx context.Context, accountID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return r.getEntriesSQLC(ctx, accountID, tenantID, limit, offset)
}

// GetEntriesByDateRange returns paginated entries for an account within a date range.
func (r *LedgerRepository) GetEntriesByDateRange(ctx context.Context, accountID, tenantID sharedDomain.ID, from, to time.Time, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return r.getEntriesByDateRangeSQLC(ctx, accountID, tenantID, from, to, limit, offset)
}

// GetEntriesByProperty returns paginated entries for an account+property within a date range.
func (r *LedgerRepository) GetEntriesByProperty(ctx context.Context, accountID, propertyID, tenantID sharedDomain.ID, from, to time.Time, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return r.getEntriesByPropertySQLC(ctx, accountID, propertyID, tenantID, from, to, limit, offset)
}

// GetEntriesByCategory returns paginated entries for an account filtered by category.
func (r *LedgerRepository) GetEntriesByCategory(ctx context.Context, accountID, tenantID sharedDomain.ID, category string, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return r.getEntriesByCategorySQLC(ctx, accountID, tenantID, category, limit, offset)
}

// GetEntriesFiltered returns paginated entries for an account with optional
// multi-dimensional filtering (all provided filters AND-ed together).
func (r *LedgerRepository) GetEntriesFiltered(ctx context.Context, accountID, tenantID sharedDomain.ID, filters domain.LedgerEntryFilters, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return r.getEntriesFilteredSQLC(ctx, accountID, tenantID, filters, limit, offset)
}

// GetEntriesByTransactionID returns all entries for a transaction (all sides of a double-entry).
func (r *LedgerRepository) GetEntriesByTransactionID(ctx context.Context, transactionID, tenantID sharedDomain.ID) ([]*domain.LedgerEntry, error) {
	return r.getEntriesByTransactionIDSQLC(ctx, transactionID, tenantID)
}

// ExistsBySource reports whether any entry exists for the given source (idempotency guard).
func (r *LedgerRepository) ExistsBySource(ctx context.Context, sourceType string, sourceID, tenantID sharedDomain.ID) (bool, error) {
	return r.existsBySourceSQLC(ctx, sourceType, sourceID, tenantID)
}

// SumBySource returns the signed total of entries for the given source.
func (r *LedgerRepository) SumBySource(ctx context.Context, sourceType string, sourceID, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return r.sumBySourceSQLC(ctx, sourceType, sourceID, tenantID)
}

// GetUnbalancedTransactions returns transactions whose ledger legs do not net to zero.
func (r *LedgerRepository) GetUnbalancedTransactions(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]domain.UnbalancedTransaction, int64, error) {
	return r.getUnbalancedTransactionsSQLC(ctx, tenantID, limit, offset)
}

// GetLatestEntry returns the most recent entry for an account.
func (r *LedgerRepository) GetLatestEntry(ctx context.Context, accountID, tenantID sharedDomain.ID) (*domain.LedgerEntry, error) {
	return r.getLatestEntrySQLC(ctx, accountID, tenantID)
}

// SumOwnerExpensesByPeriod returns the absolute total of expense debit entries
// posted against an owner account during the given period.
func (r *LedgerRepository) SumOwnerExpensesByPeriod(ctx context.Context, ownerAccountID, tenantID sharedDomain.ID, periodStart, periodEnd time.Time) (sharedDomain.Money, error) {
	return r.sumOwnerExpensesByPeriodSQLC(ctx, ownerAccountID, tenantID, periodStart, periodEnd)
}

// SumOwnerTaxReserved returns the owner's tax reserve: the sum of the owner legs in the tax_reserve bucket.
// There is no stored balance; the reserve is read from the ledger.
func (r *LedgerRepository) SumOwnerTaxReserved(ctx context.Context, ownerAccountID, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	var out sharedDomain.Money
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).SumOwnerTaxReserved(ctx, financialdb.SumOwnerTaxReservedParams{
				TenantID: idToPgUUID(tenantID), AccountID: idToPgUUID(ownerAccountID),
			})
			if err != nil {
				return err
			}
			out = sharedDomain.NewMoneyFromMinorUnits(row.Total, row.Currency)
			return nil
		})
	if err != nil {
		return sharedDomain.Money{}, fmt.Errorf("sum owner tax reserved: %w", err)
	}
	return out, nil
}

// SumOwnerClearedFunds returns the derived "cleared funds" totals for an owner
// account (F2b-B scaffold): collected (Σ rent_collection, a non-negative
// magnitude) and paidOut (Σ owner_period_payout, re-negated to a non-negative
// magnitude — see the SumOwnerClearedFunds SQL query comment for why the
// stored rows are negative). Not part of domain.LedgerRepository: exposed as a
// plain exported method on the concrete type and consumed via a narrow local
// port (see application/services/owner_cleared_funds_reader.go), matching the
// *repositories.LedgerRepository type-assertion pattern already used
// elsewhere in bootstrap (e.g. financial_routes.go's ledger-rebuild wiring).
func (r *LedgerRepository) SumOwnerClearedFunds(ctx context.Context, ownerAccountID, tenantID sharedDomain.ID) (collected, paidOut sharedDomain.Money, err error) {
	return r.sumOwnerClearedFundsSQLC(ctx, ownerAccountID, tenantID)
}
