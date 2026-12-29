package processors

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/customizations"
)

// countryContext carries a country's vocabulary from the reference country pack.
func countryContext(t *testing.T, country string) context.Context {
	t.Helper()
	raw, err := os.ReadFile("../../../../../configs/reference/country_profiles.json")
	require.NoError(t, err)
	var rows []struct {
		CountryCode *string `json:"country_code"`
		Config      struct {
			UISchemas customizations.UISchemaSet `json:"ui_schemas"`
		} `json:"config"`
	}
	require.NoError(t, json.Unmarshal(raw, &rows))
	for _, r := range rows {
		if r.CountryCode != nil && *r.CountryCode == country {
			return customizations.WithPartyVocabulary(context.Background(), customizations.PartyVocabularyFromSchemas(r.Config.UISchemas))
		}
	}
	t.Fatalf("no %s pack", country)
	return nil
}

func TestImportPartyCategories_CoteDIvoire(t *testing.T) {
	ctx := countryContext(t, "CI")
	renters := map[string]string{
		"": "individual", "individual": "individual", "Particulier": "individual",
		"Entreprise individuelle": "individual_enterprise", "EI": "individual_enterprise",
		"company": "company", "Société": "company",
		"association": "nonprofit", "Association / ONG": "nonprofit",
		"government": "public_body", "Organisme public": "public_body",
		"Autre organisation": "other_organization",
	}
	for in, want := range renters {
		got, ok := importRenterCategory(ctx, in)
		assert.True(t, ok, in)
		assert.Equal(t, want, got, in)
	}
	_, ok := importRenterCategory(ctx, "Indivision")
	assert.False(t, ok, "a renter is never an indivision")
	got, ok := importRenterCategory(ctx, " Martian ")
	assert.False(t, ok)
	assert.Equal(t, "Martian", got, "the trimmed value is kept for the row error")

	got, ok = importOwnerCategory(ctx, "Indivision")
	assert.True(t, ok)
	assert.Equal(t, "joint_tenancy", got, "indivision is kept for the succession review")
	_, ok = importOwnerCategory(ctx, "trust")
	assert.False(t, ok, "Côte d'Ivoire offers no trust")

	result := &importDomain.ProcessResult{}
	assert.Equal(t, "sci", importLegalForm(ctx, map[string]string{"owner_legal_form": "S.C.I"}, "company", result, "owner_legal_form"))
	assert.Empty(t, importLegalForm(ctx, map[string]string{"owner_legal_form": "SARL"}, "individual", result, "owner_legal_form"), "a person has none")
	assert.Empty(t, importLegalForm(ctx, map[string]string{"owner_legal_form": "EURL"}, "company", result, "owner_legal_form"))
	assert.Contains(t, result.Metadata, warnLegalFormUnknown, "a legal form the country does not have warns")
}

func TestImportPartyCategories_NoCountryLabels(t *testing.T) {
	ctx := context.Background() // no country vocabulary: codes only
	got, ok := importOwnerCategory(ctx, "company")
	assert.True(t, ok)
	assert.Equal(t, "company", got)
	_, ok = importOwnerCategory(ctx, "Particulier")
	assert.False(t, ok, "labels come from a country pack")
	assert.True(t, isOrganizationCategory("nonprofit"))
	assert.False(t, isOrganizationCategory("individual_enterprise"))
}
