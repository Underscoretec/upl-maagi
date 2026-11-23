package resolvers

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
)

// LeaseResolver resolves lease identifiers (lease number or UUID) to lease UUIDs
type LeaseResolver struct {
	findByNumber func(ctx context.Context, tenantID domain.ID, number string) (*domain.ID, error)
}

func NewLeaseResolver(
	findByNumber func(ctx context.Context, tenantID domain.ID, number string) (*domain.ID, error),
) *LeaseResolver {
	return &LeaseResolver{
		findByNumber: findByNumber,
	}
}

func (r *LeaseResolver) EntityType() string {
	return "lease"
}

func (r *LeaseResolver) Resolve(ctx context.Context, identifier string, tenantID domain.ID) (domain.ID, error) {
	if identifier == "" {
		return domain.ID{}, fmt.Errorf("lease identifier cannot be empty")
	}

	// Try parsing as UUID first
	if id, err := domain.ParseID(identifier); err == nil {
		return id, nil
	}

	// Try finding by lease number
	if r.findByNumber != nil {
		if leaseID, err := r.findByNumber(ctx, tenantID, identifier); err == nil && leaseID != nil {
			return *leaseID, nil
		}
	}

	return domain.ID{}, fmt.Errorf("lease not found with identifier: %s (tried UUID and lease number)", identifier)
}
