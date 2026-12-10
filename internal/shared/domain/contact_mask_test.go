package domain

import "testing"

func TestMaskPhone(t *testing.T) {
	cases := []struct{ in, want string }{
		{"+2250708626631", "+225 •• •• •• 66 31"},
		{"+225 07 08 62 66 31", "+225 •• •• •• 66 31"},
		{"+225-07-08-62-66-31", "+225 •• •• •• 66 31"},
		{"002250708626631", "+225 •• •• •• 66 31"},
		{"+33612345678", "+33 • •• •• 56 78"},
		{"+1 415 555 2671", "+1 ••• ••• 2671"},
		{"+221771234567", "+221 • •• •• 45 67"},
		{"0708626631", "•• •• •• 66 31"},
		{"07 08 62 66 31", "•• •• •• 66 31"},
		{"12345", "• 23 45"},
		{"1234", "•• ••"},
		{"123", "• ••"},
		{"+22512", "+225 ••"},
		{"+225", "+225"},
		{"", ""},
		{"abc", ""},
		{"  ", ""},
	}
	for _, c := range cases {
		if got := MaskPhone(c.in); got != c.want {
			t.Errorf("MaskPhone(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestMaskEmail(t *testing.T) {
	cases := []struct{ in, want string }{
		{"koualyna@yahoo.fr", "k•••@y•••.fr"},
		{"christelle-flora.adjo@aglgroup.ci", "c•••@a•••.ci"},
		{"x@mail.co.uk", "x•••@m•••.co.uk"},
		{"John.Doe@Example.COM", "J•••@E•••.COM"},
		{"  a@b.c  ", "a•••@b•••.c"},
		{"a@localhost", "a•••@l•••"},
		{"", ""},
		{"nope", ""},
		{"@x.fr", ""},
		{"a@", ""},
		{"a@@b.fr", ""},
		{"a b@c.fr", ""},
		{"a@.fr", ""},
	}
	for _, c := range cases {
		if got := MaskEmail(c.in); got != c.want {
			t.Errorf("MaskEmail(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
