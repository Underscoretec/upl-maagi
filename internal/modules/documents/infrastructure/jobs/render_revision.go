package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// InteractiveQueue runs the renders a user waits for, apart from the bulk
// queue, so a user's document never waits behind a month of rent notices.
const InteractiveQueue = "pdf_interactive"

// RenderRevisionArgs identifies a document revision to render. Label names the
// document to the agency if the render fails.
type RenderRevisionArgs struct {
	TenantID   string `json:"tenant_id"`
	DocumentID string `json:"document_id"`
	RevisionID string `json:"revision_id" river:"unique"`
	Label      string `json:"label,omitempty"`
}

// Kind implements river.JobArgs.
func (RenderRevisionArgs) Kind() string { return "render_revision" }

// RevisionRenderer renders a recorded revision and records a failed one.
// Satisfied by the documents generation service.
type RevisionRenderer interface {
	RenderRevision(ctx context.Context, tenantID, documentID, revisionID sharedDomain.ID) error
	FailRevision(ctx context.Context, tenantID, revisionID sharedDomain.ID, code string) error
}

// RenderRevisionWorker renders one revision. On the interactive queue it takes
// any free render slot, including the one kept for users; on the bulk queue
// (nobody waits) it renders as a bulk render.
type RenderRevisionWorker struct {
	river.WorkerDefaults[RenderRevisionArgs]
	renderer RevisionRenderer
	failures domain.RenderFailureRepository
	logger   *slog.Logger
}

// NewRenderRevisionWorker wires the worker.
func NewRenderRevisionWorker(renderer RevisionRenderer, failures domain.RenderFailureRepository, logger *slog.Logger) *RenderRevisionWorker {
	return &RenderRevisionWorker{renderer: renderer, failures: failures, logger: logger}
}

// Timeout implements river.Worker.
func (w *RenderRevisionWorker) Timeout(*river.Job[RenderRevisionArgs]) time.Duration {
	return renderJobTimeout
}

// Work renders the revision. A render that can't succeed as it stands fails at
// once; others are retried, and the last failed attempt marks the revision
// failed and lists the document for the agency's admins.
func (w *RenderRevisionWorker) Work(ctx context.Context, job *river.Job[RenderRevisionArgs]) error {
	tenantID, docID, revID, err := job.Args.ids()
	if err != nil {
		return river.JobCancel(err)
	}
	renderCtx := documentrender.WithinRenderJob(ctx)
	if job.JobRow != nil && job.Queue == RenderQueue {
		renderCtx = rendering.WithBulkRender(renderCtx)
	}
	err = w.renderer.RenderRevision(renderCtx, tenantID, docID, revID)
	switch {
	case err == nil:
		if err := w.failures.Clear(ctx, tenantID, string(documentrender.KindDocument), docID, ""); err != nil && w.logger != nil {
			w.logger.Warn("render job: could not clear an earlier failure", "document_id", docID.String(), "error", err.Error())
		}
		return nil
	case errors.Is(err, domain.ErrRenderPermanent):
		w.fail(ctx, job.Args, tenantID, docID, revID, job.Attempt, domain.RenderErrorTemplate, err)
		return river.JobCancel(err)
	case job.Attempt >= job.MaxAttempts:
		w.fail(ctx, job.Args, tenantID, docID, revID, job.Attempt, renderErrorCode(err), err)
	}
	return err
}

func (w *RenderRevisionWorker) fail(ctx context.Context, args RenderRevisionArgs, tenantID, docID, revID sharedDomain.ID, attempts int, code string, cause error) {
	if w.logger != nil {
		w.logger.Error("render job: document revision could not be rendered", "tenant_id", tenantID.String(),
			"document_id", docID.String(), "revision_id", revID.String(), "attempts", attempts, "error_code", code, "error", cause.Error())
	}
	renderJobFailuresTotal.WithLabelValues(string(documentrender.KindDocument), code).Inc()
	if err := w.renderer.FailRevision(database.ContextWithTenant(ctx, tenantID.String()), tenantID, revID, code); err != nil && w.logger != nil {
		w.logger.Error("render job: could not mark the revision failed", "revision_id", revID.String(), "error", err.Error())
	}
	err := w.failures.Record(ctx, domain.RenderFailure{
		TenantID: tenantID, Kind: string(documentrender.KindDocument), EntityID: docID,
		Label: args.Label, ErrorCode: code, Attempts: attempts,
	})
	if err != nil && w.logger != nil {
		w.logger.Error("render job: could not record the failure", "document_id", docID.String(), "error", err.Error())
	}
}

func (a RenderRevisionArgs) ids() (tenantID, documentID, revisionID sharedDomain.ID, err error) {
	if tenantID, err = sharedDomain.ParseID(a.TenantID); err != nil {
		return tenantID, documentID, revisionID, fmt.Errorf("tenant id: %w", err)
	}
	if documentID, err = sharedDomain.ParseID(a.DocumentID); err != nil {
		return tenantID, documentID, revisionID, fmt.Errorf("document id: %w", err)
	}
	if revisionID, err = sharedDomain.ParseID(a.RevisionID); err != nil {
		return tenantID, documentID, revisionID, fmt.Errorf("revision id: %w", err)
	}
	return tenantID, documentID, revisionID, nil
}

// RenderRevisionJobConfig registers the worker and the interactive queue. The
// queue runs as many jobs as the render gate has slots.
func RenderRevisionJobConfig(workers *river.Workers, worker *RenderRevisionWorker) *river.Config {
	river.AddWorker(workers, worker)
	return &river.Config{
		Queues: map[string]river.QueueConfig{InteractiveQueue: {MaxWorkers: rendering.RenderSlots()}},
	}
}

// revisionInsertOpts: one job per revision while it isn't finished. A render a
// user waits for goes on the interactive queue; one nobody waits for joins the
// bulk renders.
func revisionInsertOpts(background bool) *river.InsertOpts {
	queue, priority := InteractiveQueue, 1
	if background {
		queue, priority = RenderQueue, 2
	}
	return &river.InsertOpts{
		Queue:       queue,
		MaxAttempts: renderMaxAttempts,
		Priority:    priority,
		UniqueOpts: river.UniqueOpts{
			ByArgs: true,
			ByState: []rivertype.JobState{
				rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning,
				rivertype.JobStateRetryable, rivertype.JobStateScheduled,
			},
		},
	}
}

// RevisionJob is one revision to render (mirrors the generation service's
// RevisionJob, which the bootstrap adapts to this).
type RevisionJob struct {
	TenantID   sharedDomain.ID
	DocumentID sharedDomain.ID
	RevisionID sharedDomain.ID
	Label      string
	Background bool
}

// EnqueueRevision records the revision's render job, in the caller's
// transaction when ctx carries one (the job then exists only if the revision
// does).
func (q *RiverRenderQueue) EnqueueRevision(ctx context.Context, job RevisionJob) error {
	client := q.client(ctx)
	if client == nil {
		return ErrJobsNotRunning
	}
	args := RenderRevisionArgs{
		TenantID: job.TenantID.String(), DocumentID: job.DocumentID.String(),
		RevisionID: job.RevisionID.String(), Label: job.Label,
	}
	var err error
	if tx := database.PgxTxFromContext(ctx); tx != nil {
		_, err = client.InsertTx(ctx, tx, args, revisionInsertOpts(job.Background))
	} else {
		_, err = client.Insert(ctx, args, revisionInsertOpts(job.Background))
	}
	if err != nil {
		return fmt.Errorf("queue document render: %w", err)
	}
	renderJobsQueuedTotal.Inc()
	return nil
}
