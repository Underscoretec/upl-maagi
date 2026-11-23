package services

import (
	"context"

	"maagi/internal/shared/domain"
)

// TenantLocaleResolver returns the BCP-47 base language code for a tenant.
//
// Source of truth (decision 4 in csv-export-consistency proposal):
// `tenant.organizations.localization->>'primary_language'`. Falls back to
// "en" when the tenant row is missing the field, when RLS rejects the read,
// or when the lookup errors for any other reason. The fallback is silent
// because the call site is a CSV export — failing the export over a
// missing-language is worse than shipping an English file.
//
// The production implementation is repositories.PgxTenantLocaleResolver
// (infrastructure) — this package holds only the port so it stays free of a
// persistence driver.
type TenantLocaleResolver interface {
	Resolve(ctx context.Context, tenantID domain.ID) string
}
