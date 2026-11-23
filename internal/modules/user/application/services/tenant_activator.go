package services

import (
	"context"

	"maagi/internal/shared/domain"
)

// TenantActivator moves a new agency out of onboarding once its owner has
// access: after the owner activates their account with the emailed code, or
// right away when the owner is auto-approved (wizard signup, email already
// proven by the magic link). Implemented across modules by the tenant service;
// an agency that is already active, suspended or inactive is left as it is.
type TenantActivator interface {
	ActivateIfOnboarding(ctx context.Context, tenantID domain.ID) (activated bool, err error)
}

// SetTenantActivator wires the tenant activation port (nil-safe: without it the
// agency stays in onboarding until a platform admin activates it).
func (s *UserProvisioningService) SetTenantActivator(a TenantActivator) {
	s.tenantActivator = a
}

// activateTenant activates the owner's agency. Best-effort: the owner's own
// activation is already saved, so a failure here is logged as an error (the
// platform admin can still activate the agency) and never undoes it.
func (s *UserProvisioningService) activateTenant(ctx context.Context, tenantID domain.ID, reason string) {
	if s.tenantActivator == nil {
		return
	}
	activated, err := s.tenantActivator.ActivateIfOnboarding(ctx, tenantID)
	if err != nil {
		s.logger.Error("Failed to activate the agency after its owner got access",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "reason", Value: reason},
			domain.Field{Key: "error", Value: err.Error()})
		return
	}
	if activated {
		s.logger.Info("Agency activated: its owner has access",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "reason", Value: reason})
	}
}
