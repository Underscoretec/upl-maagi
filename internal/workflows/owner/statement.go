// Package owner holds the Temporal.io workflows for owner-side
// orchestrations — currently the monthly StatementWorkflow that fans
// out per-owner statement generation. See
// docs/architecture/temporal-workflow-orchestration.md §6.2 + §8 for
// the architectural framing.
package owner

import (
	"context"
	"fmt"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	sharedDomain "maagi/internal/shared/domain"
)

// TaskQueueStatement is the Temporal task queue this workflow's worker
// listens on. Separate from lease-activation + payment-cycle queues so
// a stuck statement generation can't block other workflow traffic.
const TaskQueueStatement = "owner-statement-task-queue"

// WorkflowType is the registered name of StatementWorkflow. Used by the
// per-tenant Temporal Schedule registration in bootstrap.
const WorkflowType = "StatementWorkflow"

// ScheduleIDPrefix is the prefix for per-tenant Schedule IDs:
// "statement-cycle:<tenant_id>". The bootstrap reconciler iterates
// active tenants and ensures one Schedule per tenant exists at every
// API startup.
const ScheduleIDPrefix = "statement-cycle:"

// StatementInput is the workflow's argument, built by the per-tenant
// Schedule registration. PeriodStart/End frame the billing period
// (typically last month: 1st 00:00 → end-of-month 23:59).
type StatementInput struct {
	TenantID    string    `json:"tenant_id"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
	// TriggeredBy is the actor ID for the audit trail. For Schedule
	// triggers this is the system user (zero UUID). For manual fires
	// it's the operator.
	TriggeredBy string `json:"triggered_by"`
}

// StatementOutput is the workflow's terminal result — counts for the
// Web UI's Result panel.
type StatementOutput struct {
	CompletedAt     time.Time `json:"completed_at"`
	OwnersAttempted int       `json:"owners_attempted"`
	OwnersSucceeded int       `json:"owners_succeeded"`
	OwnersFailed    int       `json:"owners_failed"`
}

// StatementWorkflow fans out per-owner statement generation for a
// tenant. One step (fetch active owners) followed by an unordered loop
// (generate statement per owner) with per-owner retry policy.
//
// Failure model: a single owner's statement failure does NOT abort the
// whole workflow; the loop logs + continues, and the final output
// reports succeeded/failed counts. The corresponding alert (if any
// failures) is the operator's signal to investigate.
//
// Determinism: all clocks via workflow.Now(ctx); no time.Now() in the
// workflow body.
func StatementWorkflow(ctx workflow.Context, in StatementInput) (StatementOutput, error) {
	logger := workflow.GetLogger(ctx)

	activityOpts := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Minute,
		// ScheduleToStartTimeout is unbounded here — we don't want a
		// transient worker outage to fail a monthly statement run.
		// Temporal's task is durable; if the worker comes back the
		// activity will be picked up.
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    5 * time.Second,
			BackoffCoefficient: 2,
			MaximumInterval:    1 * time.Minute,
			MaximumAttempts:    3,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, activityOpts)

	// ── Phase 1: fetch active owners for the tenant ───────────────────
	var ownersOut listOwnersOutput
	if err := workflow.ExecuteActivity(ctx, "StatementListActiveOwners", listOwnersInput{
		TenantID: in.TenantID,
	}).Get(ctx, &ownersOut); err != nil {
		return StatementOutput{}, fmt.Errorf("list active owners: %w", err)
	}

	// ── Phase 2: per-owner generate statement (sequential — pilot scale) ─
	//
	// At KCRA scale (~50 owners per tenant), sequential is fine and keeps
	// the workflow history simple. If a tenant grows past ~500 owners
	// we'll batch into child workflows.
	succeeded := 0
	failed := 0
	for _, ownerID := range ownersOut.OwnerIDs {
		err := workflow.ExecuteActivity(ctx, "StatementGenerateForOwner", generateStatementInput{
			TenantID:    in.TenantID,
			OwnerID:     ownerID,
			PeriodStart: in.PeriodStart,
			PeriodEnd:   in.PeriodEnd,
			TriggeredBy: in.TriggeredBy,
		}).Get(ctx, nil)
		if err != nil {
			logger.Warn("Statement: generate failed for owner (continuing)",
				"owner_id", ownerID, "error", err)
			failed++
			continue
		}
		succeeded++
	}

	return StatementOutput{
		CompletedAt:     workflow.Now(ctx),
		OwnersAttempted: len(ownersOut.OwnerIDs),
		OwnersSucceeded: succeeded,
		OwnersFailed:    failed,
	}, nil
}

// ─── Activity input/output types ─────────────────────────────────────

type listOwnersInput struct {
	TenantID string `json:"tenant_id"`
}

type listOwnersOutput struct {
	OwnerIDs []string `json:"owner_ids"`
}

type generateStatementInput struct {
	TenantID    string    `json:"tenant_id"`
	OwnerID     string    `json:"owner_id"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
	TriggeredBy string    `json:"triggered_by"`
}

// ─── Activities — thin closures into the existing services ──────────

// Activities holds the function hooks the worker registers. The
// bootstrap module wires real OwnerRepository + OwnerStatementService
// implementations; tests inject fakes.
type Activities struct {
	ListActiveOwnersFn  func(ctx context.Context, tenantID sharedDomain.ID) ([]sharedDomain.ID, error)
	GenerateStatementFn func(ctx context.Context, tenantID, ownerID sharedDomain.ID, periodStart, periodEnd time.Time, triggeredBy sharedDomain.ID) error
}

func (a *Activities) StatementListActiveOwners(ctx context.Context, in listOwnersInput) (listOwnersOutput, error) {
	if a.ListActiveOwnersFn == nil {
		return listOwnersOutput{}, nil
	}
	tenantID, err := sharedDomain.ParseID(in.TenantID)
	if err != nil {
		return listOwnersOutput{}, err
	}
	ids, err := a.ListActiveOwnersFn(ctx, tenantID)
	if err != nil {
		return listOwnersOutput{}, err
	}
	out := listOwnersOutput{OwnerIDs: make([]string, len(ids))}
	for i, id := range ids {
		out.OwnerIDs[i] = id.String()
	}
	return out, nil
}

func (a *Activities) StatementGenerateForOwner(ctx context.Context, in generateStatementInput) error {
	if a.GenerateStatementFn == nil {
		return nil
	}
	tenantID, err := sharedDomain.ParseID(in.TenantID)
	if err != nil {
		return err
	}
	ownerID, err := sharedDomain.ParseID(in.OwnerID)
	if err != nil {
		return err
	}
	triggeredBy, _ := sharedDomain.ParseID(in.TriggeredBy) // zero UUID is fine for Schedule triggers
	return a.GenerateStatementFn(ctx, tenantID, ownerID, in.PeriodStart, in.PeriodEnd, triggeredBy)
}
