//go:build integration

// render_revisions_integration_test.go — renders a user waits for, run as
// render_revision jobs against a real database as app_user (FORCE row-level
// security applies): the document, its revision and the River job written in
// one tenant transaction and rolled back together, the job rendering the
// revision while the request waits (201), a request that stops waiting first
// (202) and the job finishing after it, and a regenerate adding a revision.
package repositories_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/stretchr/testify/require"

	appdb "maagi/internal/infrastructure/database"
	documentsServices "maagi/internal/modules/documents/application/services"
	ddomain "maagi/internal/modules/documents/domain"
	documentJobs "maagi/internal/modules/documents/infrastructure/jobs"
	"maagi/internal/modules/documents/infrastructure/rendering"
	docrepos "maagi/internal/modules/documents/infrastructure/repositories"
	fileInterfaces "maagi/internal/modules/files/application/interfaces"
	financialJobs "maagi/internal/modules/financial/infrastructure/jobs"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/logger"
	sit "maagi/internal/shared/integration_tests"
)

type itPDFEngine struct{ calls atomic.Int32 }

func (e *itPDFEngine) GeneratePDF(_ context.Context, html string, _ rendering.PDFGenerationOptions) ([]byte, error) {
	e.calls.Add(1)
	return append([]byte("%PDF-1.7 "+html), bytes.Repeat([]byte(" "), 2048)...), nil
}
func (e *itPDFEngine) ValidatePDF([]byte) error { return nil }
func (e *itPDFEngine) Cleanup() error           { return nil }

type itStorage struct{ n atomic.Int32 }

func (s *itStorage) UploadFile(_ context.Context, req fileInterfaces.UploadRequest) (*fileInterfaces.UploadResult, error) {
	return &fileInterfaces.UploadResult{StoragePath: fmt.Sprintf("s3://docs/%d_%s", s.n.Add(1), req.FileName)}, nil
}
func (s *itStorage) DownloadFile(context.Context, string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(nil)), nil
}
func (s *itStorage) DeleteFile(context.Context, string) error { return nil }
func (s *itStorage) GetFileURL(context.Context, string, time.Duration) (string, error) {
	return "", nil
}
func (s *itStorage) CopyFile(context.Context, string, string) error   { return nil }
func (s *itStorage) FileExists(context.Context, string) (bool, error) { return true, nil }
func (s *itStorage) GetFileInfo(context.Context, string) (*fileInterfaces.FileInfo, error) {
	return &fileInterfaces.FileInfo{}, nil
}
func (s *itStorage) ValidateTenantAccess(context.Context, string, string) error { return nil }

// failingAfterInsert queues the job, then fails: the transaction must take
// the document, its revision and the job back.
type failingAfterInsert struct {
	q documentsServices.RevisionRenderQueue
}

func (f failingAfterInsert) EnqueueRevision(ctx context.Context, job documentsServices.RevisionJob) error {
	if err := f.q.EnqueueRevision(ctx, job); err != nil {
		return err
	}
	return errors.New("fails after the job insert")
}

type itRevisionQueue struct {
	q *documentJobs.RiverRenderQueue
}

func (r itRevisionQueue) EnqueueRevision(ctx context.Context, job documentsServices.RevisionJob) error {
	return r.q.EnqueueRevision(ctx, documentJobs.RevisionJob{
		TenantID: job.TenantID, DocumentID: job.DocumentID, RevisionID: job.RevisionID, Label: job.Label,
		Background: job.Background,
	})
}

func TestRenderRevisionJobsIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	ctx := context.Background()
	testDB, err := sit.SetupTestDatabase(ctx)
	require.NoError(t, err)
	defer func() { _ = testDB.Container.Terminate(ctx) }()
	require.NoError(t, appdb.NewGooseMigrator(testDB.SQL, nil).Up())

	prevRole := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	defer database.SetExecutionRole(prevRole)

	pool, err := database.NewPilotPgxPool(ctx, testDB.DSN)
	require.NoError(t, err)
	defer pool.Close()

	log := logger.NewTestDomainLogger()
	templates := docrepos.NewTemplateRepository(pool, log)
	versions := docrepos.NewTemplateVersionRepository(pool, log)
	documents := docrepos.NewDocumentRepository(pool, log)
	revisions := docrepos.NewDocumentRevisionRepository(pool)
	failures := docrepos.NewRenderFailureRepository(pool)

	engine := &itPDFEngine{}
	newService := func(wait time.Duration, queue documentsServices.RevisionRenderQueue) *documentsServices.DocumentGenerationService {
		svc := documentsServices.NewDocumentGenerationService(documents, templates, versions,
			docrepos.NewBrandSettingsRepository(pool, log), rendering.NewRenderingServiceWithEngine(engine, log),
			&itStorage{}, "docs", log)
		svc.SetRevisionRepository(revisions)
		svc.SetOutboxStore(nil, database.NewPgxTxManager(pool))
		svc.SetRevisionRenderQueue(queue, wait)
		return svc
	}

	// The worker's service; requests use their own, as another API instance
	// would, so a request learns of the result by reading its revision.
	var workerSvc *documentsServices.DocumentGenerationService
	workers := river.NewWorkers()
	cfg := documentJobs.RenderRevisionJobConfig(workers, documentJobs.NewRenderRevisionWorker(
		revisionRendererFunc(func() documentJobs.RevisionRenderer { return workerSvc }), failures, nil))
	cfg.Schema = financialJobs.RiverSchema
	cfg.Workers = workers
	cfg.FetchPollInterval = 100 * time.Millisecond
	client, err := river.NewClient(riverpgxv5.New(pool), cfg)
	require.NoError(t, err)
	queue := itRevisionQueue{documentJobs.NewRiverRenderQueue(staticClient{client})}
	workerSvc = newService(time.Second, queue)

	tenantID, userID := sharedDomain.NewID(), sharedDomain.NewID()
	now := time.Now().UTC().Truncate(time.Microsecond)
	tmpl := &ddomain.Template{
		ID: sharedDomain.NewID(), TenantID: tenantID, DocumentType: ddomain.TypeInvoice,
		Name: "Rent notice", Category: "default", Variant: "default", IsActive: true,
		HTMLTemplate: "<p>Rent {{data.amount}}</p>", VersionNumber: 1, SupportedLanguages: []string{"fr"},
		CreatedAt: now, UpdatedAt: now, CreatedBy: userID,
	}
	require.NoError(t, templates.Create(ctx, tmpl))
	require.NoError(t, versions.Create(database.ContextWithTenant(ctx, tenantID.String()), &ddomain.TemplateVersion{
		ID: sharedDomain.NewID(), TemplateID: tmpl.ID, VersionNumber: 1, HTMLTemplate: "<p>Rent {{data.amount}}</p>",
		Status: ddomain.VersionPublished, PublishedAt: &now, PublishedBy: userID, CreatedAt: now, CreatedBy: userID,
	}))

	request := func(amount string) documentsServices.GenerateDocumentRequest {
		return documentsServices.GenerateDocumentRequest{
			TenantID: tenantID, DocumentType: ddomain.TypeInvoice, TemplateID: &tmpl.ID,
			Title: "Rent notice", Language: "fr", Data: map[string]interface{}{"amount": amount},
			RelatedEntity: "lease:" + sharedDomain.NewID().String(), GeneratedBy: userID, RenderInJob: true,
		}
	}
	jobsFor := func(revisionID sharedDomain.ID) int {
		var n int
		require.NoError(t, pool.QueryRow(ctx,
			"SELECT count(*) FROM jobs.river_job WHERE kind = 'render_revision' AND args->>'revision_id' = $1",
			revisionID.String()).Scan(&n))
		return n
	}

	t.Run("a failure after the job insert takes everything back", func(t *testing.T) {
		svc := newService(time.Second, failingAfterInsert{queue})
		req := request("1")
		_, err := svc.GenerateDocument(ctx, req)
		require.Error(t, err)

		list, _, err := documents.List(ctx, ddomain.DocumentFilter{TenantID: tenantID, Limit: 50})
		require.NoError(t, err)
		for _, d := range list {
			require.NotEqual(t, req.RelatedEntity, d.RelatedEntity, "the document was rolled back")
		}
		var n int
		require.NoError(t, pool.QueryRow(ctx, "SELECT count(*) FROM jobs.river_job WHERE kind = 'render_revision'").Scan(&n))
		require.Zero(t, n, "the job was rolled back")
	})

	// A request that stops waiting before any worker runs: 202.
	pending, err := newService(50*time.Millisecond, queue).GenerateDocument(ctx, request("200 000"))
	require.NoError(t, err)

	t.Run("not ready in time: the document is a draft with its revision and job", func(t *testing.T) {
		require.True(t, pending.Rendering)
		require.Equal(t, ddomain.StatusDraft, pending.Document.Status)
		require.Empty(t, pending.Document.PDFPath)
		require.Equal(t, ddomain.RevisionRendering, pending.Revision.Status)
		require.Equal(t, 1, jobsFor(pending.Revision.ID))
	})

	require.NoError(t, client.Start(ctx))
	defer func() { _ = client.Stop(context.Background()) }()

	t.Run("the job finishes after the request stopped waiting", func(t *testing.T) {
		require.Eventually(t, func() bool {
			rev, err := revisions.Get(ctx, tenantID, pending.Revision.ID)
			return err == nil && rev != nil && rev.Status == ddomain.RevisionReady
		}, renderWait, 100*time.Millisecond)
		doc, err := documents.FindByID(ctx, pending.Document.ID, tenantID)
		require.NoError(t, err)
		require.Equal(t, ddomain.StatusGenerated, doc.Status)
		require.Equal(t, 1, doc.CurrentRevision)
		require.NotEmpty(t, doc.PDFPath)
		require.Contains(t, doc.HTMLContent, "Rent 200 000")
	})

	var issued *documentsServices.GenerateDocumentResponse
	t.Run("ready in time: the request answers with the PDF", func(t *testing.T) {
		issued, err = newService(renderWait, queue).GenerateDocument(ctx, request("300 000"))
		require.NoError(t, err)
		require.False(t, issued.Rendering)
		require.NotEmpty(t, issued.PDFPath)
		require.Equal(t, ddomain.RevisionReady, issued.Revision.Status)
		require.Len(t, issued.Revision.PDFSHA256, 64)
	})

	t.Run("regenerate adds a revision and keeps the first", func(t *testing.T) {
		again, err := newService(renderWait, queue).RegenerateDocument(ctx, issued.Document.ID, tenantID)
		require.NoError(t, err)
		require.False(t, again.Rendering)
		require.Equal(t, 2, again.Document.CurrentRevision)
		list, err := revisions.ListByDocument(ctx, tenantID, issued.Document.ID)
		require.NoError(t, err)
		require.Len(t, list, 2)
		require.Equal(t, ddomain.RevisionRegenerate, list[0].Reason)
		require.Equal(t, issued.PDFPath, list[1].PDFPath)
		require.NotEqual(t, list[0].PDFPath, list[1].PDFPath)
	})

	t.Run("a background render joins the bulk queue and returns at once", func(t *testing.T) {
		req := request("400 000")
		req.RenderInJob, req.RenderInBackground = false, true
		resp, err := newService(renderWait, queue).GenerateDocument(ctx, req)
		require.NoError(t, err)
		require.True(t, resp.Rendering)
		var q string
		var priority int
		require.NoError(t, pool.QueryRow(ctx,
			"SELECT queue, priority FROM jobs.river_job WHERE kind = 'render_revision' AND args->>'revision_id' = $1",
			resp.Revision.ID.String()).Scan(&q, &priority))
		require.Equal(t, documentJobs.RenderQueue, q)
		require.Equal(t, 2, priority)
	})

	t.Run("another agency sees none of the revisions", func(t *testing.T) {
		rev, err := revisions.Get(ctx, sharedDomain.NewID(), issued.Revision.ID)
		require.NoError(t, err)
		require.Nil(t, rev)
	})
}

// revisionRendererFunc resolves the worker's service when a job runs, so the
// worker can be registered before the service that needs its queue exists.
type revisionRendererFunc func() documentJobs.RevisionRenderer

func (f revisionRendererFunc) RenderRevision(ctx context.Context, tenantID, documentID, revisionID sharedDomain.ID) error {
	return f().RenderRevision(ctx, tenantID, documentID, revisionID)
}
func (f revisionRendererFunc) FailRevision(ctx context.Context, tenantID, revisionID sharedDomain.ID, code string) error {
	return f().FailRevision(ctx, tenantID, revisionID, code)
}
