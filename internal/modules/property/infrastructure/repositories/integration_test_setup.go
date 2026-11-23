package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/suite"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/integration_tests"
)

// execResult mirrors gorm's `.Exec(...).Error` shape over a database/sql handle so
// the DDL patch sites below read unchanged after the testbed dropped its GORM handle.
type execResult struct{ Error error }

func dbExec(db *sql.DB, query string, args ...interface{}) execResult {
	_, err := db.Exec(query, args...)
	return execResult{Error: err}
}

// PropertyIntegrationTestSuite provides integration testing for property module
type PropertyIntegrationTestSuite struct {
	suite.Suite
	integration_tests.BaseIntegrationTestSuite
	// Pool is the RLS-fenced pilot pgx pool backing the pgx-migrated property
	// repositories. Opened once per suite against the shared test container.
	Pool *pgxpool.Pool
}

// SetupSuite sets up the integration test suite
func (suite *PropertyIntegrationTestSuite) SetupSuite() {
	// Initialize base suite with property schema
	suite.BaseIntegrationTestSuite.SetupSuite(suite.T(), "property")

	// Run module-specific migrations
	if err := suite.MigrateDatabase(); err != nil {
		suite.T().Fatalf("Failed to migrate test database: %v", err)
	}

	pool, err := database.NewPilotPgxPool(context.Background(), suite.TestDB.DSN, nil)
	if err != nil {
		suite.T().Fatalf("Failed to open pilot pgx pool: %v", err)
	}
	suite.Pool = pool

	// The real schema enforces listing FKs (fk_sales_listings_created_by /
	// _listed_by, fk_rental_listings_*) to identity.users. Seed the tenant
	// org + the users the fixtures reference (created_by/listed_by = SharedAgentID,
	// viewer = SharedViewerID, created_by = UserID). SetupTest does not truncate
	// users, so seeding once here suffices.
	suite.SeedTenantOrg(suite.T(), suite.TenantID)
	suite.SeedUser(suite.T(), suite.UserID, suite.TenantID)
	suite.SeedUser(suite.T(), suite.SharedAgentID, suite.TenantID)
	suite.SeedUser(suite.T(), suite.SharedViewerID, suite.TenantID)
}

// MigrateDatabase ensures the test schema matches what the repos expect. The clone
// is already fully goose-migrated (every property table exists with its real
// schema), so no AutoMigrate is needed; the ALTER ... ADD COLUMN IF NOT EXISTS
// statements below are retained as defensive no-ops.
func (suite *PropertyIntegrationTestSuite) MigrateDatabase() error {
	// Defensive: the real Goose schema already declares property.properties.version.
	if err := dbExec(suite.TestDB.SQL, "ALTER TABLE property.properties ADD COLUMN IF NOT EXISTS version INTEGER NOT NULL DEFAULT 0").Error; err != nil {
		return err
	}

	// ContactInfo embeds domain.Phone/domain.Email as double-nested
	// gorm:"embedded;embeddedPrefix:contact_" — GORM AutoMigrate mishandles the
	// nested embed, so the test listing tables lack the contact_phone*/contact_email*
	// columns the real Goose schema (and the pgx writer) use. Add them to match prod.
	for _, tbl := range []string{"property.sales_listings", "property.rental_listings"} {
		for _, col := range []string{
			"contact_phone VARCHAR(50)",
			"contact_phone_country_code VARCHAR(10)",
			"contact_phone_validated BOOLEAN",
			"contact_email VARCHAR(255)",
			"contact_email_validated BOOLEAN",
		} {
			if err := dbExec(suite.TestDB.SQL, "ALTER TABLE "+tbl+" ADD COLUMN IF NOT EXISTS "+col).Error; err != nil {
				return err
			}
		}
	}

	// rental_applications embeds domain.Phone/Email (ApplicantPersonalInfo,
	// EmergencyContact, EmploymentInfo) as nested gorm embeds — AutoMigrate misses
	// the nested phone/email columns the real Goose schema (+ pgx loader) use.
	for _, col := range []string{
		"applicant_phone VARCHAR(50)", "applicant_phone_country_code VARCHAR(10)", "applicant_phone_validated BOOLEAN",
		"applicant_email VARCHAR(255)", "applicant_email_validated BOOLEAN",
		"emergency_phone VARCHAR(50)", "emergency_phone_country_code VARCHAR(10)", "emergency_phone_validated BOOLEAN",
		"work_phone VARCHAR(50)",
		// jsonb value objects + remaining fields AutoMigrate mis-maps (align to Goose).
		"current_address JSONB", "monthly_income JSONB", "personal_references JSONB", "previous_rentals JSONB",
		"emergency_contact_name VARCHAR(255)", "emergency_contact_relationship VARCHAR(255)", "work_address TEXT",
	} {
		if err := dbExec(suite.TestDB.SQL, "ALTER TABLE property.rental_applications ADD COLUMN IF NOT EXISTS "+col).Error; err != nil {
			return err
		}
	}

	// Create owner schema and property_owners table for cross-module sync
	// This is needed because property repository syncs to owner.property_owners
	if err := suite.createOwnerPropertyOwnersTable(); err != nil {
		return err
	}

	return nil
}

// createOwnerPropertyOwnersTable creates the owner schema and property_owners table
// This supports the cross-module sync between property and owner modules
func (suite *PropertyIntegrationTestSuite) createOwnerPropertyOwnersTable() error {
	// Create owner schema
	if err := dbExec(suite.TestDB.SQL, "CREATE SCHEMA IF NOT EXISTS owner").Error; err != nil {
		return err
	}

	// Create owners table in owner schema (needed for keyword search EXISTS subquery)
	createOwnersSQL := `
		CREATE TABLE IF NOT EXISTS owner.owners (
			id UUID PRIMARY KEY,
			tenant_id UUID NOT NULL,
			first_name VARCHAR(255),
			last_name VARCHAR(255),
			company_name VARCHAR(255),
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`
	if err := dbExec(suite.TestDB.SQL, createOwnersSQL).Error; err != nil {
		return err
	}

	// Create property_owners table in owner schema
	createTableSQL := `
		CREATE TABLE IF NOT EXISTS owner.property_owners (
			id UUID PRIMARY KEY,
			tenant_id UUID NOT NULL,
			owner_id UUID NOT NULL,
			property_id UUID NOT NULL,
			ownership_percentage DECIMAL(5,2) DEFAULT 100.00,
			ownership_type VARCHAR(50) DEFAULT 'full',
			is_primary BOOLEAN DEFAULT true,
			is_active BOOLEAN DEFAULT true,
			start_date DATE,
			end_date DATE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			created_by UUID
		)
	`
	return dbExec(suite.TestDB.SQL, createTableSQL).Error
}

// SetupTest sets up each individual test
func (suite *PropertyIntegrationTestSuite) SetupTest() {
	// Clean up database before each test
	tablesToClean := []string{
		"owner.property_owners", // Clean owner table first (cross-module sync)
		"owner.owners",          // Clean owners table (used by keyword search)
		"property.rental_applications",
		"property.sales_offers",
		"property.property_viewings",
		"property.rental_listings",
		"property.sales_listings",
		"property.property_images",
		"property.property_documents",
		"property.units",
		"property.properties",
	}
	suite.BaseIntegrationTestSuite.SetupTest(suite.T(), tablesToClean)
}

// TearDownSuite tears down the integration test suite
func (suite *PropertyIntegrationTestSuite) TearDownSuite() {
	if suite.Pool != nil {
		suite.Pool.Close()
	}
	suite.BaseIntegrationTestSuite.TearDownSuite(suite.T())
}

// Helper function to convert slice to json.RawMessage
func sliceToJSON(slice []string) json.RawMessage {
	if slice == nil {
		return json.RawMessage([]byte("[]"))
	}
	data, _ := json.Marshal(slice)
	return json.RawMessage(data)
}

// CreateTestProperty creates a test property for integration tests
func CreateTestProperty(tenantID, ownerID, createdBy domain.ID) (*propertyDomain.Property, error) {
	address := domain.Address{
		Street:     "123 Test Street",
		City:       "Test City",
		District:   "Test District",
		PostalCode: "12345",
		Country:    "USA",
	}

	property, err := propertyDomain.NewProperty(
		"Test Property",
		"A test property for integration testing",
		propertyDomain.PropertyTypeHouse,
		address,
		ownerID,
		createdBy,
		tenantID,
	)
	if err != nil {
		return nil, err
	}

	// Add some test characteristics
	property.Characteristics = propertyDomain.PropertyCharacteristics{
		TotalArea:     150.0,
		Bedrooms:      3,
		Bathrooms:     2,
		Floors:        2,
		ParkingSpaces: 2,
		Condition:     propertyDomain.PropertyConditionGood,
		Furnishing:    propertyDomain.FurnishingUnfurnished,
	}

	// Set some additional fields
	property.City = "Test City"
	property.Neighborhood = "Test Neighborhood"
	property.Country = "USA"

	return property, nil
}

// CreateTestSalesListing creates a test sales listing
func CreateTestSalesListing(propertyID, tenantID, listedBy domain.ID) (*propertyDomain.SalesListing, error) {
	price, err := domain.NewMoney(250000.00, "USD")
	if err != nil {
		return nil, err
	}

	email, _ := domain.NewEmail("agent@test.com")
	phone, _ := domain.NewPhone("+1234567890")

	contactInfo := propertyDomain.ContactInfo{
		ContactName:      "Test Agent",
		Phone:            phone,
		Email:            email,
		PreferredContact: "email",
	}

	listing := &propertyDomain.SalesListing{
		AggregateRoot:     domain.NewAggregateRoot(domain.NewID(), tenantID, listedBy),
		PropertyID:        propertyID,
		ListingType:       propertyDomain.ListingTypeSale,
		Status:            propertyDomain.ListingStatusActive,
		Price:             price,
		Description:       "Test sales listing",
		IsExclusive:       true,
		ListedBy:          listedBy, // Set the actual ListedBy field for agent queries
		CommissionRate:    6.0,
		ContactInfo:       contactInfo,
		MarketingChannels: sliceToJSON([]string{"MLS", "Website"}),
	}

	return listing, nil
}

// CreateTestRentalListing creates a test rental listing
func CreateTestRentalListing(propertyID, tenantID, listedBy domain.ID) (*propertyDomain.RentalListing, error) {
	rent, err := domain.NewMoney(2500.00, "USD")
	if err != nil {
		return nil, err
	}

	deposit, err := domain.NewMoney(5000.00, "USD")
	if err != nil {
		return nil, err
	}

	email, _ := domain.NewEmail("agent@test.com")
	phone, _ := domain.NewPhone("+1234567890")

	contactInfo := propertyDomain.ContactInfo{
		ContactName:      "Test Agent",
		Phone:            phone,
		Email:            email,
		PreferredContact: "email",
	}

	listing := &propertyDomain.RentalListing{
		AggregateRoot:     domain.NewAggregateRoot(domain.NewID(), tenantID, listedBy),
		PropertyID:        propertyID,
		ListingType:       propertyDomain.ListingTypeRental,
		Status:            propertyDomain.ListingStatusActive,
		MonthlyRent:       rent,
		Description:       "Test rental listing",
		MinLeaseTerm:      12,
		MaxLeaseTerm:      24,
		SecurityDeposit:   deposit,
		ListedBy:          listedBy, // Set the actual ListedBy field for agent queries
		UtilitiesIncluded: sliceToJSON([]string{"Water", "Electricity"}),
		PetsAllowed:       true,
		SmokingAllowed:    false,
		ContactInfo:       contactInfo,
		MarketingChannels: sliceToJSON([]string{"Website", "Local Ads"}),
	}

	return listing, nil
}

// CreateTestPropertyViewing creates a test property viewing
func CreateTestPropertyViewing(listingID, viewerID, tenantID, createdBy domain.ID) (*propertyDomain.PropertyViewing, error) {
	email, _ := domain.NewEmail("viewer@test.com")
	phone, _ := domain.NewPhone("+1234567890")

	viewing := &propertyDomain.PropertyViewing{
		Entity:          domain.NewEntity(domain.NewID(), tenantID, createdBy),
		ListingID:       listingID,
		ViewerID:        viewerID,
		ScheduledAt:     time.Now().Add(24 * time.Hour), // Tomorrow
		Duration:        60,                             // 60 minutes
		Status:          propertyDomain.ViewingStatusScheduled,
		ViewingType:     propertyDomain.ViewingTypeInPerson,
		ViewerName:      "Test Viewer",
		ViewerPhone:     phone,
		ViewerEmail:     email,
		GroupSize:       2,
		RequestedAt:     time.Now(),
		SpecialRequests: "Please have all lights on",
	}

	return viewing, nil
}

// ===== Shared ID Helpers for Consistent Testing =====

// CreateTestPropertyWithSharedIDs creates a test property using the suite's shared IDs
func (suite *PropertyIntegrationTestSuite) CreateTestPropertyWithSharedIDs() (*propertyDomain.Property, error) {
	return CreateTestProperty(suite.TenantID, suite.SharedOwnerID, suite.UserID)
}

// CreateTestSalesListingWithSharedIDs creates a test sales listing using the suite's shared IDs
func (suite *PropertyIntegrationTestSuite) CreateTestSalesListingWithSharedIDs(propertyID domain.ID) (*propertyDomain.SalesListing, error) {
	return CreateTestSalesListing(propertyID, suite.TenantID, suite.SharedAgentID)
}

// CreateTestRentalListingWithSharedIDs creates a test rental listing using the suite's shared IDs
func (suite *PropertyIntegrationTestSuite) CreateTestRentalListingWithSharedIDs(propertyID domain.ID) (*propertyDomain.RentalListing, error) {
	return CreateTestRentalListing(propertyID, suite.TenantID, suite.SharedAgentID)
}

// CreateTestPropertyViewingWithSharedIDs creates a test property viewing using the suite's shared IDs
func (suite *PropertyIntegrationTestSuite) CreateTestPropertyViewingWithSharedIDs(listingID domain.ID) (*propertyDomain.PropertyViewing, error) {
	return CreateTestPropertyViewing(listingID, suite.SharedViewerID, suite.TenantID, suite.UserID)
}

// GetSharedTenantID returns the consistent tenant ID for all tests
func (suite *PropertyIntegrationTestSuite) GetSharedTenantID() domain.ID {
	return suite.TenantID
}

// GetSharedOwnerID returns the consistent owner ID for all tests
func (suite *PropertyIntegrationTestSuite) GetSharedOwnerID() domain.ID {
	return suite.SharedOwnerID
}

// GetSharedAgentID returns the consistent agent ID for all tests
func (suite *PropertyIntegrationTestSuite) GetSharedAgentID() domain.ID {
	return suite.SharedAgentID
}
