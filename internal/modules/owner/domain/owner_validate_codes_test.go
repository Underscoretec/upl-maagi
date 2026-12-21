package domain

import (
	"errors"
	"fmt"
	"testing"

	sharedDomain "maagi/internal/shared/domain"
)

func TestOwnerValidate_ReturnsCodedErrors(t *testing.T) {
	cases := map[string]struct {
		o    Owner
		code string
	}{
		"no first name": {Owner{OwnerType: "individual", LastName: "K", Email: "a@b.co"}, "NAME_REQUIRED"},
		"no company":    {Owner{OwnerType: "company", Email: "a@b.co"}, "NAME_REQUIRED"},
		"no email":      {Owner{OwnerType: "individual", FirstName: "A", LastName: "K"}, "EMAIL_REQUIRED"},
		"bad type":      {Owner{OwnerType: "alien", Email: "a@b.co"}, "INVALID_OWNER_TYPE"},
	}
	for name, tc := range cases {
		// wrapped the way the service does
		err := fmt.Errorf("validation failed: %w", tc.o.Validate())
		var de *sharedDomain.DomainError
		if !errors.As(err, &de) || de.Type != tc.code {
			t.Errorf("%s: got %v, want code %s", name, err, tc.code)
		}
	}
}
