//go:build integration

package owner

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

// Exercises the sqlc statement reads (GetStatementByID / ByPeriod / Pending),
// the sqlc.narg GetStatementsByOwner (optional filters + exclude-list + whitelisted
// CASE sort), and the sqlc soft-delete — all on the RLS-forced owner_statements.

func makeStatement(t *testing.T, f *fixture, ownerID shared.ID, number string, month, year int, status ownerDomain.OwnerStatementStatus, amountDue float64) *ownerDomain.OwnerStatement {
	t.Helper()
	s := newStatement(f, ownerID)
	s.StatementNumber = number
	s.Period.Month = month
	s.Period.Year = year
	s.Status = status
	s.AmountDue = money(t, amountDue)
	return s
}

func TestStatementReads_SqlcAndNarg(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Read", "Owner", "", "read@test.local", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerFinancialRepository(f.pool)

	s1 := makeStatement(t, f, ownerID, "ST-001", 1, 2026, ownerDomain.StatementStatusIssued, 1000)
	s2 := makeStatement(t, f, ownerID, "ST-002", 2, 2026, ownerDomain.StatementStatusSent, 5000)
	s3 := makeStatement(t, f, ownerID, "ST-003", 1, 2026, ownerDomain.OwnerStatementStatusDraft, 2000)
	for _, s := range []*ownerDomain.OwnerStatement{s1, s2, s3} {
		require.NoError(t, repo.CreateStatement(ctx, s))
	}

	// GetStatementByID — found + fields, and not-found → typed domain error.
	got, err := repo.GetStatementByID(ctx, f.tenA, s1.ID)
	require.NoError(t, err)
	assert.Equal(t, s1.ID, got.ID)
	assert.Equal(t, "ST-001", got.StatementNumber)
	assert.Equal(t, s1.AmountDue.Amount, got.AmountDue.Amount)
	assert.Equal(t, "XOF", got.AmountDue.Currency)

	_, err = repo.GetStatementByID(ctx, f.tenA, shared.NewID())
	require.Error(t, err)

	// GetStatementsByPeriod — Jan 2026 → s1 + s3.
	byPeriod, err := repo.GetStatementsByPeriod(ctx, f.tenA, ownerDomain.StatementPeriod{Month: 1, Year: 2026})
	require.NoError(t, err)
	assert.Len(t, byPeriod, 2)

	// GetPendingStatements — issued/sent/viewed → s1 + s2 (not draft s3).
	pending, err := repo.GetPendingStatements(ctx, f.tenA)
	require.NoError(t, err)
	assert.Len(t, pending, 2)

	// GetStatementsByOwner — no filters → all 3.
	all, err := repo.GetStatementsByOwner(ctx, f.tenA, ownerID, ownerDomain.StatementFilters{})
	require.NoError(t, err)
	assert.EqualValues(t, 3, all.Total)
	assert.Len(t, all.Statements, 3)

	// PaymentStatus filter → only draft s3.
	draftOnly, err := repo.GetStatementsByOwner(ctx, f.tenA, ownerID, ownerDomain.StatementFilters{PaymentStatus: string(ownerDomain.OwnerStatementStatusDraft)})
	require.NoError(t, err)
	assert.EqualValues(t, 1, draftOnly.Total)
	require.Len(t, draftOnly.Statements, 1)
	assert.Equal(t, "ST-003", draftOnly.Statements[0].StatementNumber)

	// ExcludePaymentStatuses → drop drafts, keep s1 + s2.
	noDrafts, err := repo.GetStatementsByOwner(ctx, f.tenA, ownerID, ownerDomain.StatementFilters{
		ExcludePaymentStatuses: []string{string(ownerDomain.OwnerStatementStatusDraft)},
	})
	require.NoError(t, err)
	assert.EqualValues(t, 2, noDrafts.Total)

	// MinAmount (major units) → amount_due >= 2000 → s2 (5000) + s3 (2000).
	min := 2000.0
	byAmount, err := repo.GetStatementsByOwner(ctx, f.tenA, ownerID, ownerDomain.StatementFilters{MinAmount: &min, Currency: "XOF"})
	require.NoError(t, err)
	assert.EqualValues(t, 2, byAmount.Total)

	// Whitelisted sort by issued_date ASC must not error and returns all rows.
	sorted, err := repo.GetStatementsByOwner(ctx, f.tenA, ownerID, ownerDomain.StatementFilters{SortBy: "issued_date", SortOrder: "asc"})
	require.NoError(t, err)
	assert.Len(t, sorted.Statements, 3)

	// DeleteStatement (soft) → gone from reads.
	require.NoError(t, repo.DeleteStatement(ctx, f.tenA, ownerID, s3.ID))
	_, err = repo.GetStatementByID(ctx, f.tenA, s3.ID)
	require.Error(t, err)
	afterDelete, err := repo.GetStatementsByOwner(ctx, f.tenA, ownerID, ownerDomain.StatementFilters{})
	require.NoError(t, err)
	assert.EqualValues(t, 2, afterDelete.Total)
}
