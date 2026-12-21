package domain

import (
	"errors"
	"fmt"
	"testing"

	sharedDomain "maagi/internal/shared/domain"
)

func TestNewRenter_ReturnsCodedErrors(t *testing.T) {
	tenant, by := sharedDomain.NewID(), sharedDomain.NewID()
	cases := map[string]struct {
		first, last, email, phone, code string
	}{
		"no first name": {"", "K", "a@b.co", "+2250102030405", "NAME_REQUIRED"},
		"no last name":  {"A", "", "a@b.co", "+2250102030405", "NAME_REQUIRED"},
		"bad email":     {"A", "K", "nope", "+2250102030405", "INVALID_EMAIL"},
		"bad phone":     {"A", "K", "a@b.co", "12", "INVALID_PHONE"},
	}
	for name, tc := range cases {
		_, err := NewRenter(nil, tc.first, tc.last, tc.email, tc.phone, tenant, by)
		err = fmt.Errorf("failed to create renter profile: %w", err)
		var de *sharedDomain.DomainError
		if !errors.As(err, &de) || de.Type != tc.code {
			t.Errorf("%s: got %v, want code %s", name, err, tc.code)
		}
	}
}
