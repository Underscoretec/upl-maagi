package services

import (
	"context"
	"fmt"

	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
)

// LatestInvoiceRef pairs a lease with the id of its single most recent
// billing_role=recurring invoice — the "current period" rent notice candidate the
// rent notice batch renders a PDF for. One row per lease.
type LatestInvoiceRef struct {
	LeaseID   sharedDomain.ID
	InvoiceID sharedDomain.ID
	Number    string
}

// LatestRentNoticeInvoicesReader is the narrow read port the rent notice batch
// batch needs: one (lease, latest recurring invoice) pair per invoice-mode
// lease in the tenant. Implemented by an adapter over
// InvoiceRepository.LatestRecurringInvoicesForTenant so this service depends
// on the application-layer port, not the infrastructure package.
type LatestRentNoticeInvoicesReader interface {
	LatestRecurringInvoicesForTenant(ctx context.Context, tenantID sharedDomain.ID) ([]LatestInvoiceRef, error)
}

// RentNoticeBatchService renders the persisted rent notice PDF for the
// LATEST period invoice of every invoice-mode lease in a tenant. It closes the
// Documents Hub gap left by a legacy import: statements/invoices are created
// for every invoice-mode lease, but their PDFs are otherwise only rendered
// lazily (via PATCH /invoices/:id action=generate) or eagerly for go-forward
// (sweeper) invoices. Because each rent notice is cumulative — it carries prior
// arrears — only the current/latest period per lease needs a persisted PDF;
// earlier periods stay lazily rendered on demand.
//
// Flag-gated: QueueLatestRentNotices is a no-op when `enabled()` returns
// false (wired to IsInvoiceGenerationEnabled, default OFF everywhere today).
// The PDFs are rendered by background render jobs (one per invoice, queued as
// one batch), so the caller returns at once; a document whose render keeps
// failing appears in the agency's list of documents that could not be rendered.
type RentNoticeBatchService struct {
	reader  LatestRentNoticeInvoicesReader
	queue   documentrender.Queue
	enabled func() bool
	logger  sharedDomain.Logger
}

// NewRentNoticeBatchService constructs the batch service. reader/queue/
// logger may be nil, in which case QueueLatestRentNotices is a no-op.
//
// Phase B, Bundle 4 cleanup: this used to also take a *gorm.DB to open a
// tenant-scoped GORM RLS context before calling reader.LatestRecurringInvoicesForTenant
// (the batch runs from a background event handler outside HTTP middleware,
// where app.current_tenant() would otherwise be unset for a GORM connection).
// Now that InvoiceRepository.LatestRecurringInvoicesForTenant is fully pgx —
// it opens its own database.RunInTenantTx with the tenantID passed as an
// explicit parameter (Phase B, Bundle 4) — that GORM wrapper had become a
// pointless straddle: it set RLS on a GORM connection the pgx read never
// touches. Removed; the reader is called directly against the caller's ctx.
func NewRentNoticeBatchService(
	reader LatestRentNoticeInvoicesReader,
	queue documentrender.Queue,
	enabled func() bool,
	logger sharedDomain.Logger,
) *RentNoticeBatchService {
	return &RentNoticeBatchService{
		reader:  reader,
		queue:   queue,
		enabled: enabled,
		logger:  logger,
	}
}

// QueueLatestRentNotices queues the rent notice PDF render for the latest recurring
// invoice of every invoice-mode lease in tenantID, as one batch, and returns how
// many were queued. A render job skips an invoice that already has its PDF
// (EnsureInvoicePDF is idempotent). Fails only when the candidates cannot be
// listed or the batch cannot be queued, so the caller's event is retried.
func (s *RentNoticeBatchService) QueueLatestRentNotices(ctx context.Context, tenantID sharedDomain.ID) (int, error) {
	if s.enabled == nil || !s.enabled() {
		return 0, nil
	}
	if s.reader == nil || s.queue == nil {
		return 0, nil
	}

	refs, err := s.listLatestInvoices(ctx, tenantID)
	if err != nil {
		return 0, fmt.Errorf("queue latest rent notices for tenant %s: list latest recurring invoices: %w", tenantID, err)
	}

	reqs := make([]documentrender.Request, 0, len(refs))
	for _, ref := range refs {
		reqs = append(reqs, documentrender.Request{
			Kind: documentrender.KindInvoiceNotice, TenantID: tenantID, EntityID: ref.InvoiceID, Label: ref.Number,
		})
	}
	if err := s.queue.Enqueue(ctx, reqs...); err != nil {
		return 0, fmt.Errorf("queue latest rent notices for tenant %s: %w", tenantID, err)
	}
	return len(reqs), nil
}

// listLatestInvoices reads the (lease, latest invoice) pairs. See the
// constructor's doc comment for why this no longer needs a GORM RLS wrapper.
func (s *RentNoticeBatchService) listLatestInvoices(ctx context.Context, tenantID sharedDomain.ID) ([]LatestInvoiceRef, error) {
	return s.reader.LatestRecurringInvoicesForTenant(ctx, tenantID)
}
