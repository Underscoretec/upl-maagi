package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	sharedEvents "maagi/internal/shared/events"
)

// fakeFirstInvoiceOutbox is an in-memory FirstInvoiceOutbox for unit tests —
// records what would be saved to the transactional outbox. Shared with the
// opening-balance generator tests (which still run the GORM write path).
type fakeFirstInvoiceOutbox struct {
	saved []sharedDomain.DomainEvent
	err   error
}

func (f *fakeFirstInvoiceOutbox) SaveEventCtx(_ context.Context, event sharedDomain.DomainEvent) error {
	if f.err != nil {
		return f.err
	}
	f.saved = append(f.saved, event)
	return nil
}

// The First Invoice persist path is pgx-only (Phase 0 — §5.5a); its persist +
// idempotency + outbox behaviour is covered by the real-Postgres suites
// (internal/shared/integration_tests/sqlc_pilot/first_invoice_generator_pgx_test.go
// and the activation end-to-end integration test). These unit tests cover the
// DB-free composition (buildFirstInvoice) and the invoice.created event shape
// (BuildInvoiceCreatedEvent) — the pure logic the pgx write path builds on.

// A CIV residential<500k Enregistrement-track composition (Scenario 1, minus
// stamp which needs feecalc extension): deposit 2 + prepaid 2 + agency (100%) +
// application (fixed) + registration (fixed 25k). rent 200,000.
func sampleFirstInvoiceInput() GenerateFirstInvoiceInput {
	tenantID := sharedDomain.NewID()
	return GenerateFirstInvoiceInput{
		TenantID:      tenantID,
		By:            sharedDomain.NewID(),
		LeaseID:       sharedDomain.NewID(),
		ClientID:      sharedDomain.NewID(),
		ClientName:    "Jean Dupont",
		ClientEmail:   "jean@example.com",
		Currency:      "XOF",
		Country:       "CI",
		LeaseType:     "residential",
		MonthlyRent:   sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"),
		DepositMonths: 2,
		PrepaidMonths: 2,
		Fees: []domain.FeeSpec{
			{Code: "agency_fee", Kind: domain.LineKindFee, CalcKind: domain.CalcKindPercentOfMonthlyRent, RateBP: 10_000, Description: "Frais d'agence", DisplayOrder: 300},
			{Code: "application_fee", Kind: domain.LineKindFee, CalcKind: domain.CalcKindFixed, FixedAmount: 10_000, Description: "Frais de dossier", DisplayOrder: 300},
			{Code: "registration_fee", Kind: domain.LineKindFee, CalcKind: domain.CalcKindFixed, FixedAmount: 25_000, Description: "Enregistrement (fixe)", DisplayOrder: 300},
		},
		PeriodStart: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
		DueDate:     time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
	}
}

func TestBuildFirstInvoice_BuildsIssuedInvoice(t *testing.T) {
	in := sampleFirstInvoiceInput()

	inv, err := buildFirstInvoice(in)
	require.NoError(t, err)
	require.NotNil(t, inv)

	assert.Equal(t, domain.BillingRoleFirst, inv.BillingRole)
	assert.Equal(t, domain.InvoiceStatusSent, inv.Status) // issued (dunnable receivable)
	assert.Equal(t, domain.InvoiceTypeRental, inv.Type)
	require.NotNil(t, inv.LeaseID)
	assert.Equal(t, in.LeaseID, *inv.LeaseID)
	assert.Equal(t, "CI", inv.Country)
	assert.Equal(t, "residential", inv.LeaseType)
	require.NotNil(t, inv.PeriodStart)
	assert.Equal(t, in.ClientID, inv.ClientID)

	// deposit(400k) + prepaid(400k) + agency(200k) + application(10k) + registration(25k) = 1,035,000
	assert.Equal(t, int64(1_035_000), inv.TotalAmount.Amount)
	assert.Len(t, inv.Items, 5) // deposit + prepaid + 3 fees
}

func TestBuildFirstInvoice_DepositAndPrepaidLines(t *testing.T) {
	inv, err := buildFirstInvoice(sampleFirstInvoiceInput())
	require.NoError(t, err)

	byCode := map[string]domain.InvoiceItem{}
	for _, it := range inv.Items {
		byCode[it.Code] = it
	}
	require.Contains(t, byCode, "security_deposit")
	require.Contains(t, byCode, "prepaid_rent")
	assert.Equal(t, domain.LineKindDeposit, byCode["security_deposit"].Kind)
	assert.Equal(t, int64(400_000), byCode["security_deposit"].TotalPrice.Amount) // 2 × 200,000
	assert.Equal(t, domain.LineKindPrepaidRent, byCode["prepaid_rent"].Kind)
	assert.Equal(t, int64(400_000), byCode["prepaid_rent"].TotalPrice.Amount)
	// fee provenance carried
	assert.Equal(t, domain.CalcKindPercentOfMonthlyRent, byCode["agency_fee"].CalcKind)
	assert.Equal(t, int64(200_000), byCode["agency_fee"].TotalPrice.Amount) // 100% of rent
}

// ─── Phase 2 — buildFirstInvoiceDraft (prospect-to-renter migration) ──────────
// The create_lease draft shares buildFirstInvoice's composition but must NOT
// be issued (status stays draft) — this is what makes GenerateDraft
// ledger-neutral: InvoiceLedgerPostingHandler only reacts to invoice.created,
// which is only emitted once the invoice is later issued (IssueFirstInvoice).

func TestBuildFirstInvoiceDraft_StaysDraft(t *testing.T) {
	in := sampleFirstInvoiceInput()

	inv, err := buildFirstInvoiceDraft(in)
	require.NoError(t, err)
	require.NotNil(t, inv)

	assert.Equal(t, domain.InvoiceStatusDraft, inv.Status, "the create_lease draft must NOT be issued")
	assert.Nil(t, inv.SentDate, "an unissued draft has no sent date")
	assert.Equal(t, domain.BillingRoleFirst, inv.BillingRole)
	require.NotNil(t, inv.LeaseID)
	assert.Equal(t, in.LeaseID, *inv.LeaseID)

	// Same composition as the issued variant: deposit(400k) + prepaid(400k) +
	// agency(200k) + application(10k) + registration(25k) = 1,035,000.
	assert.Equal(t, int64(1_035_000), inv.TotalAmount.Amount)
	assert.Len(t, inv.Items, 5)
}

func TestBuildFirstInvoiceDraft_ThenSend_MatchesBuildFirstInvoice(t *testing.T) {
	in := sampleFirstInvoiceInput()

	draft, err := buildFirstInvoiceDraft(in)
	require.NoError(t, err)
	require.Equal(t, domain.InvoiceStatusDraft, draft.Status)

	// IssueFirstInvoice's core transition: draft -> sent via the SAME Send()
	// call buildFirstInvoice makes internally.
	require.NoError(t, draft.Send(in.DueDate, in.ClientEmail, in.By))
	assert.Equal(t, domain.InvoiceStatusSent, draft.Status)
	require.NotNil(t, draft.SentDate)

	issued, err := buildFirstInvoice(in)
	require.NoError(t, err)
	assert.Equal(t, issued.Status, draft.Status)
	assert.Equal(t, issued.TotalAmount.Amount, draft.TotalAmount.Amount)
}

// The invoice.created event emitted for an activation invoice: not auto-sent,
// but PDF-rendered like every other invoice. (The generator emits this via the
// outbox on the same pgx tx as the write — covered end-to-end by the pgx +
// activation integration suites; here we pin the event SHAPE.)
func TestBuildFirstInvoice_InvoiceCreatedEventShape(t *testing.T) {
	in := sampleFirstInvoiceInput()
	inv, err := buildFirstInvoice(in)
	require.NoError(t, err)

	evt := BuildInvoiceCreatedEvent(inv, false)

	assert.Equal(t, inv.ID, evt.InvoiceID)
	assert.Equal(t, inv.InvoiceNumber, evt.InvoiceNumber)
	assert.Equal(t, in.TenantID, evt.TenantID)
	assert.Equal(t, inv.TotalAmount.Amount, evt.Amount)
	assert.Equal(t, inv.Currency, evt.Currency)
	assert.Equal(t, in.DueDate, evt.DueDate)
	assert.False(t, evt.AutoSend, "first invoices are not auto-sent")
	assert.True(t, evt.AutoGeneratePDF, "activation invoices must get a PDF like every other invoice")

	// Sanity: the type assertion the handler relies on holds.
	var _ *sharedEvents.InvoiceCreatedEvent = evt
}
