package modules

import (
	"context"

	"maagi/cmd/api/bootstrap"
	propertyDomain "maagi/internal/modules/property/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ownerPropertyActivityAdapter implements ownerServices.PropertyActivityReader
// by counting an owner's still-active properties from the property module.
//
// It backs the DeleteOwner business-rule check. The owner-local ownership flag
// (owner.property_owners.is_active) is NOT cleared when a property is
// soft-deleted — property deletion only flips the property's status to Inactive
// in the property module — so counting ownership rows over-counts and would
// wedge DeleteOwner forever once an owner has ever owned a since-deleted
// property. This adapter asks the property module instead, where a deleted
// property is Inactive and correctly excluded.
//
// It resolves the property repository LAZILY from the repository registry at
// call time, matching ownerRevenueAdapter, so it is immune to module init
// ordering.
type ownerPropertyActivityAdapter struct {
	repos *bootstrap.RepositoryRegistry
}

func newOwnerPropertyActivityAdapter(repos *bootstrap.RepositoryRegistry) *ownerPropertyActivityAdapter {
	return &ownerPropertyActivityAdapter{repos: repos}
}

// CountActivePropertiesForOwner returns how many of the owner's properties are
// still active — i.e. not soft-deleted (Inactive) and not Terminated. A
// now-deleted property is status Inactive and does not count, which is the
// whole point of the fix.
//
// Nil-safe: when the property repository is not resolvable it returns 0 (not an
// error), so a registry miss can never block an owner deletion outright.
func (a *ownerPropertyActivityAdapter) CountActivePropertiesForOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID) (int, error) {
	raw := a.repos.Get("property.property")
	if raw == nil {
		return 0, nil
	}
	propertyRepo, ok := raw.(propertyDomain.PropertyRepository)
	if !ok {
		return 0, nil
	}

	properties, _, err := propertyRepo.FindByOwner(ctx, ownerID, tenantID, 1000, 0)
	if err != nil {
		return 0, err
	}

	active := 0
	for _, p := range properties {
		if p == nil {
			continue
		}
		if p.PropertyStatus != propertyDomain.PropertyStatusInactive &&
			p.PropertyStatus != propertyDomain.PropertyStatusTerminated {
			active++
		}
	}
	return active, nil
}
