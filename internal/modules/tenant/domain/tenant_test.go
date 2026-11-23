package domain

import (
	"testing"
	"time"

	"maagi/internal/shared/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustCreateEmail(email string) domain.Email {
	e, err := domain.NewEmail(email)
	if err != nil {
		panic(err)
	}
	return e
}

func TestNewTenant(t *testing.T) {
	tests := []struct {
		name        string
		tenantName  string
		domain      string
		companyInfo CompanyInfo
		wantErr     bool
		errField    string
	}{
		{
			name:       "valid tenant creation",
			tenantName: "Test Agency",
			domain:     "test-agency",
			companyInfo: CompanyInfo{
				LegalName: "Test Agency Ltd",
				Email:     mustCreateEmail("admin@test-agency.com"),
			},
			wantErr: false,
		},
		{
			name:       "empty name",
			tenantName: "",
			domain:     "test-agency",
			companyInfo: CompanyInfo{
				LegalName: "Test Agency Ltd",
			},
			wantErr:  true,
			errField: "name",
		},
		{
			name:       "empty domain",
			tenantName: "Test Agency",
			domain:     "",
			companyInfo: CompanyInfo{
				LegalName: "Test Agency Ltd",
			},
			wantErr:  false, // Domain is optional per implementation
		},
		{
			name:       "empty legal name",
			tenantName: "Test Agency",
			domain:     "test-agency",
			companyInfo: CompanyInfo{
				LegalName: "",
			},
			wantErr:  true,
			errField: "legal_name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tenant, err := NewTenant(tt.tenantName, tt.domain, tt.companyInfo)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errField != "" {
					validationErr, ok := err.(*domain.ValidationError)
					require.True(t, ok)
					assert.Equal(t, tt.errField, validationErr.Field)
				}
				assert.Nil(t, tenant)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, tenant)

			// CRITICAL: Verify tenant_id = id (self-referential for organizations)
			// This is required for RLS policy to allow INSERT operations
			assert.Equal(t, tenant.ID, tenant.TenantID,
				"Organizations must be self-referential: tenant_id must equal id for RLS policy compliance")
			assert.False(t, tenant.ID.IsEmpty(), "ID must not be empty")
			assert.False(t, tenant.TenantID.IsEmpty(), "TenantID must not be empty")

			// Check basic properties
			assert.Equal(t, tt.tenantName, tenant.Name)
			if tt.domain != "" {
				require.NotNil(t, tenant.Domain)
				assert.Equal(t, tt.domain, *tenant.Domain)
			} else {
				assert.Nil(t, tenant.Domain)
			}
			assert.Equal(t, TenantStatusOnboarding, tenant.Status)
			assert.Equal(t, tt.companyInfo.LegalName, tenant.CompanyInfo.LegalName)

			// Check onboarding state
			assert.Equal(t, OnboardingStageCompanyInfo, tenant.OnboardingState.Stage)
			assert.Contains(t, tenant.OnboardingState.CompletedSteps, "company_info")
			assert.Equal(t, []string{"admin_user", "payment", "configuration"}, tenant.OnboardingState.PendingSteps)
			assert.False(t, tenant.OnboardingState.StartedAt.IsZero())

			// Check default settings
			assert.False(t, tenant.Settings.AllowSelfRegistration)
			assert.Equal(t, "agent", tenant.Settings.DefaultUserRole)
			assert.Contains(t, tenant.Settings.SupportedLanguages, "fr")
			assert.Contains(t, tenant.Settings.SupportedLanguages, "en")

			// Check subscription
			assert.Equal(t, "starter", tenant.Subscription.PlanID)
			assert.Equal(t, "trial", tenant.Subscription.Status)
			assert.True(t, tenant.Subscription.AutoRenew)

			// Check events
			events := tenant.GetEvents()
			assert.Len(t, events, 1)
			createdEvent, ok := events[0].(*TenantCreatedEvent)
			assert.True(t, ok)
			assert.Equal(t, tenant.ID, createdEvent.AggregateID)
			assert.Equal(t, tt.tenantName, createdEvent.TenantName)
			assert.Equal(t, tt.domain, createdEvent.TenantDomain)
		})
	}
}

func TestTenantCompleteOnboardingStep(t *testing.T) {
	// Create a tenant
	tenant, err := NewTenant("Test Agency", "test-agency", CompanyInfo{
		LegalName: "Test Agency Ltd",
	})
	require.NoError(t, err)
	tenant.ClearEvents() // Clear creation event

	t.Run("complete admin_user step", func(t *testing.T) {
		err := tenant.CompleteOnboardingStep("admin_user")
		require.NoError(t, err)

		// Check that step is completed
		assert.Contains(t, tenant.OnboardingState.CompletedSteps, "admin_user")
		assert.NotContains(t, tenant.OnboardingState.PendingSteps, "admin_user")
		assert.Equal(t, OnboardingStageAdminUser, tenant.OnboardingState.Stage)

		// Check event
		events := tenant.GetEvents()
		assert.Len(t, events, 1)
		stepEvent, ok := events[0].(*TenantOnboardingStepCompletedEvent)
		assert.True(t, ok)
		assert.Equal(t, "admin_user", stepEvent.Step)
		assert.Equal(t, string(OnboardingStageAdminUser), stepEvent.CurrentStage)
	})

	t.Run("complete already completed step", func(t *testing.T) {
		err := tenant.CompleteOnboardingStep("admin_user")
		require.Error(t, err)

		businessErr, ok := err.(*domain.BusinessLogicError)
		require.True(t, ok)
		assert.Equal(t, "step_already_completed", businessErr.Code)
	})

	t.Run("complete all remaining steps", func(t *testing.T) {
		tenant.ClearEvents()

		// Complete payment step
		err := tenant.CompleteOnboardingStep("payment")
		require.NoError(t, err)
		assert.Equal(t, OnboardingStagePayment, tenant.OnboardingState.Stage)

		// Complete configuration step
		err = tenant.CompleteOnboardingStep("configuration")
		require.NoError(t, err)
		assert.Equal(t, OnboardingStageCompleted, tenant.OnboardingState.Stage)
		assert.Equal(t, TenantStatusActive, tenant.Status)
		assert.NotNil(t, tenant.OnboardingState.CompletedAt)
		assert.Empty(t, tenant.OnboardingState.PendingSteps)
	})
}

func TestTenantSuspend(t *testing.T) {
	tenant, err := NewTenant("Test Agency", "test-agency", CompanyInfo{
		LegalName: "Test Agency Ltd",
	})
	require.NoError(t, err)
	tenant.Status = TenantStatusActive // Set to active first
	tenant.ClearEvents()

	t.Run("suspend active tenant", func(t *testing.T) {
		reason := "Payment overdue"
		err := tenant.Suspend(reason)
		require.NoError(t, err)

		assert.Equal(t, TenantStatusSuspended, tenant.Status)

		// Check event
		events := tenant.GetEvents()
		assert.Len(t, events, 1)
		suspendEvent, ok := events[0].(*TenantSuspendedEvent)
		assert.True(t, ok)
		assert.Equal(t, reason, suspendEvent.Reason)
		assert.Equal(t, string(TenantStatusActive), suspendEvent.PreviousStatus)
	})

	t.Run("suspend already suspended tenant", func(t *testing.T) {
		err := tenant.Suspend("Already suspended")
		require.Error(t, err)

		businessErr, ok := err.(*domain.BusinessLogicError)
		require.True(t, ok)
		assert.Equal(t, "already_suspended", businessErr.Code)
	})
}

func TestTenantActivate(t *testing.T) {
	tenant, err := NewTenant("Test Agency", "test-agency", CompanyInfo{
		LegalName: "Test Agency Ltd",
	})
	require.NoError(t, err)
	tenant.Status = TenantStatusSuspended // Set to suspended first
	tenant.ClearEvents()

	t.Run("activate suspended tenant", func(t *testing.T) {
		err := tenant.Activate()
		require.NoError(t, err)

		assert.Equal(t, TenantStatusActive, tenant.Status)

		// Check event
		events := tenant.GetEvents()
		assert.Len(t, events, 1)
		activateEvent, ok := events[0].(*TenantActivatedEvent)
		assert.True(t, ok)
		assert.Equal(t, string(TenantStatusSuspended), activateEvent.PreviousStatus)
	})

	t.Run("activate already active tenant", func(t *testing.T) {
		err := tenant.Activate()
		require.Error(t, err)

		businessErr, ok := err.(*domain.BusinessLogicError)
		require.True(t, ok)
		assert.Equal(t, "already_active", businessErr.Code)
	})
}

func TestTenantUpdateSettings(t *testing.T) {
	tenant, err := NewTenant("Test Agency", "test-agency", CompanyInfo{
		LegalName: "Test Agency Ltd",
	})
	require.NoError(t, err)
	tenant.ClearEvents()

	t.Run("valid settings update", func(t *testing.T) {
		newSettings := TenantSettings{
			AllowSelfRegistration: true,
			DefaultUserRole:       "member",
			SupportedLanguages:    []string{"en", "fr", "es"},
			Timezone:              "America/New_York",
			Currency:              "USD",
			MaxUsers:              50,
			Features:              map[string]bool{"property_management": true, "advanced_reporting": true},
		}

		err := tenant.UpdateSettings(newSettings)
		require.NoError(t, err)

		assert.Equal(t, newSettings, tenant.Settings)

		// Check event
		events := tenant.GetEvents()
		assert.Len(t, events, 1)
		settingsEvent, ok := events[0].(*TenantSettingsUpdatedEvent)
		assert.True(t, ok)
		assert.Equal(t, newSettings, settingsEvent.Settings)
	})

	t.Run("invalid settings - zero max users", func(t *testing.T) {
		invalidSettings := TenantSettings{
			MaxUsers: 0,
		}

		err := tenant.UpdateSettings(invalidSettings)
		require.Error(t, err)

		validationErr, ok := err.(*domain.ValidationError)
		require.True(t, ok)
		assert.Equal(t, "max_users", validationErr.Field)
	})
}

func TestTenantUpdateSubscription(t *testing.T) {
	tenant, err := NewTenant("Test Agency", "test-agency", CompanyInfo{
		LegalName: "Test Agency Ltd",
	})
	require.NoError(t, err)
	tenant.ClearEvents()

	t.Run("valid subscription update", func(t *testing.T) {
		newSubscription := Subscription{
			PlanID:        "premium",
			PlanName:      "Premium Plan",
			Status:        "active",
			StartDate:     time.Now(),
			AutoRenew:     true,
			MaxUsers:      100,
			MaxProperties: 500,
		}

		oldPlanID := tenant.Subscription.PlanID
		err := tenant.UpdateSubscription(newSubscription)
		require.NoError(t, err)

		assert.Equal(t, newSubscription, tenant.Subscription)

		// Check event
		events := tenant.GetEvents()
		assert.Len(t, events, 1)
		subscriptionEvent, ok := events[0].(*TenantSubscriptionUpdatedEvent)
		assert.True(t, ok)
		assert.Equal(t, oldPlanID, subscriptionEvent.OldPlanID)
		assert.Equal(t, newSubscription.PlanID, subscriptionEvent.NewPlanID)
	})

	t.Run("invalid subscription - empty plan ID", func(t *testing.T) {
		invalidSubscription := Subscription{
			PlanID: "",
		}

		err := tenant.UpdateSubscription(invalidSubscription)
		require.Error(t, err)

		validationErr, ok := err.(*domain.ValidationError)
		require.True(t, ok)
		assert.Equal(t, "plan_id", validationErr.Field)
	})
}

func TestOnboardingStateJSONSerialization(t *testing.T) {
	state := OnboardingState{
		Stage:          OnboardingStagePayment,
		CompletedSteps: []string{"company_info", "admin_user"},
		PendingSteps:   []string{"payment", "configuration"},
		StartedAt:      time.Now(),
	}

	// Test Value() method
	value, err := state.Value()
	require.NoError(t, err)
	assert.NotEmpty(t, value)

	// Test Scan() method
	var scannedState OnboardingState
	err = scannedState.Scan(value)
	require.NoError(t, err)

	assert.Equal(t, state.Stage, scannedState.Stage)
	assert.Equal(t, state.CompletedSteps, scannedState.CompletedSteps)
	assert.Equal(t, state.PendingSteps, scannedState.PendingSteps)
}

func TestSubscriptionJSONSerialization(t *testing.T) {
	subscription := Subscription{
		PlanID:        "premium",
		PlanName:      "Premium Plan",
		Status:        "active",
		StartDate:     time.Now(),
		AutoRenew:     true,
		MaxUsers:      100,
		MaxProperties: 500,
	}

	// Test Value() method
	value, err := subscription.Value()
	require.NoError(t, err)
	assert.NotEmpty(t, value)

	// Test Scan() method
	var scannedSubscription Subscription
	err = scannedSubscription.Scan(value)
	require.NoError(t, err)

	assert.Equal(t, subscription.PlanID, scannedSubscription.PlanID)
	assert.Equal(t, subscription.PlanName, scannedSubscription.PlanName)
	assert.Equal(t, subscription.Status, scannedSubscription.Status)
	assert.Equal(t, subscription.AutoRenew, scannedSubscription.AutoRenew)
	assert.Equal(t, subscription.MaxUsers, scannedSubscription.MaxUsers)
	assert.Equal(t, subscription.MaxProperties, scannedSubscription.MaxProperties)
}