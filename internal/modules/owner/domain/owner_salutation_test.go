package domain

import "testing"

func TestOwnerPersonSalutation(t *testing.T) {
	cases := []struct {
		name string
		o    *Owner
		want string
	}{
		{"individual keeps their title", &Owner{OwnerType: "individual", Salutation: "mrs"}, "mrs"},
		{"unset type is treated as individual", &Owner{Salutation: "dr"}, "dr"},
		{"company has none even with a stored title", &Owner{OwnerType: "company", Salutation: "mr"}, ""},
		{"trust has none", &Owner{OwnerType: "trust", Salutation: "mr"}, ""},
		{"nil owner", nil, ""},
	}
	for _, c := range cases {
		if got := c.o.PersonSalutation(); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
