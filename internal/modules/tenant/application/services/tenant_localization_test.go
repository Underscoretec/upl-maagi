package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Express creation: the request's values, else the country's, else the
// platform fallbacks. Dakar is no longer anyone's default.
func TestBuildLocalizationConfig_FromCountry(t *testing.T) {
	s := &TenantService{}

	ci := s.buildLocalizationConfig("CI", "", "", "")
	assert.Equal(t, "fr", ci.PrimaryLanguage)
	assert.Equal(t, "XOF", ci.Currency)
	assert.Equal(t, "Africa/Abidjan", ci.Timezone)

	gh := s.buildLocalizationConfig("GH", "", "", "")
	assert.Equal(t, "en", gh.PrimaryLanguage)
	assert.Equal(t, "GHS", gh.Currency)
	assert.Equal(t, ".", gh.NumberFormat.DecimalSeparator, "English number format follows the language")

	asked := s.buildLocalizationConfig("CI", "en", "UTC", "EUR")
	assert.Equal(t, "en", asked.PrimaryLanguage)
	assert.Equal(t, "UTC", asked.Timezone)
	assert.Equal(t, "EUR", asked.Currency)

	none := s.buildLocalizationConfig("", "", "", "")
	assert.Equal(t, "fr", none.PrimaryLanguage)
	assert.Equal(t, "XOF", none.Currency)
	assert.Empty(t, none.Timezone)
}
