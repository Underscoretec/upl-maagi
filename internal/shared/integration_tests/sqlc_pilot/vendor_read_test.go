// Package sqlc_pilot — vendors (Phase B: GORM removed entirely from
// VendorRepository).
//
// Drives repositories.NewVendorRepository(pilotPool) through its reads
// (GetByID, GetByKind, List) and writes (Create, Update — bottom of file).
// Asserts the sqlc path maps the row correctly (including the address JSONMap,
// and the bank details read from the vendor's primary bank account in
// financial.party_accounts), orders GetByKind by
// display_name, and honours RLS (cross-tenant → the vendor_not_found domain
// error / filtered out of List). GORM-vs-pgx parity coverage was removed with
// the GORM implementation; there is nothing left to compare against.
package sqlc_pilot

import (
	"context"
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
	vendACaterpillar = "dddd0001-0000-0000-0000-000000000001" // tenant A, contractor
	vendAAcme        = "dddd0001-0000-0000-0000-000000000002" // tenant A, contractor
	vendAUtility     = "dddd0001-0000-0000-0000-000000000003" // tenant A, utility
	vendBContractor  = "dddd0002-0000-0000-0000-000000000001" // tenant B, contractor
	vendASuspended   = "dddd0001-0000-0000-0000-000000000004" // tenant A, contractor, suspended
)

func TestVendorSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_vendor_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_vendor_app_" + suffix

	// ins builds a vendor row. bank & address are raw jsonb literals ('' ⇒ SQL NULL).
	ins := func(id, tenant, kind, displayName, address string) string {
		addrVal := "NULL"
		if address != "" {
			addrVal = fmt.Sprintf("'%s'::jsonb", address)
		}
		return fmt.Sprintf(`INSERT INTO financial.vendors
		    (id, tenant_id, vendor_kind, display_name, status, address,
		     metadata, created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','%s','%s','active',%s,'{}'::jsonb,
		            NOW(), NOW(), '%s','%s', 1)`,
			id, tenant, kind, displayName, addrVal, actor, actor)
	}

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.vendors (
		    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id UUID NOT NULL,
		    vendor_kind VARCHAR(50) NOT NULL,
		    display_name VARCHAR(255) NOT NULL,
		    legal_name VARCHAR(255),
		    business_type VARCHAR(50),
		    tax_id VARCHAR(100),
		    email VARCHAR(255),
		    phone VARCHAR(50),
		    address JSONB,
		    payment_terms VARCHAR(255),
		    status VARCHAR(20) NOT NULL DEFAULT 'active',
		    notes TEXT,
		    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
		    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
		    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
		    created_by UUID NOT NULL,
		    updated_by UUID,
		    version INT NOT NULL DEFAULT 1
		)`,
		`ALTER TABLE financial.vendors ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.vendors FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.vendors
		    FOR ALL USING (tenant_id = app.current_tenant())`,
		`CREATE TABLE financial.party_accounts (
		    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id UUID NOT NULL,
		    created_at TIMESTAMPTZ NOT NULL, updated_at TIMESTAMPTZ NOT NULL,
		    created_by UUID NOT NULL, updated_by UUID NOT NULL,
		    holder_type TEXT NOT NULL, holder_id UUID NOT NULL, holder_name TEXT NOT NULL,
		    kind TEXT NOT NULL, details JSONB NOT NULL,
		    is_primary BOOLEAN NOT NULL, label TEXT NOT NULL, currency TEXT NOT NULL,
		    active BOOLEAN NOT NULL, verified BOOLEAN NOT NULL,
		    verified_at TIMESTAMPTZ, verified_by UUID, verification_method TEXT,
		    deleted_by UUID, deleted_at TIMESTAMPTZ,
		    purposes TEXT[] NOT NULL DEFAULT ARRAY['payout'],
		    bank_id UUID, sensitive_details BYTEA, encryption_key_version INTEGER,
		    show_on_documents BOOLEAN NOT NULL DEFAULT false,
		    sort_order INTEGER NOT NULL DEFAULT 0, notes TEXT NOT NULL DEFAULT ''
		)`,
		`ALTER TABLE financial.party_accounts ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.party_accounts FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.party_accounts
		    FOR ALL USING (tenant_id = app.current_tenant())`,
		// Bank detail changes are recorded in the account's history.
		`CREATE TABLE financial.party_account_changes (
		    id UUID PRIMARY KEY, tenant_id UUID NOT NULL,
		    party_account_id UUID NOT NULL REFERENCES financial.party_accounts (id) ON DELETE CASCADE,
		    action TEXT NOT NULL, changed_by UUID,
		    changed_at TIMESTAMPTZ NOT NULL DEFAULT now(), changes JSONB NOT NULL DEFAULT '{}'::jsonb
		)`,
		`ALTER TABLE financial.party_account_changes ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.party_account_changes FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.party_account_changes
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A: two contractors (Acme sorts before Caterpillar) + one utility.
		// Caterpillar has a bank account + address; the utility has neither
		// (no account → nil pointer, NULL address → empty map on read).
		ins(vendACaterpillar, tenantA, "contractor", "Caterpillar", `{"city":"Dakar","country":"SN"}`),
		fmt.Sprintf(`INSERT INTO financial.party_accounts
		    (tenant_id, created_at, updated_at, created_by, updated_by, holder_type, holder_id,
		     holder_name, kind, details, is_primary, label, currency, active, verified)
		    VALUES ('%s', NOW(), NOW(), '%s', '%s', 'vendor', '%s', 'Caterpillar', 'bank_transfer',
		            '{"bank_name":"First Bank","account_number":"123","iban":"XX99","account_name":"Caterpillar"}'::jsonb,
		            true, 'First Bank – Caterpillar', 'XOF', true, false)`,
			tenantA, actor, actor, vendACaterpillar),
		ins(vendAAcme, tenantA, "contractor", "Acme", ""),
		ins(vendAUtility, tenantA, "utility", "Senelec", ""),
		// Tenant B: one contractor for the cross-tenant negative assertion.
		ins(vendBContractor, tenantB, "contractor", "OtherCo", ""),
		// Tenant A: a suspended contractor with an email, for List's status/search filters.
		fmt.Sprintf(`INSERT INTO financial.vendors
		    (id, tenant_id, vendor_kind, display_name, email, status, metadata,
		     created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','contractor','Zenith','zenith@example.com','suspended','{}'::jsonb,
		            NOW(), NOW(), '%s','%s', 1)`,
			vendASuspended, tenantA, actor, actor),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.vendors, financial.party_accounts TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT ON financial.party_account_changes TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.70q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.vendors, financial.party_accounts FROM %s`, execRole),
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
	idCaterpillar := sharedDomain.MustParseID(vendACaterpillar)
	idUtility := sharedDomain.MustParseID(vendAUtility)
	idB := sharedDomain.MustParseID(vendBContractor)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewVendorRepository(pool, financialRepos.NewPartyAccountRepository(pool, nil))

	t.Run("sqlc GetByID returns the caller's fully-mapped vendor", func(t *testing.T) {
		v, err := sqlcRepo.GetByID(reqCtx, idCaterpillar, tA)
		require.NoError(t, err)
		require.NotNil(t, v)
		require.Equal(t, vendACaterpillar, v.ID.String())
		require.Equal(t, tenantA, v.TenantID.String())
		require.Equal(t, financialDomain.VendorKindContractor, v.VendorKind)
		require.Equal(t, "Caterpillar", v.DisplayName)
		require.Equal(t, financialDomain.VendorStatusActive, v.Status)
		require.Equal(t, actor, v.CreatedBy.String(), "audit created_by must be mapped")
		// The vendor's primary bank account → *VendorBankDetails
		require.NotNil(t, v.BankDetails, "the primary bank account must map to the bank details")
		require.Equal(t, "First Bank", v.BankDetails.BankName)
		require.Equal(t, "123", v.BankDetails.AccountNumber)
		require.Equal(t, "XX99", v.BankDetails.IBAN)
		// address jsonb → JSONMap
		require.Equal(t, "Dakar", v.Address["city"])
		require.Equal(t, "SN", v.Address["country"])
	})

	t.Run("sqlc GetByID maps no bank account to nil and NULL address to empty map", func(t *testing.T) {
		v, err := sqlcRepo.GetByID(reqCtx, idUtility, tA)
		require.NoError(t, err)
		require.NotNil(t, v)
		require.Nil(t, v.BankDetails, "no bank account ⇒ nil pointer")
		require.NotNil(t, v.Address, "NULL address ⇒ empty JSONMap, matching GORM's Scan(nil)")
		require.Empty(t, v.Address)
	})

	t.Run("sqlc GetByKind returns the tenant's contractors, display_name ASC", func(t *testing.T) {
		list, err := sqlcRepo.GetByKind(reqCtx, financialDomain.VendorKindContractor, tA)
		require.NoError(t, err)
		// Three tenant-A contractors (Acme, Caterpillar, and the List-fixture
		// Zenith added below); tenant B's is hidden by RLS.
		require.Len(t, list, 3)
		require.Equal(t, "Acme", list[0].DisplayName, "display_name ASC → Acme first")
		require.Equal(t, "Caterpillar", list[1].DisplayName)
		require.Equal(t, "Zenith", list[2].DisplayName)
	})

	t.Run("sqlc GetByKind returns empty for a kind with no rows", func(t *testing.T) {
		list, err := sqlcRepo.GetByKind(reqCtx, financialDomain.VendorKindInsurer, tA)
		require.NoError(t, err)
		require.Empty(t, list)
	})

	t.Run("sqlc GetByID cannot see another tenant's vendor (RLS → vendor_not_found)", func(t *testing.T) {
		got, err := sqlcRepo.GetByID(reqCtx, idB, tA)
		require.Error(t, err, "RLS hides tenant B's row → the GORM path's vendor_not_found error")
		require.Nil(t, got)
	})

	// --- List: final deferred-reads phase (3 optional predicates + pagination) --
	t.Run("sqlc List with no filter returns all tenant-A vendors, display_name ASC", func(t *testing.T) {
		list, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.VendorFilter{}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 4, total, "Acme, Caterpillar, Senelec, Zenith — tenant B's OtherCo excluded (RLS)")
		require.Len(t, list, 4)
		require.Equal(t, []string{"Acme", "Caterpillar", "Senelec", "Zenith"}, vendorNames(list))
	})

	t.Run("sqlc List filters by kind", func(t *testing.T) {
		list, total, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.VendorFilter{Kind: kindPtr(financialDomain.VendorKindUtility)}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{"Senelec"}, vendorNames(list))
	})

	t.Run("sqlc List filters by status", func(t *testing.T) {
		list, total, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.VendorFilter{Status: statusPtr(financialDomain.VendorStatusSuspended)}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{"Zenith"}, vendorNames(list))
	})

	t.Run("sqlc List filters by search across display_name/legal_name/email", func(t *testing.T) {
		list, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.VendorFilter{Search: "zenith"}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total, "case-insensitive ILIKE match on email")
		require.Equal(t, []string{"Zenith"}, vendorNames(list))
	})

	t.Run("sqlc List combines kind + status (AND)", func(t *testing.T) {
		list, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.VendorFilter{
			Kind: kindPtr(financialDomain.VendorKindContractor), Status: statusPtr(financialDomain.VendorStatusActive),
		}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 2, total, "Acme + Caterpillar; Zenith excluded by status")
		require.Equal(t, []string{"Acme", "Caterpillar"}, vendorNames(list))
	})

	t.Run("sqlc List paginates", func(t *testing.T) {
		page1, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.VendorFilter{}, 1, 2)
		require.NoError(t, err)
		require.EqualValues(t, 4, total, "total counts the whole set, not the page")
		require.Equal(t, []string{"Acme", "Caterpillar"}, vendorNames(page1))
		page2, _, err := sqlcRepo.List(reqCtx, tA, financialDomain.VendorFilter{}, 2, 2)
		require.NoError(t, err)
		require.Equal(t, []string{"Senelec", "Zenith"}, vendorNames(page2))
	})

	t.Run("sqlc List is tenant-scoped (RLS hides tenant B)", func(t *testing.T) {
		list, _, err := sqlcRepo.List(reqCtx, tA, financialDomain.VendorFilter{}, 1, 50)
		require.NoError(t, err)
		for _, v := range list {
			require.Equal(t, tenantA, v.TenantID.String(), "no tenant-B row may leak in")
		}
	})

	// --- Writes (Phase B): Create + Update over the same RLS-fenced pool ---------
	// execRole already holds INSERT/UPDATE/DELETE on financial.vendors (see the
	// setup grants above), so the write path is exercised on the SAME
	// container/schema/pool as the reads — no second testcontainer needed.

	t.Run("sqlc Create persists a fully-mapped row, tenant-scoped (RLS)", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()

		v, err := financialDomain.NewVendor(newTenant, createdBy, financialDomain.VendorKindUtility, "Write Test Utility")
		require.NoError(t, err)
		require.NoError(t, v.UpdateIdentity("Write Test Utility", "Write Test Utility SARL", "corporation",
			"TAX-123", "utility@example.com", "+221700000000", "net30"))

		require.NoError(t, sqlcRepo.Create(reqCtx, v), "pgx Create must succeed")

		got, err := sqlcRepo.GetByID(reqCtx, v.ID, newTenant)
		require.NoError(t, err, "the written row must be readable back by its own tenant")
		require.NotNil(t, got)
		require.Equal(t, v.ID.String(), got.ID.String())
		require.Equal(t, newTenant.String(), got.TenantID.String())
		require.Equal(t, financialDomain.VendorKindUtility, got.VendorKind)
		require.Equal(t, "Write Test Utility", got.DisplayName)
		require.Equal(t, "Write Test Utility SARL", got.LegalName)
		require.Equal(t, financialDomain.VendorStatusActive, got.Status)
		require.Equal(t, createdBy.String(), got.CreatedBy.String())

		// RLS: another tenant must not see the just-written row.
		_, err = sqlcRepo.GetByID(reqCtx, v.ID, sharedDomain.NewID())
		require.Error(t, err, "a different tenant must not read the written row (RLS)")
	})

	t.Run("bank details are the vendor's primary payout account in party_accounts", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()

		v, err := financialDomain.NewVendor(newTenant, createdBy, financialDomain.VendorKindContractor, "Plombier Koné")
		require.NoError(t, err)
		v.BankDetails = &financialDomain.VendorBankDetails{BankName: "SGBCI", AccountNumber: "000111", IBAN: "CI93CI0080111"}
		require.NoError(t, sqlcRepo.Create(reqCtx, v))

		got, err := sqlcRepo.GetByID(reqCtx, v.ID, newTenant)
		require.NoError(t, err)
		require.NotNil(t, got.BankDetails)
		require.Equal(t, "SGBCI", got.BankDetails.BankName)
		require.Equal(t, "000111", got.BankDetails.AccountNumber)
		require.Equal(t, "Plombier Koné", got.BankDetails.AccountHolder, "holder defaults to the vendor's name")

		// Changing the bank details updates the same account.
		got.BankDetails.AccountNumber = "000222"
		require.NoError(t, sqlcRepo.Update(reqCtx, got))
		again, err := sqlcRepo.GetByID(reqCtx, v.ID, newTenant)
		require.NoError(t, err)
		require.Equal(t, "000222", again.BankDetails.AccountNumber)

		var n int
		require.NoError(t, adminDB.QueryRowContext(ctx,
			`SELECT count(*) FROM financial.party_accounts WHERE holder_type = 'vendor' AND holder_id = $1 AND is_primary AND active`,
			v.ID.String()).Scan(&n))
		require.Equal(t, 1, n, "one primary payout account per vendor")
	})

	t.Run("sqlc Update persists identity changes and a status transition, readable back", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()

		v, err := financialDomain.NewVendor(newTenant, createdBy, financialDomain.VendorKindContractor, "Original Name")
		require.NoError(t, err)
		require.NoError(t, sqlcRepo.Create(reqCtx, v))

		loaded, err := sqlcRepo.GetByID(reqCtx, v.ID, newTenant)
		require.NoError(t, err)

		require.NoError(t, loaded.UpdateIdentity("Updated Name", "Updated Legal", "", "", "", "", ""))
		require.NoError(t, loaded.Suspend("non-payment"))
		require.NoError(t, sqlcRepo.Update(reqCtx, loaded), "pgx Update must succeed")

		updated, err := sqlcRepo.GetByID(reqCtx, v.ID, newTenant)
		require.NoError(t, err)
		require.Equal(t, "Updated Name", updated.DisplayName)
		require.Equal(t, "Updated Legal", updated.LegalName)
		require.Equal(t, financialDomain.VendorStatusSuspended, updated.Status)

		// Wrong-tenant update → 0 rows affected → vendor_not_found_or_stale.
		loaded.TenantID = sharedDomain.NewID()
		err = sqlcRepo.Update(reqCtx, loaded)
		require.Error(t, err)
	})
}

// vendorNames projects vendors to a comparable []string in order.
func vendorNames(vendors []*financialDomain.Vendor) []string {
	out := make([]string, 0, len(vendors))
	for _, v := range vendors {
		out = append(out, v.DisplayName)
	}
	return out
}

func kindPtr(k financialDomain.VendorKind) *financialDomain.VendorKind       { return &k }
func statusPtr(s financialDomain.VendorStatus) *financialDomain.VendorStatus { return &s }
