package services

import (
	"context"
	"errors"
	"testing"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

type fakeRenterPort struct {
	emailByRenter map[string]string // renter_id -> email (success)
	failFor       map[string]bool   // renter_id -> force error
	invitations   []RenterInvitationItem

	// Revoke/Resend routing spies.
	cancelledRenterID domain.ID
	cancelErr         error
	resentRenterID    domain.ID
	resentActedBy     domain.ID
	resendErr         error
}

func (f *fakeRenterPort) CancelRenterInvitation(_ context.Context, _, renterID domain.ID) error {
	f.cancelledRenterID = renterID
	return f.cancelErr
}

func (f *fakeRenterPort) ResendRenterInvitation(_ context.Context, _, renterID, actedBy domain.ID) error {
	f.resentRenterID = renterID
	f.resentActedBy = actedBy
	return f.resendErr
}

func (f *fakeRenterPort) SendRenterInvitation(_ context.Context, _, renterID, _ domain.ID) (string, error) {
	if f.failFor[renterID.String()] {
		return "", errors.New("renter already has a linked user account")
	}
	return f.emailByRenter[renterID.String()], nil
}

// ValidateToken and PublicAcceptToken are not exercised by the facade tests
// (those cover Create/CreateBulk/List routing) — the canonical-endpoint
// fallback behavior lives in TeamInvitationHandler and is covered separately
// (team_invitation_handler_test.go). Stub implementations satisfy the
// interface here.
func (f *fakeRenterPort) ValidateToken(_ context.Context, _ string) (bool, *RenterTokenDetails, error) {
	return false, nil, nil
}

func (f *fakeRenterPort) PublicAcceptToken(_ context.Context, _, _, _, _, _ string) (bool, *userDomain.User, error) {
	return false, nil, nil
}

func (f *fakeRenterPort) ListRenterInvitations(_ context.Context, _ domain.ID, status string) ([]RenterInvitationItem, error) {
	if status == "" {
		return f.invitations, nil
	}
	out := make([]RenterInvitationItem, 0, len(f.invitations))
	for _, inv := range f.invitations {
		if inv.Status == status {
			out = append(out, inv)
		}
	}
	return out, nil
}

// --- noopLogger: a domain.Logger that does nothing, for tests that must
// construct a real *TeamInvitationService (which logs unconditionally). ---

type noopLogger struct{}

func (noopLogger) Debug(string, ...domain.Field)      {}
func (noopLogger) Info(string, ...domain.Field)       {}
func (noopLogger) Warn(string, ...domain.Field)       {}
func (noopLogger) Error(string, ...domain.Field)      {}
func (noopLogger) Fatal(string, ...domain.Field)      {}
func (noopLogger) With(...domain.Field) domain.Logger { return noopLogger{} }

// --- fakeOwnerEligibilityPort: configurable OwnerEligibilityPort ---

type fakeOwnerEligibilityPort struct {
	ok     bool
	reason string
	err    error
	name   string
}

func (f *fakeOwnerEligibilityPort) IsOwnerInvitable(_ context.Context, _, _ domain.ID) (bool, string, error) {
	return f.ok, f.reason, f.err
}

func (f *fakeOwnerEligibilityPort) OwnerName(_ context.Context, _, _ domain.ID) (string, bool) {
	return f.name, f.name != ""
}

// --- minimal fakes to build a real *TeamInvitationService for Create/List
// routing tests. Each embeds the real interface (nil) so only the methods a
// given test path exercises need overriding; any other call panics loudly
// rather than silently succeeding. ---

type fakeTeamInvitationRepoForFacade struct {
	TeamInvitationRepository
	createFn               func(ctx context.Context, inv *userDomain.TeamInvitation) error
	findByEmailAndTenantFn func(ctx context.Context, email domain.Email, tenantID domain.ID) ([]*userDomain.TeamInvitation, error)
	listFn                 func(ctx context.Context, tenantID domain.ID, filters InvitationFilters) ([]*userDomain.TeamInvitation, error)
	findByIDFn             func(ctx context.Context, id, tenantID domain.ID) (*userDomain.TeamInvitation, error)
	updateFn               func(ctx context.Context, inv *userDomain.TeamInvitation) error
}

func (f *fakeTeamInvitationRepoForFacade) FindByID(ctx context.Context, id, tenantID domain.ID) (*userDomain.TeamInvitation, error) {
	if f.findByIDFn != nil {
		return f.findByIDFn(ctx, id, tenantID)
	}
	return nil, errors.New("not found")
}

func (f *fakeTeamInvitationRepoForFacade) Update(ctx context.Context, inv *userDomain.TeamInvitation) error {
	if f.updateFn != nil {
		return f.updateFn(ctx, inv)
	}
	return nil
}

func (f *fakeTeamInvitationRepoForFacade) Create(ctx context.Context, inv *userDomain.TeamInvitation) error {
	if f.createFn != nil {
		return f.createFn(ctx, inv)
	}
	return nil
}

func (f *fakeTeamInvitationRepoForFacade) FindByEmailAndTenant(ctx context.Context, email domain.Email, tenantID domain.ID) ([]*userDomain.TeamInvitation, error) {
	if f.findByEmailAndTenantFn != nil {
		return f.findByEmailAndTenantFn(ctx, email, tenantID)
	}
	return nil, nil
}

func (f *fakeTeamInvitationRepoForFacade) List(ctx context.Context, tenantID domain.ID, filters InvitationFilters) ([]*userDomain.TeamInvitation, error) {
	if f.listFn != nil {
		return f.listFn(ctx, tenantID, filters)
	}
	return nil, nil
}

type fakeUserRepoForFacade struct {
	userDomain.UserRepository
}

func (f *fakeUserRepoForFacade) FindByEmail(_ context.Context, _ domain.Email, _ domain.ID) (*userDomain.User, error) {
	return nil, errors.New("not found")
}

func (f *fakeUserRepoForFacade) FindByID(_ context.Context, _ domain.ID) (*userDomain.User, error) {
	return nil, errors.New("not found")
}

type fakeRoleRepoForFacade struct {
	userDomain.RoleRepository
}

func (f *fakeRoleRepoForFacade) FindBySlug(_ context.Context, _ domain.ID, slug string) (*userDomain.Role, error) {
	return &userDomain.Role{Name: slug, Slug: slug}, nil
}

type fakeTeamEmailServiceForFacade struct{}

func (fakeTeamEmailServiceForFacade) SendInvitationEmail(_ context.Context, _, _, _, _, _, _ string) error {
	return nil
}

// buildTeamServiceForFacade wires a real *TeamInvitationService over the fakes
// above, so facade.Create/List tests exercise the real staff/owner routing
// path (not just the renter delegate).
func buildTeamServiceForFacade(repo *fakeTeamInvitationRepoForFacade) *TeamInvitationService {
	return NewTeamInvitationService(
		repo,
		&fakeUserRepoForFacade{},
		&fakeRoleRepoForFacade{},
		fakeTeamEmailServiceForFacade{},
		nil, // no tx writer — exercises the direct-email fallback path
		noopLogger{},
		"http://localhost:3000",
	)
}

func TestInvitationFacade_Create_RoutesRenterToPort(t *testing.T) {
	rid := domain.NewID()
	port := &fakeRenterPort{emailByRenter: map[string]string{rid.String(): "renter@example.com"}}
	f := NewInvitationFacade(nil, nil)
	f.SetRenterPort(port)

	sum, err := f.Create(context.Background(), UnifiedCreateRequest{
		PartyType: userDomain.PartyTypeRenter,
		PartyID:   rid,
		TenantID:  domain.NewID(),
		InvitedBy: domain.NewID(),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if sum.PartyType != userDomain.PartyTypeRenter || sum.Target != "renter@example.com" || sum.Status != "pending" {
		t.Fatalf("unexpected summary: %+v", sum)
	}
}

func TestInvitationFacade_Create_RenterRequiresPortAndPartyID(t *testing.T) {
	// No renter port wired.
	f := NewInvitationFacade(nil, nil)
	if _, err := f.Create(context.Background(), UnifiedCreateRequest{PartyType: userDomain.PartyTypeRenter, PartyID: domain.NewID()}); err == nil {
		t.Fatalf("expected error when renter port is not wired")
	}
	// Port wired but no party_id.
	f.SetRenterPort(&fakeRenterPort{})
	if _, err := f.Create(context.Background(), UnifiedCreateRequest{PartyType: userDomain.PartyTypeRenter}); err == nil {
		t.Fatalf("expected error when renter party_id is missing")
	}
}

func TestInvitationFacade_CreateBulk_PartialSuccess(t *testing.T) {
	ok, bad := domain.NewID(), domain.NewID()
	port := &fakeRenterPort{
		emailByRenter: map[string]string{ok.String(): "ok@example.com"},
		failFor:       map[string]bool{bad.String(): true},
	}
	f := NewInvitationFacade(nil, nil)
	f.SetRenterPort(port)

	res := f.CreateBulk(context.Background(), []UnifiedCreateRequest{
		{PartyType: userDomain.PartyTypeRenter, PartyID: ok, TenantID: domain.NewID(), InvitedBy: domain.NewID()},
		{PartyType: userDomain.PartyTypeRenter, PartyID: bad, TenantID: domain.NewID(), InvitedBy: domain.NewID()},
	})

	if len(res.Successful) != 1 || res.Successful[0].Target != "ok@example.com" {
		t.Fatalf("expected 1 success (ok@example.com), got %+v", res.Successful)
	}
	if len(res.Failed) != 1 || res.Failed[0].Target != bad.String() || res.Failed[0].PartyType != userDomain.PartyTypeRenter {
		t.Fatalf("expected 1 failure for the bad renter, got %+v", res.Failed)
	}
}

func TestEnrichForParty_OwnerInjectsOwnerID(t *testing.T) {
	oid := domain.NewID()

	// party_type=owner + party_id -> metadata.owner_id injected (routes to the
	// owner classification + owner-backfill linker through the team engine).
	m := enrichForParty(userDomain.PartyTypeOwner, oid, nil)
	if m["owner_id"] != oid.String() {
		t.Fatalf("expected owner_id=%s, got %v", oid.String(), m["owner_id"])
	}

	// staff -> no injection.
	if m2 := enrichForParty(userDomain.PartyTypeStaff, domain.NewID(), nil); m2 != nil {
		t.Fatalf("expected no metadata for staff, got %v", m2)
	}

	// explicit owner_id preserved.
	m3 := enrichForParty(userDomain.PartyTypeOwner, oid, map[string]interface{}{"owner_id": "existing"})
	if m3["owner_id"] != "existing" {
		t.Fatalf("expected existing owner_id preserved, got %v", m3["owner_id"])
	}
}

func TestEnrichForParty_VendorInfra(t *testing.T) {
	vid := domain.NewID()
	// Vendor (not active yet): classification + vendor_id recorded so PartyType()
	// resolves "vendor" and a VendorLinker can be added at activation.
	m := enrichForParty(userDomain.PartyTypeVendor, vid, nil)
	if m["party_type"] != userDomain.PartyTypeVendor {
		t.Fatalf("expected party_type=vendor, got %v", m["party_type"])
	}
	if m["vendor_id"] != vid.String() {
		t.Fatalf("expected vendor_id=%s, got %v", vid.String(), m["vendor_id"])
	}
	// The recorded metadata classifies the invitation as vendor.
	inv := &userDomain.TeamInvitation{Metadata: m}
	if inv.PartyType() != userDomain.PartyTypeVendor {
		t.Fatalf("expected TeamInvitation.PartyType()=vendor, got %s", inv.PartyType())
	}
}

func TestInvitationFacade_Create_VendorRejected(t *testing.T) {
	// Vendors are not activated yet — rejected before touching the team engine
	// (f.team is nil here to prove the vendor branch never reaches it).
	f := NewInvitationFacade(nil, noopLogger{})
	_, err := f.Create(context.Background(), UnifiedCreateRequest{
		PartyType: userDomain.PartyTypeVendor,
		PartyID:   domain.NewID(),
		TenantID:  domain.NewID(),
		InvitedBy: domain.NewID(),
	})
	if err == nil {
		t.Fatalf("expected vendor invitations to be rejected")
	}
}

func TestInvitationFacade_Create_OwnerRejectedWhenNotEligible(t *testing.T) {
	// Eligibility gate rejects before touching the team engine (f.team is nil
	// here to prove it).
	f := NewInvitationFacade(nil, noopLogger{})
	f.SetOwnerEligibilityPort(&fakeOwnerEligibilityPort{ok: false, reason: "owner is not active"})

	_, err := f.Create(context.Background(), UnifiedCreateRequest{
		PartyType: userDomain.PartyTypeOwner,
		Email:     "owner@example.com",
		Role:      "property_owner",
		PartyID:   domain.NewID(),
		TenantID:  domain.NewID(),
		InvitedBy: domain.NewID(),
	})
	if err == nil {
		t.Fatalf("expected owner invitation to be rejected when not eligible")
	}
	if ve, ok := err.(*domain.ValidationError); !ok || ve.Message != "owner is not active" {
		t.Fatalf("expected validation error carrying the reason, got %v", err)
	}
}

func TestInvitationFacade_Create_OwnerAllowedWhenEligible(t *testing.T) {
	tenantID := domain.NewID()
	repo := &fakeTeamInvitationRepoForFacade{}
	team := buildTeamServiceForFacade(repo)

	f := NewInvitationFacade(team, noopLogger{})
	f.SetOwnerEligibilityPort(&fakeOwnerEligibilityPort{ok: true})

	oid := domain.NewID()
	sum, err := f.Create(context.Background(), UnifiedCreateRequest{
		PartyType: userDomain.PartyTypeOwner,
		Email:     "owner@example.com",
		Role:      "property_owner",
		PartyID:   oid,
		TenantID:  tenantID,
		InvitedBy: domain.NewID(),
	})
	if err != nil {
		t.Fatalf("expected owner invitation to succeed when eligible, got %v", err)
	}
	if sum.PartyType != userDomain.PartyTypeOwner || sum.Target != "owner@example.com" {
		t.Fatalf("unexpected summary: %+v", sum)
	}
}

func TestInvitationFacade_Revoke_RoutesRenterToPort(t *testing.T) {
	rid := domain.NewID()
	port := &fakeRenterPort{}
	f := NewInvitationFacade(nil, noopLogger{})
	f.SetRenterPort(port)

	err := f.Revoke(context.Background(), UnifiedActionRequest{
		PartyType: userDomain.PartyTypeRenter,
		ID:        rid,
		TenantID:  domain.NewID(),
		ActedBy:   domain.NewID(),
	})
	if err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if port.cancelledRenterID != rid {
		t.Fatalf("expected CancelRenterInvitation called with %s, got %s", rid, port.cancelledRenterID)
	}
}

func TestInvitationFacade_Revoke_RenterRequiresPort(t *testing.T) {
	f := NewInvitationFacade(nil, noopLogger{})
	err := f.Revoke(context.Background(), UnifiedActionRequest{PartyType: userDomain.PartyTypeRenter, ID: domain.NewID()})
	if err == nil {
		t.Fatalf("expected error when renter port is not wired")
	}
}

func TestInvitationFacade_Revoke_RoutesTeamByDefault(t *testing.T) {
	tenantID := domain.NewID()
	invitedBy := domain.NewID()
	email, _ := domain.NewEmail("staff@example.com")
	inv, err := userDomain.NewTeamInvitationWithMetadata(email, "agency_manager", invitedBy, tenantID, nil, "")
	if err != nil {
		t.Fatalf("build invitation: %v", err)
	}

	var updated *userDomain.TeamInvitation
	repo := &fakeTeamInvitationRepoForFacade{
		findByIDFn: func(_ context.Context, _, _ domain.ID) (*userDomain.TeamInvitation, error) { return inv, nil },
		updateFn:   func(_ context.Context, i *userDomain.TeamInvitation) error { updated = i; return nil },
	}
	team := buildTeamServiceForFacade(repo)
	f := NewInvitationFacade(team, noopLogger{})

	revokedBy := domain.NewID()
	if err := f.Revoke(context.Background(), UnifiedActionRequest{
		ID: inv.ID, TenantID: tenantID, ActedBy: revokedBy,
	}); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if updated == nil || updated.Status != userDomain.InvitationStatusRevoked {
		t.Fatalf("expected invitation to be revoked via team engine, got %+v", updated)
	}
}

func TestInvitationFacade_Resend_RoutesRenterToPort(t *testing.T) {
	rid := domain.NewID()
	actedBy := domain.NewID()
	port := &fakeRenterPort{}
	f := NewInvitationFacade(nil, noopLogger{})
	f.SetRenterPort(port)

	err := f.Resend(context.Background(), UnifiedActionRequest{
		PartyType: userDomain.PartyTypeRenter,
		ID:        rid,
		TenantID:  domain.NewID(),
		ActedBy:   actedBy,
	})
	if err != nil {
		t.Fatalf("Resend: %v", err)
	}
	if port.resentRenterID != rid || port.resentActedBy != actedBy {
		t.Fatalf("expected ResendRenterInvitation(renter=%s, actedBy=%s), got renter=%s actedBy=%s",
			rid, actedBy, port.resentRenterID, port.resentActedBy)
	}
}

func TestInvitationFacade_Resend_RoutesTeamByDefault(t *testing.T) {
	tenantID := domain.NewID()
	invitedBy := domain.NewID()
	email, _ := domain.NewEmail("staff@example.com")
	inv, err := userDomain.NewTeamInvitationWithMetadata(email, "agency_manager", invitedBy, tenantID, nil, "")
	if err != nil {
		t.Fatalf("build invitation: %v", err)
	}

	var updateCalls int
	repo := &fakeTeamInvitationRepoForFacade{
		findByIDFn: func(_ context.Context, _, _ domain.ID) (*userDomain.TeamInvitation, error) { return inv, nil },
		updateFn:   func(_ context.Context, _ *userDomain.TeamInvitation) error { updateCalls++; return nil },
	}
	team := buildTeamServiceForFacade(repo)
	f := NewInvitationFacade(team, noopLogger{})

	if err := f.Resend(context.Background(), UnifiedActionRequest{
		PartyType: userDomain.PartyTypeStaff, ID: inv.ID, TenantID: tenantID,
	}); err != nil {
		t.Fatalf("Resend: %v", err)
	}
	if updateCalls == 0 {
		t.Fatalf("expected resend to route through team engine and persist an update")
	}
}

func TestInvitationFacade_List_RoutesTeamAndRenterAndFiltersByPartyType(t *testing.T) {
	tenantID := domain.NewID()
	invitedBy := domain.NewID()

	staffEmail, _ := domain.NewEmail("staff@example.com")
	staffInv, err := userDomain.NewTeamInvitationWithMetadata(staffEmail, "agency_manager", invitedBy, tenantID, nil, "")
	if err != nil {
		t.Fatalf("build staff invitation: %v", err)
	}

	ownerEmail, _ := domain.NewEmail("owner@example.com")
	ownerInv, err := userDomain.NewTeamInvitationWithMetadata(ownerEmail, "property_owner", invitedBy, tenantID,
		map[string]interface{}{"owner_id": domain.NewID().String()}, "")
	if err != nil {
		t.Fatalf("build owner invitation: %v", err)
	}

	repo := &fakeTeamInvitationRepoForFacade{
		listFn: func(_ context.Context, _ domain.ID, _ InvitationFilters) ([]*userDomain.TeamInvitation, error) {
			return []*userDomain.TeamInvitation{staffInv, ownerInv}, nil
		},
	}
	team := buildTeamServiceForFacade(repo)

	renterID := domain.NewID()
	renterPort := &fakeRenterPort{
		invitations: []RenterInvitationItem{
			{RenterID: renterID, Email: "renter@example.com", Status: "pending"},
		},
	}

	f := NewInvitationFacade(team, noopLogger{})
	f.SetRenterPort(renterPort)

	// No filter: all three rows (staff, owner, renter).
	all, err := f.List(context.Background(), UnifiedListRequest{TenantID: tenantID})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("expected 3 items with no filter, got %d: %+v", len(all), all)
	}

	// party_type=owner: team side only, filtered to the owner row.
	ownerOnly, err := f.List(context.Background(), UnifiedListRequest{TenantID: tenantID, PartyType: userDomain.PartyTypeOwner})
	if err != nil {
		t.Fatalf("List(owner): %v", err)
	}
	if len(ownerOnly) != 1 || ownerOnly[0].PartyType != userDomain.PartyTypeOwner || ownerOnly[0].Email != "owner@example.com" {
		t.Fatalf("expected 1 owner row, got %+v", ownerOnly)
	}

	// party_type=renter: renter side only, team side skipped entirely.
	renterOnly, err := f.List(context.Background(), UnifiedListRequest{TenantID: tenantID, PartyType: userDomain.PartyTypeRenter})
	if err != nil {
		t.Fatalf("List(renter): %v", err)
	}
	if len(renterOnly) != 1 || renterOnly[0].PartyType != userDomain.PartyTypeRenter || renterOnly[0].ID != renterID.String() {
		t.Fatalf("expected 1 renter row, got %+v", renterOnly)
	}
}
