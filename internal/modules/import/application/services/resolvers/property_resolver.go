package resolvers

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
)

// PropertyResolver resolves property identifiers (property code or UUID) to property UUIDs
type PropertyResolver struct {
	findByCode func(ctx context.Context, tenantID domain.ID, code string) (*domain.ID, error)
}

func NewPropertyResolver(
	findByCode func(ctx context.Context, tenantID domain.ID, code string) (*domain.ID, error),
) *PropertyResolver {
	return &PropertyResolver{
		findByCode: findByCode,
	}
}

func (r *PropertyResolver) EntityType() string {
	return "property"
}

func (r *PropertyResolver) Resolve(ctx context.Context, identifier string, tenantID domain.ID) (domain.ID, error) {
	if identifier == "" {
		return domain.ID{}, fmt.Errorf("property identifier cannot be empty")
	}

	// Try parsing as UUID first
	if id, err := domain.ParseID(identifier); err == nil {
		return id, nil
	}

	// Try finding by property code
	if r.findByCode != nil {
		if propertyID, err := r.findByCode(ctx, tenantID, identifier); err == nil && propertyID != nil {
			return *propertyID, nil
		}
	}

	return domain.ID{}, fmt.Errorf("property not found with identifier: %s (tried UUID and property code)", identifier)
}
