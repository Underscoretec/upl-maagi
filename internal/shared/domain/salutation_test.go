package domain

import "testing"

func TestParseSalutation(t *testing.T) {
	cases := map[string]string{
		"M": "mr", "M.": "mr", "Monsieur": "mr", "Mr": "mr", "MR.": "mr",
		"Mme": "mrs", "Madame": "mrs", "Mrs": "mrs", "mme.": "mrs",
		"Mlle": "miss", "Mademoiselle": "miss", "Miss": "miss",
		"Dr": "dr", "Docteur": "dr", "Dr.": "dr",
		"Me": "me", "Maître": "me", "MAITRE": "me",
		"Pr": "pr", "Professeur": "pr",
		"": "", "   ": "",
		"  mme  ": "mrs",
	}
	for in, want := range cases {
		got, ok := ParseSalutation(in)
		if !ok || got != want {
			t.Errorf("ParseSalutation(%q) = %q,%v want %q,true", in, got, ok, want)
		}
	}
	for _, in := range []string{"Sir", "xx", "Mx"} {
		if got, ok := ParseSalutation(in); ok || got != "" {
			t.Errorf("ParseSalutation(%q) = %q,%v want \"\",false", in, got, ok)
		}
	}
}

func TestIsValidSalutationCode(t *testing.T) {
	for _, c := range []string{"", "mr", "mrs", "miss", "dr", "me", "pr"} {
		if !IsValidSalutationCode(c) {
			t.Errorf("%q should be valid", c)
		}
	}
	for _, c := range []string{"M.", "MR", "sir"} {
		if IsValidSalutationCode(c) {
			t.Errorf("%q should be invalid", c)
		}
	}
}

func TestSalutationLabel(t *testing.T) {
	cases := []struct{ code, lang, want string }{
		{"mr", "fr", "M."}, {"mrs", "fr", "Mme"}, {"miss", "fr", "Mlle"},
		{"dr", "fr", "Dr"}, {"me", "fr", "Me"}, {"pr", "fr", "Pr"},
		{"mr", "en", "Mr"}, {"mrs", "en", "Mrs"}, {"miss", "en", "Miss"},
		{"dr", "en", "Dr"}, {"me", "en", ""}, {"pr", "en", "Prof."},
		{"mr", "fr-FR", "M."}, {"mr", "", "Mr"}, {"", "fr", ""}, {"zz", "fr", ""},
	}
	for _, c := range cases {
		if got := SalutationLabel(c.code, c.lang); got != c.want {
			t.Errorf("SalutationLabel(%q,%q) = %q want %q", c.code, c.lang, got, c.want)
		}
	}
}

func TestPartyDisplayName(t *testing.T) {
	cases := []struct {
		name, sal, rep, lang string
		company              bool
		want                 string
	}{
		{"Affoué Kouamé", "mrs", "", "fr", false, "Mme Affoué Kouamé"},
		{"Affoué Kouamé", "mrs", "", "en", false, "Mrs Affoué Kouamé"},
		{"Affoué Kouamé", "", "", "fr", false, "Affoué Kouamé"},
		{"SCI Kncig", "mr", "Kouassi", "fr", true, "SCI Kncig, représentée par M. Kouassi"},
		{"SCI Kncig", "mr", "Kouassi", "en", true, "SCI Kncig, represented by Mr Kouassi"},
		{"SCI Kncig", "", "Kouassi", "fr", true, "SCI Kncig, représentée par Kouassi"},
		{"SCI Kncig", "mr", "", "fr", true, "SCI Kncig"},
	}
	for _, c := range cases {
		if got := PartyDisplayName(c.name, c.sal, c.rep, c.lang, c.company); got != c.want {
			t.Errorf("PartyDisplayName(%q,%q,%q,%q,%v) = %q, want %q", c.name, c.sal, c.rep, c.lang, c.company, got, c.want)
		}
	}
}
