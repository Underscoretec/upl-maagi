package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type scriptedStatusReader struct {
	status string
	err    error
	calls  int
}

func (r *scriptedStatusReader) GetStatusByID(context.Context, string) (string, error) {
	r.calls++
	return r.status, r.err
}

func TestTenantStatusCache_FailedReadAnswersWithTheLastStatus(t *testing.T) {
	ctx := context.Background()
	reader := &scriptedStatusReader{status: "suspended"}
	cache := NewTenantStatusCache(reader, nil, time.Nanosecond)

	status, err := cache.GetStatus(ctx, "t1")
	require.NoError(t, err)
	assert.Equal(t, "suspended", status)

	time.Sleep(time.Millisecond) // the entry expires
	reader.err = errors.New("db down")
	status, err = cache.GetStatus(ctx, "t1")
	require.NoError(t, err, "an expired status still answers when the read fails")
	assert.Equal(t, "suspended", status)
	assert.Equal(t, 2, reader.calls, "it tried a fresh read first")
}

func TestTenantStatusCache_FailedReadWithNothingCachedIsAnError(t *testing.T) {
	cache := NewTenantStatusCache(&scriptedStatusReader{err: errors.New("db down")}, nil, time.Minute)
	_, err := cache.GetStatus(context.Background(), "t2")
	assert.Error(t, err)
}
