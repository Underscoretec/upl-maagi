package services

import (
	"context"

	"maagi/internal/shared/domain"
)

// AttributionModeProvider looks up the per-tenant owner-statement attribution mode.
// Defined here (owner module) to avoid a cross-module import of the tenant domain.
// The only production implementation is GormTenantRepository, wired in bootstrap.
type AttributionModeProvider interface {
	GetOwnerStatementAttributionMode(ctx context.Context, tenantID domain.ID) (string, error)
}
