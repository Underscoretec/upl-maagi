package processors

import (
	"context"

	importDomain "maagi/internal/modules/import/domain"
	ownerServices "maagi/internal/modules/owner/application/services"
	propertyServices "maagi/internal/modules/property/application/services"
	"maagi/internal/shared/domain"
)

// OwnerServiceProvider provides access to owner service for lookups
type PropertyOwnerServiceProvider func() *ownerServices.OwnerService

// PropertyImportProcessor implements ImportProcessor for property imports
type PropertyImportProcessor struct {
	propertyService      *propertyServices.PropertyService
	ownerServiceProvider PropertyOwnerServiceProvider
	// In-job de-dup for denormalized migration CSVs (same property repeated per lease/renter row).
	seenLegacyPropertyIDs map[string]domain.ID
}

// NewPropertyImportProcessor creates a new property import processor
func NewPropertyImportProcessor(propertyService *propertyServices.PropertyService) *PropertyImportProcessor {
	return &PropertyImportProcessor{
		propertyService: propertyService,
	}
}

// NewPropertyImportProcessorWithOwnerLookup creates a property import processor with owner lookup support
func NewPropertyImportProcessorWithOwnerLookup(
	propertyService *propertyServices.PropertyService,
	ownerServiceProvider PropertyOwnerServiceProvider,
) *PropertyImportProcessor {
	return &PropertyImportProcessor{
		propertyService:      propertyService,
		ownerServiceProvider: ownerServiceProvider,
	}
}

// getOwnerService returns the owner service for lookups
func (p *PropertyImportProcessor) getOwnerService() *ownerServices.OwnerService {
	if p.ownerServiceProvider != nil {
		return p.ownerServiceProvider()
	}
	return nil
}

// GetEntityType returns the entity type this processor handles
func (p *PropertyImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeProperty
}

// GetTemplate returns the import template for properties
func (p *PropertyImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:  importDomain.EntityTypeProperty,
		DisplayName: "Properties",
		Description: "Import properties with location, characteristics, and ownership information",
		Fields: []importDomain.TemplateField{
			{
				Name:        "title",
				DisplayName: "Property Title",
				Required:    true,
				DataType:    "string",
				Description: "Property title or name",
				Example:     "Modern 3BR Apartment in Downtown",
			},
			{
				Name:        "property_type",
				DisplayName: "Property Type",
				Required:    true,
				DataType:    "string",
				Description: "Type of property",
				Example:     "apartment",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"residential", "apartment", "studio", "house", "villa", "building", "concession", "commercial", "land", "office", "warehouse", "retail", "venue", "unknown"},
				},
			},
			{
				Name:        "status",
				DisplayName: "Status",
				Required:    false,
				DataType:    "string",
				Description: "Property status (defaults to 'available'). For multi-unit properties, rental statuses (available, partially_rented, fully_rented) are automatically calculated from unit occupancy.",
				Example:     "available",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"available", "partially_rented", "fully_rented", "rented", "sold", "under_construction", "maintenance", "terminated", "inactive"},
				},
			},
			{
				Name:        "property_code",
				DisplayName: "Property Code",
				Required:    false,
				DataType:    "string",
				Description: "Human-readable property code (auto-generated if not provided, format: PROP-XXXXX)",
				Example:     "PROP-A3B5C",
			},
			{
				Name:        "is_multi_unit",
				DisplayName: "Multi-Unit Property",
				Required:    false,
				DataType:    "boolean",
				Description: "Whether property contains multiple rentable units (auto-set to true for building/concession types)",
				Example:     "false",
			},
			{
				Name:        "owner_id",
				DisplayName: "Owner ID",
				Required:    false,
				DataType:    "uuid",
				Description: "UUID of the property owner (provide owner_id, owner_code, or owner_email)",
				Example:     "550e8400-e29b-41d4-a716-446655440000",
			},
			{
				Name:        "owner_code",
				DisplayName: "Owner Code",
				Required:    false,
				DataType:    "string",
				Description: "Human-readable owner code for lookup (alternative to owner_id, format: P-XXXXX)",
				Example:     "P-A3B5C",
			},
			{
				Name:        "owner_email",
				DisplayName: "Owner Email",
				Required:    false,
				DataType:    "email",
				Description: "Owner email for lookup (alternative to owner_id/owner_code)",
				Example:     "owner@example.com",
			},
			{
				Name:        "city",
				DisplayName: "City",
				Required:    true,
				DataType:    "string",
				Description: "City where property is located",
				Example:     "Dakar",
			},
			{
				Name:        "address_street",
				DisplayName: "Street Address",
				Required:    false,
				DataType:    "string",
				Description: "Street address (conditional - see flexible address rules)",
				Example:     "123 Avenue Bourguiba",
			},
			{
				Name:        "total_area",
				DisplayName: "Total Area (m²)",
				Required:    false,
				DataType:    "number",
				Description: "Total area in square meters (defaults to 0 if not provided)",
				Example:     "120.5",
			},
			{
				Name:        "description",
				DisplayName: "Description",
				Required:    false,
				DataType:    "string",
				Description: "Property description",
				Example:     "Beautiful modern apartment with sea view",
			},
			{
				Name:        "address_district",
				DisplayName: "District",
				Required:    false,
				DataType:    "string",
				Description: "District or neighborhood area",
				Example:     "Plateau",
			},
			{
				Name:        "address_postal_code",
				DisplayName: "Postal Code",
				Required:    false,
				DataType:    "string",
				Description: "Postal/ZIP code",
				Example:     "10200",
			},
			{
				Name:        "country",
				DisplayName: "Country",
				Required:    true,
				DataType:    "string",
				Description: "Country (required)",
				Example:     "Senegal",
			},
			{
				Name:        "region",
				DisplayName: "Region",
				Required:    false,
				DataType:    "string",
				Description: "Region or state",
				Example:     "Dakar Region",
			},
			{
				Name:        "neighborhood",
				DisplayName: "Neighborhood",
				Required:    false,
				DataType:    "string",
				Description: "Neighborhood name",
				Example:     "Point E",
			},
			{
				Name:        "bedrooms",
				DisplayName: "Bedrooms",
				Required:    false,
				DataType:    "number",
				Description: "Number of bedrooms",
				Example:     "3",
			},
			{
				Name:        "bathrooms",
				DisplayName: "Bathrooms",
				Required:    false,
				DataType:    "number",
				Description: "Number of bathrooms",
				Example:     "2",
			},
			{
				Name:        "floors",
				DisplayName: "Floors",
				Required:    false,
				DataType:    "number",
				Description: "Number of floors",
				Example:     "1",
			},
			{
				Name:        "parking_spaces",
				DisplayName: "Parking Spaces",
				Required:    false,
				DataType:    "number",
				Description: "Number of parking spaces",
				Example:     "2",
			},
			{
				Name:        "year_built",
				DisplayName: "Year Built",
				Required:    false,
				DataType:    "number",
				Description: "Year property was built",
				Example:     "2020",
			},
			{
				Name:        "condition",
				DisplayName: "Condition",
				Required:    false,
				DataType:    "string",
				Description: "Property condition",
				Example:     "good",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"excellent", "good", "fair", "poor", "renovation_needed"},
				},
			},
			{
				Name:        "furnishing",
				DisplayName: "Furnishing",
				Required:    false,
				DataType:    "string",
				Description: "Furnishing status",
				Example:     "unfurnished",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"unfurnished", "semi_furnished", "fully_furnished"},
				},
			},
			// Flexible address fields - Administrative hierarchy
			{
				Name:        "municipality",
				DisplayName: "Municipality",
				Required:    false,
				DataType:    "string",
				Description: "Municipality/Commune - administrative division",
				Example:     "Dakar-Plateau",
			},
			{
				Name:        "department",
				DisplayName: "Department",
				Required:    false,
				DataType:    "string",
				Description: "Department - sub-region administrative division",
				Example:     "Dakar",
			},
			{
				Name:        "district",
				DisplayName: "District",
				Required:    false,
				DataType:    "string",
				Description: "District/Arrondissement",
				Example:     "Plateau",
			},
			{
				Name:        "estate",
				DisplayName: "Estate",
				Required:    false,
				DataType:    "string",
				Description: "Estate/Lotissement/Cité",
				Example:     "Cité Keur Gorgui",
			},
			// Flexible address fields - Cadastral data
			{
				Name:        "lot_number",
				DisplayName: "Lot Number",
				Required:    false,
				DataType:    "string",
				Description: "Cadastral lot number",
				Example:     "123",
			},
			{
				Name:        "section",
				DisplayName: "Section",
				Required:    false,
				DataType:    "string",
				Description: "Cadastral section identifier",
				Example:     "A",
			},
			{
				Name:        "parcel",
				DisplayName: "Parcel",
				Required:    false,
				DataType:    "string",
				Description: "Cadastral parcel number",
				Example:     "456",
			},
			{
				Name:        "block",
				DisplayName: "Block",
				Required:    false,
				DataType:    "string",
				Description: "Cadastral block/ilot number",
				Example:     "B12",
			},
			{
				Name:        "cadastral_reference",
				DisplayName: "Cadastral Reference",
				Required:    false,
				DataType:    "string",
				Description: "Full cadastral reference (e.g., TF 1234/DK)",
				Example:     "TF 1234/DK",
			},
			{
				Name:        "land_registry_ref",
				DisplayName: "Land Registry Reference",
				Required:    false,
				DataType:    "string",
				Description: "Land registry reference (e.g., NICAD)",
				Example:     "NICAD-2024-001234",
			},
			// Flexible address fields - Alternative identifiers
			{
				Name:        "address_description",
				DisplayName: "Address Description",
				Required:    false,
				DataType:    "string",
				Description: "Free-form location description",
				Example:     "Near Marché Sandaga, behind the mosque",
			},
			{
				Name:        "latitude",
				DisplayName: "Latitude",
				Required:    false,
				DataType:    "number",
				Description: "GPS latitude",
				Example:     "14.6937",
			},
			{
				Name:        "longitude",
				DisplayName: "Longitude",
				Required:    false,
				DataType:    "number",
				Description: "GPS longitude",
				Example:     "-17.4441",
			},
			{
				Name:        "plus_code",
				DisplayName: "Plus Code",
				Required:    false,
				DataType:    "string",
				Description: "Google Plus Code",
				Example:     "7FXJ+8R Dakar",
			},
			{
				Name:        "what3words",
				DisplayName: "What3Words",
				Required:    false,
				DataType:    "string",
				Description: "What3Words address",
				Example:     "///focused.chess.palace",
			},
			// Catch-all metadata
			{
				Name:        "metadata",
				DisplayName: "Metadata",
				Required:    false,
				DataType:    "json",
				Description: "JSON metadata for additional data not fitting standard fields",
				Example:     `{"custom_ref": "ABC-123"}`,
			},
		},
		SampleData: []map[string]string{
			{
				"title":               "Modern 3BR Apartment",
				"property_type":       "apartment",
				"owner_id":            "550e8400-e29b-41d4-a716-446655440000",
				"owner_code":          "",
				"owner_email":         "",
				"city":                "Dakar",
				"country":             "Senegal",
				"address_street":      "123 Avenue Bourguiba",
				"address_district":    "Plateau",
				"address_postal_code": "10200",
				"total_area":          "120.5",
				"bedrooms":            "3",
				"bathrooms":           "2",
				"parking_spaces":      "1",
				"condition":           "excellent",
				"furnishing":          "semi_furnished",
				"description":         "Beautiful modern apartment",
			},
			{
				"title":          "Commercial Office Space",
				"property_type":  "office",
				"owner_id":       "",
				"owner_code":     "P-A3B5C",
				"owner_email":    "",
				"city":           "Dakar",
				"country":        "Senegal",
				"address_street": "456 Rue de la République",
				"total_area":     "250",
				"floors":         "2",
				"parking_spaces": "5",
				"condition":      "good",
			},
			{
				"title":               "Terrain Constructible - Cadastral Only",
				"property_type":       "land",
				"owner_id":            "",
				"owner_code":          "",
				"owner_email":         "john.owner@example.com",
				"city":                "Thiès",
				"country":             "Senegal",
				"municipality":        "Thiès-Nord",
				"lot_number":          "789",
				"section":             "C",
				"parcel":              "012",
				"cadastral_reference": "TF 5678/TH",
				"total_area":          "1000",
				"address_description": "Près du nouveau marché",
			},
		},
		SupportedFormats: []string{"csv"},
	}
}

// PreProcess is called before processing starts (optional hook)
func (p *PropertyImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	// Reset in-job de-dup cache used for denormalized migration CSVs.
	p.seenLegacyPropertyIDs = make(map[string]domain.ID)
	return nil
}

// PostProcess is called after processing completes (optional hook)
func (p *PropertyImportProcessor) PostProcess(ctx context.Context, job *importDomain.ImportJob, results *importDomain.BatchResults) error {
	// No post-processing needed for properties
	return nil
}

// SupportsOperation checks if an operation is supported
func (p *PropertyImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	switch operation {
	case importDomain.OperationCreate, importDomain.OperationValidate:
		return true
	default:
		return false
	}
}
