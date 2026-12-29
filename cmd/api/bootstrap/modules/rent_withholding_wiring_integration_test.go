//go:build integration

package modules

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/modules/tax/infrastructure/countrypack"
	taxRepositories "maagi/internal/modules/tax/infrastructure/repositories"
	"maagi/internal/shared/domain"
)

// loadCIRuleSets puts Côte d'Ivoire's rule sets from the reference country pack in the registry.
func loadCIRuleSets(t *testing.T) {
	t.Helper()
	raw, err := os.ReadFile("../../../../configs/reference/country_profiles.json")
	require.NoError(t, err)
	pack, err := countrypack.Load(raw, "CI")
	require.NoError(t, err)
	taxDomain.SetCountryRuleSets(map[string][]taxDomain.RuleSet{"CI": pack.RuleSets})
}

func seedWithholdingLease(t *testing.T, db *sql.DB, tenant domain.ID, ownerType string, from *string) domain.ID {
	t.Helper()
	owner, prop, lease := domain.NewID(), domain.NewID(), domain.NewID()
	_, err := db.Exec(`INSERT INTO owner.owners (id, tenant_id, owner_type, first_name, last_name, company_name, email, created_by, owner_code)
		VALUES ($1,$2,$3,'Test','Owner','SCI Test',$4,$2,$5)`, owner.String(), tenant.String(), ownerType, owner.String()+"@x.test", "P-"+owner.String()[:6])
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO property.properties (id, tenant_id, title, property_type, city, country, owner_id, created_by, property_code)
		VALUES ($1,$2,'Offices','commercial','Abidjan','CI',$3,$2,$4)`, prop.String(), tenant.String(), owner.String(), "PR-"+prop.String()[:6])
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO rental.leases (id, tenant_id, lease_number, property_id, lease_type, start_date, end_date, created_by, monthly_rent, security_deposit, withholding_from)
		VALUES ($1,$2,$3,$4,'commercial','2026-01-01','2027-12-31',$2,'{"amount":500000,"currency":"XOF"}','{"amount":0,"currency":"XOF"}',$5)`,
		lease.String(), tenant.String(), "L-"+lease.String()[:8], prop.String(), from)
	require.NoError(t, err)
	return lease
}

// TestRentWithholdingLinesAdapter_Integration: the adapter's SQL reads the lease's withholding period and
// the property owner's type and tax profile, and the rate follows the owner (15% company, 12% individual
// or SCI letting its own property), labelled in the country's language; no line before the withholding
// starts or when the lease does not withhold.
func TestRentWithholdingLinesAdapter_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	ctx := context.Background()
	db, pool := setupModulesDB(t)
	loadCIRuleSets(t)
	tenant := domain.NewID()
	seedOrgStatus(t, db, tenant, "active")
	adapter := rentWithholdingLinesAdapter{reader: taxRepositories.NewSqlcRentWithholdingReader(pool), country: func(context.Context, domain.ID) string { return "CI" }}

	from := "2026-03-01"
	company := seedWithholdingLease(t, db, tenant, "company", &from)
	person := seedWithholdingLease(t, db, tenant, "individual", &from)
	none := seedWithholdingLease(t, db, tenant, "company", nil)
	march := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

	lines, err := adapter.RentWithholdingLines(ctx, tenant, company, march)
	require.NoError(t, err)
	require.Len(t, lines, 1)
	assert.Equal(t, 1500, lines[0].RateBps)
	assert.Equal(t, 10000, lines[0].ShareBps)
	assert.Contains(t, lines[0].Description, "15")
	assert.Contains(t, lines[0].Description, "Acompte IRL")

	lines, err = adapter.RentWithholdingLines(ctx, tenant, person, march)
	require.NoError(t, err)
	require.Len(t, lines, 1)
	assert.Equal(t, 1200, lines[0].RateBps)

	// An SCI letting its own property (its tax profile says so) pays the individual rate; another kind of
	// SCI keeps the company rate.
	letting := seedWithholdingLease(t, db, tenant, "company", &from)
	managing := seedWithholdingLease(t, db, tenant, "company", &from)
	for lease, sub := range map[domain.ID]string{letting: "sci_location", managing: "sci_gestion"} {
		_, err = db.Exec(`INSERT INTO tax.property_tax_accounts (id, tenant_id, owner_id, jurisdiction_code, taxpayer_type, taxpayer_subcategory)
			SELECT $1, $2, p.owner_id, 'CI', 'legal_entity', $3 FROM rental.leases l JOIN property.properties p ON p.id = l.property_id WHERE l.id = $4`,
			domain.NewID().String(), tenant.String(), sub, lease.String())
		require.NoError(t, err)
	}
	lines, err = adapter.RentWithholdingLines(ctx, tenant, letting, march)
	require.NoError(t, err)
	require.Len(t, lines, 1)
	assert.Equal(t, 1200, lines[0].RateBps, "SCI de location immobilière")
	lines, err = adapter.RentWithholdingLines(ctx, tenant, managing, march)
	require.NoError(t, err)
	require.Len(t, lines, 1)
	assert.Equal(t, 1500, lines[0].RateBps, "SCI de gestion")

	lines, err = adapter.RentWithholdingLines(ctx, tenant, company, time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	assert.Empty(t, lines, "before the withholding starts")

	lines, err = adapter.RentWithholdingLines(ctx, tenant, none, march)
	require.NoError(t, err)
	assert.Empty(t, lines, "the lease does not withhold")
}
