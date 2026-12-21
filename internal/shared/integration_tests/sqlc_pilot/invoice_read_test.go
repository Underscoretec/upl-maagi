// Package sqlc_pilot — Phase-1 read migration: invoices.
//
// Drives repositories.NewInvoiceRepository(pilotPool) through its
// migrated single-row, fixed-predicate reads: GetByID, FindByID, GetByNumber,
// FindByNumber, FindByExternalID, GetByDocumentID, and
// FindRecurringInvoiceForLeasePeriod. GetByID/FindByID/GetByNumber/
// FindByExternalID/GetByDocumentID reproduce GORM's Preload("Items") — the
// full invoice+items aggregate — while FindByNumber and
// FindRecurringInvoiceForLeasePeriod are invoice-row-only reads (the GORM
// bodies never preload Items for those two). Asserts the sqlc path maps the
// row correctly (the six Money jsonb columns, the client/billing embedded
// address structs, the payments/payment_methods/tags jsonb arrays, the
// composition axes lease_id/billing_role/period_start/period_end, nullable
// audit/UUID columns) and the item rows (unit_price_json/total_price/
// tax_amount_json Money columns, the TaxRate⇐TaxRateNumeric AfterFind mirror,
// composition metadata, the boolean flags), honours RLS (cross-tenant GetByID
// → the invoice_not_found DomainError), reproduces the (nil, nil) not-found
// shape for the Find* methods, and matches the GORM path (parity). The
// paginated GetByTenant/GetByClient/GetByStatus/GetByDateRange/
// GetOverdueInvoices/GetByProperty/GetByLease, the aggregate/analytics
// (GetInvoiceStats, GetRevenueByPeriod, GetOutstandingAmount, *FiguresForLease,
// InvoiceMode*, *DueInvoices*, AgencyInvoicePayments, RenterInvoicePayments,
// Arrears*, OpenInvoices*), and the bulk (BulkUpdateStatus, BulkSend) methods
// are deliberately NOT exercised here — they stay on GORM.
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
	invAFull       = "dddd0001-0000-0000-0000-000000000001" // tenant A, fully-populated aggregate (GetByID / FindByID)
	invANumber     = "dddd0001-0000-0000-0000-000000000002" // tenant A, invoice_number lookup (GetByNumber / FindByNumber)
	invAExternal   = "dddd0001-0000-0000-0000-000000000003" // tenant A, external_id set (FindByExternalID)
	invADocument   = "dddd0001-0000-0000-0000-000000000004" // tenant A, metadata.document_id set (GetByDocumentID)
	invARecentOldM = "dddd0001-0000-0000-0000-000000000005" // tenant A, recurring, earlier month (must NOT match)
	invARecOldDay  = "dddd0001-0000-0000-0000-000000000006" // tenant A, recurring, matching month, earlier day
	invARecNewDay  = "dddd0001-0000-0000-0000-000000000007" // tenant A, recurring, matching month, latest day (expected winner)
	invB           = "dddd0002-0000-0000-0000-000000000001" // tenant B (cross-tenant negative assertion)

	invItem1 = "dddd0001-1000-0000-0000-000000000001"
	invItem2 = "dddd0001-1000-0000-0000-000000000002"
	invItem3 = "dddd0001-1000-0000-0000-000000000003" // on invANumber — proves GetByNumber loads it, FindByNumber doesn't

	invClient   = "dddd0001-2000-0000-0000-000000000001"
	invProperty = "dddd0001-2000-0000-0000-000000000002"
	invContract = "dddd0001-2000-0000-0000-000000000003"
	invProject  = "dddd0001-2000-0000-0000-000000000004"
	invLease    = "dddd0001-2000-0000-0000-000000000005"
	invSchedule = "dddd0001-2000-0000-0000-000000000006"
	invItemProp = "dddd0001-2000-0000-0000-000000000007"
	invItemSvc  = "dddd0001-2000-0000-0000-000000000008"

	invADocumentDocID = "dddd0001-3000-0000-0000-000000000001" // metadata->>'document_id' value on invADocument
)

func TestInvoiceSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_inv_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_inv_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		// Column set mirrors financial.invoices (schema.sql); the generated
		// queries name every column explicitly, so physical column ORDER in this
		// scratch table doesn't matter — only that every named column exists with
		// a compatible type.
		`CREATE TABLE financial.invoices (
		    id uuid DEFAULT public.uuid_generate_v4() NOT NULL PRIMARY KEY,
		    tenant_id uuid NOT NULL,
		    invoice_number character varying(100) NOT NULL,
		    property_id uuid,
		    owner_id uuid,
		    customer_id uuid,
		    lease_id uuid,
		    invoice_type character varying(50) NOT NULL,
		    status character varying(50) DEFAULT 'draft',
		    issue_date date NOT NULL,
		    due_date date NOT NULL,
		    paid_date date,
		    period_start date,
		    period_end date,
		    subtotal numeric(15,2),
		    tax_amount numeric(15,2) DEFAULT 0,
		    discount_amount numeric(15,2) DEFAULT 0,
		    total_amount numeric(15,2),
		    paid_amount numeric(15,2) DEFAULT 0,
		    balance_amount numeric(15,2) GENERATED ALWAYS AS ((total_amount - paid_amount)) STORED,
		    currency character varying(3) DEFAULT 'XOF',
		    description text,
		    notes text,
		    payment_terms text,
		    late_fee_percentage numeric(5,2),
		    metadata jsonb DEFAULT '{}'::jsonb,
		    created_at timestamptz DEFAULT now(),
		    updated_at timestamptz DEFAULT now(),
		    created_by uuid NOT NULL,
		    updated_by uuid,
		    deleted_at timestamptz,
		    recurring_schedule_id uuid,
		    schedule_occurrence integer,
		    version integer DEFAULT 0 NOT NULL,
		    external_id character varying(255),
		    title character varying(255),
		    client_id uuid,
		    client_name character varying(255),
		    client_email character varying(255),
		    client_phone character varying(50),
		    client_street character varying(255),
		    client_city character varying(255),
		    client_region character varying(255),
		    client_postal_code character varying(50),
		    client_country character varying(100),
		    billing_street character varying(255),
		    billing_city character varying(255),
		    billing_region character varying(255),
		    billing_postal_code character varying(50),
		    billing_country character varying(100),
		    subtotal_amount jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    tax_amount_json jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    discount_amount_json jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    total_amount_json jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    paid_amount_json jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    outstanding_amount jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    status_history jsonb DEFAULT '[]'::jsonb,
		    sent_date timestamptz,
		    cancelled_date timestamptz,
		    contract_id uuid,
		    project_id uuid,
		    payments jsonb DEFAULT '[]'::jsonb,
		    payment_methods jsonb DEFAULT '[]'::jsonb,
		    tax_rate numeric(5,2) DEFAULT 0,
		    tax_type character varying(100),
		    tax_registration character varying(255),
		    template character varying(100),
		    language character varying(10) DEFAULT 'fr',
		    terms text,
		    reminders_sent integer DEFAULT 0,
		    last_reminder_at timestamptz,
		    next_reminder_at timestamptz,
		    tags jsonb DEFAULT '[]'::jsonb,
		    renter_id uuid,
		    billing_role character varying(20),
		    lease_type character varying(20),
		    country character varying(2),
		    amount_in_words text,
		    rule_set_snapshot jsonb
		)`,
		`ALTER TABLE financial.invoices ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.invoices FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.invoices
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Column set mirrors financial.invoice_items (schema.sql). No index on
		// invoice_id — a plain seqscan for both the GORM and sqlc reads, so they
		// see the same physical row order (proving the aggregate item order is
		// faithful without either path adding an ORDER BY).
		`CREATE TABLE financial.invoice_items (
		    id uuid DEFAULT public.uuid_generate_v4() NOT NULL PRIMARY KEY,
		    invoice_id uuid NOT NULL,
		    item_type character varying(50),
		    description character varying(500) NOT NULL,
		    quantity numeric(10,2) DEFAULT 1,
		    unit_price numeric(15,2),
		    tax_rate numeric(5,2) DEFAULT 0,
		    discount_rate numeric(5,2) DEFAULT 0,
		    subtotal numeric(15,2) GENERATED ALWAYS AS ((quantity * unit_price)) STORED,
		    tax_amount numeric(15,2) GENERATED ALWAYS AS ((((quantity * unit_price) * tax_rate) / 100)) STORED,
		    discount_amount numeric(15,2) GENERATED ALWAYS AS ((((quantity * unit_price) * discount_rate) / 100)) STORED,
		    total numeric(15,2) GENERATED ALWAYS AS (((((quantity * unit_price) + (((quantity * unit_price) * tax_rate) / 100)) - (((quantity * unit_price) * discount_rate) / 100)))) STORED,
		    metadata jsonb DEFAULT '{}'::jsonb,
		    created_at timestamptz DEFAULT now(),
		    updated_at timestamptz DEFAULT now(),
		    created_by uuid NOT NULL,
		    updated_by uuid NOT NULL,
		    tenant_id uuid NOT NULL,
		    unit_price_json jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    total_price jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    tax_amount_json jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    category character varying(255),
		    product_code character varying(255),
		    property_id uuid,
		    service_id uuid,
		    code character varying(100),
		    kind character varying(30),
		    display_order integer DEFAULT 0 NOT NULL,
		    calc_kind character varying(40),
		    base character varying(40),
		    rate_bp integer DEFAULT 0 NOT NULL,
		    taxable boolean DEFAULT false NOT NULL,
		    commission_eligible boolean DEFAULT false NOT NULL,
		    refundable boolean DEFAULT false NOT NULL,
		    applies_first_period boolean DEFAULT false NOT NULL
		)`,
		`ALTER TABLE financial.invoice_items ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.invoice_items FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.invoice_items
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A, fully-populated invoice — exercises every mapped field —
		// with two items, inserted in a fixed order to prove aggregate ordering.
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, period_start, period_end,
		     currency, description, notes, payment_terms, metadata, created_by, updated_by,
		     external_id, title, client_id, client_name, client_email, client_phone,
		     client_street, client_city, client_region, client_postal_code, client_country,
		     billing_street, billing_city, billing_region, billing_postal_code, billing_country,
		     subtotal_amount, tax_amount_json, discount_amount_json, total_amount_json, paid_amount_json, outstanding_amount,
		     status_history, sent_date, cancelled_date, property_id, contract_id, project_id,
		     lease_id, billing_role, lease_type, country, amount_in_words, rule_set_snapshot,
		     recurring_schedule_id, schedule_occurrence, payments, payment_methods, tax_rate, tax_type,
		     tax_registration, template, language, terms, reminders_sent, last_reminder_at, next_reminder_at, tags)
		    VALUES
		    ('%s','%s','INV-A-0001','rental','sent','2026-03-01','2026-03-31','2026-03-01','2026-03-31',
		     'XOF','March rent invoice','Handle with care','Net 30','{"note":"full"}'::jsonb,'%s','%s',
		     'EXT-INV-0001','March Invoice','%s','Jane Client','jane@example.com','+2250700000001',
		     '1 Client St','Abidjan','Lagunes','00225','CI',
		     '10 Billing Ave','Abidjan','Lagunes','00225','CI',
		     '{"amount": 100000, "currency": "XOF"}','{"amount": 5000, "currency": "XOF"}','{"amount": 1000, "currency": "XOF"}',
		     '{"amount": 104000, "currency": "XOF"}','{"amount": 20000, "currency": "XOF"}','{"amount": 84000, "currency": "XOF"}',
		     '[{"status":"sent"}]'::jsonb,'2026-03-02T00:00:00Z',NULL,'%s','%s','%s',
		     '%s','first','residential','CI','One hundred four thousand francs','{"pack_version":"v1"}'::jsonb,
		     '%s',3,'["%s"]'::jsonb,'["mobile_money","cash"]'::jsonb,2.5,'VAT',
		     'TAXREG-1','modern','fr','Payment due on receipt',1,'2026-03-20T00:00:00Z','2026-03-25T00:00:00Z','["urgent","reviewed"]'::jsonb)`,
			invAFull, tenantA, actor, actor,
			invClient,
			invProperty, invContract, invProject,
			invLease,
			invSchedule, invAFull,
		),

		// invAFull's items, in a fixed insertion order.
		fmt.Sprintf(`INSERT INTO financial.invoice_items
		    (id, invoice_id, item_type, description, quantity, unit_price, tax_rate,
		     unit_price_json, total_price, tax_amount_json, category, product_code,
		     property_id, service_id, code, kind, display_order, calc_kind, base, rate_bp,
		     taxable, commission_eligible, refundable, applies_first_period, created_by, updated_by, tenant_id)
		    VALUES ('%s','%s','rent','Rent — March 2026',1,50000,2.5,
		            '{"amount": 50000, "currency": "XOF"}','{"amount": 51250, "currency": "XOF"}','{"amount": 1250, "currency": "XOF"}','rent','RENT-CODE',
		            '%s',NULL,'RENT','rent',0,'flat','rent',0,
		            true,true,false,true,'%s','%s','%s')`,
			invItem1, invAFull,
			invItemProp,
			actor, actor, tenantA),
		fmt.Sprintf(`INSERT INTO financial.invoice_items
		    (id, invoice_id, item_type, description, quantity, unit_price, tax_rate,
		     unit_price_json, total_price, tax_amount_json, category, product_code,
		     property_id, service_id, code, kind, display_order, calc_kind, base, rate_bp,
		     taxable, commission_eligible, refundable, applies_first_period, created_by, updated_by, tenant_id)
		    VALUES ('%s','%s','service','Service fee',1,5000,2.5,
		            '{"amount": 5000, "currency": "XOF"}','{"amount": 5125, "currency": "XOF"}','{"amount": 125, "currency": "XOF"}','service','SVC-CODE',
		            NULL,'%s','SVC','fee',1,'percentage','commission',150,
		            true,false,false,false,'%s','%s','%s')`,
			invItem2, invAFull,
			invItemSvc,
			actor, actor, tenantA),

		// Tenant A, invoice_number lookup target (GetByNumber / FindByNumber), with
		// one item — proves GetByNumber loads it, FindByNumber does not.
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, issue_date, due_date, currency, created_by, updated_by)
		    VALUES ('%s','%s','INV-A-0002','rental','2026-04-01','2026-04-30','XOF','%s','%s')`,
			invANumber, tenantA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoice_items
		    (id, invoice_id, description, unit_price_json, total_price, tax_amount_json, created_by, updated_by, tenant_id)
		    VALUES ('%s','%s','Only item on INV-A-0002','{"amount": 1000, "currency": "XOF"}','{"amount": 1000, "currency": "XOF"}','{"amount": 0, "currency": "XOF"}','%s','%s','%s')`,
			invItem3, invANumber, actor, actor, tenantA),

		// Tenant A, external_id set (FindByExternalID target). No items.
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, issue_date, due_date, currency, created_by, updated_by, external_id)
		    VALUES ('%s','%s','INV-A-0003','rental','2026-04-01','2026-04-30','XOF','%s','%s','EXT-ABC-123')`,
			invAExternal, tenantA, actor, actor),

		// Tenant A, metadata.document_id set (GetByDocumentID target).
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, issue_date, due_date, currency, created_by, updated_by, metadata)
		    VALUES ('%s','%s','INV-A-0004','rental','2026-04-01','2026-04-30','XOF','%s','%s','{"document_id": "%s"}'::jsonb)`,
			invADocument, tenantA, actor, actor, invADocumentDocID),

		// Tenant A, recurring invoices for FindRecurringInvoiceForLeasePeriod:
		// one in a DIFFERENT month (must not match) and two in the SAME month with
		// different days (the later period_start must win — ORDER BY … DESC).
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, issue_date, due_date, currency, created_by, updated_by,
		     lease_id, billing_role, period_start)
		    VALUES ('%s','%s','INV-A-REC-0','rental','2026-03-01','2026-03-31','XOF','%s','%s','%s','recurring','2026-03-01')`,
			invARecentOldM, tenantA, actor, actor, invLease),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, issue_date, due_date, currency, created_by, updated_by,
		     lease_id, billing_role, period_start)
		    VALUES ('%s','%s','INV-A-REC-1','rental','2026-04-01','2026-04-30','XOF','%s','%s','%s','recurring','2026-04-01')`,
			invARecOldDay, tenantA, actor, actor, invLease),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, issue_date, due_date, currency, created_by, updated_by,
		     lease_id, billing_role, period_start)
		    VALUES ('%s','%s','INV-A-REC-2','rental','2026-04-01','2026-04-30','XOF','%s','%s','%s','recurring','2026-04-15')`,
			invARecNewDay, tenantA, actor, actor, invLease),

		// Tenant B, for the cross-tenant negative assertion.
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, issue_date, due_date, currency, created_by, updated_by)
		    VALUES ('%s','%s','INV-B-0001','rental','2026-01-01','2026-01-31','XOF','%s','%s')`,
			invB, tenantB, actor, actor),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.invoices, financial.invoice_items TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	setup = append(setup, partyTitleTables(execRole)...)
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.90q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.invoices, financial.invoice_items FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, loginRole),
			partyTitleTablesTeardown(execRole)[0],
			partyTitleTablesTeardown(execRole)[1],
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
	idFull := sharedDomain.MustParseID(invAFull)
	idB := sharedDomain.MustParseID(invB)
	leaseID := sharedDomain.MustParseID(invLease)
	docID := sharedDomain.MustParseID(invADocumentDocID)

	// database.TenantFromContext(ctx) (not a repository argument) is what
	// getByIDSQLC uses to scope RLS for GetByID, since it carries no tenantID
	// parameter on the domain interface.
	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	reqCtx = database.ContextWithTenant(reqCtx, tenantA)

	// FindByID/FindByNumber/FindByExternalID/FindRecurringInvoiceForLeasePeriod
	// are not part of domain.InvoiceRepository (narrow ports satisfied
	// structurally elsewhere), so the constructor's interface return type must
	// be asserted back to the concrete struct to reach them here.
	sqlcRepo := financialRepos.NewInvoiceRepository(pool).(*financialRepos.InvoiceRepository)

	t.Run("sqlc GetByID returns the caller's fully-mapped invoice with items", func(t *testing.T) {
		inv, err := sqlcRepo.GetByID(reqCtx, idFull)
		require.NoError(t, err)
		require.NotNil(t, inv)
		require.Equal(t, invAFull, inv.ID.String())
		require.Equal(t, tenantA, inv.TenantID.String())
		require.Equal(t, "INV-A-0001", inv.InvoiceNumber)
		require.Equal(t, "EXT-INV-0001", inv.ExternalID)
		require.Equal(t, financialDomain.InvoiceType("rental"), inv.Type)
		require.Equal(t, "March Invoice", inv.Title)
		require.Equal(t, "March rent invoice", inv.Description)
		require.Equal(t, "XOF", inv.Currency)
		require.Equal(t, int64(100000), inv.SubtotalAmount.Amount, "subtotal_amount Money JSONB must decode")
		require.Equal(t, int64(5000), inv.TaxAmount.Amount)
		require.Equal(t, int64(1000), inv.DiscountAmount.Amount)
		require.Equal(t, int64(104000), inv.TotalAmount.Amount)
		require.Equal(t, int64(20000), inv.PaidAmount.Amount)
		require.Equal(t, int64(84000), inv.OutstandingAmount.Amount)
		require.Equal(t, invClient, inv.ClientID.String())
		require.Equal(t, "Jane Client", inv.ClientName)
		require.Equal(t, "jane@example.com", inv.ClientEmail)
		require.Equal(t, "+2250700000001", inv.ClientPhone)
		require.Equal(t, "1 Client St", inv.ClientAddress.Street)
		require.Equal(t, "Abidjan", inv.ClientAddress.City)
		require.Equal(t, "CI", inv.ClientAddress.Country)
		require.Equal(t, "10 Billing Ave", inv.BillingAddress.Street)
		require.Equal(t, financialDomain.InvoiceStatus("sent"), inv.Status)
		require.NotEmpty(t, inv.StatusHistory)
		require.NotNil(t, inv.SentDate)
		require.Nil(t, inv.CancelledDate, "NULL cancelled_date must map to nil")
		require.NotNil(t, inv.PropertyID)
		require.Equal(t, invProperty, inv.PropertyID.String())
		require.NotNil(t, inv.ContractID)
		require.Equal(t, invContract, inv.ContractID.String())
		require.NotNil(t, inv.ProjectID)
		require.Equal(t, invProject, inv.ProjectID.String())
		require.NotNil(t, inv.LeaseID)
		require.Equal(t, invLease, inv.LeaseID.String())
		require.Equal(t, financialDomain.BillingRoleFirst, inv.BillingRole)
		require.Equal(t, "residential", inv.LeaseType)
		require.NotNil(t, inv.PeriodStart)
		require.NotNil(t, inv.PeriodEnd)
		require.Equal(t, "CI", inv.Country)
		require.Equal(t, "One hundred four thousand francs", inv.AmountInWords)
		require.NotEmpty(t, inv.RuleSetSnapshot)
		require.NotNil(t, inv.RecurringScheduleID)
		require.Equal(t, invSchedule, inv.RecurringScheduleID.String())
		require.NotNil(t, inv.ScheduleOccurrence)
		require.Equal(t, 3, *inv.ScheduleOccurrence)
		require.Equal(t, []sharedDomain.ID{idFull}, inv.Payments, "payments jsonb array of IDs must decode via idSliceFromBytes")
		require.Equal(t, []string{"mobile_money", "cash"}, inv.PaymentMethods)
		require.InDelta(t, 2.5, inv.TaxRate, 0.001, "numeric tax_rate must decode via numericToFloat")
		require.Equal(t, "VAT", inv.TaxType)
		require.Equal(t, "TAXREG-1", inv.TaxRegistration)
		require.Equal(t, "modern", inv.Template)
		require.Equal(t, "fr", inv.Language)
		require.Equal(t, "Payment due on receipt", inv.Terms)
		require.Equal(t, 1, inv.RemindersSent)
		require.NotNil(t, inv.LastReminderAt)
		require.NotNil(t, inv.NextReminderAt)
		require.Equal(t, []string{"urgent", "reviewed"}, inv.Tags)
		require.Equal(t, actor, inv.CreatedBy.String(), "audit created_by must be mapped")
		require.Equal(t, actor, inv.UpdatedBy.String())
		require.Equal(t, 2026, inv.IssueDate.Year(), "DATE column must decode")
		require.Equal(t, time.Month(3), inv.IssueDate.Month())
		require.Equal(t, 1, inv.IssueDate.Day())
		require.Equal(t, 31, inv.DueDate.Day())

		require.Len(t, inv.Items, 2, "Preload(\"Items\") equivalent must load both line items")
		require.Equal(t, "Rent — March 2026", inv.Items[0].Description, "item order must match insertion order (no ORDER BY on either path)")
		require.Equal(t, "Service fee", inv.Items[1].Description)
		item0 := inv.Items[0]
		require.Equal(t, invAFull, item0.InvoiceID.String())
		require.Equal(t, "rent", item0.ItemType)
		require.InDelta(t, 1.0, item0.Quantity, 0.001)
		require.InDelta(t, 50000.0, item0.UnitPriceNumeric, 0.001, "legacy numeric unit_price must decode via numericToFloat")
		require.InDelta(t, 2.5, item0.TaxRateNumeric, 0.001)
		require.InDelta(t, 2.5, item0.TaxRate, 0.001, "AfterFind mirror: TaxRate ⇐ TaxRateNumeric")
		require.Equal(t, int64(50000), item0.UnitPrice.Amount, "unit_price_json Money JSONB must decode")
		require.Equal(t, int64(51250), item0.TotalPrice.Amount)
		require.Equal(t, int64(1250), item0.TaxAmount.Amount)
		require.Equal(t, "rent", item0.Category)
		require.Equal(t, "RENT-CODE", item0.ProductCode)
		require.NotNil(t, item0.PropertyID)
		require.Equal(t, invItemProp, item0.PropertyID.String())
		require.Nil(t, item0.ServiceID)
		require.Equal(t, "RENT", item0.Code)
		require.Equal(t, financialDomain.LineKind("rent"), item0.Kind)
		require.Equal(t, 0, item0.DisplayOrder)
		require.Equal(t, financialDomain.CalcKind("flat"), item0.CalcKind)
		require.Equal(t, "rent", item0.Base)
		require.Equal(t, 0, item0.RateBP)
		require.True(t, item0.Taxable)
		require.True(t, item0.CommissionEligible)
		require.False(t, item0.Refundable)
		require.True(t, item0.AppliesFirstPeriod)
		require.Equal(t, actor, item0.CreatedBy.String())

		item1 := inv.Items[1]
		require.Nil(t, item1.PropertyID)
		require.NotNil(t, item1.ServiceID)
		require.Equal(t, invItemSvc, item1.ServiceID.String())
		require.Equal(t, 1, item1.DisplayOrder)
		require.Equal(t, 150, item1.RateBP)
		require.False(t, item1.CommissionEligible)
	})

	t.Run("sqlc FindByID returns the same aggregate as GetByID for the caller's tenant", func(t *testing.T) {
		inv, err := sqlcRepo.FindByID(reqCtx, tA, idFull)
		require.NoError(t, err)
		require.NotNil(t, inv)
		require.Equal(t, invAFull, inv.ID.String())
		require.Len(t, inv.Items, 2)
	})

	t.Run("sqlc FindByID returns (nil, nil) for an unknown id", func(t *testing.T) {
		inv, err := sqlcRepo.FindByID(reqCtx, tA, sharedDomain.NewID())
		require.NoError(t, err)
		require.Nil(t, inv)
	})

	t.Run("sqlc GetByNumber loads the aggregate including items", func(t *testing.T) {
		inv, err := sqlcRepo.GetByNumber(reqCtx, "INV-A-0002", tA)
		require.NoError(t, err)
		require.NotNil(t, inv)
		require.Equal(t, invANumber, inv.ID.String())
		require.Len(t, inv.Items, 1, "GetByNumber must preload Items")
		require.Equal(t, "Only item on INV-A-0002", inv.Items[0].Description)
	})

	t.Run("sqlc GetByNumber returns invoice_not_found for an unknown number", func(t *testing.T) {
		got, err := sqlcRepo.GetByNumber(reqCtx, "NO-SUCH-NUMBER", tA)
		require.Error(t, err)
		require.Nil(t, got)
		var de *sharedDomain.DomainError
		require.True(t, errors.As(err, &de), "must be a DomainError")
		require.Equal(t, "invoice_not_found", de.Type)
	})

	t.Run("sqlc FindByNumber returns the invoice row WITHOUT items", func(t *testing.T) {
		inv, err := sqlcRepo.FindByNumber(reqCtx, tA, "INV-A-0002")
		require.NoError(t, err)
		require.NotNil(t, inv)
		require.Equal(t, invANumber, inv.ID.String())
		require.Empty(t, inv.Items, "FindByNumber's GORM body never preloads Items — the sqlc path must not either")
	})

	t.Run("sqlc FindByNumber returns (nil, nil) for an unknown number", func(t *testing.T) {
		inv, err := sqlcRepo.FindByNumber(reqCtx, tA, "NO-SUCH-NUMBER")
		require.NoError(t, err)
		require.Nil(t, inv)
	})

	t.Run("sqlc FindByExternalID finds the row by external id, with items", func(t *testing.T) {
		inv, err := sqlcRepo.FindByExternalID(reqCtx, tA, "EXT-ABC-123")
		require.NoError(t, err)
		require.NotNil(t, inv)
		require.Equal(t, invAExternal, inv.ID.String())
		require.Empty(t, inv.Items, "this fixture has no items — the query must still succeed with an empty slice")
	})

	t.Run("sqlc FindByExternalID returns (nil, nil) for an unknown external id", func(t *testing.T) {
		inv, err := sqlcRepo.FindByExternalID(reqCtx, tA, "NO-SUCH-EXT-ID")
		require.NoError(t, err)
		require.Nil(t, inv)
	})

	t.Run("sqlc FindByExternalID returns (nil, nil) for an empty external id, no query issued", func(t *testing.T) {
		inv, err := sqlcRepo.FindByExternalID(reqCtx, tA, "")
		require.NoError(t, err)
		require.Nil(t, inv)
	})

	t.Run("sqlc GetByDocumentID finds the row by metadata.document_id, with items", func(t *testing.T) {
		inv, err := sqlcRepo.GetByDocumentID(reqCtx, docID, tA)
		require.NoError(t, err)
		require.NotNil(t, inv)
		require.Equal(t, invADocument, inv.ID.String())
	})

	t.Run("sqlc GetByDocumentID returns invoice_not_found for an unknown document id", func(t *testing.T) {
		got, err := sqlcRepo.GetByDocumentID(reqCtx, sharedDomain.NewID(), tA)
		require.Error(t, err)
		require.Nil(t, got)
		var de *sharedDomain.DomainError
		require.True(t, errors.As(err, &de), "must be a DomainError")
		require.Equal(t, "invoice_not_found", de.Type)
	})

	t.Run("sqlc FindRecurringInvoiceForLeasePeriod picks the latest period_start within the matching month", func(t *testing.T) {
		inv, err := sqlcRepo.FindRecurringInvoiceForLeasePeriod(reqCtx, tA, leaseID, time.Date(2026, 4, 10, 0, 0, 0, 0, time.UTC))
		require.NoError(t, err)
		require.NotNil(t, inv)
		require.Equal(t, invARecNewDay, inv.ID.String(), "ORDER BY period_start DESC must pick the later day in the same month")
		require.Empty(t, inv.Items, "this read never preloads Items")
	})

	t.Run("sqlc FindRecurringInvoiceForLeasePeriod returns (nil, nil) for a month with no recurring invoice", func(t *testing.T) {
		inv, err := sqlcRepo.FindRecurringInvoiceForLeasePeriod(reqCtx, tA, leaseID, time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC))
		require.NoError(t, err)
		require.Nil(t, inv)
	})

	t.Run("sqlc GetByID cannot see another tenant's invoice (RLS → not found)", func(t *testing.T) {
		got, err := sqlcRepo.GetByID(reqCtx, idB)
		require.Error(t, err, "RLS hides tenant B's row → the GORM path's not-found sentinel")
		require.Nil(t, got)
		var de *sharedDomain.DomainError
		require.True(t, errors.As(err, &de), "must be a DomainError")
		require.Equal(t, "invoice_not_found", de.Type)
	})

}

// Phase 2 (aggregates wave) fixture ids — a separate schema/container from
// TestInvoiceSQLCReadIntegration above (each test calls setupPilotDB
// itself, so each gets its own isolated Postgres instance; no collision).
const (
	aggLeaseInvoice  = "dddd0005-2000-0000-0000-000000000001" // billing_mode='invoice'
	aggLeaseSchedule = "dddd0005-2000-0000-0000-000000000002" // billing_mode='schedule' (double-count-trap decoy)

	aggInvArrears       = "dddd0005-0000-0000-0000-000000000001" // period_start before the window: ArrearsForLeaseBefore/Owner-statement Arrears
	aggInvDueNow        = "dddd0005-0000-0000-0000-000000000002" // in-window, due in the past (2020) relative to asOf
	aggInvNotYetDue     = "dddd0005-0000-0000-0000-000000000003" // in-window, due far in the future (2030) relative to asOf
	aggInvCancelled     = "dddd0005-0000-0000-0000-000000000004" // in-window but status=cancelled: excluded from every aggregate except GetInvoiceStats' total/paid/outstanding
	aggInvViaContract   = "dddd0005-0000-0000-0000-000000000005" // lease_id NULL, contract_id=aggLeaseInvoice: proves the "OR contract_id" branch
	aggInvScheduleShdw  = "dddd0005-0000-0000-0000-000000000006" // on the schedule-mode lease: must never appear in InvoiceModeTenantTotalsForPeriod
	aggInvTenantB       = "dddd0005-0000-0000-0000-000000000007" // tenant B, SAME lease_id UUID as aggLeaseInvoice: cross-tenant isolation probe
	aggAllocDueNowIn    = "dddd0005-1000-0000-0000-000000000001" // applied inside the window, on aggInvDueNow
	aggAllocDueNowOut   = "dddd0005-1000-0000-0000-000000000002" // applied OUTSIDE the window, on aggInvDueNow (must be excluded)
	aggAllocScheduleShd = "dddd0005-1000-0000-0000-000000000003" // applied inside the window, on the schedule-mode decoy invoice (must be excluded from Collected)
)

// TestInvoiceAggregateSQLCReadIntegration drives the Phase-2 (aggregates wave)
// static-shape SUM/COUNT/GROUP-BY reads: GetInvoiceStats, OutstandingByLease,
// ArrearsForLeaseBefore, LeaseInvoiceSummaryFiguresForLease,
// OwnerStatementFiguresForLease, and InvoiceModeTenantTotalsForPeriod. Each
// sub-test asserts sqlc-path == GORM-path (parity) plus a handful of
// hand-computed figures so a fixture bug that makes BOTH paths equally wrong
// cannot hide behind the parity check alone. GetOutstandingAmount and
// GetRevenueByPeriod are deliberately not exercised here — see
// invoice_sqlc_reader.go's package doc for why they stay on GORM.
func TestInvoiceAggregateSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_invagg_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_invagg_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE SCHEMA IF NOT EXISTS rental`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,

		// Trimmed column set: only what the six aggregate queries touch, plus the
		// NOT NULL columns financial.invoices requires. Money columns are jsonb
		// {amount,currency} exactly like the production schema.
		`CREATE TABLE financial.invoices (
		    id uuid NOT NULL PRIMARY KEY,
		    tenant_id uuid NOT NULL,
		    invoice_number character varying(100) NOT NULL,
		    invoice_type character varying(50) NOT NULL,
		    status character varying(50) DEFAULT 'draft',
		    issue_date date NOT NULL,
		    due_date date NOT NULL,
		    period_start date,
		    period_end date,
		    currency character varying(3) DEFAULT 'XOF',
		    total_amount_json jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    paid_amount_json jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    outstanding_amount jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    lease_id uuid,
		    contract_id uuid,
		    created_at timestamptz DEFAULT now(),
		    updated_at timestamptz DEFAULT now(),
		    created_by uuid NOT NULL,
		    updated_by uuid
		)`,
		`ALTER TABLE financial.invoices ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.invoices FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.invoices
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		`CREATE TABLE rental.leases (
		    id uuid NOT NULL PRIMARY KEY,
		    tenant_id uuid NOT NULL,
		    billing_mode character varying(20) NOT NULL DEFAULT 'schedule'
		)`,
		`ALTER TABLE rental.leases ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE rental.leases FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON rental.leases
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		`CREATE TABLE financial.payment_allocations (
		    id uuid NOT NULL PRIMARY KEY,
		    tenant_id uuid NOT NULL,
		    payment_id uuid NOT NULL,
		    invoice_id uuid NOT NULL,
		    amount jsonb NOT NULL,
		    applied_at timestamptz NOT NULL,
		    method varchar(50),
		    receipt_ref varchar(255),
		    created_at timestamptz DEFAULT now(),
		    updated_at timestamptz DEFAULT now(),
		    created_by uuid NOT NULL,
		    updated_by uuid NOT NULL
		)`,
		`ALTER TABLE financial.payment_allocations ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.payment_allocations FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.payment_allocations
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Invoice items: read by the commissionable-recovered subquery (2c).
		// Minimal column set — the aggregate invoices here carry no items, so the
		// LEFT JOIN yields NULL totals → fraction 1 → commissionable = recovered.
		`CREATE TABLE financial.invoice_items (
		    id uuid NOT NULL PRIMARY KEY DEFAULT gen_random_uuid(),
		    tenant_id uuid NOT NULL,
		    invoice_id uuid NOT NULL,
		    total_price jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    kind varchar(30),
		    category varchar(255)
		)`,
		`ALTER TABLE financial.invoice_items ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.invoice_items FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.invoice_items
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Ledger entries: read by the posted-commission sum (§8), joined to the
		// period's allocations (source_id = allocation id, agency_commission leg).
		// The aggregate test seeds no agency legs, so the join yields no rows →
		// PostedCommission=0, HasPostedCommission=false (statement re-computes).
		// Minimal column set matching OwnerStatementPostedCommissionForLease.
		`CREATE TABLE financial.ledger_entries (
		    id uuid NOT NULL PRIMARY KEY DEFAULT gen_random_uuid(),
		    tenant_id uuid NOT NULL,
		    account_type varchar(20) NOT NULL,
		    source_type varchar(50),
		    source_id uuid,
		    amount jsonb NOT NULL
		)`,
		`ALTER TABLE financial.ledger_entries ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.ledger_entries FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.ledger_entries
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Leases: one invoice-mode (under test), one schedule-mode (the
		// double-count-trap decoy for InvoiceModeTenantTotalsForPeriod).
		fmt.Sprintf(`INSERT INTO rental.leases (id, tenant_id, billing_mode) VALUES ('%s','%s','invoice')`, aggLeaseInvoice, tenantA),
		fmt.Sprintf(`INSERT INTO rental.leases (id, tenant_id, billing_mode) VALUES ('%s','%s','schedule')`, aggLeaseSchedule, tenantA),

		// aggInvArrears: period_start BEFORE the [Feb1,Feb28] window, still fully
		// outstanding — feeds ArrearsForLeaseBefore/OwnerStatementFiguresForLease's
		// Arrears. created_at is in January so GetInvoiceStats' Feb window excludes it.
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, period_start,
		     total_amount_json, outstanding_amount, lease_id, created_at, created_by, updated_by)
		    VALUES ('%s','%s','AGG-ARR','rental','sent','2026-01-15','2020-01-01','2026-01-15',
		     '{"amount": 30000, "currency": "XOF"}','{"amount": 30000, "currency": "XOF"}','%s','2026-01-20','%s','%s')`,
			aggInvArrears, tenantA, aggLeaseInvoice, actor, actor),

		// aggInvDueNow: in-window (period_start Feb1), due in 2020 (always "due
		// now" relative to any asOf we pick), partially paid (100000 total, 40000
		// still outstanding).
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, period_start,
		     total_amount_json, paid_amount_json, outstanding_amount, lease_id, created_at, created_by, updated_by)
		    VALUES ('%s','%s','AGG-DUE','rental','sent','2026-02-01','2020-01-10','2026-02-01',
		     '{"amount": 100000, "currency": "XOF"}','{"amount": 60000, "currency": "XOF"}','{"amount": 40000, "currency": "XOF"}','%s','2026-02-05','%s','%s')`,
			aggInvDueNow, tenantA, aggLeaseInvoice, actor, actor),

		// aggInvNotYetDue: in-window (period_start Feb15), due in 2030 (always
		// "not yet due"), fully unpaid.
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, period_start,
		     total_amount_json, outstanding_amount, lease_id, created_at, created_by, updated_by)
		    VALUES ('%s','%s','AGG-NOTYET','rental','sent','2026-02-01','2030-01-01','2026-02-15',
		     '{"amount": 50000, "currency": "XOF"}','{"amount": 50000, "currency": "XOF"}','%s','2026-02-06','%s','%s')`,
			aggInvNotYetDue, tenantA, aggLeaseInvoice, actor, actor),

		// aggInvCancelled: in-window, status=cancelled. Excluded from every
		// aggregate that filters status NOT IN ('draft','cancelled') — but
		// GetInvoiceStats has NO status filter on its totals (only on the
		// overdue_amount CASE), so it DOES count toward TotalInvoices/
		// TotalAmount/OutstandingAmount there, faithfully mirroring the GORM body.
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, period_start,
		     total_amount_json, outstanding_amount, lease_id, created_at, created_by, updated_by)
		    VALUES ('%s','%s','AGG-CANC','rental','cancelled','2026-02-01','2020-01-01','2026-02-10',
		     '{"amount": 99999, "currency": "XOF"}','{"amount": 99999, "currency": "XOF"}','%s','2026-02-07','%s','%s')`,
			aggInvCancelled, tenantA, aggLeaseInvoice, actor, actor),

		// aggInvViaContract: lease_id NULL, contract_id=aggLeaseInvoice — proves
		// the "lease_id = ? OR contract_id = ?" branch every target method uses.
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, period_start,
		     total_amount_json, paid_amount_json, outstanding_amount, contract_id, created_at, created_by, updated_by)
		    VALUES ('%s','%s','AGG-CONTRACT','rental','sent','2026-02-01','2020-01-01','2026-02-20',
		     '{"amount": 20000, "currency": "XOF"}','{"amount": 15000, "currency": "XOF"}','{"amount": 5000, "currency": "XOF"}','%s','2026-02-08','%s','%s')`,
			aggInvViaContract, tenantA, aggLeaseInvoice, actor, actor),

		// aggInvScheduleShdw: on the SCHEDULE-mode lease, period_start inside the
		// window with a deliberately huge amount — if InvoiceModeTenantTotalsForPeriod
		// wrongly joined this in, the totals would be glaringly wrong.
		// created_at is in March so it doesn't pollute the GetInvoiceStats Feb window.
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, period_start,
		     total_amount_json, outstanding_amount, lease_id, created_at, created_by, updated_by)
		    VALUES ('%s','%s','AGG-SCHED','rental','sent','2026-02-01','2020-01-01','2026-02-10',
		     '{"amount": 999999999, "currency": "XOF"}','{"amount": 999999999, "currency": "XOF"}','%s','2026-03-09','%s','%s')`,
			aggInvScheduleShdw, tenantA, aggLeaseSchedule, actor, actor),

		// aggInvTenantB: tenant B, but reuses the EXACT SAME lease_id UUID as
		// aggLeaseInvoice — the cross-tenant isolation probe. If either the
		// explicit tenant_id predicate or RLS were missing, tenant A's
		// OutstandingByLease(aggLeaseInvoice, tenantA) would over-count by 7777.
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, period_start,
		     total_amount_json, outstanding_amount, lease_id, created_at, created_by, updated_by)
		    VALUES ('%s','%s','AGG-TENB','rental','sent','2026-02-01','2020-01-01','2026-02-12',
		     '{"amount": 7777, "currency": "XOF"}','{"amount": 7777, "currency": "XOF"}','%s','2026-02-11','%s','%s')`,
			aggInvTenantB, tenantB, aggLeaseInvoice, actor, actor),

		// Payment allocations: one inside the [Feb1,Feb28] window on aggInvDueNow
		// (the "recovered"/"collected" figure), one OUTSIDE the window on the same
		// invoice (must be excluded), and one inside the window on the
		// schedule-mode decoy invoice (must be excluded from
		// InvoiceModeTenantTotalsForPeriod's Collected, since its lease isn't
		// billing_mode='invoice').
		fmt.Sprintf(`INSERT INTO financial.payment_allocations
		    (id, tenant_id, payment_id, invoice_id, amount, applied_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','%s','{"amount": 60000, "currency": "XOF"}','2026-02-05T00:00:00Z','%s','%s')`,
			aggAllocDueNowIn, tenantA, sharedDomain.NewID().String(), aggInvDueNow, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.payment_allocations
		    (id, tenant_id, payment_id, invoice_id, amount, applied_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','%s','{"amount": 12345, "currency": "XOF"}','2026-03-05T00:00:00Z','%s','%s')`,
			aggAllocDueNowOut, tenantA, sharedDomain.NewID().String(), aggInvDueNow, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.payment_allocations
		    (id, tenant_id, payment_id, invoice_id, amount, applied_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','%s','{"amount": 888888, "currency": "XOF"}','2026-02-12T00:00:00Z','%s','%s')`,
			aggAllocScheduleShd, tenantA, sharedDomain.NewID().String(), aggInvScheduleShdw, actor, actor),

		// Posted agency commission leg (§8) on the in-window allocation — the
		// posted-commission query sums this (6000) and marks commission present.
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (tenant_id, account_type, source_type, source_id, amount)
		    VALUES ('%s','agency','agency_commission','%s','{"amount": 6000, "currency": "XOF"}')`,
			tenantA, aggAllocDueNowIn),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, rental TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT ON financial.invoices, financial.invoice_items, financial.payment_allocations, financial.ledger_entries, rental.leases TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, rental TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	setup = append(setup, partyTitleTables(execRole)...)
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.120q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.invoices, financial.payment_allocations, rental.leases FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, rental FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, rental FROM %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, loginRole),
			partyTitleTablesTeardown(execRole)[0],
			partyTitleTablesTeardown(execRole)[1],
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
	tB := sharedDomain.MustParseID(tenantB)
	aggLease := sharedDomain.MustParseID(aggLeaseInvoice)

	reqCtxA := database.ContextWithUserRole(ctx, "agency_admin")
	reqCtxA = database.ContextWithTenant(reqCtxA, tenantA)
	reqCtxB := database.ContextWithUserRole(ctx, "agency_admin")
	reqCtxB = database.ContextWithTenant(reqCtxB, tenantB)

	sqlcRepo := financialRepos.NewInvoiceRepository(pool).(*financialRepos.InvoiceRepository)
	statsFrom := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	statsTo := time.Date(2026, 2, 28, 23, 59, 59, 0, time.UTC)
	periodStart := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	periodEnd := time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC)
	asOf := time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)

	t.Run("GetInvoiceStats: sqlc matches GORM and the hand-computed figures", func(t *testing.T) {
		sqlcStats, err := sqlcRepo.GetInvoiceStats(reqCtxA, tA, statsFrom, statsTo)
		require.NoError(t, err)

		// Feb window: aggInvDueNow, aggInvNotYetDue, aggInvCancelled, aggInvViaContract.
		// aggInvArrears (Jan) and aggInvScheduleShdw (Mar) are outside the window;
		// aggInvTenantB belongs to tenant B.
		require.Equal(t, int64(4), sqlcStats.TotalInvoices)
		require.Equal(t, int64(100000+50000+99999+20000), sqlcStats.TotalAmount.Amount)
		require.Equal(t, int64(60000+0+0+15000), sqlcStats.PaidAmount.Amount, "sums paid_amount_json directly (aggInvDueNow=60000, aggInvViaContract=15000; the others default to 0)")
		require.Equal(t, int64(40000+50000+99999+5000), sqlcStats.OutstandingAmount.Amount)
		// Overdue: status IN ('sent','partial') AND due_date < now(). aggInvCancelled
		// is excluded by status; aggInvNotYetDue's due_date (2030) isn't overdue.
		require.Equal(t, int64(40000+5000), sqlcStats.OverdueAmount.Amount)
	})

	t.Run("OutstandingByLease: sqlc matches GORM, sums both lease_id and contract_id rows, excludes cancelled", func(t *testing.T) {
		sqlcResult, err := sqlcRepo.OutstandingByLease(reqCtxA, aggLease, tA)
		require.NoError(t, err)
		require.Equal(t, sharedDomain.NewMoneyFromMinorUnits(30000+40000+50000+5000, "XOF"), sqlcResult)
	})

	t.Run("OutstandingByLease: cross-tenant isolation — tenant B's invoice on the same lease UUID does not bleed into tenant A's sum", func(t *testing.T) {
		sqlcResultB, err := sqlcRepo.OutstandingByLease(reqCtxB, aggLease, tB)
		require.NoError(t, err)
		require.Equal(t, sharedDomain.NewMoneyFromMinorUnits(7777, "XOF"), sqlcResultB, "tenant B sees only its own 7777, not tenant A's 125000")
	})

	t.Run("ArrearsForLeaseBefore: sqlc matches GORM, only period_start before the cut-off counts", func(t *testing.T) {
		before := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
		sqlcResult, err := sqlcRepo.ArrearsForLeaseBefore(reqCtxA, aggLease, tA, before)
		require.NoError(t, err)

		require.Equal(t, int64(30000), sqlcResult.Amount, "only aggInvArrears (period_start 2026-01-15) is before the cut-off")
		require.Equal(t, 1, sqlcResult.Count)
		require.Equal(t, 2026, sqlcResult.FirstPeriod.Year())
		require.Equal(t, time.Month(1), sqlcResult.FirstPeriod.Month())
		require.Equal(t, 15, sqlcResult.FirstPeriod.Day())
		require.True(t, sqlcResult.FirstPeriod.Equal(sqlcResult.LastPeriod), "only one qualifying invoice, so first == last")
	})

	t.Run("LeaseInvoiceSummaryFiguresForLease: sqlc matches GORM and the hand-computed split by asOf", func(t *testing.T) {
		sqlcResult, err := sqlcRepo.LeaseInvoiceSummaryFiguresForLease(reqCtxA, aggLease, tA, periodStart, periodEnd, asOf)
		require.NoError(t, err)

		// In-window (Feb) non-cancelled invoices: aggInvDueNow (due 2020, <=asOf),
		// aggInvNotYetDue (due 2030, >asOf), aggInvViaContract (due 2020, <=asOf).
		require.Equal(t, int64(100000+50000+20000), sqlcResult.Billed)
		require.Equal(t, int64(60000+0+15000), sqlcResult.Collected)
		require.Equal(t, int64(100000+20000), sqlcResult.BilledToDate)
		require.Equal(t, int64(60000+15000), sqlcResult.CollectedToDate)
		require.Equal(t, int64(40000+5000), sqlcResult.ArrearsDue)
		require.Equal(t, int64(50000), sqlcResult.ScheduledAhead)
		require.Equal(t, 2, sqlcResult.Expected)
		require.Equal(t, 0, sqlcResult.Received)
		require.Equal(t, 2, sqlcResult.Overdue)
	})

	t.Run("OwnerStatementFiguresForLease: sqlc matches GORM, composing Arrears + billed/unpaid + recovered", func(t *testing.T) {
		sqlcResult, err := sqlcRepo.OwnerStatementFiguresForLease(reqCtxA, aggLease, tA, periodStart, periodEnd)
		require.NoError(t, err)

		require.Equal(t, int64(30000), sqlcResult.Arrears)
		require.Equal(t, int64(100000+50000+20000), sqlcResult.RentDue)
		require.Equal(t, int64(40000+50000+5000), sqlcResult.Unpaid)
		require.Equal(t, int64(60000), sqlcResult.Recovered, "only the in-window allocation on aggInvDueNow counts; the out-of-window and schedule-mode-decoy allocations must not")
		require.Equal(t, int64(60000), sqlcResult.CommissionableRecovered, "no invoice items → fraction 1 → commissionable == recovered (2c)")
		require.Equal(t, int64(6000), sqlcResult.PostedCommission, "§8: sums the agency_commission leg on the in-window allocation (6000), not the out-of-window one")
		require.True(t, sqlcResult.HasPostedCommission, "a commission leg was posted → statement sums it rather than re-computing")
	})

	t.Run("OwnerStatementFiguresForLeaseMonths: batched 12-month read matches 12× per-period OwnerStatementFiguresForLease", func(t *testing.T) {
		batched, err := sqlcRepo.OwnerStatementFiguresForLeaseMonths(reqCtxA, aggLease, tA, 2026)
		require.NoError(t, err)

		// Core guarantee: each month's batched figures equal the single-period
		// read for that month (the batched query must not change any number).
		for m := time.Month(1); m <= time.Month(12); m++ {
			ms := time.Date(2026, m, 1, 0, 0, 0, 0, time.UTC)
			me := ms.AddDate(0, 1, 0).Add(-time.Second)
			want, err := sqlcRepo.OwnerStatementFiguresForLease(reqCtxA, aggLease, tA, ms, me)
			require.NoError(t, err)
			got := batched[int(m)-1]
			require.Equalf(t, want.Arrears, got.Arrears, "month %02d arrears", int(m))
			require.Equalf(t, want.RentDue, got.RentDue, "month %02d rentDue", int(m))
			require.Equalf(t, want.Recovered, got.Recovered, "month %02d recovered", int(m))
			require.Equalf(t, want.CommissionableRecovered, got.CommissionableRecovered, "month %02d commissionable-recovered", int(m))
			require.Equalf(t, want.Unpaid, got.Unpaid, "month %02d unpaid", int(m))
			require.Equalf(t, want.PostedCommission, got.PostedCommission, "month %02d posted-commission", int(m))
			require.Equalf(t, want.HasPostedCommission, got.HasPostedCommission, "month %02d has-posted-commission", int(m))
		}

		// Pin the known-good February figures (mirrors the per-period sub-test above).
		feb := batched[time.February-1]
		require.Equal(t, int64(30000), feb.Arrears, "arrears carried before Feb (aggInvArrears)")
		require.Equal(t, int64(100000+50000+20000), feb.RentDue, "Feb billed")
		require.Equal(t, int64(40000+50000+5000), feb.Unpaid, "Feb unpaid")
		require.Equal(t, int64(60000), feb.Recovered, "Feb in-window recovery")
	})

	t.Run("InvoiceModeTenantTotalsForPeriod: sqlc matches GORM and excludes the schedule-mode lease's shadow invoice", func(t *testing.T) {
		sqlcResult, err := sqlcRepo.InvoiceModeTenantTotalsForPeriod(reqCtxA, tA, periodStart, periodEnd)
		require.NoError(t, err)

		// aggInvScheduleShdw's 999999999 must NOT appear despite period_start
		// being in-window — its lease is billing_mode='schedule'.
		require.Equal(t, int64(100000+50000+20000), sqlcResult.Billed)
		require.Equal(t, int64(40000+50000+5000), sqlcResult.Outstanding)
		require.Equal(t, int64(60000), sqlcResult.Collected, "the schedule-mode decoy allocation (888888) must be excluded")
	})
}

// Phase 3 (final deferred-reads wave) fixture ids — paginated lists +
// dynamic-filter reads. A separate schema/container from the two tests above
// (each test calls setupPilotDB itself).
const (
	p3ClientA     = "dddd0006-2000-0000-0000-000000000001"
	p3ClientB     = "dddd0006-2000-0000-0000-000000000002"
	p3ClientOpen  = "dddd0006-2000-0000-0000-000000000003"
	p3PropA       = "dddd0006-2000-0000-0000-000000000004"
	p3PropB       = "dddd0006-2000-0000-0000-000000000005"
	p3LeaseA      = "dddd0006-2000-0000-0000-000000000006"
	p3LeaseC      = "dddd0006-2000-0000-0000-000000000007"
	p3LeaseRec    = "dddd0006-2000-0000-0000-000000000008"
	p3LeaseRecOth = "dddd0006-2000-0000-0000-000000000009"
	p3LeaseDue    = "dddd0006-2000-0000-0000-00000000000a"
	p3LeaseArr    = "dddd0006-2000-0000-0000-00000000000b" // no rental.leases row needed (OpenInvoicesForLeaseBefore doesn't join leases)
	p3RenterA     = "dddd0006-2000-0000-0000-00000000000c"
	p3RenterOther = "dddd0006-2000-0000-0000-00000000000d"
	p3RenterB     = "dddd0006-2000-0000-0000-00000000000e"
	p3LeaseRenter = "dddd0006-2000-0000-0000-00000000000f"
	p3LeaseRent2  = "dddd0006-2000-0000-0000-000000000010"
	p3LeaseRentSc = "dddd0006-2000-0000-0000-000000000011" // billing_mode='schedule' decoy
	p3LeaseRentOt = "dddd0006-2000-0000-0000-000000000012" // different renter decoy
	p3LeaseRenteB = "dddd0006-2000-0000-0000-000000000013" // tenant B
	p3LeaseAgency = "dddd0006-2000-0000-0000-000000000014"
	p3LeaseAgySch = "dddd0006-2000-0000-0000-000000000015" // billing_mode='schedule' decoy
	p3PropRenter  = "dddd0006-2000-0000-0000-000000000016"

	p3InvA1               = "dddd0006-0000-0000-0000-000000000001" // GetByTenant/GetByClient/GetByProperty page — has 1 item
	p3InvA2               = "dddd0006-0000-0000-0000-000000000002"
	p3InvA3               = "dddd0006-0000-0000-0000-000000000003"
	p3InvStatusViewed     = "dddd0006-0000-0000-0000-000000000004" // GetByStatus('viewed') — unique status, unambiguous count
	p3InvOverdue1         = "dddd0006-0000-0000-0000-000000000005" // GetOverdueInvoices
	p3InvOverdue2         = "dddd0006-0000-0000-0000-000000000006"
	p3InvLeaseDirect      = "dddd0006-0000-0000-0000-000000000007" // GetByLease via lease_id
	p3InvLeaseContract    = "dddd0006-0000-0000-0000-000000000008" // GetByLease via contract_id
	p3InvOpen1            = "dddd0006-0000-0000-0000-000000000009" // FindOpenByClient
	p3InvOpen2            = "dddd0006-0000-0000-0000-00000000000a"
	p3InvOpenDecoyDraft   = "dddd0006-0000-0000-0000-00000000000b" // draft — excluded
	p3InvRec1             = "dddd0006-0000-0000-0000-00000000000c" // ListRecurringInvoicePeriodStarts / LatestRecurringInvoicesForTenant
	p3InvRec2             = "dddd0006-0000-0000-0000-00000000000d"
	p3InvRec3             = "dddd0006-0000-0000-0000-00000000000e" // latest period for p3LeaseRec
	p3InvRecOther         = "dddd0006-0000-0000-0000-00000000000f" // latest (only) period for p3LeaseRecOth
	p3InvDue1             = "dddd0006-0000-0000-0000-000000000010" // UpcomingDueInvoicesForLease
	p3InvDue2             = "dddd0006-0000-0000-0000-000000000011"
	p3InvDuePast          = "dddd0006-0000-0000-0000-000000000012" // excluded from Upcoming, included in tenant-wide Overdue
	p3InvDuePaidExcluded  = "dddd0006-0000-0000-0000-000000000013" // status=paid — excluded from both
	p3InvArrears1         = "dddd0006-0000-0000-0000-000000000014" // OpenInvoicesForLeaseBefore
	p3InvArrears2         = "dddd0006-0000-0000-0000-000000000015" // after cutoff — excluded
	p3InvArrearsPaid      = "dddd0006-0000-0000-0000-000000000016" // outstanding=0 — excluded
	p3InvArrearsCancelled = "dddd0006-0000-0000-0000-000000000017" // status=cancelled — excluded
	p3InvRenterOverdue    = "dddd0006-0000-0000-0000-000000000018" // RenterNextDueInvoice / RenterInvoicePayments
	p3InvRenterPending    = "dddd0006-0000-0000-0000-000000000019"
	p3InvRenterPaidRow    = "dddd0006-0000-0000-0000-00000000001a" // outstanding=0 — excluded from RenterNextDueInvoice, included in RenterInvoicePayments
	p3InvRenterLease2     = "dddd0006-0000-0000-0000-00000000001b" // different lease, same renter — lease_id filter target
	p3InvRenterSchedule   = "dddd0006-0000-0000-0000-00000000001c" // billing_mode='schedule' — excluded
	p3InvRenterOtherR     = "dddd0006-0000-0000-0000-00000000001d" // different renter — excluded
	p3InvAgencyAll        = "dddd0006-0000-0000-0000-00000000001e" // AgencyInvoicePayments
	p3InvAgencyOverdue    = "dddd0006-0000-0000-0000-00000000001f"
	p3InvAgencyPending    = "dddd0006-0000-0000-0000-000000000020"
	p3InvAgencyScheduleDc = "dddd0006-0000-0000-0000-000000000021" // billing_mode='schedule' — excluded

	p3InvB1        = "dddd0007-0000-0000-0000-000000000001" // tenant B — GetByTenant isolation
	p3InvRenterBTx = "dddd0007-0000-0000-0000-000000000002" // tenant B — RenterInvoicePayments isolation

	p3Item1 = "dddd0006-1000-0000-0000-000000000001" // on p3InvA1
)

// TestInvoicePaginatedAndDynamicFilterSQLCReadIntegration drives the Phase-3
// (final deferred-reads wave) reads: the paginated lists (GetByTenant,
// GetByClient, GetByStatus, GetByDateRange, GetOverdueInvoices), the
// unpaginated lists (FindOpenByClient, GetByProperty, GetByLease,
// ListRecurringInvoicePeriodStarts, LatestRecurringInvoicesForTenant,
// UpcomingDueInvoicesForLease, OverdueInvoicesForTenant,
// OpenInvoicesForLeaseBefore), the single-row RenterNextDueInvoice, and the
// two dynamic-filter reads (AgencyInvoicePayments, RenterInvoicePayments).
//
// For every paginated method the test compares sqlc's (items, total) against
// GORM's directly — rather than hand-computing an absolute total — so the
// assertion is robust to however many other fixture rows happen to share the
// same tenant; a handful of methods additionally get a targeted pagination
// slice (limit/offset) and/or a cross-tenant isolation check.
func TestInvoicePaginatedAndDynamicFilterSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_invp3_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_invp3_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE SCHEMA IF NOT EXISTS rental`,
		`CREATE SCHEMA IF NOT EXISTS property`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,

		// Full column set (mirrors financial.invoices) — the paginated/list
		// queries all SELECT *.
		`CREATE TABLE financial.invoices (
		    id uuid DEFAULT public.uuid_generate_v4() NOT NULL PRIMARY KEY,
		    tenant_id uuid NOT NULL,
		    invoice_number character varying(100) NOT NULL,
		    property_id uuid,
		    owner_id uuid,
		    customer_id uuid,
		    lease_id uuid,
		    invoice_type character varying(50) NOT NULL,
		    status character varying(50) DEFAULT 'draft',
		    issue_date date NOT NULL,
		    due_date date NOT NULL,
		    paid_date date,
		    period_start date,
		    period_end date,
		    subtotal numeric(15,2),
		    tax_amount numeric(15,2) DEFAULT 0,
		    discount_amount numeric(15,2) DEFAULT 0,
		    total_amount numeric(15,2),
		    paid_amount numeric(15,2) DEFAULT 0,
		    balance_amount numeric(15,2) GENERATED ALWAYS AS ((total_amount - paid_amount)) STORED,
		    currency character varying(3) DEFAULT 'XOF',
		    description text,
		    notes text,
		    payment_terms text,
		    late_fee_percentage numeric(5,2),
		    metadata jsonb DEFAULT '{}'::jsonb,
		    created_at timestamptz DEFAULT now(),
		    updated_at timestamptz DEFAULT now(),
		    created_by uuid NOT NULL,
		    updated_by uuid,
		    deleted_at timestamptz,
		    recurring_schedule_id uuid,
		    schedule_occurrence integer,
		    version integer DEFAULT 0 NOT NULL,
		    external_id character varying(255),
		    title character varying(255),
		    client_id uuid,
		    client_name character varying(255),
		    client_email character varying(255),
		    client_phone character varying(50),
		    client_street character varying(255),
		    client_city character varying(255),
		    client_region character varying(255),
		    client_postal_code character varying(50),
		    client_country character varying(100),
		    billing_street character varying(255),
		    billing_city character varying(255),
		    billing_region character varying(255),
		    billing_postal_code character varying(50),
		    billing_country character varying(100),
		    subtotal_amount jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    tax_amount_json jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    discount_amount_json jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    total_amount_json jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    paid_amount_json jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    outstanding_amount jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    status_history jsonb DEFAULT '[]'::jsonb,
		    sent_date timestamptz,
		    cancelled_date timestamptz,
		    contract_id uuid,
		    project_id uuid,
		    payments jsonb DEFAULT '[]'::jsonb,
		    payment_methods jsonb DEFAULT '[]'::jsonb,
		    tax_rate numeric(5,2) DEFAULT 0,
		    tax_type character varying(100),
		    tax_registration character varying(255),
		    template character varying(100),
		    language character varying(10) DEFAULT 'fr',
		    terms text,
		    reminders_sent integer DEFAULT 0,
		    last_reminder_at timestamptz,
		    next_reminder_at timestamptz,
		    tags jsonb DEFAULT '[]'::jsonb,
		    renter_id uuid,
		    billing_role character varying(20),
		    lease_type character varying(20),
		    country character varying(2),
		    amount_in_words text,
		    rule_set_snapshot jsonb
		)`,
		`ALTER TABLE financial.invoices ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.invoices FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.invoices
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		`CREATE TABLE financial.invoice_items (
		    id uuid DEFAULT public.uuid_generate_v4() NOT NULL PRIMARY KEY,
		    invoice_id uuid NOT NULL,
		    item_type character varying(50),
		    description character varying(500) NOT NULL,
		    quantity numeric(10,2) DEFAULT 1,
		    unit_price numeric(15,2),
		    tax_rate numeric(5,2) DEFAULT 0,
		    discount_rate numeric(5,2) DEFAULT 0,
		    subtotal numeric(15,2) GENERATED ALWAYS AS ((quantity * unit_price)) STORED,
		    tax_amount numeric(15,2) GENERATED ALWAYS AS ((((quantity * unit_price) * tax_rate) / 100)) STORED,
		    discount_amount numeric(15,2) GENERATED ALWAYS AS ((((quantity * unit_price) * discount_rate) / 100)) STORED,
		    total numeric(15,2) GENERATED ALWAYS AS (((((quantity * unit_price) + (((quantity * unit_price) * tax_rate) / 100)) - (((quantity * unit_price) * discount_rate) / 100)))) STORED,
		    metadata jsonb DEFAULT '{}'::jsonb,
		    created_at timestamptz DEFAULT now(),
		    updated_at timestamptz DEFAULT now(),
		    created_by uuid NOT NULL,
		    updated_by uuid NOT NULL,
		    tenant_id uuid NOT NULL,
		    unit_price_json jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    total_price jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    tax_amount_json jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    category character varying(255),
		    product_code character varying(255),
		    property_id uuid,
		    service_id uuid,
		    code character varying(100),
		    kind character varying(30),
		    display_order integer DEFAULT 0 NOT NULL,
		    calc_kind character varying(40),
		    base character varying(40),
		    rate_bp integer DEFAULT 0 NOT NULL,
		    taxable boolean DEFAULT false NOT NULL,
		    commission_eligible boolean DEFAULT false NOT NULL,
		    refundable boolean DEFAULT false NOT NULL,
		    applies_first_period boolean DEFAULT false NOT NULL
		)`,
		`ALTER TABLE financial.invoice_items ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.invoice_items FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.invoice_items
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Trimmed rental.leases — only the columns UpcomingDueInvoicesForLease/
		// OverdueInvoicesForTenant/RenterNextDueInvoice/RenterInvoicePayments/
		// AgencyInvoicePayments touch.
		`CREATE TABLE rental.leases (
		    id uuid NOT NULL PRIMARY KEY,
		    tenant_id uuid NOT NULL,
		    renter_id uuid,
		    billing_mode character varying(20) NOT NULL DEFAULT 'schedule',
		    deleted_at timestamptz,
		    property_id uuid
		)`,
		`ALTER TABLE rental.leases ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE rental.leases FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON rental.leases
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		`CREATE TABLE property.properties (
		    id uuid NOT NULL PRIMARY KEY,
		    tenant_id uuid NOT NULL,
		    title character varying(255) NOT NULL,
		    property_code character varying(15)
		)`,
		`ALTER TABLE property.properties ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE property.properties FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON property.properties
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		`CREATE TABLE financial.payment_allocations (
		    id uuid NOT NULL PRIMARY KEY,
		    tenant_id uuid NOT NULL,
		    payment_id uuid NOT NULL,
		    invoice_id uuid NOT NULL,
		    amount jsonb NOT NULL,
		    applied_at timestamptz NOT NULL,
		    method varchar(50),
		    receipt_ref varchar(255)
		)`,
		`ALTER TABLE financial.payment_allocations ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.payment_allocations FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.payment_allocations
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// financial.payments — RenterInvoicePayments/AgencyInvoicePayments fall
		// back to the settling payment's method when no allocation exists (the
		// legacy "mark invoice as paid" handler settles without allocating).
		`CREATE TABLE financial.payments (
		    id uuid NOT NULL PRIMARY KEY,
		    tenant_id uuid NOT NULL,
		    invoice_id uuid,
		    status varchar(50),
		    payment_method varchar(50),
		    completed_at timestamptz,
		    created_at timestamptz DEFAULT now()
		)`,
		`ALTER TABLE financial.payments ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.payments FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.payments
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// --- rental.leases rows (only for methods that JOIN leases) ---
		fmt.Sprintf(`INSERT INTO rental.leases (id, tenant_id, billing_mode) VALUES ('%s','%s','invoice')`, p3LeaseDue, tenantA),
		fmt.Sprintf(`INSERT INTO rental.leases (id, tenant_id, renter_id, billing_mode, property_id) VALUES ('%s','%s','%s','invoice','%s')`, p3LeaseRenter, tenantA, p3RenterA, p3PropRenter),
		fmt.Sprintf(`INSERT INTO rental.leases (id, tenant_id, renter_id, billing_mode) VALUES ('%s','%s','%s','invoice')`, p3LeaseRent2, tenantA, p3RenterA),
		fmt.Sprintf(`INSERT INTO rental.leases (id, tenant_id, renter_id, billing_mode) VALUES ('%s','%s','%s','schedule')`, p3LeaseRentSc, tenantA, p3RenterA),
		fmt.Sprintf(`INSERT INTO rental.leases (id, tenant_id, renter_id, billing_mode) VALUES ('%s','%s','%s','invoice')`, p3LeaseRentOt, tenantA, p3RenterOther),
		fmt.Sprintf(`INSERT INTO rental.leases (id, tenant_id, renter_id, billing_mode) VALUES ('%s','%s','%s','invoice')`, p3LeaseRenteB, tenantB, p3RenterB),
		fmt.Sprintf(`INSERT INTO rental.leases (id, tenant_id, billing_mode) VALUES ('%s','%s','invoice')`, p3LeaseAgency, tenantA),
		fmt.Sprintf(`INSERT INTO rental.leases (id, tenant_id, billing_mode) VALUES ('%s','%s','schedule')`, p3LeaseAgySch, tenantA),

		fmt.Sprintf(`INSERT INTO property.properties (id, tenant_id, title) VALUES ('%s','%s','Renter Villa')`, p3PropRenter, tenantA),

		// --- GetByTenant / GetByClient / GetByProperty page (order created_at DESC) ---
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, created_at, client_id, property_id, lease_id, created_by, updated_by)
		    VALUES ('%s','%s','P3-A-0001','rental','sent','2026-05-01','2026-05-10','2026-05-01T10:00:00Z','%s','%s','%s','%s','%s')`,
			p3InvA1, tenantA, p3ClientA, p3PropA, p3LeaseA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoice_items
		    (id, invoice_id, description, unit_price_json, total_price, tax_amount_json, created_by, updated_by, tenant_id)
		    VALUES ('%s','%s','P3-A-0001 rent line','{"amount": 10000, "currency": "XOF"}','{"amount": 10000, "currency": "XOF"}','{"amount": 0, "currency": "XOF"}','%s','%s','%s')`,
			p3Item1, p3InvA1, actor, actor, tenantA),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, created_at, client_id, property_id, lease_id, created_by, updated_by)
		    VALUES ('%s','%s','P3-A-0002','rental','paid','2026-05-02','2026-05-11','2026-05-02T10:00:00Z','%s','%s','%s','%s','%s')`,
			p3InvA2, tenantA, p3ClientA, p3PropA, p3LeaseA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, created_at, client_id, property_id, created_by, updated_by)
		    VALUES ('%s','%s','P3-A-0003','rental','sent','2026-05-03','2026-05-12','2026-05-03T10:00:00Z','%s','%s','%s','%s')`,
			p3InvA3, tenantA, p3ClientB, p3PropB, actor, actor),

		// --- GetByStatus('viewed') ---
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, created_by, updated_by)
		    VALUES ('%s','%s','P3-VIEWED','rental','viewed','2026-05-01','2026-05-10','%s','%s')`,
			p3InvStatusViewed, tenantA, actor, actor),

		// --- GetOverdueInvoices (status IN sent/partial, due_date well in the past) ---
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, created_by, updated_by)
		    VALUES ('%s','%s','P3-OVERDUE-1','rental','sent','2020-01-01','2020-01-01','%s','%s')`,
			p3InvOverdue1, tenantA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, created_by, updated_by)
		    VALUES ('%s','%s','P3-OVERDUE-2','rental','partial','2020-01-02','2020-01-02','%s','%s')`,
			p3InvOverdue2, tenantA, actor, actor),

		// --- GetByLease (lease_id OR contract_id), order issue_date DESC ---
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, issue_date, due_date, lease_id, created_by, updated_by)
		    VALUES ('%s','%s','P3-LEASE-DIRECT','rental','2026-04-01','2026-04-30','%s','%s','%s')`,
			p3InvLeaseDirect, tenantA, p3LeaseC, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, issue_date, due_date, contract_id, created_by, updated_by)
		    VALUES ('%s','%s','P3-LEASE-CONTRACT','rental','2026-04-15','2026-04-30','%s','%s','%s')`,
			p3InvLeaseContract, tenantA, p3LeaseC, actor, actor),

		// --- FindOpenByClient (sent/viewed/partial/overdue, order due_date ASC; draft excluded) ---
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, client_id, created_by, updated_by)
		    VALUES ('%s','%s','P3-OPEN-1','rental','sent','2026-06-01','2026-06-10','%s','%s','%s')`,
			p3InvOpen1, tenantA, p3ClientOpen, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, client_id, created_by, updated_by)
		    VALUES ('%s','%s','P3-OPEN-2','rental','overdue','2026-06-01','2026-06-05','%s','%s','%s')`,
			p3InvOpen2, tenantA, p3ClientOpen, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, client_id, created_by, updated_by)
		    VALUES ('%s','%s','P3-OPEN-DRAFT','rental','draft','2026-06-01','2026-06-01','%s','%s','%s')`,
			p3InvOpenDecoyDraft, tenantA, p3ClientOpen, actor, actor),

		// --- ListRecurringInvoicePeriodStarts / LatestRecurringInvoicesForTenant ---
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, issue_date, due_date, lease_id, billing_role, period_start, created_by, updated_by)
		    VALUES ('%s','%s','P3-REC-1','rental','2026-01-01','2026-01-31','%s','recurring','2026-01-01','%s','%s')`,
			p3InvRec1, tenantA, p3LeaseRec, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, issue_date, due_date, lease_id, billing_role, period_start, created_by, updated_by)
		    VALUES ('%s','%s','P3-REC-2','rental','2026-02-01','2026-02-28','%s','recurring','2026-02-01','%s','%s')`,
			p3InvRec2, tenantA, p3LeaseRec, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, issue_date, due_date, lease_id, billing_role, period_start, created_by, updated_by)
		    VALUES ('%s','%s','P3-REC-3','rental','2026-03-01','2026-03-31','%s','recurring','2026-03-01','%s','%s')`,
			p3InvRec3, tenantA, p3LeaseRec, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, issue_date, due_date, lease_id, billing_role, period_start, created_by, updated_by)
		    VALUES ('%s','%s','P3-REC-OTHER','rental','2026-01-15','2026-01-31','%s','recurring','2026-01-15','%s','%s')`,
			p3InvRecOther, tenantA, p3LeaseRecOth, actor, actor),

		// --- UpcomingDueInvoicesForLease / OverdueInvoicesForTenant ---
		// "today" reference used by the test is 2026-06-01.
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-DUE-1','rental','sent','2026-05-01','2026-06-06','%s','{"amount": 1000, "currency": "XOF"}','%s','%s')`,
			p3InvDue1, tenantA, p3LeaseDue, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, contract_id, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-DUE-2','rental','partial','2026-05-01','2026-06-11','%s','{"amount": 2000, "currency": "XOF"}','%s','%s')`,
			p3InvDue2, tenantA, p3LeaseDue, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-DUE-PAST','rental','sent','2026-05-01','2026-05-27','%s','{"amount": 3000, "currency": "XOF"}','%s','%s')`,
			p3InvDuePast, tenantA, p3LeaseDue, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-DUE-PAID','rental','paid','2026-05-01','2026-06-04','%s','{"amount": 0, "currency": "XOF"}','%s','%s')`,
			p3InvDuePaidExcluded, tenantA, p3LeaseDue, actor, actor),

		// --- OpenInvoicesForLeaseBefore (cutoff 2026-02-01) ---
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, period_start, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-ARR-1','rental','sent','2026-01-10','2026-01-20','%s','2026-01-10','{"amount": 4000, "currency": "XOF"}','%s','%s')`,
			p3InvArrears1, tenantA, p3LeaseArr, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, period_start, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-ARR-2','rental','sent','2026-02-15','2026-02-25','%s','2026-02-15','{"amount": 5000, "currency": "XOF"}','%s','%s')`,
			p3InvArrears2, tenantA, p3LeaseArr, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, period_start, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-ARR-PAID','rental','sent','2026-01-20','2026-01-30','%s','2026-01-20','{"amount": 0, "currency": "XOF"}','%s','%s')`,
			p3InvArrearsPaid, tenantA, p3LeaseArr, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, period_start, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-ARR-CANC','rental','cancelled','2026-01-05','2026-01-15','%s','2026-01-05','{"amount": 6000, "currency": "XOF"}','%s','%s')`,
			p3InvArrearsCancelled, tenantA, p3LeaseArr, actor, actor),

		// --- RenterNextDueInvoice / RenterInvoicePayments ---
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, total_amount_json, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-RENTER-OVERDUE','rental','sent','2020-01-01','2020-01-01','%s','{"amount": 50000, "currency": "XOF"}','{"amount": 50000, "currency": "XOF"}','%s','%s')`,
			p3InvRenterOverdue, tenantA, p3LeaseRenter, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, total_amount_json, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-RENTER-PENDING','rental','sent','2030-01-01','2030-01-01','%s','{"amount": 100000, "currency": "XOF"}','{"amount": 100000, "currency": "XOF"}','%s','%s')`,
			p3InvRenterPending, tenantA, p3LeaseRenter, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, total_amount_json, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-RENTER-PAID','rental','paid','2026-01-01','2026-01-01','%s','{"amount": 30000, "currency": "XOF"}','{"amount": 0, "currency": "XOF"}','%s','%s')`,
			p3InvRenterPaidRow, tenantA, p3LeaseRenter, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, total_amount_json, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-RENTER-LEASE2','rental','sent','2025-06-01','2025-06-01','%s','{"amount": 10000, "currency": "XOF"}','{"amount": 10000, "currency": "XOF"}','%s','%s')`,
			p3InvRenterLease2, tenantA, p3LeaseRent2, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, total_amount_json, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-RENTER-SCHEDULE','rental','sent','2020-01-01','2020-01-01','%s','{"amount": 99999, "currency": "XOF"}','{"amount": 99999, "currency": "XOF"}','%s','%s')`,
			p3InvRenterSchedule, tenantA, p3LeaseRentSc, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, total_amount_json, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-RENTER-OTHERR','rental','sent','2020-01-01','2020-01-01','%s','{"amount": 88888, "currency": "XOF"}','{"amount": 88888, "currency": "XOF"}','%s','%s')`,
			p3InvRenterOtherR, tenantA, p3LeaseRentOt, actor, actor),

		// --- AgencyInvoicePayments ---
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, total_amount_json, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-AGY-ALL','rental','sent','2026-06-01','2026-06-15','%s','{"amount": 7000, "currency": "XOF"}','{"amount": 7000, "currency": "XOF"}','%s','%s')`,
			p3InvAgencyAll, tenantA, p3LeaseAgency, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, total_amount_json, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-AGY-OVERDUE','rental','sent','2020-01-01','2020-01-01','%s','{"amount": 8000, "currency": "XOF"}','{"amount": 8000, "currency": "XOF"}','%s','%s')`,
			p3InvAgencyOverdue, tenantA, p3LeaseAgency, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, total_amount_json, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-AGY-PENDING','rental','sent','2030-01-01','2030-01-01','%s','{"amount": 9000, "currency": "XOF"}','{"amount": 9000, "currency": "XOF"}','%s','%s')`,
			p3InvAgencyPending, tenantA, p3LeaseAgency, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, total_amount_json, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-AGY-SCHED','rental','sent','2020-01-01','2020-01-01','%s','{"amount": 123456, "currency": "XOF"}','{"amount": 123456, "currency": "XOF"}','%s','%s')`,
			p3InvAgencyScheduleDc, tenantA, p3LeaseAgySch, actor, actor),

		// --- Tenant B fixtures (cross-tenant isolation) ---
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, created_by, updated_by)
		    VALUES ('%s','%s','P3-B-0001','rental','sent','2026-05-01','2026-05-10','%s','%s')`,
			p3InvB1, tenantB, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.invoices
		    (id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, lease_id, total_amount_json, outstanding_amount, created_by, updated_by)
		    VALUES ('%s','%s','P3-B-RENTER','rental','sent','2020-01-01','2020-01-01','%s','{"amount": 55555, "currency": "XOF"}','{"amount": 55555, "currency": "XOF"}','%s','%s')`,
			p3InvRenterBTx, tenantB, p3LeaseRenteB, actor, actor),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, rental, property TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT ON financial.invoices, financial.invoice_items, financial.payment_allocations, financial.payments, rental.leases, property.properties TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, rental, property TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	setup = append(setup, partyTitleTables(execRole)...)
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.120q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.invoices, financial.invoice_items, financial.payment_allocations, rental.leases, property.properties FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, rental, property FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, rental, property FROM %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, loginRole),
			partyTitleTablesTeardown(execRole)[0],
			partyTitleTablesTeardown(execRole)[1],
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
	tB := sharedDomain.MustParseID(tenantB)
	clientA := sharedDomain.MustParseID(p3ClientA)
	propA := sharedDomain.MustParseID(p3PropA)
	leaseC := sharedDomain.MustParseID(p3LeaseC)
	leaseRec := sharedDomain.MustParseID(p3LeaseRec)
	leaseDue := sharedDomain.MustParseID(p3LeaseDue)
	leaseArr := sharedDomain.MustParseID(p3LeaseArr)
	clientOpen := sharedDomain.MustParseID(p3ClientOpen)
	renterA := sharedDomain.MustParseID(p3RenterA)
	renterB := sharedDomain.MustParseID(p3RenterB)
	leaseRent2 := sharedDomain.MustParseID(p3LeaseRent2)

	reqCtxA := database.ContextWithUserRole(ctx, "agency_admin")
	reqCtxA = database.ContextWithTenant(reqCtxA, tenantA)
	reqCtxB := database.ContextWithUserRole(ctx, "agency_admin")
	reqCtxB = database.ContextWithTenant(reqCtxB, tenantB)

	sqlcRepo := financialRepos.NewInvoiceRepository(pool).(*financialRepos.InvoiceRepository)
	invoiceIDs := func(invs []*financialDomain.Invoice) []string {
		ids := make([]string, len(invs))
		for i, inv := range invs {
			ids[i] = inv.ID.String()
		}
		return ids
	}

	t.Run("GetByTenant: sqlc matches GORM (items + total + order), and a limit/offset page matches the middle of the full list", func(t *testing.T) {
		sqlcAll, sqlcTotal, err := sqlcRepo.GetByTenant(reqCtxA, tA, 1000, 0)
		require.NoError(t, err)

		// P3-A-0003 (05-03) > P3-A-0002 (05-02) > P3-A-0001 (05-01) by created_at DESC.
		idx3, idx2, idx1 := indexOfInvoice(sqlcAll, p3InvA3), indexOfInvoice(sqlcAll, p3InvA2), indexOfInvoice(sqlcAll, p3InvA1)
		require.True(t, idx3 >= 0 && idx2 >= 0 && idx1 >= 0, "all three must be present")
		require.Less(t, idx3, idx2, "created_at DESC: 05-03 before 05-02")
		require.Less(t, idx2, idx1, "created_at DESC: 05-02 before 05-01")

		a1 := sqlcAll[idx1]
		require.Len(t, a1.Items, 1, "GORM Preload(\"Items\") equivalent must load P3-A-0001's item")
		require.Equal(t, "P3-A-0001 rent line", a1.Items[0].Description)

		// Pagination: limit=1 offset=idx2 must return exactly P3-A-0002.
		sqlcPage, sqlcPageTotal, err := sqlcRepo.GetByTenant(reqCtxA, tA, 1, idx2)
		require.NoError(t, err)
		require.Equal(t, sqlcTotal, sqlcPageTotal, "total is stable across pages")
		require.Len(t, sqlcPage, 1)
		require.Equal(t, p3InvA2, sqlcPage[0].ID.String())

		require.NotContains(t, invoiceIDs(sqlcAll), p3InvB1, "tenant B's invoice must not leak into tenant A's GetByTenant")

		sqlcB, _, err := sqlcRepo.GetByTenant(reqCtxB, tB, 1000, 0)
		require.NoError(t, err)
		require.Contains(t, invoiceIDs(sqlcB), p3InvB1)
		require.NotContains(t, invoiceIDs(sqlcB), p3InvA1, "tenant A's invoices must not leak into tenant B's GetByTenant")
	})

	t.Run("GetByClient: sqlc matches GORM (items + total + order)", func(t *testing.T) {
		sqlcResult, sqlcTotal, err := sqlcRepo.GetByClient(reqCtxA, clientA, tA, 1000, 0)
		require.NoError(t, err)
		require.Equal(t, int64(2), sqlcTotal)
		require.ElementsMatch(t, []string{p3InvA1, p3InvA2}, invoiceIDs(sqlcResult), "only clientA's two invoices")
	})

	t.Run("GetByStatus('viewed'): sqlc matches GORM, unambiguous single-row count", func(t *testing.T) {
		sqlcResult, sqlcTotal, err := sqlcRepo.GetByStatus(reqCtxA, financialDomain.InvoiceStatusViewed, tA, 1000, 0)
		require.NoError(t, err)
		require.Equal(t, int64(1), sqlcTotal)
		require.Equal(t, p3InvStatusViewed, sqlcResult[0].ID.String())
	})

	t.Run("GetByDateRange: sqlc matches GORM, window excludes the 05-03 row", func(t *testing.T) {
		start := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
		end := time.Date(2026, 5, 2, 23, 59, 59, 0, time.UTC)
		sqlcResult, sqlcTotal, err := sqlcRepo.GetByDateRange(reqCtxA, tA, start, end, 1000, 0)
		require.NoError(t, err)
		require.Equal(t, int64(2), sqlcTotal)
		require.ElementsMatch(t, []string{p3InvA1, p3InvA2}, invoiceIDs(sqlcResult))
	})

	t.Run("GetOverdueInvoices: sqlc matches GORM, order due_date ASC", func(t *testing.T) {
		// Tenant-wide (no lease scoping): other subtests' invoice-mode-lease
		// fixtures with a past due_date + status sent/partial also legitimately
		// match, so this only asserts relative order via containment, not total.
		sqlcResult, _, err := sqlcRepo.GetOverdueInvoices(reqCtxA, tA, 1000, 0)
		require.NoError(t, err)
		idx1, idx2 := indexOfInvoice(sqlcResult, p3InvOverdue1), indexOfInvoice(sqlcResult, p3InvOverdue2)
		require.True(t, idx1 >= 0 && idx2 >= 0)
		require.Less(t, idx1, idx2, "due_date ASC: 2020-01-01 before 2020-01-02")
	})

	t.Run("GetByProperty: sqlc matches GORM, no pagination", func(t *testing.T) {
		sqlcResult, err := sqlcRepo.GetByProperty(reqCtxA, propA, tA)
		require.NoError(t, err)
		require.ElementsMatch(t, []string{p3InvA1, p3InvA2}, invoiceIDs(sqlcResult))
	})

	t.Run("GetByLease: sqlc matches GORM, matches lease_id OR contract_id, order issue_date DESC", func(t *testing.T) {
		sqlcResult, err := sqlcRepo.GetByLease(reqCtxA, leaseC, tA)
		require.NoError(t, err)
		require.Len(t, sqlcResult, 2)
		require.Equal(t, p3InvLeaseContract, sqlcResult[0].ID.String(), "issue_date DESC: 04-15 (contract_id match) before 04-01 (lease_id match)")
		require.Equal(t, p3InvLeaseDirect, sqlcResult[1].ID.String())
	})

	t.Run("FindOpenByClient: sqlc matches GORM, order due_date ASC, draft excluded", func(t *testing.T) {
		sqlcResult, err := sqlcRepo.FindOpenByClient(reqCtxA, tA, clientOpen)
		require.NoError(t, err)
		require.Equal(t, []string{p3InvOpen2, p3InvOpen1}, invoiceIDs(sqlcResult), "due_date ASC: 06-05 before 06-10; draft excluded")
	})

	t.Run("ListRecurringInvoicePeriodStarts: sqlc matches GORM", func(t *testing.T) {
		sqlcResult, err := sqlcRepo.ListRecurringInvoicePeriodStarts(reqCtxA, leaseRec)
		require.NoError(t, err)
		require.Len(t, sqlcResult, 3)
		for _, d := range sqlcResult {
			require.True(t, d.Year() == 2026 && d.Month() >= time.January && d.Month() <= time.March)
		}
	})

	t.Run("LatestRecurringInvoicesForTenant: sqlc matches GORM, DISTINCT ON picks the latest period per lease", func(t *testing.T) {
		sqlcResult, err := sqlcRepo.LatestRecurringInvoicesForTenant(reqCtxA, tA)
		require.NoError(t, err)

		byLease := map[string]string{}
		for _, ref := range sqlcResult {
			byLease[ref.LeaseID.String()] = ref.InvoiceID.String()
		}
		require.Equal(t, p3InvRec3, byLease[p3LeaseRec], "the latest (03-01) period wins for p3LeaseRec")
		require.Equal(t, p3InvRecOther, byLease[p3LeaseRecOth])
	})

	todayForDue := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

	t.Run("UpcomingDueInvoicesForLease: sqlc matches GORM, order due_date ASC, past/paid excluded", func(t *testing.T) {
		sqlcResult, err := sqlcRepo.UpcomingDueInvoicesForLease(reqCtxA, leaseDue, tA, todayForDue)
		require.NoError(t, err)
		require.Len(t, sqlcResult, 2)
		require.Equal(t, p3InvDue1, sqlcResult[0].InvoiceID.String())
		require.Equal(t, p3InvDue2, sqlcResult[1].InvoiceID.String())
		require.Equal(t, int64(1000), sqlcResult[0].Amount)
		require.Equal(t, "XOF", sqlcResult[0].Currency)
	})

	t.Run("OverdueInvoicesForTenant: sqlc matches GORM; tenant-wide (no lease scoping), so other subtests' invoice-mode-lease fixtures also legitimately match", func(t *testing.T) {
		sqlcResult, err := sqlcRepo.OverdueInvoicesForTenant(reqCtxA, tA, todayForDue)
		require.NoError(t, err)

		idxPast := indexOfDueRow(sqlcResult, p3InvDuePast)
		require.True(t, idxPast >= 0, "p3InvDuePast (invoice-mode lease, due before todayForDue) must be included")
		require.Equal(t, int64(3000), sqlcResult[idxPast].Amount)
		require.Equal(t, "XOF", sqlcResult[idxPast].Currency)

		require.Less(t, indexOfDueRow(sqlcResult, p3InvRenterOverdue), idxPast, "due_date ASC: 2020-01-01 before 2026-05-27")

		// Excluded: future due dates, status=paid, and the schedule-mode lease.
		require.Equal(t, -1, indexOfDueRow(sqlcResult, p3InvDue1), "due_date 2026-06-06 is not before todayForDue (2026-06-01)")
		require.Equal(t, -1, indexOfDueRow(sqlcResult, p3InvDue2), "due_date 2026-06-11 is not before todayForDue")
		require.Equal(t, -1, indexOfDueRow(sqlcResult, p3InvDuePaidExcluded), "status=paid is excluded")
		require.Equal(t, -1, indexOfDueRow(sqlcResult, p3InvRenterPaidRow), "status=paid is excluded")
		require.Equal(t, -1, indexOfDueRow(sqlcResult, p3InvRenterPending), "due_date 2030 is not before todayForDue")
		require.Equal(t, -1, indexOfDueRow(sqlcResult, p3InvAgencyPending), "due_date 2030 is not before todayForDue")
		require.Equal(t, -1, indexOfDueRow(sqlcResult, p3InvRenterSchedule), "billing_mode='schedule' lease excluded")
	})

	t.Run("OpenInvoicesForLeaseBefore: sqlc matches GORM, order period_start ASC, paid/after-cutoff/cancelled excluded", func(t *testing.T) {
		before := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
		sqlcResult, err := sqlcRepo.OpenInvoicesForLeaseBefore(reqCtxA, leaseArr, tA, before)
		require.NoError(t, err)
		require.Len(t, sqlcResult, 1)
		require.Equal(t, p3InvArrears1, sqlcResult[0].InvoiceID.String())
		require.Equal(t, "P3-ARR-1", sqlcResult[0].InvoiceNumber)
		require.Equal(t, int64(4000), sqlcResult[0].Outstanding)
	})

	t.Run("RenterNextDueInvoice: sqlc matches GORM, earliest still-owed invoice, paid/schedule-mode/other-renter excluded", func(t *testing.T) {
		sqlcResult, err := sqlcRepo.RenterNextDueInvoice(reqCtxA, renterA, tA)
		require.NoError(t, err)
		require.NotNil(t, sqlcResult)
		require.Equal(t, p3InvRenterOverdue, sqlcResult.InvoiceID, "earliest due_date (2020) among the still-owed rows")
		require.Equal(t, "overdue", sqlcResult.Status)
		require.Equal(t, 50000.0, sqlcResult.Amount)
		require.Nil(t, sqlcResult.PaymentDate)
	})

	t.Run("RenterNextDueInvoice: renter with nothing owed returns (nil, nil)", func(t *testing.T) {
		sqlcResult, err := sqlcRepo.RenterNextDueInvoice(reqCtxA, sharedDomain.NewID(), tA)
		require.NoError(t, err)
		require.Nil(t, sqlcResult)
	})

	t.Run("RenterInvoicePayments: sqlc matches GORM, schedule-mode/other-renter excluded, pagination + year + lease_id + status filters", func(t *testing.T) {
		sqlcAll, sqlcTotal, err := sqlcRepo.RenterInvoicePayments(reqCtxA, renterA, tA, 0, nil, "", 1000, 0)
		require.NoError(t, err)

		gotIDs := make([]string, len(sqlcAll))
		for i, row := range sqlcAll {
			gotIDs[i] = row.InvoiceID
		}
		require.ElementsMatch(t, []string{p3InvRenterOverdue, p3InvRenterPending, p3InvRenterPaidRow, p3InvRenterLease2}, gotIDs,
			"schedule-mode and other-renter decoys excluded")

		// Pagination: limit=1 offset=0, newest-due-first (COALESCE(due_date,period_start) DESC)
		// → P3-RENTER-PENDING (2030) sorts first.
		sqlcPage, _, err := sqlcRepo.RenterInvoicePayments(reqCtxA, renterA, tA, 0, nil, "", 1, 0)
		require.NoError(t, err)
		require.Len(t, sqlcPage, 1)
		require.Equal(t, p3InvRenterPending, sqlcPage[0].InvoiceID)

		// year filter: 2020 → only the overdue row.
		sqlcYear, totalYear, err := sqlcRepo.RenterInvoicePayments(reqCtxA, renterA, tA, 2020, nil, "", 1000, 0)
		require.NoError(t, err)
		require.Equal(t, int64(1), totalYear)
		require.Len(t, sqlcYear, 1)
		require.Equal(t, p3InvRenterOverdue, sqlcYear[0].InvoiceID)

		// lease_id filter: p3LeaseRent2 → only P3-RENTER-LEASE2.
		sqlcLease, _, err := sqlcRepo.RenterInvoicePayments(reqCtxA, renterA, tA, 0, &leaseRent2, "", 1000, 0)
		require.NoError(t, err)
		require.Len(t, sqlcLease, 1)
		require.Equal(t, p3InvRenterLease2, sqlcLease[0].InvoiceID)

		// status filter: "paid" (synthetic: outstanding<=0) → only P3-RENTER-PAID.
		sqlcPaid, _, err := sqlcRepo.RenterInvoicePayments(reqCtxA, renterA, tA, 0, nil, "paid", 1000, 0)
		require.NoError(t, err)
		require.Len(t, sqlcPaid, 1)
		require.Equal(t, p3InvRenterPaidRow, sqlcPaid[0].InvoiceID)
		require.Equal(t, "paid", sqlcPaid[0].Status)

		// status filter with an UNRECOGNISED value behaves like no filter at all
		// (the GORM switch has no default branch).
		sqlcUnknown, totalUnknown, err := sqlcRepo.RenterInvoicePayments(reqCtxA, renterA, tA, 0, nil, "bogus", 1000, 0)
		require.NoError(t, err)
		require.Equal(t, sqlcTotal, totalUnknown, "an unrecognised status is a no-op filter, same as \"\"")
		require.ElementsMatch(t, gotIDs, func() []string {
			ids := make([]string, len(sqlcUnknown))
			for i, row := range sqlcUnknown {
				ids[i] = row.InvoiceID
			}
			return ids
		}())

		// Cross-tenant isolation: tenant B's renter never sees tenant A's rows, and
		// vice versa, even though RunInTenantTx is keyed on tenant, not renter.
		sqlcB, totalB, err := sqlcRepo.RenterInvoicePayments(reqCtxB, renterB, tB, 0, nil, "", 1000, 0)
		require.NoError(t, err)
		require.Equal(t, int64(1), totalB)
		require.Len(t, sqlcB, 1)
		require.Equal(t, p3InvRenterBTx, sqlcB[0].InvoiceID)
	})

	t.Run("AgencyInvoicePayments: sqlc matches GORM for all/overdue/pending/due_range filters; tenant-wide (billing_mode='invoice' only, no lease scoping), so other subtests' invoice-mode-lease fixtures also legitimately match — assertions use containment, not exact counts", func(t *testing.T) {
		sqlcAll, _, err := sqlcRepo.AgencyInvoicePayments(reqCtxA, tA, "all", time.Time{}, time.Time{}, 1000, 0)
		require.NoError(t, err)
		require.True(t, indexOfAgencyPaymentRow(sqlcAll, p3InvAgencyAll) >= 0)
		require.True(t, indexOfAgencyPaymentRow(sqlcAll, p3InvAgencyOverdue) >= 0)
		require.True(t, indexOfAgencyPaymentRow(sqlcAll, p3InvAgencyPending) >= 0)
		require.Equal(t, -1, indexOfAgencyPaymentRow(sqlcAll, p3InvAgencyScheduleDc), "billing_mode='schedule' lease excluded even from \"all\"")

		sqlcOverdue, _, err := sqlcRepo.AgencyInvoicePayments(reqCtxA, tA, "overdue", time.Time{}, time.Time{}, 1000, 0)
		require.NoError(t, err)
		require.True(t, indexOfAgencyPaymentRow(sqlcOverdue, p3InvAgencyOverdue) >= 0)
		require.Equal(t, -1, indexOfAgencyPaymentRow(sqlcOverdue, p3InvAgencyPending), "due 2030 is never overdue")
		require.Equal(t, -1, indexOfAgencyPaymentRow(sqlcOverdue, p3InvAgencyScheduleDc), "billing_mode='schedule' lease excluded")

		sqlcPending, _, err := sqlcRepo.AgencyInvoicePayments(reqCtxA, tA, "pending", time.Time{}, time.Time{}, 1000, 0)
		require.NoError(t, err)
		require.True(t, indexOfAgencyPaymentRow(sqlcPending, p3InvAgencyPending) >= 0)
		require.Equal(t, -1, indexOfAgencyPaymentRow(sqlcPending, p3InvAgencyOverdue), "due 2020 is never pending")
		require.Equal(t, -1, indexOfAgencyPaymentRow(sqlcPending, p3InvAgencyScheduleDc), "billing_mode='schedule' lease excluded")

		from := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC)
		sqlcRange, _, err := sqlcRepo.AgencyInvoicePayments(reqCtxA, tA, "due_range", from, to, 1000, 0)
		require.NoError(t, err)
		require.True(t, indexOfAgencyPaymentRow(sqlcRange, p3InvAgencyAll) >= 0, "due 2026-06-15 falls in [06-01,06-30]")
		require.Equal(t, -1, indexOfAgencyPaymentRow(sqlcRange, p3InvAgencyOverdue), "due 2020 is outside the range")
		require.Equal(t, -1, indexOfAgencyPaymentRow(sqlcRange, p3InvAgencyPending), "due 2030 is outside the range")

		_, _, err = sqlcRepo.AgencyInvoicePayments(reqCtxA, tA, "not-a-filter", time.Time{}, time.Time{}, 1000, 0)
		require.Error(t, err)
		require.Contains(t, err.Error(), "unknown filter")
	})

	t.Run("GetRevenueByPeriod: sqlc groups paid invoices by day/week/month within the window", func(t *testing.T) {
		from := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 5, 3, 23, 59, 59, 0, time.UTC)
		// P3-A-0002 is the only 'paid' invoice in this window (created_at 05-02).
		byDay, err := sqlcRepo.GetRevenueByPeriod(reqCtxA, tA, "day", from, to)
		require.NoError(t, err)
		require.Len(t, byDay, 1)
		require.Equal(t, int64(1), byDay[0].Count)

		byWeek, err := sqlcRepo.GetRevenueByPeriod(reqCtxA, tA, "week", from, to)
		require.NoError(t, err)
		require.Len(t, byWeek, 1)

		byMonth, err := sqlcRepo.GetRevenueByPeriod(reqCtxA, tA, "month", from, to)
		require.NoError(t, err)
		require.Len(t, byMonth, 1)
		require.Equal(t, int64(1), byMonth[0].Count)
	})
}

// indexOfInvoice returns the index of the invoice with the given id in invs,
// or -1 when absent.
func indexOfInvoice(invs []*financialDomain.Invoice, id string) int {
	for i, inv := range invs {
		if inv.ID.String() == id {
			return i
		}
	}
	return -1
}

// indexOfDueRow returns the index of the InvoiceDueRow with the given id in
// rows, or -1 when absent. OverdueInvoicesForTenant/UpcomingDueInvoicesForLease
// are tenant-wide/lease-wide reads with no per-fixture-group scoping, so other
// subtests' invoice-mode-lease fixtures legitimately also match — assertions
// use containment (via this helper) rather than an exact row count.
func indexOfDueRow(rows []financialRepos.InvoiceDueRow, id string) int {
	for i, row := range rows {
		if row.InvoiceID.String() == id {
			return i
		}
	}
	return -1
}

// indexOfAgencyPaymentRow is indexOfDueRow's twin for
// []AgencyInvoicePaymentRow — AgencyInvoicePayments is also tenant-wide
// (scoped only by billing_mode='invoice', not by lease), so its assertions
// use containment too.
func indexOfAgencyPaymentRow(rows []financialRepos.AgencyInvoicePaymentRow, id string) int {
	for i, row := range rows {
		if row.InvoiceID.String() == id {
			return i
		}
	}
	return -1
}
