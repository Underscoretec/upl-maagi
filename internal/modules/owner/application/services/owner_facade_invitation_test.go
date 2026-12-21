package services

import (
	"context"
	"errors"
	"testing"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

type createOwnerRepoStub struct {
	ownerDomain.OwnerRepository
	updated int
	created *ownerDomain.Owner
}

func (r *createOwnerRepoStub) GetByID(context.Context, domain.ID, domain.ID) (*ownerDomain.Owner, error) {
	return r.created, nil
}

func (r *createOwnerRepoStub) GetByEmail(context.Context, domain.ID, string) (*ownerDomain.Owner, error) {
	return nil, errors.New("not found")
}
func (r *createOwnerRepoStub) Create(_ context.Context, o *ownerDomain.Owner) error {
	r.created = o
	return nil
}
func (r *createOwnerRepoStub) Update(context.Context, *ownerDomain.Owner) error {
	r.updated++
	return nil
}

type invitationStub struct{ err error }

func (i invitationStub) CreateOwnerInvitation(context.Context, CreateOwnerInvitationRequest) (*OwnerInvitationResult, error) {
	return &OwnerInvitationResult{}, i.err
}

func newFacadeForCreate(inv OwnerInvitationService) (*OwnerServiceFacade, *createOwnerRepoStub) {
	repo := &createOwnerRepoStub{}
	svc := NewOwnerService(repo, nil)
	svc.ownerCodeService = nil
	f := NewOwnerServiceFacade(svc)
	f.invitationService = inv
	return f, repo
}

func createReq() CreateOwnerRequest {
	return CreateOwnerRequest{
		OwnerType: "individual", FirstName: "Awa", LastName: "Kone", Email: "awa@example.com",
		Phone: "+2250102030405", SendInvitation: true,
	}
}

func TestCreateOwner_InvitationFailureIsReturned(t *testing.T) {
	f, repo := newFacadeForCreate(invitationStub{err: errors.New("smtp down")})
	resp, err := f.CreateOwner(context.Background(), createReq(), domain.NewID(), domain.NewID())
	if err != nil {
		t.Fatalf("create must not fail when the invitation does: %v", err)
	}
	if resp.InvitationStatus != "failed" || resp.InvitationError != "smtp down" {
		t.Fatalf("got status %q error %q, want failed / smtp down", resp.InvitationStatus, resp.InvitationError)
	}
	if repo.updated != 0 {
		t.Fatal("a failed invitation must not be stored as pending")
	}
}

func TestCreateOwner_InvitationServiceMissingIsReturned(t *testing.T) {
	f, _ := newFacadeForCreate(nil)
	resp, err := f.CreateOwner(context.Background(), createReq(), domain.NewID(), domain.NewID())
	if err != nil {
		t.Fatal(err)
	}
	if resp.InvitationStatus != "failed" || resp.InvitationError == "" {
		t.Fatalf("got status %q error %q", resp.InvitationStatus, resp.InvitationError)
	}
}

func TestCreateOwner_InvitationSentIsPending(t *testing.T) {
	f, repo := newFacadeForCreate(invitationStub{})
	resp, err := f.CreateOwner(context.Background(), createReq(), domain.NewID(), domain.NewID())
	if err != nil {
		t.Fatal(err)
	}
	if resp.InvitationStatus != "pending" || resp.InvitationError != "" {
		t.Fatalf("got status %q error %q", resp.InvitationStatus, resp.InvitationError)
	}
	if repo.updated != 1 {
		t.Fatalf("pending status must be stored, updates = %d", repo.updated)
	}
}

func TestCreateOwner_NoInvitationAskedLeavesStatusAlone(t *testing.T) {
	f, _ := newFacadeForCreate(invitationStub{})
	req := createReq()
	req.SendInvitation = false
	resp, err := f.CreateOwner(context.Background(), req, domain.NewID(), domain.NewID())
	if err != nil {
		t.Fatal(err)
	}
	if resp.InvitationStatus == "failed" || resp.InvitationError != "" {
		t.Fatalf("got status %q error %q", resp.InvitationStatus, resp.InvitationError)
	}
}

func TestAddressResponseOf_AnyFieldCounts(t *testing.T) {
	if addressResponseOf(&ownerDomain.Owner{}) != nil {
		t.Fatal("no field set must give no address")
	}
	for name, o := range map[string]*ownerDomain.Owner{
		"postal":  {AddressPostalCode: "01 BP 1"},
		"country": {AddressCountry: "CI"},
		"street":  {AddressStreet: "1 rue"},
		"city":    {AddressCity: "Abidjan"},
	} {
		a := addressResponseOf(o)
		if a == nil {
			t.Fatalf("%s only: address missing", name)
		}
	}
	a := addressResponseOf(&ownerDomain.Owner{AddressPostalCode: "01 BP 1", AddressCountry: "CI"})
	if a.PostalCode != "01 BP 1" || a.Country != "CI" {
		t.Fatalf("fields lost: %+v", a)
	}
}

func TestBuildOwnerStatistics(t *testing.T) {
	st := buildOwnerStatistics([]ownerDomain.OwnerStatsRow{
		{Status: "active", OwnerType: "individual", Current: 8, Previous: 6},
		{Status: "active", OwnerType: "company", Current: 2, Previous: 2},
		{Status: "inactive", OwnerType: "individual", Current: 1, Previous: 0},
	})
	if st.Total.Count != 11 || st.Total.PreviousMonth != 8 || st.Total.Change != 3 {
		t.Fatalf("total = %+v", st.Total)
	}
	if st.Total.ChangePercent == nil || *st.Total.ChangePercent != 37.5 {
		t.Fatalf("total percent = %v", st.Total.ChangePercent)
	}
	if got := st.ByStatus["active"]; got.Count != 10 || got.PreviousMonth != 8 {
		t.Fatalf("active = %+v", got)
	}
	if got := st.ByStatus["inactive"]; got.Count != 1 || got.ChangePercent != nil {
		t.Fatalf("inactive = %+v (no percent when nothing last month)", got)
	}
	if got := st.ByOwnerType["individual"]; got.Count != 9 || got.PreviousMonth != 6 {
		t.Fatalf("individual = %+v", got)
	}
	if st.ByOwnerType["company"].Count != 2 {
		t.Fatalf("company = %+v", st.ByOwnerType["company"])
	}
}
