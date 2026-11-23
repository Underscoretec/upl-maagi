package emailutil

import "testing"

func TestIsDeliverable(t *testing.T) {
	cases := []struct {
		email string
		want  bool
	}{
		// Real addresses.
		{"renter@gmail.com", true},
		{"Kouakou.Nguessan@kcra.com", true},
		{"a@b.co", true},
		// Placeholder domains — imported renters with no real address.
		{"+2250707984810@no-email.com", false},
		{"0707984810@imported.local", false},
		{"someone@example.com", false},
		// Malformed / empty.
		{"", false},
		{"   ", false},
		{"no-at-sign", false},
		{"@no-local.com", false},
		{"trailing@", false},
		{"nodot@localdomain", false},
	}
	for _, tc := range cases {
		if got := IsDeliverable(tc.email); got != tc.want {
			t.Errorf("IsDeliverable(%q) = %v, want %v", tc.email, got, tc.want)
		}
	}
}
