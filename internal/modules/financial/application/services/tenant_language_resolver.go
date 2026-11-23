package services

import (
	"context"

	sharedDomain "maagi/internal/shared/domain"
)

// TenantLanguageResolver resolves the primary language of a tenant.
// It is implemented by an adapter over the tenant repository and injected
// into services that need to produce locale-aware ledger descriptions.
//
// The interface is intentionally thin — callers should treat the return value
// as an opaque BCP-47 tag ("en", "fr", …) that is passed straight to i18n.T.
//
// Fallback contract: if the tenant cannot be found, or if the returned language
// is empty, callers default to "fr" (the agency's operational language).
type TenantLanguageResolver interface {
	// GetPrimaryLanguage returns the tenant's primary language tag.
	// Returns "fr" on any error so ledger entries are still written.
	GetPrimaryLanguage(ctx context.Context, tenantID sharedDomain.ID) string
}

// SetTenantLanguageResolver wires the optional language resolver into LedgerService.
// Call from the bootstrap layer after construction; safe to skip (nil-safe defaults
// to "fr" wherever the resolver is used).
func (s *LedgerService) SetTenantLanguageResolver(r TenantLanguageResolver) {
	s.tenantLangResolver = r
}

// SetTenantLanguageResolver wires the optional language resolver into OwnerAccountService.
func (s *OwnerAccountService) SetTenantLanguageResolver(r TenantLanguageResolver) {
	s.tenantLangResolver = r
}

// resolveLang is a nil-safe helper that returns the tenant's primary language
// or "fr" if the resolver is not wired or returns an empty string.
func resolveLang(ctx context.Context, r TenantLanguageResolver, tenantID sharedDomain.ID) string {
	if r == nil {
		return "fr"
	}
	lang := r.GetPrimaryLanguage(ctx, tenantID)
	if lang == "" {
		return "fr"
	}
	return lang
}
