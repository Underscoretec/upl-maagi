package resolvers

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
)

// RenterResolver resolves renter identifiers (email, renter code, or UUID) to renter UUIDs
type RenterResolver struct {
	findByEmail func(ctx context.Context, tenantID domain.ID, email string) (*domain.ID, error)
	findByCode  func(ctx context.Context, tenantID domain.ID, code string) (*domain.ID, error)
}

func NewRenterResolver(
	findByEmail func(ctx context.Context, tenantID domain.ID, email string) (*domain.ID, error),
	findByCode func(ctx context.Context, tenantID domain.ID, code string) (*domain.ID, error),
) *RenterResolver {
	return &RenterResolver{
		findByEmail: findByEmail,
		findByCode:  findByCode,
	}
}

func (r *RenterResolver) EntityType() string {
	return "renter"
}

func (r *RenterResolver) Resolve(ctx context.Context, identifier string, tenantID domain.ID) (domain.ID, error) {
	if identifier == "" {
		return domain.ID{}, fmt.Errorf("renter identifier cannot be empty")
	}

	// Try parsing as UUID first
	if id, err := domain.ParseID(identifier); err == nil {
		return id, nil
	}

	// Try finding by email
	if r.findByEmail != nil {
		if renterID, err := r.findByEmail(ctx, tenantID, identifier); err == nil && renterID != nil {
			return *renterID, nil
		}
	}

	// Try finding by renter code
	if r.findByCode != nil {
		if renterID, err := r.findByCode(ctx, tenantID, identifier); err == nil && renterID != nil {
			return *renterID, nil
		}
	}

	return domain.ID{}, fmt.Errorf("renter not found with identifier: %s (tried UUID, email, and renter code)", identifier)
}
