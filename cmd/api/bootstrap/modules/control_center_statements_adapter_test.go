package modules

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func TestClassifyOwnerStatementStatus(t *testing.T) {
	cases := map[string]ownerStatementBucket{
		"finalized":      ownerStatementBucketVerified,
		"sent":           ownerStatementBucketVerified,
		"viewed":         ownerStatementBucketVerified,
		"paid":           ownerStatementBucketVerified,
		"draft":          ownerStatementBucketToCorrect,
		"pending_review": ownerStatementBucketToCorrect,
		"reopened":       ownerStatementBucketToCorrect,
		"issued":         ownerStatementBucketToCorrect,
		"disputed":       ownerStatementBucketError,
		"discarded":      ownerStatementBucketExcluded,
		"cancelled":      ownerStatementBucketExcluded,
		"superseded":     ownerStatementBucketExcluded,
		"unknown_status": ownerStatementBucketExcluded,
	}
	for status, want := range cases {
		assert.Equal(t, want, classifyOwnerStatementStatus(status), "status=%s", status)
	}
}

func TestStatementsStatusAdapter_NilOwnerAndRenter_ZeroValue(t *testing.T) {
	adapter := newStatementsStatusAdapter(nil, nil)
	status, err := adapter.GetStatementsStatus(context.Background(), domain.NewID(), time.Now(), time.Now())
	require.NoError(t, err)
	assert.Zero(t, status.OwnerVerified)
	assert.Zero(t, status.OwnerToCorrect)
	assert.Zero(t, status.OwnerErrors)
	assert.Zero(t, status.RenterTotal)
}
