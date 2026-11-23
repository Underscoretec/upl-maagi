package domain

// FlexibleAddress represents a location that may use different address systems
// (street addresses, cadastral references, GPS coordinates, or descriptive locations)
type FlexibleAddress struct {
	// Traditional address
	Street     string `json:"street,omitempty"`
	City       string `json:"city,omitempty"`
	Country    string `json:"country,omitempty"`
	PostalCode string `json:"postal_code,omitempty"`

	// Administrative hierarchy
	Region       string `json:"region,omitempty"`
	Department   string `json:"department,omitempty"`
	Municipality string `json:"municipality,omitempty"`
	District     string `json:"district,omitempty"`
	Neighborhood string `json:"neighborhood,omitempty"`
	Estate       string `json:"estate,omitempty"`

	// Cadastral data
	CadastralReference string `json:"cadastral_reference,omitempty"`
	LotNumber          string `json:"lot_number,omitempty"`
	Section            string `json:"section,omitempty"`
	Parcel             string `json:"parcel,omitempty"`
	Block              string `json:"block,omitempty"`
	LandRegistryRef    string `json:"land_registry_ref,omitempty"`

	// Geolocation
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
	PlusCode  string   `json:"plus_code,omitempty"`
	What3Words string  `json:"what3words,omitempty"`

	// Free-form description
	Description string `json:"description,omitempty"`
}

// IsValid checks if the address has sufficient location information.
// An address is valid if ANY of the following conditions are met:
// 1. Street address is provided
// 2. Cadastral reference is provided
// 3. (LotNumber OR Parcel) AND Municipality are provided
// 4. Latitude AND Longitude are provided
// 5. Description AND (City OR Municipality) are provided
func (a *FlexibleAddress) IsValid() bool {
	// Condition 1: Street address provided
	if a.Street != "" {
		return true
	}

	// Condition 2: Cadastral reference provided
	if a.CadastralReference != "" {
		return true
	}

	// Condition 3: Lot/Parcel with Municipality
	if (a.LotNumber != "" || a.Parcel != "") && a.Municipality != "" {
		return true
	}

	// Condition 4: GPS coordinates provided
	if a.Latitude != nil && a.Longitude != nil {
		return true
	}

	// Condition 5: Description with City or Municipality
	if a.Description != "" && (a.City != "" || a.Municipality != "") {
		return true
	}

	return false
}

// HasStreetAddress returns true if a traditional street address is available
func (a *FlexibleAddress) HasStreetAddress() bool {
	return a.Street != ""
}

// HasCadastralData returns true if cadastral information is available
func (a *FlexibleAddress) HasCadastralData() bool {
	return a.CadastralReference != "" || a.LotNumber != "" || a.Parcel != "" || a.Section != ""
}

// HasGPSCoordinates returns true if GPS coordinates are available
func (a *FlexibleAddress) HasGPSCoordinates() bool {
	return a.Latitude != nil && a.Longitude != nil
}

// HasDescriptiveLocation returns true if a descriptive location is available
func (a *FlexibleAddress) HasDescriptiveLocation() bool {
	return a.Description != ""
}

// GetLocationSummary returns a human-readable summary of the location
func (a *FlexibleAddress) GetLocationSummary() string {
	// Prefer street address
	if a.Street != "" {
		if a.City != "" {
			return a.Street + ", " + a.City
		}
		return a.Street
	}

	// Then cadastral reference
	if a.CadastralReference != "" {
		if a.Municipality != "" {
			return a.CadastralReference + " (" + a.Municipality + ")"
		}
		return a.CadastralReference
	}

	// Then lot/parcel
	if a.LotNumber != "" {
		loc := "Lot " + a.LotNumber
		if a.Section != "" {
			loc += ", Section " + a.Section
		}
		if a.Municipality != "" {
			loc += " (" + a.Municipality + ")"
		}
		return loc
	}

	// Then description
	if a.Description != "" {
		if a.City != "" {
			return a.Description + " - " + a.City
		}
		if a.Municipality != "" {
			return a.Description + " - " + a.Municipality
		}
		return a.Description
	}

	// Fallback to city/municipality
	if a.City != "" {
		return a.City
	}
	if a.Municipality != "" {
		return a.Municipality
	}

	return ""
}

// NewFlexibleAddressFromProperty creates a FlexibleAddress from Property fields
func NewFlexibleAddressFromProperty(p *Property) *FlexibleAddress {
	fa := &FlexibleAddress{
		City:            p.City,
		Country:         p.Country,
		Region:          p.Region,
		Neighborhood:    p.Neighborhood,
		Municipality:    p.Municipality,
		Department:      p.Department,
		District:        p.District,
		Estate:          p.Estate,
		LotNumber:       p.LotNumber,
		Section:         p.Section,
		Parcel:          p.Parcel,
		Block:           p.Block,
		LandRegistryRef: p.LandRegistryRef,
		Description:     p.AddressDescription,
		PlusCode:        p.PlusCode,
		What3Words:      p.What3Words,
	}

	// Extract street from Address JSONB if available
	if p.Address.Street != "" {
		fa.Street = p.Address.Street
	}
	if p.Address.PostalCode != "" {
		fa.PostalCode = p.Address.PostalCode
	}

	// Extract cadastral reference from LegalInfo if available
	if p.LegalInfo.TitleDeedNumber != "" {
		fa.CadastralReference = p.LegalInfo.TitleDeedNumber
	}

	// Add GPS coordinates
	if p.GPS != nil {
		fa.Latitude = &p.GPS.Latitude
		fa.Longitude = &p.GPS.Longitude
	}

	return fa
}

// ValidationError represents a validation error for flexible address
type FlexibleAddressValidationError struct {
	Message string
}

func (e *FlexibleAddressValidationError) Error() string {
	return e.Message
}

// Validate returns an error if the address is not valid
func (a *FlexibleAddress) Validate() error {
	// Country is mandatory
	if a.Country == "" {
		return &FlexibleAddressValidationError{Message: "country is required"}
	}

	// Must have city or municipality
	if a.City == "" && a.Municipality == "" {
		return &FlexibleAddressValidationError{Message: "city or municipality is required"}
	}

	// Must have at least one valid location identifier
	if !a.IsValid() {
		return &FlexibleAddressValidationError{
			Message: "at least one location identifier is required: street address, cadastral reference, lot/parcel with municipality, GPS coordinates, or description with city/municipality",
		}
	}

	return nil
}
