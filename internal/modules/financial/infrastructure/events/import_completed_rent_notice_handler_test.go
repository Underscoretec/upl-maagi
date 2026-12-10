package events

import (
	"context"
	"errors"
	"testing"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox/inboxtest"
)

type importCompletedEvent struct {
	id      domain.ID
	payload importDomain.ImportJobCompletedEvent
}

func (e importCompletedEvent) GetEventID() domain.ID     { return e.id }
func (e importCompletedEvent) GetEventType() string      { return "import.job.completed" }
func (e importCompletedEvent) GetAggregateID() domain.ID { return e.payload.JobID }
func (e importCompletedEvent) GetAggregateType() string  { return "import_job" }
func (e importCompletedEvent) GetOccurredAt() time.Time  { return time.Now() }
func (e importCompletedEvent) GetUserID() domain.ID      { return domain.ID{} }
func (e importCompletedEvent) GetTenantID() domain.ID    { return e.payload.TenantID }
func (e importCompletedEvent) GetPayload() interface{}   { return e.payload }

type oneInvoiceReader struct{}

func (oneInvoiceReader) LatestRecurringInvoicesForTenant(context.Context, domain.ID) ([]financialServices.LatestInvoiceRef, error) {
	return []financialServices.LatestInvoiceRef{{LeaseID: domain.NewID(), InvoiceID: domain.NewID(), Number: "AV-1"}}, nil
}

func comboImportCompleted() importCompletedEvent {
	return importCompletedEvent{id: domain.NewID(), payload: importDomain.ImportJobCompletedEvent{
		JobID: domain.NewID(), TenantID: domain.NewID(),
		EntityType: importDomain.EntityTypeLegacyCombo, Status: importDomain.ImportStatusCompleted,
	}}
}

func TestImportCompletedRentNoticeHandler_QueuesTheNotices(t *testing.T) {
	queue := &stubRenderQueue{}
	batch := financialServices.NewRentNoticeBatchService(oneInvoiceReader{}, queue, func() bool { return true }, nil)
	h := NewImportCompletedRentNoticeHandler(batch, nil, inboxtest.NewFake())

	if err := h.Handle(context.Background(), comboImportCompleted()); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if len(queue.reqs) != 1 || queue.reqs[0].Label != "AV-1" {
		t.Fatalf("queued %+v", queue.reqs)
	}
}

func TestImportCompletedRentNoticeHandler_ReturnsAQueueErrorSoTheEventIsRetried(t *testing.T) {
	queue := &stubRenderQueue{err: errors.New("jobs not running")}
	batch := financialServices.NewRentNoticeBatchService(oneInvoiceReader{}, queue, func() bool { return true }, nil)
	h := NewImportCompletedRentNoticeHandler(batch, nil, inboxtest.NewFake())

	if err := h.Handle(context.Background(), comboImportCompleted()); err == nil {
		t.Fatal("want the queue error returned")
	}
}
