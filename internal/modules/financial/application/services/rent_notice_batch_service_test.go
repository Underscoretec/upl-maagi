package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
)

// --- fakes -------------------------------------------------------------

type rentNoticeFakeReader struct {
	refs []LatestInvoiceRef
	err  error
}

func (f rentNoticeFakeReader) LatestRecurringInvoicesForTenant(context.Context, sharedDomain.ID) ([]LatestInvoiceRef, error) {
	return f.refs, f.err
}

// rentNoticeFakeQueue records every Enqueue call (one per batch) and optionally fails.
type rentNoticeFakeQueue struct {
	batches [][]documentrender.Request
	err     error
}

func (f *rentNoticeFakeQueue) Enqueue(_ context.Context, reqs ...documentrender.Request) error {
	f.batches = append(f.batches, reqs)
	return f.err
}

// --- tests ---------------------------------------------------------------

func TestRentNoticeBatch_FlagOff_NoOp(t *testing.T) {
	reader := rentNoticeFakeReader{refs: []LatestInvoiceRef{
		{LeaseID: sharedDomain.NewID(), InvoiceID: sharedDomain.NewID()},
	}}
	queue := &rentNoticeFakeQueue{}
	svc := NewRentNoticeBatchService(reader, queue, func() bool { return false }, nil)

	generated, err := svc.QueueLatestRentNotices(context.Background(), sharedDomain.NewID())

	require.NoError(t, err)
	assert.Equal(t, 0, generated)
	assert.Empty(t, queue.batches, "flag off must not read or queue anything")
}

func TestRentNoticeBatch_QueuesOneRenderPerLeaseInOneBatch(t *testing.T) {
	tenantID := sharedDomain.NewID()
	inv1, inv2 := sharedDomain.NewID(), sharedDomain.NewID()
	reader := rentNoticeFakeReader{refs: []LatestInvoiceRef{
		{LeaseID: sharedDomain.NewID(), InvoiceID: inv1, Number: "AV-0001"},
		{LeaseID: sharedDomain.NewID(), InvoiceID: inv2, Number: "AV-0002"},
	}}
	queue := &rentNoticeFakeQueue{}
	svc := NewRentNoticeBatchService(reader, queue, func() bool { return true }, nil)

	queued, err := svc.QueueLatestRentNotices(context.Background(), tenantID)

	require.NoError(t, err)
	assert.Equal(t, 2, queued)
	require.Len(t, queue.batches, 1, "all of an agency's notices go as one batch")
	assert.Equal(t, []documentrender.Request{
		{Kind: documentrender.KindInvoiceNotice, TenantID: tenantID, EntityID: inv1, Label: "AV-0001"},
		{Kind: documentrender.KindInvoiceNotice, TenantID: tenantID, EntityID: inv2, Label: "AV-0002"},
	}, queue.batches[0])
}

func TestRentNoticeBatch_NoLeases_QueuesNothing(t *testing.T) {
	queue := &rentNoticeFakeQueue{}
	svc := NewRentNoticeBatchService(rentNoticeFakeReader{}, queue, func() bool { return true }, nil)

	queued, err := svc.QueueLatestRentNotices(context.Background(), sharedDomain.NewID())

	require.NoError(t, err)
	assert.Equal(t, 0, queued)
}

func TestRentNoticeBatch_QueueError_Propagates(t *testing.T) {
	reader := rentNoticeFakeReader{refs: []LatestInvoiceRef{{LeaseID: sharedDomain.NewID(), InvoiceID: sharedDomain.NewID()}}}
	queue := &rentNoticeFakeQueue{err: errors.New("jobs not running")}
	svc := NewRentNoticeBatchService(reader, queue, func() bool { return true }, nil)

	queued, err := svc.QueueLatestRentNotices(context.Background(), sharedDomain.NewID())

	require.Error(t, err, "a batch that could not be queued must surface so the event is retried")
	assert.Equal(t, 0, queued)
}

func TestRentNoticeBatch_ReadError_Propagates(t *testing.T) {
	queue := &rentNoticeFakeQueue{}
	svc := NewRentNoticeBatchService(rentNoticeFakeReader{err: errors.New("db unavailable")}, queue, func() bool { return true }, nil)

	queued, err := svc.QueueLatestRentNotices(context.Background(), sharedDomain.NewID())

	require.Error(t, err, "a failure to list candidate invoices must surface")
	assert.Equal(t, 0, queued)
	assert.Empty(t, queue.batches)
}

func TestRentNoticeBatch_NilReaderOrQueue_NoOp(t *testing.T) {
	queue := &rentNoticeFakeQueue{}
	svc := NewRentNoticeBatchService(nil, queue, func() bool { return true }, nil)

	queued, err := svc.QueueLatestRentNotices(context.Background(), sharedDomain.NewID())

	require.NoError(t, err)
	assert.Equal(t, 0, queued)
	assert.Empty(t, queue.batches)
}
