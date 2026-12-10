package rendering

import (
	"context"
	"os"
	"strconv"
	"sync"
	"time"

	"maagi/internal/shared/documentrender"
)

// ErrRenderBusy is returned when an on-screen render waited longer than the
// interactive wait for a free slot. Callers answer "try again" (503).
var ErrRenderBusy = documentrender.ErrRenderBusy

const (
	defaultRenderConcurrency = 2
	defaultInteractiveWait   = 20 * time.Second
)

// RenderGate bounds how many PDFs render at once across the process. Bulk
// renders (render jobs) may hold at most concurrency-1 slots, so one slot is
// always left for a user waiting on screen. Interactive renders take any free
// slot and give up after the interactive wait.
type RenderGate struct {
	total           chan struct{}
	bulk            chan struct{}
	interactiveWait time.Duration
}

// NewRenderGate builds a gate for the given concurrency (minimum 1). With a
// concurrency of 1 no slot can be reserved and bulk renders use the only one.
func NewRenderGate(concurrency int, interactiveWait time.Duration) *RenderGate {
	if concurrency < 1 {
		concurrency = 1
	}
	bulkSlots := concurrency - 1
	if bulkSlots < 1 {
		bulkSlots = 1
	}
	if interactiveWait <= 0 {
		interactiveWait = defaultInteractiveWait
	}
	return &RenderGate{
		total:           make(chan struct{}, concurrency),
		bulk:            make(chan struct{}, bulkSlots),
		interactiveWait: interactiveWait,
	}
}

// Acquire takes a slot and returns its release function. Bulk renders (ctx
// marked with WithBulkRender) wait as long as ctx allows; interactive ones wait
// at most the interactive wait, then return ErrRenderBusy.
func (g *RenderGate) Acquire(ctx context.Context) (func(), error) {
	if IsBulkRender(ctx) {
		select {
		case g.bulk <- struct{}{}:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		select {
		case g.total <- struct{}{}:
			return func() { <-g.total; <-g.bulk }, nil
		case <-ctx.Done():
			<-g.bulk
			return nil, ctx.Err()
		}
	}

	timer := time.NewTimer(g.interactiveWait)
	defer timer.Stop()
	select {
	case g.total <- struct{}{}:
		return func() { <-g.total }, nil
	case <-timer.C:
		return nil, ErrRenderBusy
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// WithBulkRender marks ctx as a bulk render, which may not use the slot kept
// for on-screen requests (see documentrender.WithBulkRender).
func WithBulkRender(ctx context.Context) context.Context {
	return documentrender.WithBulkRender(ctx)
}

// IsBulkRender reports whether ctx was marked as a bulk render.
func IsBulkRender(ctx context.Context) bool {
	return documentrender.IsBulkRender(ctx)
}

var (
	processGateOnce sync.Once
	processGate     *RenderGate
)

// ProcessRenderGate is the gate every PDF render in this process goes through,
// sized by PDF_RENDER_CONCURRENCY (default 2).
func ProcessRenderGate() *RenderGate {
	processGateOnce.Do(func() {
		concurrency := defaultRenderConcurrency
		if v, err := strconv.Atoi(os.Getenv("PDF_RENDER_CONCURRENCY")); err == nil && v > 0 {
			concurrency = v
		}
		processGate = NewRenderGate(concurrency, defaultInteractiveWait)
	})
	return processGate
}

// RenderSlots is how many renders the process gate allows at once.
func RenderSlots() int {
	return cap(ProcessRenderGate().total)
}

// BulkRenderSlots is how many bulk renders the process gate allows at once,
// which is how many render jobs are worth running in parallel.
func BulkRenderSlots() int {
	return cap(ProcessRenderGate().bulk)
}
