package rental

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"

	sharedDomain "maagi/internal/shared/domain"
)

// stubActs returns activity hooks that count invocations and never error.
func stubActs() (*Activities, *int32, *int32, *int32) {
	var rentDue, overdueRem, markOverdue int32
	return &Activities{
		SendRentDueFn: func(ctx context.Context, tenantID, paymentID sharedDomain.ID, days int) error {
			atomic.AddInt32(&rentDue, 1)
			return nil
		},
		SendOverdueFn: func(ctx context.Context, tenantID, paymentID sharedDomain.ID, days int) error {
			atomic.AddInt32(&overdueRem, 1)
			return nil
		},
		MarkOverdueAndFeeFn: func(ctx context.Context, tenantID, paymentID sharedDomain.ID, fee sharedDomain.Money) error {
			atomic.AddInt32(&markOverdue, 1)
			return nil
		},
	}, &rentDue, &overdueRem, &markOverdue
}

func newWorkflowEnv(t *testing.T, acts *Activities) *testsuite.TestWorkflowEnvironment {
	t.Helper()
	var suite testsuite.WorkflowTestSuite
	env := suite.NewTestWorkflowEnvironment()
	env.RegisterActivity(acts.PaymentCycleSendRentDueReminder)
	env.RegisterActivity(acts.PaymentCycleSendOverdueReminder)
	env.RegisterActivity(acts.PaymentCycleMarkOverdueAndApplyLateFee)
	return env
}

func newInput() PaymentCycleInput {
	return PaymentCycleInput{
		PaymentID:       sharedDomain.NewID().String(),
		LeaseID:         sharedDomain.NewID().String(),
		TenantID:        sharedDomain.NewID().String(),
		AmountDue:       500000,
		Currency:        "XOF",
		DueDate:         time.Now().Add(24 * time.Hour), // 1 day out
		GracePeriodDays: 5,
		LateFeeAmount:   25000,
	}
}

// TestPaymentCycleWorkflow_PaidBeforeDueDate — signal arrives during
// the "wait until due date" phase. Workflow closes immediately as paid;
// no reminder activities run; no overdue path executes.
func TestPaymentCycleWorkflow_PaidBeforeDueDate(t *testing.T) {
	acts, rentDue, overdueRem, markOverdue := stubActs()
	env := newWorkflowEnv(t, acts)

	// Schedule the signal to fire 1 hour into the workflow's life,
	// well before the 24h DueDate timer.
	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(SignalNamePaid, nil)
	}, 1*time.Hour)

	env.ExecuteWorkflow(PaymentCycleWorkflow, newInput())

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var out PaymentCycleOutput
	require.NoError(t, env.GetWorkflowResult(&out))
	assert.Equal(t, "paid", out.TerminalState)

	assert.Equal(t, int32(0), atomic.LoadInt32(rentDue), "no due-date reminder when paid before due")
	assert.Equal(t, int32(0), atomic.LoadInt32(overdueRem), "no overdue reminders when paid before due")
	assert.Equal(t, int32(0), atomic.LoadInt32(markOverdue), "no overdue marking when paid before due")
}

// TestPaymentCycleWorkflow_PaidDuringGracePeriod — workflow makes it
// past the due date, sends the due-date reminder, then receives the
// "paid" signal during the grace-period wait. No overdue marking; no
// overdue reminders.
func TestPaymentCycleWorkflow_PaidDuringGracePeriod(t *testing.T) {
	acts, rentDue, overdueRem, markOverdue := stubActs()
	env := newWorkflowEnv(t, acts)

	in := newInput() // DueDate = 24h out, grace = 5 days
	// Signal: DueDate + 2 days (well within the 5-day grace period).
	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(SignalNamePaid, nil)
	}, 24*time.Hour+2*24*time.Hour)

	env.ExecuteWorkflow(PaymentCycleWorkflow, in)

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var out PaymentCycleOutput
	require.NoError(t, env.GetWorkflowResult(&out))
	assert.Equal(t, "paid", out.TerminalState)

	assert.Equal(t, int32(1), atomic.LoadInt32(rentDue), "due-date reminder fires when we pass the due date")
	assert.Equal(t, int32(0), atomic.LoadInt32(overdueRem))
	assert.Equal(t, int32(0), atomic.LoadInt32(markOverdue))
}

// TestPaymentCycleWorkflow_OverdueAndPaidDuringReminderLoop — workflow
// goes past grace, marks overdue, fires the first overdue reminder at
// day 3, then "paid" arrives before day 7. Asserts mark-overdue ran
// exactly once and reminder count reflects the timing.
func TestPaymentCycleWorkflow_OverdueAndPaidDuringReminderLoop(t *testing.T) {
	acts, rentDue, overdueRem, markOverdue := stubActs()
	env := newWorkflowEnv(t, acts)

	in := newInput() // DueDate = 24h out, grace = 5 days, reminders at 3/7/14/30
	// Signal: DueDate + grace + 5 days (between the 3-day and 7-day reminders)
	signalAt := 24*time.Hour + 5*24*time.Hour + 5*24*time.Hour
	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(SignalNamePaid, nil)
	}, signalAt)

	env.ExecuteWorkflow(PaymentCycleWorkflow, in)

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var out PaymentCycleOutput
	require.NoError(t, env.GetWorkflowResult(&out))
	assert.Equal(t, "paid", out.TerminalState)

	assert.Equal(t, int32(1), atomic.LoadInt32(rentDue))
	assert.Equal(t, int32(1), atomic.LoadInt32(markOverdue), "mark-overdue runs exactly once at grace expiry")
	assert.Equal(t, int32(1), atomic.LoadInt32(overdueRem),
		"only the 3-day reminder fires before the day-5 paid signal arrives")
}
