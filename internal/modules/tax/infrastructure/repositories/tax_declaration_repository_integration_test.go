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

// GORM-exit: validates the sqlc/pgx tax declaration repository against real Postgres with
// RLS (tax.tax_declarations is FORCE RLS). Exercises CRUD, the jsonb Money round-trip
// (declared/assessed/previous_arrears/penalties), the JSONMap validation_errors round-trip,
// the date→timestamptz conversion (the domain carries full time.Time, not a truncated date),
// the amendment_of linkage, and the single-query COUNT(*) FILTER statistics.
func TestSqlcTaxDeclarationRepository_Integration(t *testing.T) {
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
	seedPropertyTaxAccount(t, pool, taxAccountID, tenantID)

	repo := NewSqlcTaxDeclarationRepository(pool)
	ctx := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")

	reviewedAt := time.Date(2026, 3, 20, 14, 0, 0, 0, time.UTC)
	submitted := time.Date(2026, 3, 15, 10, 30, 0, 0, time.UTC)
	decl := &taxDomain.TaxDeclaration{
		TaxAccountID:      taxAccountID,
		PropertyCode:      "PROP-001",
		TaxCenter:         "Dakar Plateau",
		AccountingPost:    "AP-42",
		DeclarationNumber: "TAXDECL-0001",
		FilingReference:   "FR-0001",
		TaxYear:           2026,
		PeriodStart:       time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		PeriodEnd:         time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
		DeclarationType:   taxDomain.DeclarationTypeAnnual,
		FilingDate:        time.Date(2026, 3, 15, 10, 30, 0, 0, time.UTC),
		FilingDeadline:    time.Date(2026, 4, 30, 23, 59, 0, 0, time.UTC),
		SubmittedDate:     &submitted,
		Status:            taxDomain.DeclarationStatusSubmitted,
		DeclaredAmount:    sharedDomain.Money{Amount: 7500000, Currency: "XOF"},
		AssessedAmount:    sharedDomain.Money{Amount: 8000000, Currency: "XOF"},
		PreviousArrears:   sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		Penalties:         sharedDomain.Money{Amount: 25000, Currency: "XOF"},
		DocumentURL:       "https://example.test/decl/0001.pdf",
		ValidationErrors:  sharedDomain.JSONMap{"filing_reference": "duplicate"},
		SubmittedBy:       &userID,
		ReviewedBy:        &userID,
		ReviewedAt:        &reviewedAt,
		Notes:             "integration test declaration",
	}
	decl.ID = sharedDomain.NewID()
	decl.TenantID = tenantID
	decl.CreatedBy = userID
	decl.UpdatedBy = userID
	decl.CreatedAt = time.Now().UTC()
	decl.UpdatedAt = decl.CreatedAt

	require.NoError(t, repo.Save(ctx, decl))

	// FindByID round-trips jsonb Money, JSONMap, and the timestamptz (full time, not a date).
	got, err := repo.FindByID(ctx, decl.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "TAXDECL-0001", got.DeclarationNumber)
	assert.Equal(t, int64(7500000), got.DeclaredAmount.Amount)
	assert.Equal(t, "XOF", got.DeclaredAmount.Currency)
	assert.Equal(t, int64(8000000), got.AssessedAmount.Amount)
	assert.Equal(t, int64(100000), got.PreviousArrears.Amount)
	assert.Equal(t, int64(25000), got.Penalties.Amount)
	assert.Equal(t, taxDomain.DeclarationStatusSubmitted, got.Status)
	assert.Equal(t, taxAccountID, got.TaxAccountID)
	assert.Equal(t, "Dakar Plateau", got.TaxCenter)
	assert.Equal(t, "duplicate", got.ValidationErrors["filing_reference"])
	require.NotNil(t, got.SubmittedBy)
	assert.Equal(t, userID, *got.SubmittedBy)
	require.NotNil(t, got.ReviewedAt)
	assert.True(t, reviewedAt.Equal(*got.ReviewedAt), "reviewed_at timestamptz round-trip")
	require.NotNil(t, got.SubmittedDate)
	assert.True(t, submitted.Equal(*got.SubmittedDate), "submission_date timestamptz round-trip")
	// filing_date keeps its time component (proves date→timestamptz, not truncated).
	assert.True(t, decl.FilingDate.Equal(got.FilingDate), "filing_date timestamptz round-trip")
	assert.Equal(t, 10, got.FilingDate.UTC().Hour())
	assert.Nil(t, got.PropertyID)

	// Business queries.
	byAccount, err := repo.FindByTaxAccountID(ctx, taxAccountID)
	require.NoError(t, err)
	require.Len(t, byAccount, 1)

	byYear, err := repo.FindByTaxYear(ctx, tenantID, 2026)
	require.NoError(t, err)
	assert.Len(t, byYear, 1)

	byTenantYear, err := repo.FindByTenantIDAndYear(ctx, tenantID, 2026)
	require.NoError(t, err)
	assert.Len(t, byTenantYear, 1)

	byStatus, err := repo.FindByStatus(ctx, tenantID, taxDomain.DeclarationStatusSubmitted)
	require.NoError(t, err)
	assert.Len(t, byStatus, 1)

	byType, err := repo.FindByType(ctx, tenantID, taxDomain.DeclarationTypeAnnual)
	require.NoError(t, err)
	assert.Len(t, byType, 1)

	byNumber, err := repo.FindByDeclarationNumber(ctx, "TAXDECL-0001")
	require.NoError(t, err)
	assert.Equal(t, decl.ID, byNumber.ID)

	byRef, err := repo.FindByFilingReference(ctx, "FR-0001")
	require.NoError(t, err)
	assert.Equal(t, decl.ID, byRef.ID)

	// Amendment linkage (amendment_of, not the legacy original_decl_id).
	amendment := *decl
	amendment.ID = sharedDomain.NewID()
	amendment.DeclarationNumber = "TAXDECL-0001-A1"
	amendment.FilingReference = "FR-0001-A1"
	amendment.Status = taxDomain.DeclarationStatusAmended
	amendment.AmendmentOf = &decl.ID
	require.NoError(t, repo.Save(ctx, &amendment))

	amendments, err := repo.FindAmendments(ctx, decl.ID)
	require.NoError(t, err)
	require.Len(t, amendments, 1)
	assert.Equal(t, "TAXDECL-0001-A1", amendments[0].DeclarationNumber)

	// Update changes the assessed amount.
	got.AssessedAmount = sharedDomain.Money{Amount: 9000000, Currency: "XOF"}
	require.NoError(t, repo.Update(ctx, got))
	reloaded, err := repo.FindByID(ctx, decl.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(9000000), reloaded.AssessedAmount.Amount)

	// Statistics over an isolated tax year (single COUNT(*) FILTER query).
	statsYear := 2030
	seedDecl := func(num string, status taxDomain.DeclarationStatus, deadline time.Time) {
		d := *decl
		d.ID = sharedDomain.NewID()
		d.DeclarationNumber = num
		d.FilingReference = num + "-ref"
		d.TaxYear = statsYear
		d.Status = status
		d.FilingDate = time.Date(2030, 2, 1, 0, 0, 0, 0, time.UTC)
		d.FilingDeadline = deadline
		d.AmendmentOf = nil
		require.NoError(t, repo.Save(ctx, &d))
	}
	future := time.Date(2030, 12, 31, 0, 0, 0, 0, time.UTC)
	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	seedDecl("S-ACC", taxDomain.DeclarationStatusAccepted, future)   // accepted + on-time
	seedDecl("S-REJ", taxDomain.DeclarationStatusRejected, future)   // rejected
	seedDecl("S-SUB", taxDomain.DeclarationStatusSubmitted, future)  // on-time
	seedDecl("S-OVD", taxDomain.DeclarationStatusDraft, past)        // overdue (draft past deadline)

	stats, err := repo.GetDeclarationStats(ctx, tenantID, statsYear)
	require.NoError(t, err)
	assert.Equal(t, int64(4), stats.TotalDeclarations)
	assert.Equal(t, int64(1), stats.AcceptedDeclarations)
	assert.Equal(t, int64(1), stats.RejectedDeclarations)
	assert.Equal(t, int64(1), stats.OverdueDeclarations)
	// on-time: accepted(future) + submitted(future) = 2.
	assert.InDelta(t, 50.0, stats.OnTimeFilingRate, 0.01)

	// Delete; second delete is not-found.
	require.NoError(t, repo.Delete(ctx, decl.ID))
	_, err = repo.FindByID(ctx, decl.ID)
	require.Error(t, err)
	assert.Error(t, repo.Delete(ctx, decl.ID))
}
