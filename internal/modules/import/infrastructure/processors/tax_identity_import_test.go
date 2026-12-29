package processors

import (
	"testing"

	"github.com/stretchr/testify/assert"

	importDomain "maagi/internal/modules/import/domain"
)

// The manager's capacity is read by label from the country's list; an unknown one is left empty with a
// warning, and none is read without a manager.
func TestImportRepresentativeCapacity(t *testing.T) {
	ctx := countryContext(t, "CI")
	result := &importDomain.ProcessResult{Metadata: map[string]interface{}{}}
	assert.Equal(t, "gerant", importRepresentativeCapacity(ctx, map[string]string{"owner_manager_capacity": "Gérant", "owner_manager_name": "Jean Dupont"}, result, "owner_manager_capacity", "owner_manager_name"))
	assert.Equal(t, "", importRepresentativeCapacity(ctx, map[string]string{"owner_manager_capacity": "Gérant"}, result, "owner_manager_capacity", "owner_manager_name"), "no manager, no capacity")
	assert.Empty(t, result.Metadata)
	assert.Equal(t, "", importRepresentativeCapacity(ctx, map[string]string{"owner_manager_capacity": "Astronaute", "owner_manager_name": "Jean Dupont"}, result, "owner_manager_capacity", "owner_manager_name"))
	assert.Contains(t, result.Metadata, warnCapacityUnknown)
}

// A renter tax number is kept in the country's format; one that does not match is left empty with a warning.
func TestImportRenterTaxNumber(t *testing.T) {
	ctx := countryContext(t, "CI")
	result := &importDomain.ProcessResult{Metadata: map[string]interface{}{}}
	assert.Equal(t, "1234567A", importRenterTaxNumber(ctx, map[string]string{"renter_tax_number": " 1234567a "}, result, "renter_tax_number"))
	assert.Empty(t, result.Metadata)
	assert.Equal(t, "", importRenterTaxNumber(ctx, map[string]string{"renter_tax_number": "not a number"}, result, "renter_tax_number"))
	assert.Contains(t, result.Metadata, warnTaxNumberInvalid)
}
