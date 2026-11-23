package services

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
)

// EntityResolver resolves a human-readable identifier to an entity UUID
type EntityResolver interface {
	// EntityType returns the entity type this resolver handles (e.g., "owner", "renter")
	EntityType() string
	// Resolve takes an identifier (email, code, or UUID) and returns the entity's UUID
	Resolve(ctx context.Context, identifier string, tenantID domain.ID) (domain.ID, error)
}

// EntityResolverRegistry manages entity resolvers by type
type EntityResolverRegistry struct {
	resolvers    map[string]EntityResolver
	uuidFallback EntityResolver // fallback for any entity type when identifier is a valid UUID
}

// NewEntityResolverRegistry creates a new registry with UUID fallback
func NewEntityResolverRegistry(uuidFallback EntityResolver) *EntityResolverRegistry {
	return &EntityResolverRegistry{
		resolvers:    make(map[string]EntityResolver),
		uuidFallback: uuidFallback,
	}
}

// Register adds a resolver for a specific entity type
func (r *EntityResolverRegistry) Register(resolver EntityResolver) {
	r.resolvers[resolver.EntityType()] = resolver
}

// Resolve looks up the resolver for the given entity type and resolves the identifier.
// If no typed resolver is found, falls back to UUID parsing.
func (r *EntityResolverRegistry) Resolve(ctx context.Context, entityType, identifier string, tenantID domain.ID) (domain.ID, error) {
	// Try typed resolver first if one is registered for this entity type
	if resolver, exists := r.resolvers[entityType]; exists {
		entityID, err := resolver.Resolve(ctx, identifier, tenantID)
		if err == nil {
			// Successfully resolved by typed resolver
			return entityID, nil
		}
		// Typed resolver failed, will try UUID fallback next
	}

	// Try UUID fallback as last resort
	if r.uuidFallback != nil {
		entityID, err := r.uuidFallback.Resolve(ctx, identifier, tenantID)
		if err == nil {
			return entityID, nil
		}
	}

	// Both typed resolver and UUID fallback failed
	if _, exists := r.resolvers[entityType]; exists {
		return domain.ID{}, fmt.Errorf("could not resolve %s identifier '%s': not found and not a valid UUID", entityType, identifier)
	}
	return domain.ID{}, fmt.Errorf("no resolver registered for entity type '%s' and identifier '%s' is not a valid UUID", entityType, identifier)
}
