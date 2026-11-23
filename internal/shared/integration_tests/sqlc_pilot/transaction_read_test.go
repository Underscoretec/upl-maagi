// Package sqlc_pilot — Phase-1 read migration: transactions.
//
// Drives repositories.NewTransactionRepository(pilotPool) through its
// three single-row, fixed-predicate reads: GetByID, FindByPropertyOwnerDate, and
// FindByIdempotencyKey. Asserts the sqlc path maps the row correctly (Money
// amounts, nullable audit/UUID columns, the tags jsonb array, the DATE
// transaction_date column), honours RLS (cross-tenant GetByID → the
// transaction_not_found DomainError), reproduces the (nil, nil) not-found shape
// for the two Find* methods, and matches the GORM path (parity). The paginated
// GetByTenant/GetByProperty/GetByAgent/GetByClient/GetByType/GetByDateRange and
// the SUM/AVG/GROUP BY aggregates (GetTransactionStats, GetAgentPerformance) are
// deliberately NOT exercised here — they stay on GORM.
package sqlc_pilot

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

const (
	txnAFull      = "ffff0001-0000-0000-0000-000000000001" // tenant A, fully-populated row (GetByID)
	txnAOwnerDisb = "ffff0001-0000-0000-0000-000000000002" // tenant A, owner_disbursement (FindByPropertyOwnerDate)
	txnAIdemp     = "ffff0001-0000-0000-0000-000000000003" // tenant A, idempotency_key set (FindByIdempotencyKey)
	txnB          = "ffff0002-0000-0000-0000-000000000001" // tenant B (cross-tenant negative assertion)

	txnProperty = "ffff0001-1000-0000-0000-000000000001"
	txnOwner    = "ffff0001-1000-0000-0000-000000000002" // client_id (owner) on the owner_disbursement row
	txnAgent    = "ffff0001-1000-0000-0000-000000000003"
	txnInvoice  = "ffff0001-1000-0000-0000-000000000004"
	txnPayment  = "ffff0001-1000-0000-0000-000000000005"
	txnContract = "ffff0001-1000-0000-0000-000000000006"
	txnSourceID = "ffff0001-1000-0000-0000-000000000007"
	txnCommPmt  = "ffff0001-1000-0000-0000-000000000008"
	txnApprover = "ffff0001-1000-0000-0000-000000000009"
	txnImportJb = "ffff0001-1000-0000-0000-00000000000a"
)

func TestTransactionSQLCReadIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	testDB, err := setupBarePilotDB(t, ctx)
	require.NoError(t, err, "failed to start test postgres container")
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB, err := testDB.DB.DB()
	require.NoError(t, err, "failed to get *sql.DB from gorm")

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	loginRole := "sqlc_txn_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_txn_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		// Column order/types mirror financial.transactions exactly (schema.sql) —
		// the generated Scan() reads SELECT * positionally, so the test table must
		// match the real table's column list and order.
		`CREATE TABLE financial.transactions (
		    id uuid DEFAULT public.uuid_generate_v4() NOT NULL PRIMARY KEY,
		    tenant_id uuid NOT NULL,
		    transaction_number character varying(100) NOT NULL,
		    category character varying(100) NOT NULL,
		    subcategory character varying(100),
		    property_id uuid,
		    invoice_id uuid,
		    payment_id uuid,
		    amount jsonb NOT NULL,
		    currency character varying(3) DEFAULT 'XOF',
		    debit_account character varying(100),
		    credit_account character varying(100),
		    transaction_date date NOT NULL,
		    description text NOT NULL,
		    reference character varying(255),
		    status character varying(50) DEFAULT 'pending',
		    posted_at timestamptz,
		    reconciled_at timestamptz,
		    metadata jsonb DEFAULT '{}'::jsonb,
		    created_at timestamptz DEFAULT now(),
		    updated_at timestamptz DEFAULT now(),
		    created_by uuid NOT NULL,
		    updated_by uuid,
		    commission_amount jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    commission_rate numeric(5,2) DEFAULT 0.0,
		    commission_status character varying(50) DEFAULT 'pending',
		    commission_due_date timestamptz,
		    commission_paid_date timestamptz,
		    commission_payment_id uuid,
		    client_id uuid,
		    client_name character varying(255),
		    agent_id uuid,
		    agent_name character varying(255),
		    property_title character varying(500),
		    tax_amount jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    net_amount jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    status_history jsonb DEFAULT '[]'::jsonb,
		    effective_date timestamptz,
		    completed_at timestamptz,
		    cancelled_at timestamptz,
		    external_reference character varying(255),
		    source character varying(50) DEFAULT 'manual',
		    approved_by uuid,
		    approved_at timestamptz,
		    notes text,
		    tags jsonb DEFAULT '[]'::jsonb,
		    ledger_status character varying(20) NOT NULL DEFAULT 'posted',
		    import_job_id uuid,
		    transaction_type character varying(100) NOT NULL DEFAULT 'owner_disbursement',
		    contract_id uuid,
		    source_type character varying(64),
		    source_id uuid,
		    idempotency_key text,
		    tax_rate numeric(5,2) NOT NULL DEFAULT 0
		)`,
		`ALTER TABLE financial.transactions ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.transactions FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.transactions
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A, fully-populated row — exercises every mapped field.
		fmt.Sprintf(`INSERT INTO financial.transactions
		    (id, tenant_id, transaction_number, category, property_id, invoice_id, payment_id,
		     amount, currency, transaction_date, description, status, metadata,
		     created_by, updated_by, commission_amount, commission_rate, commission_status,
		     commission_due_date, commission_paid_date, commission_payment_id,
		     client_id, client_name, agent_id, agent_name, property_title,
		     tax_amount, net_amount, status_history, effective_date, completed_at, cancelled_at,
		     external_reference, source, approved_by, approved_at, notes, tags,
		     ledger_status, import_job_id, transaction_type, contract_id,
		     source_type, source_id, idempotency_key, tax_rate)
		    VALUES
		    ('%s','%s','TXN-A-0001','owner_period_payout','%s','%s','%s',
		     '{"amount": 500000, "currency": "XOF"}','XOF','2026-03-15','Owner payout for March','posted','{"note":"full"}'::jsonb,
		     '%s','%s','{"amount": 25000, "currency": "XOF"}',5.0,'approved',
		     '2026-04-15T00:00:00Z','2026-04-20T00:00:00Z','%s',
		     '%s','Jane Owner','%s','Alice Agent','123 Main St',
		     '{"amount": 1000, "currency": "XOF"}','{"amount": 474000, "currency": "XOF"}','[]'::jsonb,'2026-03-15T00:00:00Z','2026-03-16T00:00:00Z',NULL,
		     'EXT-REF-1','import','%s','2026-03-16T00:00:00Z','A full-fidelity row','["urgent","reviewed"]'::jsonb,
		     'posted','%s','owner_period_payout','%s',
		     'import_job','%s','idem-not-used',1.5)`,
			txnAFull, tenantA, txnProperty, txnInvoice, txnPayment,
			actor, actor, txnCommPmt,
			txnOwner, txnAgent,
			txnApprover, txnImportJb, txnContract, txnSourceID),

		// Tenant A, owner_disbursement on 2026-05-10 for txnProperty/txnOwner.
		fmt.Sprintf(`INSERT INTO financial.transactions
		    (id, tenant_id, transaction_number, category, property_id, client_id,
		     amount, currency, transaction_date, description, status, created_by, updated_by, transaction_type)
		    VALUES ('%s','%s','TXN-A-0002','owner_period_payout','%s','%s',
		            '{"amount": 100000, "currency": "XOF"}','XOF','2026-05-10','Owner disbursement','posted','%s','%s','owner_disbursement')`,
			txnAOwnerDisb, tenantA, txnProperty, txnOwner, actor, actor),

		// Tenant A, idempotency_key set.
		fmt.Sprintf(`INSERT INTO financial.transactions
		    (id, tenant_id, transaction_number, category, amount, currency, transaction_date,
		     description, status, created_by, updated_by, idempotency_key)
		    VALUES ('%s','%s','TXN-A-0003','manual_adjustment','{"amount": 7500, "currency": "XOF"}','XOF','2026-06-01',
		            'Idempotent write','posted','%s','%s','idem-key-abc')`,
			txnAIdemp, tenantA, actor, actor),

		// Tenant B, for the cross-tenant negative assertion.
		fmt.Sprintf(`INSERT INTO financial.transactions
		    (id, tenant_id, transaction_number, category, amount, currency, transaction_date,
		     description, status, created_by, updated_by)
		    VALUES ('%s','%s','TXN-B-0001','manual_adjustment','{"amount": 1000, "currency": "XOF"}','XOF','2026-01-01',
		            'Tenant B row','posted','%s','%s')`,
			txnB, tenantB, actor, actor),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.transactions TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.90q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.transactions FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, execRole),
		} {
			_, _ = adminDB.ExecContext(ctx, stmt)
		}
	}()

	prevRole := database.GetExecutionRole()
	database.SetExecutionRole(execRole)
	defer database.SetExecutionRole(prevRole)

	loginDSN := substituteUserPassword(testDB.DSN, loginRole, loginPwd)
	pool, err := database.NewPilotPgxPool(ctx, loginDSN)
	require.NoError(t, err, "failed to open pilot pgx pool")
	defer pool.Close()

	tA := sharedDomain.MustParseID(tenantA)
	idFull := sharedDomain.MustParseID(txnAFull)
	idB := sharedDomain.MustParseID(txnB)
	propertyID := sharedDomain.MustParseID(txnProperty)
	ownerID := sharedDomain.MustParseID(txnOwner)

	// database.TenantFromContext(ctx) (not a repository argument) is what
	// getByIDSQLC uses to scope RLS for GetByID — set it here the same way
	// TenantContextMiddleware would from the JWT tenant_id claim.
	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	reqCtx = database.ContextWithTenant(reqCtx, tenantA)

	sqlcRepo := financialRepos.NewTransactionRepository(pool)

	t.Run("sqlc GetByID returns the caller's fully-mapped transaction", func(t *testing.T) {
		txn, err := sqlcRepo.GetByID(reqCtx, idFull)
		require.NoError(t, err)
		require.NotNil(t, txn)
		require.Equal(t, txnAFull, txn.ID.String())
		require.Equal(t, tenantA, txn.TenantID.String())
		require.Equal(t, "TXN-A-0001", txn.TransactionNumber)
		require.Equal(t, financialDomain.CategoryOwnerPeriodPayout, txn.Category)
		require.Equal(t, "owner_period_payout", txn.TransactionType)
		require.Equal(t, "Owner payout for March", txn.Description)
		require.Equal(t, financialDomain.TransactionStatus("posted"), txn.Status)
		require.Equal(t, int64(500000), txn.Amount.Amount, "amount Money JSONB must decode")
		require.Equal(t, "XOF", txn.Amount.Currency)
		require.Equal(t, "XOF", txn.Currency, "nullable varchar currency must decode via .String")
		require.Equal(t, txnProperty, txn.PropertyID.String())
		require.Equal(t, "123 Main St", txn.PropertyTitle)
		require.Equal(t, txnOwner, txn.ClientID.String())
		require.Equal(t, "Jane Owner", txn.ClientName)
		require.Equal(t, txnAgent, txn.AgentID.String())
		require.Equal(t, "Alice Agent", txn.AgentName)
		require.NotNil(t, txn.InvoiceID)
		require.Equal(t, txnInvoice, txn.InvoiceID.String())
		require.NotNil(t, txn.PaymentID)
		require.Equal(t, txnPayment, txn.PaymentID.String())
		require.NotNil(t, txn.ContractID)
		require.Equal(t, txnContract, txn.ContractID.String())
		require.NotNil(t, txn.SourceID)
		require.Equal(t, txnSourceID, txn.SourceID.String())
		require.Equal(t, "import_job", txn.SourceType)
		require.Equal(t, int64(25000), txn.CommissionAmount.Amount, "commission_amount Money JSONB must decode")
		require.InDelta(t, 5.0, txn.CommissionRate, 0.001, "numeric commission_rate must decode via numericToFloat")
		require.Equal(t, financialDomain.CommissionStatus("approved"), txn.CommissionStatus)
		require.NotNil(t, txn.CommissionDueDate)
		require.NotNil(t, txn.CommissionPaidDate)
		require.NotNil(t, txn.CommissionPaymentID)
		require.Equal(t, txnCommPmt, txn.CommissionPaymentID.String())
		require.Equal(t, int64(1000), txn.TaxAmount.Amount)
		require.InDelta(t, 1.5, txn.TaxRate, 0.001)
		require.Equal(t, int64(474000), txn.NetAmount.Amount)
		require.Equal(t, "EXT-REF-1", txn.ExternalReference)
		require.Equal(t, "import", txn.Source)
		require.NotNil(t, txn.ApprovedBy)
		require.Equal(t, txnApprover, txn.ApprovedBy.String())
		require.NotNil(t, txn.ApprovedAt)
		require.Equal(t, "A full-fidelity row", txn.Notes)
		require.Equal(t, []string{"urgent", "reviewed"}, txn.Tags, "tags jsonb array must decode via stringSliceFromBytes")
		require.Equal(t, "posted", txn.LedgerStatus)
		require.NotNil(t, txn.ImportJobID, "import_job_id uuid column must decode to *string")
		require.Equal(t, txnImportJb, *txn.ImportJobID)
		require.Equal(t, actor, txn.CreatedBy.String(), "audit created_by must be mapped")
		require.Equal(t, actor, txn.UpdatedBy.String())
		require.Equal(t, 2026, txn.TransactionDate.Year(), "DATE column must decode")
		require.Equal(t, time.Month(3), txn.TransactionDate.Month())
		require.Equal(t, 15, txn.TransactionDate.Day())
		require.False(t, txn.EffectiveDate.IsZero())
		require.Nil(t, txn.CancelledAt, "NULL cancelled_at must map to nil")
	})

	t.Run("sqlc FindByPropertyOwnerDate finds the owner_disbursement row for the day", func(t *testing.T) {
		txn, err := sqlcRepo.FindByPropertyOwnerDate(reqCtx, propertyID, ownerID, time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC), tA)
		require.NoError(t, err)
		require.NotNil(t, txn)
		require.Equal(t, txnAOwnerDisb, txn.ID.String())
		require.Equal(t, "owner_disbursement", txn.TransactionType)
	})

	t.Run("sqlc FindByPropertyOwnerDate returns (nil, nil) for a day with no match", func(t *testing.T) {
		txn, err := sqlcRepo.FindByPropertyOwnerDate(reqCtx, propertyID, ownerID, time.Date(2026, 5, 11, 0, 0, 0, 0, time.UTC), tA)
		require.NoError(t, err)
		require.Nil(t, txn)
	})

	t.Run("sqlc FindByIdempotencyKey finds the row by key", func(t *testing.T) {
		txn, err := sqlcRepo.FindByIdempotencyKey(reqCtx, tA, "idem-key-abc")
		require.NoError(t, err)
		require.NotNil(t, txn)
		require.Equal(t, txnAIdemp, txn.ID.String())
	})

	t.Run("sqlc FindByIdempotencyKey returns (nil, nil) for an unknown key", func(t *testing.T) {
		txn, err := sqlcRepo.FindByIdempotencyKey(reqCtx, tA, "no-such-key")
		require.NoError(t, err)
		require.Nil(t, txn)
	})

	t.Run("sqlc GetByID cannot see another tenant's transaction (RLS → not found)", func(t *testing.T) {
		got, err := sqlcRepo.GetByID(reqCtx, idB)
		require.Error(t, err, "RLS hides tenant B's row → the GORM path's not-found sentinel")
		require.Nil(t, got)
		var de *sharedDomain.DomainError
		require.True(t, errors.As(err, &de), "must be a DomainError")
		require.Equal(t, "transaction_not_found", de.Type)
	})

	// The GORM parity subtest was removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory).
}
