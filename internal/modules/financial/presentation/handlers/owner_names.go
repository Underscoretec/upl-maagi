package handlers

import (
	"context"

	sharedDomain "maagi/internal/shared/domain"
)

// OwnerNameLookup resolves owners' display names for lists that only carry owner ids.
type OwnerNameLookup interface {
	OwnerNames(ctx context.Context, tenantID sharedDomain.ID, ownerIDs []sharedDomain.ID) (map[sharedDomain.ID]string, error)
}

// ownerNamesFor returns the display names of the given owners. A failed lookup only
// costs the names (the list still loads), so it yields an empty map.
func ownerNamesFor(ctx context.Context, lookup OwnerNameLookup, tenantID sharedDomain.ID, ownerIDs []sharedDomain.ID) map[sharedDomain.ID]string {
	if lookup == nil || len(ownerIDs) == 0 {
		return map[sharedDomain.ID]string{}
	}
	names, err := lookup.OwnerNames(ctx, tenantID, ownerIDs)
	if err != nil {
		return map[sharedDomain.ID]string{}
	}
	return names
}
