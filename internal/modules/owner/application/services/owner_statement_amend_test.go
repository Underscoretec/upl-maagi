package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

func TestAmendStatement_LocksTheSentStatementAndOpensACorrectedRevisionForReview(t *testing.T) {
	ctx := context.Background()
	svc, repo, ownerRepo, _, _ := setupStatementService()
	tenantID, ownerID, actor := domain.NewID(), domain.NewID(), domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	sent := seedDraftStatement(repo, tenantID, ownerID)
	bringStatementToSentP9(svc, sent, tenantID, actor)

	_, err := svc.AmendStatement(ctx, sent.ID, tenantID, actor, "  ")
	require.Error(t, err, "a reason is required")

	res, err := svc.AmendStatement(ctx, sent.ID, tenantID, actor, "plumbing invoice was for unit 127")
	require.NoError(t, err)

	original, _ := repo.GetStatementByID(ctx, tenantID, sent.ID)
	assert.Equal(t, ownerDomain.OwnerStatementStatusSuperseded, original.Status, "the sent statement is kept as sent, locked")
	require.NotNil(t, res.Revision.SupersedesStatementID)
	assert.Equal(t, sent.ID, *res.Revision.SupersedesStatementID)
	assert.Equal(t, sent.RevisionNumber+1, res.Revision.RevisionNumber)
	assert.Equal(t, ownerDomain.OwnerStatementStatusPendingReview, res.Revision.Status, "the revision waits for review")

	reasons := StatementReviewReasons(res.Revision)
	require.Len(t, reasons, 1)
	assert.Equal(t, ReviewReasonAmendment, reasons[0].Code)
	assert.Equal(t, "plumbing invoice was for unit 127", reasons[0].Note)
	assert.Equal(t, sent.StatementNumber, reasons[0].Replaces)

	_, err = svc.AmendStatement(ctx, sent.ID, tenantID, actor, "again")
	assert.Error(t, err, "a superseded statement is not amended twice")
}

func TestAmendAndReturnToReview_FollowTheStatus(t *testing.T) {
	ctx := context.Background()
	svc, repo, ownerRepo, _, _ := setupStatementService()
	tenantID, ownerID, actor := domain.NewID(), domain.NewID(), domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(repo, tenantID, ownerID)
	_, _ = svc.OpenForReview(ctx, stmt.ID, tenantID, actor)
	_, _ = svc.FinalizeStatement(ctx, stmt.ID, tenantID, actor)

	_, err := svc.AmendStatement(ctx, stmt.ID, tenantID, actor, "wrong")
	assert.True(t, errors.Is(err, ErrStatementNotSent), "a statement not sent yet goes back to review instead: %v", err)

	back, err := svc.ReturnToReview(ctx, stmt.ID, tenantID, actor, "expense to fix")
	require.NoError(t, err)
	assert.Equal(t, ownerDomain.OwnerStatementStatusPendingReview, back.Status)

	_, err = svc.ReturnToReview(ctx, stmt.ID, tenantID, actor, "")
	assert.Error(t, err, "only a finalized statement returns to review")
}
