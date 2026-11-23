package resolvers

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
)

// TaxAccountResolver resolves tax account identifiers (tax identifier/NCC or UUID) to tax account UUIDs
type TaxAccountResolver struct {
	findByTaxIdentifier func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error)
}

func NewTaxAccountResolver(
	findByTaxIdentifier func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error),
) *TaxAccountResolver {
	return &TaxAccountResolver{
		findByTaxIdentifier: findByTaxIdentifier,
	}
}

func (r *TaxAccountResolver) EntityType() string {
	return "tax_account"
}

func (r *TaxAccountResolver) Resolve(ctx context.Context, identifier string, tenantID domain.ID) (domain.ID, error) {
	if identifier == "" {
		return domain.ID{}, fmt.Errorf("tax account identifier cannot be empty")
	}

	// Try parsing as UUID first
	if id, err := domain.ParseID(identifier); err == nil {
		return id, nil
	}

	// Try finding by tax identifier (NCC)
	if r.findByTaxIdentifier != nil {
		if accountID, err := r.findByTaxIdentifier(ctx, tenantID, identifier); err == nil && accountID != nil {
			return *accountID, nil
		}
	}

	return domain.ID{}, fmt.Errorf("tax account not found with identifier: %s (tried UUID and tax identifier)", identifier)
}
