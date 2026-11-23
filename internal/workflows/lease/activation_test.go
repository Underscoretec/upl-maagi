package lease

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"

	"maagi/internal/shared/domain"
)

// ActivationWorkflowTestSuite uses Temporal's in-memory test environment
// to exercise the workflow without standing up a real Temporal cluster.
// Activities are mocked via env.OnActivity(...). Tests run in milliseconds.
type ActivationWorkflowTestSuite struct {
	testsuite.WorkflowTestSuite
	env *testsuite.TestWorkflowEnvironment
}

func (s *ActivationWorkflowTestSuite) newEnv(t *testing.T) {
	s.env = s.NewTestWorkflowEnvironment()
	// Register a stub activities struct so the test env knows the
	// activity names. The actual call behaviour is provided per-test
	// via env.OnActivity(...).
	s.env.RegisterActivity(&ActivationActivities{})
}

func validInput() ActivationInput {
	tenantID := domain.NewID()
	leaseID := domain.NewID()
	return ActivationInput{
		LeaseID:          leaseID.String(),
		TenantID:         tenantID.String(),
		PropertyID:       domain.NewID().String(),
		ActivatedBy:      domain.NewID().String(),
		ActivatedAt:      time.Now().UTC(),
		UnitID:           domain.NewID().String(),
		RenterIDs:        []string{domain.NewID().String(), domain.NewID().String()},
		SendPortalInvite: true,
	}
}

func TestActivationWorkflow_HappyPath(t *testing.T) {
	s := &ActivationWorkflowTestSuite{}
	s.newEnv(t)
	in := validInput()

	s.env.OnActivity("EnsurePaymentScheduleGenerated", mock.Anything, mock.Anything).
		Return(EnsureScheduleOutput{Existed: true}, nil)
	s.env.OnActivity("VerifyFirstPaymentCollected", mock.Anything, mock.Anything).
		Return(VerifyFirstPaymentOutput{Collected: true}, nil)
	s.env.OnActivity("SendPortalInvite", mock.Anything, mock.Anything).
		Return(SendPortalInviteOutput{Sent: len(in.RenterIDs)}, nil)
	s.env.OnActivity("UpdateRenterStatus", mock.Anything, mock.Anything).
		Return(UpdateRenterStatusOutput{Updated: len(in.RenterIDs)}, nil)
	s.env.OnActivity("NotifyActivationComplete", mock.Anything, mock.Anything).
		Return(NotifyOutput{Delivered: true}, nil)

	s.env.ExecuteWorkflow(ActivationWorkflow, in)

	require.True(t, s.env.IsWorkflowCompleted())
	require.NoError(t, s.env.GetWorkflowError())

	var out ActivationOutput
	require.NoError(t, s.env.GetWorkflowResult(&out))
	assert.True(t, out.ScheduleEnsured)
	assert.Equal(t, len(in.RenterIDs), out.PortalInvitesSent)
	assert.Equal(t, len(in.RenterIDs), out.RenterStatusUpdated)
	assert.True(t, out.NotificationDelivered)
}

func TestActivationWorkflow_GateRejectedFailsWorkflow(t *testing.T) {
	s := &ActivationWorkflowTestSuite{}
	s.newEnv(t)

	s.env.OnActivity("EnsurePaymentScheduleGenerated", mock.Anything, mock.Anything).
		Return(EnsureScheduleOutput{Existed: true}, nil)
	s.env.OnActivity("VerifyFirstPaymentCollected", mock.Anything, mock.Anything).
		Return(VerifyFirstPaymentOutput{Collected: false, Reason: "status=pending"}, nil)

	s.env.ExecuteWorkflow(ActivationWorkflow, validInput())

	require.True(t, s.env.IsWorkflowCompleted())
	err := s.env.GetWorkflowError()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "first payment not collected")
}

func TestActivationWorkflow_NonBlockingNotifyFailureStillCompletes(t *testing.T) {
	s := &ActivationWorkflowTestSuite{}
	s.newEnv(t)
	in := validInput()

	s.env.OnActivity("EnsurePaymentScheduleGenerated", mock.Anything, mock.Anything).
		Return(EnsureScheduleOutput{Existed: true}, nil)
	s.env.OnActivity("VerifyFirstPaymentCollected", mock.Anything, mock.Anything).
		Return(VerifyFirstPaymentOutput{Collected: true}, nil)
	s.env.OnActivity("SendPortalInvite", mock.Anything, mock.Anything).
		Return(SendPortalInviteOutput{Sent: 1}, nil)
	s.env.OnActivity("UpdateRenterStatus", mock.Anything, mock.Anything).
		Return(UpdateRenterStatusOutput{Updated: 1}, nil)
	// NotifyActivationComplete fails permanently — workflow must still complete.
	s.env.OnActivity("NotifyActivationComplete", mock.Anything, mock.Anything).
		Return(NotifyOutput{}, errors.New("smtp unavailable"))

	s.env.ExecuteWorkflow(ActivationWorkflow, in)

	require.True(t, s.env.IsWorkflowCompleted())
	require.NoError(t, s.env.GetWorkflowError(), "non-blocking step failure must not fail the workflow")

	var out ActivationOutput
	require.NoError(t, s.env.GetWorkflowResult(&out))
	assert.False(t, out.NotificationDelivered, "NotificationDelivered must be false when the notify activity errored")
}

func TestActivationWorkflow_NoRenterIDsSkipsRenterActivities(t *testing.T) {
	s := &ActivationWorkflowTestSuite{}
	s.newEnv(t)
	in := validInput()
	in.RenterIDs = nil
	in.SendPortalInvite = false

	s.env.OnActivity("EnsurePaymentScheduleGenerated", mock.Anything, mock.Anything).
		Return(EnsureScheduleOutput{Existed: true}, nil)
	s.env.OnActivity("VerifyFirstPaymentCollected", mock.Anything, mock.Anything).
		Return(VerifyFirstPaymentOutput{Collected: true}, nil)
	s.env.OnActivity("NotifyActivationComplete", mock.Anything, mock.Anything).
		Return(NotifyOutput{Delivered: true}, nil)
	// SendPortalInvite + UpdateRenterStatus deliberately NOT registered —
	// if the workflow called them anyway the env would error.

	s.env.ExecuteWorkflow(ActivationWorkflow, in)

	require.True(t, s.env.IsWorkflowCompleted())
	require.NoError(t, s.env.GetWorkflowError())

	var out ActivationOutput
	require.NoError(t, s.env.GetWorkflowResult(&out))
	assert.Equal(t, 0, out.PortalInvitesSent)
	assert.Equal(t, 0, out.RenterStatusUpdated)
}

func TestActivationWorkflow_RetriesActivityThenSucceeds(t *testing.T) {
	s := &ActivationWorkflowTestSuite{}
	s.newEnv(t)
	in := validInput()

	// Activity fails twice (transient), succeeds on the third call.
	calls := 0
	s.env.OnActivity("EnsurePaymentScheduleGenerated", mock.Anything, mock.Anything).
		Return(func(ctx context.Context, _ EnsureScheduleInput) (EnsureScheduleOutput, error) {
			calls++
			if calls < 3 {
				return EnsureScheduleOutput{}, errors.New("transient db hiccup")
			}
			return EnsureScheduleOutput{Existed: true}, nil
		})
	s.env.OnActivity("VerifyFirstPaymentCollected", mock.Anything, mock.Anything).
		Return(VerifyFirstPaymentOutput{Collected: true}, nil)
	s.env.OnActivity("SendPortalInvite", mock.Anything, mock.Anything).
		Return(SendPortalInviteOutput{Sent: len(in.RenterIDs)}, nil)
	s.env.OnActivity("UpdateRenterStatus", mock.Anything, mock.Anything).
		Return(UpdateRenterStatusOutput{Updated: len(in.RenterIDs)}, nil)
	s.env.OnActivity("NotifyActivationComplete", mock.Anything, mock.Anything).
		Return(NotifyOutput{Delivered: true}, nil)

	s.env.ExecuteWorkflow(ActivationWorkflow, in)

	require.True(t, s.env.IsWorkflowCompleted())
	require.NoError(t, s.env.GetWorkflowError())
	assert.Equal(t, 3, calls, "activity must have been retried 2 times before succeeding")
}
