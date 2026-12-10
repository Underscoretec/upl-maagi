package domain

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocalizationForCountry(t *testing.T) {
	ci, ok := LocalizationForCountry(" ci ")
	require.True(t, ok)
	assert.Equal(t, CountryLocalization{Language: "fr", Currency: "XOF", Timezone: "Africa/Abidjan"}, ci)

	cm, _ := LocalizationForCountry("CM")
	assert.Equal(t, "XAF", cm.Currency, "Cameroon uses the Central African franc")

	us, ok := LocalizationForCountry("US")
	require.True(t, ok)
	assert.Empty(t, us.Timezone, "no single time zone")

	_, ok = LocalizationForCountry("ZZ")
	assert.False(t, ok)
}

func TestCountryLocalizations_AreValid(t *testing.T) {
	for code, l := range CountryLocalizations() {
		assert.Contains(t, []string{"fr", "en"}, l.Language, code)
		assert.Len(t, l.Currency, 3, code)
		if l.Timezone != "" {
			_, err := time.LoadLocation(l.Timezone)
			assert.NoError(t, err, code)
		}
	}
}

// Every country with a country pack has a default localization.
func TestCountryLocalizations_CoverEveryCountryPack(t *testing.T) {
	data, err := os.ReadFile("../../../configs/reference/country_profiles.json")
	require.NoError(t, err)
	var packs []struct {
		CountryCode *string   `json:"country_code"`
		Countries   *[]string `json:"countries"`
	}
	require.NoError(t, json.Unmarshal(data, &packs))
	for _, p := range packs {
		codes := []string{}
		if p.CountryCode != nil {
			codes = append(codes, *p.CountryCode)
		}
		if p.Countries != nil {
			codes = append(codes, *p.Countries...)
		}
		for _, c := range codes {
			_, ok := LocalizationForCountry(c)
			assert.True(t, ok, "country %s has a pack but no default localization", c)
		}
	}
}
