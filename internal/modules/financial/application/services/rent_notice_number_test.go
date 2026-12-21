package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
)

type fakeRentNoticeNumberer struct {
	number string
	err    error
}

func (f fakeRentNoticeNumberer) RentNoticeNumber(context.Context, *domain.Invoice) (string, error) {
	return f.number, f.err
}

func TestRentNoticeNumber(t *testing.T) {
	invoice := &domain.Invoice{InvoiceNumber: "INV-R-XSDW9-2026-0140"}

	s := &InvoiceService{}
	got, err := s.rentNoticeNumber(context.Background(), invoice)
	require.NoError(t, err)
	assert.Equal(t, "INV-R-XSDW9-2026-0140", got, "without statements, the invoice's number")

	s.SetRentNoticeNumberer(fakeRentNoticeNumberer{number: "AV-R-XSDW9-2026-0140"})
	got, err = s.rentNoticeNumber(context.Background(), invoice)
	require.NoError(t, err)
	assert.Equal(t, "AV-R-XSDW9-2026-0140", got, "the renter statement's number")

	s.SetRentNoticeNumberer(fakeRentNoticeNumberer{})
	got, err = s.rentNoticeNumber(context.Background(), invoice)
	require.NoError(t, err)
	assert.Equal(t, "INV-R-XSDW9-2026-0140", got, "an invoice without a statement keeps its own number")

	s.SetRentNoticeNumberer(fakeRentNoticeNumberer{err: errors.New("database down")})
	_, err = s.rentNoticeNumber(context.Background(), invoice)
	assert.Error(t, err, "never a fallback number when the statement can't be issued")
}

// The HTTP handlers use the audited service, which wraps its own base: the
// render queue and the rent notice numbering must reach that base too.
func TestAuditedInvoiceService_ForwardsRenderQueueAndNumbering(t *testing.T) {
	audited := NewAuditedInvoiceService(NewMockInvoiceRepository(), nil, NewMockEventBus(), NewMockLogger(), nil, nil)
	numberer := fakeRentNoticeNumberer{number: "AV-R-XSDW9-2026-0140"}
	queue := &fakeInvoiceRenderQueue{}

	audited.SetRentNoticeNumberer(numberer)
	audited.SetRenderQueue(queue, time.Second)

	assert.Equal(t, numberer, audited.base.rentNoticeNumbers)
	assert.Equal(t, queue, audited.base.renderQueue)
	assert.Equal(t, time.Second, audited.base.renderWait)
}
