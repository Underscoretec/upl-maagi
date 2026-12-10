package jobs

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeFailures struct {
	recorded []domain.RenderFailure
	cleared  int
}

func (f *fakeFailures) Record(_ context.Context, rf domain.RenderFailure) error {
	f.recorded = append(f.recorded, rf)
	return nil
}
func (f *fakeFailures) Clear(context.Context, sharedDomain.ID, string, sharedDomain.ID, string) error {
	f.cleared++
	return nil
}
func (f *fakeFailures) List(context.Context, sharedDomain.ID, int) ([]domain.RenderFailure, error) {
	return nil, nil
}
func (f *fakeFailures) Find(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.RenderFailure, error) {
	return nil, nil
}
func (f *fakeFailures) MarkRetried(context.Context, sharedDomain.ID, sharedDomain.ID) error {
	return nil
}

func renderJob(kind documentrender.Kind, attempt, max int) *river.Job[RenderDocumentArgs] {
	return &river.Job[RenderDocumentArgs]{
		JobRow: &rivertype.JobRow{Attempt: attempt, MaxAttempts: max},
		Args: RenderDocumentArgs{
			DocKind: string(kind), TenantID: sharedDomain.NewID().String(),
			EntityID: sharedDomain.NewID().String(), Label: "AV-0001",
		},
	}
}

func TestRenderDocumentWorker_SuccessRendersAsBulkAndClearsFailure(t *testing.T) {
	tasks := NewTaskRegistry()
	var sawBulk bool
	tasks.Register(documentrender.KindInvoiceNotice, func(ctx context.Context, _ documentrender.Request) error {
		sawBulk = rendering.IsBulkRender(ctx)
		return nil
	})
	failures := &fakeFailures{}
	w := NewRenderDocumentWorker(tasks, failures, nil)

	if err := w.Work(context.Background(), renderJob(documentrender.KindInvoiceNotice, 1, 5)); err != nil {
		t.Fatalf("work: %v", err)
	}
	if !sawBulk {
		t.Error("the task did not run as a bulk render")
	}
	if failures.cleared != 1 || len(failures.recorded) != 0 {
		t.Errorf("cleared %d, recorded %d; want 1 and 0", failures.cleared, len(failures.recorded))
	}
}

func TestRenderDocumentWorker_RecordsOnlyTheLastFailedAttempt(t *testing.T) {
	tasks := NewTaskRegistry()
	tasks.Register(documentrender.KindOwnerStatement, func(context.Context, documentrender.Request) error {
		return errors.New("chromium crashed")
	})
	failures := &fakeFailures{}
	w := NewRenderDocumentWorker(tasks, failures, nil)

	if err := w.Work(context.Background(), renderJob(documentrender.KindOwnerStatement, 2, 5)); err == nil {
		t.Fatal("want the error returned so River retries")
	}
	if len(failures.recorded) != 0 {
		t.Fatalf("recorded a failure before the last attempt")
	}

	job := renderJob(documentrender.KindOwnerStatement, 5, 5)
	if err := w.Work(context.Background(), job); err == nil {
		t.Fatal("want the error returned on the last attempt")
	}
	if len(failures.recorded) != 1 {
		t.Fatalf("recorded %d failures, want 1", len(failures.recorded))
	}
	got := failures.recorded[0]
	if got.ErrorCode != domain.RenderErrorFailed || got.Label != "AV-0001" || got.Attempts != 5 {
		t.Errorf("recorded %+v", got)
	}
}

func TestRenderDocumentWorker_TimeoutHasItsOwnCode(t *testing.T) {
	tasks := NewTaskRegistry()
	tasks.Register(documentrender.KindPaymentReceipt, func(context.Context, documentrender.Request) error {
		return context.DeadlineExceeded
	})
	failures := &fakeFailures{}
	_ = NewRenderDocumentWorker(tasks, failures, nil).Work(context.Background(), renderJob(documentrender.KindPaymentReceipt, 5, 5))
	if len(failures.recorded) != 1 || failures.recorded[0].ErrorCode != domain.RenderErrorTimeout {
		t.Fatalf("recorded %+v", failures.recorded)
	}
}

func TestRenderDocumentWorker_UnknownKindIsCancelledAndRecorded(t *testing.T) {
	failures := &fakeFailures{}
	err := NewRenderDocumentWorker(NewTaskRegistry(), failures, nil).Work(context.Background(), renderJob("nope", 1, 5))
	var cancel *river.JobCancelError
	if !errors.As(err, &cancel) {
		t.Fatalf("got %v, want a JobCancel", err)
	}
	if len(failures.recorded) != 1 || failures.recorded[0].ErrorCode != domain.RenderErrorUnknownKind {
		t.Fatalf("recorded %+v", failures.recorded)
	}
}

func TestRenderInsertOpts_LargeBatchesYieldToSmallOnes(t *testing.T) {
	if p := renderInsertOpts(3).Priority; p != 1 {
		t.Errorf("small batch priority %d, want 1", p)
	}
	if p := renderInsertOpts(500).Priority; p != 2 {
		t.Errorf("large batch priority %d, want 2", p)
	}
	opts := renderInsertOpts(1)
	for _, s := range opts.UniqueOpts.ByState {
		if s == rivertype.JobStateCompleted {
			t.Error("a completed job must not block rendering the document again")
		}
	}
}

func TestRiverRenderQueue_FailsWhenTheJobClientNeverStarts(t *testing.T) {
	q := NewRiverRenderQueue(nilClientHost{})
	q.startupWait = 300 * time.Millisecond
	err := q.Enqueue(context.Background(), documentrender.Request{Kind: documentrender.KindInvoiceNotice})
	if !errors.Is(err, ErrJobsNotRunning) {
		t.Fatalf("got %v, want ErrJobsNotRunning", err)
	}
}

type nilClientHost struct{}

func (nilClientHost) Client() *river.Client[pgx.Tx] { return nil }
