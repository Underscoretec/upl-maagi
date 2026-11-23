package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// Tenant Domain Events

// TenantCreatedEvent is emitted when a new tenant is created
// Enhanced with admin user data for async user provisioning per proposal
type TenantCreatedEvent struct {
	domain.BaseDomainEvent
	TenantName        string `json:"tenant_name"`
	TenantDomain      string `json:"tenant_domain"`
	AdminEmail        string `json:"admin_email"`
	AdminFirstName    string `json:"admin_first_name,omitempty"`
	AdminLastName     string `json:"admin_last_name,omitempty"`
	PlanType          string `json:"plan_type"`
	Template          string `json:"template"`
	CreatedBy         string `json:"created_by"` // System admin who created tenant
	PreferredLanguage string `json:"preferred_language,omitempty"` // Tenant's preferred language (e.g., "fr", "en")
}

func NewTenantCreatedEvent(tenantID domain.ID, tenantName, tenantDomain, adminEmail string) *TenantCreatedEvent {
	return &TenantCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
		TenantName:   tenantName,
		TenantDomain: tenantDomain,
		AdminEmail:   adminEmail,
		PlanType:     "starter", // Default plan type
		Template:     "real-estate", // Default template
		CreatedBy:    "system", // Default creator
	}
}

// GetPayload returns the event payload with all the tenant creation data
func (e *TenantCreatedEvent) GetPayload() interface{} {
	return map[string]interface{}{
		"tenant_name":        e.TenantName,
		"tenant_domain":      e.TenantDomain,
		"admin_email":        e.AdminEmail,
		"admin_first_name":   e.AdminFirstName,
		"admin_last_name":    e.AdminLastName,
		"plan_type":          e.PlanType,
		"template":           e.Template,
		"created_by":         e.CreatedBy,
		"preferred_language": e.PreferredLanguage,
	}
}

// NewEnhancedTenantCreatedEvent creates a tenant created event with full admin user data
func NewEnhancedTenantCreatedEvent(tenantID domain.ID, tenantName, tenantDomain, adminEmail, adminFirstName, adminLastName, planType, template, createdBy, preferredLanguage string) *TenantCreatedEvent {
	return &TenantCreatedEvent{
		BaseDomainEvent:   domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
		TenantName:        tenantName,
		TenantDomain:      tenantDomain,
		AdminEmail:        adminEmail,
		AdminFirstName:    adminFirstName,
		AdminLastName:     adminLastName,
		PlanType:          planType,
		Template:          template,
		CreatedBy:         createdBy,
		PreferredLanguage: preferredLanguage,
	}
}

// TenantOnboardingStepCompletedEvent is emitted when an onboarding step is completed
type TenantOnboardingStepCompletedEvent struct {
	domain.BaseDomainEvent
	Step         string `json:"step"`
	CurrentStage string `json:"current_stage"`
}

func NewTenantOnboardingStepCompletedEvent(tenantID domain.ID, step, currentStage string) *TenantOnboardingStepCompletedEvent {
	return &TenantOnboardingStepCompletedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("tenant.onboarding.step_completed", tenantID, "tenant", domain.ID{}, tenantID),
		Step:         step,
		CurrentStage: currentStage,
	}
}

// TenantOnboardingCompletedEvent is emitted when tenant onboarding is completed
type TenantOnboardingCompletedEvent struct {
	domain.BaseDomainEvent
	CompletionTime time.Time `json:"completion_time"`
}

func NewTenantOnboardingCompletedEvent(tenantID domain.ID, completionTime time.Time) *TenantOnboardingCompletedEvent {
	return &TenantOnboardingCompletedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("tenant.onboarding.completed", tenantID, "tenant", domain.ID{}, tenantID),
		CompletionTime: completionTime,
	}
}

// TenantSuspendedEvent is emitted when a tenant is suspended
type TenantSuspendedEvent struct {
	domain.BaseDomainEvent
	Reason         string `json:"reason"`
	PreviousStatus string `json:"previous_status"`
}

func NewTenantSuspendedEvent(tenantID domain.ID, reason, previousStatus string) *TenantSuspendedEvent {
	return &TenantSuspendedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("tenant.suspended", tenantID, "tenant", domain.ID{}, tenantID),
		Reason:         reason,
		PreviousStatus: previousStatus,
	}
}

// TenantActivatedEvent is emitted when a tenant is activated
type TenantActivatedEvent struct {
	domain.BaseDomainEvent
	PreviousStatus string `json:"previous_status"`
}

func NewTenantActivatedEvent(tenantID domain.ID, previousStatus string) *TenantActivatedEvent {
	return &TenantActivatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("tenant.activated", tenantID, "tenant", domain.ID{}, tenantID),
		PreviousStatus: previousStatus,
	}
}

// TenantSettingsUpdatedEvent is emitted when tenant settings are updated
type TenantSettingsUpdatedEvent struct {
	domain.BaseDomainEvent
	Settings TenantSettings `json:"settings"`
}

func NewTenantSettingsUpdatedEvent(tenantID domain.ID, settings TenantSettings) *TenantSettingsUpdatedEvent {
	return &TenantSettingsUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("tenant.settings.updated", tenantID, "tenant", domain.ID{}, tenantID),
		Settings: settings,
	}
}

// TenantSubscriptionUpdatedEvent is emitted when tenant subscription is updated
type TenantSubscriptionUpdatedEvent struct {
	domain.BaseDomainEvent
	OldPlanID string `json:"old_plan_id"`
	NewPlanID string `json:"new_plan_id"`
}

func NewTenantSubscriptionUpdatedEvent(tenantID domain.ID, oldPlanID, newPlanID string) *TenantSubscriptionUpdatedEvent {
	return &TenantSubscriptionUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("tenant.subscription.updated", tenantID, "tenant", domain.ID{}, tenantID),
		OldPlanID: oldPlanID,
		NewPlanID: newPlanID,
	}
}

// TenantDeletedEvent is emitted when a tenant is deleted
type TenantDeletedEvent struct {
	domain.BaseDomainEvent
	TenantName string `json:"tenant_name"`
	Reason     string `json:"reason"`
}

func NewTenantDeletedEvent(tenantID domain.ID, tenantName, reason string) *TenantDeletedEvent {
	return &TenantDeletedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("tenant.deleted", tenantID, "tenant", domain.ID{}, tenantID),
		TenantName: tenantName,
		Reason:     reason,
	}
}