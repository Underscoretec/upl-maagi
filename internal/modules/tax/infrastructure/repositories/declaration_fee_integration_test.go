//go:build integration

package repositories

import (
	"context"
	"maagi/internal/modules/tax/application/interfaces"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Declaration fee features against real Postgres with FORCE RLS: the rental value read, the taxpayer
// type derived from the owner, the owner's fee override, the change reason and the calendar template.

func seedOwner(t *testing.T, pool *pgxpool.Pool, tenantID sharedDomain.ID, ownerType, code string) sharedDomain.ID {
	t.Helper()
	id := sharedDomain.NewID()
	var err error
	if ownerType == "individual" {
		_, err = pool.Exec(context.Background(), `
			INSERT INTO owner.owners (id, tenant_id, owner_type, salutation, first_name, last_name, email, created_by, owner_code)
			VALUES ($1::uuid, $2::uuid, 'individual', 'mrs', 'Awa', 'Kone', $3, $4::uuid, $5)`,
			id.String(), tenantID.String(), code+"@example.com", sharedDomain.NewID().String(), code)
	} else {
		_, err = pool.Exec(context.Background(), `
			INSERT INTO owner.owners (id, tenant_id, owner_type, company_name, email, created_by, owner_code)
			VALUES ($1::uuid, $2::uuid, $3, 'SCI Konan', $4, $5::uuid, $6)`,
			id.String(), tenantID.String(), ownerType, code+"@example.com", sharedDomain.NewID().String(), code)
	}
	require.NoError(t, err)
	return id
}

func seedProperty(t *testing.T, pool *pgxpool.Pool, tenantID, ownerID sharedDomain.ID, title string) sharedDomain.ID {
	t.Helper()
	id := sharedDomain.NewID()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO property.properties (id, tenant_id, title, property_type, city, country, owner_id, created_by)
		VALUES ($1::uuid, $2::uuid, $3, 'apartment', 'Abidjan', 'CI', $4::uuid, $5::uuid)`,
		id.String(), tenantID.String(), title, ownerID.String(), sharedDomain.NewID().String())
	require.NoError(t, err)
	return id
}

func seedLease(t *testing.T, pool *pgxpool.Pool, tenantID, propertyID sharedDomain.ID, status, start, end string, monthly int64, currency string) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO rental.leases (id, tenant_id, lease_number, property_id, lease_type, status, start_date, end_date,
		                           created_by, monthly_rent, security_deposit)
		VALUES (gen_random_uuid(), $1::uuid, $2, $3::uuid, 'residential', $4::rental.lease_status, $5::date, $6::date,
		        $7::uuid, jsonb_build_object('amount', $8::bigint, 'currency', $9::text),
		        jsonb_build_object('amount', 0, 'currency', $9::text))`,
		tenantID.String(), "L-"+sharedDomain.NewID().String()[:8], propertyID.String(), status, start, end,
		sharedDomain.NewID().String(), monthly, currency)
	require.NoError(t, err)
}

func TestSqlcDeclarationFeeReader_RentalValuesForYear_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()
	reader := NewSqlcDeclarationFeeReader(pool)
	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := tenantCtx(tenantID)

	ownerA := seedOwner(t, pool, tenantID, "individual", "OWN-A")
	ownerB := seedOwner(t, pool, tenantID, "company", "OWN-B")
	full := seedProperty(t, pool, tenantID, ownerA, "A full year")
	partial := seedProperty(t, pool, tenantID, ownerA, "A partial")
	multi := seedProperty(t, pool, tenantID, ownerB, "B two leases")
	none := seedProperty(t, pool, tenantID, ownerB, "B no rent in the year")

	// Whole year at 100,000 a month = 1,200,000.
	seedLease(t, pool, tenantID, full, "active", "2026-01-01", "2027-12-31", 100_000, "XOF")
	// Starts 15 March (touches March to December = 10 months) at 50,000 = 500,000.
	seedLease(t, pool, tenantID, partial, "active", "2027-03-15", "2028-03-14", 50_000, "XOF")
	// Two leases: January to June (6 months at 80,000) and July to December (6 at 90,000) = 1,020,000.
	seedLease(t, pool, tenantID, multi, "expired", "2027-01-01", "2027-06-30", 80_000, "XOF")
	seedLease(t, pool, tenantID, multi, "active", "2027-07-01", "2028-06-30", 90_000, "XOF")
	// Terminated early on 31 January: counts January only.
	terminated := seedProperty(t, pool, tenantID, ownerB, "B terminated")
	seedLease(t, pool, tenantID, terminated, "terminated", "2026-01-01", "2028-12-31", 70_000, "XOF")
	_, err := pool.Exec(context.Background(), `UPDATE rental.leases SET termination_date = '2027-01-31' WHERE property_id = $1::uuid`, terminated.String())
	require.NoError(t, err)
	// Never counted: a draft, a cancelled lease, another currency, another year.
	seedLease(t, pool, tenantID, none, "draft", "2027-01-01", "2027-12-31", 999_000, "XOF")
	seedLease(t, pool, tenantID, none, "cancelled", "2027-01-01", "2027-12-31", 999_000, "XOF")
	seedLease(t, pool, tenantID, none, "active", "2027-01-01", "2027-12-31", 999_000, "EUR")
	seedLease(t, pool, tenantID, none, "expired", "2025-01-01", "2025-12-31", 999_000, "XOF")

	rows, err := reader.ListRentalValues(ctx, tenantID, 2027, "XOF", "CI", "")
	require.NoError(t, err)
	got := map[string]int64{}
	for _, r := range rows {
		got[r.PropertyTitle] = r.AnnualRentalValue
	}
	assert.Equal(t, map[string]int64{
		"A full year":  1_200_000,
		"A partial":    500_000,
		"B two leases": 1_020_000,
		"B terminated": 70_000,
	}, got)
	for _, r := range rows {
		switch r.PropertyTitle {
		case "A full year":
			assert.Equal(t, ownerA, r.OwnerID)
			assert.Equal(t, "Awa Kone", r.OwnerName)
			assert.Equal(t, "mrs", r.OwnerSalutation)
			assert.Equal(t, "OWN-A", r.OwnerCode)
		case "B two leases":
			assert.Equal(t, "SCI Konan", r.OwnerName)
			assert.Empty(t, r.OwnerSalutation, "a company is named without a title")
		}
		assert.Nil(t, r.OwnerOverride)
	}

	// An owner's override shows up on the row (through the taxpayer profile).
	acct, err := taxDomain.NewPropertyTaxAccount(tenantID, ownerA, sharedDomain.NewID(), "CI", nil)
	require.NoError(t, err)
	require.NoError(t, acct.SetDeclarationFeeOverride(&taxDomain.FeePolicy{Kind: taxDomain.FeePolicyDiscount, DiscountPercent: 40}, nil, acct.CreatedBy))
	require.NoError(t, NewSqlcPropertyTaxAccountRepository(pool, nil).Create(ctx, acct))
	rows, err = reader.ListRentalValues(ctx, tenantID, 2027, "XOF", "CI", "")
	require.NoError(t, err)
	for _, r := range rows {
		if r.OwnerID == ownerA {
			require.NotNil(t, r.OwnerOverride)
			assert.Equal(t, taxDomain.FeePolicyDiscount, r.OwnerOverride.Kind)
			assert.Equal(t, 40, r.OwnerOverride.DiscountPercent)
		} else {
			assert.Nil(t, r.OwnerOverride)
		}
	}
	// Persisted override round trip through the repository.
	back, err := NewSqlcPropertyTaxAccountRepository(pool, nil).GetByID(ctx, tenantID, acct.ID)
	require.NoError(t, err)
	require.NotNil(t, back.DeclarationFeeOverride())
	assert.Equal(t, 40, back.DeclarationFeeOverride().DiscountPercent)

	// Another year only sees what was in force then; another tenant sees nothing.
	rows, err = reader.ListRentalValues(ctx, tenantID, 2025, "XOF", "CI", "")
	require.NoError(t, err)
	require.Len(t, rows, 1, "only the 2025 lease was in force that year")
	assert.Equal(t, "B no rent in the year", rows[0].PropertyTitle)
	assert.Equal(t, int64(11_988_000), rows[0].AnnualRentalValue)
	otherRows, err := reader.ListRentalValues(tenantCtx(otherTenant), otherTenant, 2027, "XOF", "CI", "")
	require.NoError(t, err)
	assert.Empty(t, otherRows)

	// Search is accent- and case-insensitive on the owner's name and code and the property's title and
	// code; every row comes back, flagged.
	rows, err = reader.ListRentalValues(ctx, tenantID, 2027, "XOF", "CI", "KONÉ")
	require.NoError(t, err)
	matched := map[string]bool{}
	for _, r := range rows {
		matched[r.PropertyTitle] = r.MatchesSearch
		assert.Equal(t, "active", r.OwnerStatus)
	}
	assert.Equal(t, map[string]bool{"A full year": true, "A partial": true, "B two leases": false, "B terminated": false}, matched)
	rows, err = reader.ListRentalValues(ctx, tenantID, 2027, "XOF", "CI", "terminated")
	require.NoError(t, err)
	for _, r := range rows {
		assert.Equal(t, r.PropertyTitle == "B terminated", r.MatchesSearch, r.PropertyTitle)
	}

	// An inactive owner is returned with its status; a deleted owner is left out.
	_, err = pool.Exec(context.Background(), `UPDATE owner.owners SET status = 'inactive' WHERE id = $1::uuid`, ownerB.String())
	require.NoError(t, err)
	rows, err = reader.ListRentalValues(ctx, tenantID, 2027, "XOF", "CI", "")
	require.NoError(t, err)
	for _, r := range rows {
		if r.OwnerID == ownerB {
			assert.Equal(t, "inactive", r.OwnerStatus)
		}
	}
	_, err = pool.Exec(context.Background(), `UPDATE owner.owners SET deleted_at = now() WHERE id = $1::uuid`, ownerB.String())
	require.NoError(t, err)
	rows, err = reader.ListRentalValues(ctx, tenantID, 2027, "XOF", "CI", "")
	require.NoError(t, err)
	for _, r := range rows {
		assert.NotEqual(t, ownerB, r.OwnerID, "a deleted owner is not in the report")
	}
	_, err = pool.Exec(context.Background(), `UPDATE owner.owners SET deleted_at = NULL, status = 'active' WHERE id = $1::uuid`, ownerB.String())
	require.NoError(t, err)

	// The owner type read.
	ot, err := reader.OwnerType(ctx, tenantID, ownerB)
	require.NoError(t, err)
	assert.Equal(t, "company", ot)
	ot, err = reader.OwnerType(tenantCtx(otherTenant), otherTenant, ownerB)
	require.NoError(t, err)
	assert.Equal(t, "", ot, "another agency's owner is invisible")

	// Owner names for screens: a person with their title, a company by its name without one.
	names, err := reader.OwnerNames(ctx, tenantID, []sharedDomain.ID{ownerA, ownerB})
	require.NoError(t, err)
	assert.Equal(t, interfaces.OwnerName{Name: "Awa Kone", Salutation: "mrs", OwnerType: "individual"}, names[ownerA])
	assert.Equal(t, interfaces.OwnerName{Name: "SCI Konan", OwnerType: "company"}, names[ownerB])
	names, err = reader.OwnerNames(tenantCtx(otherTenant), otherTenant, []sharedDomain.ID{ownerA})
	require.NoError(t, err)
	assert.Empty(t, names, "another agency's owners are invisible")
}

// Existing profiles take their taxpayer type from the owner record in the migration itself.
func TestMigration_TaxpayerTypeFromOwnerRecord_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()
	tenantID := sharedDomain.NewID()

	raw, err := os.ReadFile("../../../../infrastructure/database/migrations/20261214001632_tax_fiscal_profiles_and_rule_sets.sql")
	require.NoError(t, err)
	text := string(raw)
	start := strings.Index(text, "UPDATE tax.property_tax_accounts pta")
	require.GreaterOrEqual(t, start, 0, "the migration derives taxpayer_type from owner.owners")
	stmt := text[start : start+strings.Index(text[start:], ";")+1]

	cases := map[string]string{"individual": "individual", "company": "legal_entity", "trust": "legal_entity", "partnership": "legal_entity", "joint_tenancy": "legal_entity"}
	accounts := map[string]sharedDomain.ID{}
	i := 0
	for ownerType := range cases {
		i++
		owner := seedOwner(t, pool, tenantID, ownerType, "M-"+string(rune('A'+i)))
		acct := sharedDomain.NewID()
		_, err := pool.Exec(context.Background(), `INSERT INTO tax.property_tax_accounts (id, tenant_id, owner_id) VALUES ($1::uuid, $2::uuid, $3::uuid)`,
			acct.String(), tenantID.String(), owner.String())
		require.NoError(t, err)
		accounts[ownerType] = acct
	}
	_, err = pool.Exec(context.Background(), stmt)
	require.NoError(t, err)
	for ownerType, want := range cases {
		var got *string
		require.NoError(t, pool.QueryRow(context.Background(), `SELECT taxpayer_type FROM tax.property_tax_accounts WHERE id = $1::uuid`, accounts[ownerType].String()).Scan(&got))
		if want == "" {
			assert.Nil(t, got, ownerType+" stays unknown")
		} else {
			require.NotNil(t, got, ownerType)
			assert.Equal(t, want, *got, ownerType)
		}
	}
}
