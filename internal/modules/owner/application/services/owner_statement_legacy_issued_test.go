package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// seedLegacyIssued seeds a statement left in the legacy status 'issued', as
// generation used to leave every statement.
func seedLegacyIssued(repo *MockFinancialRepository, tenantID, ownerID domain.ID, net int64) *ownerDomain.OwnerStatement {
	stmt := seedStatementWithNet(repo, tenantID, ownerID, net)
	stmt.Status = ownerDomain.StatementStatusIssued
	_ = repo.UpdateStatement(context.Background(), stmt)
	return stmt
}

func TestGenerateStatement_SettlesTheNewStatement(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerRepo, _, _ := setupStatementService()
	tenantID, ownerID := domain.NewID(), domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	// No rule can trip on this statement: it is finalized (ready to send).
	svc.SetReviewRules(fixedRules{ReviewRules{}}, fakeAttention{})

	resp, err := svc.GenerateStatement(ctx, GenerateStatementRequest{
		OwnerID:       ownerID,
		TenantID:      tenantID,
		GeneratedBy:   domain.NewID(),
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
			EndDate:   time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC),
			Month:     11,
			Year:      2026,
		},
		IncludeEmpty: true,
	})
	require.NoError(t, err)
	assert.Equal(t, ownerDomain.OwnerStatementStatusFinalized, resp.Statement.Status)
	assert.Empty(t, resp.ReviewReasons)
}

func TestSettleLegacyIssued_CleanStatementIsReadyToSend(t *testing.T) {
	ctx := context.Background()
	svc, repo, ownerRepo, _, _ := setupStatementService()
	tenantID, ownerID := domain.NewID(), domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	svc.SetReviewRules(fixedRules{DefaultReviewRules}, fakeAttention{})

	stmt := seedLegacyIssued(repo, tenantID, ownerID, 450_000)
	saved, err := svc.SettleLegacyIssuedStatement(ctx, tenantID, stmt.ID, domain.NewID())
	require.NoError(t, err)
	assert.Equal(t, ownerDomain.OwnerStatementStatusFinalized, saved.Status)
	assert.Empty(t, StatementReviewReasons(saved))
}

func TestSettleLegacyIssued_FlaggedStatementIsHeldForReview(t *testing.T) {
	ctx := context.Background()
	svc, repo, ownerRepo, _, _ := setupStatementService()
	tenantID, ownerID := domain.NewID(), domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	svc.SetReviewRules(fixedRules{DefaultReviewRules}, fakeAttention{held: 1})

	stmt := seedLegacyIssued(repo, tenantID, ownerID, 450_000)
	saved, err := svc.SettleLegacyIssuedStatement(ctx, tenantID, stmt.ID, domain.NewID())
	require.NoError(t, err)
	assert.Equal(t, ownerDomain.OwnerStatementStatusPendingReview, saved.Status)
	assert.NotEmpty(t, StatementReviewReasons(saved))
}

func TestSettleLegacyIssued_LeavesSentAndOtherStatementsAlone(t *testing.T) {
	ctx := context.Background()
	svc, repo, ownerRepo, _, _ := setupStatementService()
	tenantID, ownerID := domain.NewID(), domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	svc.SetReviewRules(fixedRules{DefaultReviewRules}, fakeAttention{})

	sent := seedLegacyIssued(repo, tenantID, ownerID, 450_000)
	sentAt := time.Now().UTC()
	sent.SentDate = &sentAt
	_ = repo.UpdateStatement(ctx, sent)
	_, err := svc.SettleLegacyIssuedStatement(ctx, tenantID, sent.ID, domain.NewID())
	require.Error(t, err)
	assert.Equal(t, ownerDomain.StatementStatusIssued, repo.statements[sent.ID].Status)

	draft := seedStatementWithNet(repo, tenantID, ownerID, 450_000)
	_, err = svc.SettleLegacyIssuedStatement(ctx, tenantID, draft.ID, domain.NewID())
	require.Error(t, err)
	assert.Equal(t, ownerDomain.OwnerStatementStatusDraft, repo.statements[draft.ID].Status)
}
