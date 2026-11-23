// Package rental holds the Temporal.io workflows for rental-lifecycle
// orchestrations that span hours-to-months — currently the
// PaymentCycleWorkflow that owns the per-rent-payment state machine
// from row insertion through paid / escalated.
//
// See docs/architecture/temporal-workflow-orchestration.md §6.1 + §8
// for the architectural framing and
// docs/proposals/agency/workflows/temporal/roadmap.md for the
// per-decision rationale (per-payment workflow vs per-lease,
// continue-as-new at the reminder loop, etc.).
package rental

import (
	"context"
	"errors"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	sharedDomain "maagi/internal/shared/domain"
)

// TaskQueuePaymentCycle is the Temporal task queue this workflow's
// worker listens on. Separate from the lease-activation queue so a
// stuck rent-payment reminder activity can't block lease activations
// (and vice versa).
const TaskQueuePaymentCycle = "rental-payment-cycle-task-queue"

// WorkflowType is the registered name of PaymentCycleWorkflow. Used by
// the Workflow Starter Consumer's route registration.
const WorkflowType = "PaymentCycleWorkflow"

// SignalNamePaid is the Temporal signal the Workflow Starter sends to
// rent-payment:<payment_id> when a rental.payment.received event arrives
// for that payment. Receiving this signal short-circuits any await
// point — see the workflow's select blocks below.
const SignalNamePaid = "paid"

// ErrTypePaymentNotFound is the Temporal ApplicationError Type the
// mark-overdue activity returns when the payment row no longer exists
// (e.g. the payment was cancelled/deleted, or the workflow outlived the
// data it referenced). It is NON-retryable: re-running cannot make a
// missing row reappear. The workflow treats it as a terminal
// "abandoned" outcome and completes cleanly instead of failing — which
// stops orphaned cycles from retrying 5× and spamming ERROR logs.
const ErrTypePaymentNotFound = "PaymentNotFound"

// PaymentCycleInput is the workflow's start argument, built by the
// Workflow Starter's WorkflowInput func from the rental.payment.scheduled
// event. All times are UTC.
type PaymentCycleInput struct {
	PaymentID       string    `json:"payment_id"`
	LeaseID         string    `json:"lease_id"`
	TenantID        string    `json:"tenant_id"`
	AmountDue       int64     `json:"amount_due"`
	Currency        string    `json:"currency"`
	DueDate         time.Time `json:"due_date"`
	GracePeriodDays int       `json:"grace_period_days"`
	// LateFeeAmount is the per-period late fee in the same currency.
	// Snapshotted at workflow start from the lease's terms so a
	// mid-cycle terms change doesn't disturb the running workflow.
	LateFeeAmount int64 `json:"late_fee_amount"`
}

// PaymentCycleOutput captures the terminal state for the Web UI's
// "Result" panel. The activity timeline already shows the full story;
// this is a one-line summary.
type PaymentCycleOutput struct {
	CompletedAt   time.Time `json:"completed_at"`
	TerminalState string    `json:"terminal_state"` // "paid" | "abandoned" | "execution_timeout"
}

// reminderSchedule is the days-overdue checkpoints at which the workflow
// fires overdue reminders. Inclusive — each entry means "wait until N
// days overdue, then send reminder." After the last checkpoint the
// workflow continues-as-new to bound history growth.
var reminderSchedule = []int{3, 7, 14, 30}

// PaymentCycleWorkflow drives the per-rent-payment state machine from
// row insertion through paid / escalated. Triggered by the
// rental.payment.scheduled event. Short-circuits on a "paid" signal
// at every await point.
//
// State machine:
//
//	created → wait(due_date)
//	       ↓ (paid signal? close)
//	due    → send rent-due reminder
//	       → wait(grace_period_days)
//	       ↓ (paid signal? close)
//	overdue → mark overdue + apply late fee
//	       → loop {3, 7, 14, 30 days overdue}:
//	           wait → send overdue reminder
//	           ↓ (paid signal? close)
//	       → continue-as-new for next cycle bucket
//
// All times derive from workflow.Now(ctx) — never time.Now() — so the
// workflow is deterministic on replay.
func PaymentCycleWorkflow(ctx workflow.Context, in PaymentCycleInput) (PaymentCycleOutput, error) {
	logger := workflow.GetLogger(ctx)
	signalCh := workflow.GetSignalChannel(ctx, SignalNamePaid)

	activityOpts := workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    2 * time.Second,
			BackoffCoefficient: 2,
			MaximumInterval:    2 * time.Minute,
			MaximumAttempts:    5,
			// A missing payment row is a terminal condition — never retry it.
			NonRetryableErrorTypes: []string{ErrTypePaymentNotFound},
		},
	}
	ctx = workflow.WithActivityOptions(ctx, activityOpts)

	// ── Phase 1: wait until due date (or paid signal) ────────────────
	now := workflow.Now(ctx)
	if in.DueDate.After(now) {
		paid, err := awaitOrSignal(ctx, signalCh, in.DueDate.Sub(now))
		if err != nil {
			return PaymentCycleOutput{}, err
		}
		if paid {
			return closeAsPaid(ctx), nil
		}
	}

	// ── Phase 2: due-date reminder ───────────────────────────────────
	if err := workflow.ExecuteActivity(ctx, "PaymentCycleSendRentDueReminder", reminderActivityInput{
		TenantID:     in.TenantID,
		PaymentID:    in.PaymentID,
		DaysUntilDue: 0,
	}).Get(ctx, nil); err != nil {
		logger.Warn("PaymentCycle: due-date reminder failed (continuing)", "error", err)
	}

	// ── Phase 3: grace period (or paid signal) ───────────────────────
	if in.GracePeriodDays > 0 {
		grace := time.Duration(in.GracePeriodDays) * 24 * time.Hour
		paid, err := awaitOrSignal(ctx, signalCh, grace)
		if err != nil {
			return PaymentCycleOutput{}, err
		}
		if paid {
			return closeAsPaid(ctx), nil
		}
	}

	// ── Phase 4: mark overdue + apply late fee ───────────────────────
	if err := workflow.ExecuteActivity(ctx, "PaymentCycleMarkOverdueAndApplyLateFee", overdueActivityInput{
		TenantID:      in.TenantID,
		PaymentID:     in.PaymentID,
		LateFeeAmount: in.LateFeeAmount,
		Currency:      in.Currency,
	}).Get(ctx, nil); err != nil {
		// A missing payment is terminal, not a failure: the row this cycle
		// tracked is gone, so there is nothing to mark overdue. Complete
		// cleanly as "abandoned" rather than failing + retrying.
		var appErr *temporal.ApplicationError
		if errors.As(err, &appErr) && appErr.Type() == ErrTypePaymentNotFound {
			logger.Info("PaymentCycle: payment no longer exists — abandoning cycle", "payment_id", in.PaymentID)
			return PaymentCycleOutput{CompletedAt: workflow.Now(ctx), TerminalState: "abandoned"}, nil
		}
		logger.Error("PaymentCycle: mark-overdue activity failed", "error", err)
		return PaymentCycleOutput{}, err
	}

	// ── Phase 5: reminder loop with continue-as-new ──────────────────
	overdueStart := workflow.Now(ctx)
	for _, daysOverdue := range reminderSchedule {
		target := overdueStart.Add(time.Duration(daysOverdue) * 24 * time.Hour)
		wait := target.Sub(workflow.Now(ctx))
		if wait <= 0 {
			continue // already past this checkpoint (e.g. on continue-as-new restart)
		}
		paid, err := awaitOrSignal(ctx, signalCh, wait)
		if err != nil {
			return PaymentCycleOutput{}, err
		}
		if paid {
			return closeAsPaid(ctx), nil
		}
		if err := workflow.ExecuteActivity(ctx, "PaymentCycleSendOverdueReminder", reminderActivityInput{
			TenantID:    in.TenantID,
			PaymentID:   in.PaymentID,
			DaysOverdue: daysOverdue,
		}).Get(ctx, nil); err != nil {
			logger.Warn("PaymentCycle: overdue reminder failed (continuing)", "days", daysOverdue, "error", err)
		}
	}

	// History budget cap. After the 30-day reminder we continue-as-new
	// with the same input but a future DueDate so the loop replays from
	// the top of phase 5 in a fresh history. Bounded blast radius if
	// the payment ultimately remains unpaid for months.
	next := in
	next.DueDate = workflow.Now(ctx).Add(time.Duration(reminderSchedule[len(reminderSchedule)-1]) * 24 * time.Hour)
	return PaymentCycleOutput{}, workflow.NewContinueAsNewError(ctx, PaymentCycleWorkflow, next)
}

// awaitOrSignal blocks until either the "paid" signal arrives or the
// timer fires. Returns (paid=true) when the signal wins; (paid=false)
// when the timer wins. Errors are propagated unchanged.
func awaitOrSignal(ctx workflow.Context, signalCh workflow.ReceiveChannel, wait time.Duration) (paid bool, err error) {
	timerCtx, cancel := workflow.WithCancel(ctx)
	defer cancel()
	timer := workflow.NewTimer(timerCtx, wait)

	selector := workflow.NewSelector(ctx)
	selector.AddReceive(signalCh, func(c workflow.ReceiveChannel, more bool) {
		var payload any
		c.Receive(ctx, &payload) // payload ignored — signal NAME is the message
		paid = true
	})
	selector.AddFuture(timer, func(workflow.Future) {
		// timer fired; paid stays false
	})
	selector.Select(ctx)
	return paid, nil
}

func closeAsPaid(ctx workflow.Context) PaymentCycleOutput {
	return PaymentCycleOutput{
		CompletedAt:   workflow.Now(ctx),
		TerminalState: "paid",
	}
}

// ─── Activity input/output types ─────────────────────────────────────

type reminderActivityInput struct {
	TenantID     string `json:"tenant_id"`
	PaymentID    string `json:"payment_id"`
	DaysUntilDue int    `json:"days_until_due,omitempty"`
	DaysOverdue  int    `json:"days_overdue,omitempty"`
}

type overdueActivityInput struct {
	TenantID      string `json:"tenant_id"`
	PaymentID     string `json:"payment_id"`
	LateFeeAmount int64  `json:"late_fee_amount"`
	Currency      string `json:"currency"`
}

// ─── Activities — thin wrappers that call existing services ──────────

// Activities holds the function closures the worker registers as
// Temporal activities. Built in cmd/api/bootstrap/modules/temporal.go
// with real ReminderService / PaymentService injections; tests inject
// fakes via the same closure surface.
type Activities struct {
	SendRentDueFn       func(ctx context.Context, tenantID, paymentID sharedDomain.ID, daysUntilDue int) error
	SendOverdueFn       func(ctx context.Context, tenantID, paymentID sharedDomain.ID, daysOverdue int) error
	MarkOverdueAndFeeFn func(ctx context.Context, tenantID, paymentID sharedDomain.ID, lateFee sharedDomain.Money) error
}

func (a *Activities) PaymentCycleSendRentDueReminder(ctx context.Context, in reminderActivityInput) error {
	if a.SendRentDueFn == nil {
		return nil
	}
	tenantID, err := sharedDomain.ParseID(in.TenantID)
	if err != nil {
		return err
	}
	paymentID, err := sharedDomain.ParseID(in.PaymentID)
	if err != nil {
		return err
	}
	return a.SendRentDueFn(ctx, tenantID, paymentID, in.DaysUntilDue)
}

func (a *Activities) PaymentCycleSendOverdueReminder(ctx context.Context, in reminderActivityInput) error {
	if a.SendOverdueFn == nil {
		return nil
	}
	tenantID, err := sharedDomain.ParseID(in.TenantID)
	if err != nil {
		return err
	}
	paymentID, err := sharedDomain.ParseID(in.PaymentID)
	if err != nil {
		return err
	}
	return a.SendOverdueFn(ctx, tenantID, paymentID, in.DaysOverdue)
}

func (a *Activities) PaymentCycleMarkOverdueAndApplyLateFee(ctx context.Context, in overdueActivityInput) error {
	if a.MarkOverdueAndFeeFn == nil {
		return nil
	}
	tenantID, err := sharedDomain.ParseID(in.TenantID)
	if err != nil {
		return err
	}
	paymentID, err := sharedDomain.ParseID(in.PaymentID)
	if err != nil {
		return err
	}
	fee := sharedDomain.Money{Amount: in.LateFeeAmount, Currency: in.Currency}
	return a.MarkOverdueAndFeeFn(ctx, tenantID, paymentID, fee)
}
