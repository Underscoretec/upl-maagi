package handlers

import (
	"regexp"
	"strings"
	"testing"

	tenantDomain "maagi/internal/modules/tenant/domain"
)

// The domain regex the generated code must satisfy.
var catalogRegex = regexp.MustCompile(`^[a-z][a-z0-9_]{2,40}$`)

// ─── labelToSlug ────────────────────────────────────────────────────────────

func TestLabelToSlug_HappyPath(t *testing.T) {
	cases := map[string]string{
		"Entretien piscine":         "entretien_piscine",
		"Frais d'agence":            "frais_d_agence",
		"POOL FEE":                  "pool_fee",
		"pool  fee  ":               "pool_fee",
		"parking-fee":               "parking_fee",
		"café & thé":                "caf_th",
		"Fee2024":                   "fee2024",
		"__leading_underscores__":   "leading_underscores",
		"Frais Notaire  (spécial)":  "frais_notaire_sp_cial",
	}
	for in, want := range cases {
		got := labelToSlug(in)
		if got != want {
			t.Errorf("labelToSlug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLabelToSlug_EmptyOrOnlyPunctuation(t *testing.T) {
	for _, in := range []string{"", "   ", "!!!", "🙂"} {
		got := labelToSlug(in)
		if got != "" {
			t.Errorf("labelToSlug(%q) = %q, want empty", in, got)
		}
	}
}

// ─── generateFeeCodeFromLabel ────────────────────────────────────────────────

func TestGenerateFeeCodeFromLabel_MatchesDomainRegex(t *testing.T) {
	labels := []string{
		"Entretien piscine",
		"POOL FEE",
		"Frais d'agence",
		"🙂",         // fully non-ASCII → slug 'x'
		"x",         // single char → slug 'x' padded by suffix
		"café",      // accents stripped
	}
	seen := map[string]bool{}
	for _, l := range labels {
		code, err := generateFeeCodeFromLabel(l, seen)
		if err != nil {
			t.Fatalf("generateFeeCodeFromLabel(%q): unexpected error %+v", l, err)
		}
		if !catalogRegex.MatchString(code) {
			t.Errorf("generateFeeCodeFromLabel(%q) = %q, does not match domain regex", l, code)
		}
		if seen[code] {
			t.Errorf("duplicate code generated: %q", code)
		}
		seen[code] = true
	}
}

func TestGenerateFeeCodeFromLabel_SuffixVariesForSameLabel(t *testing.T) {
	// Same label twice must yield different codes so a duplicated
	// "Entretien piscine" doesn't collide.
	seen := map[string]bool{}
	a, err := generateFeeCodeFromLabel("Entretien piscine", seen)
	if err != nil {
		t.Fatal(err)
	}
	seen[a] = true
	b, err := generateFeeCodeFromLabel("Entretien piscine", seen)
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Errorf("expected different codes, got %q twice", a)
	}
	if !strings.HasPrefix(a, "entretien_piscine_") || !strings.HasPrefix(b, "entretien_piscine_") {
		t.Errorf("codes should share the slug prefix: a=%q b=%q", a, b)
	}
}

func TestGenerateFeeCodeFromLabel_LongLabelCapsSlug(t *testing.T) {
	long := "This is an unreasonably long fee name that should get capped to a sensible slug"
	code, err := generateFeeCodeFromLabel(long, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	if !catalogRegex.MatchString(code) {
		t.Errorf("long-label code %q does not match domain regex", code)
	}
	if len(code) > 41 {
		t.Errorf("code %q too long: %d chars, max 41", code, len(code))
	}
}

// ─── resolveFeeEntry ────────────────────────────────────────────────────────

func TestResolveFeeEntry_FullEntry_RoundTripsUnchanged(t *testing.T) {
	entry := FeeCatalogEntry{
		Code:          "agency_fee",
		Translations:  map[string]string{"fr": "Frais d'agence"},
		DefaultAmount: "50000",
		Currency:      "XOF",
		DefaultKind:   "fixed",
	}
	out, verr := resolveFeeEntry(entry, "", map[string]bool{})
	if verr != nil {
		t.Fatalf("resolveFeeEntry: %+v", verr)
	}
	if out.Code != "agency_fee" || out.DefaultAmount != "50000" || out.Translations["fr"] != "Frais d'agence" {
		t.Errorf("round-trip mismatch: %+v", out)
	}
}

func TestResolveFeeEntry_LabelOnly_GeneratesCodeAndTranslations(t *testing.T) {
	entry := FeeCatalogEntry{
		Label:         "Entretien piscine",
		DefaultAmount: "10000",
		Currency:      "XOF",
		DefaultKind:   "fixed",
	}
	out, verr := resolveFeeEntry(entry, "fr", map[string]bool{})
	if verr != nil {
		t.Fatalf("resolveFeeEntry: %+v", verr)
	}
	if !strings.HasPrefix(out.Code, "entretien_piscine_") {
		t.Errorf("code should start with slug: got %q", out.Code)
	}
	if got := out.Translations["fr"]; got != "Entretien piscine" {
		t.Errorf("translations[fr] = %q, want %q", got, "Entretien piscine")
	}
	if _, ok := out.Translations["en"]; ok {
		t.Errorf("translations should NOT carry en for a French-only tenant; got %+v", out.Translations)
	}
}

func TestResolveFeeEntry_LabelOnly_MissingLocale_ReturnsError(t *testing.T) {
	entry := FeeCatalogEntry{Label: "Pool", DefaultAmount: "0", Currency: "XOF", DefaultKind: "fixed"}
	_, verr := resolveFeeEntry(entry, "", map[string]bool{})
	if verr == nil {
		t.Fatal("expected error when primaryLocale is empty for a label-only entry")
	}
}

func TestResolveFeeEntry_LabelOnlyResultsSatisfyDomainValidate(t *testing.T) {
	entry := FeeCatalogEntry{
		Label:         "Entretien piscine",
		DefaultAmount: "10000",
		Currency:      "XOF",
		DefaultKind:   "fixed",
	}
	out, verr := resolveFeeEntry(entry, "fr", map[string]bool{})
	if verr != nil {
		t.Fatalf("resolveFeeEntry: %+v", verr)
	}
	// The domain's own Validate is the authoritative gate; if we
	// generate anything that fails it, we've broken the contract.
	if err := (tenantDomain.CatalogFee{
		Code:          out.Code,
		Translations:  out.Translations,
		DefaultAmount: out.DefaultAmount,
		Currency:      out.Currency,
		DefaultKind:   out.DefaultKind,
	}).Validate(); err != nil {
		t.Errorf("generated CatalogFee failed domain Validate: %v (fee: %+v)", err, out)
	}
}
