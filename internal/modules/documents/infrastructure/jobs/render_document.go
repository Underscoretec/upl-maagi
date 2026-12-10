// Package jobs runs document renders as River jobs: one render_document job
// per document, on the pdf_bulk queue, retried with backoff. A document whose
// last attempt fails is recorded in documents.render_failures for the agency's
// admins to retry.
package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
)

const (
	// RenderQueue is the queue of render jobs.
	RenderQueue = "pdf_bulk"
	// renderMaxAttempts: with River's backoff the retries come after about
	// 1 s, 16 s, 1.5 min and 4 min.
	renderMaxAttempts = 5
	// renderJobTimeout bounds one attempt, including the wait for a slot.
	renderJobTimeout = 5 * time.Minute
	// smallBatch: batches below this size go before larger ones, so an agency
	// generating a few documents isn't held behind another's month of notices.
	smallBatch = 50
)

// RenderDocumentArgs identifies one document to render. Label is shown to the
// agency if the render fails, and takes no part in job uniqueness.
type RenderDocumentArgs struct {
	DocKind  string `json:"kind" river:"unique"`
	TenantID string `json:"tenant_id" river:"unique"`
	EntityID string `json:"entity_id" river:"unique"`
	Variant  string `json:"variant,omitempty" river:"unique"`
	Label    string `json:"label,omitempty"`
}

// Kind implements river.JobArgs.
func (RenderDocumentArgs) Kind() string { return "render_document" }

func (a RenderDocumentArgs) request() (documentrender.Request, error) {
	tenantID, err := sharedDomain.ParseID(a.TenantID)
	if err != nil {
		return documentrender.Request{}, fmt.Errorf("tenant id: %w", err)
	}
	entityID, err := sharedDomain.ParseID(a.EntityID)
	if err != nil {
		return documentrender.Request{}, fmt.Errorf("entity id: %w", err)
	}
	return documentrender.Request{
		Kind: documentrender.Kind(a.DocKind), TenantID: tenantID, EntityID: entityID,
		Variant: a.Variant, Label: a.Label,
	}, nil
}

// TaskRegistry maps each document kind to the task that renders it. Modules
// register during startup; the worker looks tasks up when a job runs.
type TaskRegistry struct {
	mu    sync.RWMutex
	tasks map[documentrender.Kind]documentrender.Task
}

// NewTaskRegistry creates an empty registry.
func NewTaskRegistry() *TaskRegistry {
	return &TaskRegistry{tasks: map[documentrender.Kind]documentrender.Task{}}
}

// Register implements documentrender.Registrar.
func (r *TaskRegistry) Register(kind documentrender.Kind, task documentrender.Task) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tasks[kind] = task
}

func (r *TaskRegistry) get(kind documentrender.Kind) documentrender.Task {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.tasks[kind]
}

// RenderDocumentWorker renders one document through its kind's task: as a
// bulk render (never taking the slot kept for on-screen requests), except on
// the interactive queue, where a user waits for it.
type RenderDocumentWorker struct {
	river.WorkerDefaults[RenderDocumentArgs]
	tasks    *TaskRegistry
	failures domain.RenderFailureRepository
	logger   *slog.Logger
}

// NewRenderDocumentWorker wires the worker.
func NewRenderDocumentWorker(tasks *TaskRegistry, failures domain.RenderFailureRepository, logger *slog.Logger) *RenderDocumentWorker {
	return &RenderDocumentWorker{tasks: tasks, failures: failures, logger: logger}
}

// Timeout implements river.Worker.
func (w *RenderDocumentWorker) Timeout(*river.Job[RenderDocumentArgs]) time.Duration {
	return renderJobTimeout
}

// Work renders the document. On success any earlier failure of the same
// document is cleared; on the last failed attempt the failure is recorded.
func (w *RenderDocumentWorker) Work(ctx context.Context, job *river.Job[RenderDocumentArgs]) error {
	req, err := job.Args.request()
	if err != nil {
		return river.JobCancel(err) // malformed args never succeed
	}
	task := w.tasks.get(req.Kind)
	if task == nil {
		w.recordFailure(ctx, req, job.Attempt, domain.RenderErrorUnknownKind)
		return river.JobCancel(fmt.Errorf("no render task for kind %q", req.Kind))
	}

	renderCtx := documentrender.WithinRenderJob(ctx)
	if job.JobRow == nil || job.Queue != InteractiveQueue {
		renderCtx = rendering.WithBulkRender(renderCtx)
	}
	if err := task(renderCtx, req); err != nil {
		if job.Attempt >= job.MaxAttempts {
			w.recordFailure(ctx, req, job.Attempt, renderErrorCode(err))
		}
		return err
	}
	if err := w.failures.Clear(ctx, req.TenantID, string(req.Kind), req.EntityID, req.Variant); err != nil && w.logger != nil {
		w.logger.Warn("render job: could not clear an earlier failure", "kind", req.Kind, "entity_id", req.EntityID.String(), "error", err.Error())
	}
	return nil
}

func (w *RenderDocumentWorker) recordFailure(ctx context.Context, req documentrender.Request, attempts int, code string) {
	if w.logger != nil {
		w.logger.Error("render job: document could not be rendered", "kind", req.Kind,
			"tenant_id", req.TenantID.String(), "entity_id", req.EntityID.String(), "attempts", attempts, "error_code", code)
	}
	renderJobFailuresTotal.WithLabelValues(string(req.Kind), code).Inc()
	err := w.failures.Record(ctx, domain.RenderFailure{
		TenantID: req.TenantID, Kind: string(req.Kind), EntityID: req.EntityID, Variant: req.Variant,
		Label: req.Label, ErrorCode: code, Attempts: attempts,
	})
	if err != nil && w.logger != nil {
		w.logger.Error("render job: could not record the failure", "kind", req.Kind, "entity_id", req.EntityID.String(), "error", err.Error())
	}
}

func renderErrorCode(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return domain.RenderErrorTimeout
	}
	return domain.RenderErrorFailed
}

// RenderDocumentJobConfig registers the worker and the render queue. The queue
// runs as many jobs as the render gate allows bulk renders.
func RenderDocumentJobConfig(workers *river.Workers, worker *RenderDocumentWorker) *river.Config {
	river.AddWorker(workers, worker)
	return &river.Config{
		Queues: map[string]river.QueueConfig{RenderQueue: {MaxWorkers: rendering.BulkRenderSlots()}},
	}
}

// clientSource is the River job host (its client is nil until it started).
type clientSource interface {
	Client() *river.Client[pgx.Tx]
}

// RiverRenderQueue implements documentrender.Queue over the River client.
type RiverRenderQueue struct {
	host        clientSource
	startupWait time.Duration
}

// clientStartupWait: event consumers start while modules initialise, the job
// client a few seconds later. A request made in between waits for it rather
// than failing, since its event is redelivered only a few times.
const clientStartupWait = 30 * time.Second

// NewRiverRenderQueue creates the queue.
func NewRiverRenderQueue(host clientSource) *RiverRenderQueue {
	return &RiverRenderQueue{host: host, startupWait: clientStartupWait}
}

// client returns the running River client, waiting up to startupWait for it.
func (q *RiverRenderQueue) client(ctx context.Context) *river.Client[pgx.Tx] {
	if c := q.host.Client(); c != nil {
		return c
	}
	deadline := time.Now().Add(q.startupWait)
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if c := q.host.Client(); c != nil {
				return c
			}
		}
	}
	return nil
}

// ErrJobsNotRunning is returned when a render is queued before the job client
// started; event handlers return it so the event is delivered again.
var ErrJobsNotRunning = errors.New("background jobs are not running")

// Enqueue implements documentrender.Queue.
func (q *RiverRenderQueue) Enqueue(ctx context.Context, reqs ...documentrender.Request) error {
	if len(reqs) == 0 {
		return nil
	}
	client := q.client(ctx)
	if client == nil {
		return ErrJobsNotRunning
	}
	opts := renderInsertOpts(len(reqs))
	params := make([]river.InsertManyParams, 0, len(reqs))
	for _, r := range reqs {
		params = append(params, river.InsertManyParams{Args: argsFor(r), InsertOpts: opts})
	}
	if _, err := client.InsertMany(ctx, params); err != nil {
		return fmt.Errorf("queue document renders: %w", err)
	}
	renderJobsQueuedTotal.Add(float64(len(reqs)))
	return nil
}

// EnqueueInteractive queues one render a user waits for, on the interactive
// queue. A job for the same document already waiting absorbs it.
func (q *RiverRenderQueue) EnqueueInteractive(ctx context.Context, r documentrender.Request) error {
	client := q.client(ctx)
	if client == nil {
		return ErrJobsNotRunning
	}
	opts := renderInsertOpts(1)
	opts.Queue = InteractiveQueue
	if _, err := client.Insert(ctx, argsFor(r), opts); err != nil {
		return fmt.Errorf("queue document render: %w", err)
	}
	renderJobsQueuedTotal.Inc()
	return nil
}

func argsFor(r documentrender.Request) RenderDocumentArgs {
	return RenderDocumentArgs{
		DocKind: string(r.Kind), TenantID: r.TenantID.String(), EntityID: r.EntityID.String(),
		Variant: r.Variant, Label: r.Label,
	}
}

// renderInsertOpts: one job per document among the jobs not yet finished (a
// document rendered earlier can be rendered again), and a lower priority for
// large batches.
func renderInsertOpts(batchSize int) *river.InsertOpts {
	priority := 1
	if batchSize >= smallBatch {
		priority = 2
	}
	return &river.InsertOpts{
		Queue:       RenderQueue,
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
