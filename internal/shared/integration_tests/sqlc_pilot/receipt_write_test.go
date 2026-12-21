// Package sqlc_pilot — payment receipt WRITE path.
//
// Mirrors renter_statement_write_test.go's shape: drives the LIVE receipt
// issuance WRITE through the real seam (ReceiptIssuer.IssueForPayment with the
// sqlc pilot wired via WithSQLCPilot). The atomic mutation set — idempotency
// probe + gap-free number reservation + persist — runs inside ONE
// database.RunInTenantTx, so it must:
//
//	(happy-path)  persist a receipt with the right number + fields, RLS-scoped,
//	              readable back (and invisible to another tenant);
//	(idempotency) issuing twice for the same payment (redelivered
//	              payment.completed) creates exactly ONE receipt row and burns
//	              no second number — the requirement this task calls out
//	              explicitly ("idempotent redelivery no-dup").
package sqlc_pilot

import (
	"context"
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

// --- fakes: the issuer's only external read (the payment + its invoice) stays
// off the database entirely, so ONLY the atomic mutation touches postgres. ----

type receiptWriteFakePaymentRepo struct {
	financialDomain.PaymentRepository
	payment *financialDomain.Payment
}

func (f *receiptWriteFakePaymentRepo) GetByID(context.Context, sharedDomain.ID) (*financialDomain.Payment, error) {
	return f.payment, nil
}

type receiptWriteFakeInvoiceLookup struct {
	invoice *financialDomain.Invoice
}

func (f receiptWriteFakeInvoiceLookup) FindByID(context.Context, sharedDomain.ID, sharedDomain.ID) (*financialDomain.Invoice, error) {
	return f.invoice, nil
}

func receiptTestPayment(tenantID sharedDomain.ID, amount int64) *financialDomain.Payment {
	p := financialDomain.NewPayment(
		sharedDomain.Money{Amount: amount, Currency: "XOF"},
		"Payment for invoice INV-1",
		sharedDomain.NewID(), sharedDomain.NewID(),
		tenantID,
		financialDomain.PaymentMethodWave, "wave", financialDomain.PaymentTypeRent,
	)
	p.Status = financialDomain.PaymentStatusCompleted
	now := time.Now().UTC()
	p.CompletedAt = &now
	return p
}

func receiptNumberer() *financialServices.ReceiptNumberer {
	return financialServices.
		NewReceiptNumberer().
		WithClientCodeResolver(fixedCodeResolver{code: "R-1"})
}

func TestReceiptWriteSQLCIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	testDB, err := setupPilotDB(t, ctx)
	require.NoError(t, err, "failed to start test postgres container")
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB, err := testDB.DB.DB()
	require.NoError(t, err, "failed to get *sql.DB from gorm")

	// Full embedded Goose stack: real financial.receipts + numbering tables + RLS.

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	execRole := "sqlc_receipt_app_" + suffix // NOLOGIN, assumed via SET LOCAL ROLE
	loginRole := "sqlc_receipt_login_" + suffix
	loginPwd := "pwd_" + loginRole

	setup := []string{
		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, tenant, rental, property, owner TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.receipts TO %s`, execRole),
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
			fmt.Sprintf(`REVOKE ALL ON financial.receipts FROM %s`, execRole),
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

	readBack := financialRepos.NewReceiptRepository(pool)
	numberer := receiptNumberer()
	year := time.Now().Format("2006")

	// Build a fully-wired issuer routed through the pgx write path.
	newPgxIssuer := func(payment *financialDomain.Payment, invoice *financialDomain.Invoice, writer financialServices.ReceiptPgxWriter) *financialServices.ReceiptIssuer {
		repo := financialRepos.NewReceiptRepository(pool)
		if writer == nil {
			writer = repo
		}
		return financialServices.NewReceiptIssuer(
			&receiptWriteFakePaymentRepo{payment: payment},
			receiptWriteFakeInvoiceLookup{invoice: invoice},
			numberer,
			nil,
		).WithSQLCPilot(database.NewPgxTxManager(pool), writer)
	}

	// reqCtx carries a user role exactly as TenantContextMiddleware would.
	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")

	t.Run("happy-path: pgx write persists the numbered receipt, RLS-scoped", func(t *testing.T) {
		tenantID := sharedDomain.NewID()
		clientID := sharedDomain.NewID()
		leaseID := sharedDomain.NewID()
		invoiceID := sharedDomain.NewID()
		propertyID := sharedDomain.NewID()

		payment := receiptTestPayment(tenantID, 50000)
		payment.InvoiceID = &invoiceID
		payment.ContractID = &leaseID
		payment.PropertyID = &propertyID

		invoice := financialDomain.NewInvoice(
			clientID, tenantID, clientID,
			"Renter", "Loyer", time.Now().AddDate(0, 0, 10), "XOF", financialDomain.InvoiceTypeRental,
		)
		invoice.ID = invoiceID
		invoice.TenantID = tenantID
		invoice.ClientID = clientID

		iss := newPgxIssuer(payment, invoice, nil)
		require.NoError(t, iss.IssueForPayment(reqCtx, payment.ID, tenantID))

		got, err := readBack.FindByPaymentID(reqCtx, payment.ID, tenantID)
		require.NoError(t, err)
		require.NotNil(t, got, "the pgx write must be committed and readable")

		assert.Equal(t, "REC-R-1-"+year+"-0001", got.ReceiptNumber, "gap-free number from the default scheme")
		assert.Equal(t, tenantID.String(), got.TenantID.String())
		assert.Equal(t, payment.ID.String(), got.PaymentID.String())
		require.NotNil(t, got.ClientID, "ClientID resolved from the payment's invoice")
		assert.Equal(t, clientID.String(), got.ClientID.String())
		require.NotNil(t, got.LeaseID)
		assert.Equal(t, leaseID.String(), got.LeaseID.String())
		require.NotNil(t, got.InvoiceID)
		assert.Equal(t, invoiceID.String(), got.InvoiceID.String())
		assert.Equal(t, int64(50000), got.Amount.Amount)
		assert.Equal(t, "XOF", got.Amount.Currency)
		assert.Equal(t, string(financialDomain.PaymentMethodWave), got.PaymentMethod)
		assert.Nil(t, got.DocumentID, "no PDF has been generated yet — lazy on first download")

		// RLS scoping of the written row.
		self, err := readBack.FindByID(reqCtx, got.ID, tenantID)
		require.NoError(t, err)
		require.NotNil(t, self, "own tenant must read the written receipt via RLS")
		other, err := readBack.FindByID(reqCtx, got.ID, sharedDomain.NewID())
		require.NoError(t, err)
		assert.Nil(t, other, "another tenant must NOT read it — RLS scopes the write")
	})

	t.Run("basic receipt: no invoice/lease context still gets a numbered receipt", func(t *testing.T) {
		tenantID := sharedDomain.NewID()
		payment := receiptTestPayment(tenantID, 15000) // no InvoiceID/ContractID/PropertyID set

		iss := newPgxIssuer(payment, nil, nil)
		require.NoError(t, iss.IssueForPayment(reqCtx, payment.ID, tenantID))

		got, err := readBack.FindByPaymentID(reqCtx, payment.ID, tenantID)
		require.NoError(t, err)
		require.NotNil(t, got, "a payment with no invoice/renter context still gets a receipt")
		assert.Nil(t, got.ClientID)
		assert.Nil(t, got.LeaseID)
		assert.Nil(t, got.InvoiceID)
		assert.Equal(t, int64(15000), got.Amount.Amount)
	})

	t.Run("idempotent redelivery: two issues → one row, no second number burned", func(t *testing.T) {
		tenantID := sharedDomain.NewID()
		payment := receiptTestPayment(tenantID, 80000)
		iss := newPgxIssuer(payment, nil, nil)

		// First delivery issues; second delivery (redelivered payment.completed) is
		// a probe-hit no-op on the same tx.
		require.NoError(t, iss.IssueForPayment(reqCtx, payment.ID, tenantID))
		require.NoError(t, iss.IssueForPayment(reqCtx, payment.ID, tenantID))

		got, err := readBack.FindByPaymentID(reqCtx, payment.ID, tenantID)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, "REC-R-1-"+year+"-0001", got.ReceiptNumber)

		// The redelivery burned NO number: a fresh issue for a DIFFERENT payment in
		// the same tenant/year gets 0002, not 0003.
		payment2 := receiptTestPayment(tenantID, 90000)
		iss2 := newPgxIssuer(payment2, nil, nil)
		require.NoError(t, iss2.IssueForPayment(reqCtx, payment2.ID, tenantID))

		got2, err := readBack.FindByPaymentID(reqCtx, payment2.ID, tenantID)
		require.NoError(t, err)
		require.NotNil(t, got2)
		assert.Equal(t, "REC-R-1-"+year+"-0002", got2.ReceiptNumber,
			"only one number was consumed by the first payment; the redelivery burned none")
	})
}
