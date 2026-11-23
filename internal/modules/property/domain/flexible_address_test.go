package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFlexibleAddress_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		address  FlexibleAddress
		expected bool
	}{
		{
			name: "valid with street address",
			address: FlexibleAddress{
				Street:  "123 Avenue Bourguiba",
				City:    "Dakar",
				Country: "Senegal",
			},
			expected: true,
		},
		{
			name: "valid with cadastral reference",
			address: FlexibleAddress{
				CadastralReference: "TF 1234/DK",
				Municipality:       "Dakar-Plateau",
				Country:            "Senegal",
			},
			expected: true,
		},
		{
			name: "valid with lot number and municipality",
			address: FlexibleAddress{
				LotNumber:    "123",
				Municipality: "Dakar-Plateau",
				Country:      "Senegal",
			},
			expected: true,
		},
		{
			name: "valid with parcel and municipality",
			address: FlexibleAddress{
				Parcel:       "456",
				Municipality: "Dakar-Plateau",
				Country:      "Senegal",
			},
			expected: true,
		},
		{
			name: "valid with GPS coordinates",
			address: FlexibleAddress{
				Latitude:  floatPtr(14.6937),
				Longitude: floatPtr(-17.4441),
				Country:   "Senegal",
			},
			expected: true,
		},
		{
			name: "valid with description and city",
			address: FlexibleAddress{
				Description: "Near Marché Sandaga, behind the mosque",
				City:        "Dakar",
				Country:     "Senegal",
			},
			expected: true,
		},
		{
			name: "valid with description and municipality",
			address: FlexibleAddress{
				Description:  "Near the new market",
				Municipality: "Thiès-Nord",
				Country:      "Senegal",
			},
			expected: true,
		},
		{
			name: "invalid - lot without municipality",
			address: FlexibleAddress{
				LotNumber: "123",
				Country:   "Senegal",
			},
			expected: false,
		},
		{
			name: "invalid - only latitude",
			address: FlexibleAddress{
				Latitude: floatPtr(14.6937),
				Country:  "Senegal",
			},
			expected: false,
		},
		{
			name: "invalid - only longitude",
			address: FlexibleAddress{
				Longitude: floatPtr(-17.4441),
				Country:   "Senegal",
			},
			expected: false,
		},
		{
			name: "invalid - description without city or municipality",
			address: FlexibleAddress{
				Description: "Near the market",
				Country:     "Senegal",
			},
			expected: false,
		},
		{
			name:     "invalid - empty address",
			address:  FlexibleAddress{},
			expected: false,
		},
		{
			name: "invalid - only country",
			address: FlexibleAddress{
				Country: "Senegal",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.address.IsValid()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFlexibleAddress_Validate(t *testing.T) {
	tests := []struct {
		name        string
		address     FlexibleAddress
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid complete address",
			address: FlexibleAddress{
				Street:  "123 Avenue Bourguiba",
				City:    "Dakar",
				Country: "Senegal",
			},
			expectError: false,
		},
		{
			name: "missing country",
			address: FlexibleAddress{
				Street: "123 Avenue Bourguiba",
				City:   "Dakar",
			},
			expectError: true,
			errorMsg:    "country is required",
		},
		{
			name: "missing city and municipality",
			address: FlexibleAddress{
				Street:  "123 Avenue Bourguiba",
				Country: "Senegal",
			},
			expectError: true,
			errorMsg:    "city or municipality is required",
		},
		{
			name: "missing location identifier",
			address: FlexibleAddress{
				City:    "Dakar",
				Country: "Senegal",
			},
			expectError: true,
			errorMsg:    "at least one location identifier is required",
		},
		{
			name: "valid with municipality instead of city",
			address: FlexibleAddress{
				CadastralReference: "TF 1234/DK",
				Municipality:       "Dakar-Plateau",
				Country:            "Senegal",
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.address.Validate()
			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestFlexibleAddress_HasMethods(t *testing.T) {
	t.Run("HasStreetAddress", func(t *testing.T) {
		addr := FlexibleAddress{Street: "123 Main St"}
		assert.True(t, addr.HasStreetAddress())

		addr = FlexibleAddress{}
		assert.False(t, addr.HasStreetAddress())
	})

	t.Run("HasCadastralData", func(t *testing.T) {
		addr := FlexibleAddress{CadastralReference: "TF 1234"}
		assert.True(t, addr.HasCadastralData())

		addr = FlexibleAddress{LotNumber: "123"}
		assert.True(t, addr.HasCadastralData())

		addr = FlexibleAddress{Parcel: "456"}
		assert.True(t, addr.HasCadastralData())

		addr = FlexibleAddress{Section: "A"}
		assert.True(t, addr.HasCadastralData())

		addr = FlexibleAddress{}
		assert.False(t, addr.HasCadastralData())
	})

	t.Run("HasGPSCoordinates", func(t *testing.T) {
		addr := FlexibleAddress{
			Latitude:  floatPtr(14.6937),
			Longitude: floatPtr(-17.4441),
		}
		assert.True(t, addr.HasGPSCoordinates())

		addr = FlexibleAddress{Latitude: floatPtr(14.6937)}
		assert.False(t, addr.HasGPSCoordinates())

		addr = FlexibleAddress{Longitude: floatPtr(-17.4441)}
		assert.False(t, addr.HasGPSCoordinates())

		addr = FlexibleAddress{}
		assert.False(t, addr.HasGPSCoordinates())
	})

	t.Run("HasDescriptiveLocation", func(t *testing.T) {
		addr := FlexibleAddress{Description: "Near the market"}
		assert.True(t, addr.HasDescriptiveLocation())

		addr = FlexibleAddress{}
		assert.False(t, addr.HasDescriptiveLocation())
	})
}

func TestFlexibleAddress_GetLocationSummary(t *testing.T) {
	tests := []struct {
		name     string
		address  FlexibleAddress
		expected string
	}{
		{
			name: "street with city",
			address: FlexibleAddress{
				Street: "123 Avenue Bourguiba",
				City:   "Dakar",
			},
			expected: "123 Avenue Bourguiba, Dakar",
		},
		{
			name: "street only",
			address: FlexibleAddress{
				Street: "123 Avenue Bourguiba",
			},
			expected: "123 Avenue Bourguiba",
		},
		{
			name: "cadastral with municipality",
			address: FlexibleAddress{
				CadastralReference: "TF 1234/DK",
				Municipality:       "Dakar-Plateau",
			},
			expected: "TF 1234/DK (Dakar-Plateau)",
		},
		{
			name: "lot with section and municipality",
			address: FlexibleAddress{
				LotNumber:    "123",
				Section:      "A",
				Municipality: "Thiès-Nord",
			},
			expected: "Lot 123, Section A (Thiès-Nord)",
		},
		{
			name: "description with city",
			address: FlexibleAddress{
				Description: "Near the market",
				City:        "Dakar",
			},
			expected: "Near the market - Dakar",
		},
		{
			name: "description with municipality",
			address: FlexibleAddress{
				Description:  "Near the market",
				Municipality: "Thiès-Nord",
			},
			expected: "Near the market - Thiès-Nord",
		},
		{
			name: "city only",
			address: FlexibleAddress{
				City: "Dakar",
			},
			expected: "Dakar",
		},
		{
			name: "municipality only",
			address: FlexibleAddress{
				Municipality: "Dakar-Plateau",
			},
			expected: "Dakar-Plateau",
		},
		{
			name:     "empty address",
			address:  FlexibleAddress{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.address.GetLocationSummary()
			assert.Equal(t, tt.expected, result)
		})
	}
}

// Helper function to create float64 pointers
func floatPtr(f float64) *float64 {
	return &f
}
