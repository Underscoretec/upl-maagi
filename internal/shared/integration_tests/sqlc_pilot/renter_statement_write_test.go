// Package sqlc_pilot — C-writes increment 2: the renter-statement WRITE moved
// onto a single pgx transaction.
//
// Where the read tests prove the sqlc READ path carries tenant isolation, THIS
// test drives the LIVE avis-issuance WRITE through the real seam:
// RenterStatementIssuer.IssueForInvoice with the sqlc pilot wired
// (WithSQLCPilot). The atomic mutation set — idempotency probe + gap-free number
// reservation + persist — runs inside ONE database.RunInTenantTx, so it must:
//
//	(happy-path)      persist a statement with the right number + fields, RLS-scoped,
//	                  readable back (and invisible to another tenant);
//	(idempotency)     issuing twice for the same lease+period creates exactly ONE
//	                  statement (probe hit) and burns no second number;
//	(rollback)        if the persist fails inside the tx, the reserved sequence
//	                  value is released — the next issue reuses it (gap-free).
//
// The harness runs the full embedded Goose stack (real financial.renter_statements
// + tenant.numbering_* tables with real RLS), then exercises the write over a
// dedicated, RLS-fenced pgx pool authenticated as a NOINHERIT login role that
// assumes the execution role via SET LOCAL ROLE — the production posture.
package sqlc_pilot

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// --- fakes: the issuer's gather-reads stay on GORM/plain reads, so we feed them
// deterministically and let ONLY the atomic mutation touch the database. --------

type writeFakeInvoiceRepo struct {
	financialDomain.InvoiceRepository
	inv *financialDomain.Invoice
}

func (f *writeFakeInvoiceRepo) GetByID(context.Context, sharedDomain.ID) (*financialDomain.Invoice, error) {
	return f.inv, nil
}

type writeFakeAccountRepo struct {
	financialDomain.RenterAccountRepository
	acct *financialDomain.RenterAccount
}

func (f *writeFakeAccountRepo) GetByLeaseID(context.Context, sharedDomain.ID, sharedDomain.ID) (*financialDomain.RenterAccount, error) {
	return f.acct, nil
}
func (f *writeFakeAccountRepo) GetByRenterID(context.Context, sharedDomain.ID, sharedDomain.ID) (*financialDomain.RenterAccount, error) {
	return f.acct, nil
}

type writeFakeOpenReader struct {
	lines []financialServices.OpenInvoiceLine
}

func (f writeFakeOpenReader) OpenInvoicesForLeaseBefore(context.Context, sharedDomain.ID, sharedDomain.ID, time.Time) ([]financialServices.OpenInvoiceLine, error) {
	return f.lines, nil
}

// fixedCodeResolver forces a deterministic renter code so the generated number is
// predictable and identical across the pgx and GORM legs.
type fixedCodeResolver struct{ code string }

func (r fixedCodeResolver) ResolveClientCode(context.Context, sharedDomain.ID, sharedDomain.ID) (string, error) {
	return r.code, nil
}

// errPersistBoom is the forced failure for the rollback subtest.
var errPersistBoom = errors.New("forced create failure")

// failingCreateWriter wraps the real writer but fails Create AFTER the number has
// been reserved on the same tx — the exact condition that must release the
// reserved sequence value when the tx rolls back.
type failingCreateWriter struct {
	financialServices.StatementPgxWriter
}

func (f failingCreateWriter) Create(context.Context, *financialDomain.RenterStatement) error {
	return errPersistBoom
}

// --- fixtures ----------------------------------------------------------------

func writeTestInvoice(tenantID, clientID, leaseID sharedDomain.ID, period time.Time, total int64) *financialDomain.Invoice {
	inv := financialDomain.NewInvoice(
		clientID, tenantID, clientID,
		"Renter", "Loyer", period.AddDate(0, 0, 10), "XOF", financialDomain.InvoiceTypeRental,
	)
	inv.TenantID = tenantID
	inv.LeaseID = &leaseID
	inv.PeriodStart = &period
	inv.TotalAmount = sharedDomain.Money{Amount: total, Currency: "XOF"}
	return inv
}

func invoiceModeAccount() *financialDomain.RenterAccount {
	return &financialDomain.RenterAccount{BillingMode: financialDomain.BillingModeInvoice}
}

func statementNumberer() *financialServices.StatementNumberer {
	return financialServices.
		NewStatementNumberer().
		WithClientCodeResolver(fixedCodeResolver{code: "R-1"})
}

// --- test --------------------------------------------------------------------

func TestRenterStatementWriteSQLCIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	testDB, err := setupPilotDB(t, ctx)
	require.NoError(t, err, "failed to start test postgres container")
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB, err := testDB.DB.DB()
	require.NoError(t, err, "failed to get *sql.DB from gorm")

	// Full embedded Goose stack: real renter_statements + numbering tables + RLS.

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	execRole := "sqlc_write_app_" + suffix // NOLOGIN, assumed via SET LOCAL ROLE
	loginRole := "sqlc_write_login_" + suffix
	loginPwd := "pwd_" + loginRole

	setup := []string{
		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, tenant, rental, property, owner TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.renter_statements TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON tenant.numbering_schemes TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON tenant.numbering_sequence_counters TO %s`, execRole),
		// The numberer reads the agency, lease, property and owner codes for its tokens.
		fmt.Sprintf(`GRANT SELECT ON tenant.organizations, rental.leases, property.properties, owner.owners TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_user_role() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, tenant, rental, property, owner TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("role setup failed (%.70q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.renter_statements FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON tenant.numbering_schemes FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON tenant.numbering_sequence_counters FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, tenant FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, tenant FROM %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, execRole),
		} {
			_, _ = adminDB.ExecContext(ctx, stmt)
		}
	}()

	// The pgx write path assumes the execution role via SET LOCAL ROLE.
	prevRole := database.GetExecutionRole()
	database.SetExecutionRole(execRole)
	defer database.SetExecutionRole(prevRole)

	// Fenced pilot pool, authenticated as the NOINHERIT login role (prod posture).
	loginDSN := substituteUserPassword(testDB.DSN, loginRole, loginPwd)
	pool, err := database.NewPilotPgxPool(ctx, loginDSN)
	require.NoError(t, err, "failed to open pilot pgx pool")
	defer pool.Close()

	// pgx read-back oracle over the pilot pool; FindByLeasePeriod/FindByLease take
	// an explicit tenantID and scope via RLS (InTenantTx), so reads are verified
	// on the same fenced path production uses.
	readBack := financialRepos.NewRenterStatementRepository(pool)
	numberer := statementNumberer()
	year := time.Now().Format("2006")
	period := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)

	// Build a fully-wired issuer routed through the pgx write path for tenantID.
	newPgxIssuer := func(tenantID sharedDomain.ID, inv *financialDomain.Invoice, open []financialServices.OpenInvoiceLine, writer financialServices.StatementPgxWriter) *financialServices.RenterStatementIssuer {
		repo := financialRepos.NewRenterStatementRepository(pool)
		if writer == nil {
			writer = repo.(financialServices.StatementPgxWriter)
		}
		return financialServices.NewRenterStatementIssuer(
			&writeFakeInvoiceRepo{inv: inv},
			&writeFakeAccountRepo{acct: invoiceModeAccount()},
			writeFakeOpenReader{lines: open},
			numberer,
			func() bool { return true }, // invoice generation enabled
			nil,
		).WithSQLCPilot(database.NewPgxTxManager(pool), writer)
	}

	// reqCtx carries a user role exactly as TenantContextMiddleware would; only the
	// app.current_user_role GUC consumes it (RLS policies key on app.current_tenant()).
	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")

	t.Run("happy-path: pgx write persists the numbered statement, RLS-scoped", func(t *testing.T) {
		tenantID := sharedDomain.NewID()
		clientID := sharedDomain.NewID()
		leaseID := sharedDomain.NewID()
		issuedBy := sharedDomain.NewID()

		inv := writeTestInvoice(tenantID, clientID, leaseID, period, 100000)
		open := []financialServices.OpenInvoiceLine{
			{InvoiceID: sharedDomain.NewID(), InvoiceNumber: "INV-R-1-" + year + "-0007", PeriodStart: period.AddDate(0, -1, 0), Outstanding: 100000},
			{InvoiceID: sharedDomain.NewID(), InvoiceNumber: "INV-R-1-" + year + "-0001", PeriodStart: period.AddDate(0, -3, 0), Outstanding: 5000},
		}
		iss := newPgxIssuer(tenantID, inv, open, nil)

		require.NoError(t, iss.IssueForInvoice(reqCtx, inv.ID, tenantID, issuedBy))

		// Readable back within the tenant (GORM read-back, tenant predicate).
		got, err := readBack.FindByLeasePeriod(reqCtx, leaseID, tenantID, period)
		require.NoError(t, err)
		require.NotNil(t, got, "the pgx write must be committed and readable")

		assert.Equal(t, "AV-R-1-"+year+"-0001", got.StatementNumber, "gap-free number from the default scheme")
		assert.Equal(t, tenantID.String(), got.TenantID.String())
		assert.Equal(t, leaseID.String(), got.LeaseID.String())
		assert.Equal(t, clientID.String(), got.ClientID.String())
		assert.Equal(t, int64(100000), got.CurrentCharge.Amount, "current charge = this invoice's total")
		assert.Equal(t, "XOF", got.CurrentCharge.Currency)
		assert.Equal(t, int64(105000), got.ArrearsTotal.Amount, "arrears = sum of open invoices")
		assert.Equal(t, int64(205000), got.TotalDue.Amount, "total due = current + arrears")
		require.Len(t, got.OpenInvoices, 2, "open-invoices snapshot persisted")
		assert.Equal(t, issuedBy.String(), got.CreatedBy.String())
		require.NotNil(t, got.PeriodStart)
		assert.Equal(t, period.UTC(), got.PeriodStart.UTC())

		// RLS scoping of the written row: the sqlc read path (fenced pool) sees it
		// for its own tenant and NOT for another tenant.
		sqlcRepo := financialRepos.NewRenterStatementRepository(pool)
		self, err := sqlcRepo.FindByID(reqCtx, got.ID, tenantID)
		require.NoError(t, err)
		require.NotNil(t, self, "own tenant must read the written statement via RLS")
		other, err := sqlcRepo.FindByID(reqCtx, got.ID, sharedDomain.NewID())
		require.NoError(t, err)
		assert.Nil(t, other, "another tenant must NOT read it — RLS scopes the write")
	})

	t.Run("idempotent redelivery: two issues → one row, no second number burned", func(t *testing.T) {
		tenantID := sharedDomain.NewID()
		clientID := sharedDomain.NewID()
		leaseID := sharedDomain.NewID()
		issuedBy := sharedDomain.NewID()

		inv := writeTestInvoice(tenantID, clientID, leaseID, period, 80000)
		iss := newPgxIssuer(tenantID, inv, nil, nil)

		// First delivery issues; second delivery (redelivered invoice.created) is a
		// probe-hit no-op on the same tx.
		require.NoError(t, iss.IssueForInvoice(reqCtx, inv.ID, tenantID, issuedBy))
		require.NoError(t, iss.IssueForInvoice(reqCtx, inv.ID, tenantID, issuedBy))

		all, err := readBack.FindByLease(reqCtx, leaseID, tenantID)
		require.NoError(t, err)
		require.Len(t, all, 1, "redelivery must not mint a second statement")
		assert.Equal(t, "AV-R-1-"+year+"-0001", all[0].StatementNumber)

		// The redelivery burned NO number: a fresh issue for a DIFFERENT lease in the
		// same tenant/year gets 0002, not 0003.
		lease2 := sharedDomain.NewID()
		inv2 := writeTestInvoice(tenantID, clientID, lease2, period, 90000)
		iss2 := newPgxIssuer(tenantID, inv2, nil, nil)
		require.NoError(t, iss2.IssueForInvoice(reqCtx, inv2.ID, tenantID, issuedBy))

		got2, err := readBack.FindByLeasePeriod(reqCtx, lease2, tenantID, period)
		require.NoError(t, err)
		require.NotNil(t, got2)
		assert.Equal(t, "AV-R-1-"+year+"-0002", got2.StatementNumber,
			"only one number was consumed by the first lease; the redelivery burned none")
	})

	t.Run("rollback releases the reserved number (gap-free on failure)", func(t *testing.T) {
		tenantID := sharedDomain.NewID()
		clientID := sharedDomain.NewID()
		leaseID := sharedDomain.NewID()
		issuedBy := sharedDomain.NewID()

		inv := writeTestInvoice(tenantID, clientID, leaseID, period, 70000)

		// A writer whose Create fails AFTER the number was reserved on the tx: the tx
		// rolls back and must release the reservation.
		realRepo := financialRepos.NewRenterStatementRepository(pool).(financialServices.StatementPgxWriter)
		failIss := newPgxIssuer(tenantID, inv, nil, failingCreateWriter{StatementPgxWriter: realRepo})

		err := failIss.IssueForInvoice(reqCtx, inv.ID, tenantID, issuedBy)
		require.ErrorIs(t, err, errPersistBoom, "the forced persist failure must surface")

		// Nothing was persisted.
		none, err := readBack.FindByLeasePeriod(reqCtx, leaseID, tenantID, period)
		require.NoError(t, err)
		require.Nil(t, none, "a rolled-back tx must leave no statement")

		// The next (successful) issue reuses 0001 — the counter never advanced past
		// the released reservation.
		okIss := newPgxIssuer(tenantID, inv, nil, nil)
		require.NoError(t, okIss.IssueForInvoice(reqCtx, inv.ID, tenantID, issuedBy))
		got, err := readBack.FindByLeasePeriod(reqCtx, leaseID, tenantID, period)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, "AV-R-1-"+year+"-0001", got.StatementNumber,
			"the rolled-back reservation was released; the number is reused (gap-free)")
	})

	// (GORM-vs-pgx parity coverage was removed with the GORM write path in Phase 0
	// — §5.5a: the pgx write path is now the only path. The happy-path, idempotent
	// redelivery, and rollback subtests above are the authoritative write coverage.)
}
