package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// Integration DB setup uses the shared, robust harness in
// internal/shared/integration_tests (one hardened SetupTestDatabase +
// TestDBContainer for the whole codebase) instead of a per-module copy. The old
// local copy diverged (weaker readiness wait, no connection retry) and caused the
// recurring "connection reset by peer" flake; consolidating removes that whole
// class of drift. rental keeps its lightweight AutoMigrate schema (it does not
// need the full Goose stack), layered on top of the shared container.

// IntegrationTestSuite provides base setup for rental integration tests
type IntegrationTestSuite struct {
	TestDB   *sit.TestDBContainer
	TenantID domain.ID
	UserID   domain.ID
	Ctx      context.Context
	// Pool is the RLS-fenced pilot pgx pool backing the pgx-migrated rental
	// repositories (lease, renter, …). Opened once per suite against the shared
	// test container and closed in TearDownSuite.
	Pool *pgxpool.Pool
}

// rentalSchema is the schema + AutoMigrate model set rental integration tests
// run against (rental repos test against the AutoMigrated schema, not the full
// Goose stack). Kept here so the shared harness handles the container/connection
// and rental supplies only its domain models.
const rentalSchema = "rental"

var rentalTables = []string{"lease_party_events", "lease_transfers", "lease_amendments", "rent_payment_events", "rent_payments", "leases", "renters", "prospects", "vetting_workflows", "renter_activations"} // reverse-FK order for TRUNCATE ... CASCADE

// execResult mirrors gorm's `.Exec(...).Error` shape over a database/sql handle so
// the DDL patch sites below read unchanged after the testbed dropped its GORM
// handle. Args use $N placeholders (database/sql), but these call sites are all
// DDL with no placeholders.
type execResult struct{ Error error }

func dbExec(db *sql.DB, query string, args ...interface{}) execResult {
	_, err := db.Exec(query, args...)
	return execResult{Error: err}
}

// SetupSuite sets up the integration test suite
func (suite *IntegrationTestSuite) SetupSuite(t *testing.T) {
	suite.Ctx = context.Background()

	// Setup test database via the shared, hardened harness.
	testDB, err := sit.SetupTestDatabase(suite.Ctx)
	if err != nil {
		t.Fatalf("Failed to setup test database: %v", err)
	}
	suite.TestDB = testDB

	// Run rental's lightweight schema (create schema + AutoMigrate its models).
	if err := suite.TestDB.MigrateTestDatabase(rentalSchema,
		&rentalDomain.RenterProfile{},
		&rentalDomain.Lease{},
		&rentalDomain.LeaseParty{}, // required by LeaseRepository.Create
		&rentalDomain.RentPayment{},
		&rentalDomain.LeasePartyHistoryEvent{},
		&rentalDomain.LeaseTransfer{},
		&rentalDomain.LeaseAmendment{},
		&rentalDomain.RentPaymentEvent{},
		&rentalDomain.Prospect{},
		&rentalDomain.VettingWorkflow{},
		&rentalDomain.RenterActivation{},
	); err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}

	// rental.vetting_workflows: the domain maps a subset of the columns, so
	// AutoMigrate omits the legacy check/decision/external columns + gorm:"-"
	// version. sqlc reads SELECT *, so add them to match the Goose schema.
	for _, ddl := range []string{
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS version integer NOT NULL DEFAULT 0`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS background_check_status varchar(50)`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS employment_verification_status varchar(50)`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS reference_check_status varchar(50)`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS credit_check_status varchar(50)`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS credit_score integer`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS income_verified boolean`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS income_amount numeric(15,2)`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS background_check_results jsonb DEFAULT '{}'`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS employment_verification_results jsonb DEFAULT '{}'`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS reference_check_results jsonb DEFAULT '{}'`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS credit_check_results jsonb DEFAULT '{}'`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS overall_decision varchar(50)`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS decision_reasons jsonb DEFAULT '[]'`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS decision_made_by uuid`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS decision_made_at timestamptz`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS estimated_completion timestamptz`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS external_provider varchar(100) DEFAULT ''`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS external_reference_id varchar(255) DEFAULT ''`,
		`ALTER TABLE rental.vetting_workflows ADD COLUMN IF NOT EXISTS reviewer_id uuid`,
	} {
		if err := dbExec(suite.TestDB.SQL, ddl).Error; err != nil {
			t.Fatalf("Failed to add vetting_workflows legacy column: %v\n%s", err, ddl)
		}
	}

	// rental.prospects: the domain maps a subset of the 41 real columns, so
	// AutoMigrate omits the legacy budget_min/max/currency + gorm:"-" version.
	// sqlc reads SELECT *, so add them to match the Goose schema.
	for _, ddl := range []string{
		`ALTER TABLE rental.prospects ADD COLUMN IF NOT EXISTS version integer NOT NULL DEFAULT 1`,
		`ALTER TABLE rental.prospects ADD COLUMN IF NOT EXISTS budget_min numeric`,
		`ALTER TABLE rental.prospects ADD COLUMN IF NOT EXISTS budget_max numeric`,
		`ALTER TABLE rental.prospects ADD COLUMN IF NOT EXISTS currency varchar(10)`,
	} {
		if err := dbExec(suite.TestDB.SQL, ddl).Error; err != nil {
			t.Fatalf("Failed to add prospects legacy column: %v\n%s", err, ddl)
		}
	}

	// AggregateRoot.Version is gorm:"-", so AutoMigrate never creates the version
	// column that the real Goose schema (and sqlc's schema.sql) declares on
	// lease_amendments. Add it here so the AutoMigrated table matches prod and
	// sqlc's SELECT * scans cleanly. (lease_transfers declares Version explicitly,
	// so AutoMigrate already creates it there.)
	if err := dbExec(suite.TestDB.SQL,
		`ALTER TABLE rental.lease_amendments ADD COLUMN IF NOT EXISTS version integer NOT NULL DEFAULT 1`,
	).Error; err != nil {
		t.Fatalf("Failed to add version column to lease_amendments: %v", err)
	}

	// rent_payments: the domain struct maps a subset of the 59 real columns, so
	// AutoMigrate omits the legacy mirrors (rent_amount/total_amount/…) and the
	// gorm:"-" version column. sqlc reads SELECT * (all columns from schema.sql),
	// so add the missing columns to match the real Goose schema.
	for _, ddl := range []string{
		`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS version integer NOT NULL DEFAULT 1`,
		`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS period_start date`,
		`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS period_end date`,
		`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS rent_amount numeric DEFAULT 0`,
		`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS late_fee numeric DEFAULT 0`,
		`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS other_charges numeric DEFAULT 0`,
		`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS total_amount numeric DEFAULT 0`,
		`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS paid_amount numeric DEFAULT 0`,
		`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS payment_date date`,
		`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS reference_number varchar(255)`,
		`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS days_late integer DEFAULT 0`,
		`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS late_notice_sent boolean DEFAULT false`,
		`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS late_notice_sent_at timestamptz`,
		`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS notes text`,
		`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS receipt_url varchar(500)`,
	} {
		if err := dbExec(suite.TestDB.SQL, ddl).Error; err != nil {
			t.Fatalf("Failed to add rent_payments legacy column: %v\n%s", err, ddl)
		}
	}

	// leases: the domain struct doesn't map deleted_at (soft-delete) or the
	// legacy currency mirror column (currency now lives inside the monthly_rent
	// jsonb), so AutoMigrate omits them. The renter-list enrichment queries
	// (renter_list_enrichment_repository.go) filter/read both against the real
	// Goose schema — add them here so they resolve against this lightweight
	// AutoMigrate schema too.
	for _, ddl := range []string{
		`ALTER TABLE rental.leases ADD COLUMN IF NOT EXISTS deleted_at timestamptz`,
		`ALTER TABLE rental.leases ADD COLUMN IF NOT EXISTS currency varchar(3) DEFAULT 'XOF'`,
	} {
		if err := dbExec(suite.TestDB.SQL, ddl).Error; err != nil {
			t.Fatalf("Failed to add leases legacy column: %v\n%s", err, ddl)
		}
	}

	// Minimal property.properties / property.units so the enriched lease reads
	// (which LEFT JOIN these) resolve. Only the columns the joins reference.
	if err := dbExec(suite.TestDB.SQL, `CREATE SCHEMA IF NOT EXISTS property`).Error; err != nil {
		t.Fatalf("Failed to create property schema: %v", err)
	}
	if err := dbExec(suite.TestDB.SQL,
		`CREATE TABLE IF NOT EXISTS property.properties (
			id uuid PRIMARY KEY, tenant_id uuid, owner_id uuid,
			title text, property_code text
		)`).Error; err != nil {
		t.Fatalf("Failed to create property.properties: %v", err)
	}
	if err := dbExec(suite.TestDB.SQL,
		`CREATE TABLE IF NOT EXISTS property.units (
			id uuid PRIMARY KEY, property_id uuid, unit_number text
		)`).Error; err != nil {
		t.Fatalf("Failed to create property.units: %v", err)
	}

	// AutoMigrate creates a leases → renters FK, but many tests create leases
	// with synthetic renter_ids that were never inserted. Drop it so lease-focused
	// tests aren't bound by renter existence (the renter linkage isn't under test
	// here; applications_integration_test drops it for the same reason).
	dbExec(suite.TestDB.SQL, `ALTER TABLE rental.leases DROP CONSTRAINT IF EXISTS fk_rental_leases_renter`)

	// Minimal financial.invoices so the renter-list enrichment's outstanding-
	// balance query (financial.invoices.client_id = renter id, JSONB
	// outstanding_amount) resolves. This system is invoice-first — the balance
	// no longer sources from rental.rent_payments — so this table is needed
	// even though "financial" isn't otherwise part of rental's lightweight
	// AutoMigrate schema. Only the columns renter_list_enrichment_repository.go
	// reads.
	if err := dbExec(suite.TestDB.SQL, `CREATE SCHEMA IF NOT EXISTS financial`).Error; err != nil {
		t.Fatalf("Failed to create financial schema: %v", err)
	}
	if err := dbExec(suite.TestDB.SQL,
		`CREATE TABLE IF NOT EXISTS financial.invoices (
			id uuid PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id uuid NOT NULL,
			client_id uuid, status text NOT NULL DEFAULT 'draft',
			outstanding_amount jsonb DEFAULT '{"amount":0,"currency":"XOF"}'
		)`).Error; err != nil {
		t.Fatalf("Failed to create financial.invoices: %v", err)
	}

	// Minimal messaging.event_outbox so repositories that persist domain events
	// transactionally (prospect/vetting/renter_activation Save via the pgx outbox
	// path) can write. Only the columns SaveEventOnTx inserts.
	if err := dbExec(suite.TestDB.SQL, `CREATE SCHEMA IF NOT EXISTS messaging`).Error; err != nil {
		t.Fatalf("Failed to create messaging schema: %v", err)
	}
	if err := dbExec(suite.TestDB.SQL,
		`CREATE TABLE IF NOT EXISTS messaging.event_outbox (
			id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id uuid, aggregate_type text, aggregate_id uuid,
			event_type text, event_version integer,
			payload jsonb, metadata jsonb,
			status text NOT NULL DEFAULT 'pending',
			created_at timestamptz NOT NULL DEFAULT now(),
			published_at timestamptz
		)`).Error; err != nil {
		t.Fatalf("Failed to create messaging.event_outbox: %v", err)
	}

	// Open the pilot pgx pool the pgx-migrated repositories run on.
	pool, err := database.NewPilotPgxPool(context.Background(), suite.TestDB.DSN, nil)
	if err != nil {
		t.Fatalf("Failed to open pilot pgx pool: %v", err)
	}
	suite.Pool = pool

	// Setup test IDs
	suite.TenantID = domain.NewID()
	suite.UserID = domain.NewID()

	// Seed the tenant organization so rows carrying tenant_id with an enforced
	// FK into tenant.organizations (property.units via fk_units_tenant,
	// property.properties, etc.) resolve. SetupTest never truncates this table,
	// so a one-time seed in SetupSuite suffices.
	sit.SeedTenantOrg(t, suite.TestDB.SQL, suite.TenantID)
}

// TearDownSuite tears down the integration test suite
func (suite *IntegrationTestSuite) TearDownSuite(t *testing.T) {
	if suite.Pool != nil {
		suite.Pool.Close()
	}
	if suite.TestDB != nil {
		if err := suite.TestDB.TeardownTestDatabase(suite.Ctx); err != nil {
			t.Logf("Failed to teardown test database: %v", err)
		}
	}
}

// SetupTest sets up each individual test
func (suite *IntegrationTestSuite) SetupTest(t *testing.T) {
	// Clean up database before each test
	if err := suite.TestDB.CleanupTestDatabase(rentalSchema, rentalTables); err != nil {
		t.Fatalf("Failed to cleanup test database: %v", err)
	}
	// financial.invoices lives outside the "rental" schema CleanupTestDatabase
	// truncates above, so it needs its own reset between tests.
	if err := suite.TestDB.CleanupTestDatabase("financial", []string{"invoices"}); err != nil {
		t.Fatalf("Failed to cleanup financial test tables: %v", err)
	}
}

// CreateTestRenterProfile creates a test renter profile for integration tests
func CreateTestRenterProfile(tenantUserID, tenantID, createdBy domain.ID) (*rentalDomain.RenterProfile, error) {
	// Generate unique email and phone based on tenantUserID to avoid conflicts
	uniqueID := tenantUserID.String()[:8] // Use first 8 chars of UUID for uniqueness
	email := fmt.Sprintf("john.doe+%s@example.com", uniqueID)
	// Generate valid Senegalese phone number (9 digits) using hash of UUID
	hash := fmt.Sprintf("%x", tenantUserID.String())[:6] // Get numeric hash
	// Convert hex chars to numbers, ensure valid phone format 77xxxxxxx (9 digits)
	var phoneDigits string
	for _, char := range hash {
		if char >= '0' && char <= '9' {
			phoneDigits += string(char)
		} else {
			// Convert hex letters to numbers (a=1, b=2, c=3, d=4, e=5, f=6)
			switch char {
			case 'a':
				phoneDigits += "1"
			case 'b':
				phoneDigits += "2"
			case 'c':
				phoneDigits += "3"
			case 'd':
				phoneDigits += "4"
			case 'e':
				phoneDigits += "5"
			case 'f':
				phoneDigits += "6"
			}
		}
		if len(phoneDigits) >= 7 { // We need 7 more digits after "77"
			break
		}
	}
	// Ensure we have exactly 7 digits and pad if needed
	for len(phoneDigits) < 7 {
		phoneDigits += "0"
	}
	phone := fmt.Sprintf("77%s", phoneDigits[:7]) // 77 + 7 digits = 9 digits total

	profile, err := rentalDomain.NewRenterProfile(
		tenantUserID, // userID
		"John",
		"Doe",
		email,
		phone,
		tenantID,
		createdBy,
	)
	if err != nil {
		return nil, err
	}

	// Set some test data
	profile.EmploymentInfo = rentalDomain.EmploymentInfo{
		EmployerName:    "Test Corp",
		JobTitle:        "Software Engineer",
		EmploymentType:  "full_time",
		StartDate:       time.Now().AddDate(-2, 0, 0),
		EmployerContact: "hr@testcorp.com",
		YearsEmployed:   2,
		IsCurrentJob:    true,
	}

	monthlyIncome := domain.Money{Amount: 1500000, Currency: "XOF"}
	creditScore := 750
	bankInfo := rentalDomain.BankInfo{
		BankName:      "Banque de l'Habitat du Sénégal",
		AccountType:   "checking",
		AccountExists: true,
	}

	err = profile.SetFinancialInfo(&monthlyIncome, &creditScore, bankInfo, createdBy)
	if err != nil {
		return nil, err
	}

	return profile, nil
}

// CreateTestLease creates a test lease for integration tests
// Note: Landlord/Owner is now derived from the property, not stored on the lease
// mkLease seeds the renter (so the real fk_leases_renter resolves when the lease is
// persisted) and returns a constructed lease. Use it in place of CreateTestLease at
// call sites that then persist the lease via a repository.
func (suite *IntegrationTestSuite) mkLease(propertyID, renterID, tenantID, createdBy domain.ID) (*rentalDomain.Lease, error) {
	if _, err := suite.TestDB.SQL.Exec(
		`INSERT INTO rental.renters (id, tenant_id, email, phone, created_by)
		 VALUES ($1, $2, $3, '+221770000000', $2) ON CONFLICT (id) DO NOTHING`,
		renterID.String(), tenantID.String(), "renter-"+renterID.String()+"@test.local"); err != nil {
		return nil, err
	}
	return CreateTestLease(propertyID, renterID, tenantID, createdBy)
}

// mkUnit seeds a property.properties row and a property.units row so a lease
// carrying unit_id satisfies fk_leases_unit (→ property.units → property.properties).
// Idempotent. owner_id is a throwaway id (properties.owner_id has no enforced FK).
func (suite *IntegrationTestSuite) mkUnit(unitID, propertyID, tenantID domain.ID) error {
	if _, err := suite.TestDB.SQL.Exec(
		`INSERT INTO property.properties
			(id, tenant_id, owner_id, title, property_type, city, country, created_by)
		 VALUES ($1, $2, $3, 'Seed Property', 'residential', 'Test City', 'CI', $2)
		 ON CONFLICT (id) DO NOTHING`,
		propertyID.String(), tenantID.String(), domain.NewID().String()); err != nil {
		return err
	}
	_, err := suite.TestDB.SQL.Exec(
		`INSERT INTO property.units (id, tenant_id, property_id, unit_number, created_by)
		 VALUES ($1, $2, $3, $4, $2) ON CONFLICT (id) DO NOTHING`,
		unitID.String(), tenantID.String(), propertyID.String(), "U-"+unitID.String()[:8])
	return err
}

func CreateTestLease(propertyID, renterID, tenantID, createdBy domain.ID) (*rentalDomain.Lease, error) {
	monthlyRent := domain.Money{Amount: 500000, Currency: "XOF"}
	securityDeposit := domain.Money{Amount: 1000000, Currency: "XOF"}

	leaseTerms := &rentalDomain.LeaseTerms{
		PaymentDay:              1,
		GracePeriodDays:         5,
		LateFeePercentage:       500, // 5%
		RenewalNoticePeriodDays: 30,
		MaxOccupants:            4,
		AutoRenewal:             false,
		PetsAllowed:             false,
		SmokingAllowed:          false,
		UtilitiesIncluded:       []string{},
		EarlyTerminationAllowed: true,
		TerminationNoticeDays:   30,
	}

	startDate := time.Now().AddDate(0, 0, 1) // Tomorrow
	endDate := time.Now().AddDate(1, 0, 0)   // One year from now

	return rentalDomain.NewLease(
		context.Background(),
		propertyID,
		&renterID, // Pass as pointer
		tenantID,
		createdBy,
		monthlyRent,
		securityDeposit,
		startDate,
		endDate,
		leaseTerms,
		nil,
		nil,
	)
}

// CreateTestPayment creates a test rent payment for integration tests
func CreateTestPayment(leaseID, tenantID, createdBy domain.ID) (*rentalDomain.RentPayment, error) {
	amountDue := domain.Money{Amount: 500000, Currency: "XOF"}
	dueDate := time.Now().AddDate(0, 1, 0) // One month from now

	return rentalDomain.NewRentPayment(
		leaseID,
		amountDue,
		dueDate,
		tenantID,
		createdBy,
	)
}

// VerifyTestRenterProfile verifies a test renter profile
func VerifyTestRenterProfile(profile *rentalDomain.RenterProfile, verifiedBy domain.ID) error {
	return profile.Verify(verifiedBy, "Test verification completed")
}
