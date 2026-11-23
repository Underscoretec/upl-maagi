//go:build integration

package integration_tests

// Integration tests for SalesOfferService.AcceptOffer — Alt-B path (P4.2).
//
// These tests require a running PostgreSQL instance with the MAAGI schema
// (including the sales schema introduced in migration 20260221000001 and the
// financial/transaction Alt-B columns from 20260519000001).
//
// Run with:
//
//	make test-integration
//
// or:
//
//	go test -tags=integration ./internal/modules/sales/integration_tests/...
//
// DATABASE_URL overrides the default local DSN.

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" sql driver
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialEvents "maagi/internal/modules/financial/infrastructure/events"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	salesSvc "maagi/internal/modules/sales/application/services"
	salesDomain "maagi/internal/modules/sales/domain"
	salesRepos "maagi/internal/modules/sales/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	sit "maagi/internal/shared/integration_tests"
)

// -------------------------------------------------------------------------
// Test infra
// -------------------------------------------------------------------------

// salesTestDB returns a fresh, already-migrated database cloned from the shared
// package testbed (testcontainer). Its .DB (GORM handle) and .DSN (for the pilot
// pgx pool the pgx write path needs) point at the SAME clone, so the GORM and
// pgx paths see the same data — no external dev database required (CI-safe).
func salesTestDB(t *testing.T) *sit.IsolatedDB {
	t.Helper()
	return testbed.CloneMigrated(t)
}

// salesGormDB opens a *sql.DB (pgx) over the clone DSN for direct-SQL seeding +
// parity reads in these tests.
func salesGormDB(t *testing.T, dsn string) *sql.DB {
	t.Helper()
	gdb, err := sql.Open("pgx", dsn)
	require.NoError(t, err, "open *sql.DB over clone DSN")
	t.Cleanup(func() { _ = gdb.Close() })
	return gdb
}

type execResult struct{ Error error }

// dbExec/dbQueryRow/dbQuery preserve the former gorm call shapes over *sql.DB,
// rebinding `?` placeholders to the `$N` form the pgx driver requires.
func dbExec(db *sql.DB, query string, args ...any) execResult {
	_, err := db.Exec(rebind(query), args...)
	return execResult{Error: err}
}

func dbQueryRow(db *sql.DB, query string, args ...any) *sql.Row {
	return db.QueryRow(rebind(query), args...)
}

func dbQuery(db *sql.DB, query string, args ...any) (*sql.Rows, error) {
	return db.Query(rebind(query), args...)
}

func rebind(q string) string {
	var b strings.Builder
	n := 0
	for i := 0; i < len(q); i++ {
		if q[i] == '?' {
			n++
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(n))
			continue
		}
		b.WriteByte(q[i])
	}
	return b.String()
}

// noopLogger satisfies sharedDomain.Logger with no output.
type noopLogger struct{}

func (l *noopLogger) Debug(msg string, fields ...sharedDomain.Field)        {}
func (l *noopLogger) Info(msg string, fields ...sharedDomain.Field)         {}
func (l *noopLogger) Warn(msg string, fields ...sharedDomain.Field)         {}
func (l *noopLogger) Error(msg string, fields ...sharedDomain.Field)        {}
func (l *noopLogger) Fatal(msg string, fields ...sharedDomain.Field)        {}
func (l *noopLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger { return l }

// noopEventBus satisfies sharedDomain.EventBus with no side-effects.
type noopEventBus struct{}

func (b *noopEventBus) Publish(_ context.Context, _ sharedDomain.DomainEvent) error { return nil }
func (b *noopEventBus) Subscribe(_ string, _ sharedDomain.EventHandler) error       { return nil }
func (b *noopEventBus) Close() error                                                { return nil }

// buildFinancialSvc builds a TransactionService backed by the integration test DB.
//
// The async CreateTransaction write path runs on pgx (Phase B — Bundle 5b-1),
// so the concrete repo is built against a dedicated pilot pgx pool (opened over
// the same DSN as the GORM handle) and wired as the TransactionPgxWriter, and
// the service is given that pool via WithPilotPool.
func buildFinancialSvc(t *testing.T, db *sql.DB, dsn string) *financialSvc.TransactionService {
	t.Helper()
	pool, err := database.NewPilotPgxPool(context.Background(), dsn)
	require.NoError(t, err, "failed to open pilot pgx pool")
	t.Cleanup(pool.Close)

	txRepo := financialRepos.NewTransactionRepository(pool)
	commRepo := financialRepos.NewCommissionRepository(pool)
	payRepo := financialRepos.NewPaymentRepository(pool)
	outboxStore := outbox.NewOutboxStorePgx(pool)
	cfg := financialSvc.TransactionConfig{
		DefaultCommissionRate: 0,
		CommissionDueDays:     30,
		AutoApproveThreshold:  0,
		RequireApprovalAbove:  0,
		MaxCommissionRate:     100,
		EnableAutoCalculation: false,
	}
	svc := financialSvc.NewTransactionService(txRepo, commRepo, payRepo, &noopEventBus{}, &noopLogger{}, cfg, outboxStore)
	writer, ok := txRepo.(financialSvc.TransactionPgxWriter)
	require.True(t, ok, "TransactionRepository must implement TransactionPgxWriter")
	svc.WithTransactionPgxWriter(writer).WithTxManager(database.NewPgxTxManager(pool))
	return svc
}

// seedEngagementChain seeds the FK parent rows a listing/offer transitively
// requires: owner.owners → property.properties → engagement.engagements.
// engagement.engagements FK-references BOTH owner.owners(owner_id) and
// property.properties(property_id) on the dev DB (conditional FKs that are
// present because both tables exist), and sales.listings.engagement_id /
// sales.offers.engagement_id FK-reference engagement.engagements(id). Without
// these parents the seed insert fails and the create path is never exercised.
// Returns the seeded (propertyID, engagementID). Cleanup is registered in
// reverse dependency order.
func seedEngagementChain(t *testing.T, db *sql.DB, tenantID, userID sharedDomain.ID) (propertyID, engagementID sharedDomain.ID) {
	t.Helper()
	ownerID := sharedDomain.NewID()
	propertyID = sharedDomain.NewID()
	engagementID = sharedDomain.NewID()

	// tax_management_preference is set explicitly: the column default
	// ('agency_managed') predates the newer check constraint that only allows
	// ('owner','agency','exempt'), so relying on the default fails the insert.
	require.NoError(t, dbExec(db,
		`INSERT INTO owner.owners (id, tenant_id, owner_type, first_name, last_name, email, status, tax_management_preference, created_by)
		 VALUES (?, ?, 'individual', 'Seed', 'Owner', ?, 'active', 'agency', ?)`,
		ownerID, tenantID, "seed-owner-"+ownerID.String()+"@example.test", userID,
	).Error, "seed owner insert failed")

	require.NoError(t, dbExec(db,
		`INSERT INTO property.properties (id, tenant_id, title, property_type, city, country, owner_id, created_by)
		 VALUES (?, ?, 'Seed Property', 'residential', 'Seed City', 'CI', ?, ?)`,
		propertyID, tenantID, ownerID, userID,
	).Error, "seed property insert failed")

	require.NoError(t, dbExec(db,
		`INSERT INTO engagement.engagements (id, tenant_id, property_id, owner_id, engagement_type, status, created_by, updated_by)
		 VALUES (?, ?, ?, ?, 'sales', 'active', ?, ?)`,
		engagementID, tenantID, propertyID, ownerID, userID, userID,
	).Error, "seed engagement insert failed")

	t.Cleanup(func() {
		dbExec(db, "DELETE FROM engagement.engagements WHERE id = ?", engagementID)
		dbExec(db, "DELETE FROM property.properties WHERE id = ?", propertyID)
		dbExec(db, "DELETE FROM owner.owners WHERE id = ?", ownerID)
	})

	return propertyID, engagementID
}

// seedListing inserts a minimal, published, active listing into sales.listings
// and registers cleanup. It first seeds the FK parent chain (owner → property →
// engagement) so the listing's property_id/engagement_id reference real rows.
func seedListing(t *testing.T, db *sql.DB, pool *pgxpool.Pool, tenantID, userID sharedDomain.ID) *salesDomain.SalesListing {
	t.Helper()
	propertyID, engagementID := seedEngagementChain(t, db, tenantID, userID)

	listing := &salesDomain.SalesListing{
		AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, userID),
		PropertyID:     propertyID,
		EngagementID:   engagementID,
		Status:         salesDomain.ListingStatusActive,
		Title:          "Integration Test Property",
		CommissionRate: 5.0,
		CommissionType: "percentage",
		Published:      true,
		ListingType:    "residential",
	}

	err := salesRepos.NewSalesListingRepository(pool).Create(context.Background(), listing)
	require.NoError(t, err, "seed listing insert failed")

	t.Cleanup(func() {
		dbExec(db, "DELETE FROM sales.listings WHERE id = ?", listing.ID)
	})

	return listing
}

// seedOffer inserts a pending offer into sales.offers and registers cleanup.
func seedOffer(t *testing.T, db *sql.DB, pool *pgxpool.Pool, listing *salesDomain.SalesListing) *salesDomain.SalesOffer {
	t.Helper()
	tenantID := listing.TenantID
	userID := listing.CreatedBy

	offerAmount, _ := json.Marshal(sharedDomain.Money{Amount: 50000000, Currency: "XOF"})

	offer, err := salesDomain.NewSalesOffer(
		listing.ID,
		listing.EngagementID,
		tenantID,
		userID,
		"Integration Buyer",
		offerAmount,
	)
	require.NoError(t, err)

	err = salesRepos.NewSalesOfferRepository(pool).Create(context.Background(), offer)
	require.NoError(t, err, "seed offer insert failed")

	t.Cleanup(func() {
		dbExec(db, "DELETE FROM sales.offers WHERE id = ?", offer.ID)
	})

	return offer
}

// -------------------------------------------------------------------------
// Tests
// -------------------------------------------------------------------------

// TestAcceptOffer_AltB_CreatesTransactionAndOutboxEvent verifies that when the
// event_driven_ledger_for_sales_offers flag is ON:
//
//  1. AcceptOffer succeeds.
//  2. A financial.transactions row exists with category='sales_commission',
//     source_type='sales_offer', and source_id pointing to the offer.
//  3. A messaging.event_outbox row exists with event_type='transaction.created'
//     for the created transaction.
//
// Ledger entries are verified in a separate sub-test that calls ProjectInline
// directly (the async outbox processor is not running in integration tests).
func TestAcceptOffer_AltB_CreatesTransactionAndOutboxEvent(t *testing.T) {
	salesDB := salesTestDB(t)
	db := salesGormDB(t, salesDB.DSN)
	salesPool, poolErr := database.NewPilotPgxPool(context.Background(), salesDB.DSN)
	require.NoError(t, poolErr)
	t.Cleanup(salesPool.Close)

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	listing := seedListing(t, db, salesPool, tenantID, userID)
	offer := seedOffer(t, db, salesPool, listing)

	// Repos
	offerRepo := salesRepos.NewSalesOfferRepository(salesPool)
	listingRepo := salesRepos.NewSalesListingRepository(salesPool)

	// Build service and inject TransactionService (the only path)
	svc := salesSvc.NewSalesOfferService(offerRepo, listingRepo)
	financialService := buildFinancialSvc(t, db, salesDB.DSN)
	svc.WithTransactionService(financialService)

	resp, err := svc.AcceptOffer(context.Background(), tenantID, offer.ID, userID)
	require.NoError(t, err)
	require.NotNil(t, resp)

	// Register cleanup for financial rows created by AcceptOffer.
	// We'll locate them by source_id = offer.ID.
	defer func() {
		var txIDs []sharedDomain.ID
		if rows, qErr := dbQuery(db, "SELECT id FROM financial.transactions WHERE source_id = ?", offer.ID); qErr == nil {
			for rows.Next() {
				var id sharedDomain.ID
				_ = rows.Scan(&id)
				txIDs = append(txIDs, id)
			}
			rows.Close()
		}
		for _, id := range txIDs {
			dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id = ?", id)
			dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", id)
			dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", id)
		}
	}()

	// --- 1. Verify transaction row ---
	var txRow struct {
		ID         sharedDomain.ID
		Category   financialDomain.FinancialMovementCategory
		SourceType string
		SourceID   *sharedDomain.ID
	}
	var srcID sharedDomain.ID
	err = dbQueryRow(db,
		"SELECT id, category, source_type, source_id FROM financial.transactions WHERE source_id = ?",
		offer.ID,
	).Scan(&txRow.ID, &txRow.Category, &txRow.SourceType, &srcID)
	require.NoError(t, err)
	txRow.SourceID = &srcID
	require.NotEqual(t, sharedDomain.ID{}, txRow.ID, "expected a transaction row with source_id = offer.ID")

	assert.Equal(t, financialDomain.CategorySalesCommission, txRow.Category,
		"transaction category must be sales_commission")
	assert.Equal(t, "sales_offer", txRow.SourceType,
		"transaction source_type must be 'sales_offer'")
	require.NotNil(t, txRow.SourceID)
	assert.Equal(t, offer.ID, *txRow.SourceID)

	// --- 2. Verify outbox event ---
	var outboxCount int64
	err = dbQueryRow(db,
		"SELECT COUNT(*) FROM messaging.event_outbox WHERE aggregate_id = ? AND event_type = 'transaction.created'",
		txRow.ID,
	).Scan(&outboxCount)
	require.NoError(t, err)
	assert.Equal(t, int64(1), outboxCount,
		"expected exactly 1 transaction.created outbox event")
}

// TestAcceptOffer_AltB_ProjectorDerivesLedgerEntries verifies that, after
// AcceptOffer creates a Transaction, calling ProjectInline on that transaction
// produces 2 LedgerEntry rows: one debit and one credit, both with account_type='agency'.
//
// This simulates what the async LedgerProjector does when it processes the
// outbox event — allowing us to assert correctness without running the full
// event bus pipeline.
func TestAcceptOffer_AltB_ProjectorDerivesLedgerEntries(t *testing.T) {
	salesDB := salesTestDB(t)
	db := salesGormDB(t, salesDB.DSN)
	salesPool, poolErr := database.NewPilotPgxPool(context.Background(), salesDB.DSN)
	require.NoError(t, poolErr)
	t.Cleanup(salesPool.Close)

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	listing := seedListing(t, db, salesPool, tenantID, userID)
	offer := seedOffer(t, db, salesPool, listing)

	// Build and call AcceptOffer (Alt-B path)
	offerRepo := salesRepos.NewSalesOfferRepository(salesPool)
	listingRepo := salesRepos.NewSalesListingRepository(salesPool)

	svc := salesSvc.NewSalesOfferService(offerRepo, listingRepo)
	svc.WithTransactionService(buildFinancialSvc(t, db, salesDB.DSN))

	_, err := svc.AcceptOffer(context.Background(), tenantID, offer.ID, userID)
	require.NoError(t, err)

	// Locate the created Transaction (id via SQL, then reload the full aggregate
	// via the pgx repo rather than a gorm struct-scan).
	var createdTxID sharedDomain.ID
	err = dbQueryRow(db,
		"SELECT id FROM financial.transactions WHERE source_id = ? LIMIT 1",
		offer.ID,
	).Scan(&createdTxID)
	require.NoError(t, err)
	require.NotEqual(t, sharedDomain.ID{}, createdTxID,
		"expected a transaction row for this offer")
	createdTx, err := financialRepos.NewTransactionRepository(salesPool).
		GetByID(database.ContextWithTenant(context.Background(), tenantID.String()), createdTxID)
	require.NoError(t, err)

	// Cleanup
	defer func() {
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id = ?", createdTx.ID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", createdTx.ID)
		dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", createdTx.ID)
	}()

	// Build LedgerProjector on the pilot pgx pool and call ProjectInlineOnTx to
	// materialise entries synchronously. The GORM ProjectInline path was removed
	// in the Phase B projector GORM-body deletion; the pgx OnTx twin is the sole
	// sync path. sales_commission is not resolved by resolveAccountIDs (default
	// branch → placeholder-id legs, no balance updates), so only the pgx ledger
	// tx-writer is exercised here.
	pool, err := database.NewPilotPgxPool(context.Background(), salesDB.DSN)
	require.NoError(t, err, "failed to open pilot pgx pool")
	defer pool.Close()

	ledgerRepo := financialRepos.NewLedgerRepository(pool)
	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(pool)
	renterAcctRepo := financialRepos.NewRenterAccountRepository(pool)
	agencyAcctRepo := financialRepos.NewAgencyAccountRepository(pool)
	inboxStore := inbox.NewInboxStorePgx(pool)
	projector := financialEvents.NewLedgerProjector(ledgerRepo, inboxStore, &noopLogger{})
	projector.WithPgxTxWriters(
		ledgerRepo.(*financialRepos.LedgerRepository),
		ownerAcctRepo.(*financialRepos.OwnerAccountRepository),
		renterAcctRepo.(*financialRepos.RenterAccountRepository),
		agencyAcctRepo.(*financialRepos.AgencyAccountRepository),
		financialRepos.NewVendorAccountRepository(pool).(*financialRepos.VendorAccountRepository),
	)
	projector.WithPilotPool(pool)

	err = database.RunInTenantTx(context.Background(), pool, tenantID.String(), "", func(txCtx context.Context, pgxTx pgx.Tx) error {
		return projector.ProjectInlineOnTx(txCtx, pgxTx, createdTx)
	})
	require.NoError(t, err, "ProjectInlineOnTx must succeed for sales_commission category")

	// --- Verify 2 LedgerEntry rows ---
	type ledgerEntryRow struct {
		AccountType   financialDomain.AccountType
		EntryType     financialDomain.LedgerEntryType
		TransactionID sharedDomain.ID
	}
	var entries []ledgerEntryRow
	entryRows, err := dbQuery(db,
		"SELECT account_type, entry_type, transaction_id FROM financial.ledger_entries WHERE transaction_id = ? ORDER BY leg_index ASC",
		createdTx.ID,
	)
	require.NoError(t, err)
	for entryRows.Next() {
		var e ledgerEntryRow
		require.NoError(t, entryRows.Scan(&e.AccountType, &e.EntryType, &e.TransactionID))
		entries = append(entries, e)
	}
	entryRows.Close()
	require.NoError(t, entryRows.Err())

	assert.Len(t, entries, 2, "expected exactly 2 ledger entries (cash-in + commission revenue)")
	for _, e := range entries {
		assert.Equal(t, financialDomain.AccountTypeAgency, e.AccountType,
			"both legs must target the agency account for sales_commission")
		assert.Equal(t, createdTx.ID, e.TransactionID,
			"ledger entry transaction_id must link back to the created transaction")
	}

	// Phase 3: sales commission is cash-in (+X) + commission revenue (+X) — BOTH
	// credits, in distinct buckets (cash / commission). The former shape posted a
	// debit + credit on the single agency account that self-cancelled to net 0
	// (revenue lost); the fix makes both legs credits so the revenue is retained.
	var debitCount, creditCount int
	for _, e := range entries {
		switch e.EntryType {
		case financialDomain.LedgerEntryTypeDebit:
			debitCount++
		case financialDomain.LedgerEntryTypeCredit:
			creditCount++
		}
	}
	assert.Equal(t, 0, debitCount, "Phase 3: no debit leg — sales commission no longer self-cancels")
	assert.Equal(t, 2, creditCount, "expected 2 credit legs (cash-in + commission revenue)")
}
