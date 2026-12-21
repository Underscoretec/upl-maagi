package domain_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "maagi/internal/modules/tax/domain"
)

// The shipped Côte d'Ivoire pack carries a valid tax authority: names, the identifier label and tax
// centres with unique codes.
func TestCIPackTaxAuthority(t *testing.T) {
	raw, err := os.ReadFile("../../../../configs/reference/country_profiles.json")
	require.NoError(t, err)
	var profiles []struct {
		CountryCode string `json:"country_code"`
		Config      struct {
			Tax struct {
				Authority *domain.TaxAuthority `json:"authority"`
			} `json:"tax"`
		} `json:"config"`
	}
	require.NoError(t, json.Unmarshal(raw, &profiles))
	var ci *domain.TaxAuthority
	for _, p := range profiles {
		if p.CountryCode == "CI" {
			ci = p.Config.Tax.Authority
		}
	}
	require.NotNil(t, ci, "the CI pack has a tax authority")
	require.NoError(t, ci.Validate())
	assert.Equal(t, "DGI", ci.ShortName["fr"])
	assert.Equal(t, "Numéro de compte contribuable (NCC)", ci.IdentifierLabel["fr"])
	assert.NotEmpty(t, ci.TaxCentres)
	assert.NotEmpty(t, ci.Source)
}

func TestTaxAuthorityValidation(t *testing.T) {
	ok := domain.TaxAuthority{
		Name: map[string]string{"en": "Revenue Authority"}, ShortName: map[string]string{"en": "RA"},
		TaxCentres: []domain.TaxAuthorityOffice{{Code: "north", Name: "North office"}},
	}
	require.NoError(t, ok.Validate())

	noName := ok
	noName.Name = map[string]string{"fr": "Autorité"}
	assertFiscalCode(t, noName.Validate(), domain.ErrCodeInvalidAuthority)

	repeated := ok
	repeated.TaxCentres = []domain.TaxAuthorityOffice{{Code: "north", Name: "A"}, {Code: "north", Name: "B"}}
	assertFiscalCode(t, repeated.Validate(), domain.ErrCodeInvalidAuthority)

	badCode := ok
	badCode.AccountingPosts = []domain.TaxAuthorityOffice{{Code: "CI-ABJ-PLT", Name: "Plateau"}}
	assertFiscalCode(t, badCode.Validate(), domain.ErrCodeInvalidAuthority)

	unnamed := ok
	unnamed.TaxCentres = []domain.TaxAuthorityOffice{{Code: "south"}}
	assertFiscalCode(t, unnamed.Validate(), domain.ErrCodeInvalidAuthority)

	empty := domain.TaxAuthority{Name: ok.Name, ShortName: ok.ShortName}.WithEmptyLists()
	assert.NotNil(t, empty.TaxCentres)
	assert.NotNil(t, empty.AccountingPosts)
}

func TestTaxAuthorityRegistry(t *testing.T) {
	a := domain.TaxAuthority{Name: map[string]string{"en": "Revenue Authority"}, ShortName: map[string]string{"en": "RA"}}
	domain.SetCountryTaxAuthorities(map[string]domain.TaxAuthority{"zz": a})
	got, ok := domain.GetCountryTaxAuthority("ZZ")
	require.True(t, ok)
	assert.Equal(t, "RA", got.ShortName["en"])
	domain.SetCountryTaxAuthorities(nil) // an empty load never blanks what is loaded
	_, ok = domain.GetCountryTaxAuthority("zz")
	assert.True(t, ok)
	_, ok = domain.GetCountryTaxAuthority("CI")
	assert.False(t, ok)
}
