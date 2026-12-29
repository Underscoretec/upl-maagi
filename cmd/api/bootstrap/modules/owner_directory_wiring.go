package modules

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	engagementRepos "maagi/internal/modules/engagement/infrastructure/repositories"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	ownerServices "maagi/internal/modules/owner/application/services"
	taxRepos "maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

// ownerDirectoryLookups gives the owners list (owner and renter onboarding redesign §3.8) the owner id
// sets it filters on, each read by the module that owns the data: active engagements, tax profiles and
// payout accounts.
type ownerDirectoryLookups struct {
	engagements *engagementRepos.OwnerEngagementReader
	tax         *taxRepos.OwnerTaxProfileReader
	payouts     *financialRepos.OwnerPayoutAccountReader
}

var _ ownerServices.OwnerDirectoryLookups = ownerDirectoryLookups{}

func newOwnerDirectoryLookups(pool *pgxpool.Pool) ownerDirectoryLookups {
	return ownerDirectoryLookups{
		engagements: engagementRepos.NewOwnerEngagementReader(pool),
		tax:         taxRepos.NewOwnerTaxProfileReader(pool),
		payouts:     financialRepos.NewOwnerPayoutAccountReader(pool),
	}
}

func (l ownerDirectoryLookups) OwnerIDsWithEngagement(ctx context.Context, tenantID sharedDomain.ID, engagementType string) ([]sharedDomain.ID, error) {
	return l.engagements.OwnerIDsWithEngagement(ctx, tenantID, engagementType)
}

func (l ownerDirectoryLookups) OwnerTaxProfiles(ctx context.Context, tenantID sharedDomain.ID) (complete, incomplete []sharedDomain.ID, err error) {
	return l.tax.OwnerTaxProfiles(ctx, tenantID)
}

func (l ownerDirectoryLookups) OwnerIDsWithPayoutAccount(ctx context.Context, tenantID sharedDomain.ID) ([]sharedDomain.ID, error) {
	return l.payouts.OwnerIDsWithPayoutAccount(ctx, tenantID)
}
