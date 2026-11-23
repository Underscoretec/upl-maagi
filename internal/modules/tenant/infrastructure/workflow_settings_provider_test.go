package infrastructure_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

// TestTenantSettings_JSONRoundTrip verifies TenantWorkflowOverrides (with
// DocumentOutputOverrides) serialize/deserialize correctly through the JSONB
// path the provider now uses (encoding/json into/out of the settings column).
//
// The provider's DB path (GetWorkflowOverrides/SaveWorkflowOverrides) is a thin
// mirror of the tenant repository's shipped getSettings/mutateSettings helpers
// (database.InTenantTx + tenantdb.GetTenantSettings/UpdateTenantSettings), so it
// carries no bespoke SQL of its own; the retired dev-DB round-trip tests here
// relied on GORM and on a now-removed WithContext-vs-GetDB bug that no longer
// exists (the provider always scopes itself via InTenantTx).
func TestTenantSettings_JSONRoundTrip(t *testing.T) {
	overrides := sharedDomain.TenantWorkflowOverrides{
		EnabledStages: map[string]bool{
			"visiting":   true,
			"in_vetting": false,
		},
		DocumentOutputOverrides: map[string][]sharedDomain.DocumentOutput{
			"approved": {
				{DocumentType: "proposal_invoice", Enabled: true, TemplateID: "test-uuid"},
			},
		},
	}

	// Marshal
	data, err := json.Marshal(overrides)
	require.NoError(t, err)
	t.Logf("Serialized: %s", string(data))

	assert.Contains(t, string(data), `"document_output_overrides"`)
	assert.Contains(t, string(data), `"proposal_invoice"`)
	assert.Contains(t, string(data), `"test-uuid"`)

	// Unmarshal back
	var decoded sharedDomain.TenantWorkflowOverrides
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.True(t, decoded.EnabledStages["visiting"])
	assert.False(t, decoded.EnabledStages["in_vetting"])
	require.Len(t, decoded.DocumentOutputOverrides["approved"], 1)
	assert.Equal(t, "proposal_invoice", decoded.DocumentOutputOverrides["approved"][0].DocumentType)
	assert.True(t, decoded.DocumentOutputOverrides["approved"][0].Enabled)
	assert.Equal(t, "test-uuid", decoded.DocumentOutputOverrides["approved"][0].TemplateID)

	// Now test through the settings shape the provider reads/writes.
	settings := struct {
		Workflows map[string]sharedDomain.TenantWorkflowOverrides `json:"workflows,omitempty"`
	}{
		Workflows: map[string]sharedDomain.TenantWorkflowOverrides{
			"prospect_to_renter": overrides,
		},
	}

	settingsJSON, err := json.Marshal(settings)
	require.NoError(t, err)
	t.Logf("Full settings JSON: %s", string(settingsJSON))

	assert.Contains(t, string(settingsJSON), `"workflows"`)
	assert.Contains(t, string(settingsJSON), `"prospect_to_renter"`)
	assert.Contains(t, string(settingsJSON), `"document_output_overrides"`)

	var decodedSettings struct {
		Workflows map[string]sharedDomain.TenantWorkflowOverrides `json:"workflows,omitempty"`
	}
	err = json.Unmarshal(settingsJSON, &decodedSettings)
	require.NoError(t, err)

	ptr := decodedSettings.Workflows["prospect_to_renter"]
	require.NotNil(t, ptr.DocumentOutputOverrides)
	require.Len(t, ptr.DocumentOutputOverrides["approved"], 1)
	assert.Equal(t, "proposal_invoice", ptr.DocumentOutputOverrides["approved"][0].DocumentType)

	fmt.Println("JSON round-trip test passed")
}
