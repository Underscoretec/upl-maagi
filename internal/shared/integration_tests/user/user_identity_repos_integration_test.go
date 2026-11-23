//go:build integration

// Package user — behavioral suite for the raw-pgx user identity repositories
// migrated off GORM in the user module (permissions, activation_codes,
// tenant_memberships, team_invitations). All four tables are ENABLE + FORCE ROW
// LEVEL SECURITY; the suite runs under SET LOCAL ROLE app_user (NOBYPASSRLS) so
// RLS is genuinely enforced. Cross-tenant/pre-context lookups exercise the
// SECURITY DEFINER paths (find_permission_by_slug, lookup_activation_code,
// find_user_memberships_by_email, lookup_invitation_tenant). Shared harness
// helpers (testbed, newFixture, ctxFor, seedTenant, seedUser, ts, tp) live in
// user_leaf_repos_integration_test.go.
package user

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	userDomain "maagi/internal/modules/user/domain"
	repos "maagi/internal/modules/user/infrastructure/repositories"
	appservices "maagi/internal/modules/user/application/services"
	shared "maagi/internal/shared/domain"
)

// seedUserWithEmail inserts a identity.users row with a caller-chosen email
// (find_user_memberships_by_email JOINs users by email) via a superuser Exec.
func seedUserWithEmail(t *testing.T, f *fixture, tenant shared.ID, email string) shared.ID {
	t.Helper()
	uid := shared.NewID()
	_, err := f.pool.Exec(context.Background(),
		`INSERT INTO identity.users (id, tenant_id, email, password_hash, status)
		 VALUES ($1, $2, $3, 'x', 'active')`,
		uid.UUID(), tenant.UUID(), email)
	require.NoError(t, err)
	return uid
}

// ---------- permissions ----------

func TestPermission_ExhaustiveRoundTrip(t *testing.T) {
	f := newFixture(t)
	repo := repos.NewPermissionRepository(f.pool)
	ctx := ctxFor(f.tenA)

	want := &userDomain.Permission{
		Name:        "Create Property",
		Slug:        "property:create",
		Description: "Allows creating properties",
		Category:    "property_management",
		Scope:       "tenant",
	}
	want.ID = shared.NewID()
	want.TenantID = f.tenA
	want.CreatedBy = shared.NewID()
	want.UpdatedBy = shared.NewID()

	require.NoError(t, repo.Create(ctx, want))

	got, err := repo.FindByID(ctx, want.ID)
	require.NoError(t, err)
	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, want.TenantID.String(), got.TenantID.String())
	assert.Equal(t, want.Name, got.Name)
	assert.Equal(t, want.Slug, got.Slug)
	assert.Equal(t, want.Description, got.Description)
	assert.Equal(t, want.Category, got.Category)
	assert.Equal(t, want.Scope, got.Scope)
	assert.Equal(t, want.CreatedBy.String(), got.CreatedBy.String())
	assert.Equal(t, want.UpdatedBy.String(), got.UpdatedBy.String())

	// FindBySlug (RLS-scoped) + FindBySlugBypassRLS (SECURITY DEFINER)
	bySlug, err := repo.FindBySlug(ctx, want.Slug)
	require.NoError(t, err)
	assert.Equal(t, want.ID.String(), bySlug.ID.String())
	byPass, err := repo.FindBySlugBypassRLS(ctx, want.Slug)
	require.NoError(t, err)
	assert.Equal(t, want.ID.String(), byPass.ID.String())

	// FindByCategory
	byCat, err := repo.FindByCategory(ctx, want.Category)
	require.NoError(t, err)
	require.Len(t, byCat, 1)

	// Update
	got.Description = "Updated description"
	got.Scope = "own"
	require.NoError(t, repo.Update(ctx, got))
	reread, err := repo.FindByID(ctx, want.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated description", reread.Description)
	assert.Equal(t, "own", reread.Scope)

	// List
	list, err := repo.List(ctx, 10, 0)
	require.NoError(t, err)
	require.Len(t, list, 1)

	// Delete
	require.NoError(t, repo.Delete(ctx, want.ID))
	_, err = repo.FindByID(ctx, want.ID)
	require.Error(t, err)
}

func TestPermission_TenantIsolation(t *testing.T) {
	f := newFixture(t)
	repo := repos.NewPermissionRepository(f.pool)

	a := &userDomain.Permission{Name: "A", Slug: "a:read", Category: "c", Scope: "tenant"}
	a.ID, a.TenantID, a.CreatedBy, a.UpdatedBy = shared.NewID(), f.tenA, shared.NewID(), shared.NewID()
	require.NoError(t, repo.Create(ctxFor(f.tenA), a))

	b := &userDomain.Permission{Name: "B", Slug: "b:read", Category: "c", Scope: "tenant"}
	b.ID, b.TenantID, b.CreatedBy, b.UpdatedBy = shared.NewID(), f.tenB, shared.NewID(), shared.NewID()
	require.NoError(t, repo.Create(ctxFor(f.tenB), b))

	list, err := repo.List(ctxFor(f.tenA), 10, 0)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, a.ID.String(), list[0].ID.String())
}

// ---------- activation_codes ----------

func TestActivationCode_ExhaustiveRoundTrip(t *testing.T) {
	f := newFixture(t)
	repo := repos.NewActivationCodeRepository(f.pool)
	ctx := ctxFor(f.tenA)

	email, err := shared.NewEmail("activate@maagi.test")
	require.NoError(t, err)
	want := &userDomain.ActivationCode{
		UserEmail:    email,
		CodeHash:     "hash-abc-123",
		TenantID:     f.tenA,
		ExpiresAt:    time.Now().Add(24 * time.Hour).UTC().Truncate(time.Microsecond),
		Status:       userDomain.ActivationStatusActive,
		AttemptCount: 2,
		Metadata:     shared.JSONMap{"src": "invite"},
	}
	want.ID = shared.NewID()
	want.CreatedBy = shared.NewID()
	want.UpdatedBy = shared.NewID()

	require.NoError(t, repo.Save(ctx, want))

	got, err := repo.FindByUserEmail(ctx, email, f.tenA)
	require.NoError(t, err)
	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, want.TenantID.String(), got.TenantID.String())
	assert.Equal(t, email.String(), got.UserEmail.String())
	assert.Equal(t, want.CodeHash, got.CodeHash)
	assert.Equal(t, want.Status, got.Status)
	assert.Equal(t, want.AttemptCount, got.AttemptCount)
	assert.Equal(t, want.CreatedBy.String(), got.CreatedBy.String())
	assert.Equal(t, want.Metadata, got.Metadata)
	assert.WithinDuration(t, want.ExpiresAt, got.ExpiresAt, time.Millisecond)

	// FindByCodeHash via SECURITY DEFINER (status='active' only)
	byHash, err := repo.FindByCodeHash(ctx, "hash-abc-123")
	require.NoError(t, err)
	assert.Equal(t, want.ID.String(), byHash.ID.String())

	// Save again = upsert (update path): bump attempt + used
	got.AttemptCount = 3
	usedAt := time.Now().UTC().Truncate(time.Microsecond)
	got.UsedAt = &usedAt
	require.NoError(t, repo.Save(ctx, got))
	reread, err := repo.FindByUserEmail(ctx, email, f.tenA)
	require.NoError(t, err)
	assert.Equal(t, 3, reread.AttemptCount)
	require.NotNil(t, reread.UsedAt)
	assert.WithinDuration(t, usedAt, *reread.UsedAt, time.Millisecond)

	// Active finders/counters
	active, err := repo.FindActiveByTenantID(ctx, f.tenA, 10, 0)
	require.NoError(t, err)
	require.Len(t, active, 1)
	count, err := repo.CountActiveByTenantID(ctx, f.tenA)
	require.NoError(t, err)
	assert.EqualValues(t, 1, count)
}

func TestActivationCode_DeleteExpired(t *testing.T) {
	f := newFixture(t)
	repo := repos.NewActivationCodeRepository(f.pool)
	ctx := ctxFor(f.tenA)

	email, _ := shared.NewEmail("expired@maagi.test")
	ac := &userDomain.ActivationCode{
		UserEmail: email,
		CodeHash:  "hash-expired",
		TenantID:  f.tenA,
		ExpiresAt: time.Now().Add(-1 * time.Hour),
		Status:    userDomain.ActivationStatusActive,
	}
	ac.ID = shared.NewID()
	ac.CreatedBy, ac.UpdatedBy = shared.NewID(), shared.NewID()
	require.NoError(t, repo.Save(ctx, ac))

	require.NoError(t, repo.DeleteExpired(ctx))
	count, err := repo.CountActiveByTenantID(ctx, f.tenA)
	require.NoError(t, err)
	assert.EqualValues(t, 0, count)
}

// ---------- tenant_memberships ----------

func TestTenantMembership_ExhaustiveRoundTrip(t *testing.T) {
	f := newFixture(t)
	repo := repos.NewTenantMembershipRepository(f.pool)
	seedTenant(t, f, f.tenA)
	ctx := ctxFor(f.tenA)

	userID := seedUser(t, f, f.tenA)
	invitedBy := seedUser(t, f, f.tenA)
	want := userDomain.NewTenantMembership(userID, f.tenA, nil, "en")
	want.InvitedBy = &invitedBy

	require.NoError(t, repo.Create(ctx, want))

	got, err := repo.FindByUserAndTenant(ctx, userID, f.tenA)
	require.NoError(t, err)
	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, userID.String(), got.UserID.String())
	assert.Equal(t, f.tenA.String(), got.TenantID.String())
	assert.Nil(t, got.RoleID)
	assert.Equal(t, "active", got.Status)
	assert.Equal(t, "en", got.PreferredLanguage)
	require.NotNil(t, got.InvitedBy)
	assert.Equal(t, invitedBy.String(), got.InvitedBy.String())
	assert.WithinDuration(t, want.JoinedAt, got.JoinedAt, time.Millisecond)

	byUser, err := repo.FindByUserID(ctx, userID)
	require.NoError(t, err)
	require.Len(t, byUser, 1)

	require.NoError(t, repo.UpdateStatus(ctx, want.ID, "suspended"))
	after, err := repo.FindByUserAndTenant(ctx, userID, f.tenA)
	require.NoError(t, err)
	assert.Equal(t, "suspended", after.Status)
}

func TestTenantMembership_FindActiveByEmail_CrossTenant(t *testing.T) {
	f := newFixture(t)
	repo := repos.NewTenantMembershipRepository(f.pool)
	seedTenant(t, f, f.tenA)
	seedTenant(t, f, f.tenB)

	// Same email, one user per tenant, an active membership in each.
	email := "multi@maagi.test"
	uA := seedUserWithEmail(t, f, f.tenA, email)
	uB := seedUserWithEmail(t, f, f.tenB, email)
	mA := userDomain.NewTenantMembership(uA, f.tenA, nil, "fr")
	require.NoError(t, repo.Create(ctxFor(f.tenA), mA))
	mB := userDomain.NewTenantMembership(uB, f.tenB, nil, "en")
	require.NoError(t, repo.Create(ctxFor(f.tenB), mB))

	got, err := repo.FindActiveByEmail(context.Background(), email)
	require.NoError(t, err)
	require.Len(t, got, 2)
	tenants := map[string]bool{got[0].TenantID.String(): true, got[1].TenantID.String(): true}
	assert.True(t, tenants[f.tenA.String()])
	assert.True(t, tenants[f.tenB.String()])
}

// ---------- team_invitations ----------

func TestTeamInvitation_ExhaustiveRoundTrip(t *testing.T) {
	f := newFixture(t)
	repo := repos.NewPostgresTeamInvitationRepository(f.pool)
	seedTenant(t, f, f.tenA)
	ctx := ctxFor(f.tenA)

	inviter := seedUser(t, f, f.tenA) // invited_by/created_by/updated_by FK → users

	email, err := shared.NewEmail("invitee@maagi.test")
	require.NoError(t, err)
	want := &userDomain.TeamInvitation{
		Email:     email,
		Role:      "agency_manager",
		InvitedBy: inviter,
		Token:     "tok-exhaustive-1",
		Status:    userDomain.InvitationStatusPending,
		ExpiresAt: ts("2027-01-01T00:00:00Z"),
		Metadata:  shared.JSONMap{"owner_id": shared.NewID().String()},
		Locale:    "fr",
	}
	want.ID = shared.NewID()
	want.TenantID = f.tenA
	want.CreatedBy = inviter
	want.UpdatedBy = inviter

	require.NoError(t, repo.Create(ctx, want))

	got, err := repo.FindByID(ctx, want.ID, f.tenA)
	require.NoError(t, err)
	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, want.TenantID.String(), got.TenantID.String())
	assert.Equal(t, email.String(), got.Email.String())
	assert.Equal(t, want.Role, got.Role)
	assert.Equal(t, want.InvitedBy.String(), got.InvitedBy.String())
	assert.Equal(t, want.Token, got.Token)
	assert.Equal(t, want.Status, got.Status)
	assert.WithinDuration(t, want.ExpiresAt, got.ExpiresAt, time.Millisecond)
	assert.Equal(t, want.Metadata, got.Metadata)
	assert.Equal(t, want.Locale, got.Locale)
	assert.Equal(t, want.CreatedBy.String(), got.CreatedBy.String())
	assert.Nil(t, got.AcceptedAt)
	assert.Nil(t, got.RevokedAt)
	assert.Nil(t, got.RevokedBy)

	// FindByToken (tenant from ctx)
	byTok, err := repo.FindByToken(ctx, want.Token)
	require.NoError(t, err)
	assert.Equal(t, want.ID.String(), byTok.ID.String())

	// LookupInvitationTenant (SECURITY DEFINER, no tenant ctx)
	tID, iID, err := repo.LookupInvitationTenant(context.Background(), want.Token)
	require.NoError(t, err)
	assert.Equal(t, f.tenA.String(), tID.String())
	assert.Equal(t, want.ID.String(), iID.String())

	// FindByEmailAndTenant
	byEmail, err := repo.FindByEmailAndTenant(ctx, email, f.tenA)
	require.NoError(t, err)
	require.Len(t, byEmail, 1)

	// List with filters
	status := userDomain.InvitationStatusPending
	role := "agency_manager"
	list, err := repo.List(ctx, f.tenA, appservices.InvitationFilters{Status: &status, Email: &email, Role: &role, Limit: 10})
	require.NoError(t, err)
	require.Len(t, list, 1)

	// CountPendingByEmail + FindPendingByTenant
	count, err := repo.CountPendingByEmail(ctx, email, f.tenA)
	require.NoError(t, err)
	assert.EqualValues(t, 1, count)
	pending, err := repo.FindPendingByTenant(ctx, f.tenA)
	require.NoError(t, err)
	require.Len(t, pending, 1)

	// Update: accept it
	acceptedAt := ts("2026-06-01T10:00:00Z")
	got.Status = userDomain.InvitationStatusAccepted
	got.AcceptedAt = &acceptedAt
	require.NoError(t, repo.Update(ctx, got))
	reread, err := repo.FindByID(ctx, want.ID, f.tenA)
	require.NoError(t, err)
	assert.Equal(t, userDomain.InvitationStatusAccepted, reread.Status)
	require.NotNil(t, reread.AcceptedAt)
	assert.WithinDuration(t, acceptedAt, *reread.AcceptedAt, time.Millisecond)

	// Delete
	require.NoError(t, repo.Delete(ctx, want.ID, f.tenA))
	_, err = repo.FindByID(ctx, want.ID, f.tenA)
	require.Error(t, err)
}

func TestTeamInvitation_TenantIsolation(t *testing.T) {
	f := newFixture(t)
	repo := repos.NewPostgresTeamInvitationRepository(f.pool)
	seedTenant(t, f, f.tenA)
	seedTenant(t, f, f.tenB)
	invA := seedUser(t, f, f.tenA)
	invB := seedUser(t, f, f.tenB)

	emA, _ := shared.NewEmail("a@maagi.test")
	a := &userDomain.TeamInvitation{Email: emA, Role: "r", InvitedBy: invA, Token: "tok-a", Status: userDomain.InvitationStatusPending, ExpiresAt: ts("2027-01-01T00:00:00Z"), Locale: "en"}
	a.ID, a.TenantID, a.CreatedBy = shared.NewID(), f.tenA, invA
	require.NoError(t, repo.Create(ctxFor(f.tenA), a))

	emB, _ := shared.NewEmail("b@maagi.test")
	b := &userDomain.TeamInvitation{Email: emB, Role: "r", InvitedBy: invB, Token: "tok-b", Status: userDomain.InvitationStatusPending, ExpiresAt: ts("2027-01-01T00:00:00Z"), Locale: "en"}
	b.ID, b.TenantID, b.CreatedBy = shared.NewID(), f.tenB, invB
	require.NoError(t, repo.Create(ctxFor(f.tenB), b))

	pending, err := repo.FindPendingByTenant(ctxFor(f.tenA), f.tenA)
	require.NoError(t, err)
	require.Len(t, pending, 1)
	assert.Equal(t, a.ID.String(), pending[0].ID.String())
}
