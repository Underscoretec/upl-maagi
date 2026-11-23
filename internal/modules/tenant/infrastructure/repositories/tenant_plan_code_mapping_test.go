package repositories

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"maagi/internal/shared/domain"

	tenantDomain "maagi/internal/modules/tenant/domain"
)

func TestPlanCodeOrDefault(t *testing.T) {
	assert.Equal(t, "starter", planCodeOrDefault(""), "empty plan defaults to starter")
	assert.Equal(t, "professional", planCodeOrDefault("professional"))
	assert.Equal(t, "enterprise", planCodeOrDefault("enterprise"))
}

// TestTenantInsertParams_PlanCode proves the subscription plan flows to the
// organizations.plan_code column on create (the EntitlementService plan binding),
// defaulting to starter rather than the column's DB default.
func TestTenantInsertParams_PlanCode(t *testing.T) {
	company := tenantDomain.CompanyInfo{LegalName: "Acme", Email: domain.Email{}}

	cases := map[string]tenantDomain.SubscriptionPlan{
		"starter":      tenantDomain.SubscriptionPlanStarter,
		"professional": tenantDomain.SubscriptionPlanProfessional,
		"enterprise":   tenantDomain.SubscriptionPlanEnterprise,
	}
	for want, plan := range cases {
		ten, err := tenantDomain.NewTenantWithOptions("Acme", "acme.example.com",
			tenantDomain.AgencyTypeIndependent, company, plan)
		assert.NoError(t, err)
		assert.Equal(t, want, tenantInsertParams(ten).PlanCode, "insert plan_code for %s", want)
		assert.Equal(t, want, tenantUpdateParams(ten).PlanCode, "update plan_code for %s", want)
	}

	// An unset subscription plan maps to starter, not the column DEFAULT.
	ten, err := tenantDomain.NewTenant("Acme", "acme2.example.com", company)
	assert.NoError(t, err)
	ten.Subscription.PlanID = "" // simulate a tenant with no plan recorded
	assert.Equal(t, "starter", tenantInsertParams(ten).PlanCode)
}
