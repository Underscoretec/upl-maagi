package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	documentsServices "maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
)

// TestInvoiceHasPDF verifies the idempotency guard used by EnsureInvoicePDF: an
// invoice.created event must not re-render a PDF that already exists (the
// invoice's metadata records pdf_path once generateInvoicePDF has run). This
// keeps the event-driven render safe alongside the async render inside
// CreateInvoice — no duplicate documents.
func TestInvoiceHasPDF(t *testing.T) {
	s := &InvoiceService{}

	cases := []struct {
		name     string
		metadata string
		want     bool
	}{
		{"pdf_path present", `{"pdf_path":"/documents/invoice.pdf"}`, true},
		{"pdf_path empty string", `{"pdf_path":""}`, false},
		{"other metadata only", `{"foo":"bar"}`, false},
		{"empty object", `{}`, false},
		{"nil metadata", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv := &domain.Invoice{}
			if tc.metadata != "" {
				inv.Metadata = sharedDomain.JSONRaw(tc.metadata)
			}
			if got := s.invoiceHasPDF(inv); got != tc.want {
				t.Errorf("invoiceHasPDF(metadata=%q) = %v, want %v", tc.metadata, got, tc.want)
			}
		})
	}
}

type fakeInvoiceRenderQueue struct {
	queued []documentrender.Request
	onJob  func()
}

func (q *fakeInvoiceRenderQueue) EnqueueInteractive(_ context.Context, req documentrender.Request) error {
	q.queued = append(q.queued, req)
	if q.onJob != nil {
		q.onJob()
	}
	return nil
}

func ensureFixture(t *testing.T) (*InvoiceService, *MockInvoiceRepository, *domain.Invoice, *fakeInvoiceRenderQueue) {
	t.Helper()
	service, repo, _, _, _, _ := setupInvoiceService()
	service.documentService = &documentsServices.DocumentGenerationService{}
	queue := &fakeInvoiceRenderQueue{}
	service.SetRenderQueue(queue, 600*time.Millisecond)
	tenantID := sharedDomain.NewID()
	inv := &domain.Invoice{AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.NewID()), InvoiceNumber: "INV-7"}
	require.NoError(t, repo.Create(context.Background(), inv))
	return service, repo, inv, queue
}

func TestEnsureInvoicePDF_FromARequest_QueuesTheInvoiceJobAndWaits(t *testing.T) {
	service, repo, inv, queue := ensureFixture(t)
	queue.onJob = func() {
		// The job records the PDF on the invoice; the request sees it on
		// its next read.
		stored, _ := repo.GetByID(context.Background(), inv.ID)
		stored.Metadata = sharedDomain.JSONRaw(`{"pdf_path":"s3://docs/AV-1.pdf"}`)
	}

	require.NoError(t, service.EnsureInvoicePDF(context.Background(), inv.ID, inv.TenantID))
	require.Len(t, queue.queued, 1)
	assert.Equal(t, documentrender.KindInvoiceNotice, queue.queued[0].Kind)
	assert.Equal(t, inv.ID, queue.queued[0].EntityID)
}

func TestEnsureInvoicePDF_FromARequest_PendingWhenNotReadyInTime(t *testing.T) {
	service, _, inv, queue := ensureFixture(t)

	err := service.EnsureInvoicePDF(context.Background(), inv.ID, inv.TenantID)
	assert.ErrorIs(t, err, documentrender.ErrRenderPending)
	assert.Len(t, queue.queued, 1)
}

func TestEnsureInvoicePDF_InsideARenderJob_RendersThere(t *testing.T) {
	service, _, inv, queue := ensureFixture(t)
	// Inside the job the render runs in the call. This fixture's documents
	// service is an empty shell, so reaching it fails; what matters is that it
	// was reached instead of a job being queued.
	reachedRenderer := false
	func() {
		defer func() { reachedRenderer = recover() != nil || reachedRenderer }()
		err := service.EnsureInvoicePDF(documentrender.WithinRenderJob(context.Background()), inv.ID, inv.TenantID)
		reachedRenderer = err != nil
	}()
	assert.True(t, reachedRenderer)
	assert.Empty(t, queue.queued)
}
