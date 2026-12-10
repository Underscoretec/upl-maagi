//go:build integration

// render_jobs_integration_test.go — the render_document pipeline against a real
// database: River jobs in the jobs schema, one job per document while it waits,
// a successful render clearing an earlier failure, a failed render recorded in
// documents.render_failures, and a retry from that list queuing the job again.
package repositories_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/stretchr/testify/require"

	appdb "maagi/internal/infrastructure/database"
	documentsServices "maagi/internal/modules/documents/application/services"
	ddomain "maagi/internal/modules/documents/domain"
	documentJobs "maagi/internal/modules/documents/infrastructure/jobs"
	docrepos "maagi/internal/modules/documents/infrastructure/repositories"
	financialJobs "maagi/internal/modules/financial/infrastructure/jobs"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// renderWait bounds each wait for a job to run: generous, since the full
// integration lane runs many containers at once.
const renderWait = 60 * time.Second

type staticClient struct{ c *river.Client[pgx.Tx] }

func (s staticClient) Client() *river.Client[pgx.Tx] { return s.c }

func TestRenderJobsPipelineIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	ctx := context.Background()
	testDB, err := sit.SetupTestDatabase(ctx)
	require.NoError(t, err)
	defer func() { _ = testDB.Container.Terminate(ctx) }()
	require.NoError(t, appdb.NewGooseMigrator(testDB.SQL, nil).Up())

	prevRole := database.GetExecutionRole()
	database.SetExecutionRole("")
	defer database.SetExecutionRole(prevRole)

	pool, err := database.NewPilotPgxPool(ctx, testDB.DSN)
	require.NoError(t, err)
	defer pool.Close()

	failures := docrepos.NewRenderFailureRepository(pool)
	tasks := documentJobs.NewTaskRegistry()
	var rendered atomic.Int32
	tasks.Register(documentrender.KindInvoiceNotice, func(context.Context, documentrender.Request) error {
		rendered.Add(1)
		return nil
	})

	workers := river.NewWorkers()
	cfg := documentJobs.RenderDocumentJobConfig(workers, documentJobs.NewRenderDocumentWorker(tasks, failures, nil))
	cfg.Schema = financialJobs.RiverSchema
	cfg.Workers = workers
	cfg.FetchPollInterval = 100 * time.Millisecond
	client, err := river.NewClient(riverpgxv5.New(pool), cfg)
	require.NoError(t, err)
	queue := documentJobs.NewRiverRenderQueue(staticClient{client})

	tenantID := sharedDomain.NewID()
	invoiceID := sharedDomain.NewID()
	notice := documentrender.Request{Kind: documentrender.KindInvoiceNotice, TenantID: tenantID, EntityID: invoiceID, Label: "AV-0001"}

	t.Run("one job per document while it waits", func(t *testing.T) {
		require.NoError(t, queue.Enqueue(ctx, notice))
		require.NoError(t, queue.Enqueue(ctx, notice))
		var n int
		require.NoError(t, pool.QueryRow(ctx,
			"SELECT count(*) FROM jobs.river_job WHERE kind = 'render_document' AND queue = 'pdf_bulk'").Scan(&n))
		require.Equal(t, 1, n)
	})

	// An earlier failure of the same document, to be cleared by the render.
	require.NoError(t, failures.Record(ctx, ddomain.RenderFailure{
		TenantID: tenantID, Kind: string(documentrender.KindInvoiceNotice), EntityID: invoiceID,
		Label: "AV-0001", ErrorCode: ddomain.RenderErrorFailed, Attempts: 5,
	}))

	require.NoError(t, client.Start(ctx))
	defer func() { _ = client.Stop(context.Background()) }()

	t.Run("a successful render clears the earlier failure", func(t *testing.T) {
		require.Eventually(t, func() bool {
			list, err := failures.List(ctx, tenantID, 10)
			return err == nil && rendered.Load() == 1 && len(list) == 0
		}, renderWait, 100*time.Millisecond)
	})

	// Jobs of a document still waiting or running absorb new requests for it;
	// once they finished, the document can be queued again.
	waitJobsFinished := func(t *testing.T) {
		t.Helper()
		require.Eventually(t, func() bool {
			var n int
			_ = pool.QueryRow(ctx, "SELECT count(*) FROM jobs.river_job WHERE state NOT IN ('completed','cancelled','discarded')").Scan(&n)
			return n == 0
		}, renderWait, 100*time.Millisecond)
	}

	t.Run("a document rendered before can be rendered again", func(t *testing.T) {
		waitJobsFinished(t)
		require.NoError(t, queue.Enqueue(ctx, notice))
		require.Eventually(t, func() bool { return rendered.Load() == 2 }, renderWait, 100*time.Millisecond)
	})

	unknown := documentrender.Request{Kind: "unregistered_kind", TenantID: tenantID, EntityID: sharedDomain.NewID(), Variant: "x", Label: "DOC-9"}

	t.Run("a render that cannot succeed is recorded for the agency", func(t *testing.T) {
		require.NoError(t, queue.Enqueue(ctx, unknown))
		var list []ddomain.RenderFailure
		require.Eventually(t, func() bool {
			list, err = failures.List(ctx, tenantID, 10)
			return err == nil && len(list) == 1
		}, renderWait, 100*time.Millisecond)
		require.Equal(t, "DOC-9", list[0].Label)
		require.Equal(t, "x", list[0].Variant)
		require.Equal(t, ddomain.RenderErrorUnknownKind, list[0].ErrorCode)

		other, err := failures.List(ctx, sharedDomain.NewID(), 10)
		require.NoError(t, err)
		require.Empty(t, other, "another agency sees none of them")
	})

	t.Run("retry from the list queues the render again", func(t *testing.T) {
		waitJobsFinished(t)
		list, err := failures.List(ctx, tenantID, 10)
		require.NoError(t, err)
		svc := documentsServices.NewRenderFailureService(failures, queue)
		got, err := svc.Retry(ctx, tenantID, list[0].ID)
		require.NoError(t, err)
		require.NotNil(t, got.RetriedAt)
		require.Eventually(t, func() bool {
			var n int
			_ = pool.QueryRow(ctx, "SELECT count(*) FROM jobs.river_job WHERE kind = 'render_document' AND args->>'kind' = 'unregistered_kind'").Scan(&n)
			return n == 2
		}, renderWait, 100*time.Millisecond)
	})
}
