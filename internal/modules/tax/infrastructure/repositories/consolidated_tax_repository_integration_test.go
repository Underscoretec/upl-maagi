//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// GORM-exit: validates the sqlc/pgx ConsolidatedTaxRepository against real Postgres with RLS
// (tax_accounts + property_assessments are FORCE RLS). Exercises the hazardous paths: split-Money
// round-trips, numeric↔float64 (tax_rate, compliance_score, land/building area), jsonb maps
// (exemptions/adjustments/metadata), text[] document-url lists, the date→timestamptz columns,
// optimistic-locking Update (+ stale-version failure), the Preload parent/child assembly, and the
// two dashboard aggregations.
func TestConsolidatedTaxRepository_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool from clone DSN")
	defer pool.Close()

	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	pmID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	repo := NewConsolidatedTaxRepository(pool, nil)
	ctx := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")
	now := time.Now().UTC().Truncate(time.Second)

	acc := &taxDomain.TaxAccount{
		PropertyID:        propertyID,
		OwnerID:           ownerID,
		TaxIdentifier:     "NCC-0001",
		Status:            taxDomain.TaxAccountStatus("active"),
		Country:           "SN",
		TaxJurisdiction:   "Dakar",
		PaymentSchedule:   taxDomain.PaymentScheduleType("quarterly"),
		Currency:          "XOF",
		Language:          "fr",
		LegalSystem:       taxDomain.LegalSystemType("civil_law"),
		CurrentAssessment: sharedDomain.Money{Amount: 5000000, Currency: "XOF"},
		YearlyTaxAmount:   sharedDomain.Money{Amount: 1200000, Currency: "XOF"},
		CurrentTaxYear:    2026,
		TaxPeriodStart:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		TaxPeriodEnd:      time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
		NextPaymentDue:    &now,
		IsCompliant:       true,
		ComplianceScore:   95.5,
		PropertyManagerID: &pmID,
	}
	acc.ID = sharedDomain.NewID()
	acc.TenantID = tenantID
	acc.CreatedBy = userID
	acc.UpdatedBy = userID
	acc.Version = 1
	acc.CreatedAt = now
	acc.UpdatedAt = now

	require.NoError(t, repo.CreateTaxAccount(ctx, acc))

	// Read-back: Money + numeric + timestamptz round-trip.
	got, err := repo.GetTaxAccountByID(ctx, acc.ID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, int64(5000000), got.CurrentAssessment.Amount)
	assert.Equal(t, "XOF", got.CurrentAssessment.Currency)
	assert.Equal(t, int64(1200000), got.YearlyTaxAmount.Amount)
	assert.InDelta(t, 95.5, got.ComplianceScore, 0.001, "numeric compliance_score round-trip")
	assert.Equal(t, "NCC-0001", got.TaxIdentifier)
	require.NotNil(t, got.NextPaymentDue)
	assert.True(t, now.Equal(*got.NextPaymentDue), "next_payment_due timestamptz round-trip")

	byProp, err := repo.GetTaxAccountByProperty(ctx, propertyID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, acc.ID, byProp.ID)

	byIdent, err := repo.FindByTaxIdentifier(ctx, "NCC-0001")
	require.NoError(t, err)
	assert.Equal(t, acc.ID, byIdent.ID)

	// Optimistic-locking update: succeeds at the current version, bumps it.
	got.ComplianceScore = 88.0
	got.CurrentAssessment = sharedDomain.Money{Amount: 6000000, Currency: "XOF"}
	require.NoError(t, repo.UpdateTaxAccount(ctx, got))
	assert.Equal(t, 2, got.Version, "version incremented after update")
	reloaded, err := repo.GetTaxAccountByID(ctx, acc.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(6000000), reloaded.CurrentAssessment.Amount)
	assert.InDelta(t, 88.0, reloaded.ComplianceScore, 0.001)

	// Stale version → rejected.
	stale := *reloaded
	stale.Version = 1
	assert.Error(t, repo.UpdateTaxAccount(ctx, &stale), "stale version must fail optimistic lock")

	// Assessment with all the hazardous field types.
	land := 250.5
	share := 100.0
	assess := &taxDomain.PropertyTaxAssessment{
		TaxAccountID:     acc.ID,
		PropertyID:       propertyID,
		AssessmentNumber: "ASSESS-0001",
		TaxYear:          2026,
		TaxPeriod:        taxDomain.TaxPeriod("annual"),
		AssessedValue:    sharedDomain.Money{Amount: 5000000, Currency: "XOF"},
		TaxRate:          0.015,
		TaxAmount:        sharedDomain.Money{Amount: 75000, Currency: "XOF"},
		TaxAuthority:     "DGID",
		AssessmentDate:   now,
		IssuedDate:       now,
		DueDate:          time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC),
		Exemptions:       map[string]interface{}{"senior": float64(5000)},
		ExemptionAmount:  sharedDomain.Money{Amount: 5000, Currency: "XOF"},
		AdjustmentAmount: sharedDomain.Money{Amount: 0, Currency: "XOF"},
		FinalTaxAmount:   sharedDomain.Money{Amount: 70000, Currency: "XOF"},
		LandArea:         &land,
		PaymentStatus:    taxDomain.TaxPaymentStatus("pending"),
		TotalPaid:        sharedDomain.Money{Amount: 0, Currency: "XOF"},
		BalanceDue:       sharedDomain.Money{Amount: 70000, Currency: "XOF"},
		OwnerID:          &ownerID,
		OwnerSharePercentage: &share,
		ReceiptDocumentURLs:  []string{"https://example.test/r1.pdf", "https://example.test/r2.pdf"},
		Metadata:             map[string]interface{}{"source": "import"},
	}
	assess.ID = sharedDomain.NewID()
	assess.TenantID = tenantID
	assess.CreatedBy = userID
	assess.UpdatedBy = userID
	assess.CreatedAt = now
	assess.UpdatedAt = now

	require.NoError(t, repo.CreatePropertyTaxAssessment(ctx, assess))

	gotA, err := repo.GetPropertyTaxAssessmentByID(ctx, assess.ID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, gotA)
	assert.Equal(t, int64(5000000), gotA.AssessedValue.Amount)
	assert.Equal(t, int64(70000), gotA.FinalTaxAmount.Amount)
	assert.Equal(t, int64(5000), gotA.ExemptionAmount.Amount)
	assert.InDelta(t, 0.015, gotA.TaxRate, 0.0000001, "numeric tax_rate round-trip")
	require.NotNil(t, gotA.LandArea)
	assert.InDelta(t, 250.5, *gotA.LandArea, 0.001, "numeric land_area round-trip")
	assert.Equal(t, float64(5000), gotA.Exemptions["senior"], "jsonb exemptions round-trip")
	assert.Equal(t, "import", gotA.Metadata["source"], "jsonb metadata round-trip")
	require.Len(t, gotA.ReceiptDocumentURLs, 2, "text[] round-trip")
	assert.Equal(t, "https://example.test/r1.pdf", gotA.ReceiptDocumentURLs[0])
	assert.True(t, gotA.DueDate.Equal(assess.DueDate), "due_date timestamptz round-trip")

	// Preload assembly: the account's assessments come back on the list.
	accounts, total, err := repo.ListTaxAccountsByOwner(ctx, ownerID, tenantID, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, accounts, 1)
	assert.Len(t, accounts[0].PropertyAssessments, 1, "Preload assembled the child assessment")

	byOwnerA, totalA, err := repo.ListPropertyTaxAssessmentsByOwner(ctx, ownerID, tenantID, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(1), totalA)
	assert.Len(t, byOwnerA, 1)

	byPmA, totalPm, err := repo.ListPropertyTaxAssessmentsByPropertyManager(ctx, pmID, tenantID, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(1), totalPm)
	assert.Len(t, byPmA, 1)

	// Dashboards.
	summary, err := repo.GetOwnerTaxSummary(ctx, ownerID, tenantID, nil, 2026)
	require.NoError(t, err)
	assert.Equal(t, int64(1), summary["assessment_count"])
	assert.Equal(t, int64(70000), summary["total_assessed"])

	dash, err := repo.GetPropertyManagerTaxDashboard(ctx, pmID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), dash["total_assessments"])
	assert.Equal(t, int64(1), dash["total_owners"])
}
