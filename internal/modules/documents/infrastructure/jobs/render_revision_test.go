package jobs

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeRevisionRenderer struct {
	err        error
	sawBulk    bool
	failedWith string
	failedRev  sharedDomain.ID
}

func (r *fakeRevisionRenderer) RenderRevision(ctx context.Context, _, _, _ sharedDomain.ID) error {
	r.sawBulk = rendering.IsBulkRender(ctx)
	return r.err
}
func (r *fakeRevisionRenderer) FailRevision(_ context.Context, _, revisionID sharedDomain.ID, code string) error {
	r.failedWith, r.failedRev = code, revisionID
	return nil
}

func revisionJob(attempt, max int) *river.Job[RenderRevisionArgs] {
	return &river.Job[RenderRevisionArgs]{
		JobRow: &rivertype.JobRow{Attempt: attempt, MaxAttempts: max},
		Args: RenderRevisionArgs{
			TenantID: sharedDomain.NewID().String(), DocumentID: sharedDomain.NewID().String(),
			RevisionID: sharedDomain.NewID().String(), Label: "Rent notice AV-0001",
		},
	}
}

func TestRenderRevisionWorker_SuccessUsesTheUserSlotAndClearsFailure(t *testing.T) {
	renderer, failures := &fakeRevisionRenderer{}, &fakeFailures{}
	w := NewRenderRevisionWorker(renderer, failures, nil)

	if err := w.Work(context.Background(), revisionJob(1, 5)); err != nil {
		t.Fatalf("work: %v", err)
	}
	if renderer.sawBulk {
		t.Error("a render a user waits for must not run as a bulk render")
	}
	if failures.cleared != 1 || len(failures.recorded) != 0 {
		t.Errorf("cleared %d, recorded %d; want 1 and 0", failures.cleared, len(failures.recorded))
	}
}

func TestRenderRevisionWorker_RetriesUntilTheLastAttempt(t *testing.T) {
	renderer := &fakeRevisionRenderer{err: errors.New("renderer unreachable")}
	failures := &fakeFailures{}
	w := NewRenderRevisionWorker(renderer, failures, nil)

	if err := w.Work(context.Background(), revisionJob(2, 5)); err == nil {
		t.Fatal("an earlier attempt must return its error so River retries")
	}
	if renderer.failedWith != "" || len(failures.recorded) != 0 {
		t.Fatal("an earlier attempt must not mark the revision failed")
	}

	job := revisionJob(5, 5)
	if err := w.Work(context.Background(), job); err == nil {
		t.Fatal("the last attempt still returns its error")
	}
	if renderer.failedWith != domain.RenderErrorFailed || renderer.failedRev.String() != job.Args.RevisionID {
		t.Errorf("revision failed with %q (%s); want %q (%s)", renderer.failedWith, renderer.failedRev, domain.RenderErrorFailed, job.Args.RevisionID)
	}
	if len(failures.recorded) != 1 {
		t.Fatalf("recorded %d failures; want 1", len(failures.recorded))
	}
	got := failures.recorded[0]
	if got.Kind != string(documentrender.KindDocument) || got.EntityID.String() != job.Args.DocumentID || got.Label != job.Args.Label || got.Attempts != 5 {
		t.Errorf("recorded %+v; want the document, its label and 5 attempts", got)
	}
}

func TestRenderRevisionWorker_PermanentErrorFailsAtOnce(t *testing.T) {
	renderer := &fakeRevisionRenderer{err: fmt.Errorf("%w: template fault", domain.ErrRenderPermanent)}
	failures := &fakeFailures{}
	w := NewRenderRevisionWorker(renderer, failures, nil)

	err := w.Work(context.Background(), revisionJob(1, 5))
	var cancel *rivertype.JobCancelError
	if !errors.As(err, &cancel) {
		t.Fatalf("got %v; want the job cancelled", err)
	}
	if renderer.failedWith != domain.RenderErrorTemplate || len(failures.recorded) != 1 {
		t.Errorf("failed with %q, recorded %d; want %q and 1", renderer.failedWith, len(failures.recorded), domain.RenderErrorTemplate)
	}
}

func TestRenderRevisionWorker_MalformedArgsAreCancelled(t *testing.T) {
	w := NewRenderRevisionWorker(&fakeRevisionRenderer{}, &fakeFailures{}, nil)
	job := revisionJob(1, 5)
	job.Args.RevisionID = "not-a-uuid"

	var cancel *rivertype.JobCancelError
	if err := w.Work(context.Background(), job); !errors.As(err, &cancel) {
		t.Fatalf("got %v; want the job cancelled", err)
	}
}

func TestRevisionInsertOpts_BackgroundJoinsTheBulkQueue(t *testing.T) {
	opts := revisionInsertOpts(true)
	if opts.Queue != RenderQueue || opts.Priority != 2 {
		t.Errorf("got queue %q priority %d; want the bulk queue at priority 2", opts.Queue, opts.Priority)
	}
}

func TestRenderRevisionWorker_BulkQueueRendersAsBulk(t *testing.T) {
	renderer := &fakeRevisionRenderer{}
	w := NewRenderRevisionWorker(renderer, &fakeFailures{}, nil)
	job := revisionJob(1, 5)
	job.JobRow.Queue = RenderQueue
	if err := w.Work(context.Background(), job); err != nil {
		t.Fatalf("work: %v", err)
	}
	if !renderer.sawBulk {
		t.Error("a background render must not take the slot kept for users")
	}
}

func TestRevisionInsertOpts_InteractiveQueueAheadOfBulk(t *testing.T) {
	opts := revisionInsertOpts(false)
	if opts.Queue != InteractiveQueue || opts.Priority != 1 || opts.MaxAttempts != renderMaxAttempts {
		t.Errorf("got queue %q priority %d attempts %d", opts.Queue, opts.Priority, opts.MaxAttempts)
	}
	if !opts.UniqueOpts.ByArgs {
		t.Error("one job per revision")
	}
	if InteractiveQueue == RenderQueue {
		t.Error("user renders must not share the bulk queue")
	}
}
