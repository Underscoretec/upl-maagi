package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"

	authDomain "maagi/internal/modules/auth/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	sharedLogger "maagi/internal/shared/infrastructure/logger"
)

const sharedPhone = "+2250707070909"

type memOTPRepo struct{ bySession map[string]*authDomain.OTP }

func (r *memOTPRepo) Create(_ context.Context, o *authDomain.OTP) error {
	r.bySession[o.SessionID] = o
	return nil
}
func (r *memOTPRepo) FindBySessionID(_ context.Context, id string) (*authDomain.OTP, error) {
	if o, ok := r.bySession[id]; ok {
		return o, nil
	}
	return nil, domain.ErrNotFound
}
func (r *memOTPRepo) FindByPhoneAndCode(context.Context, string, string) (*authDomain.OTP, error) {
	return nil, domain.ErrNotFound
}
func (r *memOTPRepo) FindLatestByPhone(context.Context, string) (*authDomain.OTP, error) {
	return nil, domain.ErrNotFound
}
func (r *memOTPRepo) Update(context.Context, *authDomain.OTP) error                { return nil }
func (r *memOTPRepo) CountByPhoneInLastHour(context.Context, string) (int64, error) { return 0, nil }
func (r *memOTPRepo) DeleteExpired(context.Context) (int64, error)                 { return 0, nil }

type fakePhoneAccounts map[string][]domain.ID

func (f fakePhoneAccounts) UserIDsByPhone(_ context.Context, phone string) ([]domain.ID, error) {
	return f[phone], nil
}

// agencyNames answers like tenant.lookup_tenant_name: a name for an active
// agency, "" for a suspended or deactivated one.
type agencyNames map[domain.ID]string

func (a agencyNames) MembershipTenantIDs(context.Context, string) ([]domain.ID, error) {
	return nil, nil
}
func (a agencyNames) LookupActiveTenantName(_ context.Context, id domain.ID) (string, bool) {
	return a[id], true
}

type phoneSignInFixture struct {
	svc   *OTPService
	auth  *AuthenticationService
	otps  *memOTPRepo
	users *MockUserRepository
}

func newPhoneSignInFixture(t *testing.T, agencies agencyNames, accounts ...*userDomain.User) *phoneSignInFixture {
	t.Helper()
	users := &MockUserRepository{}
	ids := make([]domain.ID, 0, len(accounts))
	for _, u := range accounts {
		ids = append(ids, u.GetID())
		users.On("FindByID", mock.Anything, u.GetID()).Return(u, nil).Maybe()
	}
	users.On("Update", mock.Anything, mock.Anything).Return(nil).Maybe()
	auth := &AuthenticationService{
		userRepo:     users,
		tenantReader: agencies,
		jwtSecret:    []byte("test-secret"),
		jwtExpiry:    time.Hour,
		logger:       sharedLogger.NewTestDomainLogger(),
	}
	otps := &memOTPRepo{bySession: map[string]*authDomain.OTP{}}
	svc := NewOTPService(otps, users, nil, auth, sharedLogger.NewTestDomainLogger())
	svc.SetPhoneAccountReader(fakePhoneAccounts{sharedPhone: ids})
	return &phoneSignInFixture{svc: svc, auth: auth, otps: otps, users: users}
}

func (f *phoneSignInFixture) sendCode(t *testing.T) *authDomain.OTP {
	t.Helper()
	resp, err := f.svc.SendOTP(context.Background(), SendOTPRequest{PhoneNumber: sharedPhone})
	if err != nil {
		t.Fatalf("SendOTP: %v", err)
	}
	return f.otps.bySession[resp.SessionID]
}

func (f *phoneSignInFixture) verify(otp *authDomain.OTP, userID string) (*VerifyOTPResponse, error) {
	return f.svc.VerifyOTP(context.Background(), VerifyOTPRequest{
		SessionID: otp.SessionID, Code: otp.Code, UserID: userID,
	})
}

func phoneUser(t *testing.T, first, email string, tenant domain.ID) *userDomain.User {
	t.Helper()
	e, err := domain.NewEmail(email)
	if err != nil {
		t.Fatal(err)
	}
	u, err := userDomain.NewUser(e, "Secret123!", first, "Bittar", tenant)
	if err != nil {
		t.Fatal(err)
	}
	u.Roles = []userDomain.Role{{Name: "Renter", Slug: "renter"}}
	u.PrimaryRole = &u.Roles[0]
	return u
}

func signedInAs(t *testing.T, auth *AuthenticationService, resp *VerifyOTPResponse) string {
	t.Helper()
	if resp == nil || resp.AccessToken == "" {
		t.Fatalf("expected a signed-in response, got %+v", resp)
	}
	claims, err := auth.ValidateToken(resp.AccessToken)
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	return claims.UserID
}

func TestPhoneSignIn_OneAccountSignsInDirectly(t *testing.T) {
	kcra := domain.NewID()
	fouad := phoneUser(t, "Fouad", "fouad@example.com", kcra)
	f := newPhoneSignInFixture(t, agencyNames{kcra: "KCRA Homes"}, fouad)
	otp := f.sendCode(t)
	if otp.TenantID == nil || *otp.TenantID != kcra {
		t.Errorf("a phone with one account records its agency on the code")
	}

	resp, err := f.verify(otp, "")
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if got := signedInAs(t, f.auth, resp); got != fouad.GetID().String() {
		t.Errorf("signed in as %s, want %s", got, fouad.GetID())
	}
	if !otp.IsUsed() {
		t.Errorf("a sign-in uses the code up")
	}
}

func TestPhoneSignIn_SharedPhoneAsksWhichAccountThenSignsInTheChosenOne(t *testing.T) {
	kcra, butler := domain.NewID(), domain.NewID()
	fouad := phoneUser(t, "Fouad", "fouad@example.com", kcra)
	fadi := phoneUser(t, "Fadi", "fadi@example.com", kcra)
	other := phoneUser(t, "Fouad", "fouad@butler.example.com", butler)
	f := newPhoneSignInFixture(t, agencyNames{kcra: "KCRA Homes", butler: "Butler"}, fouad, fadi, other)
	otp := f.sendCode(t)
	if otp.TenantID != nil {
		t.Errorf("a shared phone records no agency on the code")
	}

	_, err := f.verify(otp, "")
	var choose *AccountSelectionRequiredError
	if !errors.As(err, &choose) {
		t.Fatalf("expected a choice of accounts, got %v", err)
	}
	if len(choose.Accounts) != 3 {
		t.Fatalf("accounts = %+v, want all three", choose.Accounts)
	}
	byUser := map[string]PhoneAccountOption{}
	for _, a := range choose.Accounts {
		byUser[a.UserID] = a
	}
	if a := byUser[fadi.GetID().String()]; a.FirstName != "Fadi" || a.TenantName != "KCRA Homes" || a.UserRoleSlug != "renter" {
		t.Errorf("Fadi's option = %+v", a)
	}
	if a := byUser[other.GetID().String()]; a.TenantName != "Butler" {
		t.Errorf("the account in the second agency names it: %+v", a)
	}
	if otp.IsUsed() {
		t.Fatalf("the code stays usable while the person chooses")
	}

	// A user id that is not one of the choices is not taken on trust.
	if _, err := f.verify(otp, domain.NewID().String()); !errors.As(err, &choose) {
		t.Fatalf("an unknown account asks again, got %v", err)
	}

	resp, err := f.verify(otp, fadi.GetID().String())
	if err != nil {
		t.Fatalf("verify with the chosen account: %v", err)
	}
	if got := signedInAs(t, f.auth, resp); got != fadi.GetID().String() {
		t.Errorf("signed in as %s, want Fadi %s", got, fadi.GetID())
	}
	if !otp.IsUsed() {
		t.Errorf("the sign-in uses the code up")
	}
	again, err := f.verify(otp, fouad.GetID().String())
	if err != nil || again.Success {
		t.Errorf("a used code cannot open a second account: %+v %v", again, err)
	}
}

func TestPhoneSignIn_LeavesOutAccountsThatCannotSignIn(t *testing.T) {
	kcra, suspended := domain.NewID(), domain.NewID()
	fouad := phoneUser(t, "Fouad", "fouad@example.com", kcra)
	fadi := phoneUser(t, "Fadi", "fadi@example.com", kcra)
	fadi.Status = userDomain.UserStatusInactive
	elsewhere := phoneUser(t, "Fouad", "fouad@suspended.example.com", suspended)
	f := newPhoneSignInFixture(t, agencyNames{kcra: "KCRA Homes", suspended: ""}, fouad, fadi, elsewhere)

	resp, err := f.verify(f.sendCode(t), "")
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if got := signedInAs(t, f.auth, resp); got != fouad.GetID().String() {
		t.Errorf("the only account that may sign in opens directly; got %s", got)
	}
}

func TestPhoneSignIn_SaysWhyNoAccountOpens(t *testing.T) {
	kcra, suspended := domain.NewID(), domain.NewID()

	none := newPhoneSignInFixture(t, agencyNames{})
	if _, err := none.verify(none.sendCode(t), ""); !errors.Is(err, ErrNoAccountForPhone) {
		t.Errorf("no account: got %v", err)
	}

	fadi := phoneUser(t, "Fadi", "fadi@example.com", kcra)
	fadi.Status = userDomain.UserStatusInactive
	inactive := newPhoneSignInFixture(t, agencyNames{kcra: "KCRA Homes"}, fadi)
	if _, err := inactive.verify(inactive.sendCode(t), ""); !errors.Is(err, ErrPhoneAccountInactive) {
		t.Errorf("inactive account: got %v", err)
	}

	fouad := phoneUser(t, "Fouad", "fouad@example.com", suspended)
	agencyDown := newPhoneSignInFixture(t, agencyNames{suspended: ""}, fouad)
	if _, err := agencyDown.verify(agencyDown.sendCode(t), ""); !errors.Is(err, ErrTenantInactive) {
		t.Errorf("agency not active: got %v", err)
	}
}

func TestPhoneSignIn_FailsLoudWhenTheLookupIsNotWired(t *testing.T) {
	f := newPhoneSignInFixture(t, agencyNames{})
	f.svc.SetPhoneAccountReader(nil)
	if _, err := f.verify(f.sendCode(t), ""); !errors.Is(err, ErrPhoneSignInUnavailable) {
		t.Errorf("got %v", err)
	}
}
