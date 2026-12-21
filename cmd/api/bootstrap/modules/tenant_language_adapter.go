package modules

import (
	"context"
	"fmt"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
)

// TenantLanguageAdapter implements TenantLanguageLookup by wrapping the tenant repository
type TenantLanguageAdapter struct {
	tenantRepo tenantDomain.TenantRepository
}

// NewTenantLanguageAdapter creates a new tenant language adapter
func NewTenantLanguageAdapter(tenantRepo tenantDomain.TenantRepository) *TenantLanguageAdapter {
	return &TenantLanguageAdapter{tenantRepo: tenantRepo}
}

// GetPrimaryLanguage returns the tenant organization's primary language.
// Checks the dedicated Localization column first, then falls back to the
// Settings column (where some tenants store primary_language historically).
// Returns "" if no language is configured anywhere.
func (a *TenantLanguageAdapter) GetPrimaryLanguage(ctx context.Context, tenantID domain.ID) (string, error) {
	tenant, err := a.tenantRepo.FindByID(ctx, tenantID)
	if err != nil {
		return "", err
	}
	if tenant == nil {
		return "", nil
	}
	// Primary source: Localization column
	if tenant.Localization.PrimaryLanguage != "" {
		return tenant.Localization.PrimaryLanguage, nil
	}
	// Fallback: Settings column (historical — some tenants store language here)
	if tenant.Settings.PrimaryLanguage != "" {
		return tenant.Settings.PrimaryLanguage, nil
	}
	return "", nil
}

// GetTenantName returns the tenant's display name
func (a *TenantLanguageAdapter) GetTenantName(ctx context.Context, tenantID domain.ID) (string, error) {
	tenant, err := a.tenantRepo.FindByID(ctx, tenantID)
	if err != nil {
		return "", err
	}
	if tenant == nil {
		return "", fmt.Errorf("tenant %s not found", tenantID)
	}
	return tenant.Name, nil
}

// tenantLangResolverAdapter wraps TenantLanguageAdapter to satisfy the
// single-return-value TenantLanguageResolver interface used by financial
// and import services (P3). On lookup failure it returns "" so callers
// fall back to their configured default locale ("fr").
type tenantLangResolverAdapter struct {
	inner *TenantLanguageAdapter
}

// newTenantLangResolverAdapter wraps a TenantLanguageAdapter into the simpler
// TenantLanguageResolver interface (returns string, not (string, error)).
func newTenantLangResolverAdapter(repo tenantDomain.TenantRepository) *tenantLangResolverAdapter {
	return &tenantLangResolverAdapter{inner: NewTenantLanguageAdapter(repo)}
}

// GetPrimaryLanguage satisfies the financial.TenantLanguageResolver and
// import.TenantLanguageResolver interfaces (both require string, not (string, error)).
func (a *tenantLangResolverAdapter) GetPrimaryLanguage(ctx context.Context, tenantID domain.ID) string {
	lang, _ := a.inner.GetPrimaryLanguage(ctx, tenantID)
	return lang
}
