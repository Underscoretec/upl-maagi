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

// GORM-exit: validates the sqlc/pgx tax legal proceeding repository against real Postgres with RLS
// (tax.tax_legal_proceedings is FORCE RLS). The domain was reshaped to the table schema, so this
// exercises the split-column Money round-trip (disputed/penalty/interest/settlement), the four
// timestamptz columns, the jsonb payment_plan/metadata maps + the case_documents jsonb array, and
// the status/case-type/active finders plus the stats aggregate.
func TestSqlcTaxLegalProceedingRepository_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool from clone DSN")
	defer pool.Close()

	tenantID := sharedDomain.NewID()
	taxAccountID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	seedTaxAccount(t, pool, taxAccountID, tenantID, userID)

	repo := NewSqlcTaxLegalProceedingRepository(pool)
	ctx := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")

	now := time.Now().UTC().Truncate(time.Second)
	hearing := now.AddDate(0, 1, 0)
	deadline := now.AddDate(0, 2, 0)
	rep := "Me. Diallo"
	notes := "integration test proceeding"

	proc := &taxDomain.TaxLegalProceeding{
		BaseEntity:          sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, userID),
		TaxAccountID:        taxAccountID,
		CaseNumber:          "CASE-0001",
		CaseType:            "dispute",
		InitiatedBy:         "taxpayer",
		TaxAuthority:        "DGID",
		LegalRepresentative: &rep,
		DisputedAmount:      sharedDomain.Money{Amount: 1_500_000, Currency: "XOF"},
		PenaltyAmount:       sharedDomain.Money{Amount: 200_000, Currency: "XOF"},
		InterestAmount:      sharedDomain.Money{Amount: 50_000, Currency: "XOF"},
		Status:              "open",
		FilingDate:          now,
		HearingDate:         &hearing,
		AppealDeadline:      &deadline,
		PaymentPlan:         sharedDomain.JSONMap{"installments": float64(3), "frequency": "monthly"},
		CaseDocuments:       []string{"https://example.test/doc1.pdf", "https://example.test/doc2.pdf"},
		Notes:               &notes,
		Metadata:            sharedDomain.JSONMap{"source": "import"},
	}

	require.NoError(t, repo.Save(ctx, proc))

	// FindByID round-trips split Money, timestamptz, jsonb map + array, nullable text.
	got, err := repo.FindByID(ctx, proc.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "CASE-0001", got.CaseNumber)
	assert.Equal(t, "dispute", got.CaseType)
	assert.Equal(t, "open", got.Status)
	assert.Equal(t, int64(1_500_000), got.DisputedAmount.Amount)
	assert.Equal(t, "XOF", got.DisputedAmount.Currency)
	assert.Equal(t, int64(200_000), got.PenaltyAmount.Amount)
	assert.Equal(t, int64(50_000), got.InterestAmount.Amount)
	require.NotNil(t, got.LegalRepresentative)
	assert.Equal(t, rep, *got.LegalRepresentative)
	assert.True(t, now.Equal(got.FilingDate), "filing_date timestamptz round-trip")
	require.NotNil(t, got.HearingDate)
	assert.True(t, hearing.Equal(*got.HearingDate), "hearing_date timestamptz round-trip")
	require.NotNil(t, got.AppealDeadline)
	assert.True(t, deadline.Equal(*got.AppealDeadline))
	assert.Equal(t, "monthly", got.PaymentPlan["frequency"])
	assert.Len(t, got.CaseDocuments, 2)
	assert.Equal(t, "import", got.Metadata["source"])

	byNumber, err := repo.FindByCaseNumber(ctx, "CASE-0001")
	require.NoError(t, err)
	assert.Equal(t, proc.ID, byNumber.ID)

	byAccount, err := repo.FindByTaxAccountID(ctx, taxAccountID)
	require.NoError(t, err)
	assert.Len(t, byAccount, 1)

	byStatus, err := repo.FindByStatus(ctx, tenantID, "open")
	require.NoError(t, err)
	assert.Len(t, byStatus, 1)

	byType, err := repo.FindByType(ctx, tenantID, "dispute")
	require.NoError(t, err)
	assert.Len(t, byType, 1)

	active, err := repo.FindActive(ctx, tenantID)
	require.NoError(t, err)
	assert.Len(t, active, 1, "open proceeding counts as active")

	// Stats: one active proceeding, disputed total outstanding.
	stats, err := repo.GetLegalProceedingStats(ctx, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), stats.ActiveProceedings)
	assert.Equal(t, int64(0), stats.ResolvedProceedings)
	assert.Equal(t, int64(1_500_000), stats.TotalOutstanding.Amount)

	// Update to a terminal state with a decision date + settlement amount.
	decision := now.AddDate(0, 3, 0)
	got.Status = "settled"
	got.DecisionDate = &decision
	got.SettlementAmount = sharedDomain.Money{Amount: 900_000, Currency: "XOF"}
	got.Outcome = strPtr("settled out of court")
	got.UpdatedBy = userID
	require.NoError(t, repo.Update(ctx, got))

	reloaded, err := repo.FindByID(ctx, proc.ID)
	require.NoError(t, err)
	assert.Equal(t, "settled", reloaded.Status)
	require.NotNil(t, reloaded.DecisionDate)
	assert.True(t, decision.Equal(*reloaded.DecisionDate))
	assert.Equal(t, int64(900_000), reloaded.SettlementAmount.Amount)
	require.NotNil(t, reloaded.Outcome)
	assert.Equal(t, "settled out of court", *reloaded.Outcome)

	// After settling it is no longer active but counts as resolved.
	active2, err := repo.FindActive(ctx, tenantID)
	require.NoError(t, err)
	assert.Empty(t, active2)
	stats2, err := repo.GetLegalProceedingStats(ctx, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), stats2.ActiveProceedings)
	assert.Equal(t, int64(1), stats2.ResolvedProceedings)

	// Delete; second delete is not-found.
	require.NoError(t, repo.Delete(ctx, proc.ID))
	_, err = repo.FindByID(ctx, proc.ID)
	require.Error(t, err)
	assert.Error(t, repo.Delete(ctx, proc.ID))
}

func strPtr(s string) *string { return &s }

// seedTaxAccount inserts a minimal tax.tax_accounts row (the FK target of
// tax_legal_proceedings.tax_account_id).
func seedTaxAccount(t *testing.T, pool *pgxpool.Pool, id, tenantID, userID sharedDomain.ID) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO tax.tax_accounts (
			id, tenant_id, property_id, owner_id, tax_identifier, country,
			current_tax_year, tax_period_start, tax_period_end, created_by
		) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, $6, $7, NOW(), NOW(), $8::uuid)
		ON CONFLICT (id) DO NOTHING`,
		id.String(), tenantID.String(), sharedDomain.NewID().String(), sharedDomain.NewID().String(),
		"TAX-"+id.String()[:8], "SN", 2026, userID.String())
	require.NoError(t, err, "seed tax.tax_accounts")
}
