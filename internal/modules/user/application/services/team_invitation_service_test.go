package services_test

import (
	"context"
	"errors"
	"testing"

	"maagi/internal/modules/user/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Minimal mock implementations
// ---------------------------------------------------------------------------

// --- TeamInvitationRepository mock ---

type mockInvitationRepo struct {
	findByTokenFn func(ctx context.Context, token string) (*userDomain.TeamInvitation, error)
	updateFn      func(ctx context.Context, inv *userDomain.TeamInvitation) error
}

func (m *mockInvitationRepo) Create(ctx context.Context, inv *userDomain.TeamInvitation) error {
	return nil
}
func (m *mockInvitationRepo) FindByID(ctx context.Context, id, tenantID domain.ID) (*userDomain.TeamInvitation, error) {
	return nil, errors.New("not implemented")
}
func (m *mockInvitationRepo) FindByToken(ctx context.Context, token string) (*userDomain.TeamInvitation, error) {
	if m.findByTokenFn != nil {
		return m.findByTokenFn(ctx, token)
	}
	return nil, errors.New("not found")
}
func (m *mockInvitationRepo) FindByEmailAndTenant(ctx context.Context, email domain.Email, tenantID domain.ID) ([]*userDomain.TeamInvitation, error) {
	return nil, nil
}
func (m *mockInvitationRepo) List(ctx context.Context, tenantID domain.ID, filters services.InvitationFilters) ([]*userDomain.TeamInvitation, error) {
	return nil, nil
}
func (m *mockInvitationRepo) Update(ctx context.Context, inv *userDomain.TeamInvitation) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, inv)
	}
	return nil
}
func (m *mockInvitationRepo) Delete(ctx context.Context, id, tenantID domain.ID) error { return nil }
func (m *mockInvitationRepo) DeleteExpired(ctx context.Context) error                  { return nil }

// --- UserRepository mock ---

type mockUserRepo struct {
	findByEmailFn       func(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error)
	findByEmailGlobalFn func(ctx context.Context, email domain.Email) (*userDomain.User, error)
	createFn            func(ctx context.Context, user *userDomain.User) error
	updateFn            func(ctx context.Context, user *userDomain.User) error
}

func (m *mockUserRepo) FindByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error) {
	if m.findByEmailFn != nil {
		return m.findByEmailFn(ctx, email, tenantID)
	}
	return nil, errors.New("not found")
}
func (m *mockUserRepo) FindByEmailGlobal(ctx context.Context, email domain.Email) (*userDomain.User, error) {
	if m.findByEmailGlobalFn != nil {
		return m.findByEmailGlobalFn(ctx, email)
	}
	return nil, errors.New("not found")
}
func (m *mockUserRepo) FindAllByEmail(ctx context.Context, email domain.Email) ([]*userDomain.User, error) {
	return nil, nil
}
func (m *mockUserRepo) FindByID(ctx context.Context, id domain.ID) (*userDomain.User, error) {
	return nil, errors.New("not implemented")
}
func (m *mockUserRepo) FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.User, error) {
	return nil, nil
}
func (m *mockUserRepo) Create(ctx context.Context, user *userDomain.User) error {
	if m.createFn != nil {
		return m.createFn(ctx, user)
	}
	return nil
}
func (m *mockUserRepo) Update(ctx context.Context, user *userDomain.User) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, user)
	}
	return nil
}
func (m *mockUserRepo) Delete(ctx context.Context, id domain.ID) error { return nil }
func (m *mockUserRepo) List(ctx context.Context, limit, offset int) ([]*userDomain.User, error) {
	return nil, nil
}
func (m *mockUserRepo) Count(ctx context.Context) (int64, error) { return 0, nil }
func (m *mockUserRepo) CountAgencyStaff(ctx context.Context, tenantID domain.ID) (int64, error) {
	return 0, nil
}
func (m *mockUserRepo) FindActiveUsersByRole(ctx context.Context, roleSlug string) ([]*userDomain.User, error) {
	return nil, nil
}
func (m *mockUserRepo) FindByIDs(ctx context.Context, ids []domain.ID) ([]*userDomain.User, error) {
	return nil, nil
}
func (m *mockUserRepo) UpdateLastLoginAt(ctx context.Context, userID domain.ID) error { return nil }

// --- RoleRepository mock ---

type mockRoleRepo struct {
	findBySlugFn func(ctx context.Context, tenantID domain.ID, slug string) (*userDomain.Role, error)
}

func (m *mockRoleRepo) FindBySlug(ctx context.Context, tenantID domain.ID, slug string) (*userDomain.Role, error) {
	if m.findBySlugFn != nil {
		return m.findBySlugFn(ctx, tenantID, slug)
	}
	return nil, errors.New("not found")
}
func (m *mockRoleRepo) FindByID(ctx context.Context, id domain.ID) (*userDomain.Role, error) {
	return nil, errors.New("not implemented")
}
func (m *mockRoleRepo) FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.Role, error) {
	return nil, nil
}
func (m *mockRoleRepo) FindByCategory(ctx context.Context, tenantID domain.ID, category string) ([]*userDomain.Role, error) {
	return nil, nil
}
func (m *mockRoleRepo) Create(ctx context.Context, role *userDomain.Role) error { return nil }
func (m *mockRoleRepo) Update(ctx context.Context, role *userDomain.Role) error { return nil }
func (m *mockRoleRepo) Delete(ctx context.Context, id domain.ID) error          { return nil }
func (m *mockRoleRepo) List(ctx context.Context, limit, offset int) ([]*userDomain.Role, error) {
	return nil, nil
}
func (m *mockRoleRepo) AssignPermission(ctx context.Context, roleID domain.ID, perm userDomain.Permission) error {
	return nil
}
func (m *mockRoleRepo) AttachPermissionByID(ctx context.Context, roleID, permissionID domain.ID) error {
	return nil
}
func (m *mockRoleRepo) ListAttachedPermissionIDs(ctx context.Context, roleID domain.ID) ([]domain.ID, error) {
	return nil, nil
}
func (m *mockRoleRepo) RemovePermission(ctx context.Context, roleID, permID domain.ID) error {
	return nil
}
func (m *mockRoleRepo) GetEffectivePermissions(ctx context.Context, roleID domain.ID) ([]string, error) {
	return nil, nil
}
func (m *mockRoleRepo) ListRolePermissionsBypassRLS(ctx context.Context, roleID domain.ID) ([]userDomain.Permission, error) {
	return nil, nil
}
func (m *mockRoleRepo) FindSystemRoles(ctx context.Context) ([]*userDomain.Role, error) {
	return nil, nil
}
func (m *mockRoleRepo) GetUserCountsByRoleIDs(ctx context.Context, tenantID domain.ID, roleIDs []domain.ID) (map[domain.ID]int, error) {
	return nil, nil
}

func (m *mockRoleRepo) GetPermissionCountsByRoleIDs(ctx context.Context, roleIDs []domain.ID) (map[domain.ID]int, error) {
	return nil, nil
}

// --- TenantMembershipRepository mock ---

type mockMembershipRepo struct {
	createFn func(ctx context.Context, m *userDomain.TenantMembership) error
	created  []*userDomain.TenantMembership
}

func (m *mockMembershipRepo) Create(ctx context.Context, membership *userDomain.TenantMembership) error {
	if m.createFn != nil {
		return m.createFn(ctx, membership)
	}
	m.created = append(m.created, membership)
	return nil
}
func (m *mockMembershipRepo) FindByUserID(ctx context.Context, userID domain.ID) ([]*userDomain.TenantMembership, error) {
	return nil, nil
}
func (m *mockMembershipRepo) FindByUserAndTenant(ctx context.Context, userID, tenantID domain.ID) (*userDomain.TenantMembership, error) {
	return nil, domain.ErrNotFound
}
func (m *mockMembershipRepo) FindActiveByEmail(ctx context.Context, email string) ([]*userDomain.TenantMembership, error) {
	return nil, nil
}
func (m *mockMembershipRepo) UpdateStatus(ctx context.Context, id domain.ID, status string) error {
	return nil
}

// --- Email service stub ---

type stubEmailService struct{}

func (s *stubEmailService) SendInvitationEmail(_ context.Context, email, invitationURL, inviterName, agencyName, roleName, locale string) error {
	return nil
}

// --- Logger stub ---

type stubLogger struct{}

func (l *stubLogger) Debug(msg string, fields ...domain.Field)  {}
func (l *stubLogger) Info(msg string, fields ...domain.Field)   {}
func (l *stubLogger) Warn(msg string, fields ...domain.Field)   {}
func (l *stubLogger) Error(msg string, fields ...domain.Field)  {}
func (l *stubLogger) Fatal(msg string, fields ...domain.Field)  {}
func (l *stubLogger) With(fields ...domain.Field) domain.Logger { return l }

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// buildTestInvitation creates a pending, non-expired TeamInvitation for testing.
func buildTestInvitation(email, roleSlug string, tenantID domain.ID) *userDomain.TeamInvitation {
	em, _ := domain.NewEmail(email)
	inv, _ := userDomain.NewTeamInvitation(em, roleSlug, domain.NewID(), tenantID)
	return inv
}

// buildOwnerTestInvitation creates a pending, non-expired TeamInvitation whose
// metadata carries an owner_id, so TeamInvitation.PartyType() resolves to
// "owner" — exercising the registry dispatch path registered via
// RegisterLinker("owner", ...).
func buildOwnerTestInvitation(email, roleSlug string, tenantID domain.ID) *userDomain.TeamInvitation {
	em, _ := domain.NewEmail(email)
	metadata := domain.JSONMap{"owner_id": domain.NewID().String()}
	inv, _ := userDomain.NewTeamInvitationWithMetadata(em, roleSlug, domain.NewID(), tenantID, metadata, "")
	return inv
}

// buildTestRole creates a minimal Role value for testing.
func buildTestRole(slug string) *userDomain.Role {
	id := domain.NewID()
	r := &userDomain.Role{
		Name: slug,
		Slug: slug,
	}
	r.AggregateRoot = domain.NewAggregateRoot(id, domain.NewID(), domain.NewID())
	return r
}

// buildActiveUser creates a minimal active User value (no DB required).
func buildActiveUser(email string, tenantID domain.ID) *userDomain.User {
	em, _ := domain.NewEmail(email)
	user, _ := userDomain.NewUser(em, "Password123!", "Test", "User", tenantID)
	return user
}

// buildPendingUser returns a user in pending status.
func buildPendingUser(email string, tenantID domain.ID) *userDomain.User {
	user := buildActiveUser(email, tenantID)
	user.Status = userDomain.UserStatusPending
	return user
}

// buildService creates a TeamInvitationService with mocked dependencies.
// Pass nil for membershipRepo to test without auto-link.
func buildService(
	invRepo services.TeamInvitationRepository,
	uRepo userDomain.UserRepository,
	rRepo userDomain.RoleRepository,
	mRepo userDomain.TenantMembershipRepository,
) *services.TeamInvitationService {
	svc := services.NewTeamInvitationService(
		invRepo,
		uRepo,
		rRepo,
		&stubEmailService{},
		nil, // no tx writer needed for these tests (direct-email fallback path)
		&stubLogger{},
		"http://localhost:3000",
	)
	if mRepo != nil {
		svc.SetMembershipRepo(mRepo)
	}
	return svc
}

// ---------------------------------------------------------------------------
// Test: existing active user triggers membership creation (not a new user)
// ---------------------------------------------------------------------------

func TestAcceptInvitation_ExistingActiveUser_CreatesMembership(t *testing.T) {
	tenantID := domain.NewID()
	roleSlug := "agency_manager"
	role := buildTestRole(roleSlug)
	inv := buildTestInvitation("existing@example.com", roleSlug, tenantID)

	// Active user found in another tenant
	otherTenantID := domain.NewID()
	existingUser := buildActiveUser("existing@example.com", otherTenantID)

	membershipCreated := false
	membershipRepo := &mockMembershipRepo{
		createFn: func(_ context.Context, m *userDomain.TenantMembership) error {
			membershipCreated = true
			// Verify membership links the existing user to the new tenant
			if m.UserID != existingUser.GetID() {
				t.Errorf("membership UserID mismatch: got %s, want %s", m.UserID, existingUser.GetID())
			}
			if m.TenantID != tenantID {
				t.Errorf("membership TenantID mismatch: got %s, want %s", m.TenantID, tenantID)
			}
			if m.RoleID == nil || *m.RoleID != role.ID {
				t.Errorf("membership RoleID mismatch")
			}
			if m.Status != userDomain.MembershipStatusActive {
				t.Errorf("membership Status = %s, want active", m.Status)
			}
			return nil
		},
	}

	userCreated := false
	invitationUpdated := false

	svc := buildService(
		&mockInvitationRepo{
			findByTokenFn: func(_ context.Context, token string) (*userDomain.TeamInvitation, error) {
				return inv, nil
			},
			updateFn: func(_ context.Context, i *userDomain.TeamInvitation) error {
				invitationUpdated = true
				if i.Status != userDomain.InvitationStatusAccepted {
					t.Errorf("invitation Status = %s, want accepted", i.Status)
				}
				return nil
			},
		},
		&mockUserRepo{
			// Tenant-scoped lookup: user NOT found in new tenant
			findByEmailFn: func(_ context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error) {
				return nil, errors.New("not found")
			},
			// Global lookup: user found in another tenant
			findByEmailGlobalFn: func(_ context.Context, email domain.Email) (*userDomain.User, error) {
				return existingUser, nil
			},
			createFn: func(_ context.Context, u *userDomain.User) error {
				userCreated = true
				return nil
			},
		},
		&mockRoleRepo{
			findBySlugFn: func(_ context.Context, _ domain.ID, slug string) (*userDomain.Role, error) {
				return role, nil
			},
		},
		membershipRepo,
	)

	// Auto-link: send only the token (no name, no password) — triggers the auto-link path
	user, err := svc.AcceptInvitation(context.Background(), services.AcceptInvitationRequest{
		Token: inv.Token,
	})

	if err != nil {
		t.Fatalf("AcceptInvitation returned unexpected error: %v", err)
	}
	if user == nil {
		t.Fatal("AcceptInvitation returned nil user")
	}
	if user.GetID() != existingUser.GetID() {
		t.Errorf("returned user ID = %s, want existing user ID %s", user.GetID(), existingUser.GetID())
	}
	if !membershipCreated {
		t.Error("expected membership to be created, but it was not")
	}
	if userCreated {
		t.Error("expected no new user to be created, but userRepo.Create was called")
	}
	if !invitationUpdated {
		t.Error("expected invitation to be updated to accepted, but it was not")
	}
}

// ---------------------------------------------------------------------------
// Test: brand-new user (no existing account anywhere) creates a user record
// ---------------------------------------------------------------------------

func TestAcceptInvitation_NewUser_CreatesUser(t *testing.T) {
	tenantID := domain.NewID()
	roleSlug := "renter"
	role := buildTestRole(roleSlug)
	inv := buildTestInvitation("newuser@example.com", roleSlug, tenantID)

	userCreated := false
	membershipRepo := &mockMembershipRepo{}

	svc := buildService(
		&mockInvitationRepo{
			findByTokenFn: func(_ context.Context, token string) (*userDomain.TeamInvitation, error) {
				return inv, nil
			},
		},
		&mockUserRepo{
			// Not found in tenant scope
			findByEmailFn: func(_ context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error) {
				return nil, errors.New("not found")
			},
			// Not found globally either
			findByEmailGlobalFn: func(_ context.Context, email domain.Email) (*userDomain.User, error) {
				return nil, errors.New("not found")
			},
			createFn: func(_ context.Context, u *userDomain.User) error {
				userCreated = true
				return nil
			},
		},
		&mockRoleRepo{
			findBySlugFn: func(_ context.Context, _ domain.ID, slug string) (*userDomain.Role, error) {
				return role, nil
			},
		},
		membershipRepo,
	)

	user, err := svc.AcceptInvitation(context.Background(), services.AcceptInvitationRequest{
		Token:     inv.Token,
		FirstName: "New",
		LastName:  "User",
		Password:  "Password123!",
	})

	if err != nil {
		t.Fatalf("AcceptInvitation returned unexpected error: %v", err)
	}
	if user == nil {
		t.Fatal("AcceptInvitation returned nil user")
	}
	if !userCreated {
		t.Error("expected new user to be created, but userRepo.Create was not called")
	}
	if len(membershipRepo.created) != 1 {
		t.Errorf("expected a home-tenant membership to be created for the new user, got %d", len(membershipRepo.created))
	}
}

// ---------------------------------------------------------------------------
// Test: existing user in PENDING status should NOT trigger auto-link
// ---------------------------------------------------------------------------

func TestAcceptInvitation_ExistingPendingUser_CreatesNewUser(t *testing.T) {
	tenantID := domain.NewID()
	roleSlug := "service_provider"
	role := buildTestRole(roleSlug)
	inv := buildTestInvitation("pending@example.com", roleSlug, tenantID)

	otherTenantID := domain.NewID()
	pendingUser := buildPendingUser("pending@example.com", otherTenantID)

	userCreated := false
	membershipRepo := &mockMembershipRepo{}

	svc := buildService(
		&mockInvitationRepo{
			findByTokenFn: func(_ context.Context, token string) (*userDomain.TeamInvitation, error) {
				return inv, nil
			},
		},
		&mockUserRepo{
			// Not found in tenant scope
			findByEmailFn: func(_ context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error) {
				return nil, errors.New("not found")
			},
			// Global lookup returns a pending (non-active) user
			findByEmailGlobalFn: func(_ context.Context, email domain.Email) (*userDomain.User, error) {
				return pendingUser, nil
			},
			createFn: func(_ context.Context, u *userDomain.User) error {
				userCreated = true
				return nil
			},
		},
		&mockRoleRepo{
			findBySlugFn: func(_ context.Context, _ domain.ID, slug string) (*userDomain.Role, error) {
				return role, nil
			},
		},
		membershipRepo,
	)

	user, err := svc.AcceptInvitation(context.Background(), services.AcceptInvitationRequest{
		Token:     inv.Token,
		FirstName: "Pending",
		LastName:  "User",
		Password:  "Password123!",
	})

	if err != nil {
		t.Fatalf("AcceptInvitation returned unexpected error: %v", err)
	}
	if user == nil {
		t.Fatal("AcceptInvitation returned nil user")
	}
	if !userCreated {
		t.Error("expected a new user to be created for a pending existing user, but Create was not called")
	}
	if len(membershipRepo.created) != 1 {
		t.Errorf("expected a home-tenant membership to be created for the new user, got %d", len(membershipRepo.created))
	}
}

// ---------------------------------------------------------------------------
// Test: ValidateInvitationToken sets existing_user=true for active accounts
// ---------------------------------------------------------------------------

func TestValidateInvitationToken_ExistingActiveUser_SetsFlag(t *testing.T) {
	tenantID := domain.NewID()
	roleSlug := "agency_manager"
	inv := buildTestInvitation("known@example.com", roleSlug, tenantID)

	otherTenantID := domain.NewID()
	existingUser := buildActiveUser("known@example.com", otherTenantID)

	svc := buildService(
		&mockInvitationRepo{
			findByTokenFn: func(_ context.Context, token string) (*userDomain.TeamInvitation, error) {
				return inv, nil
			},
		},
		&mockUserRepo{
			findByEmailGlobalFn: func(_ context.Context, email domain.Email) (*userDomain.User, error) {
				return existingUser, nil
			},
			findByEmailFn: func(_ context.Context, email domain.Email, tID domain.ID) (*userDomain.User, error) {
				return nil, errors.New("not found")
			},
		},
		&mockRoleRepo{
			findBySlugFn: func(_ context.Context, _ domain.ID, slug string) (*userDomain.Role, error) {
				return buildTestRole(slug), nil
			},
		},
		nil, // membershipRepo not needed for validate
	)

	resp, err := svc.ValidateInvitationToken(context.Background(), inv.Token)
	if err != nil {
		t.Fatalf("ValidateInvitationToken returned unexpected error: %v", err)
	}
	if !resp.ExistingUser {
		t.Error("expected ExistingUser=true for an active account in another tenant")
	}
	// A user created with NewUser has a real bcrypt hash, so RequiresAuth should be false
	if resp.RequiresAuth {
		t.Error("expected RequiresAuth=false when user has a real password hash")
	}
}

// ---------------------------------------------------------------------------
// Test: ValidateInvitationToken sets existing_user=false for unknown emails
// ---------------------------------------------------------------------------

func TestValidateInvitationToken_NewEmail_ExistingUserFalse(t *testing.T) {
	tenantID := domain.NewID()
	roleSlug := "renter"
	inv := buildTestInvitation("brand-new@example.com", roleSlug, tenantID)

	svc := buildService(
		&mockInvitationRepo{
			findByTokenFn: func(_ context.Context, token string) (*userDomain.TeamInvitation, error) {
				return inv, nil
			},
		},
		&mockUserRepo{
			findByEmailGlobalFn: func(_ context.Context, email domain.Email) (*userDomain.User, error) {
				return nil, errors.New("not found")
			},
		},
		&mockRoleRepo{
			findBySlugFn: func(_ context.Context, _ domain.ID, slug string) (*userDomain.Role, error) {
				return buildTestRole(slug), nil
			},
		},
		nil,
	)

	resp, err := svc.ValidateInvitationToken(context.Background(), inv.Token)
	if err != nil {
		t.Fatalf("ValidateInvitationToken returned unexpected error: %v", err)
	}
	if resp.ExistingUser {
		t.Error("expected ExistingUser=false for an unknown email")
	}
	if resp.RequiresAuth {
		t.Error("expected RequiresAuth=false for an unknown email")
	}
}

// ---------------------------------------------------------------------------
// Test: RequiresAuth is true when password hash looks auto-generated
// ---------------------------------------------------------------------------

func TestValidateInvitationToken_PasswordlessUser_RequiresAuth(t *testing.T) {
	tenantID := domain.NewID()
	roleSlug := "renter"
	inv := buildTestInvitation("passwordless@example.com", roleSlug, tenantID)

	otherTenantID := domain.NewID()
	// Build a user and wipe the password hash to simulate a passwordless account
	passwordlessUser := buildActiveUser("passwordless@example.com", otherTenantID)
	passwordlessUser.PasswordHash = ""

	svc := buildService(
		&mockInvitationRepo{
			findByTokenFn: func(_ context.Context, token string) (*userDomain.TeamInvitation, error) {
				return inv, nil
			},
		},
		&mockUserRepo{
			findByEmailGlobalFn: func(_ context.Context, email domain.Email) (*userDomain.User, error) {
				return passwordlessUser, nil
			},
		},
		&mockRoleRepo{
			findBySlugFn: func(_ context.Context, _ domain.ID, slug string) (*userDomain.Role, error) {
				return buildTestRole(slug), nil
			},
		},
		nil,
	)

	resp, err := svc.ValidateInvitationToken(context.Background(), inv.Token)
	if err != nil {
		t.Fatalf("ValidateInvitationToken returned unexpected error: %v", err)
	}
	if !resp.ExistingUser {
		t.Error("expected ExistingUser=true for a passwordless user in another tenant")
	}
	if !resp.RequiresAuth {
		t.Error("expected RequiresAuth=true for a user with no password hash")
	}
}

// ---------------------------------------------------------------------------
// InvitationLinker ("owner") tests for TeamInvitationService.addMembershipFromInvitation
// ---------------------------------------------------------------------------

// mockOwnerLinker is a minimal services.InvitationLinker for invitation
// service tests, registered under party_type "owner" via RegisterLinker —
// standing in for the owner module's real OwnerUserLinkerAdapter.
type mockOwnerLinker struct {
	called    bool
	tenantID  domain.ID
	userID    domain.ID
	email     string
	returnErr error
}

func (m *mockOwnerLinker) LinkOnAccept(_ context.Context, tenantID, userID domain.ID, email string) error {
	m.called = true
	m.tenantID = tenantID
	m.userID = userID
	m.email = email
	return m.returnErr
}

// buildServiceWithLinker creates a service with both membershipRepo and an
// owner-party accept-time linker wired via the registry.
func buildServiceWithLinker(
	invRepo services.TeamInvitationRepository,
	uRepo userDomain.UserRepository,
	rRepo userDomain.RoleRepository,
	mRepo userDomain.TenantMembershipRepository,
	linker services.InvitationLinker,
) *services.TeamInvitationService {
	svc := buildService(invRepo, uRepo, rRepo, mRepo)
	if linker != nil {
		svc.RegisterLinker("owner", linker)
	}
	return svc
}

// TestAddMembershipFromInvitation_CallsLinkerWithCorrectArgs verifies that when an
// existing active user accepts an invitation via the auto-link path, the linker is
// called with the invitation's tenantID, the user's ID, and the invitation email.
func TestAddMembershipFromInvitation_CallsLinkerWithCorrectArgs(t *testing.T) {
	tenantID := domain.NewID()
	otherTenantID := domain.NewID()
	roleSlug := "agency_manager"
	email := "invitee@example.com"

	inv := buildOwnerTestInvitation(email, roleSlug, tenantID)
	existingUser := buildActiveUser(email, otherTenantID)

	linker := &mockOwnerLinker{}
	membershipRepo := &mockMembershipRepo{}

	svc := buildServiceWithLinker(
		&mockInvitationRepo{
			findByTokenFn: func(_ context.Context, token string) (*userDomain.TeamInvitation, error) {
				return inv, nil
			},
		},
		&mockUserRepo{
			findByEmailFn: func(_ context.Context, e domain.Email, tID domain.ID) (*userDomain.User, error) {
				return nil, errors.New("not found")
			},
			findByEmailGlobalFn: func(_ context.Context, e domain.Email) (*userDomain.User, error) {
				return existingUser, nil
			},
		},
		&mockRoleRepo{
			findBySlugFn: func(_ context.Context, _ domain.ID, slug string) (*userDomain.Role, error) {
				return buildTestRole(slug), nil
			},
		},
		membershipRepo,
		linker,
	)

	// Token-only request triggers the auto-link path which calls addMembershipFromInvitation.
	_, err := svc.AcceptInvitation(context.Background(), services.AcceptInvitationRequest{
		Token: inv.Token,
	})
	if err != nil {
		t.Fatalf("AcceptInvitation returned unexpected error: %v", err)
	}

	if !linker.called {
		t.Fatal("expected OwnerUserLinker.LinkUserByEmail to be called")
	}
	if linker.tenantID != tenantID {
		t.Errorf("linker tenantID = %s, want %s", linker.tenantID, tenantID)
	}
	if linker.userID != existingUser.GetID() {
		t.Errorf("linker userID = %s, want %s", linker.userID, existingUser.GetID())
	}
	if linker.email != email {
		t.Errorf("linker email = %s, want %s", linker.email, email)
	}
}

// TestAddMembershipFromInvitation_LinkerErrorIsNonFatal verifies that a linker error
// does not cause AcceptInvitation to fail (membership is already persisted).
func TestAddMembershipFromInvitation_LinkerErrorIsNonFatal(t *testing.T) {
	tenantID := domain.NewID()
	otherTenantID := domain.NewID()
	roleSlug := "agency_manager"
	email := "invitee-broken@example.com"

	inv := buildOwnerTestInvitation(email, roleSlug, tenantID)
	existingUser := buildActiveUser(email, otherTenantID)

	linker := &mockOwnerLinker{returnErr: errors.New("transient db error")}
	membershipRepo := &mockMembershipRepo{}

	svc := buildServiceWithLinker(
		&mockInvitationRepo{
			findByTokenFn: func(_ context.Context, token string) (*userDomain.TeamInvitation, error) {
				return inv, nil
			},
		},
		&mockUserRepo{
			findByEmailGlobalFn: func(_ context.Context, e domain.Email) (*userDomain.User, error) {
				return existingUser, nil
			},
		},
		&mockRoleRepo{
			findBySlugFn: func(_ context.Context, _ domain.ID, slug string) (*userDomain.Role, error) {
				return buildTestRole(slug), nil
			},
		},
		membershipRepo,
		linker,
	)

	// Token-only request triggers the auto-link path.
	_, err := svc.AcceptInvitation(context.Background(), services.AcceptInvitationRequest{
		Token: inv.Token,
	})
	// Must succeed despite the linker error.
	if err != nil {
		t.Fatalf("AcceptInvitation must succeed even when linker fails, got: %v", err)
	}
	if !linker.called {
		t.Fatal("expected linker to have been called")
	}
}
