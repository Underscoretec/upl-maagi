package modules

import (
	"context"

	tenantResolvers "maagi/internal/modules/tenant/application/resolvers"
	tenantRepos "maagi/internal/modules/tenant/infrastructure/repositories"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// partyTitlesKey is the knob naming whether people are named with their title.
const partyTitlesKey = "localization.party_titles"

// partyTitlesPackReader reads the country pack's choice.
type partyTitlesPackReader interface {
	GetPartyTitlesForTenant(ctx context.Context, tenantID sharedDomain.ID) (*bool, error)
}

// partyTitlesAdapter resolves whether an agency names people with their title
// (sharedDomain.PartyTitlesPolicy): the agency's override (L2), else its
// country's (L1), else the platform default (L0, on). A failed read shows titles.
type partyTitlesAdapter struct {
	snap configSnapshotReader
	pack partyTitlesPackReader
}

var (
	_ configSnapshotReader  = (*tenantRepos.SqlcTenantRepository)(nil)
	_ partyTitlesPackReader = (*tenantResolvers.PostgresCountryPackReader)(nil)
)

func (a partyTitlesAdapter) Shown(ctx context.Context, tenantID sharedDomain.ID) bool {
	if tenantID.IsEmpty() {
		return true
	}
	if a.snap != nil {
		if snap, err := a.snap.GetConfigLayerSnapshot(ctx, tenantID); err == nil {
			if v, ok := snap.Override(partyTitlesKey); ok {
				if b, ok := v.(bool); ok {
					return b
				}
			}
		}
	}
	if a.pack != nil {
		if v, err := a.pack.GetPartyTitlesForTenant(ctx, tenantID); err == nil && v != nil {
			return *v
		}
	}
	if d, ok := customizations.Def(partyTitlesKey); ok {
		if b, ok := d.Default.(bool); ok {
			return b
		}
	}
	return true
}
