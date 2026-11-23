package services

import (
	"context"

	"maagi/internal/shared/domain"
)

// SignInTenantActivator activates an agency still in onboarding once one of
// its users signs in: someone with access has proven it, so the agency is no
// longer pending. This also heals agencies whose owner activated before the
// activation itself moved the agency out of onboarding. Implemented across
// modules (tenant status cache + tenant service); suspended or inactive
// agencies are never touched.
type SignInTenantActivator interface {
	ActivateIfOnboarding(ctx context.Context, tenantID domain.ID) (bool, error)
}

// SetSignInTenantActivator wires the activation on sign-in (nil-safe).
func (s *AuthenticationService) SetSignInTenantActivator(a SignInTenantActivator) {
	s.signInTenantActivator = a
}

// activateOnboardingTenant is called after every successful sign-in.
// Best-effort: it never fails the sign-in.
func (s *AuthenticationService) activateOnboardingTenant(ctx context.Context, tenantID domain.ID) {
	if s == nil || s.signInTenantActivator == nil || tenantID.IsEmpty() {
		return
	}
	activated, err := s.signInTenantActivator.ActivateIfOnboarding(ctx, tenantID)
	if err != nil {
		s.logger.Error("Failed to activate an onboarding agency on sign-in",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return
	}
	if activated {
		s.logger.Info("Agency activated on its first sign-in",
			domain.Field{Key: "tenant_id", Value: tenantID.String()})
	}
}
