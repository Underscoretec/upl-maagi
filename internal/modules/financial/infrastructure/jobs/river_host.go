package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"maagi/internal/shared/config"
)

// riverHostPoolMaxConns sizes the single River pool: one fetch/notify connection per running queue
// plus headroom for job inserts and the leader's maintenance. Replaces the 4-connection pool each
// module used to open.
const riverHostPoolMaxConns = 10

// JobHost is the process's single River client. Modules register their workers, queues and periodic
// jobs during Startup; main.go starts the client once, after every module started.
//
// One client per process matters: River enqueues periodic jobs only from its elected leader, and there
// is one leader per schema. With one client per module on the shared `jobs` schema, only the leading
// module's periodic jobs ever fired; the others ran only after a restart in which their client won.
type JobHost struct {
	mu       sync.Mutex
	workers  *river.Workers
	queues   map[string]river.QueueConfig
	owners   map[string]string // queue → registering module
	periodic []*river.PeriodicJob
	logger   *slog.Logger
	runtime  *RiverRuntime
}

// NewJobHost creates an empty host.
func NewJobHost(logger *slog.Logger) *JobHost {
	return &JobHost{
		workers: river.NewWorkers(),
		queues:  map[string]river.QueueConfig{},
		owners:  map[string]string{},
		logger:  logger,
	}
}

// Workers is the shared worker set: module job-config builders register their workers into it.
func (h *JobHost) Workers() *river.Workers { return h.workers }

// Add merges one module's River config: its queues (a queue registered twice is an error) and periodic
// jobs. The config's workers must have been registered into Workers(). Must be called before Start.
func (h *JobHost) Add(module string, cfg *river.Config) error {
	if cfg == nil {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.runtime != nil {
		return fmt.Errorf("river job host: %s registered after start", module)
	}
	if cfg.Workers != nil && cfg.Workers != h.workers {
		return fmt.Errorf("river job host: %s built its config with its own workers; pass host.Workers()", module)
	}
	for name := range cfg.Queues {
		if owner, dup := h.owners[name]; dup {
			return fmt.Errorf("river job host: queue %q registered by %s and %s", name, owner, module)
		}
	}
	for name, q := range cfg.Queues {
		h.queues[name] = q
		h.owners[name] = module
	}
	h.periodic = append(h.periodic, cfg.PeriodicJobs...)
	return nil
}

// Queues lists the registered queues (sorted), for start-up logging and tests.
func (h *JobHost) Queues() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]string, 0, len(h.queues))
	for q := range h.queues {
		out = append(out, q)
	}
	sort.Strings(out)
	return out
}

// PeriodicJobCount is the number of registered periodic jobs.
func (h *JobHost) PeriodicJobCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.periodic)
}

// Config is the merged River config the client is built from.
func (h *JobHost) Config() *river.Config {
	h.mu.Lock()
	defer h.mu.Unlock()
	queues := make(map[string]river.QueueConfig, len(h.queues))
	for k, v := range h.queues {
		queues[k] = v
	}
	return &river.Config{
		Schema:       RiverSchema,
		Logger:       h.logger,
		Queues:       queues,
		Workers:      h.workers,
		PeriodicJobs: append([]*river.PeriodicJob(nil), h.periodic...),
	}
}

// Start builds the single client on pool and starts it. No queue registered → nothing to run (the pool
// is closed). The host owns the pool from here on.
func (h *JobHost) Start(ctx context.Context, pool *pgxpool.Pool) error {
	if len(h.Queues()) == 0 {
		if pool != nil {
			pool.Close()
		}
		return nil
	}
	rt, err := NewRiverRuntime(pool, h.Config(), h.logger)
	if err != nil {
		return err
	}
	h.mu.Lock()
	h.runtime = rt
	h.mu.Unlock()
	return rt.Start(ctx)
}

// Client is the running client, for on-demand job inserts (nil before Start).
func (h *JobHost) Client() *river.Client[pgx.Tx] {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.runtime == nil {
		return nil
	}
	return h.runtime.Client()
}

// Stop drains in-flight jobs (bounded by ctx) and closes the pool.
func (h *JobHost) Stop(ctx context.Context) error {
	h.mu.Lock()
	rt := h.runtime
	h.mu.Unlock()
	if rt == nil {
		return nil
	}
	return rt.Stop(ctx)
}

// NewHostPool opens the single River pool (same role / credential handling as NewRiverPool).
func NewHostPool(ctx context.Context, dsn string, provider *config.DynamicDBCredentialProvider) (*pgxpool.Pool, error) {
	return newRiverPoolSized(ctx, dsn, provider, riverHostPoolMaxConns)
}
