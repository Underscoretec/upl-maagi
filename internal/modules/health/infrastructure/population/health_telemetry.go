// Package population writes the health-scoring input tables (api_call_logs,
// security_events). API-call logging is async + batched (CopyFrom) so request
// handling never blocks on a DB write; security events are recorded best-effort,
// inline. Both write on the migration_role super pool (cross-tenant; bypasses RLS).
package population

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	healthdb "maagi/internal/modules/health/infrastructure/sqlc/gen"
)

// ── pgtype helpers ────────────────────────────────────────────────────────────

func pgUUID(s string) pgtype.UUID {
	var u pgtype.UUID
	_ = u.Scan(s)
	return u
}
func pgUUIDOrNull(s string) pgtype.UUID {
	if s == "" {
		return pgtype.UUID{}
	}
	return pgUUID(s)
}
func pgTextOrNull(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

// ── ApiCallLog + async batched writer ─────────────────────────────────────────

// ApiCallLog is one served request's telemetry (feeds the performance dimension).
type ApiCallLog struct {
	TenantID   string
	UserID     string
	Method     string
	Path       string
	StatusCode int
	ResponseMs int
}

// ApiCallLogWriter buffers ApiCallLog entries and flushes them to
// health.api_call_logs in batches on a background goroutine. A full buffer drops
// entries (these are metrics, not a system of record) rather than blocking the
// request path.
type ApiCallLogWriter struct {
	pool          *pgxpool.Pool
	logger        *slog.Logger
	ch            chan healthdb.InsertApiCallLogsParams
	batchMax      int
	flush         time.Duration
	retentionDays int
	retentionTick time.Duration
	wg            sync.WaitGroup
	stop          chan struct{}
	stopOnce      sync.Once
	dropped       atomic.Int64
}

// NewApiCallLogWriter builds the writer (buffer 4096, batch 256, flush 5s) with a
// 7-day retention sweep every hour so the high-volume table can't grow unbounded
// (the performance dimension only ever reads the last 24h).
func NewApiCallLogWriter(pool *pgxpool.Pool, logger *slog.Logger) *ApiCallLogWriter {
	return &ApiCallLogWriter{
		pool:          pool,
		logger:        logger,
		ch:            make(chan healthdb.InsertApiCallLogsParams, 4096),
		batchMax:      256,
		flush:         5 * time.Second,
		retentionDays: 7,
		retentionTick: time.Hour,
		stop:          make(chan struct{}),
	}
}

// Record enqueues one entry; never blocks (drops if the buffer is full).
func (w *ApiCallLogWriter) Record(e ApiCallLog) {
	if w == nil || e.TenantID == "" {
		return
	}
	p := healthdb.InsertApiCallLogsParams{
		TenantID:       pgUUID(e.TenantID),
		Method:         e.Method,
		Path:           e.Path,
		StatusCode:     int32(e.StatusCode),
		ResponseTimeMs: int32(e.ResponseMs),
		UserID:         pgUUIDOrNull(e.UserID),
		CreatedAt:      pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	}
	select {
	case w.ch <- p:
	default:
		w.dropped.Add(1)
	}
}

// Start launches the background flush loop. Call Stop() on shutdown.
func (w *ApiCallLogWriter) Start() {
	w.wg.Add(1)
	go w.run()
}

func (w *ApiCallLogWriter) run() {
	defer w.wg.Done()
	ticker := time.NewTicker(w.flush)
	defer ticker.Stop()
	retTicker := time.NewTicker(w.retentionTick)
	defer retTicker.Stop()
	batch := make([]healthdb.InsertApiCallLogsParams, 0, w.batchMax)

	flush := func() {
		if len(batch) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if _, err := healthdb.New(w.pool).InsertApiCallLogs(ctx, batch); err != nil {
			w.logger.Warn("api_call_logs batch flush failed", "error", err, "batch", len(batch))
		}
		cancel()
		batch = batch[:0]
	}

	// sweep enforces retention so the high-volume table stays bounded (the perf
	// dimension only reads the last 24h; keep 7d of headroom).
	sweep := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cutoff := pgtype.Timestamptz{Time: time.Now().UTC().AddDate(0, 0, -w.retentionDays), Valid: true}
		if n, err := healthdb.New(w.pool).DeleteApiCallLogsOlderThan(ctx, cutoff); err != nil {
			w.logger.Warn("api_call_logs retention sweep failed", "error", err)
		} else if n > 0 {
			w.logger.Info("api_call_logs retention sweep", "deleted", n, "older_than_days", w.retentionDays)
		}
	}

	for {
		select {
		case p := <-w.ch:
			batch = append(batch, p)
			if len(batch) >= w.batchMax {
				flush()
			}
		case <-retTicker.C:
			sweep()
		case <-ticker.C:
			flush()
			if d := w.dropped.Swap(0); d > 0 {
				w.logger.Warn("api_call_logs buffer full; dropped entries", "dropped", d)
			}
		case <-w.stop:
			// Drain whatever is buffered, then a final flush.
			for {
				select {
				case p := <-w.ch:
					batch = append(batch, p)
					if len(batch) >= w.batchMax {
						flush()
					}
				default:
					flush()
					return
				}
			}
		}
	}
}

// Stop signals the loop, waits for the final flush, and is idempotent.
func (w *ApiCallLogWriter) Stop() {
	if w == nil {
		return
	}
	w.stopOnce.Do(func() { close(w.stop) })
	w.wg.Wait()
}

// ── SecurityEventRecorder (best-effort, inline) ───────────────────────────────

// SecurityEventRecorder writes one row to health.security_events. Best-effort: a
// write failure is logged, never propagated, so it can't break the auth/authz path.
type SecurityEventRecorder struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
}

func NewSecurityEventRecorder(pool *pgxpool.Pool, logger *slog.Logger) *SecurityEventRecorder {
	return &SecurityEventRecorder{pool: pool, logger: logger}
}

// Record inserts a security event for a tenant. eventType is e.g. "failed_login",
// "permission_violation", "suspicious_activity". A blank tenantID is a no-op (the
// event can't be attributed to a tenant).
func (r *SecurityEventRecorder) Record(ctx context.Context, tenantID, eventType, userID, ip string) {
	if r == nil || tenantID == "" || eventType == "" {
		return
	}
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	err := healthdb.New(r.pool).InsertSecurityEvent(cctx, healthdb.InsertSecurityEventParams{
		TenantID:  pgUUID(tenantID),
		EventType: eventType,
		UserID:    pgUUIDOrNull(userID),
		IpAddress: pgTextOrNull(ip),
	})
	if err != nil {
		r.logger.Warn("security_event insert failed", "error", err, "event_type", eventType)
	}
}
