package domain

// ImportTemplate represents a CSV template for importing data
type ImportTemplate struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Type        string     `json:"type"`
	Description string     `json:"description"`
	Headers     []string   `json:"headers"`
	SampleData  [][]string `json:"sample_data"`
}

// GetOwnersTemplate returns the template for importing owners
// Includes optional identity columns for passport/national ID (encrypted on import)
func GetOwnersTemplate() ImportTemplate {
	return ImportTemplate{
		ID:          "owners",
		Name:        "Property Owners",
		Type:        "owners",
		Description: "Import property owners with contact, tax, and optional identity information",
		Headers: []string{
			"first_name",
			"last_name",
			"email",
			"phone",
			"address",
			"city",
			"province",
			"postal_code",
			"tax_id",
			"preferred_language",
			// Optional identity columns (will be encrypted on import)
			"passport_number",
			"national_id",
			"id_type",           // passport, national_id
			"id_issuing_country", // ISO 3166-1 alpha-3
			"id_expiry_date",    // YYYY-MM-DD
		},
		SampleData: [][]string{
			{
				"John",
				"Doe",
				"john.doe@example.com",
				"+1-555-0123",
				"123 Main St",
				"Montreal",
				"QC",
				"H3A 1A1",
				"123456789",
				"en",
				"", // passport_number (optional)
				"", // national_id (optional)
				"", // id_type (optional)
				"", // id_issuing_country (optional)
				"", // id_expiry_date (optional)
			},
			{
				"Marie",
				"Dubois",
				"marie.dubois@exemple.com",
				"+1-555-0456",
				"456 Rue Principale",
				"Quebec City",
				"QC",
				"G1R 4P5",
				"987654321",
				"fr",
				"AB1234567",   // passport_number
				"",           // national_id (using passport instead)
				"passport",   // id_type
				"CIV",        // id_issuing_country (Ivory Coast)
				"2028-12-31", // id_expiry_date
			},
		},
	}
}

// GetPropertiesTemplate returns the template for importing properties
func GetPropertiesTemplate() ImportTemplate {
	return ImportTemplate{
		ID:          "properties",
		Name:        "Properties",
		Type:        "properties",
		Description: "Import properties with address and details",
		Headers: []string{
			"name",
			"property_type",
			"address",
			"city",
			"province",
			"postal_code",
			"bedrooms",
			"bathrooms",
			"square_feet",
			"purchase_price",
			"purchase_date",
			"owner_email",
		},
		SampleData: [][]string{
			{
				"Sunset Apartments",
				"multi_family",
				"789 Oak Ave",
				"Montreal",
				"QC",
				"H2X 1Y8",
				"12",
				"8",
				"8000",
				"1500000",
				"2023-01-15",
				"john.doe@example.com",
			},
			{
				"Downtown Condo",
				"condo",
				"321 Pine St Unit 5B",
				"Montreal",
				"QC",
				"H3B 2Y5",
				"2",
				"1",
				"850",
				"350000",
				"2023-06-20",
				"marie.dubois@exemple.com",
			},
		},
	}
}

// GetLeasesTemplate returns the template for importing leases
func GetLeasesTemplate() ImportTemplate {
	return ImportTemplate{
		ID:          "leases",
		Name:        "Leases",
		Type:        "leases",
		Description: "Import lease agreements with tenant and payment information",
		Headers: []string{
			"property_address",
			"unit_number",
			"tenant_first_name",
			"tenant_last_name",
			"tenant_email",
			"tenant_phone",
			"lease_start_date",
			"lease_end_date",
			"monthly_rent",
			"security_deposit",
			"payment_day",
			"lease_status",
		},
		SampleData: [][]string{
			{
				"789 Oak Ave",
				"1A",
				"Alice",
				"Smith",
				"alice.smith@example.com",
				"+1-555-0789",
				"2024-01-01",
				"2024-12-31",
				"1200",
				"2400",
				"1",
				"active",
			},
			{
				"321 Pine St Unit 5B",
				"",
				"Bob",
				"Johnson",
				"bob.johnson@example.com",
				"+1-555-0321",
				"2024-03-01",
				"2025-02-28",
				"1800",
				"3600",
				"1",
				"active",
			},
		},
	}
}

// GetRenterProfilesTemplate returns the template for importing renter profiles
// Includes optional identity columns for passport/national ID (encrypted on import)
func GetRenterProfilesTemplate() ImportTemplate {
	return ImportTemplate{
		ID:          "renter_profiles",
		Name:        "Renter Profiles",
		Type:        "renter_profiles",
		Description: "Import renter profiles with contact, employment, and optional identity information",
		Headers: []string{
			"first_name",
			"last_name",
			"email",
			"phone",
			"secondary_phone",
			"date_of_birth",
			"address",
			"city",
			"province",
			"postal_code",
			"employer_name",
			"job_title",
			"monthly_income",
			"employment_start_date",
			// Optional identity columns (will be encrypted on import)
			"passport_number",
			"national_id",
			"id_type",           // passport, national_id, driver_license
			"id_issuing_country", // ISO 3166-1 alpha-3
			"id_issue_date",     // YYYY-MM-DD
			"id_expiry_date",    // YYYY-MM-DD
		},
		SampleData: [][]string{
			{
				"Alice",
				"Smith",
				"alice.smith@example.com",
				"+1-555-0123",
				"+1-555-0124",
				"1990-05-15",
				"789 Oak Ave Apt 3",
				"Montreal",
				"QC",
				"H2X 1Y8",
				"Tech Corp Inc",
				"Software Developer",
				"75000",
				"2021-03-01",
				"", // passport_number (optional)
				"", // national_id (optional)
				"", // id_type (optional)
				"", // id_issuing_country (optional)
				"", // id_issue_date (optional)
				"", // id_expiry_date (optional)
			},
			{
				"Jean",
				"Tremblay",
				"jean.tremblay@exemple.com",
				"+1-555-0456",
				"",
				"1985-11-20",
				"321 Rue St-Denis",
				"Montreal",
				"QC",
				"H2W 1S5",
				"Ministere de Transport",
				"Analyst",
				"62000",
				"2018-06-15",
				"",           // passport_number (using national_id instead)
				"CI12345678", // national_id
				"national_id", // id_type
				"CIV",        // id_issuing_country (Ivory Coast)
				"2020-01-15", // id_issue_date
				"2030-01-15", // id_expiry_date
			},
		},
	}
}

// GetAllTemplates returns all available import templates
func GetAllTemplates() []ImportTemplate {
	return []ImportTemplate{
		GetOwnersTemplate(),
		GetPropertiesTemplate(),
		GetLeasesTemplate(),
		GetRenterProfilesTemplate(),
	}
}

// GetTemplateByType returns a template by its type
func GetTemplateByType(importType string) *ImportTemplate {
	templates := map[string]ImportTemplate{
		"owners":          GetOwnersTemplate(),
		"properties":      GetPropertiesTemplate(),
		"leases":          GetLeasesTemplate(),
		"renter_profiles": GetRenterProfilesTemplate(),
	}

	if template, ok := templates[importType]; ok {
		return &template
	}

	return nil
}
