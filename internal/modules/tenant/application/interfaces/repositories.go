package interfaces

import (
	tenantDomain "maagi/internal/modules/tenant/domain"
)

// Re-export domain repository interfaces for application layer
type TenantRepository = tenantDomain.TenantRepository
type OnboardingRepository = tenantDomain.OnboardingRepository
type SubscriptionRepository = tenantDomain.SubscriptionRepository