package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	rollupCmds "maagi/internal/modules/reporting/application/commands"
	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// ErrTooManyConcurrentJobs is returned when a tenant already has 5 or more jobs
// in-flight (status pending or running). Callers should surface this as HTTP 429.
var ErrTooManyConcurrentJobs = errors.New("too many concurrent jobs for this tenant")

// ErrJobNotFound is returned by GetByID when the job does not exist or does not
// belong to the requested tenant.
var ErrJobNotFound = errors.New("report job not found")

// inlineCutoff is the maximum duration the service waits for an aggregator to
// complete before falling back to async NATS delivery. Matches the 3-second
// inline-completion threshold from the proposal.
const inlineCutoff = 3 * time.Second

// maxInlineBytes is the maximum serialised size of result_data that may be
// stored inline in the JSONB column. Results larger than this are written to
// file storage instead. 2 MB matches the proposal spec.
const maxInlineBytes = 2 * 1024 * 1024

// maxConcurrentJobs is the per-tenant concurrent-job cap.
const maxConcurrentJobs = 5

// NATSPublisher allows the service to publish events without a direct dependency
// on the concrete NATS implementation.
type NATSPublisher interface {
	PublishRaw(ctx context.Context, subject string, payload []byte) error
}

// RollupAggregator is the interface each per-type aggregator must implement.
// The aggregation is dispatched by report type; the aggregator receives the
// full command so it can read params and tenant context.
type RollupAggregator interface {
	Aggregate(ctx context.Context, cmd rollupCmds.SubmitAgencyRollupCommand) (interface{}, error)
}

// ResultWriter persists the aggregation result to either the JSONB column (small
// JSON payloads) or to file storage (CSV or oversized JSON).
type ResultWriter interface {
	Write(ctx context.Context, exec *reportingDomain.ReportExecution, result interface{}, cmd rollupCmds.SubmitAgencyRollupCommand) error
}

// AgencyRollupService handles submission, polling, and listing of agency-wide
// financial roll-up report jobs.
type AgencyRollupService struct {
	store       ReportExecutionStore
	rls         RLSAggregationRunner
	publisher   NATSPublisher
	aggregators map[reportingDomain.AgencyRollupReportType]RollupAggregator
	writer      ResultWriter
	logger      domain.Logger
}

// NewAgencyRollupService constructs an AgencyRollupService.
// The aggregators map must contain one entry per valid report type.
func NewAgencyRollupService(
	store ReportExecutionStore,
	rls RLSAggregationRunner,
	publisher NATSPublisher,
	aggregators map[reportingDomain.AgencyRollupReportType]RollupAggregator,
	writer ResultWriter,
	logger domain.Logger,
) *AgencyRollupService {
	return &AgencyRollupService{
		store:       store,
		rls:         rls,
		publisher:   publisher,
		aggregators: aggregators,
		writer:      writer,
		logger:      logger,
	}
}

// Submit validates the command, enforces the concurrency cap, persists a
// pending ReportExecution, and then attempts the inline-completion fast path.
//
// Returns:
//   - The created (or completed) ReportExecution.
//   - inlined bool: true when the result was computed within inlineCutoff and
//     stored directly in result_data / output_path.
//   - error: ErrTooManyConcurrentJobs when the tenant cap is exceeded; a
//     DomainError when validation fails; a generic error for DB or publish
//     failures.
func (s *AgencyRollupService) Submit(
	ctx context.Context,
	cmd rollupCmds.SubmitAgencyRollupCommand,
) (*reportingDomain.ReportExecution, bool, error) {
	// 1. Validate the command.
	if err := cmd.Validate(); err != nil {
		return nil, false, err
	}

	// 2. Enforce concurrency cap (task 1.9).
	if err := s.checkConcurrencyCapFor(ctx, cmd.TenantID); err != nil {
		return nil, false, err
	}

	// 3. Persist a pending execution row.
	exec, err := s.createPendingExecution(ctx, cmd)
	if err != nil {
		return nil, false, fmt.Errorf("failed to persist execution row: %w", err)
	}

	s.logger.Info("agency rollup job submitted",
		domain.Field{Key: "job_id", Value: exec.ID.String()},
		domain.Field{Key: "report_type", Value: string(cmd.ReportType)},
		domain.Field{Key: "tenant_id", Value: cmd.TenantID.String()},
	)

	// 4. Inline-completion fast path (task 1.8).
	aggr, hasAggr := s.aggregators[cmd.ReportType]
	if !hasAggr {
		// No aggregator registered — fall through to async path.
		if pubErr := s.publishAsyncRequest(ctx, exec); pubErr != nil {
			s.logger.Error("failed to publish async rollup request",
				domain.Field{Key: "job_id", Value: exec.ID.String()},
				domain.Field{Key: "error", Value: pubErr.Error()},
			)
			return exec, false, pubErr
		}
		return exec, false, nil
	}

	type aggrResult struct {
		result interface{}
		err    error
	}
	doneCh := make(chan aggrResult, 1)

	// The aggregator reads RLS-protected tables (rental.*, financial.*, owner.*)
	// under app_user. Run it inside RunInBackgroundRLSContext so the SQL queries
	// see app.current_tenant_id and RLS policies pass. Without the wrapper the
	// fast path silently returns zero rows for every tenant — see
	// docs/implementation/security/dynamic-credentials/rls-table-inventory.md.
	aggrCtx, aggrCancel := context.WithCancel(context.Background())
	defer aggrCancel()

	go func() {
		var inner interface{}
		runErr := s.rls.Run(aggrCtx, cmd.TenantID.String(), func(rlsCtx context.Context) error {
			r, e := aggr.Aggregate(rlsCtx, cmd)
			if e != nil {
				return e
			}
			inner = r
			return nil
		})
		doneCh <- aggrResult{result: inner, err: runErr}
	}()

	select {
	case ar := <-doneCh:
		// Aggregation finished within cutoff — inline-complete path.
		if ar.err != nil {
			s.markFailed(ctx, exec, ar.err)
			return exec, false, ar.err
		}
		if wErr := s.writer.Write(ctx, exec, ar.result, cmd); wErr != nil {
			s.markFailed(ctx, exec, wErr)
			return exec, false, wErr
		}
		exec.Status = reportingDomain.StatusCompleted
		now := time.Now()
		exec.CompletedAt = &now
		exec.Duration = now.Sub(exec.StartedAt).Nanoseconds()
		if saveErr := s.store.MarkCompleted(ctx, exec); saveErr != nil {
			s.logger.Error("failed to save completed execution",
				domain.Field{Key: "job_id", Value: exec.ID.String()},
				domain.Field{Key: "error", Value: saveErr.Error()},
			)
			return exec, false, saveErr
		}
		s.logger.Info("agency rollup job inlined",
			domain.Field{Key: "job_id", Value: exec.ID.String()},
			domain.Field{Key: "duration_ms", Value: exec.Duration / int64(time.Millisecond)},
		)
		return exec, true, nil

	case <-time.After(inlineCutoff):
		// Timer fired first — hand off to the NATS worker.
		// The goroutine is still running; it will complete and idempotently
		// update the row only when the status is still 'pending'.
		go func() {
			ar := <-doneCh
			if ar.err != nil {
				s.markFailedBackground(exec.ID, exec.TenantID, ar.err)
				return
			}
			// Try to claim the row (status must still be 'pending').
			updated, claimErr := s.store.ClaimRunning(context.Background(), exec.ID, exec.TenantID)
			if claimErr != nil || !updated {
				return // worker already picked it up
			}
			if wErr := s.writer.Write(context.Background(), exec, ar.result, cmd); wErr != nil {
				s.markFailedBackground(exec.ID, exec.TenantID, wErr)
				return
			}
			exec.Status = reportingDomain.StatusCompleted
			now := time.Now()
			exec.CompletedAt = &now
			exec.Duration = now.Sub(exec.StartedAt).Nanoseconds()
			_ = s.store.MarkCompleted(context.Background(), exec)
		}()

		if pubErr := s.publishAsyncRequest(ctx, exec); pubErr != nil {
			s.logger.Error("failed to publish async rollup request (post-timeout)",
				domain.Field{Key: "job_id", Value: exec.ID.String()},
				domain.Field{Key: "error", Value: pubErr.Error()},
			)
			return exec, false, pubErr
		}
		return exec, false, nil
	}
}

// GetByID returns the ReportExecution for the given job ID, or ErrJobNotFound if
// the row does not exist or belongs to a different tenant.
func (s *AgencyRollupService) GetByID(
	ctx context.Context,
	jobID domain.ID,
	tenantID domain.ID,
) (*reportingDomain.ReportExecution, error) {
	return s.store.GetByID(ctx, jobID, tenantID)
}

// ListForTenant returns a paginated list of ReportExecutions for a tenant,
// optionally scoped to a single submitter. Returns the rows and the total count.
func (s *AgencyRollupService) ListForTenant(
	ctx context.Context,
	tenantID domain.ID,
	submittedByUserID *domain.ID,
	page, pageSize int,
) ([]*reportingDomain.ReportExecution, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	return s.store.List(ctx, tenantID, submittedByUserID, pageSize, offset)
}

// ErrResultAlreadyDownloaded is returned by RecordResultDownload when the result
// has already been fetched (first_downloaded_at is set). Callers should surface
// this as HTTP 410 Gone.
var ErrResultAlreadyDownloaded = errors.New("report result has already been downloaded")

// RecordResultDownload atomically marks the result as downloaded on its first
// fetch using a conditional UPDATE ... WHERE first_downloaded_at IS NULL.
//
// Returns:
//   - The updated ReportExecution.
//   - ErrJobNotFound when no row matches the jobID + tenantID pair.
//   - ErrResultAlreadyDownloaded when the row exists but was already downloaded.
//   - A wrapped error for any unexpected DB failure.
func (s *AgencyRollupService) RecordResultDownload(
	ctx context.Context,
	jobID domain.ID,
	tenantID domain.ID,
) (*reportingDomain.ReportExecution, error) {
	// Concurrency-safe: only the first caller updating this row will see rowsAffected > 0.
	rowsAffected, err := s.store.RecordFirstDownload(ctx, jobID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to record result download: %w", err)
	}

	if rowsAffected == 0 {
		// Distinguish: does the row exist at all? GetByID returns ErrJobNotFound
		// when it doesn't.
		exec, getErr := s.store.GetByID(ctx, jobID, tenantID)
		if getErr != nil {
			if errors.Is(getErr, ErrJobNotFound) {
				return nil, ErrJobNotFound
			}
			return nil, fmt.Errorf("failed to look up execution after download race: %w", getErr)
		}
		// Row exists — it was already downloaded.
		return exec, ErrResultAlreadyDownloaded
	}

	// Re-read the updated row so the caller has the final state.
	exec, err := s.store.GetByID(ctx, jobID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to reload execution after download mark: %w", err)
	}
	return exec, nil
}

// Delete removes a report execution row scoped to the caller's tenant. Returns
// ErrJobNotFound when the row does not exist or belongs to a different tenant.
// Hard delete is acceptable here: the result_data lives on the same row, and
// any CSV blob in object storage is owned by the row's lifecycle (a future
// async cleanup hook can be added when CSV TTL handling lands).
func (s *AgencyRollupService) Delete(ctx context.Context, jobID domain.ID, tenantID domain.ID) error {
	rowsAffected, err := s.store.Delete(ctx, jobID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to delete execution: %w", err)
	}
	if rowsAffected == 0 {
		return ErrJobNotFound
	}
	return nil
}

// IncrementDownloadCount bumps the download_count for the job and stamps
// first_downloaded_at on the first call. Unlike RecordResultDownload it does
// NOT enforce a one-shot policy — every successful call to GET /result for a
// CSV / storage-backed job is recorded for analytics, but the user can fetch
// the presigned URL as many times as they want until it expires.
func (s *AgencyRollupService) IncrementDownloadCount(ctx context.Context, jobID domain.ID, tenantID domain.ID) error {
	return s.store.IncrementDownloadCount(ctx, jobID, tenantID)
}

// ResetDownloadMark clears first_downloaded_at and decrements download_count for a job,
// used when a result request failed mid-flight (e.g. job not yet completed). This is
// best-effort — a failure here is logged but does not propagate to the caller.
func (s *AgencyRollupService) ResetDownloadMark(ctx context.Context, jobID domain.ID, tenantID domain.ID) error {
	return s.store.ResetDownloadMark(ctx, jobID, tenantID)
}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

// checkConcurrencyCapFor returns ErrTooManyConcurrentJobs when the tenant
// already has maxConcurrentJobs or more jobs in-flight.
func (s *AgencyRollupService) checkConcurrencyCapFor(ctx context.Context, tenantID domain.ID) error {
	count, err := s.store.CountInFlight(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to count in-flight jobs: %w", err)
	}
	if count >= maxConcurrentJobs {
		return ErrTooManyConcurrentJobs
	}
	return nil
}

// createPendingExecution persists a new ReportExecution with status=pending and
// returns the populated struct.
func (s *AgencyRollupService) createPendingExecution(
	ctx context.Context,
	cmd rollupCmds.SubmitAgencyRollupCommand,
) (*reportingDomain.ReportExecution, error) {
	paramsJSON, err := json.Marshal(cmd.Params)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal params: %w", err)
	}

	jobID := domain.NewID()
	exec := &reportingDomain.ReportExecution{
		Entity:            domain.NewEntity(jobID, cmd.TenantID, cmd.SubmittedByUserID),
		ReportID:          nil, // ad-hoc submission — no saved report parent
		ExecutedBy:        cmd.SubmittedByUserID,
		SubmittedByUserID: &cmd.SubmittedByUserID,
		Status:            reportingDomain.StatusPending,
		StartedAt:         time.Now(),
		Parameters:        json.RawMessage(paramsJSON),
		OutputFormat:      reportingDomain.ExportFormat(cmd.Format),
		ReportType:        string(cmd.ReportType),
		Granularity:       string(cmd.Granularity),
		Format:            cmd.Format,
	}

	if err := s.store.Create(ctx, exec); err != nil {
		return nil, err
	}
	return exec, nil
}

// publishAsyncRequest publishes a NATS message on the worker subject so the
// AgencyRollupEventHandler can pick up the job.
func (s *AgencyRollupService) publishAsyncRequest(ctx context.Context, exec *reportingDomain.ReportExecution) error {
	if s.publisher == nil {
		return nil
	}
	subject := fmt.Sprintf("reporting.agency_rollup.requested.%s", exec.ID.String())
	payload := map[string]string{"job_id": exec.ID.String(), "tenant_id": exec.TenantID.String()}
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal nats payload: %w", err)
	}
	return s.publisher.PublishRaw(ctx, subject, data)
}

// markFailed updates the execution to failed and logs the error.
func (s *AgencyRollupService) markFailed(ctx context.Context, exec *reportingDomain.ReportExecution, err error) {
	exec.Status = reportingDomain.StatusFailed
	exec.ErrorMessage = err.Error()
	now := time.Now()
	exec.CompletedAt = &now
	if saveErr := s.store.MarkFailed(ctx, exec); saveErr != nil {
		s.logger.Error("failed to persist failed status",
			domain.Field{Key: "job_id", Value: exec.ID.String()},
			domain.Field{Key: "save_error", Value: saveErr.Error()},
			domain.Field{Key: "original_error", Value: err.Error()},
		)
	}
}

// markFailedBackground is like markFailed but uses a fresh context for goroutines
// that outlive the original request.
func (s *AgencyRollupService) markFailedBackground(jobID, tenantID domain.ID, err error) {
	_ = s.store.MarkFailedByID(context.Background(), jobID, tenantID, err.Error())
}
