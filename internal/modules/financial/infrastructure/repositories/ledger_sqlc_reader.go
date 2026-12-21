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

// ledger_sqlc_reader.go holds the sqlc/pgx READ implementations for
// LedgerRepository — kept separate from the GORM implementation in
// ledger_repository.go so the GORM path can be deleted as one file when the
// reads flag is retired (Track C — Phase 1). Each read runs through the
// generated querier bound to a database.RunInTenantTx (SET LOCAL ROLE +
// app.current_tenant_id), so RLS enforces the same tenant isolation the GORM
// path gets from TenantContextMiddleware. Both queries below still carry the
// same account_id/tenant_id (or transaction_id/tenant_id) predicate the GORM
// path uses — RLS is a second, redundant layer here, matching the GORM
// precedent in the other Phase 1 readers.
//
// Two static, fixed-predicate point reads (Track C — Phase 1):
//   - GetLatestEntry (single row, ORDER BY posted_at DESC LIMIT 1)
//   - GetEntriesByTransactionID (fixed transaction_id filter, multi-row, no
//     pagination)
//
// Plus the aggregates wave (static SUM/COUNT/GROUP BY, all fixed predicates —
// no dynamic filters):
//   - SumBySource (signed total for a fixed source_type/source_id pair)
//   - SumOwnerExpensesByPeriod (bearer-aware SUM over a fixed date window)
//   - GetUnbalancedTransactions (paginated read of the
//     financial.transaction_reconciliation VIEW — fixed LIMIT/OFFSET, no
//     dynamic filter, so it fits the sqlc static-query model even though it's
//     paginated)
//
// Every paginated/dynamic-filter method that is NOT one of the above
// (GetEntries, GetEntriesByDateRange, GetEntriesByProperty,
// GetEntriesByCategory, GetEntriesFiltered) stays on GORM — they build
// variable WHERE clauses, out of scope for this migration.

// getLatestEntrySQLC mirrors getLatestEntryGORM over the pilot pool. Returns
// (nil, nil) when no entries exist yet, matching the GORM path.
func (r *LedgerRepository) getLatestEntrySQLC(ctx context.Context, accountID, tenantID sharedDomain.ID) (*domain.LedgerEntry, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.LedgerEntry
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetLatestLedgerEntry(ctx, financialdb.GetLatestLedgerEntryParams{
				AccountID: idToPgUUID(accountID),
				TenantID:  idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			result = ledgerEntryRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		// No entries yet is not an error — the GORM path returns (nil, nil) too.
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get latest ledger entry: %w", err)
	}
	return result, nil
}

// getEntriesByTransactionIDSQLC mirrors getEntriesByTransactionIDGORM over the
// pilot pool. Returns an empty slice (never nil) when no entries match,
// matching the GORM path's Find() semantics.
func (r *LedgerRepository) getEntriesByTransactionIDSQLC(ctx context.Context, transactionID, tenantID sharedDomain.ID) ([]*domain.LedgerEntry, error) {
	userRole := database.UserRoleFromContext(ctx)

	entries := []*domain.LedgerEntry{}
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListLedgerEntriesByTransactionID(ctx, financialdb.ListLedgerEntriesByTransactionIDParams{
				TransactionID: idToPgUUID(transactionID),
				TenantID:      idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			for i := range rows {
				entries = append(entries, ledgerEntryRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get ledger entries by transaction ID: %w", err)
	}
	return entries, nil
}

// GetEntriesByTransactionIDOnTx reads every leg of a single transaction on the
// caller's already-open pgx tx (rather than opening its own RunInTenantTx like
// getEntriesByTransactionIDSQLC). Used by LedgerService.postExpenseVoidLegacy to
// read the pre-existing (committed) accrual/payment legs it mirrors, inside the
// same pgx transaction that posts the reversal legs and reverses balances. The
// SET LOCAL ROLE + app.current_tenant_id were already applied when the caller
// opened the tx via database.RunInTenantTx, so RLS enforces tenant isolation
// exactly as the pool-scoped SQLC read does. Returns an empty slice (never nil)
// when no entries match, matching getEntriesByTransactionIDSQLC's Find semantics.
func (r *LedgerRepository) GetEntriesByTransactionIDOnTx(ctx context.Context, tx pgx.Tx, transactionID, tenantID sharedDomain.ID) ([]*domain.LedgerEntry, error) {
	rows, err := financialsqlc.NewQuerier(tx).ListLedgerEntriesByTransactionID(ctx, financialdb.ListLedgerEntriesByTransactionIDParams{
		TransactionID: idToPgUUID(transactionID),
		TenantID:      idToPgUUID(tenantID),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get ledger entries by transaction ID (pgx tx): %w", err)
	}
	entries := make([]*domain.LedgerEntry, 0, len(rows))
	for i := range rows {
		entries = append(entries, ledgerEntryRowToDomain(rows[i]))
	}
	return entries, nil
}

// ledgerEntryRowToDomain maps a generated sqlc row onto the domain entity,
// producing the same shape the GORM path returns. Version is intentionally not
// mapped onto AggregateRoot.Version — the domain carries it gorm:"-" (in-memory
// only), so the GORM read never populates it either.
// pgTextToOwnerBucketPtr maps the nullable owner_bucket column to a *domain.OwnerBucket (NULL or "" is nil).
func pgTextToOwnerBucketPtr(t pgtype.Text) *domain.OwnerBucket {
	if !t.Valid || t.String == "" {
		return nil
	}
	b := domain.OwnerBucket(t.String)
	return &b
}

// pgTextToAgencyBucketPtr maps the nullable agency_bucket column to a
// *domain.AgencyBucket (SQL NULL / "" ⇒ nil), the read twin of
// agencyBucketPtrToPgText in ledger_pgx_writer.go. Only agency legs carry it.
func pgTextToAgencyBucketPtr(t pgtype.Text) *domain.AgencyBucket {
	if !t.Valid || t.String == "" {
		return nil
	}
	b := domain.AgencyBucket(t.String)
	return &b
}

func ledgerEntryRowToDomain(row financialdb.FinancialLedgerEntry) *domain.LedgerEntry {
	e := &domain.LedgerEntry{
		AccountID:    pgUUIDToID(row.AccountID),
		AccountType:  domain.AccountType(row.AccountType),
		AgencyBucket: pgTextToAgencyBucketPtr(row.AgencyBucket),
		OwnerBucket:  pgTextToOwnerBucketPtr(row.OwnerBucket),
		EntryType:    domain.LedgerEntryType(row.EntryType),
		Category:     row.Category.String, // NULL ⇒ "", matching the GORM read
		Description:  row.Description,
		Amount:       row.Amount,
		Balance:      row.Balance,

		CounterpartyAccountID: pgUUIDToIDPtr(row.CounterpartyAccountID),

		SourceType: row.SourceType.String, // NULL ⇒ "", matching the GORM read
		SourceID:   pgUUIDToIDPtr(row.SourceID),

		TransactionID: pgUUIDToID(row.TransactionID),
		LegIndex:      pgInt2ToInt16Ptr(row.LegIndex),

		PropertyID:   pgUUIDToIDPtr(row.PropertyID),
		EngagementID: pgUUIDToIDPtr(row.EngagementID),

		PostedBy: pgUUIDToID(row.PostedBy),

		Notes:    row.Notes.String, // NULL ⇒ "", matching the GORM read
		Metadata: sharedDomain.JSONRaw(row.Metadata),
	}
	if row.CounterpartyAccountType.Valid {
		cat := domain.AccountType(row.CounterpartyAccountType.String)
		e.CounterpartyAccountType = &cat
	}
	e.ID = pgUUIDToID(row.ID)
	e.TenantID = pgUUIDToID(row.TenantID)
	e.CreatedBy = pgUUIDToID(row.CreatedBy)
	e.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.OccurredAt.Valid {
		e.OccurredAt = row.OccurredAt.Time
	}
	if row.PostedAt.Valid {
		e.PostedAt = row.PostedAt.Time
	}
	if row.CreatedAt.Valid {
		e.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		e.UpdatedAt = row.UpdatedAt.Time
	}
	return e
}

// pgInt2ToInt16Ptr converts a nullable pgtype.Int2 to *int16 (SQL NULL ⇒ nil),
// matching how GORM reads the nullable leg_index smallint column into the
// domain's *int16 LegIndex field.
func pgInt2ToInt16Ptr(n pgtype.Int2) *int16 {
	if !n.Valid {
		return nil
	}
	v := n.Int16
	return &v
}

// sumBySourceSQLC mirrors SumBySource over the pilot pool. The SumLedgerEntriesBySource
// query COALESCEs both aggregates in SQL (total→0, currency→"") so a no-match
// result reads exactly like the GORM Raw() body's nil-pointer-to-zero-value
// handling — no post-processing needed here beyond wrapping in Money.
func (r *LedgerRepository) existsBySourceSQLC(ctx context.Context, sourceType string, sourceID, tenantID sharedDomain.ID) (bool, error) {
	userRole := database.UserRoleFromContext(ctx)

	var exists bool
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			got, err := financialsqlc.NewQuerier(tx).LedgerEntryExistsBySource(ctx, financialdb.LedgerEntryExistsBySourceParams{
				SourceType: pgText(sourceType),
				SourceID:   idToPgUUID(sourceID),
				TenantID:   idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			exists = got
			return nil
		})
	if err != nil {
		return false, fmt.Errorf("check ledger entry existence by source: %w", err)
	}
	return exists, nil
}

func (r *LedgerRepository) sumBySourceSQLC(ctx context.Context, sourceType string, sourceID, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result sharedDomain.Money
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).SumLedgerEntriesBySource(ctx, financialdb.SumLedgerEntriesBySourceParams{
				TenantID:   idToPgUUID(tenantID),
				SourceType: pgText(sourceType),
				SourceID:   idToPgUUID(sourceID),
			})
			if err != nil {
				return err
			}
			result = sharedDomain.NewMoneyFromMinorUnits(row.Total, row.Currency)
			return nil
		})
	if err != nil {
		return sharedDomain.Money{}, fmt.Errorf("sum ledger entries by source: %w", err)
	}
	return result, nil
}

// sumOwnerExpensesByPeriodSQLC mirrors SumOwnerExpensesByPeriod over the pilot
// pool. The SumOwnerExpensesByPeriod query already folds the "XOF" default
// (no rows, or an empty stored currency) into SQL via NULLIF/COALESCE — see
// the query comment — so only the sign flip to a non-negative magnitude
// happens here, matching the GORM body exactly.
func (r *LedgerRepository) sumOwnerExpensesByPeriodSQLC(
	ctx context.Context,
	ownerAccountID, tenantID sharedDomain.ID,
	periodStart, periodEnd time.Time,
) (sharedDomain.Money, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result sharedDomain.Money
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).SumOwnerExpensesByPeriod(ctx, financialdb.SumOwnerExpensesByPeriodParams{
				TenantID:    idToPgUUID(tenantID),
				AccountID:   idToPgUUID(ownerAccountID),
				PeriodStart: pgTimestamptzFromTime(periodStart),
				PeriodEnd:   pgTimestamptzFromTime(periodEnd),
			})
			if err != nil {
				return err
			}
			totalMinor := row.Total
			if totalMinor < 0 {
				totalMinor = -totalMinor
			}
			result = sharedDomain.NewMoneyFromMinorUnits(totalMinor, row.Currency)
			return nil
		})
	if err != nil {
		return sharedDomain.Money{}, fmt.Errorf("sum owner expenses by period: %w", err)
	}
	return result, nil
}

// sumOwnerClearedFundsSQLC runs the SumOwnerClearedFunds query (F2b-B
// scaffold) over the pilot pool: collected is the non-negative Σ of
// rent_collection legs; paidOut is the non-negative Σ of owner_period_payout
// legs (re-negated in SQL — those rows are stored negative; see the query
// comment in ledger_entry.sql). Both Money values share whatever currency the
// query resolved (COALESCE/NULLIF to "XOF" when no rows match), matching
// sumOwnerExpensesByPeriodSQLC's currency handling.
func (r *LedgerRepository) sumOwnerClearedFundsSQLC(
	ctx context.Context,
	ownerAccountID, tenantID sharedDomain.ID,
) (collected, paidOut sharedDomain.Money, err error) {
	userRole := database.UserRoleFromContext(ctx)

	runErr := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, qErr := financialsqlc.NewQuerier(tx).SumOwnerClearedFunds(ctx, financialdb.SumOwnerClearedFundsParams{
				TenantID:  idToPgUUID(tenantID),
				AccountID: idToPgUUID(ownerAccountID),
			})
			if qErr != nil {
				return qErr
			}
			collected = sharedDomain.NewMoneyFromMinorUnits(row.Collected, row.Currency)
			paidOut = sharedDomain.NewMoneyFromMinorUnits(row.PaidOut, row.Currency)
			return nil
		})
	if runErr != nil {
		return sharedDomain.Money{}, sharedDomain.Money{}, fmt.Errorf("sum owner cleared funds: %w", runErr)
	}
	return collected, paidOut, nil
}

// getUnbalancedTransactionsSQLC mirrors GetUnbalancedTransactions over the
// pilot pool: the total count plus the unbalanced-transactions page (both
// scoped to financial.transaction_reconciliation, the same reconciliation
// VIEW the GORM path reads). LIMIT/OFFSET are fixed integers, not a dynamic
// filter, so this fits the sqlc static-query model.
func (r *LedgerRepository) getUnbalancedTransactionsSQLC(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]domain.UnbalancedTransaction, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		results []domain.UnbalancedTransaction
		total   int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			count, err := q.CountUnbalancedTransactions(ctx, idToPgUUID(tenantID))
			if err != nil {
				return err
			}
			total = count

			rows, err := q.ListUnbalancedTransactions(ctx, financialdb.ListUnbalancedTransactionsParams{
				TenantID: idToPgUUID(tenantID),
				Limit:    int32(limit),
				Offset:   int32(offset),
			})
			if err != nil {
				return err
			}
			results = make([]domain.UnbalancedTransaction, 0, len(rows))
			for _, row := range rows {
				results = append(results, domain.UnbalancedTransaction{
					TransactionID: pgUUIDToID(row.TransactionID),
					EntryCount:    int(row.EntryCount),
					NetAmount:     row.NetAmount,
				})
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get unbalanced transactions: %w", err)
	}
	return results, total, nil
}

// --- Final deferred-reads phase: the paginated account reads + GetEntriesFiltered ---
//
// getEntriesSQLC, getEntriesByDateRangeSQLC, getEntriesByPropertySQLC, and
// getEntriesByCategorySQLC are fixed-shape paginated reads — a count +
// data-page pair with no optional predicates, migrated the same way as
// GetLatestEntry/GetEntriesByTransactionID above. getEntriesFilteredSQLC is
// the dynamic one: LedgerEntryFilters' 16 optional predicates via
// sqlc.narg("NULL OR =") — ONE static query (see ledger_entry.sql's
// ListLedgerEntriesFiltered/CountLedgerEntriesFiltered), no query builder
// needed even at this predicate count. All five return an empty (never nil)
// slice when nothing matches, matching GORM's Find() semantics.

// getEntriesSQLC mirrors getEntriesGORM over the pilot pool.
func (r *LedgerRepository) getEntriesSQLC(ctx context.Context, accountID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	entries := []*domain.LedgerEntry{}
	var total int64
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			count, err := q.CountLedgerEntriesByAccount(ctx, financialdb.CountLedgerEntriesByAccountParams{
				AccountID: idToPgUUID(accountID), TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			total = count

			rows, err := q.ListLedgerEntriesByAccount(ctx, financialdb.ListLedgerEntriesByAccountParams{
				AccountID: idToPgUUID(accountID), TenantID: idToPgUUID(tenantID),
				Limit: int32(limit), Offset: int32(offset),
			})
			if err != nil {
				return err
			}
			for i := range rows {
				entries = append(entries, ledgerEntryRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get ledger entries: %w", err)
	}
	return entries, total, nil
}

// getEntriesByDateRangeSQLC mirrors getEntriesByDateRangeGORM over the pilot pool.
func (r *LedgerRepository) getEntriesByDateRangeSQLC(ctx context.Context, accountID, tenantID sharedDomain.ID, from, to time.Time, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	entries := []*domain.LedgerEntry{}
	var total int64
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			count, err := q.CountLedgerEntriesByDateRange(ctx, financialdb.CountLedgerEntriesByDateRangeParams{
				AccountID: idToPgUUID(accountID), TenantID: idToPgUUID(tenantID),
				OccurredAt: pgTimestamptzFromTime(from), OccurredAt_2: pgTimestamptzFromTime(to),
			})
			if err != nil {
				return err
			}
			total = count

			rows, err := q.ListLedgerEntriesByDateRange(ctx, financialdb.ListLedgerEntriesByDateRangeParams{
				AccountID: idToPgUUID(accountID), TenantID: idToPgUUID(tenantID),
				OccurredAt: pgTimestamptzFromTime(from), OccurredAt_2: pgTimestamptzFromTime(to),
				Limit: int32(limit), Offset: int32(offset),
			})
			if err != nil {
				return err
			}
			for i := range rows {
				entries = append(entries, ledgerEntryRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get ledger entries by date range: %w", err)
	}
	return entries, total, nil
}

// getEntriesByPropertySQLC mirrors getEntriesByPropertyGORM over the pilot pool.
func (r *LedgerRepository) getEntriesByPropertySQLC(ctx context.Context, accountID, propertyID, tenantID sharedDomain.ID, from, to time.Time, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	entries := []*domain.LedgerEntry{}
	var total int64
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			count, err := q.CountLedgerEntriesByPropertyRange(ctx, financialdb.CountLedgerEntriesByPropertyRangeParams{
				AccountID: idToPgUUID(accountID), TenantID: idToPgUUID(tenantID), PropertyID: idToPgUUID(propertyID),
				OccurredAt: pgTimestamptzFromTime(from), OccurredAt_2: pgTimestamptzFromTime(to),
			})
			if err != nil {
				return err
			}
			total = count

			rows, err := q.ListLedgerEntriesByPropertyRange(ctx, financialdb.ListLedgerEntriesByPropertyRangeParams{
				AccountID: idToPgUUID(accountID), TenantID: idToPgUUID(tenantID), PropertyID: idToPgUUID(propertyID),
				OccurredAt: pgTimestamptzFromTime(from), OccurredAt_2: pgTimestamptzFromTime(to),
				Limit: int32(limit), Offset: int32(offset),
			})
			if err != nil {
				return err
			}
			for i := range rows {
				entries = append(entries, ledgerEntryRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get ledger entries by property: %w", err)
	}
	return entries, total, nil
}

// getEntriesByCategorySQLC mirrors getEntriesByCategoryGORM over the pilot pool.
func (r *LedgerRepository) getEntriesByCategorySQLC(ctx context.Context, accountID, tenantID sharedDomain.ID, category string, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	entries := []*domain.LedgerEntry{}
	var total int64
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			count, err := q.CountLedgerEntriesByCategoryFilter(ctx, financialdb.CountLedgerEntriesByCategoryFilterParams{
				AccountID: idToPgUUID(accountID), TenantID: idToPgUUID(tenantID), Category: pgText(category),
			})
			if err != nil {
				return err
			}
			total = count

			rows, err := q.ListLedgerEntriesByCategoryFilter(ctx, financialdb.ListLedgerEntriesByCategoryFilterParams{
				AccountID: idToPgUUID(accountID), TenantID: idToPgUUID(tenantID), Category: pgText(category),
				Limit: int32(limit), Offset: int32(offset),
			})
			if err != nil {
				return err
			}
			for i := range rows {
				entries = append(entries, ledgerEntryRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get ledger entries by category: %w", err)
	}
	return entries, total, nil
}

// getEntriesFilteredSQLC mirrors getEntriesFilteredGORM over the pilot pool.
// account_id/tenant_id stay explicit fixed params (mirroring the GORM
// path's security-invariant predicate); every LedgerEntryFilters field maps
// onto a narg exactly as documented on ListLedgerEntriesFiltered in
// ledger_entry.sql. SourceType/Source and Category/EntryType/Counterparty
// follow the same "" ⇒ no-filter convention the GORM body uses.
func (r *LedgerRepository) getEntriesFilteredSQLC(
	ctx context.Context,
	accountID, tenantID sharedDomain.ID,
	filters domain.LedgerEntryFilters,
	limit, offset int,
) ([]*domain.LedgerEntry, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	sourceType := filters.SourceType
	if sourceType == "" {
		sourceType = filters.Source
	}

	countParams := financialdb.CountLedgerEntriesFilteredParams{
		AccountID:             idToPgUUID(accountID),
		TenantID:              idToPgUUID(tenantID),
		DateFrom:              pgTimestamptzFromPtr(filters.DateFrom),
		DateTo:                pgTimestamptzFromPtr(filters.DateTo),
		PropertyID:            optionalPgUUID(filters.PropertyID),
		PropertyCode:          optionalPgTextPtr(filters.PropertyCode),
		RenterCode:            optionalPgTextPtr(filters.RenterCode),
		Category:              optionalPgText(filters.Category),
		EntryType:             optionalPgText(filters.EntryType),
		SourceType:            optionalPgText(sourceType),
		SourceID:              optionalPgUUID(filters.SourceID),
		CounterpartyAccountID: optionalPgUUID(filters.CounterpartyAccountID),
		CounterpartyOwnerID:   optionalPgUUID(filters.CounterpartyOwnerID),
		Q:                     optionalPgTextPtr(filters.Q),
		AmountMin:             optionalPgInt8(filters.AmountMin),
		AmountMax:             optionalPgInt8(filters.AmountMax),
		Status:                optionalPgTextPtr(filters.Status),
		Counterparty:          optionalPgText(filters.Counterparty),
	}
	listParams := financialdb.ListLedgerEntriesFilteredParams{
		AccountID: countParams.AccountID, TenantID: countParams.TenantID,
		DateFrom: countParams.DateFrom, DateTo: countParams.DateTo,
		PropertyID: countParams.PropertyID, PropertyCode: countParams.PropertyCode,
		RenterCode: countParams.RenterCode, Category: countParams.Category,
		EntryType: countParams.EntryType, SourceType: countParams.SourceType,
		SourceID: countParams.SourceID, CounterpartyAccountID: countParams.CounterpartyAccountID,
		CounterpartyOwnerID: countParams.CounterpartyOwnerID, Q: countParams.Q,
		AmountMin: countParams.AmountMin, AmountMax: countParams.AmountMax,
		Status: countParams.Status, Counterparty: countParams.Counterparty,
		Lim: int32(limit), Off: int32(offset),
	}

	entries := []*domain.LedgerEntry{}
	var total int64
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			count, err := q.CountLedgerEntriesFiltered(ctx, countParams)
			if err != nil {
				return err
			}
			total = count

			rows, err := q.ListLedgerEntriesFiltered(ctx, listParams)
			if err != nil {
				return err
			}
			for i := range rows {
				entries = append(entries, ledgerEntryRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get filtered ledger entries: %w", err)
	}
	return entries, total, nil
}

// optionalPgText maps an empty string to SQL NULL (no filter) and a non-empty
// string to its bound value — the narg shape LedgerEntryFilters' bare-string
// fields (Category, EntryType, SourceType, Counterparty) expect, matching the
// GORM path's `if filters.X != "" { ... }` convention.
func optionalPgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgText(s)
}

// optionalPgTextPtr maps a nil or empty-string pointer to SQL NULL and a set,
// non-empty pointer to its bound value — the narg shape LedgerEntryFilters'
// *string fields (PropertyCode, RenterCode, Q, Status) expect.
func optionalPgTextPtr(s *string) pgtype.Text {
	if s == nil || *s == "" {
		return pgtype.Text{}
	}
	return pgText(*s)
}

// optionalPgInt8 maps a nil pointer to SQL NULL and a set pointer to its
// bound value — the narg shape *int64 amount-range filters expect.
func optionalPgInt8(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}
