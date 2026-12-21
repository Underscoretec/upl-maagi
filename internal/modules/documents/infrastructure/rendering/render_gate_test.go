package rendering

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRenderGate_BulkKeepsOneSlotForInteractive(t *testing.T) {
	g := NewRenderGate(2, 50*time.Millisecond)
	bulk := WithBulkRender(context.Background())

	releaseBulk, err := g.Acquire(bulk)
	if err != nil {
		t.Fatalf("first bulk render: %v", err)
	}

	// A second bulk render must wait: the remaining slot is kept for users.
	ctx, cancel := context.WithTimeout(bulk, 30*time.Millisecond)
	defer cancel()
	if _, err := g.Acquire(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("second bulk render: got %v, want it to wait", err)
	}

	// An on-screen render gets the kept slot at once.
	releaseInteractive, err := g.Acquire(context.Background())
	if err != nil {
		t.Fatalf("interactive render while bulk runs: %v", err)
	}
	releaseInteractive()
	releaseBulk()
}

func TestRenderGate_InteractiveGivesUpWhenAllSlotsAreBusy(t *testing.T) {
	g := NewRenderGate(2, 30*time.Millisecond)
	r1, _ := g.Acquire(context.Background())
	r2, _ := g.Acquire(context.Background())
	defer r1()
	defer r2()

	if _, err := g.Acquire(context.Background()); !errors.Is(err, ErrRenderBusy) {
		t.Fatalf("got %v, want ErrRenderBusy", err)
	}
}

func TestRenderGate_ReleaseFreesTheSlot(t *testing.T) {
	g := NewRenderGate(2, 30*time.Millisecond)
	bulk := WithBulkRender(context.Background())
	release, _ := g.Acquire(bulk)
	release()
	if _, err := g.Acquire(bulk); err != nil {
		t.Fatalf("bulk render after release: %v", err)
	}
}

func TestRenderGate_ConcurrencyOneLetsBulkUseTheOnlySlot(t *testing.T) {
	g := NewRenderGate(1, 30*time.Millisecond)
	release, err := g.Acquire(WithBulkRender(context.Background()))
	if err != nil {
		t.Fatalf("bulk render with concurrency 1: %v", err)
	}
	release()
}
