package modules

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/nats-io/nats.go"

	"maagi/cmd/api/bootstrap"
	documentsServices "maagi/internal/modules/documents/application/services"
	documentJobs "maagi/internal/modules/documents/infrastructure/jobs"
	"maagi/internal/modules/documents/infrastructure/repositories"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
)

// ServiceRegistry keys of the document render job wiring.
const (
	documentRenderTasksKey = "documents.renderTasks"
	documentRenderQueueKey = "documents.renderQueue"
)

// documentRenderTasks returns the process's render task registry, creating it
// on first use, so a module can register its document kinds whichever module
// starts first.
func documentRenderTasks(app *bootstrap.Application) *documentJobs.TaskRegistry {
	if r, ok := bootstrap.GetTyped[*documentJobs.TaskRegistry](app.ServiceRegistry, documentRenderTasksKey); ok && r != nil {
		return r
	}
	r := documentJobs.NewTaskRegistry()
	app.ServiceRegistry.MustRegister(documentRenderTasksKey, r)
	return r
}

// documentRenderQueue returns the queue modules use to have a PDF rendered by a
// background job, creating it on first use.
func documentRenderQueue(app *bootstrap.Application) documentrender.Queue {
	return documentRenderQueueImpl(app)
}

func documentRenderQueueImpl(app *bootstrap.Application) *documentJobs.RiverRenderQueue {
	if q, ok := bootstrap.GetTyped[*documentJobs.RiverRenderQueue](app.ServiceRegistry, documentRenderQueueKey); ok && q != nil {
		return q
	}
	q := documentJobs.NewRiverRenderQueue(riverJobHost(app))
	app.ServiceRegistry.MustRegister(documentRenderQueueKey, q)
	return q
}

// registerDocumentRenderJobs adds the render_document and render_revision
// workers and their queues to the River job host, wires the revision queue
// into the generation service, and registers the retry of a failed document.
// Called from the documents module's Startup.
func registerDocumentRenderJobs(app *bootstrap.Application, generation *documentsServices.DocumentGenerationService) error {
	if app.PilotPgxPool == nil {
		return fmt.Errorf("document render jobs: no pgx pool")
	}
	host := riverJobHost(app)
	failures := repositories.NewRenderFailureRepository(app.PilotPgxPool)
	worker := documentJobs.NewRenderDocumentWorker(documentRenderTasks(app), failures, riverJobsLogger())
	if err := host.Add("documents", documentJobs.RenderDocumentJobConfig(host.Workers(), worker)); err != nil {
		return fmt.Errorf("document render jobs: %w", err)
	}

	revisionWorker := documentJobs.NewRenderRevisionWorker(generation, failures, riverJobsLogger())
	if err := host.Add("documents", documentJobs.RenderRevisionJobConfig(host.Workers(), revisionWorker)); err != nil {
		return fmt.Errorf("document revision render jobs: %w", err)
	}
	generation.SetRevisionRenderQueue(revisionQueue{documentRenderQueueImpl(app)}, interactiveWait())
	if app.EventSystem != nil {
		if conn, err := app.EventSystem.GetNATSConnection(); err == nil && conn != nil {
			generation.SetRenderNotifier(renderNotifier{conn: conn, logger: app.Logger})
		}
	}
	documentRenderTasks(app).Register(documentrender.KindDocument, func(ctx context.Context, req documentrender.Request) error {
		return generation.RetryDocumentRender(ctx, req.TenantID, req.EntityID)
	})
	return nil
}

// interactiveWait is PDF_INTERACTIVE_WAIT (a Go duration such as "3s"), the
// time a user's request waits for its render job; the default when unset or
// invalid.
func interactiveWait() time.Duration {
	if d, err := time.ParseDuration(os.Getenv("PDF_INTERACTIVE_WAIT")); err == nil && d > 0 {
		return d
	}
	return documentsServices.DefaultInteractiveWait
}

// revisionQueue adapts the River queue to the generation service's port.
type revisionQueue struct {
	q *documentJobs.RiverRenderQueue
}

func (r revisionQueue) EnqueueRevision(ctx context.Context, job documentsServices.RevisionJob) error {
	return r.q.EnqueueRevision(ctx, documentJobs.RevisionJob{
		TenantID: job.TenantID, DocumentID: job.DocumentID, RevisionID: job.RevisionID, Label: job.Label,
		Background: job.Background,
	})
}

// renderNotifier publishes document.rendered and document.render_failed to the
// requester's notifications subject, relayed by the notifications stream.
type renderNotifier struct {
	conn   *nats.Conn
	logger sharedDomain.Logger
}

func (n renderNotifier) NotifyRender(_ context.Context, notice documentsServices.RenderNotice) {
	eventType := "document.rendered"
	if !notice.Ready {
		eventType = "document.render_failed"
	}
	data := map[string]interface{}{
		"document_id":     notice.DocumentID.String(),
		"document_number": notice.DocumentNumber,
		"document_type":   string(notice.DocumentType),
		"revision":        notice.Revision,
	}
	if notice.FailureCode != "" {
		data["failure_code"] = notice.FailureCode
	}
	payload, err := json.Marshal(map[string]interface{}{
		"type": eventType, "data": data, "occurred_at": time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return
	}
	subject := fmt.Sprintf("notification.%s.%s", notice.TenantID, notice.UserID)
	if err := n.conn.Publish(subject, payload); err != nil && n.logger != nil {
		n.logger.Warn("Render notice not delivered",
			sharedDomain.Field{Key: "document_id", Value: notice.DocumentID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}
}
