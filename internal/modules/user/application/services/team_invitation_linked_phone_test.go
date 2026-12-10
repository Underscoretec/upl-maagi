package services_test

import (
	"context"
	"errors"
	"testing"

	"maagi/internal/modules/user/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// phoneOwnerLinker is an owner linker that also knows the linked owner's phone.
type phoneOwnerLinker struct {
	mockOwnerLinker
	phone string
}

func (l *phoneOwnerLinker) LinkedPhone(_ context.Context, _, _ domain.ID) (string, error) {
	return l.phone, nil
}

// acceptOwnerInvitation runs the auto-link accept for an existing account and
// returns the account as last saved (nil when it was not saved).
func acceptOwnerInvitation(t *testing.T, existing *userDomain.User, linker services.InvitationLinker) *userDomain.User {
	t.Helper()
	tenantID := domain.NewID()
	inv := buildOwnerTestInvitation(existing.Email.String(), "agency_manager", tenantID)
	var saved *userDomain.User
	svc := buildServiceWithLinker(
		&mockInvitationRepo{findByTokenFn: func(context.Context, string) (*userDomain.TeamInvitation, error) { return inv, nil }},
		&mockUserRepo{
			findByEmailFn: func(context.Context, domain.Email, domain.ID) (*userDomain.User, error) {
				return nil, errors.New("not found")
			},
			findByEmailGlobalFn: func(context.Context, domain.Email) (*userDomain.User, error) { return existing, nil },
			updateFn:            func(_ context.Context, u *userDomain.User) error { saved = u; return nil },
		},
		&mockRoleRepo{findBySlugFn: func(_ context.Context, _ domain.ID, slug string) (*userDomain.Role, error) {
			return buildTestRole(slug), nil
		}},
		&mockMembershipRepo{},
		linker,
	)
	if _, err := svc.AcceptInvitation(context.Background(), services.AcceptInvitationRequest{Token: inv.Token}); err != nil {
		t.Fatalf("AcceptInvitation: %v", err)
	}
	return saved
}

func TestAcceptInvitation_AccountTakesTheLinkedOwnersPhone(t *testing.T) {
	existing := buildActiveUser("owner@example.com", domain.NewID())
	saved := acceptOwnerInvitation(t, existing, &phoneOwnerLinker{phone: "+225 07 07 08 00 21"})
	if saved == nil || saved.Phone.String() != "+2250707080021" {
		t.Fatalf("expected the account saved with the owner's phone, got %+v", saved)
	}
}

func TestAcceptInvitation_KeepsThePhoneTheAccountHas(t *testing.T) {
	existing := buildActiveUser("owner@example.com", domain.NewID())
	own, _ := domain.NewPhone("+2250102030405")
	existing.Phone = own
	if saved := acceptOwnerInvitation(t, existing, &phoneOwnerLinker{phone: "+2250707080021"}); saved != nil {
		t.Fatalf("the account's own phone must not be replaced; saved %s", saved.Phone.String())
	}
	if existing.Phone.String() != "+2250102030405" {
		t.Fatalf("phone changed to %s", existing.Phone.String())
	}
}

func TestAcceptInvitation_LinkerWithoutPhoneLeavesTheAccount(t *testing.T) {
	existing := buildActiveUser("owner@example.com", domain.NewID())
	if saved := acceptOwnerInvitation(t, existing, &mockOwnerLinker{}); saved != nil {
		t.Fatal("no phone to adopt: the account is not saved again")
	}
}
