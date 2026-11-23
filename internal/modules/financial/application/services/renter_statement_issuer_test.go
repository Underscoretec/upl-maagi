package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// These unit tests cover the two things the issuer does WITHOUT a database: the
// pre-dispatch guards in IssueForInvoice (flag off, schedule-mode, opening
// balance, no lease — all of which return before any write), and the pure
// arrears composition in gatherStatement. The atomic write itself (idempotency
// probe + gap-free number reservation + persist) runs on ONE pgx transaction and
// is covered end-to-end by the sqlc_pilot renter-statement write integration
// tests (happy-path, idempotent redelivery, rollback). There is no GORM write
// path to unit-test any more (Phase 0 — §5.5a).

// --- fakes -----------------------------------------------------------------

// stmtFakeInvoiceRepo overrides only GetByID (the sole method the issuer uses).
type stmtFakeInvoiceRepo struct {
	domain.InvoiceRepository
	inv *domain.Invoice
}

func (f *stmtFakeInvoiceRepo) GetByID(context.Context, sharedDomain.ID) (*domain.Invoice, error) {
	return f.inv, nil
}

// stmtFakeAccountRepo overrides the two lookups the issuer uses.
type stmtFakeAccountRepo struct {
	domain.RenterAccountRepository
	account *domain.RenterAccount
}

func (f *stmtFakeAccountRepo) GetByLeaseID(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.RenterAccount, error) {
	return f.account, nil
}
func (f *stmtFakeAccountRepo) GetByRenterID(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.RenterAccount, error) {
	return f.account, nil
}

type stmtFakeOpenReader struct{ lines []OpenInvoiceLine }

func (f stmtFakeOpenReader) OpenInvoicesForLeaseBefore(context.Context, sharedDomain.ID, sharedDomain.ID, time.Time) ([]OpenInvoiceLine, error) {
	return f.lines, nil
}

// --- helpers ---------------------------------------------------------------

func stmtTestInvoice() *domain.Invoice {
	leaseID := sharedDomain.NewID()
	period := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	inv := domain.NewInvoice(
		sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		"Renter", "Loyer août", period.AddDate(0, 0, 10), "XOF", domain.InvoiceTypeRental,
	)
	inv.LeaseID = &leaseID
	inv.PeriodStart = &period
	inv.TotalAmount = sharedDomain.Money{Amount: 100000, Currency: "XOF"}
	return inv
}

// stmtIssuer builds an issuer with NO pilot pool/writer wired. That is
// deliberate: every test here exercises a path that returns before the pgx write
// (a guard) or calls gatherStatement directly. If a guard ever regressed and let
// execution fall through to issueOnPgxTx, the nil pool would panic — so a passing
// guard test also proves the early-return actually fired.
func stmtIssuer(inv *domain.Invoice, acct *domain.RenterAccount, open []OpenInvoiceLine, enabled bool) *RenterStatementIssuer {
	numberer := NewStatementNumberer().
		WithClientCodeResolver(fakeCodeResolver{code: "R-1"})
	return NewRenterStatementIssuer(
		&stmtFakeInvoiceRepo{inv: inv},
		&stmtFakeAccountRepo{account: acct},
		stmtFakeOpenReader{lines: open},
		numberer,
		func() bool { return enabled },
		nil,
	)
}

func invoiceModeAccount() *domain.RenterAccount {
	return &domain.RenterAccount{BillingMode: domain.BillingModeInvoice}
}

// --- guard tests (return before the pgx write) -----------------------------

func TestStatementIssuer_FlagOff_NoIssue(t *testing.T) {
	iss := stmtIssuer(stmtTestInvoice(), invoiceModeAccount(), nil, false)
	require.NoError(t, iss.IssueForInvoice(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()),
		"flag off must skip before any write")
}

func TestStatementIssuer_ScheduleMode_NoIssue(t *testing.T) {
	acct := &domain.RenterAccount{BillingMode: domain.BillingModeSchedule}
	inv := stmtTestInvoice()
	iss := stmtIssuer(inv, acct, nil, true)
	require.NoError(t, iss.IssueForInvoice(context.Background(), inv.ID, inv.TenantID, sharedDomain.NewID()),
		"schedule-mode account must skip before any write")
}

func TestStatementIssuer_OpeningBalance_NoIssue(t *testing.T) {
	inv := stmtTestInvoice()
	inv.BillingRole = domain.BillingRoleOpeningBalance
	iss := stmtIssuer(inv, invoiceModeAccount(), nil, true)
	require.NoError(t, iss.IssueForInvoice(context.Background(), inv.ID, inv.TenantID, sharedDomain.NewID()),
		"opening-balance seed must skip before any write")
}

func TestStatementIssuer_NoLease_NoIssue(t *testing.T) {
	inv := stmtTestInvoice()
	inv.LeaseID = nil
	inv.ContractID = nil
	iss := stmtIssuer(inv, invoiceModeAccount(), nil, true)
	require.NoError(t, iss.IssueForInvoice(context.Background(), inv.ID, inv.TenantID, sharedDomain.NewID()),
		"client-only invoice has no lease statement — must skip before any write")
}

// --- arrears composition (pure gatherStatement) ----------------------------

func TestStatementIssuer_Gather_WithArrears(t *testing.T) {
	inv := stmtTestInvoice() // current charge 100 000, period Aug
	open := []OpenInvoiceLine{
		{InvoiceID: sharedDomain.NewID(), InvoiceNumber: "INV-R-1-2026-0007", PeriodStart: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), Outstanding: 100000},
		{InvoiceID: sharedDomain.NewID(), InvoiceNumber: "INV-R-1-2026-0001", PeriodStart: time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC), Outstanding: 5000},
	}
	iss := stmtIssuer(inv, invoiceModeAccount(), open, true)

	s, err := iss.gatherStatement(context.Background(), inv, *inv.LeaseID, inv.TenantID, sharedDomain.NewID())
	require.NoError(t, err)
	require.NotNil(t, s)
	assert.Equal(t, int64(100000), s.CurrentCharge.Amount, "current charge is the invoice's own total")
	assert.Equal(t, int64(105000), s.ArrearsTotal.Amount, "arrears = sum of open invoices")
	assert.Equal(t, int64(205000), s.TotalDue.Amount, "total due = current + arrears")
	assert.Len(t, s.OpenInvoices, 2, "snapshot enumerates the open invoices")
	assert.Equal(t, "XOF", s.TotalDue.Currency)
}

func TestStatementIssuer_Gather_NoArrears(t *testing.T) {
	inv := stmtTestInvoice()
	iss := stmtIssuer(inv, invoiceModeAccount(), nil, true)

	s, err := iss.gatherStatement(context.Background(), inv, *inv.LeaseID, inv.TenantID, sharedDomain.NewID())
	require.NoError(t, err)
	require.NotNil(t, s)
	assert.Equal(t, int64(0), s.ArrearsTotal.Amount)
	assert.Equal(t, int64(100000), s.TotalDue.Amount, "no arrears → total due == current charge")
	assert.Empty(t, s.OpenInvoices)
}
