package processors

import (
	importDomain "maagi/internal/modules/import/domain"
)

// GetEntityType returns the entity type this processor handles
func (p *LegacyComboImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeLegacyCombo
}

// GetTemplate returns the import template for legacy combo imports
func (p *LegacyComboImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	// Phase 2: append the 7 shared cadence/first-payment columns so legacy
	// combo imports can carry per-lease cadence overrides too.
	fields := append(p.getTemplateFields(), CadenceTemplateFields()...)
	return &importDomain.ProcessorTemplate{
		EntityType:       importDomain.EntityTypeLegacyCombo,
		DisplayName:      "Legacy System Combo Import",
		Description:      "Import owners, properties with units, renters, and leases from a legacy system using a single denormalized CSV file",
		Fields:           fields,
		SampleData:       p.getSampleData(),
		SupportedFormats: []string{"csv"},
	}
}

// getTemplateFields returns all template fields for the combo import
func (p *LegacyComboImportProcessor) getTemplateFields() []importDomain.TemplateField {
	fields := []importDomain.TemplateField{}

	// Owner fields
	fields = append(fields, p.getOwnerTemplateFields()...)

	// Property fields
	fields = append(fields, p.getPropertyTemplateFields()...)

	// Unit fields
	fields = append(fields, p.getUnitTemplateFields()...)

	// Renter fields
	fields = append(fields, p.getRenterTemplateFields()...)

	// Lease fields
	fields = append(fields, p.getLeaseTemplateFields()...)

	// Engagement fields
	fields = append(fields, p.getEngagementTemplateFields()...)

	return fields
}

// getOwnerTemplateFields returns owner-specific template fields
func (p *LegacyComboImportProcessor) getOwnerTemplateFields() []importDomain.TemplateField {
	return []importDomain.TemplateField{
		{
			Name:        "legacy_owner_id",
			DisplayName: "Legacy Owner ID",
			Required:    true,
			DataType:    "string",
			Description: "Free-form unique identifier from the legacy system for cross-referencing within the import file",
			Example:     "OWN-2019-001",
		},
		{
			Name:        "owner_type",
			DisplayName: "Owner Type",
			Required:    false,
			DataType:    "string",
			Description: "Owner category: individual (default), individual_enterprise, company, nonprofit, public_body, other_organization, or their labels in the agency's country (country pack); joint_tenancy (indivision) where the country accepts it.",
			Example:     "individual",
		},
		{
			Name:        "owner_first_name",
			DisplayName: "Owner First Name",
			Required:    false,
			DataType:    "string",
			Description: "First name (required for individual owners)",
			Example:     "Amadou",
		},
		{
			Name:        "owner_last_name",
			DisplayName: "Owner Last Name",
			Required:    false,
			DataType:    "string",
			Description: "Last name (required for individual owners)",
			Example:     "Diallo",
		},
		{
			Name:        "owner_company_name",
			DisplayName: "Owner Company Name",
			Required:    false,
			DataType:    "string",
			Description: "Company name (required for non-individual owners)",
			Example:     "SARL Immobiliere ABC",
		},
		{
			Name:        "owner_legal_form",
			DisplayName: "Owner Legal Form",
			Required:    false,
			DataType:    "string",
			Description: "Legal form of an organisation owner: a code of the country's legal forms (sarl, sas, gie, sci, other...) or its label (SARL, S.C.I, Entreprise individuelle); ignored for a person, an unknown value is left empty with a warning",
			Example:     "SCI",
		},
		{
			Name:        "owner_email",
			DisplayName: "Owner Email",
			Required:    false,
			DataType:    "email",
			Description: "Email address (required if phone not provided)",
			Example:     "amadou@example.com",
		},
		{
			Name:        "owner_phone",
			DisplayName: "Owner Phone",
			Required:    false,
			DataType:    "string",
			Description: "Primary phone (required if email not provided)",
			Example:     "+2250701234567",
		},
		{
			Name:        "owner_status",
			DisplayName: "Owner Status",
			Required:    false,
			DataType:    "string",
			Description: "Account status: active (default), inactive",
			Example:     "active",
		},
		{
			Name:        "owner_manager_name",
			DisplayName: "Owner Manager Name",
			Required:    false,
			DataType:    "string",
			Description: "Property manager name (for companies/trusts)",
			Example:     "Jean Dupont",
		},
		{
			Name:        "owner_manager_capacity",
			DisplayName: "Owner Manager Capacity",
			Required:    false,
			DataType:    "string",
			Description: "In which capacity the owner's manager (owner_manager_name) acts: gerant, cogerant, president, president_directeur_general, directeur_general, administrateur_general, mandataire or other (the French label also works, e.g. Gérant, PDG, DG). Ignored without a manager name. An unknown value is left empty with a warning.",
			Example:     "gerant",
		},
		{
			Name:        "owner_salutation",
			DisplayName: "Owner Title",
			Required:    false,
			DataType:    "string",
			Description: "Title of the owner when a person: M., Mme, Mlle, Dr, Me or Pr (Mr, Mrs, Miss also accepted). Ignored for a company or other represented owner. An unknown value is left empty with a warning.",
			Example:     "M.",
		},
		{
			Name:        "owner_manager_salutation",
			DisplayName: "Owner Manager Title",
			Required:    false,
			DataType:    "string",
			Description: "Title of the owner's manager or representative (owner_manager_name): M., Mme, Mlle, Dr, Me or Pr. Ignored when there is no manager name. An unknown value is left empty with a warning.",
			Example:     "Mme",
		},
		{
			Name:        "owner_secondary_phone",
			DisplayName: "Owner Secondary Phone",
			Required:    false,
			DataType:    "string",
			Description: "Alternative phone number",
			Example:     "+2250709876543",
		},
		{
			Name:        "owner_address_street",
			DisplayName: "Owner Street Address",
			Required:    false,
			DataType:    "string",
			Description: "Owner's street address. A post office box typed here (one line, as the agency's country writes it) becomes the owner's postal address instead.",
			Example:     "45 Rue de la Liberté",
		},
		{
			Name:        "owner_deceased_name",
			DisplayName: "Deceased (succession)",
			Required:    false,
			DataType:    "string",
			Description: "For a succession owner (owner_type succession): the deceased's name. Optional; an imported succession is created verified, with no further checks.",
			Example:     "Kouassi Bernard",
		},
		{
			Name:        "owner_death_date",
			DisplayName: "Date of death (succession)",
			Required:    false,
			DataType:    "date",
			Description: "For a succession owner: the date of death, YYYY-MM-DD. Optional; another format is left empty with a warning.",
			Example:     "2024-03-01",
		},
		{
			Name:        "owner_postal_address",
			DisplayName: "Owner Postal Address",
			Required:    false,
			DataType:    "string",
			Description: "Owner's postal address on one line, as the agency's country writes it (country pack), e.g. a post office box; an unreadable value is left empty with a warning",
			Example:     "08 BP 2422 Abidjan 08",
		},
		{
			Name:        "owner_address_city",
			DisplayName: "Owner City",
			Required:    false,
			DataType:    "string",
			Description: "Owner's city",
			Example:     "Abidjan",
		},
		{
			Name:        "owner_address_postal_code",
			DisplayName: "Owner Postal Code",
			Required:    false,
			DataType:    "string",
			Description: "Owner's postal code",
			Example:     "10000",
		},
		{
			Name:        "owner_address_country",
			DisplayName: "Owner Country",
			Required:    false,
			DataType:    "string",
			Description: "Owner's country",
			Example:     "Côte d'Ivoire",
		},
		{
			Name:        "owner_passport_number",
			DisplayName: "Owner Passport Number",
			Required:    false,
			DataType:    "string",
			Description: "Passport number (encrypted at rest)",
			Example:     "AB1234567",
		},
		{
			Name:        "owner_national_id",
			DisplayName: "Owner National ID",
			Required:    false,
			DataType:    "string",
			Description: "National ID card number (encrypted at rest)",
			Example:     "CI-2019-12345678",
		},
		{
			Name:        "owner_tax_id",
			DisplayName: "Owner Tax ID (NCC)",
			Required:    false,
			DataType:    "string",
			Description: "Property tax account number (NCC - Numéro de Compte Contribuable). Creates a PropertyTaxAccount linked to the owner. Encrypted at rest.",
			Example:     "NCC-2024-123456",
		},
		{
			Name:        "owner_sci_kind",
			DisplayName: "Owner SCI Kind",
			Required:    false,
			DataType:    "string",
			Description: "Kind of SCI, for an SCI owner: location, construction-vente, copropriete or gestion (the full name or code is also accepted). A property-letting SCI (location) is withheld at the individual rate. Written to the owner's tax profile; another value, or a kind for an owner that is not an SCI, is left empty with a warning.",
			Example:     "location",
		},
	}
}

// getPropertyTemplateFields returns property-specific template fields
func (p *LegacyComboImportProcessor) getPropertyTemplateFields() []importDomain.TemplateField {
	return []importDomain.TemplateField{
		{
			Name:        "legacy_property_id",
			DisplayName: "Legacy Property ID",
			Required:    false,
			DataType:    "string",
			Description: "Free-form unique identifier from the legacy system for cross-referencing",
			Example:     "BLD-DAKAR-45",
		},
		{
			Name:        "property_title",
			DisplayName: "Property Title",
			Required:    false,
			DataType:    "string",
			Description: "Property name/title (required for property rows)",
			Example:     "Residence Keur Gorgui",
		},
		{
			Name:        "property_type",
			DisplayName: "Property Type",
			Required:    false,
			DataType:    "string",
			Description: "Property type: residential, apartment, house, building, commercial, etc.",
			Example:     "building",
		},
		{
			Name:        "property_status",
			DisplayName: "Property Status",
			Required:    false,
			DataType:    "string",
			Description: "Current status (defaults to 'available')",
			Example:     "available",
			Validation: &importDomain.FieldValidation{
				AllowedValues: []string{"available", "partially_rented", "fully_rented", "rented", "sold", "under_construction", "maintenance", "terminated", "inactive"},
			},
		},
		{
			Name:        "property_address_street",
			DisplayName: "Property Street Address",
			Required:    false,
			DataType:    "string",
			Description: "Street address",
			Example:     "123 Avenue Bourguiba",
		},
		{
			Name:        "property_city",
			DisplayName: "Property City",
			Required:    false,
			DataType:    "string",
			Description: "City (required for property rows)",
			Example:     "Abidjan",
		},
		{
			Name:        "property_country",
			DisplayName: "Property Country",
			Required:    false,
			DataType:    "string",
			Description: "Country (required for property rows)",
			Example:     "Côte d'Ivoire",
		},
		{
			Name:        "property_is_multi_unit",
			DisplayName: "Is Multi-Unit",
			Required:    false,
			DataType:    "boolean",
			Description: "Whether property has multiple units",
			Example:     "true",
		},
		{
			Name:        "property_description",
			DisplayName: "Property Description",
			Required:    false,
			DataType:    "string",
			Description: "Detailed property description",
			Example:     "Modern 10-unit building with parking",
		},
		{
			Name:        "property_district",
			DisplayName: "Property District/Neighborhood",
			Required:    false,
			DataType:    "string",
			Description: "District or neighborhood name",
			Example:     "Plateau",
		},
		{
			Name:        "property_postal_code",
			DisplayName: "Property Postal Code",
			Required:    false,
			DataType:    "string",
			Description: "Postal/ZIP code",
			Example:     "10000",
		},
		{
			Name:        "property_total_area",
			DisplayName: "Property Total Area",
			Required:    false,
			DataType:    "number",
			Description: "Total area in square meters",
			Example:     "250",
		},
		{
			Name:        "property_bedrooms",
			DisplayName: "Property Bedrooms",
			Required:    false,
			DataType:    "number",
			Description: "Number of bedrooms (for single-unit properties)",
			Example:     "4",
		},
		{
			Name:        "property_bathrooms",
			DisplayName: "Property Bathrooms",
			Required:    false,
			DataType:    "number",
			Description: "Number of bathrooms (for single-unit properties)",
			Example:     "2",
		},
		{
			Name:        "property_region",
			DisplayName: "Property Region",
			Required:    false,
			DataType:    "string",
			Description: "Administrative region",
			Example:     "Lagunes",
		},
		{
			Name:        "property_neighborhood",
			DisplayName: "Property Neighborhood",
			Required:    false,
			DataType:    "string",
			Description: "Neighborhood or quartier name",
			Example:     "Cocody Riviera",
		},
		{
			Name:        "property_municipality",
			DisplayName: "Property Municipality",
			Required:    false,
			DataType:    "string",
			Description: "Municipality or commune",
			Example:     "Cocody",
		},
		{
			Name:        "property_department",
			DisplayName: "Property Department",
			Required:    false,
			DataType:    "string",
			Description: "Administrative department",
			Example:     "Abidjan",
		},
		{
			Name:        "property_lot_number",
			DisplayName: "Property Lot Number",
			Required:    false,
			DataType:    "string",
			Description: "Cadastral lot number",
			Example:     "LOT-2456",
		},
		{
			Name:        "property_section",
			DisplayName: "Property Section",
			Required:    false,
			DataType:    "string",
			Description: "Cadastral section identifier",
			Example:     "Section B",
		},
		{
			Name:        "property_parcel",
			DisplayName: "Property Parcel",
			Required:    false,
			DataType:    "string",
			Description: "Parcel number",
			Example:     "P-123",
		},
		{
			Name:        "property_block",
			DisplayName: "Property Block",
			Required:    false,
			DataType:    "string",
			Description: "Block identifier",
			Example:     "Block 7",
		},
		{
			Name:        "property_cadastral_reference",
			DisplayName: "Cadastral Reference",
			Required:    false,
			DataType:    "string",
			Description: "Complete cadastral reference or land certificate number",
			Example:     "TF-ABJ-2024-12345",
		},
		{
			Name:        "property_land_registry_ref",
			DisplayName: "Land Registry Reference",
			Required:    false,
			DataType:    "string",
			Description: "Land registry reference number",
			Example:     "CFPF-2024-00123",
		},
		{
			Name:        "property_latitude",
			DisplayName: "Property Latitude",
			Required:    false,
			DataType:    "number",
			Description: "GPS latitude coordinate",
			Example:     "5.3600",
		},
		{
			Name:        "property_longitude",
			DisplayName: "Property Longitude",
			Required:    false,
			DataType:    "number",
			Description: "GPS longitude coordinate",
			Example:     "-4.0083",
		},
		{
			Name:        "property_plus_code",
			DisplayName: "Property Plus Code",
			Required:    false,
			DataType:    "string",
			Description: "Google Plus Code (Open Location Code)",
			Example:     "9F6M2P5M+XQ",
		},
		{
			Name:        "property_what3words",
			DisplayName: "Property What3Words",
			Required:    false,
			DataType:    "string",
			Description: "What3Words address",
			Example:     "calm.street.palace",
		},
		{
			Name:        "property_address_description",
			DisplayName: "Property Address Description",
			Required:    false,
			DataType:    "string",
			Description: "Descriptive location (for areas without formal addresses)",
			Example:     "Near the main market, opposite the pharmacy",
		},
	}
}

// getUnitTemplateFields returns unit-specific template fields
func (p *LegacyComboImportProcessor) getUnitTemplateFields() []importDomain.TemplateField {
	return []importDomain.TemplateField{
		{
			Name:        "unit_number",
			DisplayName: "Unit Number",
			Required:    false,
			DataType:    "string",
			Description: "Unit identifier within property (required for multi-unit properties)",
			Example:     "A101",
		},
		{
			Name:        "unit_type",
			DisplayName: "Unit Type",
			Required:    false,
			DataType:    "string",
			Description: "Unit type: apartment, studio, office, retail, etc.",
			Example:     "apartment",
		},
		{
			Name:        "unit_status",
			DisplayName: "Unit Status",
			Required:    false,
			DataType:    "string",
			Description: "Unit status: available, rented, maintenance, inactive",
			Example:     "available",
		},
		{
			Name:        "unit_bedrooms",
			DisplayName: "Unit Bedrooms",
			Required:    false,
			DataType:    "number",
			Description: "Number of bedrooms",
			Example:     "3",
		},
		{
			Name:        "unit_bathrooms",
			DisplayName: "Unit Bathrooms",
			Required:    false,
			DataType:    "number",
			Description: "Number of bathrooms",
			Example:     "2",
		},
		{
			Name:        "unit_market_rent",
			DisplayName: "Unit Market Rent",
			Required:    false,
			DataType:    "number",
			Description: "Expected rent in minor units (e.g., 50000000 = 500,000 XOF)",
			Example:     "50000000",
		},
		{
			Name:        "unit_total_area",
			DisplayName: "Unit Total Area",
			Required:    false,
			DataType:    "number",
			Description: "Unit area in square meters",
			Example:     "85",
		},
		{
			Name:        "unit_description",
			DisplayName: "Unit Description",
			Required:    false,
			DataType:    "string",
			Description: "Detailed unit description",
			Example:     "Corner unit with balcony and city view",
		},
		{
			Name:        "unit_floor_number",
			DisplayName: "Unit Floor Number",
			Required:    false,
			DataType:    "number",
			Description: "Floor number (0 for ground floor)",
			Example:     "3",
		},
		{
			Name:        "unit_legacy_owner_id",
			DisplayName: "Unit Owner Legacy ID",
			Required:    false,
			DataType:    "string",
			Description: "Legacy owner ID for condo units with individual owners (references legacy_owner_id)",
			Example:     "OWN-2019-002",
		},
		{
			Name:        "legacy_unit_id",
			DisplayName: "Legacy Unit ID",
			Required:    false,
			DataType:    "string",
			Description: "Original unit ID from the legacy system; persisted to units.import_metadata for use by the payment pre-processor",
			Example:     "UNIT-2019-007",
		},
	}
}

// getRenterTemplateFields returns renter-specific template fields
func (p *LegacyComboImportProcessor) getRenterTemplateFields() []importDomain.TemplateField {
	return []importDomain.TemplateField{
		{
			Name:        "renter_phone",
			DisplayName: "Renter Phone",
			Required:    false,
			DataType:    "string",
			Description: "Renter phone (primary identifier for renters)",
			Example:     "+2250707654321",
		},
		{
			Name:        "legacy_renter_id",
			DisplayName: "Legacy Renter ID",
			Required:    false,
			DataType:    "string",
			Description: "Original renter/tenant ID from the legacy system; persisted to renters.metadata for use by the payment pre-processor",
			Example:     "RNT-2019-042",
		},
		{
			Name:        "renter_type",
			DisplayName: "Renter Type",
			Required:    false,
			DataType:    "string",
			Description: "Renter category: individual (default), individual_enterprise, company, nonprofit, public_body, other_organization, or their labels in the agency's country (country pack).",
			Example:     "individual",
		},
		{
			Name:        "renter_first_name",
			DisplayName: "Renter First Name",
			Required:    false,
			DataType:    "string",
			Description: "First name (required for individual renters)",
			Example:     "Fatou",
		},
		{
			Name:        "renter_last_name",
			DisplayName: "Renter Last Name",
			Required:    false,
			DataType:    "string",
			Description: "Last name (required for individual renters)",
			Example:     "Ndiaye",
		},
		{
			Name:        "renter_company_name",
			DisplayName: "Renter Company Name",
			Required:    false,
			DataType:    "string",
			Description: "Company name (required for non-individual renters)",
			Example:     "Boutique Mode SARL",
		},
		{
			Name:        "renter_legal_form",
			DisplayName: "Renter Legal Form",
			Required:    false,
			DataType:    "string",
			Description: "Legal form of an organisation renter: a code of the country's legal forms (sarl, sas, gie, sci, other...) or its label (SARL, S.C.I, Entreprise individuelle); ignored for a person, an unknown value is left empty with a warning",
			Example:     "SARL",
		},
		{
			Name:        "renter_email",
			DisplayName: "Renter Email",
			Required:    false,
			DataType:    "email",
			Description: "Renter email address",
			Example:     "fatou@example.com",
		},
		{
			Name:        "renter_registration_number",
			DisplayName: "Renter Registration Number",
			Required:    false,
			DataType:    "string",
			Description: "Company registration number (for company renters)",
			Example:     "NINEA-12345678",
		},
		{
			Name:        "renter_tax_number",
			DisplayName: "Renter Tax Number (NCC)",
			Required:    false,
			DataType:    "string",
			Description: "Tax number of a company or organisation renter, in the country's format (Côte d'Ivoire: the NCC, e.g. 1234567A). Ignored for a private individual. A number that does not match the format is left empty with a warning.",
			Example:     "1234567A",
		},
		{
			Name:        "renter_contact_person",
			DisplayName: "Renter Contact Person",
			Required:    false,
			DataType:    "string",
			Description: "Contact person name (for company renters)",
			Example:     "Marie Seck",
		},
		{
			Name:        "renter_postal_address",
			DisplayName: "Renter Postal Address",
			Required:    false,
			DataType:    "string",
			Description: "Renter's postal address on one line, as the agency's country writes it (country pack), e.g. a post office box; asked of organisation renters; an unreadable value is left empty with a warning",
			Example:     "01 BP 1234 Abidjan 01",
		},
		{
			Name:        "renter_salutation",
			DisplayName: "Renter Title",
			Required:    false,
			DataType:    "string",
			Description: "Title of the renter when a person, or of the contact person when the renter is a company: M., Mme, Mlle, Dr, Me or Pr (Mr, Mrs, Miss also accepted). An unknown value is left empty with a warning.",
			Example:     "Mme",
		},
		{
			Name:        "renter_secondary_phone",
			DisplayName: "Renter Secondary Phone",
			Required:    false,
			DataType:    "string",
			Description: "Alternative phone number",
			Example:     "+2250501234567",
		},
		{
			Name:        "renter_date_of_birth",
			DisplayName: "Renter Date of Birth",
			Required:    false,
			DataType:    "date",
			Description: "Date of birth (YYYY-MM-DD) for individual renters",
			Example:     "1985-06-15",
		},
		{
			Name:        "renter_id_type",
			DisplayName: "Renter ID Type",
			Required:    false,
			DataType:    "string",
			Description: "Type of identification document: passport, national_id, driver_license, residence_permit",
			Example:     "national_id",
		},
		{
			Name:        "renter_id_number",
			DisplayName: "Renter ID Number",
			Required:    false,
			DataType:    "string",
			Description: "Identification document number",
			Example:     "CI-2015-12345678",
		},
	}
}

// getLeaseTemplateFields returns lease-specific template fields
func (p *LegacyComboImportProcessor) getLeaseTemplateFields() []importDomain.TemplateField {
	return []importDomain.TemplateField{
		{
			Name:        "lease_start_date",
			DisplayName: "Lease Start Date",
			Required:    false,
			DataType:    "date",
			Description: "Lease start date (YYYY-MM-DD)",
			Example:     "2024-01-01",
		},
		{
			Name:        "lease_end_date",
			DisplayName: "Lease End Date",
			Required:    false,
			DataType:    "date",
			Description: "Lease end date (YYYY-MM-DD)",
			Example:     "2024-12-31",
		},
		{
			Name:        "lease_monthly_rent",
			DisplayName: "Monthly Rent",
			Required:    false,
			DataType:    "number",
			Description: "Monthly rent in minor units (e.g., 45000000 = 450,000 XOF)",
			Example:     "45000000",
		},
		{
			Name:        "lease_security_deposit",
			DisplayName: "Security Deposit",
			Required:    false,
			DataType:    "number",
			Description: "Security deposit in minor units",
			Example:     "90000000",
		},
		{
			Name:        "deposit_custody",
			DisplayName: "Deposit Held By",
			Required:    false,
			DataType:    "string",
			Description: "Who holds the security deposit: held_by_agency, held_by_owner, previously_satisfied or no_deposit_required. Blank uses the agency's default.",
			Example:     "held_by_owner",
		},
		{
			Name:        "lease_status",
			DisplayName: "Lease Status",
			Required:    false,
			DataType:    "string",
			Description: "Lease status: active (default), expired, terminated, cancelled",
			Example:     "active",
		},
		{
			Name:        "lease_currency",
			DisplayName: "Currency",
			Required:    false,
			DataType:    "string",
			Description: "Currency code (default: XOF)",
			Example:     "XOF",
		},
		{
			Name:        "legacy_lease_id",
			DisplayName: "Legacy Lease ID",
			Required:    false,
			DataType:    "string",
			Description: "Original lease ID from legacy system; persisted to leases.metadata for use by the payment pre-processor",
			Example:     "LEASE-2024-001",
		},
		{
			Name:        "legacy_lease_number",
			DisplayName: "Legacy Lease Number",
			Required:    false,
			DataType:    "string",
			Description: "Human-readable lease number from the legacy system (alternative to legacy_lease_id); persisted to leases.metadata",
			Example:     "BL-2020-042",
		},
		{
			Name:        "lease_withholds_tax",
			DisplayName: "Renter Withholds Tax",
			Required:    false,
			DataType:    "boolean",
			Description: "true when the renter keeps the owner's tax instalment out of the rent and pays the tax authority itself (false otherwise; yes/no is read too). Only renters the country allows (not individuals); otherwise the lease is created without it, with a warning.",
			Example:     "false",
		},
		{
			Name:        "lease_withholding_from",
			DisplayName: "Withholding From",
			Required:    false,
			DataType:    "date",
			Description: "First day the renter withholds (YYYY-MM-DD). Defaults to the lease start date.",
			Example:     "2026-01-01",
		},
		{
			Name:        "lease_payment_day",
			DisplayName: "Payment Day",
			Required:    false,
			DataType:    "number",
			Description: "Day of month rent is due (1-31, default: 1)",
			Example:     "5",
		},
		{
			Name:        "lease_auto_renewal",
			DisplayName: "Auto Renewal",
			Required:    false,
			DataType:    "boolean",
			Description: "Whether lease automatically renews (true/false)",
			Example:     "true",
		},
		{
			Name:        "lease_utilities_included",
			DisplayName: "Utilities Included",
			Required:    false,
			DataType:    "string",
			Description: "Comma-separated list of included utilities: water, electricity, internet, gas, trash",
			Example:     "water,electricity",
		},
		{
			Name:        "lease_one_time_fees",
			DisplayName: "One-Time Fees",
			Required:    false,
			DataType:    "string",
			Description: "JSON or comma-separated one-time fees (e.g., agency_fee:100000,key_deposit:50000)",
			Example:     "agency_fee:100000,key_deposit:50000",
		},
		{
			Name:        "lease_recurring_fees",
			DisplayName: "Recurring Fees",
			Required:    false,
			DataType:    "string",
			Description: "JSON or comma-separated recurring fees (e.g., parking:25000,maintenance:15000)",
			Example:     "parking:25000,maintenance:15000",
		},
	}
}

// getEngagementTemplateFields returns engagement-specific template fields
func (p *LegacyComboImportProcessor) getEngagementTemplateFields() []importDomain.TemplateField {
	return []importDomain.TemplateField{
		{
			Name:        "engagement_type",
			DisplayName: "Engagement Type(s)",
			Required:    false,
			DataType:    "string",
			Description: "Pipe-delimited engagement types: rental, tax, sales. When empty, types are auto-derived from property_status and owner_tax_id.",
			Example:     "rental|tax",
		},
		{
			Name:        "rental_commission_rate",
			DisplayName: "Rental Commission",
			Required:    false,
			DataType:    "string",
			Description: "Agency commission for rental engagements. Percentage (10 or pct:10), " +
				"fixed amount (fixed:40000, in the lease currency's minor units), or tiered/flat-by-band " +
				"(tiered:500000@5;1000000@3;*@2 = <=500000 -> 5%, <=1000000 -> 3%, above -> 2%). " +
				"Default when empty: 5%.",
			Example: "tiered:500000@5;1000000@3;*@2",
		},
		{
			Name:        "tax_commission_rate",
			DisplayName: "Tax Commission",
			Required:    false,
			DataType:    "string",
			Description: "Agency commission for tax-management engagements. Same syntax as " +
				"rental_commission_rate (percentage / fixed: / tiered:). Default when empty: 5%.",
			Example: "fixed:40000",
		},
	}
}

// getSampleData returns sample data for the template
func (p *LegacyComboImportProcessor) getSampleData() []map[string]string {
	return []map[string]string{
		// Full lease with all entities and explicit engagement types
		{
			"legacy_owner_id":         "OWN-2019-001",
			"owner_type":              "individual",
			"owner_first_name":        "Kouadio",
			"owner_last_name":         "Yao",
			"owner_email":             "kouadio@example.com",
			"owner_phone":             "+2250701234567",
			"owner_tax_id":            "NCC-2024-123456",
			"legacy_property_id":      "BLD-ABJ-45",
			"property_title":          "Résidence Cocody",
			"property_type":           "building",
			"property_address_street": "123 Boulevard de la République",
			"property_city":           "Abidjan",
			"property_country":        "Côte d'Ivoire",
			"unit_number":             "A101",
			"unit_type":               "apartment",
			"unit_bedrooms":           "3",
			"unit_bathrooms":          "2",
			"renter_phone":            "+2250707654321",
			"renter_type":             "individual",
			"renter_first_name":       "Adjoua",
			"renter_last_name":        "Koffi",
			"renter_email":            "adjoua@example.com",
			"lease_start_date":        "2024-01-01",
			"lease_end_date":          "2024-12-31",
			"lease_monthly_rent":      "45000000",
			"lease_security_deposit":  "90000000",
			"lease_status":            "active",
			"engagement_type":         "rental|tax",
			"rental_commission_rate":  "10",
			"tax_commission_rate":     "8",
		},
		// Historical lease (expired)
		{
			"legacy_owner_id":    "OWN-2019-001",
			"owner_type":         "individual",
			"owner_first_name":   "Kouadio",
			"owner_last_name":    "Yao",
			"owner_email":        "kouadio@example.com",
			"owner_phone":        "+2250701234567",
			"legacy_property_id": "BLD-ABJ-45",
			"property_title":     "Résidence Cocody",
			"property_type":      "building",
			"property_city":      "Abidjan",
			"property_country":   "Côte d'Ivoire",
			"unit_number":        "A101",
			"unit_type":          "apartment",
			"renter_phone":       "+2250700001111",
			"renter_type":        "individual",
			"renter_first_name":  "Issa",
			"renter_last_name":   "Coulibaly",
			"lease_start_date":   "2020-01-01",
			"lease_end_date":     "2021-12-31",
			"lease_monthly_rent": "35000000",
			"lease_status":       "expired",
			"legacy_lease_id":    "LEASE-2020-001",
		},
		// Renter only (no lease)
		{
			"renter_phone":      "+2250709998888",
			"renter_type":       "individual",
			"renter_first_name": "Sékou",
			"renter_last_name":  "Traoré",
			"renter_email":      "sekou@example.com",
		},
	}
}
