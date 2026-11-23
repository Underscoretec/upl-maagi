//go:build integration

package integration_tests

// Integration tests for TransactionService.CreateTransaction (Phase P2 Alt B).
//
// These tests require a running PostgreSQL instance with the MAAGI schema.
// Run with:
//
//	make test-integration
//
// or:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/...
//
// The DATABASE_URL environment variable overrides the default local DSN.

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// openTransactionTestDB returns the package-shared, fully-migrated testcontainer
// database provisioned by TestMain. All tests share one connection pool against
// one disposable container — never the local dev database (CI-safe).
func openTransactionTestDB(t *testing.T) *sql.DB {
	t.Helper()
	if sharedTestDB == nil {
		t.Fatal("sharedTestDB is nil — TestMain did not provision the testcontainer")
	}
	return sharedTestDB
}

// noopLogger implements sharedDomain.Logger with no output.
type noopLogger struct{}

func (l *noopLogger) Debug(msg string, fields ...sharedDomain.Field)        {}
func (l *noopLogger) Info(msg string, fields ...sharedDomain.Field)         {}
func (l *noopLogger) Warn(msg string, fields ...sharedDomain.Field)         {}
func (l *noopLogger) Error(msg string, fields ...sharedDomain.Field)        {}
func (l *noopLogger) Fatal(msg string, fields ...sharedDomain.Field)        {}
func (l *noopLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger { return l }

// capturingLogger records Warn messages so the empty-category default (which
// logs a WARN before the write) can be asserted in the integration harness —
// coverage ported from the retired unit test.
type capturingLogger struct {
	warns []string
}

func (l *capturingLogger) Debug(msg string, fields ...sharedDomain.Field) {}
func (l *capturingLogger) Info(msg string, fields ...sharedDomain.Field)  {}
func (l *capturingLogger) Warn(msg string, fields ...sharedDomain.Field) {
	l.warns = append(l.warns, msg)
}
func (l *capturingLogger) Error(msg string, fields ...sharedDomain.Field)        {}
func (l *capturingLogger) Fatal(msg string, fields ...sharedDomain.Field)        {}
func (l *capturingLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger { return l }

// noopEventBus implements sharedDomain.EventBus with no side-effects.
type noopEventBus struct{}

func (b *noopEventBus) Publish(_ context.Context, _ sharedDomain.DomainEvent) error { return nil }
func (b *noopEventBus) Subscribe(_ string, _ sharedDomain.EventHandler) error       { return nil }
func (b *noopEventBus) Close() error                                                { return nil }

func buildTransactionService(t *testing.T, db *sql.DB) *financialSvc.TransactionService {
	t.Helper()
	cfg := financialSvc.TransactionConfig{
		DefaultCommissionRate: 0,
		CommissionDueDays:     30,
		AutoApproveThreshold:  0,
		RequireApprovalAbove:  0,
		MaxCommissionRate:     100,
		EnableAutoCalculation: false,
	}
	return buildTransactionServiceWithConfig(t, db, cfg)
}

// buildTransactionServiceWithConfig builds a TransactionService wired for the
// pgx write path (Phase B — Bundle 5b-1): the concrete repo is built against
// sharedPilotPool and wired as the TransactionPgxWriter, and the service is
// given the same pool via WithPilotPool. The async CreateTransaction now runs
// its unit-of-work on pgx, so both are mandatory to reach a successful create.
func buildTransactionServiceWithConfig(t *testing.T, db *sql.DB, cfg financialSvc.TransactionConfig) *financialSvc.TransactionService {
	t.Helper()
	return buildTransactionServiceWithConfigAndLogger(t, db, cfg, &noopLogger{})
}

// buildTransactionServiceWithConfigAndLogger is the core wiring used by the two
// wrappers above; a custom logger lets tests assert log side-effects (e.g. the
// empty-category WARN).
func buildTransactionServiceWithConfigAndLogger(t *testing.T, db *sql.DB, cfg financialSvc.TransactionConfig, logger sharedDomain.Logger) *financialSvc.TransactionService {
	t.Helper()
	txRepo := financialRepos.NewTransactionRepository(sharedPilotPool)
	commRepo := financialRepos.NewCommissionRepository(sharedPilotPool)
	payRepo := financialRepos.NewPaymentRepository(sharedPilotPool)
	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)
	svc := financialSvc.NewTransactionService(txRepo, commRepo, payRepo, &noopEventBus{}, logger, cfg, outboxStore)
	writer, ok := txRepo.(financialSvc.TransactionPgxWriter)
	require.True(t, ok, "TransactionRepository must implement TransactionPgxWriter")
	svc.WithTransactionPgxWriter(writer).WithTxManager(database.NewPgxTxManager(sharedPilotPool))
	return svc
}

// TestCreateTransaction_CategoryAndSourceFields verifies that category, source_type,
// and source_id are persisted in financial.transactions.
func TestCreateTransaction_CategoryAndSourceFields(t *testing.T) {
	db := openTransactionTestDB(t)
	svc := buildTransactionService(t, db)

	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	sourceID := sharedDomain.NewID()

	req := financialSvc.CreateTransactionRequest{
		TransactionType: "owner_disbursement",
		Category:        financialDomain.CategoryOwnerPeriodPayout,
		Description:     "Integration test owner payout",
		Amount:          sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		ClientID:        sharedDomain.NewID(),
		ClientName:      "Integration Owner",
		AgentID:         sharedDomain.NewID(),
		AgentName:       "Integration Agent",
		PropertyID:      sharedDomain.NewID(),
		PropertyTitle:   "Integration Property",
		SourceType:      "import_job",
		SourceID:        &sourceID,
	}

	tx, err := svc.CreateTransaction(context.Background(), req, tenantID, createdBy)
	require.NoError(t, err)
	require.NotNil(t, tx)

	// Cleanup
	defer dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", tx.ID)
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", tx.ID)

	// 1. Verify transaction row has expected category + source fields
	var (
		gotID         string
		gotCategory   string
		gotSourceType string
		gotSourceID   *string
	)
	err = dbQueryRow(db, "SELECT id, category, source_type, source_id FROM financial.transactions WHERE id = ?", tx.ID).
		Scan(&gotID, &gotCategory, &gotSourceType, &gotSourceID)
	require.NoError(t, err)

	assert.Equal(t, string(financialDomain.CategoryOwnerPeriodPayout), gotCategory)
	assert.Equal(t, "import_job", gotSourceType)
	require.NotNil(t, gotSourceID)
	assert.Equal(t, sourceID.String(), *gotSourceID)

	// 2. Verify outbox event was committed in the same transaction
	var outboxCount int64
	err = dbQueryRow(db,
		"SELECT COUNT(*) FROM messaging.event_outbox WHERE aggregate_id = ? AND event_type = 'transaction.created'",
		tx.ID,
	).Scan(&outboxCount)
	require.NoError(t, err)
	assert.Equal(t, int64(1), outboxCount, "expected exactly 1 transaction.created outbox event")
}

// TestCreateTransaction_IdempotencyKey_NoDuplicate verifies that a second call
// with the same idempotency key returns the original row without a new insert
// and without a second outbox event.
func TestCreateTransaction_IdempotencyKey_NoDuplicate(t *testing.T) {
	db := openTransactionTestDB(t)
	svc := buildTransactionService(t, db)

	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	idemKey := "integration-test-key-" + sharedDomain.NewID().String()

	baseReq := financialSvc.CreateTransactionRequest{
		TransactionType: "owner_disbursement",
		Category:        financialDomain.CategoryOwnerPeriodPayout,
		Description:     "Idempotency integration test",
		Amount:          sharedDomain.Money{Amount: 80000, Currency: "XOF"},
		ClientID:        sharedDomain.NewID(),
		ClientName:      "Idem Owner",
		AgentID:         sharedDomain.NewID(),
		AgentName:       "Idem Agent",
		PropertyID:      sharedDomain.NewID(),
		PropertyTitle:   "Idem Property",
		IdempotencyKey:  idemKey,
	}

	// First call
	tx1, err := svc.CreateTransaction(context.Background(), baseReq, tenantID, createdBy)
	require.NoError(t, err)
	require.NotNil(t, tx1)
	defer dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", tx1.ID)
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", tx1.ID)

	// Second call with same idempotency key
	tx2, err := svc.CreateTransaction(context.Background(), baseReq, tenantID, createdBy)
	require.NoError(t, err)
	require.NotNil(t, tx2)

	// Same row must be returned
	assert.Equal(t, tx1.ID, tx2.ID, "second call should return the same transaction ID")

	// Exactly 1 row in financial.transactions with this idempotency key
	var txCount int64
	err = dbQueryRow(db,
		"SELECT COUNT(*) FROM financial.transactions WHERE tenant_id = ? AND idempotency_key = ?",
		tenantID, idemKey,
	).Scan(&txCount)
	require.NoError(t, err)
	assert.Equal(t, int64(1), txCount, "expected exactly 1 row for idempotency key")

	// Exactly 1 outbox event (no duplicate on retry)
	var outboxCount int64
	err = dbQueryRow(db,
		"SELECT COUNT(*) FROM messaging.event_outbox WHERE aggregate_id = ?",
		tx1.ID,
	).Scan(&outboxCount)
	require.NoError(t, err)
	assert.Equal(t, int64(1), outboxCount, "expected exactly 1 outbox event — no duplicate on retry")
}

// seedInvoiceForTransaction persists a minimal invoice and returns its ID, so a
// transaction can satisfy the transactions_invoice_id_fkey FK.
func seedInvoiceForTransaction(t *testing.T, db *sql.DB, tenantID, by sharedDomain.ID) sharedDomain.ID {
	t.Helper()
	// No line items: invoice_items.created_by carries an FK to identity.users
	// and we only need the invoice row to exist to satisfy the transaction FK.
	inv := financialDomain.NewInvoice(
		sharedDomain.NewID(), tenantID, by, "Seed Client", "Seed invoice",
		time.Now().UTC().AddDate(0, 0, 30), "XOF", financialDomain.InvoiceTypeRental,
	)
	require.NoError(t, financialRepos.NewInvoiceRepository(sharedPilotPool).Create(context.Background(), inv))
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.invoices WHERE id = ?", inv.ID) })
	return inv.ID
}

// seedPaymentForTransaction persists a minimal payment and returns its ID, so a
// transaction can satisfy the transactions_payment_id_fkey FK.
func seedPaymentForTransaction(t *testing.T, db *sql.DB, tenantID, by sharedDomain.ID) sharedDomain.ID {
	t.Helper()
	pay := financialDomain.NewPayment(
		sharedDomain.Money{Amount: 1000, Currency: "XOF"}, "Seed payment",
		by, by, tenantID,
		financialDomain.PaymentMethodOrangeMoney, "orange_money", financialDomain.PaymentTypeOther,
	)
	require.NoError(t, financialRepos.NewPaymentRepository(sharedPilotPool).Create(context.Background(), pay))
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.payments WHERE id = ?", pay.ID) })
	return pay.ID
}

// TestCreateTransaction_PgxFlip_PreservesWideFields is the regression guard for
// Bundle 5b-1: it proves the async CreateTransaction path still persists the
// WIDER field set it builds (InvoiceID, PaymentID, backdated TransactionDate /
// EffectiveDate, Tags, Metadata, Source) AND applies the DefaultCommissionRate
// fallback after the write tail was flipped from GORM to pgx. A prior attempt
// that delegated to the sync-shaped CreateTransactionOnTx silently dropped
// these — the import Alt-B PostInstallment path depends on the backdated date
// and metadata reaching the projector, so this asserts them at the DB row.
func TestCreateTransaction_PgxFlip_PreservesWideFields(t *testing.T) {
	db := openTransactionTestDB(t)

	const defaultCommissionRate = 7.5
	cfg := financialSvc.TransactionConfig{
		DefaultCommissionRate: defaultCommissionRate,
		CommissionDueDays:     30,
		AutoApproveThreshold:  0,
		RequireApprovalAbove:  0,
		MaxCommissionRate:     100,
		EnableAutoCalculation: false,
	}
	svc := buildTransactionServiceWithConfig(t, db, cfg)

	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	// financial.transactions.invoice_id / payment_id carry real FK constraints
	// (transactions_invoice_id_fkey / transactions_payment_id_fkey), so seed a
	// real invoice and payment and reference them — the async path sets these
	// relational fields and we assert they survive the pgx flip.
	invoiceID := seedInvoiceForTransaction(t, db, tenantID, createdBy)
	paymentID := seedPaymentForTransaction(t, db, tenantID, createdBy)

	// Backdated dates — NOT time.Now() — so we can prove the async-only override
	// survived rather than being reset to the NewTransaction default of "now".
	backdated := time.Now().UTC().AddDate(0, 0, -60)
	tags := []string{"import", "alt-b"}
	metadata := map[string]interface{}{
		"amount_due":     "1000",
		"payment_method": "cash",
	}
	amount := int64(200000)

	req := financialSvc.CreateTransactionRequest{
		TransactionType: "owner_disbursement",
		Category:        financialDomain.CategoryOwnerPeriodPayout,
		Description:     "Wide-field pgx-flip regression",
		Amount:          sharedDomain.Money{Amount: amount, Currency: "XOF"},
		ClientID:        sharedDomain.NewID(),
		ClientName:      "Wide Owner",
		AgentID:         sharedDomain.NewID(),
		AgentName:       "Wide Agent",
		PropertyID:      sharedDomain.NewID(),
		PropertyTitle:   "Wide Property",
		InvoiceID:       &invoiceID,
		PaymentID:       &paymentID,
		TransactionDate: &backdated,
		EffectiveDate:   &backdated,
		Tags:            tags,
		Metadata:        metadata,
		Source:          "import",
		CommissionRate:  0, // exercise the DefaultCommissionRate fallback
	}

	created, err := svc.CreateTransaction(context.Background(), req, tenantID, createdBy)
	require.NoError(t, err)
	require.NotNil(t, created)
	defer dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", created.ID)
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", created.ID)

	// Read the row back FROM THE DB via the sqlc reader (fresh repo over the
	// pilot pool), tenant-scoped through ctx — proving persistence, not just the
	// in-memory aggregate.
	readRepo := financialRepos.NewTransactionRepository(sharedPilotPool)
	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := readRepo.GetByID(readCtx, created.ID)
	require.NoError(t, err)
	require.NotNil(t, row)

	// transaction_date is a DATE column (day-precision) — compare the calendar day.
	assert.Equal(t, backdated.Format("2006-01-02"), row.TransactionDate.UTC().Format("2006-01-02"),
		"transaction_date must be the backdated value, not now()")
	assert.NotEqual(t, time.Now().UTC().Format("2006-01-02"), row.TransactionDate.UTC().Format("2006-01-02"),
		"transaction_date must not have been reset to today")

	// effective_date is timestamptz — compare within a small tolerance.
	assert.WithinDuration(t, backdated, row.EffectiveDate.UTC(), time.Second,
		"effective_date must be the backdated value")

	// metadata must contain the keys we set.
	var gotMeta map[string]interface{}
	require.NoError(t, json.Unmarshal(row.Metadata, &gotMeta))
	assert.Equal(t, "1000", gotMeta["amount_due"])
	assert.Equal(t, "cash", gotMeta["payment_method"])

	// source / tags / relational fields.
	assert.Equal(t, "import", row.Source)
	assert.Equal(t, tags, row.Tags)
	require.NotNil(t, row.InvoiceID)
	assert.Equal(t, invoiceID, *row.InvoiceID)
	require.NotNil(t, row.PaymentID)
	assert.Equal(t, paymentID, *row.PaymentID)

	// DefaultCommissionRate fallback ran (request sent 0).
	assert.Equal(t, defaultCommissionRate, row.CommissionRate,
		"commission_rate must fall back to config.DefaultCommissionRate when request rate is 0")
	expectedCommission := int64(float64(amount) * defaultCommissionRate / 100)
	assert.Equal(t, expectedCommission, row.CommissionAmount.Amount,
		"commission_amount must be round(amount × DefaultCommissionRate / 100)")
	assert.Equal(t, "XOF", row.CommissionAmount.Currency)
}

// TestCreateTransaction_ComputesTaxNetAndCommission ports the main create-path
// unit test (retired after the pgx flip): explicit commission rate persisted,
// tax/net amounts computed, and source persisted — asserted on the persisted
// row rather than the in-memory aggregate.
func TestCreateTransaction_ComputesTaxNetAndCommission(t *testing.T) {
	db := openTransactionTestDB(t)
	svc := buildTransactionService(t, db)

	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	const (
		amount         = int64(150000)
		commissionRate = 7.5
		taxRate        = 10.0
	)

	req := financialSvc.CreateTransactionRequest{
		TransactionType: "property_sale",
		Category:        financialDomain.CategorySalesCommission,
		Description:     "Property sale transaction",
		Amount:          sharedDomain.Money{Amount: amount, Currency: "XOF"},
		ClientID:        sharedDomain.NewID(),
		ClientName:      "John Doe",
		AgentID:         sharedDomain.NewID(),
		AgentName:       "Jane Agent",
		PropertyID:      sharedDomain.NewID(),
		PropertyTitle:   "Test Property",
		CommissionRate:  commissionRate,
		TaxRate:         taxRate,
		Notes:           "Test transaction",
		Tags:            []string{"sale", "residential"},
		Source:          "api",
	}

	created, err := svc.CreateTransaction(context.Background(), req, tenantID, createdBy)
	require.NoError(t, err)
	require.NotNil(t, created)
	defer dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", created.ID)
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", created.ID)

	readRepo := financialRepos.NewTransactionRepository(sharedPilotPool)
	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := readRepo.GetByID(readCtx, created.ID)
	require.NoError(t, err)
	require.NotNil(t, row)

	assert.Equal(t, "property_sale", row.TransactionType)
	assert.Equal(t, amount, row.Amount.Amount)
	assert.Equal(t, commissionRate, row.CommissionRate)
	expectedCommission := int64(float64(amount) * commissionRate / 100)
	assert.Equal(t, expectedCommission, row.CommissionAmount.Amount)
	assert.Equal(t, taxRate, row.TaxRate)
	expectedTax := int64(float64(amount) * taxRate / 100)
	assert.Equal(t, expectedTax, row.TaxAmount.Amount)
	assert.Equal(t, amount-expectedTax, row.NetAmount.Amount)
	assert.Equal(t, "api", row.Source)
}

// TestCreateTransaction_EmptyCategory_DefaultsToUnknown ports the retired unit
// test: an omitted category defaults to CategoryUnknown (persisted) and a WARN
// is logged.
func TestCreateTransaction_EmptyCategory_DefaultsToUnknown(t *testing.T) {
	db := openTransactionTestDB(t)
	cfg := financialSvc.TransactionConfig{
		DefaultCommissionRate: 0,
		CommissionDueDays:     30,
		AutoApproveThreshold:  0,
		RequireApprovalAbove:  0,
		MaxCommissionRate:     100,
		EnableAutoCalculation: false,
	}
	logger := &capturingLogger{}
	svc := buildTransactionServiceWithConfigAndLogger(t, db, cfg, logger)

	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	req := financialSvc.CreateTransactionRequest{
		TransactionType: "property_sale",
		// Category intentionally omitted.
		Description:   "Sale without category",
		Amount:        sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		ClientID:      sharedDomain.NewID(),
		ClientName:    "Client C",
		AgentID:       sharedDomain.NewID(),
		AgentName:     "Agent D",
		PropertyID:    sharedDomain.NewID(),
		PropertyTitle: "Property Y",
	}

	created, err := svc.CreateTransaction(context.Background(), req, tenantID, createdBy)
	require.NoError(t, err)
	require.NotNil(t, created)
	defer dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", created.ID)
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", created.ID)

	readRepo := financialRepos.NewTransactionRepository(sharedPilotPool)
	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := readRepo.GetByID(readCtx, created.ID)
	require.NoError(t, err)
	require.Equal(t, financialDomain.CategoryUnknown, row.Category)
	assert.NotEmpty(t, logger.warns, "expected a WARN log for the missing category")
}
