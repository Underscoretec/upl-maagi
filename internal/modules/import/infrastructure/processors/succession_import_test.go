package processors

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	importDomain "maagi/internal/modules/import/domain"
)

// An imported succession opens verified (no checks for migrated estates), with the deceased when given.
func TestImportSuccession(t *testing.T) {
	assert.Nil(t, importSuccession(map[string]string{"owner_deceased_name": "X"}, "company", "owner_deceased_name", "owner_death_date", nil),
		"only successions")
	o := importSuccession(map[string]string{"owner_deceased_name": " Kouassi Bernard ", "owner_death_date": "2024-03-01"}, "succession", "owner_deceased_name", "owner_death_date", nil)
	require.NotNil(t, o)
	assert.True(t, o.Verified)
	assert.Equal(t, "Kouassi Bernard", o.DeceasedName)
	require.NotNil(t, o.DeathDate)
	assert.Equal(t, "2024-03-01", o.DeathDate.Format("2006-01-02"))
	result := &importDomain.ProcessResult{Metadata: map[string]interface{}{}}
	bare := importSuccession(map[string]string{"owner_death_date": "01/03/2024"}, "succession", "owner_deceased_name", "owner_death_date", result)
	require.NotNil(t, bare)
	assert.True(t, bare.Verified, "no columns needed")
	assert.Nil(t, bare.DeathDate, "only YYYY-MM-DD is read")
	assert.Contains(t, result.Metadata, warnDeathDateUnreadable)
}
