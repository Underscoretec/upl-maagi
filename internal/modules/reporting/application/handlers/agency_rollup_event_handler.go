// Package handlers contains NATS event subscribers for the reporting module.
package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	rollupCmds "maagi/internal/modules/reporting/application/commands"
	"maagi/internal/modules/reporting/application/services"
	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// RawPublisher can publish raw bytes to a NATS subject. Implemented by
// *NATSEventBus via a thin adapter; also easy to stub in tests.
type RawPublisher interface {
	PublishRaw(ctx context.Context, subject string, payload []byte) error
}

// offSessionThreshold is the elapsed-time threshold above which a completed CSV
// job triggers an off-session in-app + email notification so the user can see the
// result even after closing the tab (proposal decision 4).
const offSessionThreshold = 3 * time.Second

// OffSessionNotifier sends a persistent in-app + email notification to the
// report submitter when a long-running CSV job completes. The implementation
// lives in the notifications module; the interface keeps the reporting handler
// free of direct notifications-module dependencies.
//
// The context passed to Notify carries any deadline set by the caller.
// Implementations must respect context cancellation and treat errors as
// non-fatal (log and continue — the report result is already persisted).
type OffSessionNotifier interface {
	// Notify fires an in-app and email notification for the completed report.
	// userID and tenantID identify the recipient; jobID, reportType, resultURL,
	// and durationMS carry the report-specific data for the notification body.
	Notify(
		ctx context.Context,
		userID, tenantID domain.ID,
		jobID, reportType, resultURL string,
		durationMS int64,
	) error
}

// AgencyRollupEventHandler processes async agency-rollup jobs from NATS.
//
// Subject pattern: reporting.agency_rollup.requested.<job_id>
//
// The handler mirrors the pattern of ImportJobEventHandler:
//   - Subscribe to the wildcard subject on startup.
//   - On each message, atomically claim the row (pending → running).
//   - Dispatch to the per-type aggregator.
//   - On success: write results, mark completed, publish completion event.
//   - On failure: persist error, mark failed, publish failure event.
//   - Idempotent: if the UPDATE returns zero rows, another instance already
//     processed this message — log and ACK without further action.
type AgencyRollupEventHandler struct {
	store            services.ReportExecutionStore
	rls              services.RLSAggregationRunner
	aggregators      map[reportingDomain.AgencyRollupReportType]services.RollupAggregator
	writer           services.ResultWriter
	publisher        RawPublisher
	offSessionNotify OffSessionNotifier // optional; nil means off-session notifications are disabled
	logger           domain.Logger
}

// NewAgencyRollupEventHandler constructs the handler.
func NewAgencyRollupEventHandler(
	store services.ReportExecutionStore,
	rls services.RLSAggregationRunner,
	aggregators map[reportingDomain.AgencyRollupReportType]services.RollupAggregator,
	writer services.ResultWriter,
	publisher RawPublisher,
	logger domain.Logger,
) *AgencyRollupEventHandler {
	return &AgencyRollupEventHandler{
		store:       store,
		rls:         rls,
		aggregators: aggregators,
		writer:      writer,
		publisher:   publisher,
		logger:      logger,
	}
}

// WithOffSessionNotifier attaches an OffSessionNotifier to the handler.
// Call this after NewAgencyRollupEventHandler to enable off-session
// in-app + email notifications for long-running CSV jobs.
func (h *AgencyRollupEventHandler) WithOffSessionNotifier(n OffSessionNotifier) *AgencyRollupEventHandler {
	h.offSessionNotify = n
	return h
}

// rollupJobMessage is the payload published by AgencyRollupService.publishAsyncRequest.
type rollupJobMessage struct {
	JobID    string `json:"job_id"`
	TenantID string `json:"tenant_id"`
}

// Handle is the event handler entry point. It is called with the raw NATS
// message bytes by the event bus consumer.
func (h *AgencyRollupEventHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("agency_rollup handler: failed to re-marshal payload: %w", err)
	}

	var msg rollupJobMessage
	if err := json.Unmarshal(payload, &msg); err != nil {
		return fmt.Errorf("agency_rollup handler: failed to unmarshal job message: %w", err)
	}

	return h.processJob(ctx, msg.JobID, msg.TenantID)
}

// HandleRaw is an alternative entry point for plain NATS messages (not
// wrapped in a DomainEvent envelope). Used when subscribing directly via
// nc.Subscribe / JetStream consumer.
func (h *AgencyRollupEventHandler) HandleRaw(ctx context.Context, data []byte) error {
	var msg rollupJobMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return fmt.Errorf("agency_rollup handler: failed to unmarshal job message: %w", err)
	}
	return h.processJob(ctx, msg.JobID, msg.TenantID)
}

// GetEventType satisfies domain.EventHandler; the wildcard consumer calls the
// handler for all subjects matching reporting.agency_rollup.requested.>
func (h *AgencyRollupEventHandler) GetEventType() string {
	return "reporting.agency_rollup.requested.>"
}

// GetHandlerName returns a human-readable name used in log fields.
func (h *AgencyRollupEventHandler) GetHandlerName() string {
	return "AgencyRollupEventHandler"
}

// ---------------------------------------------------------------------------
// Core processing logic
// ---------------------------------------------------------------------------

func (h *AgencyRollupEventHandler) processJob(ctx context.Context, rawJobID, rawTenantID string) error {
	jobID, err := domain.ParseID(rawJobID)
	if err != nil {
		return fmt.Errorf("agency_rollup handler: invalid job_id %q: %w", rawJobID, err)
	}
	tenantID, err := domain.ParseID(rawTenantID)
	if err != nil {
		return fmt.Errorf("agency_rollup handler: invalid tenant_id %q: %w", rawTenantID, err)
	}

	h.logger.Info("agency rollup worker: processing job",
		domain.Field{Key: "job_id", Value: jobID.String()},
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
	)

	// Atomically claim the row: pending → running.
	claimed, claimErr := h.store.ClaimRunning(ctx, jobID, tenantID)
	if claimErr != nil {
		return fmt.Errorf("agency_rollup handler: failed to claim job %s: %w", jobID, claimErr)
	}
	if !claimed {
		h.logger.Info("agency rollup worker: job already claimed or completed, skipping",
			domain.Field{Key: "job_id", Value: jobID.String()},
		)
		return nil // idempotent — another worker claimed it
	}

	// Fetch the execution row to reconstruct the command.
	execPtr, err := h.store.GetByID(ctx, jobID, tenantID)
	if err != nil {
		return fmt.Errorf("agency_rollup handler: failed to fetch execution %s: %w", jobID, err)
	}
	exec := *execPtr

	startedAt := time.Now()

	// Reconstruct the submit command from the persisted row.
	cmd, err := h.rebuildCommand(exec)
	if err != nil {
		h.markFailed(ctx, &exec, err)
		h.publishOutcome(ctx, &exec, false)
		return nil // don't re-deliver — the row is poisoned
	}

	// Dispatch to the per-type aggregator.
	aggr, ok := h.aggregators[reportingDomain.AgencyRollupReportType(exec.ReportType)]
	if !ok {
		aggErr := fmt.Errorf("no aggregator registered for report_type %q", exec.ReportType)
		h.markFailed(ctx, &exec, aggErr)
		h.publishOutcome(ctx, &exec, false)
		return nil
	}

	// Run the aggregation inside an RLS-bound transaction so the SQL queries
	// against rental.* and financial.* (which have row-level security enabled)
	// can see the tenant's rows. Without this wrapper the worker uses the raw
	// connection pool with no app.current_tenant_id set, and RLS rejects every
	// row — yielding empty results.
	var aggrResult interface{}
	aggrErr := h.rls.Run(ctx, tenantID.String(), func(rlsCtx context.Context) error {
		r, err := aggr.Aggregate(rlsCtx, cmd)
		if err != nil {
			return err
		}
		aggrResult = r
		return nil
	})
	if aggrErr != nil {
		h.logger.Error("agency rollup worker: aggregation failed",
			domain.Field{Key: "job_id", Value: jobID.String()},
			domain.Field{Key: "error", Value: aggrErr.Error()},
		)
		h.markFailed(ctx, &exec, aggrErr)
		h.publishOutcome(ctx, &exec, false)
		return nil
	}

	// Write result.
	if wErr := h.writer.Write(ctx, &exec, aggrResult, cmd); wErr != nil {
		h.logger.Error("agency rollup worker: result write failed",
			domain.Field{Key: "job_id", Value: jobID.String()},
			domain.Field{Key: "error", Value: wErr.Error()},
		)
		h.markFailed(ctx, &exec, wErr)
		h.publishOutcome(ctx, &exec, false)
		return nil
	}

	// Mark completed.
	now := time.Now()
	exec.Status = reportingDomain.StatusCompleted
	exec.CompletedAt = &now
	exec.Duration = time.Since(startedAt).Nanoseconds()
	if saveErr := h.store.MarkCompleted(ctx, &exec); saveErr != nil {
		h.logger.Error("agency rollup worker: failed to mark completed",
			domain.Field{Key: "job_id", Value: jobID.String()},
			domain.Field{Key: "error", Value: saveErr.Error()},
		)
		return saveErr
	}

	h.logger.Info("agency rollup worker: job completed",
		domain.Field{Key: "job_id", Value: jobID.String()},
		domain.Field{Key: "duration_ms", Value: exec.Duration / int64(time.Millisecond)},
	)

	h.publishOutcome(ctx, &exec, true)
	h.maybeNotifyOffSession(ctx, &exec)
	return nil
}

// rebuildCommand reconstructs a SubmitAgencyRollupCommand from a persisted row.
func (h *AgencyRollupEventHandler) rebuildCommand(exec reportingDomain.ReportExecution) (rollupCmds.SubmitAgencyRollupCommand, error) {
	reportType := reportingDomain.AgencyRollupReportType(exec.ReportType)

	var rawParams map[string]interface{}
	if len(exec.Parameters) > 0 {
		if err := json.Unmarshal(exec.Parameters, &rawParams); err != nil {
			return rollupCmds.SubmitAgencyRollupCommand{}, fmt.Errorf("failed to unmarshal parameters: %w", err)
		}
	}

	// Re-unmarshal into the typed params struct based on report type.
	paramsBytes, _ := json.Marshal(rawParams)
	var typedParams interface{}
	switch reportType {
	case reportingDomain.RollupTypeRenterBalances:
		p := &rollupCmds.RenterBalancesParams{}
		if err := json.Unmarshal(paramsBytes, p); err != nil {
			return rollupCmds.SubmitAgencyRollupCommand{}, err
		}
		typedParams = p
	case reportingDomain.RollupTypeOwnerDisbursements:
		p := &rollupCmds.OwnerDisbursementsParams{}
		if err := json.Unmarshal(paramsBytes, p); err != nil {
			return rollupCmds.SubmitAgencyRollupCommand{}, err
		}
		typedParams = p
	case reportingDomain.RollupTypeExpensesByBearer:
		p := &rollupCmds.ExpensesByBearerParams{}
		if err := json.Unmarshal(paramsBytes, p); err != nil {
			return rollupCmds.SubmitAgencyRollupCommand{}, err
		}
		typedParams = p
	default:
		return rollupCmds.SubmitAgencyRollupCommand{}, fmt.Errorf("unknown report_type %q", exec.ReportType)
	}

	var submittedBy domain.ID
	if exec.SubmittedByUserID != nil {
		submittedBy = *exec.SubmittedByUserID
	} else {
		submittedBy = exec.ExecutedBy
	}

	return rollupCmds.SubmitAgencyRollupCommand{
		TenantID:          exec.TenantID,
		SubmittedByUserID: submittedBy,
		ReportType:        reportType,
		Granularity:       reportingDomain.AgencyRollupGranularity(exec.Granularity),
		Format:            exec.Format,
		Params:            typedParams,
	}, nil
}

// markFailed persists the failed status and error message.
func (h *AgencyRollupEventHandler) markFailed(ctx context.Context, exec *reportingDomain.ReportExecution, err error) {
	now := time.Now()
	exec.Status = reportingDomain.StatusFailed
	exec.ErrorMessage = err.Error()
	exec.CompletedAt = &now
	if saveErr := h.store.MarkFailed(ctx, exec); saveErr != nil {
		h.logger.Error("agency rollup worker: failed to persist failed status",
			domain.Field{Key: "job_id", Value: exec.ID.String()},
			domain.Field{Key: "save_error", Value: saveErr.Error()},
			domain.Field{Key: "original_error", Value: err.Error()},
		)
	}
}

// maybeNotifyOffSession fires an off-session in-app + email notification when
// the following conditions are all true (proposal decision 4):
//   - The job succeeded (only called on the success path).
//   - duration > offSessionThreshold (3 seconds).
//   - format == "csv" (interactive JSON jobs don't need an off-session nudge).
//
// Errors from the notifier are logged but never propagated — the report result
// is already persisted and the SSE event already fired.
func (h *AgencyRollupEventHandler) maybeNotifyOffSession(ctx context.Context, exec *reportingDomain.ReportExecution) {
	if h.offSessionNotify == nil {
		return
	}

	durationNs := exec.Duration
	if durationNs <= int64(offSessionThreshold) {
		return // Fast jobs: user is watching the SSE channel, no off-session nudge needed.
	}
	if exec.Format != string(reportingDomain.FormatCSV) {
		return // JSON jobs are interactive; only CSV exports need the notification.
	}

	userID := exec.ExecutedBy
	if exec.SubmittedByUserID != nil {
		userID = *exec.SubmittedByUserID
	}
	durationMS := durationNs / int64(time.Millisecond)

	if err := h.offSessionNotify.Notify(
		ctx,
		userID,
		exec.TenantID,
		exec.ID.String(),
		exec.ReportType,
		exec.OutputURL,
		durationMS,
	); err != nil {
		h.logger.Error("agency rollup worker: off-session notification failed",
			domain.Field{Key: "job_id", Value: exec.ID.String()},
			domain.Field{Key: "user_id", Value: userID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
	}
}

// completionEventPayload matches the NATS subject convention from the proposal.
type completionEventPayload struct {
	Type          string `json:"type"`
	JobID         string `json:"job_id"`
	ReportType    string `json:"report_type"`
	Status        string `json:"status"`
	CompletedAt   string `json:"completed_at"`
	DurationMS    int64  `json:"duration_ms"`
	RowCount      int64  `json:"row_count"`
	Format        string `json:"format"`
	ResultURL     string `json:"result_url,omitempty"`
	ResultExpires string `json:"result_expires_at,omitempty"`
	ErrorMessage  string `json:"error_message,omitempty"`
}

// publishOutcome fires analytics.report.<tenant_id>.<user_id> after the job
// transitions to completed or failed (Phase 3 SSE consumes this).
func (h *AgencyRollupEventHandler) publishOutcome(ctx context.Context, exec *reportingDomain.ReportExecution, success bool) {
	if h.publisher == nil {
		return
	}

	eventType := "report_completed"
	if !success {
		eventType = "report_failed"
	}

	var completedAtStr, expiresAtStr string
	if exec.CompletedAt != nil {
		completedAtStr = exec.CompletedAt.UTC().Format(time.RFC3339)
	}
	if exec.ResultExpiresAt != nil {
		expiresAtStr = exec.ResultExpiresAt.UTC().Format(time.RFC3339)
	}

	userID := exec.ExecutedBy
	if exec.SubmittedByUserID != nil {
		userID = *exec.SubmittedByUserID
	}

	p := completionEventPayload{
		Type:          eventType,
		JobID:         exec.ID.String(),
		ReportType:    exec.ReportType,
		Status:        string(exec.Status),
		CompletedAt:   completedAtStr,
		DurationMS:    exec.Duration / int64(time.Millisecond),
		RowCount:      exec.ResultCount,
		Format:        exec.Format,
		ResultURL:     exec.OutputURL,
		ResultExpires: expiresAtStr,
		ErrorMessage:  exec.ErrorMessage,
	}

	data, err := json.Marshal(p)
	if err != nil {
		h.logger.Error("agency rollup worker: failed to marshal completion event",
			domain.Field{Key: "job_id", Value: exec.ID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return
	}

	subject := fmt.Sprintf("analytics.report.%s.%s", exec.TenantID.String(), userID.String())
	if pubErr := h.publisher.PublishRaw(ctx, subject, data); pubErr != nil {
		h.logger.Error("agency rollup worker: failed to publish completion event",
			domain.Field{Key: "job_id", Value: exec.ID.String()},
			domain.Field{Key: "subject", Value: subject},
			domain.Field{Key: "error", Value: pubErr.Error()},
		)
	}
}
