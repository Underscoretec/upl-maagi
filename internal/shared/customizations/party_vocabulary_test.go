package customizations

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// referenceVocabulary reads a country's vocabulary from the reference country pack.
func referenceVocabulary(t *testing.T, country string) PartyVocabulary {
	t.Helper()
	raw, err := os.ReadFile("../../../configs/reference/country_profiles.json")
	require.NoError(t, err)
	var rows []struct {
		CountryCode *string `json:"country_code"`
		Config      struct {
			UISchemas UISchemaSet `json:"ui_schemas"`
		} `json:"config"`
	}
	require.NoError(t, json.Unmarshal(raw, &rows))
	for _, r := range rows {
		if r.CountryCode != nil && *r.CountryCode == country {
			return PartyVocabularyFromSchemas(r.Config.UISchemas)
		}
	}
	t.Fatalf("no %s pack", country)
	return PartyVocabulary{}
}

func TestPartyVocabulary_CoteDIvoire(t *testing.T) {
	ci := referenceVocabulary(t, "CI")
	owners := map[string]string{
		"Particulier": "individual", "personne physique": "individual", "EI": "individual_enterprise",
		"Entreprise individuelle": "individual_enterprise", "SOCIETE": "company", "Association / ONG": "nonprofit",
		"ONG": "nonprofit", "État": "public_body", "Autre organisation": "other_organization",
		"company": "company", "association": "nonprofit", "Indivision": "joint_tenancy",
	}
	for in, want := range owners {
		got, ok := ci.OwnerCategory(in)
		assert.True(t, ok, in)
		assert.Equal(t, want, got, in)
	}
	_, ok := ci.OwnerCategory("trust")
	assert.False(t, ok, "Côte d'Ivoire offers no trust")
	_, ok = ci.RenterCategory("Indivision")
	assert.False(t, ok, "indivision is an owner category only")
	got, ok := ci.RenterCategory("Organisme public")
	assert.True(t, ok)
	assert.Equal(t, "public_body", got)

	legal := map[string]string{"S.C.I": "sci", "Société civile immobilière": "sci", "SARL": "sarl", "sas": "sas", "Autre": "other", "": ""}
	for in, want := range legal {
		got, ok := ci.LegalForm(in)
		assert.True(t, ok, in)
		assert.Equal(t, want, got, in)
	}
	_, ok = ci.LegalForm("EURL")
	assert.False(t, ok, "EURL is a French legal form, not an Ivorian one")
}

func TestPartyVocabulary_OtherCountriesAndPlatform(t *testing.T) {
	fr := referenceVocabulary(t, "FR")
	got, ok := fr.LegalForm("EURL")
	assert.True(t, ok)
	assert.Equal(t, "eurl", got)
	_, ok = fr.OwnerCategory("Particulier")
	assert.False(t, ok, "the Ivorian labels do not leak into France, which declares no categories")
	got, ok = fr.OwnerCategory("company")
	assert.True(t, ok)
	assert.Equal(t, "company", got)

	var platform PartyVocabulary
	got, ok = platform.OwnerCategory("trust")
	assert.True(t, ok, "without a country list every platform code is accepted")
	assert.Equal(t, "trust", got)
	got, ok = platform.LegalForm("Any Form")
	assert.True(t, ok)
	assert.Equal(t, "any_form", got)
	_, ok = platform.RenterCategory("joint_tenancy")
	assert.False(t, ok)
}

func TestFoldLabel(t *testing.T) {
	assert.Equal(t, "societe civile immobiliere", FoldLabel("  Société  Civile-Immobilière "))
	assert.Equal(t, "sci", FoldLabel("S.C.I"))
	assert.Equal(t, "individual enterprise", FoldLabel("individual_enterprise"))
}

func TestPartyVocabulary_TaxNumber(t *testing.T) {
	ci := referenceVocabulary(t, "CI")
	for in, want := range map[string]string{"1234567A": "1234567A", " 1234567 a ": "1234567 A", "": ""} {
		got, ok := ci.TaxNumber(in)
		assert.True(t, ok, in)
		assert.Equal(t, want, got, in)
	}
	for _, bad := range []string{"123", "ABCDEFGH", "12345678"} {
		_, ok := ci.TaxNumber(bad)
		assert.False(t, ok, "%s is not an NCC", bad)
	}
	var platform PartyVocabulary
	got, ok := platform.TaxNumber("any number 42")
	assert.True(t, ok, "without a country format any number up to 40 characters")
	assert.Equal(t, "ANY NUMBER 42", got)
	_, ok = platform.TaxNumber("x234567890123456789012345678901234567890z")
	assert.False(t, ok)
}
