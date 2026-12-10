// Package sqlc_pilot — Phase-1 read migration: payments.
//
// Drives repositories.NewPaymentRepository(pilotPool) through its
// three single-row, fixed-predicate reads: GetByID, GetByExternalReference, and
// FindManualPaymentByReceiptRef. Asserts the sqlc path maps the row correctly
// (the amount_json Money column, the PaymentReference→payment_number redirect
// vs. the orphaned payment_reference column, nullable audit/UUID columns, the
// tags jsonb array, the provider_details jsonb struct), honours RLS
// (cross-tenant GetByID → the payment_not_found DomainError), reproduces the
// (nil, nil) not-found/empty-key shape for FindManualPaymentByReceiptRef, and
// matches the GORM path (parity). The paginated GetByTenant/GetByPayer/
// GetByPayee/GetByStatus/GetByDateRange, the unpaginated-but-still-list
// GetByProperty/GetByContract/GetByInvoice/GetPendingPayments/GetFailedPayments/
// GetRetryablePayments/GetExpiredPayments/GetCommissionPayments, the SUM/GROUP
// BY aggregates (GetPaymentStats, GetPaymentVolumeByPeriod) are deliberately
// NOT exercised here -- they stay on GORM. PaymentRepository.GetByReference
// was removed outright (schema drift -- see payment_sqlc_reader.go).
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
	payAFull   = "eeee0001-0000-0000-0000-000000000001" // tenant A, fully-populated row (GetByID)
	payAExtRef = "eeee0001-0000-0000-0000-000000000002" // tenant A, external_reference set (GetByExternalReference)
	payAManual = "eeee0001-0000-0000-0000-000000000003" // tenant A, provider='manual' (FindManualPaymentByReceiptRef)
	payB       = "eeee0002-0000-0000-0000-000000000001" // tenant B (cross-tenant negative assertion)

	payProperty = "eeee0001-1000-0000-0000-000000000001"
	payPayer    = "eeee0001-1000-0000-0000-000000000002"
	payPayee    = "eeee0001-1000-0000-0000-000000000003"
	payInvoice  = "eeee0001-1000-0000-0000-000000000004"
	payContract = "eeee0001-1000-0000-0000-000000000005"

	// Final deferred-reads phase: a dedicated payer/payee/property/contract/
	// invoice group shared by PAG1..PAG3 below, kept separate from the group
	// above so GetByPayer/GetByPayee/etc.'s totals are exact and unaffected by
	// the GetByID fixtures.
	payPagPayer    = "eeee0001-3000-0000-0000-000000000001"
	payPagPayee    = "eeee0001-3000-0000-0000-000000000002"
	payPagProperty = "eeee0001-3000-0000-0000-000000000003"
	payPagContract = "eeee0001-3000-0000-0000-000000000004"
	payPagInvoice  = "eeee0001-3000-0000-0000-000000000005"

	payPag1 = "eeee0001-4000-0000-0000-000000000001" // tenant A, pending, expired, created 2026-01-01
	payPag2 = "eeee0001-4000-0000-0000-000000000002" // tenant A, failed, commission, created 2026-01-02
	payPag3 = "eeee0001-4000-0000-0000-000000000003" // tenant A, completed, commission, created 2026-01-03
	payPagB = "eeee0001-4000-0000-0000-000000000004" // tenant B, reuses payPagPayer (RLS negative check)
)

func TestPaymentSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_pay_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_pay_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		// Column order/types mirror financial.payments exactly (schema.sql) — the
		// generated Scan() reads SELECT * positionally, so the test table must
		// match the real table's column list and order.
		`CREATE TABLE financial.payments (
		    id uuid DEFAULT public.uuid_generate_v4() NOT NULL PRIMARY KEY,
		    tenant_id uuid NOT NULL,
		    payment_number character varying(100) NOT NULL,
		    invoice_id uuid,
		    property_id uuid,
		    payer_id uuid,
		    payment_type character varying(50) NOT NULL,
		    status character varying(50) DEFAULT 'pending',
		    amount numeric(15,2),
		    currency character varying(3) DEFAULT 'XOF',
		    payment_date date DEFAULT now() NOT NULL,
		    reference_number character varying(255),
		    payment_method_details jsonb,
		    processed_at timestamptz,
		    processor_reference character varying(255),
		    processing_fee numeric(15,2) DEFAULT 0,
		    description text,
		    notes text,
		    receipt_url text,
		    metadata jsonb DEFAULT '{}'::jsonb,
		    created_at timestamptz DEFAULT now(),
		    updated_at timestamptz DEFAULT now(),
		    created_by uuid NOT NULL,
		    updated_by uuid,
		    payment_reference character varying(100),
		    external_reference character varying(255),
		    payment_method character varying(100),
		    provider character varying(100),
		    provider_details jsonb DEFAULT '{}'::jsonb,
		    payee_id uuid,
		    payer_email character varying(255),
		    payer_phone character varying(50),
		    status_history jsonb DEFAULT '[]'::jsonb,
		    initiated_at timestamptz,
		    completed_at timestamptz,
		    expires_at timestamptz,
		    contract_id uuid,
		    category character varying(255),
		    tags jsonb DEFAULT '[]'::jsonb,
		    ip_address character varying(100),
		    user_agent text,
		    device_fingerprint text,
		    compliance_checks jsonb DEFAULT '[]'::jsonb,
		    error_code character varying(100),
		    error_message text,
		    failure_reason text,
		    retry_count integer DEFAULT 0,
		    next_retry_at timestamptz,
		    amount_json jsonb DEFAULT '{}'::jsonb,
		    collection_account_id uuid
		)`,
		`ALTER TABLE financial.payments ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.payments FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.payments
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A, fully-populated row. payment_reference is deliberately set to
		// a DIFFERENT value than payment_number, to prove PaymentReference maps
		// from payment_number (the gorm:"column:payment_number" redirect), not
		// from the orphaned payment_reference column. created_at is pinned
		// (2026-02-01) so the final deferred-reads phase's ORDER BY created_at
		// assertions below are deterministic.
		fmt.Sprintf(`INSERT INTO financial.payments
		    (id, tenant_id, payment_number, invoice_id, property_id, payer_id, payment_type,
		     status, currency, payment_method_details, processed_at, description, metadata,
		     created_by, updated_by, payment_reference, external_reference, payment_method,
		     provider, provider_details, payee_id, payer_email, payer_phone, status_history,
		     initiated_at, completed_at, contract_id, category, tags, ip_address, user_agent,
		     device_fingerprint, compliance_checks, retry_count, amount_json, created_at)
		    VALUES
		    ('%s','%s','PAY-A-0001','%s','%s','%s','rent',
		     'completed','XOF','{"cheque_bank":"BOA"}'::jsonb,'2026-03-16T00:00:00Z','March rent payment','{"note":"full"}'::jsonb,
		     '%s','%s','SHOULD-NOT-BE-READ','EXT-REF-1','card',
		     'stripe','{"provider_id":"pi_123"}'::jsonb,'%s','payer@example.com','+2250700000000','[{"status":"pending"}]'::jsonb,
		     '2026-03-15T00:00:00Z','2026-03-16T00:00:00Z','%s','rent_category','["urgent","reviewed"]'::jsonb,'127.0.0.1','test-agent',
		     'fp-123','[{"check_type":"kyc","result":"pass"}]'::jsonb,2,'{"amount": 500000, "currency": "XOF"}'::jsonb,'2026-02-01T00:00:00Z')`,
			payAFull, tenantA, payInvoice, payProperty, payPayer,
			actor, actor,
			payPayee,
			payContract),

		// Tenant A, external_reference set (non-manual provider).
		fmt.Sprintf(`INSERT INTO financial.payments
		    (id, tenant_id, payment_number, payment_type, status, currency, description,
		     created_by, updated_by, external_reference, provider, amount_json, created_at)
		    VALUES ('%s','%s','PAY-A-0002','rent','completed','XOF','Orange Money payment',
		            '%s','%s','EXT-ORANGE-1','orange_money','{"amount": 25000, "currency": "XOF"}'::jsonb,'2026-02-02T00:00:00Z')`,
			payAExtRef, tenantA, actor, actor),

		// Tenant A, manual invoice-settlement payment (provider='manual').
		fmt.Sprintf(`INSERT INTO financial.payments
		    (id, tenant_id, payment_number, payment_type, status, currency, description,
		     created_by, updated_by, external_reference, provider, amount_json, created_at)
		    VALUES ('%s','%s','PAY-A-0003','rent','completed','XOF','Manual receipt settlement',
		            '%s','%s','RECEIPT-ABC','manual','{"amount": 10000, "currency": "XOF"}'::jsonb,'2026-02-03T00:00:00Z')`,
			payAManual, tenantA, actor, actor),

		// Tenant B, for the cross-tenant negative assertion.
		fmt.Sprintf(`INSERT INTO financial.payments
		    (id, tenant_id, payment_number, payment_type, status, currency, description,
		     created_by, updated_by, amount_json, created_at)
		    VALUES ('%s','%s','PAY-B-0001','rent','completed','XOF','Tenant B row',
		            '%s','%s','{"amount": 1000, "currency": "XOF"}'::jsonb,'2026-02-01T00:00:00Z')`,
			payB, tenantB, actor, actor),

		// --- Final deferred-reads phase fixtures: tenant A, one shared
		// payer/payee/property/contract/invoice group so GetByPayer/GetByPayee/
		// GetByProperty/GetByContract/GetByInvoice all see the same 3-row set,
		// ordered deterministically by created_at.
		fmt.Sprintf(`INSERT INTO financial.payments
		    (id, tenant_id, payment_number, payer_id, payee_id, property_id, contract_id, invoice_id,
		     payment_type, status, currency, created_by, updated_by, amount_json, created_at, expires_at)
		    VALUES ('%s','%s','PAY-A-PAG-1','%s','%s','%s','%s','%s',
		            'rent','pending','XOF','%s','%s','{"amount": 1000, "currency": "XOF"}'::jsonb,'2026-01-01T00:00:00Z','2020-01-01T00:00:00Z')`,
			payPag1, tenantA, payPagPayer, payPagPayee, payPagProperty, payPagContract, payPagInvoice, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.payments
		    (id, tenant_id, payment_number, payer_id, payee_id, property_id, contract_id, invoice_id,
		     payment_type, status, currency, created_by, updated_by, amount_json, created_at)
		    VALUES ('%s','%s','PAY-A-PAG-2','%s','%s','%s','%s','%s',
		            'commission','failed','XOF','%s','%s','{"amount": 2000, "currency": "XOF"}'::jsonb,'2026-01-02T00:00:00Z')`,
			payPag2, tenantA, payPagPayer, payPagPayee, payPagProperty, payPagContract, payPagInvoice, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.payments
		    (id, tenant_id, payment_number, payer_id, payee_id, property_id, contract_id, invoice_id,
		     payment_type, status, currency, created_by, updated_by, amount_json, created_at)
		    VALUES ('%s','%s','PAY-A-PAG-3','%s','%s','%s','%s','%s',
		            'commission','completed','XOF','%s','%s','{"amount": 3000, "currency": "XOF"}'::jsonb,'2026-01-03T00:00:00Z')`,
			payPag3, tenantA, payPagPayer, payPagPayee, payPagProperty, payPagContract, payPagInvoice, actor, actor),

		// Tenant B row that DELIBERATELY reuses tenant A's payer_id — proves
		// GetByPayer's tenant_id predicate (and RLS underneath it) excludes it
		// even though the payer matches.
		fmt.Sprintf(`INSERT INTO financial.payments
		    (id, tenant_id, payment_number, payer_id, payment_type, status, currency,
		     created_by, updated_by, amount_json, created_at)
		    VALUES ('%s','%s','PAY-B-PAG-1','%s','rent','completed','XOF','%s','%s',
		            '{"amount": 999999, "currency": "XOF"}'::jsonb,'2026-01-04T00:00:00Z')`,
			payPagB, tenantB, payPagPayer, actor, actor),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.payments TO %s`, execRole),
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
			fmt.Sprintf(`REVOKE ALL ON financial.payments FROM %s`, execRole),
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
	idFull := sharedDomain.MustParseID(payAFull)
	idB := sharedDomain.MustParseID(payB)

	// database.TenantFromContext(ctx) (not a repository argument) is what
	// getByIDSQLC/getByExternalReferenceSQLC use to scope RLS, since neither
	// carries a tenantID parameter on the domain interface.
	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	reqCtx = database.ContextWithTenant(reqCtx, tenantA)

	// FindManualPaymentByReceiptRef is not part of domain.PaymentRepository (it's
	// a narrower interface satisfied structurally at the call site in
	// invoice_payment_service.go), so the constructor's interface return type
	// must be asserted back to the concrete struct to reach it here.
	sqlcRepo := financialRepos.NewPaymentRepository(pool).(*financialRepos.PaymentRepository)

	t.Run("sqlc GetByID returns the caller's fully-mapped payment", func(t *testing.T) {
		p, err := sqlcRepo.GetByID(reqCtx, idFull)
		require.NoError(t, err)
		require.NotNil(t, p)
		require.Equal(t, payAFull, p.ID.String())
		require.Equal(t, tenantA, p.TenantID.String())
		require.Equal(t, "PAY-A-0001", p.PaymentReference, "PaymentReference must map from payment_number, not the orphaned payment_reference column")
		require.Equal(t, "EXT-REF-1", p.ExternalReference)
		require.Equal(t, int64(500000), p.Amount.Amount, "amount_json Money JSONB must decode")
		require.Equal(t, "XOF", p.Amount.Currency)
		require.Equal(t, "XOF", p.Currency, "nullable varchar currency must decode via .String")
		require.Equal(t, "March rent payment", p.Description)
		require.Equal(t, payPayer, p.PayerID.String())
		require.Equal(t, payPayee, p.PayeeID.String())
		require.Equal(t, "payer@example.com", p.PayerEmail)
		require.Equal(t, "+2250700000000", p.PayerPhone)
		require.Equal(t, financialDomain.PaymentMethod("card"), p.PaymentMethod)
		require.Equal(t, "stripe", p.Provider)
		require.Equal(t, "pi_123", p.ProviderDetails.ProviderID, "provider_details jsonb struct must decode")
		require.Equal(t, financialDomain.PaymentStatus("completed"), p.Status)
		require.NotEmpty(t, p.StatusHistory)
		require.NotNil(t, p.ProcessedAt)
		require.NotNil(t, p.CompletedAt)
		require.Nil(t, p.ExpiresAt, "NULL expires_at must map to nil")
		require.NotNil(t, p.PropertyID)
		require.Equal(t, payProperty, p.PropertyID.String())
		require.NotNil(t, p.ContractID)
		require.Equal(t, payContract, p.ContractID.String())
		require.NotNil(t, p.InvoiceID)
		require.Equal(t, payInvoice, p.InvoiceID.String())
		require.Equal(t, financialDomain.PaymentType("rent"), p.PaymentType)
		require.Equal(t, "rent_category", p.Category)
		require.Equal(t, []string{"urgent", "reviewed"}, p.Tags, "tags jsonb array must decode via stringSliceFromBytes")
		require.NotEmpty(t, p.Metadata)
		require.NotEmpty(t, p.PaymentMethodDetails)
		require.Equal(t, "127.0.0.1", p.IPAddress)
		require.Equal(t, "test-agent", p.UserAgent)
		require.Equal(t, "fp-123", p.DeviceFingerprint)
		require.NotEmpty(t, p.ComplianceChecks)
		require.Equal(t, 2, p.RetryCount)
		require.Nil(t, p.NextRetryAt)
		require.Equal(t, actor, p.CreatedBy.String(), "audit created_by must be mapped")
		require.Equal(t, actor, p.UpdatedBy.String())
		require.False(t, p.InitiatedAt.IsZero(), "initiated_at must decode")
	})

	t.Run("sqlc GetByExternalReference finds the row by external reference", func(t *testing.T) {
		p, err := sqlcRepo.GetByExternalReference(reqCtx, "EXT-ORANGE-1")
		require.NoError(t, err)
		require.NotNil(t, p)
		require.Equal(t, payAExtRef, p.ID.String())
		require.Equal(t, "orange_money", p.Provider)
	})

	t.Run("sqlc GetByExternalReference returns payment_not_found for an unknown reference", func(t *testing.T) {
		got, err := sqlcRepo.GetByExternalReference(reqCtx, "no-such-ext-ref")
		require.Error(t, err)
		require.Nil(t, got)
		var de *sharedDomain.DomainError
		require.True(t, errors.As(err, &de), "must be a DomainError")
		require.Equal(t, "payment_not_found", de.Type)
	})

	t.Run("sqlc FindManualPaymentByReceiptRef finds the manual-provider row by receipt ref", func(t *testing.T) {
		p, err := sqlcRepo.FindManualPaymentByReceiptRef(reqCtx, tA, "RECEIPT-ABC")
		require.NoError(t, err)
		require.NotNil(t, p)
		require.Equal(t, payAManual, p.ID.String())
		require.Equal(t, "manual", p.Provider)
	})

	t.Run("sqlc FindManualPaymentByReceiptRef returns (nil, nil) for an unknown receipt ref", func(t *testing.T) {
		p, err := sqlcRepo.FindManualPaymentByReceiptRef(reqCtx, tA, "no-such-receipt")
		require.NoError(t, err)
		require.Nil(t, p)
	})

	t.Run("sqlc FindManualPaymentByReceiptRef returns (nil, nil) for an empty receipt ref, no query issued", func(t *testing.T) {
		p, err := sqlcRepo.FindManualPaymentByReceiptRef(reqCtx, tA, "")
		require.NoError(t, err)
		require.Nil(t, p)
	})

	t.Run("sqlc GetByID cannot see another tenant's payment (RLS → not found)", func(t *testing.T) {
		got, err := sqlcRepo.GetByID(reqCtx, idB)
		require.Error(t, err, "RLS hides tenant B's row → the GORM path's not-found sentinel")
		require.Nil(t, got)
		var de *sharedDomain.DomainError
		require.True(t, errors.As(err, &de), "must be a DomainError")
		require.Equal(t, "payment_not_found", de.Type)
	})

	// --- Final deferred-reads phase: the remaining paginated/list reads --------
	tPag := sharedDomain.MustParseID(payPagPayer)
	tPagPayee := sharedDomain.MustParseID(payPagPayee)
	tPagProperty := sharedDomain.MustParseID(payPagProperty)
	tPagContract := sharedDomain.MustParseID(payPagContract)
	tPagInvoice := sharedDomain.MustParseID(payPagInvoice)

	t.Run("sqlc GetByTenant paginates newest-first and excludes tenant B", func(t *testing.T) {
		// 6 tenant-A rows total: payAManual(02-03), payAExtRef(02-02),
		// payAFull(02-01), payPag3(01-03), payPag2(01-02), payPag1(01-01).
		page1, total, err := sqlcRepo.GetByTenant(reqCtx, tA, 4, 0)
		require.NoError(t, err)
		require.Equal(t, int64(6), total)
		require.Len(t, page1, 4)
		require.Equal(t, []string{payAManual, payAExtRef, payAFull, payPag3}, idsOf(page1))

		page2, total2, err := sqlcRepo.GetByTenant(reqCtx, tA, 4, 4)
		require.NoError(t, err)
		require.Equal(t, int64(6), total2)
		require.Equal(t, []string{payPag2, payPag1}, idsOf(page2))
	})

	t.Run("sqlc GetByTenant returns a non-nil empty slice for an exhausted offset", func(t *testing.T) {
		empty, total, err := sqlcRepo.GetByTenant(reqCtx, tA, 10, 100)
		require.NoError(t, err)
		require.Equal(t, int64(6), total)
		require.NotNil(t, empty)
		require.Empty(t, empty)
	})

	t.Run("sqlc GetByPayer paginates and tenant_id excludes tenant B despite the same payer_id", func(t *testing.T) {
		page1, total, err := sqlcRepo.GetByPayer(reqCtx, tPag, tA, 2, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total, "must NOT include payPagB (tenant B, same payer_id)")
		require.Equal(t, []string{payPag3, payPag2}, idsOf(page1))

		page2, _, err := sqlcRepo.GetByPayer(reqCtx, tPag, tA, 2, 2)
		require.NoError(t, err)
		require.Equal(t, []string{payPag1}, idsOf(page2))
	})

	t.Run("sqlc GetByPayee paginates", func(t *testing.T) {
		page, total, err := sqlcRepo.GetByPayee(reqCtx, tPagPayee, tA, 10, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total)
		require.Equal(t, []string{payPag3, payPag2, payPag1}, idsOf(page))
	})

	t.Run("sqlc GetByStatus filters to 'completed' and paginates", func(t *testing.T) {
		page, total, err := sqlcRepo.GetByStatus(reqCtx, financialDomain.PaymentStatusCompleted, tA, 10, 0)
		require.NoError(t, err)
		require.Equal(t, int64(4), total, "payAManual, payAExtRef, payAFull, payPag3")
		require.Equal(t, []string{payAManual, payAExtRef, payAFull, payPag3}, idsOf(page))
	})

	t.Run("sqlc GetByDateRange scopes to the given window", func(t *testing.T) {
		from := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
		page, total, err := sqlcRepo.GetByDateRange(reqCtx, tA, from, to, 10, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total)
		require.Equal(t, []string{payPag3, payPag2, payPag1}, idsOf(page))
	})

	t.Run("sqlc GetByProperty/GetByContract/GetByInvoice return the same unpaginated 3-row set", func(t *testing.T) {
		byProperty, err := sqlcRepo.GetByProperty(reqCtx, tPagProperty, tA)
		require.NoError(t, err)
		require.Equal(t, []string{payPag3, payPag2, payPag1}, idsOf(byProperty))

		byContract, err := sqlcRepo.GetByContract(reqCtx, tPagContract, tA)
		require.NoError(t, err)
		require.Equal(t, []string{payPag3, payPag2, payPag1}, idsOf(byContract))

		byInvoice, err := sqlcRepo.GetByInvoice(reqCtx, tPagInvoice, tA)
		require.NoError(t, err)
		require.Equal(t, []string{payPag3, payPag2, payPag1}, idsOf(byInvoice))
	})

	t.Run("sqlc GetPendingPayments returns only payPag1, oldest first, limited", func(t *testing.T) {
		pending, err := sqlcRepo.GetPendingPayments(reqCtx, tA, 10)
		require.NoError(t, err)
		require.Equal(t, []string{payPag1}, idsOf(pending))
	})

	t.Run("sqlc GetFailedPayments returns only payPag2", func(t *testing.T) {
		failed, err := sqlcRepo.GetFailedPayments(reqCtx, tA, 10)
		require.NoError(t, err)
		require.Equal(t, []string{payPag2}, idsOf(failed))
	})

	t.Run("sqlc GetExpiredPayments returns only payPag1 (pending + expires_at in the past)", func(t *testing.T) {
		expired, err := sqlcRepo.GetExpiredPayments(reqCtx, tA)
		require.NoError(t, err)
		require.Equal(t, []string{payPag1}, idsOf(expired))
	})

	t.Run("sqlc GetCommissionPayments returns payPag3 and payPag2 in the date window, newest first", func(t *testing.T) {
		from := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
		commission, err := sqlcRepo.GetCommissionPayments(reqCtx, tA, from, to)
		require.NoError(t, err)
		require.Equal(t, []string{payPag3, payPag2}, idsOf(commission))
	})

	t.Run("sqlc empty result sets are non-nil empty slices, matching GORM Find()", func(t *testing.T) {
		byProperty, err := sqlcRepo.GetByProperty(reqCtx, sharedDomain.NewID(), tA)
		require.NoError(t, err)
		require.NotNil(t, byProperty)
		require.Empty(t, byProperty)

		pending, total, err := sqlcRepo.GetByStatus(reqCtx, financialDomain.PaymentStatusCancelled, tA, 10, 0)
		require.NoError(t, err)
		require.Equal(t, int64(0), total)
		require.NotNil(t, pending)
		require.Empty(t, pending)
	})

	// The GORM parity subtests were removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory).
}

// idsOf extracts payment IDs in order, for order-sensitive slice comparisons.
func idsOf(payments []*financialDomain.Payment) []string {
	ids := make([]string, len(payments))
	for i, p := range payments {
		ids[i] = p.ID.String()
	}
	return ids
}
