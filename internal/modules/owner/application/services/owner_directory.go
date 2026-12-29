package services

import (
	"context"
	"strings"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// owner_directory.go — the owners list (owner and renter onboarding redesign §3.8): filters across the
// owner's engagements, tax profile and payout accounts, and the portfolio counts.

// OwnerDirectoryLookups gives the owner id sets the directory filters on from other modules: active
// engagements (of a type, "" for any), tax profiles (complete or incomplete) and payout accounts.
type OwnerDirectoryLookups interface {
	OwnerIDsWithEngagement(ctx context.Context, tenantID domain.ID, engagementType string) ([]domain.ID, error)
	OwnerTaxProfiles(ctx context.Context, tenantID domain.ID) (complete, incomplete []domain.ID, err error)
	OwnerIDsWithPayoutAccount(ctx context.Context, tenantID domain.ID) ([]domain.ID, error)
}

// WithDirectoryLookups wires the cross-module filters of the owners list.
func (f *OwnerServiceFacade) WithDirectoryLookups(l OwnerDirectoryLookups) *OwnerServiceFacade {
	f.directory = l
	return f
}

// OwnerDirectoryQuery is a page of the owners list. Empty filters do not restrict.
type OwnerDirectoryQuery struct {
	Search, Status string
	Categories     []string
	// Contact: assigned or missing; ContactName: a representative's name.
	Contact, ContactName string
	// Properties: with or without.
	Properties string
	// Engagement: rental, tax, sales or none (no active engagement).
	Engagement string
	// TaxProfile: complete, incomplete or missing.
	TaxProfile string
	// PayoutAccount: configured or missing.
	PayoutAccount string
	// Documents: complete or incomplete (identity documents).
	Documents         string
	SortBy, SortOrder string
	Page, PageSize    int
}

// ErrCodeInvalidOwnerFilter refuses an unknown filter value; the frontend localizes it.
const ErrCodeInvalidOwnerFilter = "owner.filter_invalid"

// ListOwnerDirectory returns a page of the owners list with each owner's primary contact.
func (f *OwnerServiceFacade) ListOwnerDirectory(ctx context.Context, tenantID domain.ID, q OwnerDirectoryQuery) (*OwnersResponse, error) {
	filters := ownerDomain.OwnerFilters{Search: strings.TrimSpace(q.Search), Status: q.Status, Categories: q.Categories,
		ContactState: q.Contact, ContactName: strings.TrimSpace(q.ContactName), SortBy: q.SortBy, SortOrder: q.SortOrder,
		Page: q.Page, Limit: q.PageSize}
	invalid := func(name string) error {
		return domain.NewDomainError(ErrCodeInvalidOwnerFilter, "unknown value for the "+name+" filter")
	}
	yes, no := true, false
	switch q.Properties {
	case "":
	case "with":
		filters.HasProperties = &yes
	case "without":
		filters.HasProperties = &no
	default:
		return nil, invalid("properties")
	}
	switch q.Contact {
	case "", "assigned", "missing":
	default:
		return nil, invalid("contact")
	}
	switch q.Documents {
	case "":
	case "complete":
		filters.HasIdentityDocuments = &yes
	case "incomplete":
		filters.HasIdentityDocuments = &no
	default:
		return nil, invalid("documents")
	}
	if q.Engagement != "" || q.TaxProfile != "" || q.PayoutAccount != "" {
		if f.directory == nil {
			return nil, invalid("engagement, tax profile or payout account")
		}
	}
	switch q.Engagement {
	case "":
	case "rental", "tax", "sales":
		ids, err := f.directory.OwnerIDsWithEngagement(ctx, tenantID, q.Engagement)
		if err != nil {
			return nil, err
		}
		filters.IncludeIDs = append(filters.IncludeIDs, ids)
	case "none":
		ids, err := f.directory.OwnerIDsWithEngagement(ctx, tenantID, "")
		if err != nil {
			return nil, err
		}
		filters.ExcludeIDs = append(filters.ExcludeIDs, ids)
	default:
		return nil, invalid("engagement")
	}
	if q.TaxProfile != "" {
		complete, incomplete, err := f.directory.OwnerTaxProfiles(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		switch q.TaxProfile {
		case "complete":
			filters.IncludeIDs = append(filters.IncludeIDs, complete)
		case "incomplete":
			filters.IncludeIDs = append(filters.IncludeIDs, incomplete)
			filters.ExcludeIDs = append(filters.ExcludeIDs, complete)
		case "missing":
			filters.ExcludeIDs = append(filters.ExcludeIDs, complete, incomplete)
		default:
			return nil, invalid("tax profile")
		}
	}
	switch q.PayoutAccount {
	case "":
	case "configured", "missing":
		ids, err := f.directory.OwnerIDsWithPayoutAccount(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		if q.PayoutAccount == "configured" {
			filters.IncludeIDs = append(filters.IncludeIDs, ids)
		} else {
			filters.ExcludeIDs = append(filters.ExcludeIDs, ids)
		}
	default:
		return nil, invalid("payout account")
	}
	result, err := f.ownerService.ListOwners(ctx, tenantID, filters)
	if err != nil {
		return nil, err
	}
	owners := make([]OwnerResponse, len(result.Owners))
	for i := range result.Owners {
		owners[i] = *f.domainOwnerToResponse(&result.Owners[i])
	}
	if err := f.addDirectoryColumns(ctx, tenantID, owners); err != nil {
		return nil, err
	}
	return &OwnersResponse{Owners: owners, Total: result.Total, Page: result.Page, PageSize: result.Limit}, nil
}

// addDirectoryColumns fills the list's optional columns for a page: active engagement types, tax profile
// state and payout account, from the same lookups as the filters.
func (f *OwnerServiceFacade) addDirectoryColumns(ctx context.Context, tenantID domain.ID, owners []OwnerResponse) error {
	if f.directory == nil || len(owners) == 0 {
		return nil
	}
	types := map[string][]string{}
	for _, t := range []string{"rental", "tax", "sales"} {
		ids, err := f.directory.OwnerIDsWithEngagement(ctx, tenantID, t)
		if err != nil {
			return err
		}
		for _, id := range ids {
			types[id.String()] = append(types[id.String()], t)
		}
	}
	complete, incomplete, err := f.directory.OwnerTaxProfiles(ctx, tenantID)
	if err != nil {
		return err
	}
	taxState := map[string]string{}
	for _, id := range incomplete {
		taxState[id.String()] = "incomplete"
	}
	for _, id := range complete {
		taxState[id.String()] = "complete"
	}
	payouts, err := f.directory.OwnerIDsWithPayoutAccount(ctx, tenantID)
	if err != nil {
		return err
	}
	hasPayout := map[string]bool{}
	for _, id := range payouts {
		hasPayout[id.String()] = true
	}
	for i := range owners {
		key := owners[i].ID.String()
		owners[i].EngagementTypes = types[key]
		if owners[i].EngagementTypes == nil {
			owners[i].EngagementTypes = []string{}
		}
		owners[i].TaxProfileState = "missing"
		if s, ok := taxState[key]; ok {
			owners[i].TaxProfileState = s
		}
		has := hasPayout[key]
		owners[i].HasPayoutAccount = &has
	}
	return nil
}

// OwnerSummary counts the agency's whole owner portfolio (all, active, inactive, per category).
func (f *OwnerServiceFacade) OwnerSummary(ctx context.Context, tenantID domain.ID) (*ownerDomain.OwnerSummary, error) {
	return f.ownerService.OwnerSummary(ctx, tenantID)
}
