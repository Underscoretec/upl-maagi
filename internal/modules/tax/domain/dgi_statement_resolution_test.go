package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

func recordedStatementWithDifference(t *testing.T) *DgiAccountStatement {
	t.Helper()
	s, err := NewDgiAccountStatement(statementInput(row(2024, "", StatementAmounts{Issued: 100, Remaining: 100}), row(2025, "", StatementAmounts{Issued: 50, Paid: 50})))
	require.NoError(t, err)
	s.Rows[0].AddDifference(DiffRemainingGap, 100, 60)
	s.MarkRecorded(sharedDomain.NewID(), time.Date(2026, 11, 21, 0, 0, 0, 0, time.UTC))
	return s
}

func TestResolveDifference_NeedsTheFileThenResolvesOnce(t *testing.T) {
	s := recordedStatementWithDifference(t)
	by := sharedDomain.NewID()
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	rowID := s.Rows[0].ID

	_, err := s.ResolveDifference(rowID, ResolutionDgiCorrected, "", by, at)
	assert.Equal(t, ErrCodeStatementFileMissing, codeOf(t, err), "a difference closes only against the document")

	require.NoError(t, s.AttachFile(sharedDomain.NewID(), at))
	assert.True(t, s.Rows[0].HasOpenDifference())

	_, err = s.ResolveDifference(rowID, "made_up", "", by, at)
	assert.Equal(t, ErrCodeStatementInvalidOutcome, codeOf(t, err))
	_, err = s.ResolveDifference(s.Rows[1].ID, ResolutionOther, "", by, at)
	assert.Equal(t, ErrCodeStatementNoDifference, codeOf(t, err))
	_, err = s.ResolveDifference(sharedDomain.NewID(), ResolutionOther, "", by, at)
	assert.Equal(t, ErrCodeStatementRowNotFound, codeOf(t, err))

	r, err := s.ResolveDifference(rowID, ResolutionReceiptGiven, "  Receipt left at the counter  ", by, at)
	require.NoError(t, err)
	assert.Equal(t, ResolutionReceiptGiven, r.ResolutionOutcome)
	assert.Equal(t, "Receipt left at the counter", r.ResolutionNote)
	require.NotNil(t, r.ResolvedAt)
	assert.False(t, r.HasOpenDifference())

	_, err = s.ResolveDifference(rowID, ResolutionOther, "", by, at)
	assert.Equal(t, ErrCodeStatementDifferenceResolved, codeOf(t, err))

	e := NewAccountStatementDifferenceResolvedEvent(s, r, by)
	assert.Equal(t, EventTypeAccountStatementDifferenceResolved, e.GetEventType())
	assert.Equal(t, ResolutionReceiptGiven, e.Payload["outcome"])
	assert.Equal(t, []string{DiffRemainingGap}, e.Payload["differences"])
}

func TestResolveDifference_RefusesADraft(t *testing.T) {
	s, err := NewDgiAccountStatement(statementInput(row(2024, "", StatementAmounts{})))
	require.NoError(t, err)
	_, err = s.ResolveDifference(s.Rows[0].ID, ResolutionOther, "", sharedDomain.NewID(), time.Now())
	assert.Equal(t, ErrCodeStatementNotRecorded, codeOf(t, err))
}
