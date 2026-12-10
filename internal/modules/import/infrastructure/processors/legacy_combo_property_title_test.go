package processors

import (
	"testing"

	"github.com/stretchr/testify/assert"

	importDomain "maagi/internal/modules/import/domain"
)

func TestWarnMissingPropertyTitle(t *testing.T) {
	result := &importDomain.ProcessResult{Metadata: map[string]interface{}{}}
	warnMissingPropertyTitle(map[string]string{"legacy_property_id": "248", "property_title": " "}, result)
	assert.Contains(t, result.Metadata["warning_property_title_missing"], "248")
	assert.Equal(t,
		map[string]string{"legacy_property_id": "248", "title": "Property 248"},
		result.Metadata["warning_property_title_missing_params"])

	titled := &importDomain.ProcessResult{Metadata: map[string]interface{}{}}
	warnMissingPropertyTitle(map[string]string{"legacy_property_id": "7", "property_title": "Villa Basse"}, titled)
	assert.NotContains(t, titled.Metadata, "warning_property_title_missing")

	// A nil result (no row to report on) is ignored.
	warnMissingPropertyTitle(map[string]string{"legacy_property_id": "9"}, nil)
}

func TestFallbackPropertyTitle(t *testing.T) {
	assert.Equal(t, "Property 595", fallbackPropertyTitle(map[string]string{"legacy_property_id": " 595 "}))
	assert.Equal(t, "Imported Property", fallbackPropertyTitle(map[string]string{}))
}
