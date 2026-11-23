//go:build integration

package integration_tests

// First-Invoice activation-path outbox emission (closes the activation-path
// gap: FirstInvoiceGenerator.Generate previously persisted the invoice via a
// direct repo write and emitted no event, so activation invoices got neither
// a G4 renter-AR ledger charge nor a PDF). These tests exercise the real
// Postgres-backed path: Generate -> invoice row + an "invoice.created" row in
// messaging.event_outbox, committed atomically in the same transaction.
//
// Run with:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run FirstInvoiceGeneratorOutbox

import (
	"context"
	"database/sql"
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

// buildFirstInvoiceGenerator wires a real, DB-backed FirstInvoiceGenerator:
// the real InvoiceRepository (satisfies FirstInvoiceStore), the real
// OutboxStore (satisfies FirstInvoiceOutbox via SaveEventCtx), and the same
// dbTransactor adapter the G4 tests use so both the invoice write and the
// outbox row share the ambient RunInTransaction tx.
func buildFirstInvoiceGenerator(t *testing.T, db *sql.DB, wireOutbox bool) (*financialSvc.FirstInvoiceGenerator, *outbox.OutboxStore) {
	t.Helper()
	invoiceRepo := financialRepos.NewInvoiceRepository(sharedPilotPool)
	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)

	gen := financialSvc.NewFirstInvoiceGenerator(invoiceRepo).
		WithNumberer(financialSvc.NewInvoiceNumberer()).
		WithSQLCPilot(database.NewPgxTxManager(sharedPilotPool), invoiceRepo.(financialSvc.FirstInvoicePgxWriter))
	if wireOutbox {
		gen = gen.WithOutbox(outboxStore)
	}
	return gen, outboxStore
}

func sampleFirstInvoiceGenInput(tenantID, clientID, leaseID, by sharedDomain.ID) financialSvc.GenerateFirstInvoiceInput {
	period := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	return financialSvc.GenerateFirstInvoiceInput{
		TenantID:      tenantID,
		By:            by,
		LeaseID:       leaseID,
		ClientID:      clientID,
		ClientName:    "Jean Dupont",
		ClientEmail:   "jean@example.com",
		Currency:      "XOF",
		Country:       "CI",
		LeaseType:     "residential",
		MonthlyRent:   sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"),
		DepositMonths: 2,
		PrepaidMonths: 1,
		PeriodStart:   period,
		DueDate:       period,
	}
}

func countOutboxRowsForAggregate(t *testing.T, db *sql.DB, aggregateID sharedDomain.ID, eventType string) int64 {
	t.Helper()
	var count int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM messaging.event_outbox WHERE aggregate_id = ? AND event_type = ?`,
		aggregateID.String(), eventType,
	).Scan(&count))
	return count
}

// TestFirstInvoiceGeneratorOutbox_EmitsInvoiceCreatedRow: Generate persists
// the invoice AND a committed "invoice.created" outbox row for it, in the
// same transaction — the row the G4 InvoiceLedgerPostingHandler and the PDF
// InvoicePDFEventHandler subscribe to.
func TestFirstInvoiceGeneratorOutbox_EmitsInvoiceCreatedRow(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID) // financial.invoice_items.created_by FKs identity.users

	gen, _ := buildFirstInvoiceGenerator(t, db, true)
	in := sampleFirstInvoiceGenInput(tenantID, clientID, leaseID, actorID)

	inv, err := gen.Generate(context.Background(), in)
	require.NoError(t, err)
	require.NotNil(t, inv)
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.invoices WHERE id = ?", inv.ID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", inv.ID.String())
	})

	// The invoice itself is committed.
	var billingRole string
	require.NoError(t, dbQueryRow(db, "SELECT billing_role FROM financial.invoices WHERE id = ?", inv.ID).Scan(&billingRole))
	assert.Equal(t, string(financialDomain.BillingRoleFirst), billingRole)

	// Exactly one committed invoice.created outbox row for this invoice.
	count := countOutboxRowsForAggregate(t, db, inv.ID, "invoice.created")
	assert.Equal(t, int64(1), count, "invoice.created must be saved to the outbox in the same tx as the invoice")

	var payload string
	require.NoError(t, dbQueryRow(db,
		`SELECT payload::text FROM messaging.event_outbox WHERE aggregate_id = ? AND event_type = ?`,
		inv.ID.String(), "invoice.created",
	).Scan(&payload))
	assert.Contains(t, payload, inv.InvoiceNumber)
	assert.Contains(t, payload, `"auto_send": false`)
	assert.Contains(t, payload, `"auto_generate_pdf": true`)
}

// TestFirstInvoiceGeneratorOutbox_Idempotent_NoOutboxRow: the idempotent skip
// path (a First Invoice already exists for this lease+period) must persist no
// second invoice and save no outbox row.
func TestFirstInvoiceGeneratorOutbox_Idempotent_NoOutboxRow(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)

	gen, _ := buildFirstInvoiceGenerator(t, db, true)
	in := sampleFirstInvoiceGenInput(tenantID, clientID, leaseID, actorID)

	first, err := gen.Generate(context.Background(), in)
	require.NoError(t, err)
	require.NotNil(t, first)
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.invoices WHERE id = ?", first.ID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", first.ID.String())
	})

	// Second call for the same (lease, first, period) is the idempotent skip.
	second, err := gen.Generate(context.Background(), in)
	require.NoError(t, err)
	assert.Nil(t, second)

	var invoiceCount int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.invoices WHERE lease_id = ? AND billing_role = ?`,
		leaseID.String(), financialDomain.BillingRoleFirst,
	).Scan(&invoiceCount))
	assert.Equal(t, int64(1), invoiceCount, "idempotent skip must not create a second invoice")

	count := countOutboxRowsForAggregate(t, db, first.ID, "invoice.created")
	assert.Equal(t, int64(1), count, "idempotent skip must not save a second outbox row")
}

// TestFirstInvoiceGeneratorOutbox_NoOutboxWired_NoRow: back-compat — when the
// generator has no outbox wired, the invoice is still persisted and no
// messaging.event_outbox row appears for it.
func TestFirstInvoiceGeneratorOutbox_NoOutboxWired_NoRow(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)

	gen, _ := buildFirstInvoiceGenerator(t, db, false) // no WithOutbox
	in := sampleFirstInvoiceGenInput(tenantID, clientID, leaseID, actorID)

	inv, err := gen.Generate(context.Background(), in)
	require.NoError(t, err)
	require.NotNil(t, inv)
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.invoices WHERE id = ?", inv.ID)
	})

	count := countOutboxRowsForAggregate(t, db, inv.ID, "invoice.created")
	assert.Equal(t, int64(0), count, "no outbox wired means no emission")
}

// ─── Phase 2 — GenerateDraft / IssueFirstInvoice (prospect-to-renter migration) ──
//
// GenerateDraft (create_lease) must persist a DRAFT invoice and emit NOTHING —
// no invoice.created row, so InvoiceLedgerPostingHandler never fires and the
// draft posts nothing to the ledger. IssueFirstInvoice (sign) must then find
// that SAME invoice, flip it to sent, and emit invoice.created exactly once —
// the single moment the renter-AR charge posts, unchanged from the pre-
// Phase-2 Generate-at-sign timing.

// TestFirstInvoiceGeneratorOutbox_GenerateDraft_NoOutboxRow: GenerateDraft
// persists a billing_role=first invoice with status='draft' and saves NO
// outbox row at all — the ledger-neutral guarantee.
func TestFirstInvoiceGeneratorOutbox_GenerateDraft_NoOutboxRow(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)

	gen, _ := buildFirstInvoiceGenerator(t, db, true)
	in := sampleFirstInvoiceGenInput(tenantID, clientID, leaseID, actorID)

	inv, err := gen.GenerateDraft(context.Background(), in)
	require.NoError(t, err)
	require.NotNil(t, inv)
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.invoices WHERE id = ?", inv.ID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", inv.ID.String())
	})

	var status string
	require.NoError(t, dbQueryRow(db, "SELECT status FROM financial.invoices WHERE id = ?", inv.ID).Scan(&status))
	assert.Equal(t, string(financialDomain.InvoiceStatusDraft), status, "GenerateDraft must leave the invoice in draft status")

	count := countOutboxRowsForAggregate(t, db, inv.ID, "invoice.created")
	assert.Equal(t, int64(0), count, "a draft must emit NO invoice.created — this is what makes it ledger-neutral")
}

// TestFirstInvoiceGeneratorOutbox_IssueFirstInvoice_IssuesExistingDraft:
// IssueFirstInvoice finds the draft GenerateDraft created, flips it to sent,
// and emits exactly one invoice.created row for the SAME invoice id (no
// second invoice created).
func TestFirstInvoiceGeneratorOutbox_IssueFirstInvoice_IssuesExistingDraft(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)

	gen, _ := buildFirstInvoiceGenerator(t, db, true)
	in := sampleFirstInvoiceGenInput(tenantID, clientID, leaseID, actorID)

	draft, err := gen.GenerateDraft(context.Background(), in)
	require.NoError(t, err)
	require.NotNil(t, draft)
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.invoices WHERE id = ?", draft.ID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", draft.ID.String())
	})
	// Sanity: no event yet from the draft step.
	require.Equal(t, int64(0), countOutboxRowsForAggregate(t, db, draft.ID, "invoice.created"))

	issued, err := gen.IssueFirstInvoice(context.Background(), in)
	require.NoError(t, err)
	require.NotNil(t, issued)
	assert.Equal(t, draft.ID, issued.ID, "IssueFirstInvoice must issue the SAME invoice the draft created, not a new one")

	var status string
	require.NoError(t, dbQueryRow(db, "SELECT status FROM financial.invoices WHERE id = ?", issued.ID).Scan(&status))
	assert.Equal(t, string(financialDomain.InvoiceStatusSent), status, "issuing must flip draft -> sent")

	var invoiceCount int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.invoices WHERE lease_id = ? AND billing_role = ?`,
		leaseID.String(), financialDomain.BillingRoleFirst,
	).Scan(&invoiceCount))
	assert.Equal(t, int64(1), invoiceCount, "issuing the draft must never create a second invoice")

	count := countOutboxRowsForAggregate(t, db, issued.ID, "invoice.created")
	assert.Equal(t, int64(1), count, "issuing must emit exactly one invoice.created — the charge-posting trigger")
}

// TestFirstInvoiceGeneratorOutbox_IssueFirstInvoice_IdempotentWhenAlreadySent
// proves a second IssueFirstInvoice call (re-entrant sign, or the redundant
// on-activation safety net) is a clean no-op: no second invoice, no second
// outbox row.
func TestFirstInvoiceGeneratorOutbox_IssueFirstInvoice_IdempotentWhenAlreadySent(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)

	gen, _ := buildFirstInvoiceGenerator(t, db, true)
	in := sampleFirstInvoiceGenInput(tenantID, clientID, leaseID, actorID)

	_, err := gen.GenerateDraft(context.Background(), in)
	require.NoError(t, err)

	first, err := gen.IssueFirstInvoice(context.Background(), in)
	require.NoError(t, err)
	require.NotNil(t, first)
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.invoices WHERE id = ?", first.ID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", first.ID.String())
	})

	second, err := gen.IssueFirstInvoice(context.Background(), in)
	require.NoError(t, err)
	require.NotNil(t, second)
	assert.Equal(t, first.ID, second.ID)

	count := countOutboxRowsForAggregate(t, db, first.ID, "invoice.created")
	assert.Equal(t, int64(1), count, "re-issuing an already-sent invoice must not emit a second invoice.created")
}

// TestFirstInvoiceGeneratorOutbox_IssueFirstInvoice_FallsBackWhenNoDraft
// proves the grandfathered-lease / importer-path fallback: when no draft was
// ever created for the lease, IssueFirstInvoice behaves exactly like Generate
// (create + issue + emit in one step).
func TestFirstInvoiceGeneratorOutbox_IssueFirstInvoice_FallsBackWhenNoDraft(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)

	gen, _ := buildFirstInvoiceGenerator(t, db, true)
	in := sampleFirstInvoiceGenInput(tenantID, clientID, leaseID, actorID)

	inv, err := gen.IssueFirstInvoice(context.Background(), in) // no prior GenerateDraft call
	require.NoError(t, err)
	require.NotNil(t, inv, "no draft exists -> must fall back to create+issue+emit")
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.invoices WHERE id = ?", inv.ID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", inv.ID.String())
	})

	var status string
	require.NoError(t, dbQueryRow(db, "SELECT status FROM financial.invoices WHERE id = ?", inv.ID).Scan(&status))
	assert.Equal(t, string(financialDomain.InvoiceStatusSent), status)

	count := countOutboxRowsForAggregate(t, db, inv.ID, "invoice.created")
	assert.Equal(t, int64(1), count, "the fallback path must still emit invoice.created")
}
