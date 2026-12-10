package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

type fixedRules struct{ r ReviewRules }

func (f fixedRules) OwnerStatementReviewRules(context.Context, domain.ID) (ReviewRules, error) {
	return f.r, nil
}

type fakeAttention struct {
	held, adjusted int
	err            error
}

func (f fakeAttention) HeldLines(context.Context, domain.ID, domain.ID) (int, error) {
	return f.held, f.err
}
func (f fakeAttention) AdvancesOrAdjustments(context.Context, domain.ID, domain.ID, time.Time, time.Time) (int, error) {
	return f.adjusted, f.err
}

func xof(v int64) domain.Money { return domain.Money{Amount: v, Currency: "XOF"} }

// seedStatementWithNet seeds an April draft with the given net due.
func seedStatementWithNet(repo *MockFinancialRepository, tenantID, ownerID domain.ID, net int64) *ownerDomain.OwnerStatement {
	stmt := seedDraftStatement(repo, tenantID, ownerID)
	stmt.NetAmount = xof(net)
	stmt.GrossRentalIncome = xof(500_000)
	_ = repo.UpdateStatement(context.Background(), stmt)
	return stmt
}

func TestSettleGenerated_CleanStatementIsReadyToSend(t *testing.T) {
	ctx := context.Background()
	svc, repo, ownerRepo, _, _ := setupStatementService()
	tenantID, ownerID := domain.NewID(), domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	svc.SetReviewRules(fixedRules{DefaultReviewRules}, fakeAttention{})

	stmt := seedStatementWithNet(repo, tenantID, ownerID, 450_000)
	saved, err := svc.SettleGeneratedStatement(ctx, stmt, domain.NewID())
	require.NoError(t, err)
	assert.Equal(t, ownerDomain.OwnerStatementStatusFinalized, saved.Status)
	assert.Empty(t, StatementReviewReasons(saved))
}

func TestSettleGenerated_HoldsForReviewWithTheReasons(t *testing.T) {
	ctx := context.Background()
	svc, repo, ownerRepo, _, _ := setupStatementService()
	tenantID, ownerID := domain.NewID(), domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	svc.SetReviewRules(fixedRules{DefaultReviewRules}, fakeAttention{held: 2, adjusted: 1})

	// March was 1 000 000; April owes the agency.
	march := seedDraftStatement(repo, tenantID, ownerID)
	march.Period.StartDate = time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	march.Period.EndDate = time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC)
	march.NetAmount = xof(1_000_000)
	_ = repo.UpdateStatement(ctx, march)

	stmt := seedStatementWithNet(repo, tenantID, ownerID, -63_600)
	saved, err := svc.SettleGeneratedStatement(ctx, stmt, domain.NewID())
	require.NoError(t, err)
	assert.Equal(t, ownerDomain.OwnerStatementStatusPendingReview, saved.Status)

	codes := map[string]ReviewReason{}
	for _, r := range StatementReviewReasons(saved) {
		codes[r.Code] = r
	}
	assert.Contains(t, codes, ReviewReasonOwnerOwes)
	assert.Contains(t, codes, ReviewReasonHeldLines)
	assert.Equal(t, 2, codes[ReviewReasonHeldLines].Count)
	assert.Contains(t, codes, ReviewReasonAdjustment)
	if assert.Contains(t, codes, ReviewReasonNetChange) {
		assert.InDelta(t, -106, *codes[ReviewReasonNetChange].Percent, 0.5)
	}
}

func TestReviewReasons_RulesCanBeTurnedOff_AndAnUnreadableCheckAsksForReview(t *testing.T) {
	ctx := context.Background()
	svc, repo, ownerRepo, _, _ := setupStatementService()
	tenantID, ownerID := domain.NewID(), domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedStatementWithNet(repo, tenantID, ownerID, -10)

	svc.SetReviewRules(nil, fakeAttention{err: errors.New("db down")})
	assert.Empty(t, svc.reviewReasons(ctx, stmt, ReviewRules{}), "no rule on, nothing to review")

	got := svc.reviewReasons(ctx, stmt, ReviewRules{HeldOrAdjusted: true})
	assert.Len(t, got, 2, "a check that cannot be read asks for review: %v", got)

	got = svc.reviewReasons(ctx, stmt, ReviewRules{Always: true})
	require.Len(t, got, 1)
	assert.Equal(t, ReviewReasonAlways, got[0].Code)
}
