package services

import (
	"context"
	"testing"

	"maagi/internal/shared/domain"
)

type fakeDirectoryLookups struct {
	engagements          map[string][]domain.ID
	complete, incomplete []domain.ID
	payouts              []domain.ID
}

func (f fakeDirectoryLookups) OwnerIDsWithEngagement(_ context.Context, _ domain.ID, t string) ([]domain.ID, error) {
	return f.engagements[t], nil
}
func (f fakeDirectoryLookups) OwnerTaxProfiles(_ context.Context, _ domain.ID) ([]domain.ID, []domain.ID, error) {
	return f.complete, f.incomplete, nil
}
func (f fakeDirectoryLookups) OwnerIDsWithPayoutAccount(_ context.Context, _ domain.ID) ([]domain.ID, error) {
	return f.payouts, nil
}

// The list's optional columns: engagement types, tax profile state and payout account per owner.
func TestAddDirectoryColumns(t *testing.T) {
	a, b := domain.NewID(), domain.NewID()
	f := (&OwnerServiceFacade{}).WithDirectoryLookups(fakeDirectoryLookups{
		engagements: map[string][]domain.ID{"rental": {a, b}, "tax": {a}},
		complete:    []domain.ID{a}, incomplete: []domain.ID{}, payouts: []domain.ID{b},
	})
	owners := []OwnerResponse{{ID: a}, {ID: b}}
	if err := f.addDirectoryColumns(context.Background(), domain.NewID(), owners); err != nil {
		t.Fatal(err)
	}
	if len(owners[0].EngagementTypes) != 2 || owners[0].TaxProfileState != "complete" || *owners[0].HasPayoutAccount {
		t.Errorf("owner a: %+v %s %v", owners[0].EngagementTypes, owners[0].TaxProfileState, *owners[0].HasPayoutAccount)
	}
	if len(owners[1].EngagementTypes) != 1 || owners[1].TaxProfileState != "missing" || !*owners[1].HasPayoutAccount {
		t.Errorf("owner b: %+v %s %v", owners[1].EngagementTypes, owners[1].TaxProfileState, *owners[1].HasPayoutAccount)
	}
}
