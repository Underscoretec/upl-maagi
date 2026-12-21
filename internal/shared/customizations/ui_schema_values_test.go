package customizations

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// seedUISchema reads one form from the reference country packs, so these
// tests also guard the shipped Côte d'Ivoire forms.
func seedUISchema(t *testing.T, country, name string) UISchema {
	t.Helper()
	raw, err := os.ReadFile("../../../configs/reference/country_profiles.json")
	require.NoError(t, err)
	var profiles []struct {
		ScopeLevel  string `json:"scope_level"`
		CountryCode string `json:"country_code"`
		Config      struct {
			UISchemas UISchemaSet `json:"ui_schemas"`
		} `json:"config"`
	}
	require.NoError(t, json.Unmarshal(raw, &profiles))
	for _, p := range profiles {
		if p.ScopeLevel == "country" && p.CountryCode == country {
			s, ok := p.Config.UISchemas[name]
			require.True(t, ok, "%s has no %s form", country, name)
			return s
		}
	}
	t.Fatalf("no %s country pack", country)
	return UISchema{}
}

func codes(errs []FieldError) map[string]string {
	out := map[string]string{}
	for _, e := range errs {
		out[e.Field] = e.Code
	}
	return out
}

func TestValidate_CILegalDetails_SeparateNumbers(t *testing.T) {
	schema := seedUISchema(t, "CI", "business_registration")

	clean, errs := schema.Validate(map[string]any{
		"legal_form":           "sarl",
		"share_capital":        "1 000 000",
		"identification":       "separate",
		"idu":                  "CI-ABJ-2005-B-3439", // hidden: not stored
		"rccm":                 " CI-ABJ-2005-B-3439 ",
		"dfe":                  "DFE-12345",
		"ncc":                  "0532236X",
		"postal_box":           "22 BP 278 Abidjan 22",
		"representative_name":  "Jean Kouassi",
		"representative_title": "Gérant",
		"unknown":              "dropped",
	})

	require.Empty(t, errs)
	assert.Equal(t, map[string]any{
		"legal_form":           "sarl",
		"share_capital":        float64(1000000),
		"identification":       "separate",
		"rccm":                 "CI-ABJ-2005-B-3439",
		"dfe":                  "DFE-12345",
		"ncc":                  "0532236X",
		"postal_box":           "22 BP 278 Abidjan 22",
		"representative_name":  "Jean Kouassi",
		"representative_title": "Gérant",
	}, clean)
}

func TestValidate_CILegalDetails_IDUReplacesTheOthers(t *testing.T) {
	schema := seedUISchema(t, "CI", "business_registration")

	clean, errs := schema.Validate(map[string]any{
		"legal_form":           "sarl",
		"identification":       "idu",
		"idu":                  "CI-ABJ-2005-B-3439",
		"representative_name":  "Jean Kouassi",
		"representative_title": "Gérant",
	})

	require.Empty(t, errs, "RCCM, DFE and NCC are not required with an IDU")
	assert.Equal(t, "CI-ABJ-2005-B-3439", clean["idu"])
	assert.NotContains(t, clean, "rccm")
}

func TestValidate_CILegalDetails_Errors(t *testing.T) {
	schema := seedUISchema(t, "CI", "business_registration")

	_, errs := schema.Validate(map[string]any{
		"legal_form":     "corporation",
		"share_capital":  "-5",
		"identification": "separate",
		"rccm":           "ABJ-2005",
		"ncc":            "0532236",
	})

	assert.Equal(t, map[string]string{
		"legal_form":           FieldErrInvalidOption,
		"share_capital":        FieldErrOutOfRange,
		"rccm":                 FieldErrInvalidFormat,
		"dfe":                  FieldErrRequired,
		"ncc":                  FieldErrInvalidFormat,
		"representative_name":  FieldErrRequired,
		"representative_title": FieldErrRequired,
	}, codes(errs))
}

func TestValidate_CIBankAccount_RealRIBs(t *testing.T) {
	schema := seedUISchema(t, "CI", "bank_account")

	for name, rib := range map[string]map[string]any{
		"BNI": {
			"account_name": "AGIRE GROUP", "bank_code": "CI092", "branch_code": "01009",
			"account_number": "003395090008", "rib_key": "74",
			"iban": "CI93 CI09 2010 0900 3395 0900 0874", "swift_code": "CSSSCIABXXX",
		},
		"Orabank": {
			"account_name": "AGIRE GROUP", "bank_code": "CI121", "branch_code": "01301",
			"account_number": "030416607001", "rib_key": "71",
			"iban": "CI93CI1210130103041660700171", "swift_code": "ORBKCIAB",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, errs := schema.Validate(rib)
			assert.Empty(t, errs)
		})
	}

	_, errs := schema.Validate(map[string]any{"account_name": "X", "bank_code": "CI092", "branch_code": "1009", "account_number": 3395090008, "rib_key": "74"})
	assert.Equal(t, map[string]string{"branch_code": FieldErrInvalidFormat, "account_number": FieldErrInvalidType}, codes(errs))
}
