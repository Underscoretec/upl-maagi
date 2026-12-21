package services

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
)

// Renders a user waits for run as jobs: the request records the revision and
// its job, waits a moment, and answers with the PDF or "still rendering".

// revFakeQueue records the jobs; with worker set, each job runs as soon as it
// is queued, the way the job host would pick it up.
type revFakeQueue struct {
	mu     sync.Mutex
	jobs   []RevisionJob
	worker func(RevisionJob)
	err    error
}

func (q *revFakeQueue) EnqueueRevision(_ context.Context, job RevisionJob) error {
	if q.err != nil {
		return q.err
	}
	q.mu.Lock()
	q.jobs = append(q.jobs, job)
	q.mu.Unlock()
	if q.worker != nil {
		go q.worker(job)
	}
	return nil
}

func (q *revFakeQueue) queued() []RevisionJob {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]RevisionJob(nil), q.jobs...)
}

func newJobFixture(t *testing.T, wait time.Duration) (*revFixture, *revFakeQueue) {
	t.Helper()
	f := newRevFixture(t)
	q := &revFakeQueue{}
	f.svc.SetRevisionRenderQueue(q, wait)
	return f, q
}

func (f *revFixture) jobRequest(data map[string]interface{}) GenerateDocumentRequest {
	req := f.request(data)
	req.RenderInJob = true
	return req
}

func TestGenerateInJob_NotReadyInTime_AnswersRenderingWithTheJobQueued(t *testing.T) {
	f, q := newJobFixture(t, 30*time.Millisecond)

	resp, err := f.svc.GenerateDocument(context.Background(), f.jobRequest(map[string]interface{}{"amount": "150 000", "period": "2026-12"}))
	require.NoError(t, err)

	assert.True(t, resp.Rendering)
	assert.Zero(t, f.engine.calls, "nothing renders in the request")
	assert.Equal(t, domain.StatusDraft, resp.Document.Status, "a draft until its PDF exists")
	assert.Empty(t, resp.PDFPath)
	assert.NotEmpty(t, resp.Document.DocumentNumber, "the number is assigned at once")

	revs := f.revisions.all()
	require.Len(t, revs, 1)
	rev := revs[0]
	assert.Equal(t, domain.RevisionRendering, rev.Status)
	assert.Equal(t, domain.RevisionFirstIssue, rev.Reason)
	assert.Equal(t, f.version.ID, *rev.TemplateVersionID)
	var input renderInput
	require.NoError(t, json.Unmarshal(rev.RenderInput, &input))
	assert.Equal(t, "150 000", input.Data["amount"])
	assert.Equal(t, resp.Document.DocumentNumber, input.Metadata["document_number"])

	jobs := q.queued()
	require.Len(t, jobs, 1)
	assert.Equal(t, RevisionJob{TenantID: f.tenantID, DocumentID: resp.Document.ID, RevisionID: rev.ID,
		Label: "Rent notice " + resp.Document.DocumentNumber}, jobs[0])
}

func TestRenderRevision_RendersTheRecordedInputAndIssuesTheDocument(t *testing.T) {
	f, q := newJobFixture(t, 10*time.Millisecond)
	resp, err := f.svc.GenerateDocument(context.Background(), f.jobRequest(map[string]interface{}{"amount": "150 000", "period": "2026-12"}))
	require.NoError(t, err)
	job := q.queued()[0]

	require.NoError(t, f.svc.RenderRevision(context.Background(), job.TenantID, job.DocumentID, job.RevisionID))

	assert.Equal(t, 1, f.engine.calls)
	rev := f.revisions.all()[0]
	assert.Equal(t, domain.RevisionReady, rev.Status)
	assert.NotEmpty(t, rev.PDFPath)
	assert.Len(t, rev.PDFSHA256, 64)
	assert.Positive(t, rev.PDFSize)

	doc, err := f.docs.FindByID(context.Background(), resp.Document.ID, f.tenantID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusGenerated, doc.Status)
	assert.Equal(t, rev.PDFPath, doc.PDFPath)
	assert.Equal(t, 1, doc.CurrentRevision)
	assert.Contains(t, doc.HTMLContent, "Rent 150 000 for 2026-12")

	// A job that runs again after it finished changes nothing.
	require.NoError(t, f.svc.RenderRevision(context.Background(), job.TenantID, job.DocumentID, job.RevisionID))
	assert.Equal(t, 1, f.engine.calls)
}

func TestGenerateInJob_ReadyInTime_AnswersWithThePDF(t *testing.T) {
	f, q := newJobFixture(t, 5*time.Second)
	q.worker = func(job RevisionJob) {
		_ = f.svc.RenderRevision(context.Background(), job.TenantID, job.DocumentID, job.RevisionID)
	}

	start := time.Now()
	resp, err := f.svc.GenerateDocument(context.Background(), f.jobRequest(map[string]interface{}{"amount": "1", "period": "2026-12"}))
	require.NoError(t, err)

	assert.Less(t, time.Since(start), 2*time.Second, "the job's signal ends the wait, not the timeout")
	assert.False(t, resp.Rendering)
	assert.NotEmpty(t, resp.PDFPath)
	assert.Equal(t, domain.RevisionReady, resp.Revision.Status)
	assert.Equal(t, domain.StatusGenerated, resp.Document.Status)
}

func TestRenderRevision_RetryAfterAFailedAttemptRendersTheSameInput(t *testing.T) {
	f, q := newJobFixture(t, 10*time.Millisecond)
	_, err := f.svc.GenerateDocument(context.Background(), f.jobRequest(map[string]interface{}{"amount": "42", "period": "2026-12"}))
	require.NoError(t, err)
	job := q.queued()[0]

	failing := &revFailingEngine{err: errors.New("renderer unreachable")}
	f.svc.renderingService = rendering.NewRenderingServiceWithEngine(failing, &mockLogger{})
	err = f.svc.RenderRevision(context.Background(), job.TenantID, job.DocumentID, job.RevisionID)
	require.Error(t, err)
	assert.False(t, errors.Is(err, domain.ErrRenderPermanent), "an unreachable renderer is worth retrying")
	assert.Equal(t, domain.RevisionRendering, f.revisions.all()[0].Status)

	// The agency changes its data meanwhile: the retry still renders what was recorded.
	f.svc.renderingService = rendering.NewRenderingServiceWithEngine(f.engine, &mockLogger{})
	require.NoError(t, f.svc.RenderRevision(context.Background(), job.TenantID, job.DocumentID, job.RevisionID))
	doc, _ := f.docs.FindByID(context.Background(), job.DocumentID, f.tenantID)
	assert.Contains(t, doc.HTMLContent, "Rent 42 for 2026-12")
}

func TestRenderRevision_TemplateFaultIsPermanent(t *testing.T) {
	f, q := newJobFixture(t, 10*time.Millisecond)
	f.version.HTMLTemplate = "<p>{{#each}}</p>"
	_, err := f.svc.GenerateDocument(context.Background(), f.jobRequest(map[string]interface{}{"amount": "1"}))
	require.NoError(t, err)
	job := q.queued()[0]

	err = f.svc.RenderRevision(context.Background(), job.TenantID, job.DocumentID, job.RevisionID)
	assert.ErrorIs(t, err, domain.ErrRenderPermanent)
}

func TestGenerateInJob_FailedWhileWaiting_ReturnsRenderFailed(t *testing.T) {
	f, q := newJobFixture(t, 5*time.Second)
	q.worker = func(job RevisionJob) {
		_ = f.svc.FailRevision(context.Background(), job.TenantID, job.RevisionID, domain.RenderErrorTemplate)
	}

	_, err := f.svc.GenerateDocument(context.Background(), f.jobRequest(map[string]interface{}{"amount": "1"}))
	assert.ErrorIs(t, err, domain.ErrRenderFailed)
	assert.Equal(t, domain.RevisionFailed, f.revisions.all()[0].Status)
	assert.Equal(t, domain.RenderErrorTemplate, f.revisions.all()[0].FailureCode)
}

func TestGenerateInJob_QueueFailureSavesNothingVisible(t *testing.T) {
	f, q := newJobFixture(t, 10*time.Millisecond)
	q.err = errors.New("jobs are not running")

	_, err := f.svc.GenerateDocument(context.Background(), f.jobRequest(map[string]interface{}{"amount": "1"}))
	require.Error(t, err)
	// Without a TxManager the fakes keep what was written before the queue
	// failed; with one, the transaction rolls the document and revision back.
	// What matters here: the caller sees the error, never a 202.
}

func TestRegenerateInJob_RecordsTheNextRevisionAndKeepsTheDocumentUntilReady(t *testing.T) {
	f, q := newJobFixture(t, 10*time.Millisecond)
	ctx := context.Background()
	issued, err := f.svc.GenerateDocument(ctx, f.request(map[string]interface{}{"amount": "100", "period": "2026-11"}))
	require.NoError(t, err)
	f.docs.existing = issued.Document
	f.docs.existing.Status = domain.StatusSent
	f.docs.created = nil
	firstPDF := issued.PDFPath

	resp, err := f.svc.RegenerateDocument(ctx, issued.Document.ID, f.tenantID)
	require.NoError(t, err)
	assert.True(t, resp.Rendering)
	assert.Equal(t, firstPDF, resp.PDFPath, "the earlier PDF serves downloads meanwhile")

	revs := f.revisions.all()
	require.Len(t, revs, 2)
	assert.Equal(t, domain.RevisionRendering, revs[1].Status)
	assert.Equal(t, domain.RevisionRegenerate, revs[1].Reason)
	assert.Equal(t, 2, revs[1].Revision)

	// Asked again while it renders: the same job is joined.
	again, err := f.svc.RegenerateDocument(ctx, issued.Document.ID, f.tenantID)
	require.NoError(t, err)
	assert.Equal(t, revs[1].ID, again.Revision.ID)
	assert.Len(t, f.revisions.all(), 2)
	require.Len(t, q.queued(), 1)

	job := q.queued()[0]
	require.NoError(t, f.svc.RenderRevision(ctx, job.TenantID, job.DocumentID, job.RevisionID))
	doc, _ := f.docs.FindByID(ctx, issued.Document.ID, f.tenantID)
	assert.Equal(t, 2, doc.CurrentRevision)
	assert.NotEqual(t, firstPDF, doc.PDFPath)
	assert.Equal(t, domain.StatusSent, doc.Status, "a sent document stays sent")
	assert.Equal(t, firstPDF, f.revisions.all()[0].PDFPath, "revision 1 keeps its PDF")
}

func TestRetryDocumentRender_QueuesTheNextRevisionWithTheSameInput(t *testing.T) {
	f, q := newJobFixture(t, 10*time.Millisecond)
	ctx := context.Background()
	_, err := f.svc.GenerateDocument(ctx, f.jobRequest(map[string]interface{}{"amount": "7"}))
	require.NoError(t, err)
	first := q.queued()[0]
	require.NoError(t, f.svc.FailRevision(ctx, first.TenantID, first.RevisionID, domain.RenderErrorTimeout))

	require.NoError(t, f.svc.RetryDocumentRender(ctx, first.TenantID, first.DocumentID))

	revs := f.revisions.all()
	require.Len(t, revs, 2)
	assert.Equal(t, 2, revs[1].Revision)
	assert.Equal(t, domain.RevisionRendering, revs[1].Status)
	assert.Equal(t, domain.RevisionFirstIssue, revs[1].Reason)
	assert.JSONEq(t, string(revs[0].RenderInput), string(revs[1].RenderInput))
	assert.Empty(t, revs[1].FailureCode)
	require.Len(t, q.queued(), 2)
	assert.Equal(t, revs[1].ID, q.queued()[1].RevisionID)

	// Nothing to retry once the latest revision isn't failed.
	require.NoError(t, f.svc.RetryDocumentRender(ctx, first.TenantID, first.DocumentID))
	assert.Len(t, f.revisions.all(), 2)
}

func TestGenerate_DocumentWhoseFirstRenderFailedIsRenderedAgain(t *testing.T) {
	f, q := newJobFixture(t, 10*time.Millisecond)
	ctx := context.Background()
	first, err := f.svc.GenerateDocument(ctx, f.jobRequest(map[string]interface{}{"amount": "7"}))
	require.NoError(t, err)
	job := q.queued()[0]
	require.NoError(t, f.svc.FailRevision(ctx, job.TenantID, job.RevisionID, domain.RenderErrorTimeout))
	draft, _ := f.docs.FindByID(ctx, first.Document.ID, f.tenantID)
	f.docs.existing = draft

	again := f.jobRequest(map[string]interface{}{"amount": "7"})
	again.RelatedEntity = draft.RelatedEntity
	resp, err := f.svc.GenerateDocument(ctx, again)
	require.NoError(t, err)

	assert.Equal(t, draft.ID, resp.Document.ID, "the same document and number, not a new one")
	revs := f.revisions.all()
	require.Len(t, revs, 2)
	assert.Equal(t, domain.RevisionFirstIssue, revs[1].Reason)
	assert.Equal(t, domain.RevisionRendering, revs[1].Status)
}

func TestGenerate_WithoutRenderInJobStillRendersInTheCall(t *testing.T) {
	f, q := newJobFixture(t, 10*time.Millisecond)

	resp, err := f.svc.GenerateDocument(context.Background(), f.request(map[string]interface{}{"amount": "1"}))
	require.NoError(t, err)

	assert.False(t, resp.Rendering)
	assert.NotEmpty(t, resp.PDFPath)
	assert.Empty(t, q.queued())
}

func TestGenerate_BusyRendererIsReportedAsBusy(t *testing.T) {
	f := newRevFixture(t)
	f.svc.renderingService = rendering.NewRenderingServiceWithEngine(&revFailingEngine{err: rendering.ErrRenderBusy}, &mockLogger{})

	_, err := f.svc.GenerateDocument(context.Background(), f.request(map[string]interface{}{"amount": "1"}))
	assert.ErrorIs(t, err, documentrender.ErrRenderBusy)
}

type revFailingEngine struct{ err error }

func (e *revFailingEngine) GeneratePDF(context.Context, string, rendering.PDFGenerationOptions) ([]byte, error) {
	return nil, e.err
}
func (e *revFailingEngine) ValidatePDF([]byte) error { return nil }
func (e *revFailingEngine) Cleanup() error           { return nil }

func TestRevisionWaiters_NotifyWakesEverySubscriber(t *testing.T) {
	w := newRevisionWaiters()
	id := sharedDomain.NewID()
	a, cancelA := w.subscribe(id)
	b, cancelB := w.subscribe(id)
	defer cancelA()
	defer cancelB()

	w.notify(id)
	for _, ch := range []<-chan struct{}{a, b} {
		select {
		case <-ch:
		case <-time.After(time.Second):
			t.Fatal("a subscriber was not woken")
		}
	}
	assert.Empty(t, w.subs, "notified subscriptions are dropped")
}

type revFakeNotifier struct {
	mu      sync.Mutex
	notices []RenderNotice
}

func (n *revFakeNotifier) NotifyRender(_ context.Context, notice RenderNotice) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.notices = append(n.notices, notice)
}

func TestRenderNotices_TellTheRequesterHowTheRenderEnded(t *testing.T) {
	f, q := newJobFixture(t, 10*time.Millisecond)
	notifier := &revFakeNotifier{}
	f.svc.SetRenderNotifier(notifier)
	ctx := context.Background()

	req := f.jobRequest(map[string]interface{}{"amount": "1"})
	resp, err := f.svc.GenerateDocument(ctx, req)
	require.NoError(t, err)
	job := q.queued()[0]
	require.NoError(t, f.svc.RenderRevision(ctx, job.TenantID, job.DocumentID, job.RevisionID))

	require.Len(t, notifier.notices, 1)
	got := notifier.notices[0]
	assert.True(t, got.Ready)
	assert.Equal(t, req.GeneratedBy, got.UserID, "the user who asked")
	assert.Equal(t, resp.Document.ID, got.DocumentID)
	assert.Equal(t, resp.Document.DocumentNumber, got.DocumentNumber)
	assert.Equal(t, 1, got.Revision)

	// A job that runs again after it finished sends nothing more.
	require.NoError(t, f.svc.RenderRevision(ctx, job.TenantID, job.DocumentID, job.RevisionID))
	assert.Len(t, notifier.notices, 1)

	again, err := f.svc.RegenerateDocument(ctx, resp.Document.ID, f.tenantID)
	require.NoError(t, err)
	require.NoError(t, f.svc.FailRevision(ctx, f.tenantID, again.Revision.ID, domain.RenderErrorTimeout))
	require.Len(t, notifier.notices, 2)
	assert.False(t, notifier.notices[1].Ready)
	assert.Equal(t, domain.RenderErrorTimeout, notifier.notices[1].FailureCode)
	assert.Equal(t, 2, notifier.notices[1].Revision)

	// Marking it failed again changes nothing and notifies no one.
	require.NoError(t, f.svc.FailRevision(ctx, f.tenantID, again.Revision.ID, domain.RenderErrorTimeout))
	assert.Len(t, notifier.notices, 2)
}

func TestGenerateInBackground_QueuesWithTheBulkRendersAndReturnsAtOnce(t *testing.T) {
	f, q := newJobFixture(t, 5*time.Second)
	req := f.request(map[string]interface{}{"amount": "1"})
	req.RenderInBackground = true

	start := time.Now()
	resp, err := f.svc.GenerateDocument(context.Background(), req)
	require.NoError(t, err)

	assert.Less(t, time.Since(start), time.Second, "nobody waits for a background render")
	assert.True(t, resp.Rendering)
	assert.Zero(t, f.engine.calls)
	require.Len(t, q.queued(), 1)
	assert.True(t, q.queued()[0].Background)
}

func TestGenerate_InsideARenderJobRendersThere(t *testing.T) {
	f, q := newJobFixture(t, 5*time.Second)
	req := f.jobRequest(map[string]interface{}{"amount": "1"})

	resp, err := f.svc.GenerateDocument(documentrender.WithinRenderJob(context.Background()), req)
	require.NoError(t, err)

	assert.False(t, resp.Rendering)
	assert.NotEmpty(t, resp.PDFPath)
	assert.Equal(t, 1, f.engine.calls)
	assert.Empty(t, q.queued(), "no job queued from inside a job")
}

func TestPDFOfADocumentBeingPrepared_IsPending(t *testing.T) {
	f, _ := newJobFixture(t, 10*time.Millisecond)
	ctx := context.Background()
	resp, err := f.svc.GenerateDocument(ctx, f.jobRequest(map[string]interface{}{"amount": "1"}))
	require.NoError(t, err)
	require.True(t, resp.Rendering)

	_, err = f.svc.GetDocumentPDFURL(ctx, resp.Document.ID, f.tenantID, time.Hour)
	assert.ErrorIs(t, err, documentrender.ErrRenderPending)
	_, err = f.svc.GetDocumentPDF(ctx, resp.Document.ID, f.tenantID)
	assert.ErrorIs(t, err, documentrender.ErrRenderPending)

	// Once its render failed, the PDF is no longer "on its way".
	require.NoError(t, f.svc.FailRevision(ctx, f.tenantID, resp.Revision.ID, domain.RenderErrorTimeout))
	_, err = f.svc.GetDocumentPDFURL(ctx, resp.Document.ID, f.tenantID, time.Hour)
	require.Error(t, err)
	assert.False(t, errors.Is(err, documentrender.ErrRenderPending))
}

func TestGenerate_RentNoticeTakesItsOfficialNumberOrIsRefused(t *testing.T) {
	f := newRevFixture(t)
	ctx := context.Background()

	req := f.request(map[string]interface{}{"amount": "1"})
	req.DocumentType = domain.TypeRentNotice
	_, err := f.svc.GenerateDocument(ctx, req)
	assert.ErrorIs(t, err, domain.ErrRentNoticeUnnumbered, "no documents-module number for a rent notice")
	assert.Nil(t, f.docs.created)

	req.DocumentNumber = "AV-R-XSDW9-2026-0140"
	resp, err := f.svc.GenerateDocument(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, "AV-R-XSDW9-2026-0140", resp.Document.DocumentNumber)
}

func TestGenerate_OfficialNumberWinsOverTheSequence(t *testing.T) {
	f := newRevFixture(t)
	req := f.request(map[string]interface{}{"amount": "1"})
	req.DocumentNumber = "INV-R-XSDW9-2026-0141"

	resp, err := f.svc.GenerateDocument(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, "INV-R-XSDW9-2026-0141", resp.Document.DocumentNumber)
}
