package handlers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
)

// The default deposit holder resolves agency (L2) over country (L1) over platform (L0).
func TestResolveKnob_DepositCustodyDefault(t *testing.T) {
	def, ok := customizations.Def("leasing.deposit_custody_default")
	if !ok {
		t.Fatal("leasing.deposit_custody_default is not registered")
	}
	ci := map[string]any{"leasing.deposit_custody_default": "held_by_owner"}
	none := tenantDomain.ConfigLayerSnapshot{}

	v, level := resolveKnob(def, nil, nil, none, customizations.EntityOverrides{}, nil)
	assert.Equal(t, "held_by_agency", v)
	assert.Equal(t, levelPlatform, level)

	v, level = resolveKnob(def, nil, nil, none, customizations.EntityOverrides{}, ci)
	assert.Equal(t, "held_by_owner", v)
	assert.Equal(t, levelCountry, level)

	agency := tenantDomain.ConfigLayerSnapshot{Overrides: map[string]any{"leasing.deposit_custody_default": "held_by_agency"}}
	v, level = resolveKnob(def, nil, nil, agency, customizations.EntityOverrides{}, ci)
	assert.Equal(t, "held_by_agency", v)
	assert.Equal(t, levelTenant, level)
}
