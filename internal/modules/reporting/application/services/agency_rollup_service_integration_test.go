package services

// Unit tests for AgencyRollupService (tasks 1.11 and 1.12).
//
// These exercise the AgencyRollupService.Submit path against a fake
// ReportExecutionStore + a synchronous RLS runner, so they run without a real
// database. They validate:
//
//   1.11: Submit → inline-completion path (fast aggregator finishes within 3s).
//   1.12: 5-job concurrency cap (6th Submit returns ErrTooManyConcurrentJobs).
//
// The store's SQL is covered at the infrastructure layer.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	rollupCmds "maagi/internal/modules/reporting/application/commands"
	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Test doubles
// ---------------------------------------------------------------------------

// noopPublisher discards all messages.
type noopPublisher struct{}

func (noopPublisher) PublishRaw(_ context.Context, _ string, _ []byte) error { return nil }

// capturePublisher records every published subject+payload.
type capturePublisher struct {
	subjects []string
	payloads [][]byte
}

func (p *capturePublisher) PublishRaw(_ context.Context, subject string, payload []byte) error {
	p.subjects = append(p.subjects, subject)
	p.payloads = append(p.payloads, payload)
	return nil
}

// instantAggregator returns a deterministic result immediately — simulates a
// sub-3-second run that triggers the inline-completion path.
type instantAggregator struct {
	result interface{}
	err    error
}

func (a *instantAggregator) Aggregate(_ context.Context, _ rollupCmds.SubmitAgencyRollupCommand) (interface{}, error) {
	return a.result, a.err
}

// slowAggregator sleeps for > 3 seconds to force the async path.
type slowAggregator struct{}

func (slowAggregator) Aggregate(ctx context.Context, _ rollupCmds.SubmitAgencyRollupCommand) (interface{}, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(5 * time.Second):
		return nil, nil
	}
}

// noopResultWriter does nothing (inline JSON path is handled by the service).
type noopResultWriter struct{}

func (noopResultWriter) Write(_ context.Context, exec *reportingDomain.ReportExecution, _ interface{}, _ rollupCmds.SubmitAgencyRollupCommand) error {
	exec.ResultData = json.RawMessage([]byte(`{"ok":true}`))
	exec.ResultCount = 1
	return nil
}

// failingResultWriter returns an error.
type failingResultWriter struct{}

func (failingResultWriter) Write(_ context.Context, _ *reportingDomain.ReportExecution, _ interface{}, _ rollupCmds.SubmitAgencyRollupCommand) error {
	return errors.New("result write failed")
}

// noopLogger swallows all log calls.
type noopLogger struct{}

func (noopLogger) Debug(msg string, fields ...domain.Field)  {}
func (noopLogger) Info(msg string, fields ...domain.Field)   {}
func (noopLogger) Warn(msg string, fields ...domain.Field)   {}
func (noopLogger) Error(msg string, fields ...domain.Field)  {}
func (noopLogger) Fatal(msg string, fields ...domain.Field)  {}
func (noopLogger) With(fields ...domain.Field) domain.Logger { return noopLogger{} }

// syncRLSRunner runs fn synchronously with no real RLS context — the aggregators
// are mocked in these tests, so no tenant GUC is needed.
type syncRLSRunner struct{}

func (syncRLSRunner) Run(ctx context.Context, _ string, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// ---------------------------------------------------------------------------
// fakeExecStore — an in-memory ReportExecutionStore double.
// ---------------------------------------------------------------------------

type fakeExecStore struct {
	inflight int64

	getResult *reportingDomain.ReportExecution
	getErr    error

	listRows  []*reportingDomain.ReportExecution
	listTotal int64

	claimResult bool

	created         int
	completedCalls  int
	failedCalls     int
	failedByIDCalls int
}

func (f *fakeExecStore) CountInFlight(_ context.Context, _ domain.ID) (int64, error) {
	return f.inflight, nil
}
func (f *fakeExecStore) Create(_ context.Context, _ *reportingDomain.ReportExecution) error {
	f.created++
	return nil
}
func (f *fakeExecStore) GetByID(_ context.Context, _, _ domain.ID) (*reportingDomain.ReportExecution, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.getResult, nil
}
func (f *fakeExecStore) List(_ context.Context, _ domain.ID, _ *domain.ID, _, _ int) ([]*reportingDomain.ReportExecution, int64, error) {
	return f.listRows, f.listTotal, nil
}
func (f *fakeExecStore) ClaimRunning(_ context.Context, _, _ domain.ID) (bool, error) {
	return f.claimResult, nil
}
func (f *fakeExecStore) MarkCompleted(_ context.Context, _ *reportingDomain.ReportExecution) error {
	f.completedCalls++
	return nil
}
func (f *fakeExecStore) MarkFailed(_ context.Context, _ *reportingDomain.ReportExecution) error {
	f.failedCalls++
	return nil
}
func (f *fakeExecStore) MarkFailedByID(_ context.Context, _, _ domain.ID, _ string) error {
	f.failedByIDCalls++
	return nil
}
func (f *fakeExecStore) RecordFirstDownload(_ context.Context, _, _ domain.ID) (int64, error) {
	return 1, nil
}
func (f *fakeExecStore) IncrementDownloadCount(_ context.Context, _, _ domain.ID) error { return nil }
func (f *fakeExecStore) ResetDownloadMark(_ context.Context, _, _ domain.ID) error      { return nil }
func (f *fakeExecStore) Delete(_ context.Context, _, _ domain.ID) (int64, error)        { return 1, nil }

func newRollupService(store ReportExecutionStore, pub NATSPublisher, aggr map[reportingDomain.AgencyRollupReportType]RollupAggregator, writer ResultWriter) *AgencyRollupService {
	return NewAgencyRollupService(store, syncRLSRunner{}, pub, aggr, writer, noopLogger{})
}

// ---------------------------------------------------------------------------
// Task 1.11: Submit → inline-completion fast path
// ---------------------------------------------------------------------------

func TestAgencyRollupService_Submit_Inline(t *testing.T) {
	tenantID := domain.NewID()
	store := &fakeExecStore{inflight: 0}

	aggregatorResult := &reportingDomain.AgencyRenterBalanceRollup{
		Period:   reportingDomain.RollupPeriod{StartDate: "2025-01-01", EndDate: "2025-12-31"},
		Currency: "XOF",
		Totals:   reportingDomain.RenterBalanceTotals{RenterCount: 0},
		Renters:  []reportingDomain.RenterRollupRow{},
	}

	svc := newRollupService(store, noopPublisher{},
		map[reportingDomain.AgencyRollupReportType]RollupAggregator{
			reportingDomain.RollupTypeRenterBalances: &instantAggregator{result: aggregatorResult},
		},
		noopResultWriter{})

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:          tenantID,
		SubmittedByUserID: domain.NewID(),
		ReportType:        reportingDomain.RollupTypeRenterBalances,
		Granularity:       reportingDomain.GranularityRollup,
		Format:            "json",
		Params:            &rollupCmds.RenterBalancesParams{Page: 1, PageSize: 50},
	}

	exec, inlined, err := svc.Submit(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if !inlined {
		t.Error("expected inlined=true for fast aggregator, got false")
	}
	if exec == nil {
		t.Fatal("expected non-nil execution")
	}
	if exec.Status != reportingDomain.StatusCompleted {
		t.Errorf("status: got %q, want completed", exec.Status)
	}
	if exec.CompletedAt == nil {
		t.Error("completed_at should be set for inline completion")
	}
	if store.created != 1 {
		t.Errorf("Create calls: got %d, want 1", store.created)
	}
	if store.completedCalls != 1 {
		t.Errorf("MarkCompleted calls: got %d, want 1", store.completedCalls)
	}
}

func TestAgencyRollupService_Submit_ValidationError(t *testing.T) {
	store := &fakeExecStore{}
	svc := newRollupService(store, noopPublisher{}, nil, noopResultWriter{})

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:          domain.NewID(),
		SubmittedByUserID: domain.NewID(),
		ReportType:        "invalid_type",
		Granularity:       reportingDomain.GranularityRollup,
		Format:            "json",
		Params:            &rollupCmds.RenterBalancesParams{},
	}

	_, _, err := svc.Submit(context.Background(), cmd)
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
	if store.created != 0 {
		t.Errorf("no row should be created on validation error; got %d", store.created)
	}
}

func TestAgencyRollupService_Submit_AggregatorError(t *testing.T) {
	tenantID := domain.NewID()
	store := &fakeExecStore{inflight: 0}

	svc := newRollupService(store, noopPublisher{},
		map[reportingDomain.AgencyRollupReportType]RollupAggregator{
			reportingDomain.RollupTypeRenterBalances: &instantAggregator{err: errors.New("db error")},
		},
		noopResultWriter{})

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:          tenantID,
		SubmittedByUserID: domain.NewID(),
		ReportType:        reportingDomain.RollupTypeRenterBalances,
		Granularity:       reportingDomain.GranularityRollup,
		Format:            "json",
		Params:            &rollupCmds.RenterBalancesParams{Page: 1, PageSize: 50},
	}

	_, inlined, err := svc.Submit(context.Background(), cmd)
	if err == nil {
		t.Fatal("expected error from failing aggregator, got nil")
	}
	if inlined {
		t.Error("expected inlined=false on aggregator error")
	}
	if store.failedCalls != 1 {
		t.Errorf("MarkFailed calls: got %d, want 1", store.failedCalls)
	}
}

// ---------------------------------------------------------------------------
// Task 1.12: 5-job concurrency cap
// ---------------------------------------------------------------------------

func TestAgencyRollupService_Submit_ConcurrencyCap(t *testing.T) {
	tenantID := domain.NewID()
	store := &fakeExecStore{inflight: int64(maxConcurrentJobs)}

	svc := newRollupService(store, noopPublisher{}, nil, noopResultWriter{})

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:          tenantID,
		SubmittedByUserID: domain.NewID(),
		ReportType:        reportingDomain.RollupTypeRenterBalances,
		Granularity:       reportingDomain.GranularityRollup,
		Format:            "json",
		Params:            &rollupCmds.RenterBalancesParams{Page: 1, PageSize: 50},
	}

	_, _, err := svc.Submit(context.Background(), cmd)
	if !errors.Is(err, ErrTooManyConcurrentJobs) {
		t.Fatalf("error: got %v, want ErrTooManyConcurrentJobs", err)
	}
	if store.created != 0 {
		t.Errorf("no row should be created when capped; got %d", store.created)
	}
}

func TestAgencyRollupService_Submit_ConcurrencyCapAt4Allows(t *testing.T) {
	tenantID := domain.NewID()
	store := &fakeExecStore{inflight: int64(maxConcurrentJobs - 1)}

	svc := newRollupService(store, noopPublisher{},
		map[reportingDomain.AgencyRollupReportType]RollupAggregator{
			reportingDomain.RollupTypeRenterBalances: &instantAggregator{
				result: &reportingDomain.AgencyRenterBalanceRollup{
					Period:  reportingDomain.RollupPeriod{EndDate: "2025-12-31"},
					Renters: []reportingDomain.RenterRollupRow{},
				},
			},
		},
		noopResultWriter{})

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:          tenantID,
		SubmittedByUserID: domain.NewID(),
		ReportType:        reportingDomain.RollupTypeRenterBalances,
		Granularity:       reportingDomain.GranularityRollup,
		Format:            "json",
		Params:            &rollupCmds.RenterBalancesParams{Page: 1, PageSize: 50},
	}

	_, _, err := svc.Submit(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Submit unexpectedly rejected at count=%d: %v", maxConcurrentJobs-1, err)
	}
	if store.created != 1 {
		t.Errorf("Create calls: got %d, want 1", store.created)
	}
}

// ---------------------------------------------------------------------------
// GetByID / ListForTenant
// ---------------------------------------------------------------------------

func TestAgencyRollupService_GetByID_NotFound(t *testing.T) {
	store := &fakeExecStore{getErr: ErrJobNotFound}
	svc := newRollupService(store, noopPublisher{}, nil, noopResultWriter{})

	_, err := svc.GetByID(context.Background(), domain.NewID(), domain.NewID())
	if !errors.Is(err, ErrJobNotFound) {
		t.Fatalf("error: got %v, want ErrJobNotFound", err)
	}
}

func TestAgencyRollupService_ListForTenant_Pagination(t *testing.T) {
	tenantID := domain.NewID()
	store := &fakeExecStore{
		listTotal: 2,
		listRows: []*reportingDomain.ReportExecution{
			{Entity: domain.NewEntity(domain.NewID(), tenantID, domain.NewID()), Status: reportingDomain.StatusCompleted, ReportType: "renter_balances"},
			{Entity: domain.NewEntity(domain.NewID(), tenantID, domain.NewID()), Status: reportingDomain.StatusPending, ReportType: "owner_disbursements"},
		},
	}

	svc := newRollupService(store, noopPublisher{}, nil, noopResultWriter{})

	rows, total, err := svc.ListForTenant(context.Background(), tenantID, nil, 1, 20)
	if err != nil {
		t.Fatalf("ListForTenant returned error: %v", err)
	}
	if total != 2 {
		t.Errorf("total: got %d, want 2", total)
	}
	if len(rows) != 2 {
		t.Errorf("rows: got %d, want 2", len(rows))
	}
}

// ---------------------------------------------------------------------------
// Async path: when no aggregator is registered, NATS publish is called
// ---------------------------------------------------------------------------

func TestAgencyRollupService_Submit_AsyncPath(t *testing.T) {
	tenantID := domain.NewID()
	store := &fakeExecStore{inflight: 0}
	pub := &capturePublisher{}

	// Empty aggregator map so the service falls through to the async path.
	svc := newRollupService(store, pub,
		map[reportingDomain.AgencyRollupReportType]RollupAggregator{}, noopResultWriter{})

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:          tenantID,
		SubmittedByUserID: domain.NewID(),
		ReportType:        reportingDomain.RollupTypeRenterBalances,
		Granularity:       reportingDomain.GranularityRollup,
		Format:            "json",
		Params:            &rollupCmds.RenterBalancesParams{Page: 1, PageSize: 50},
	}

	exec, inlined, err := svc.Submit(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if inlined {
		t.Error("expected inlined=false for async path, got true")
	}
	if exec == nil {
		t.Fatal("expected non-nil execution")
	}
	if len(pub.subjects) != 1 {
		t.Fatalf("published messages: got %d, want 1", len(pub.subjects))
	}
	expectedSubjectPrefix := fmt.Sprintf("reporting.agency_rollup.requested.")
	if len(pub.subjects[0]) < len(expectedSubjectPrefix) ||
		pub.subjects[0][:len(expectedSubjectPrefix)] != expectedSubjectPrefix {
		t.Errorf("published subject %q does not start with %q", pub.subjects[0], expectedSubjectPrefix)
	}
}
