package main

import (
	"context"
	"testing"

	"maagi/internal/shared/domain"
)

type fixedStatus string

func (f fixedStatus) GetStatus(context.Context, string) (string, error) { return string(f), nil }

type countingTenants struct{ calls int }

func (c *countingTenants) ActivateIfOnboarding(context.Context, domain.ID) (bool, error) {
	c.calls++
	return true, nil
}

// Sign-in only reaches the tenant service when the cached status says the
// agency is still onboarding.
func TestSignInTenantActivatorAdapter_OnlyForOnboardingAgencies(t *testing.T) {
	for status, wantCalls := range map[string]int{"onboarding": 1, "active": 0, "suspended": 0, "inactive": 0} {
		tenants := &countingTenants{}
		a := signInTenantActivatorAdapter{status: fixedStatus(status), activator: tenantActivatorAdapter{tenants: tenants}}
		activated, err := a.ActivateIfOnboarding(context.Background(), domain.NewID())
		if err != nil || tenants.calls != wantCalls || activated != (wantCalls == 1) {
			t.Errorf("status %q: activated=%v calls=%d err=%v", status, activated, tenants.calls, err)
		}
	}
}
