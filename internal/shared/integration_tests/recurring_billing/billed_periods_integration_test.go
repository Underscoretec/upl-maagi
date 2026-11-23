//go:build integration

// The rolling generator must never bill a period an existing invoice already
// bills, nor the months between an onboarded agency's last imported invoice and
// its go-live month. This reads the billed periods through the real repository
// (RLS enforced as app_user) and applies the planner's rule to them.
package recurring_billing

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("recurring billing integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}

func newPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	prev := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	t.Cleanup(func() { database.SetExecutionRole(prev) })
	return pool
}

// seedInvoice inserts one invoice as the superuser (bypassing RLS).
func seedInvoice(t *testing.T, pool *pgxpool.Pool, tenantID, leaseID domain.ID, number, role, start, end string) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO financial.invoices (id, tenant_id, invoice_number, invoice_type, issue_date, due_date,
			created_by, lease_id, billing_role, period_start, period_end, status)
		VALUES (gen_random_uuid(), $1, $2, 'rental', $3::date, $3::date, $1, $4, $5, $3::date, $6::date, 'paid')`,
		tenantID.String(), number, start, leaseID.String(), role, end)
	require.NoError(t, err, "seed invoice %s", number)
}

func month(y int, m time.Month) rentalDomain.PeriodToIssue {
	start := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
	return rentalDomain.PeriodToIssue{PeriodStart: start, PeriodEnd: start.AddDate(0, 1, -1), DueDate: start}
}

func quarter(y int, m time.Month) rentalDomain.PeriodToIssue {
	start := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
	return rentalDomain.PeriodToIssue{PeriodStart: start, PeriodEnd: start.AddDate(0, 3, -1), DueDate: start}
}

func keptStarts(t *testing.T, pool *pgxpool.Pool, tenantID, leaseID domain.ID, due []rentalDomain.PeriodToIssue, policy rentalDomain.FillPolicy) []string {
	t.Helper()
	repo := financialRepos.NewInvoiceRepository(pool).(*financialRepos.InvoiceRepository)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	rows, err := repo.ListLeaseBilledPeriods(ctx, leaseID)
	require.NoError(t, err)
	billed := make([]rentalDomain.BilledPeriod, 0, len(rows))
	for _, r := range rows {
		billed = append(billed, rentalDomain.BilledPeriod{Start: r.Start, End: r.End})
	}
	out := []string{}
	for _, p := range rentalDomain.KeepUnbilledPeriods(due, billed, policy) {
		out = append(out, p.PeriodStart.Format("2006-01"))
	}
	return out
}

func TestBilledPeriods_ImportedQuarterlyLeaseIsNotBilledTwice(t *testing.T) {
	pool := newPool(t)
	tenantID, leaseID, otherLease := domain.NewID(), domain.NewID(), domain.NewID()
	seedInvoice(t, pool, tenantID, leaseID, "Q1", "recurring", "2026-01-01", "2026-03-31")
	seedInvoice(t, pool, tenantID, leaseID, "Q2", "recurring", "2026-04-01", "2026-06-30")
	seedInvoice(t, pool, tenantID, leaseID, "Q3", "recurring", "2026-07-01", "2026-09-30")
	// Another lease's invoice and another agency's never count.
	seedInvoice(t, pool, tenantID, otherLease, "O1", "recurring", "2026-10-01", "2026-12-31")
	seedInvoice(t, pool, domain.NewID(), leaseID, "X1", "recurring", "2026-10-01", "2026-12-31")

	due := []rentalDomain.PeriodToIssue{quarter(2026, 3), quarter(2026, 6), quarter(2026, 9), quarter(2026, 10)}

	assert.Equal(t, []string{"2026-10"}, keptStarts(t, pool, tenantID, leaseID, due, rentalDomain.FillPolicy{Mode: rentalDomain.FillAll}))
}

func TestBilledPeriods_ReconciliationRangeFillsGapsAndSkipsMonthsBeforeGoLive(t *testing.T) {
	pool := newPool(t)
	tenantID, leaseID := domain.NewID(), domain.NewID()
	// Imported January to August, without March (a gap a prepayment may cover).
	for _, m := range []string{"01", "02", "04", "05", "06", "07", "08"} {
		start, _ := time.Parse("2006-01-02", "2026-"+m+"-01")
		seedInvoice(t, pool, tenantID, leaseID, "M"+m, "recurring", start.Format("2006-01-02"), start.AddDate(0, 1, -1).Format("2006-01-02"))
	}
	due := []rentalDomain.PeriodToIssue{month(2026, 3), month(2026, 9), month(2026, 10), month(2026, 11), month(2026, 12)}
	goLive := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	from, to := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)

	// The reconciliation (range January to August, go-live December) fills March
	// and December, nothing for September to November.
	reconciliation := rentalDomain.FillPolicy{Mode: rentalDomain.FillRange, From: from, To: to, BillingStarts: goLive}
	assert.Equal(t, []string{"2026-03", "2026-12"}, keptStarts(t, pool, tenantID, leaseID, due, reconciliation))

	// Once December is issued, the daily run only continues after it.
	seedInvoice(t, pool, tenantID, leaseID, "M12", "recurring", "2026-12-01", "2026-12-31")
	next := append(due, month(2027, 1))
	assert.Equal(t, []string{"2027-01"}, keptStarts(t, pool, tenantID, leaseID, next, rentalDomain.FillPolicy{Mode: rentalDomain.FillForward}))
}
