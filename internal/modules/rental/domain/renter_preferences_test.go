package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// ============================================================================
// Bug #270: Preference fields collected by frontend but not in backend
// ============================================================================

func TestRentalPreferences_MissingFields(t *testing.T) {
	t.Run("property_types field exists and can be set", func(t *testing.T) {
		prefs := RentalPreferences{
			MaxRent:       500000,
			Currency:      "XOF",
			PropertyTypes: []string{"apartment", "house"},
		}
		assert.Equal(t, []string{"apartment", "house"}, prefs.PropertyTypes,
			"Bug #270: property_types should be stored in RentalPreferences")
	})

	t.Run("lease_duration field exists and can be set", func(t *testing.T) {
		prefs := RentalPreferences{
			MaxRent:       500000,
			Currency:      "XOF",
			LeaseDuration: 12,
		}
		assert.Equal(t, 12, prefs.LeaseDuration,
			"Bug #270: lease_duration (months) should be stored in RentalPreferences")
	})

	t.Run("number_of_occupants field exists and can be set", func(t *testing.T) {
		prefs := RentalPreferences{
			MaxRent:            500000,
			Currency:           "XOF",
			NumberOfOccupants:  3,
		}
		assert.Equal(t, 3, prefs.NumberOfOccupants,
			"Bug #270: number_of_occupants should be stored in RentalPreferences")
	})

	t.Run("pet_details field exists and can be set", func(t *testing.T) {
		prefs := RentalPreferences{
			MaxRent:     500000,
			Currency:    "XOF",
			PetFriendly: true,
			PetDetails:  "1 small dog, vaccinated",
		}
		assert.Equal(t, "1 small dog, vaccinated", prefs.PetDetails,
			"Bug #270: pet_details should complement the pet_friendly boolean")
	})
}
