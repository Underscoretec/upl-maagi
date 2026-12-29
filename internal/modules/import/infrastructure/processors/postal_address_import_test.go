package processors

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/customizations"
)

// The Côte d'Ivoire pack reads KCRA's post office boxes typed in the street column as postal addresses.
func TestImportPostalAddress_CoteDIvoire(t *testing.T) {
	ctx := countryContext(t, "CI")
	result := &importDomain.ProcessResult{Metadata: map[string]interface{}{}}

	a, street := importPostalAddress(ctx, map[string]string{"owner_address_street": "08 Bp 2422 Abidjan 08"}, result, "owner_postal_address", "owner_address_street")
	require.NotNil(t, a)
	assert.Equal(t, "08 Bp 2422 Abidjan 08", a.Line)
	assert.Equal(t, map[string]string{"kind": "po_box", "line1": "08 Bp 2422", "locality": "Abidjan 08"}, a.Fields)
	assert.Empty(t, street, "the box moves out of the street")

	a, street = importPostalAddress(ctx, map[string]string{"owner_address_street": "Cocody Angré 8e tranche"}, result, "owner_postal_address", "owner_address_street")
	assert.Nil(t, a)
	assert.Equal(t, "Cocody Angré 8e tranche", street, "a real street stays a street")

	a, street = importPostalAddress(ctx, map[string]string{"owner_postal_address": "Bp 1452 Daloa", "owner_address_street": "Quartier Lobia"}, result, "owner_postal_address", "owner_address_street")
	require.NotNil(t, a)
	assert.Equal(t, "Bp 1452 Daloa", a.Line)
	assert.Equal(t, "Quartier Lobia", street)

	a, _ = importPostalAddress(ctx, map[string]string{"renter_postal_address": "rue des jardins"}, result, "renter_postal_address", "")
	assert.Nil(t, a, "an unreadable postal address is left empty")
	assert.Contains(t, result.Metadata, warnPostalAddressUnreadable)

	none, street := importPostalAddress(context.Background(), map[string]string{"owner_address_street": "08 Bp 2422 Abidjan 08"}, result, "owner_postal_address", "owner_address_street")
	assert.Nil(t, none, "a country without the schema reads no box")
	assert.Equal(t, "08 Bp 2422 Abidjan 08", street)
}

// The Côte d'Ivoire pack lists representative capacities with their labels and aliases.
func TestRepresentativeCapacity_CoteDIvoire(t *testing.T) {
	v := customizations.PartyVocabularyFrom(countryContext(t, "CI"))
	for raw, want := range map[string]string{"gerant": "gerant", "Gérante": "gerant", "PDG": "president_directeur_general", "Directeur général": "directeur_general", "": ""} {
		got, ok := v.RepresentativeCapacity(raw)
		assert.True(t, ok, raw)
		assert.Equal(t, want, got, raw)
	}
	_, ok := v.RepresentativeCapacity("astronaut")
	assert.False(t, ok, "a capacity the country does not list")
	none, ok := customizations.PartyVocabulary{}.RepresentativeCapacity("Trustee")
	assert.True(t, ok)
	assert.Equal(t, "trustee", none, "a country without the list accepts a well-formed code")
}
