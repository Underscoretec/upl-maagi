// Package documentrender is the port modules use to have a document's PDF
// rendered by a background job instead of in their own request or event
// handler. The documents module runs the jobs; each module registers, for its
// document kinds, the task that renders one document.
package documentrender

import (
	"context"
	"errors"

	"maagi/internal/shared/domain"
)

// ErrRenderBusy: a render for a user waiting on screen found no free render
// slot in time. Callers answer "try again in a moment" (503).
var ErrRenderBusy = errors.New("pdf renderer busy")

// ErrRenderPending: the document's PDF is being prepared by its job. Callers
// answer "ready in a moment": 202 where the response can say so, otherwise
// 503 document_preparing with Retry-After.
var ErrRenderPending = errors.New("pdf is being prepared")

// Kind names what is rendered. The entity id it is paired with is the id of
// the record the PDF belongs to.
type Kind string

const (
	// KindInvoiceNotice: the rent notice (or invoice) PDF of an invoice.
	KindInvoiceNotice Kind = "invoice_notice"
	// KindPaymentReceipt: the receipt PDF of a payment.
	KindPaymentReceipt Kind = "payment_receipt"
	// KindOwnerStatement: the PDF of an owner statement.
	KindOwnerStatement Kind = "owner_statement"
	// KindRentalDocument: a lease document (agreement, termination notice,
	// renewal offer) of a lease; the variant travels in Request.Variant.
	KindRentalDocument Kind = "rental_document"
	// KindDocument renders a document again from its last failed revision
	// (EntityID is the document).
	KindDocument Kind = "document"
)

// Request asks for one document's PDF. Label is what an agency admin sees in
// the list of documents that could not be rendered (an invoice number, an
// owner's name); it is never used to find the document.
type Request struct {
	Kind     Kind
	TenantID domain.ID
	EntityID domain.ID
	Variant  string
	Label    string
}

// Queue enqueues render requests. One job per document: a request for a
// document whose job is still waiting or running is dropped. Requests in one
// call are treated as one batch; large batches yield to small ones.
type Queue interface {
	Enqueue(ctx context.Context, reqs ...Request) error
}

// InteractiveQueue queues a render a user waits for, ahead of the bulk
// renders.
type InteractiveQueue interface {
	EnqueueInteractive(ctx context.Context, req Request) error
}

// Task renders the PDF of one document and stores it. It must be idempotent:
// a retried job runs it again.
type Task func(ctx context.Context, req Request) error

// Registrar is where modules register the task for each kind they own.
type Registrar interface {
	Register(kind Kind, task Task)
}

type renderJobKey struct{}

// WithinRenderJob marks ctx as running inside a render job. A render asked for
// there runs in that job instead of queueing another one.
func WithinRenderJob(ctx context.Context) context.Context {
	return context.WithValue(ctx, renderJobKey{}, true)
}

// InRenderJob reports whether ctx runs inside a render job.
func InRenderJob(ctx context.Context) bool {
	v, _ := ctx.Value(renderJobKey{}).(bool)
	return v
}

type bulkRenderKey struct{}

// WithBulkRender marks ctx as a bulk render: renders made with it never take
// the render slot kept for a user waiting on screen. Render jobs set it; so
// does any synchronous caller rendering many documents in one request.
func WithBulkRender(ctx context.Context) context.Context {
	return context.WithValue(ctx, bulkRenderKey{}, true)
}

// IsBulkRender reports whether ctx was marked by WithBulkRender.
func IsBulkRender(ctx context.Context) bool {
	v, _ := ctx.Value(bulkRenderKey{}).(bool)
	return v
}
