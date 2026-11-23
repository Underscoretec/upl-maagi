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

// GORM-exit: validates the sqlc/pgx tax notice repository against real Postgres with RLS
// (tax.tax_notices is FORCE RLS — created by the companion reconciliation migration). Exercises
// CRUD, the nullable jsonb Money round-trip (set + nil), the timestamptz columns, and the
// status/type/pending-response finders.
func TestSqlcTaxNoticeRepository_Integration(t *testing.T) {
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

	repo := NewSqlcTaxNoticeRepository(pool)
	ctx := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")

	now := time.Now().UTC().Truncate(time.Second)
	due := now.AddDate(0, 0, 14)
	amount := sharedDomain.Money{Amount: 750000, Currency: "XOF"}
	notice := &taxDomain.TaxNotice{
		TaxAccountID:     taxAccountID,
		NoticeNumber:     "NOTICE-0001",
		NoticeType:       taxDomain.TaxNoticeType("assessment"),
		Status:           taxDomain.NoticeStatusPending,
		IssueDate:        now,
		DueDate:          &due,
		Title:            "Property tax assessment notice",
		Description:      "Annual assessment",
		Amount:           &amount,
		DocumentURL:      "https://example.test/notice/0001.pdf",
		ResponseRequired: true,
		IssuedBy:         "DGID",
		ProcessedBy:      &userID,
		Notes:            "integration test notice",
	}
	notice.ID = sharedDomain.NewID()
	notice.TenantID = tenantID
	notice.CreatedBy = userID
	notice.UpdatedBy = userID
	notice.CreatedAt = now
	notice.UpdatedAt = now

	require.NoError(t, repo.Save(ctx, notice))

	// FindByID round-trips the nullable jsonb Money + timestamptz + status.
	got, err := repo.FindByID(ctx, notice.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "NOTICE-0001", got.NoticeNumber)
	assert.Equal(t, taxDomain.NoticeStatusPending, got.Status)
	require.NotNil(t, got.Amount, "nullable Money round-trips when set")
	assert.Equal(t, int64(750000), got.Amount.Amount)
	assert.Equal(t, "XOF", got.Amount.Currency)
	require.NotNil(t, got.DueDate)
	assert.True(t, due.Equal(*got.DueDate), "due_date timestamptz round-trip")
	assert.True(t, got.ResponseRequired)
	require.NotNil(t, got.ProcessedBy)
	assert.Equal(t, userID, *got.ProcessedBy)

	byNumber, err := repo.FindByNoticeNumber(ctx, "NOTICE-0001")
	require.NoError(t, err)
	assert.Equal(t, notice.ID, byNumber.ID)

	byAccount, err := repo.FindByTaxAccountID(ctx, taxAccountID)
	require.NoError(t, err)
	assert.Len(t, byAccount, 1)

	byStatus, err := repo.FindByStatus(ctx, tenantID, taxDomain.NoticeStatusPending)
	require.NoError(t, err)
	assert.Len(t, byStatus, 1)

	byType, err := repo.FindByType(ctx, tenantID, taxDomain.TaxNoticeType("assessment"))
	require.NoError(t, err)
	assert.Len(t, byType, 1)

	pending, err := repo.FindPendingResponse(ctx, tenantID)
	require.NoError(t, err)
	assert.Len(t, pending, 1)

	// A notice with NO amount round-trips as nil.
	noAmt := *notice
	noAmt.ID = sharedDomain.NewID()
	noAmt.NoticeNumber = "NOTICE-0002"
	noAmt.Amount = nil
	noAmt.ResponseRequired = false
	require.NoError(t, repo.Save(ctx, &noAmt))
	got2, err := repo.FindByID(ctx, noAmt.ID)
	require.NoError(t, err)
	assert.Nil(t, got2.Amount, "nil Money round-trips as nil")

	// Update changes the status.
	got.Status = taxDomain.NoticeStatusResolved
	require.NoError(t, repo.Update(ctx, got))
	reloaded, err := repo.FindByID(ctx, notice.ID)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.NoticeStatusResolved, reloaded.Status)

	// Delete; second delete is not-found.
	require.NoError(t, repo.Delete(ctx, notice.ID))
	_, err = repo.FindByID(ctx, notice.ID)
	require.Error(t, err)
	assert.Error(t, repo.Delete(ctx, notice.ID))
}
