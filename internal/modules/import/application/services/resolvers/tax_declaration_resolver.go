package resolvers

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
)

// TaxDeclarationResolver resolves tax declaration identifiers (declaration number, filing reference, or UUID) to declaration UUIDs
type TaxDeclarationResolver struct {
	findByNumber func(ctx context.Context, tenantID domain.ID, number string) (*domain.ID, error)
}

func NewTaxDeclarationResolver(
	findByNumber func(ctx context.Context, tenantID domain.ID, number string) (*domain.ID, error),
) *TaxDeclarationResolver {
	return &TaxDeclarationResolver{
		findByNumber: findByNumber,
	}
}

func (r *TaxDeclarationResolver) EntityType() string {
	return "tax_declaration"
}

func (r *TaxDeclarationResolver) Resolve(ctx context.Context, identifier string, tenantID domain.ID) (domain.ID, error) {
	if identifier == "" {
		return domain.ID{}, fmt.Errorf("tax declaration identifier cannot be empty")
	}

	// Try parsing as UUID first
	if id, err := domain.ParseID(identifier); err == nil {
		return id, nil
	}

	// Try finding by declaration number or filing reference
	if r.findByNumber != nil {
		if declID, err := r.findByNumber(ctx, tenantID, identifier); err == nil && declID != nil {
			return *declID, nil
		}
	}

	return domain.ID{}, fmt.Errorf("tax declaration not found with identifier: %s (tried UUID, declaration number, and filing reference)", identifier)
}
