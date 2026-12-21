package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

type fakeApprovalReader struct {
	items []WorkApprovalItem
	err   error
}

func (f fakeApprovalReader) ListPendingApprovals(context.Context, domain.ID, int) ([]WorkApprovalItem, error) {
	return f.items, f.err
}

func TestGetMyWorkItems_PendingApprovalsInAgencyQueue(t *testing.T) {
	svc := newTestMyWorkService()
	due := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	svc.SetWorkItemApprovalReader(fakeApprovalReader{items: []WorkApprovalItem{{
		ID: "pf-1", Kind: "lease_terms_approval", Title: "Approve proforma v1", Subtitle: "Test Proforma Flow · 717500 XOF",
		LinkEntity: "prospect", LinkID: "prospect-1", DueAt: &due,
	}}})

	resp, err := svc.GetMyWorkItems(context.Background(), domain.NewID(), domain.NewID(), "all", 50)
	require.NoError(t, err)
	require.Len(t, resp.Items, 1)
	it := resp.Items[0]
	assert.Equal(t, "approval", it.Source)
	assert.Equal(t, "lease_terms_approval", it.WorkType)
	assert.Equal(t, "prospect", it.LinkEntityType)
	assert.Equal(t, "prospect-1", it.LinkEntityID)
	assert.True(t, it.IsUnassigned, "addressed to the approver role, not a person")
	assert.False(t, it.Editable)
	assert.Equal(t, 1, resp.Counts.Unassigned)

	mine, err := svc.GetMyWorkItems(context.Background(), domain.NewID(), domain.NewID(), "mine", 50)
	require.NoError(t, err)
	assert.Empty(t, mine.Items)
}

func TestGetMyWorkItems_ApprovalReaderError_DegradesGracefully(t *testing.T) {
	svc := newTestMyWorkService()
	svc.SetWorkItemApprovalReader(fakeApprovalReader{err: errors.New("boom")})
	resp, err := svc.GetMyWorkItems(context.Background(), domain.NewID(), domain.NewID(), "all", 50)
	require.NoError(t, err)
	assert.Empty(t, resp.Items)
}

func TestGetMyWorkItems_SeveralApprovalSourcesAndAssignedItems(t *testing.T) {
	svc := newTestMyWorkService()
	me := domain.NewID()
	svc.SetWorkItemApprovalReader(fakeApprovalReader{items: []WorkApprovalItem{{ID: "pf-1", Kind: "lease_terms_approval"}}})
	svc.SetWorkItemApprovalReader(fakeApprovalReader{items: []WorkApprovalItem{
		{ID: "signature:d1", Kind: "payment_signature", AssigneeUserID: me.String()},
		{ID: "advance_approval:a1", Kind: "payment_advance_approval"},
	}})

	resp, err := svc.GetMyWorkItems(context.Background(), domain.NewID(), me, "all", 50)
	require.NoError(t, err)
	assert.Len(t, resp.Items, 3)
	assert.Equal(t, WorkItemCounts{Mine: 1, Agency: 3, Unassigned: 2}, resp.Counts)

	mine, err := svc.GetMyWorkItems(context.Background(), domain.NewID(), me, "mine", 50)
	require.NoError(t, err)
	require.Len(t, mine.Items, 1)
	assert.Equal(t, "signature:d1", mine.Items[0].ID)
	assert.False(t, mine.Items[0].IsUnassigned)
}
