package services

import (
	"context"
	"errors"
	"strings"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

var (
	// ErrNoAccountForPhone: the code was right, but no account uses this phone number.
	ErrNoAccountForPhone = errors.New("no account uses this phone number")
	// ErrPhoneAccountInactive: every account using this phone number is inactive.
	ErrPhoneAccountInactive = errors.New("the account for this phone number is not active")
	// ErrPhoneSignInUnavailable: the phone account lookup is not wired.
	ErrPhoneSignInUnavailable = errors.New("phone sign-in is not available")
)

// phoneAccountReader finds the user accounts registered under a phone number,
// across agencies (no tenant context exists before sign-in). The concrete impl
// (repositories.PhoneAccountReader) owns the persistence driver.
type phoneAccountReader interface {
	UserIDsByPhone(ctx context.Context, phoneNumber string) ([]domain.ID, error)
}

// SetPhoneAccountReader wires the cross-agency phone lookup used by phone sign-in.
func (s *OTPService) SetPhoneAccountReader(r phoneAccountReader) {
	s.phoneAccounts = r
}

// PhoneAccountOption is one account a person can sign in to with a phone number
// several accounts share (family members, staff of one company, or the same
// person in two agencies).
type PhoneAccountOption struct {
	UserID       string `json:"user_id"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	TenantID     string `json:"tenant_id"`
	TenantName   string `json:"tenant_name"`
	UserRole     string `json:"user_role,omitempty"`
	UserRoleSlug string `json:"user_role_slug,omitempty"`
}

// AccountSelectionRequiredError is returned by VerifyOTP when a correct code
// matches several accounts and none was chosen. The code is not used up: the
// client sends it again with the chosen user_id.
type AccountSelectionRequiredError struct {
	Accounts []PhoneAccountOption
}

func (e *AccountSelectionRequiredError) Error() string {
	return "several accounts use this phone number; choose one"
}

// signInAccount is an account that may sign in, with its agency's name.
type signInAccount struct {
	user       *userDomain.User
	tenantName string
}

// accountsForPhone loads every account registered under the phone number.
func (s *OTPService) accountsForPhone(ctx context.Context, phoneNumber string) ([]*userDomain.User, error) {
	if s.phoneAccounts == nil {
		return nil, ErrPhoneSignInUnavailable
	}
	ids, err := s.phoneAccounts.UserIDsByPhone(ctx, phoneNumber)
	if err != nil {
		return nil, err
	}
	users := make([]*userDomain.User, 0, len(ids))
	for _, id := range ids {
		u, err := s.userRepo.FindByID(ctx, id)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				continue
			}
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

// signInAccounts keeps the accounts that may sign in: active users in an
// agency that is neither suspended nor deactivated. When none may, it explains
// why (the agency's status first, then the account's).
func (s *OTPService) signInAccounts(ctx context.Context, phoneNumber string) ([]signInAccount, error) {
	users, err := s.accountsForPhone(ctx, phoneNumber)
	if err != nil {
		return nil, err
	}
	if len(users) == 0 {
		return nil, ErrNoAccountForPhone
	}
	var out []signInAccount
	var tenantErr error
	for _, u := range users {
		if !u.IsActive() {
			continue
		}
		name, err := s.authService.resolveTenantForSignIn(ctx, u.GetTenantID(), maskPhoneNumber(phoneNumber))
		if err != nil {
			if tenantErr == nil {
				tenantErr = err
			}
			continue
		}
		out = append(out, signInAccount{user: u, tenantName: name})
	}
	if len(out) == 0 {
		if tenantErr != nil {
			return nil, tenantErr
		}
		return nil, ErrPhoneAccountInactive
	}
	return out, nil
}

// chooseSignInAccount picks the account to sign in to: the only one, or the
// one the person chose. It never picks one of several on its own.
func chooseSignInAccount(accounts []signInAccount, chosenUserID string) (signInAccount, error) {
	if len(accounts) == 1 {
		return accounts[0], nil
	}
	chosenUserID = strings.TrimSpace(chosenUserID)
	for _, a := range accounts {
		if chosenUserID != "" && a.user.GetID().String() == chosenUserID {
			return a, nil
		}
	}
	options := make([]PhoneAccountOption, 0, len(accounts))
	for _, a := range accounts {
		o := PhoneAccountOption{
			UserID:     a.user.GetID().String(),
			FirstName:  a.user.FirstName,
			LastName:   a.user.LastName,
			TenantID:   a.user.GetTenantID().String(),
			TenantName: a.tenantName,
		}
		if a.user.PrimaryRole != nil {
			o.UserRole = a.user.PrimaryRole.Name
			o.UserRoleSlug = a.user.PrimaryRole.Slug
		}
		options = append(options, o)
	}
	return signInAccount{}, &AccountSelectionRequiredError{Accounts: options}
}
