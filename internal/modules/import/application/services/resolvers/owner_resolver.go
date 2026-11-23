package resolvers

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
)

// OwnerResolver resolves owner identifiers (email, owner code, or UUID) to owner UUIDs
type OwnerResolver struct {
	findByEmail func(ctx context.Context, tenantID domain.ID, email string) (*domain.ID, error)
	findByCode  func(ctx context.Context, tenantID domain.ID, code string) (*domain.ID, error)
}

func NewOwnerResolver(
	findByEmail func(ctx context.Context, tenantID domain.ID, email string) (*domain.ID, error),
	findByCode func(ctx context.Context, tenantID domain.ID, code string) (*domain.ID, error),
) *OwnerResolver {
	return &OwnerResolver{
		findByEmail: findByEmail,
		findByCode:  findByCode,
	}
}

func (r *OwnerResolver) EntityType() string {
	return "owner"
}

func (r *OwnerResolver) Resolve(ctx context.Context, identifier string, tenantID domain.ID) (domain.ID, error) {
	if identifier == "" {
		return domain.ID{}, fmt.Errorf("owner identifier cannot be empty")
	}

	// Try parsing as UUID first
	if id, err := domain.ParseID(identifier); err == nil {
		return id, nil
	}

	// Try finding by email
	if r.findByEmail != nil {
		if ownerID, err := r.findByEmail(ctx, tenantID, identifier); err == nil && ownerID != nil {
			return *ownerID, nil
		}
	}

	// Try finding by owner code
	if r.findByCode != nil {
		if ownerID, err := r.findByCode(ctx, tenantID, identifier); err == nil && ownerID != nil {
			return *ownerID, nil
		}
	}

	return domain.ID{}, fmt.Errorf("owner not found with identifier: %s (tried UUID, email, and owner code)", identifier)
}
