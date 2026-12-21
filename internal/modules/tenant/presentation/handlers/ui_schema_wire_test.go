package handlers

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/customizations"
)

// A conditional field keeps its applies_when in the response, so the form can
// show it only while the controlling field has that value.
func TestFieldsToWire_PassesAppliesWhenThrough(t *testing.T) {
	out := fieldsToWire([]customizations.UISchemaField{
		{Key: "identification", Input: "select", Required: true},
		{Key: "idu", Input: "text", Required: true, AppliesWhen: json.RawMessage(`{"identification":"idu"}`)},
	})

	body, err := json.Marshal(out)
	require.NoError(t, err)

	var fields []map[string]any
	require.NoError(t, json.Unmarshal(body, &fields))
	require.Len(t, fields, 2)
	assert.NotContains(t, fields[0], "applies_when")
	assert.Equal(t, map[string]any{"identification": "idu"}, fields[1]["applies_when"])
}
