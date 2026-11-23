package services

import (
	"context"
	"errors"
	"testing"

	"maagi/internal/shared/domain"
	sharedLogger "maagi/internal/shared/infrastructure/logger"
)

type stubSignInActivator struct {
	calls []domain.ID
	err   error
}

func (s *stubSignInActivator) ActivateIfOnboarding(_ context.Context, id domain.ID) (bool, error) {
	s.calls = append(s.calls, id)
	return s.err == nil, s.err
}

func TestActivateOnboardingTenant_BestEffort(t *testing.T) {
	svc := &AuthenticationService{logger: sharedLogger.NewTestDomainLogger()}
	svc.activateOnboardingTenant(context.Background(), domain.NewID()) // not wired: no-op

	stub := &stubSignInActivator{}
	svc.SetSignInTenantActivator(stub)
	tid := domain.NewID()
	svc.activateOnboardingTenant(context.Background(), tid)
	svc.activateOnboardingTenant(context.Background(), domain.ID{}) // no tenant: skipped
	if len(stub.calls) != 1 || stub.calls[0] != tid {
		t.Fatalf("calls = %v", stub.calls)
	}

	stub.err = errors.New("tenant store down")
	svc.activateOnboardingTenant(context.Background(), tid) // must not panic or fail the sign-in
	var nilSvc *AuthenticationService
	nilSvc.activateOnboardingTenant(context.Background(), tid)
}
