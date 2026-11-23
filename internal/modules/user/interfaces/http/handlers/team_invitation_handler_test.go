package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"context"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/user/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Minimal test doubles.
//
// These cover the "canonical endpoint resolves both team and renter tokens"
// fallback routing added to TeamInvitationHandler.ValidateInvitation /
// AcceptInvitation. The team-invitation-not-found signal (what triggers the
// fallback) is raised by TeamInvitationService before it ever touches
// userRepo/roleRepo/emailService/txWriter (see FindByToken error handling in
// team_invitation_service.go), so the repo doubles below only need to
// implement FindByToken meaningfully — every other method is unused in these
// scenarios and only exists to satisfy the interfaces.
// ---------------------------------------------------------------------------

type stubTeamInvitationRepo struct {
	findByTokenErr error
}

func (s *stubTeamInvitationRepo) Create(ctx context.Context, inv *userDomain.TeamInvitation) error {
	return nil
}
func (s *stubTeamInvitationRepo) FindByID(ctx context.Context, id, tenantID domain.ID) (*userDomain.TeamInvitation, error) {
	return nil, errors.New("not implemented")
}
func (s *stubTeamInvitationRepo) FindByToken(ctx context.Context, token string) (*userDomain.TeamInvitation, error) {
	if s.findByTokenErr != nil {
		return nil, s.findByTokenErr
	}
	return nil, errors.New("team invitation not found")
}
func (s *stubTeamInvitationRepo) FindByEmailAndTenant(ctx context.Context, email domain.Email, tenantID domain.ID) ([]*userDomain.TeamInvitation, error) {
	return nil, nil
}
func (s *stubTeamInvitationRepo) List(ctx context.Context, tenantID domain.ID, filters services.InvitationFilters) ([]*userDomain.TeamInvitation, error) {
	return nil, nil
}
func (s *stubTeamInvitationRepo) Update(ctx context.Context, inv *userDomain.TeamInvitation) error { return nil }
func (s *stubTeamInvitationRepo) Delete(ctx context.Context, id, tenantID domain.ID) error         { return nil }
func (s *stubTeamInvitationRepo) DeleteExpired(ctx context.Context) error                          { return nil }

type stubUserRepo struct{}

func (stubUserRepo) FindByID(ctx context.Context, id domain.ID) (*userDomain.User, error) {
	return nil, errors.New("not implemented")
}
func (stubUserRepo) FindByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error) {
	return nil, errors.New("not implemented")
}
func (stubUserRepo) FindByEmailGlobal(ctx context.Context, email domain.Email) (*userDomain.User, error) {
	return nil, errors.New("not implemented")
}
func (stubUserRepo) FindAllByEmail(ctx context.Context, email domain.Email) ([]*userDomain.User, error) {
	return nil, nil
}
func (stubUserRepo) FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.User, error) {
	return nil, nil
}
func (stubUserRepo) Create(ctx context.Context, user *userDomain.User) error { return nil }
func (stubUserRepo) Update(ctx context.Context, user *userDomain.User) error { return nil }
func (stubUserRepo) Delete(ctx context.Context, id domain.ID) error          { return nil }
func (stubUserRepo) List(ctx context.Context, limit, offset int) ([]*userDomain.User, error) {
	return nil, nil
}
func (stubUserRepo) Count(ctx context.Context) (int64, error) { return 0, nil }
func (stubUserRepo) CountAgencyStaff(ctx context.Context, tenantID domain.ID) (int64, error) {
	return 0, nil
}
func (stubUserRepo) FindActiveUsersByRole(ctx context.Context, roleSlug string) ([]*userDomain.User, error) {
	return nil, nil
}
func (stubUserRepo) FindByIDs(ctx context.Context, ids []domain.ID) ([]*userDomain.User, error) {
	return nil, nil
}
func (stubUserRepo) UpdateLastLoginAt(ctx context.Context, userID domain.ID) error { return nil }

type stubRoleRepo struct{}

func (stubRoleRepo) FindByID(ctx context.Context, id domain.ID) (*userDomain.Role, error) {
	return nil, errors.New("not implemented")
}
func (stubRoleRepo) FindBySlug(ctx context.Context, tenantID domain.ID, slug string) (*userDomain.Role, error) {
	return nil, errors.New("not implemented")
}
func (stubRoleRepo) FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.Role, error) {
	return nil, nil
}
func (stubRoleRepo) FindByCategory(ctx context.Context, tenantID domain.ID, category string) ([]*userDomain.Role, error) {
	return nil, nil
}
func (stubRoleRepo) Create(ctx context.Context, role *userDomain.Role) error { return nil }
func (stubRoleRepo) Update(ctx context.Context, role *userDomain.Role) error { return nil }
func (stubRoleRepo) Delete(ctx context.Context, id domain.ID) error          { return nil }
func (stubRoleRepo) List(ctx context.Context, limit, offset int) ([]*userDomain.Role, error) {
	return nil, nil
}
func (stubRoleRepo) AssignPermission(ctx context.Context, roleID domain.ID, permission userDomain.Permission) error {
	return nil
}
func (stubRoleRepo) AttachPermissionByID(ctx context.Context, roleID, permissionID domain.ID) error {
	return nil
}
func (stubRoleRepo) ListAttachedPermissionIDs(ctx context.Context, roleID domain.ID) ([]domain.ID, error) {
	return nil, nil
}
func (stubRoleRepo) RemovePermission(ctx context.Context, roleID, permissionID domain.ID) error {
	return nil
}
func (stubRoleRepo) GetEffectivePermissions(ctx context.Context, roleID domain.ID) ([]string, error) {
	return nil, nil
}
func (stubRoleRepo) ListRolePermissionsBypassRLS(ctx context.Context, roleID domain.ID) ([]userDomain.Permission, error) {
	return nil, nil
}
func (stubRoleRepo) FindSystemRoles(ctx context.Context) ([]*userDomain.Role, error) {
	return nil, nil
}
func (stubRoleRepo) GetUserCountsByRoleIDs(ctx context.Context, tenantID domain.ID, roleIDs []domain.ID) (map[domain.ID]int, error) {
	return nil, nil
}
func (stubRoleRepo) GetPermissionCountsByRoleIDs(ctx context.Context, roleIDs []domain.ID) (map[domain.ID]int, error) {
	return nil, nil
}
func (stubRoleRepo) FindByName(ctx context.Context, name string) (*userDomain.Role, error) {
	return nil, errors.New("not implemented")
}
func (stubRoleRepo) FindGlobalRoles(ctx context.Context) ([]*userDomain.Role, error) {
	return nil, nil
}

type noopTestLogger struct{}

func (noopTestLogger) Debug(string, ...domain.Field)      {}
func (noopTestLogger) Info(string, ...domain.Field)       {}
func (noopTestLogger) Warn(string, ...domain.Field)       {}
func (noopTestLogger) Error(string, ...domain.Field)      {}
func (noopTestLogger) Fatal(string, ...domain.Field)      {}
func (noopTestLogger) With(...domain.Field) domain.Logger { return noopTestLogger{} }

// fakeAuthService implements AuthenticationServiceInterface for tests.
type fakeAuthService struct {
	fail bool
}

func (f *fakeAuthService) GenerateTokens(user *userDomain.User) (string, string, error) {
	if f.fail {
		return "", "", errors.New("token generation failed")
	}
	return "fake-access-token", "fake-refresh-token", nil
}

// fakeRenterPort implements services.RenterInvitationPort for tests, with
// SendRenterInvitation/ListRenterInvitations unused by these handler tests.
type fakeRenterPort struct {
	validateFound   bool
	validateDetails *services.RenterTokenDetails
	validateErr     error

	acceptFound bool
	acceptUser  *userDomain.User
	acceptErr   error
}

func (f *fakeRenterPort) SendRenterInvitation(ctx context.Context, tenantID, renterID, sentBy domain.ID) (string, error) {
	return "", errors.New("not implemented")
}
func (f *fakeRenterPort) ListRenterInvitations(ctx context.Context, tenantID domain.ID, status string) ([]services.RenterInvitationItem, error) {
	return nil, nil
}
func (f *fakeRenterPort) ValidateToken(ctx context.Context, token string) (bool, *services.RenterTokenDetails, error) {
	return f.validateFound, f.validateDetails, f.validateErr
}
func (f *fakeRenterPort) PublicAcceptToken(ctx context.Context, token, firstName, lastName, password, locale string) (bool, *userDomain.User, error) {
	return f.acceptFound, f.acceptUser, f.acceptErr
}
func (f *fakeRenterPort) CancelRenterInvitation(ctx context.Context, tenantID, renterID domain.ID) error {
	return errors.New("not implemented")
}
func (f *fakeRenterPort) ResendRenterInvitation(ctx context.Context, tenantID, renterID, actedBy domain.ID) error {
	return errors.New("not implemented")
}

// newTestTeamInvitationService builds a *services.TeamInvitationService whose
// team-side lookup always misses (FindByToken errors), so every scenario here
// exercises the not-found → renter-fallback routing path, not the team
// happy path (already covered by team_invitation_service_test.go, which this
// change does not touch).
func newTestTeamInvitationService() *services.TeamInvitationService {
	return services.NewTeamInvitationService(
		&stubTeamInvitationRepo{},
		stubUserRepo{},
		stubRoleRepo{},
		nil, // emailService — unused before the not-found return
		nil, // txWriter — unused before the not-found return
		noopTestLogger{},
		"https://app.example.com",
	)
}

func newTestHandler(renterPort services.RenterInvitationPort, auth AuthenticationServiceInterface) *TeamInvitationHandler {
	h := NewTeamInvitationHandler(newTestTeamInvitationService(), auth, noopTestLogger{})
	if renterPort != nil {
		h.SetRenterPort(renterPort)
	}
	return h
}

func newGinContext(method, target string, body []byte) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	var req *http.Request
	if body != nil {
		req = httptest.NewRequest(method, target, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	c.Request = req
	return c, w
}

func decodeBody(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var out map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	return out
}

// ---------------------------------------------------------------------------
// GET /api/v1/invitations/validate — resolves both team and renter tokens
// ---------------------------------------------------------------------------

func TestValidateInvitation_RenterTokenFallback_Success(t *testing.T) {
	expiresAt := time.Now().Add(48 * time.Hour)
	renterID := domain.NewID()
	tenantID := domain.NewID()

	port := &fakeRenterPort{
		validateFound: true,
		validateDetails: &services.RenterTokenDetails{
			RenterID:  renterID,
			TenantID:  tenantID,
			Email:     "renter@example.com",
			FullName:  "Jane Renter",
			ExpiresAt: expiresAt,
			Status:    "pending",
			PartyType: userDomain.PartyTypeRenter,
		},
	}
	h := newTestHandler(port, &fakeAuthService{})

	c, w := newGinContext(http.MethodGet, "/api/v1/invitations/validate?token=renter-token-123", nil)
	h.ValidateInvitation(c)

	require.Equal(t, http.StatusOK, w.Code)
	body := decodeBody(t, w)
	require.Equal(t, true, body["success"])
	data, ok := body["data"].(map[string]interface{})
	require.True(t, ok, "expected data object in response: %v", body)

	require.Equal(t, userDomain.PartyTypeRenter, data["party_type"])
	require.Equal(t, "renter@example.com", data["email"])
	require.Equal(t, "pending", data["status"])
	require.Equal(t, "Jane", data["first_name"])
	require.Equal(t, "Renter", data["last_name"])
}

func TestValidateInvitation_RenterTokenFallback_RenterSpecificError(t *testing.T) {
	// The token resolves as a renter invitation (found=true) but fails
	// renter-side validation (e.g. expired) — this must surface as-is, not
	// be swallowed into the generic team "not found" response.
	port := &fakeRenterPort{
		validateFound: true,
		validateErr:   errors.New("invitation has expired"),
	}
	h := newTestHandler(port, &fakeAuthService{})

	c, w := newGinContext(http.MethodGet, "/api/v1/invitations/validate?token=expired-renter-token", nil)
	h.ValidateInvitation(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
	body := decodeBody(t, w)
	require.Nil(t, body["success"])
	require.Contains(t, body["details"], "expired")
}

func TestValidateInvitation_NeitherTeamNorRenter_ReturnsOriginalNotFound(t *testing.T) {
	port := &fakeRenterPort{validateFound: false}
	h := newTestHandler(port, &fakeAuthService{})

	c, w := newGinContext(http.MethodGet, "/api/v1/invitations/validate?token=unknown-token", nil)
	h.ValidateInvitation(c)

	// Team's ValidateInvitationToken signals not-found via domain.NotFoundError → 404.
	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestValidateInvitation_NoRenterPortWired_FallsBackToTeamNotFound(t *testing.T) {
	// No SetRenterPort call — mirrors a deployment where the port isn't wired.
	h := newTestHandler(nil, &fakeAuthService{})

	c, w := newGinContext(http.MethodGet, "/api/v1/invitations/validate?token=any-token", nil)
	h.ValidateInvitation(c)

	require.Equal(t, http.StatusNotFound, w.Code)
}

// ---------------------------------------------------------------------------
// POST /api/v1/invitations/accept — resolves both team and renter tokens
// ---------------------------------------------------------------------------

func TestAcceptInvitation_RenterTokenFallback_Success(t *testing.T) {
	email, err := domain.NewEmail("renter@example.com")
	require.NoError(t, err)
	user, err := userDomain.NewUser(email, "password123", "Jane", "Renter", domain.NewID())
	require.NoError(t, err)

	port := &fakeRenterPort{
		acceptFound: true,
		acceptUser:  user,
	}
	h := newTestHandler(port, &fakeAuthService{})

	reqBody, _ := json.Marshal(map[string]string{
		"token":      "renter-token-123",
		"first_name": "Jane",
		"last_name":  "Renter",
		"password":   "password123",
	})
	c, w := newGinContext(http.MethodPost, "/api/v1/invitations/accept", reqBody)
	h.AcceptInvitation(c)

	require.Equal(t, http.StatusOK, w.Code)
	body := decodeBody(t, w)
	require.Equal(t, true, body["success"])
	data, ok := body["data"].(map[string]interface{})
	require.True(t, ok, "expected data object in response: %v", body)

	require.Equal(t, "fake-access-token", data["access_token"])
	require.Equal(t, "fake-refresh-token", data["refresh_token"])
	userObj, ok := data["user"].(map[string]interface{})
	require.True(t, ok, "expected user object: %v", data)
	require.Equal(t, "renter@example.com", userObj["email"])
}

func TestAcceptInvitation_RenterTokenFallback_RenterSpecificError(t *testing.T) {
	port := &fakeRenterPort{
		acceptFound: true,
		acceptErr:   errors.New("invitation has expired"),
	}
	h := newTestHandler(port, &fakeAuthService{})

	reqBody, _ := json.Marshal(map[string]string{
		"token":      "expired-renter-token",
		"first_name": "Jane",
		"last_name":  "Renter",
		"password":   "password123",
	})
	c, w := newGinContext(http.MethodPost, "/api/v1/invitations/accept", reqBody)
	h.AcceptInvitation(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
	body := decodeBody(t, w)
	require.Nil(t, body["success"])
	require.Contains(t, body["message"], "expired")
}

func TestAcceptInvitation_NeitherTeamNorRenter_ReturnsOriginalInvalidToken(t *testing.T) {
	port := &fakeRenterPort{acceptFound: false}
	h := newTestHandler(port, &fakeAuthService{})

	reqBody, _ := json.Marshal(map[string]string{
		"token":      "unknown-token",
		"first_name": "Jane",
		"last_name":  "Renter",
		"password":   "password123",
	})
	c, w := newGinContext(http.MethodPost, "/api/v1/invitations/accept", reqBody)
	h.AcceptInvitation(c)

	// Team's AcceptInvitation signals not-found via
	// domain.BusinessLogicError{Code:"invalid_token"} → 422.
	require.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestAcceptInvitation_NoRenterPortWired_FallsBackToTeamInvalidToken(t *testing.T) {
	h := newTestHandler(nil, &fakeAuthService{})

	reqBody, _ := json.Marshal(map[string]string{
		"token":      "any-token",
		"first_name": "Jane",
		"last_name":  "Renter",
		"password":   "password123",
	})
	c, w := newGinContext(http.MethodPost, "/api/v1/invitations/accept", reqBody)
	h.AcceptInvitation(c)

	require.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

// ---------------------------------------------------------------------------
// Pure helper unit tests
// ---------------------------------------------------------------------------

func TestIsInvitationTokenNotFound(t *testing.T) {
	require.True(t, isInvitationTokenNotFound(domain.NewNotFoundError("invitation", "x")))
	require.True(t, isInvitationTokenNotFound(domain.NewBusinessLogicError("invalid_token", "invalid or expired invitation")))
	require.False(t, isInvitationTokenNotFound(domain.NewBusinessLogicError("invitation_expired", "invitation has expired")))
	require.False(t, isInvitationTokenNotFound(errors.New("some other error")))
	require.False(t, isInvitationTokenNotFound(nil))
}

func TestSplitFullName(t *testing.T) {
	first, last := splitFullName("Jane Renter")
	require.Equal(t, "Jane", first)
	require.Equal(t, "Renter", last)

	first, last = splitFullName("Madonna")
	require.Equal(t, "Madonna", first)
	require.Equal(t, "", last)

	first, last = splitFullName("  ")
	require.Equal(t, "", first)
	require.Equal(t, "", last)

	first, last = splitFullName("Jean de la Fontaine")
	require.Equal(t, "Jean", first)
	require.Equal(t, "de la Fontaine", last)
}
