package services

import (
	"context"

	"maagi/internal/shared/domain"
)

// TenantLanguageResolver resolves the primary language of a tenant so that
// ledger entry descriptions can be localised at posting time.
// Returns "fr" on any error (the agency's operational language).
type TenantLanguageResolver interface {
	GetPrimaryLanguage(ctx context.Context, tenantID domain.ID) string
}
