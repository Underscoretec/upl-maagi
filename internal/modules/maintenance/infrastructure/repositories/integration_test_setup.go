package repositories

import (
	"testing"
	"time"

	appdb "maagi/internal/infrastructure/database"
	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
	integration_tests "maagi/internal/shared/integration_tests"
)

// IntegrationTestSuite reuses the shared testcontainer harness
// (internal/shared/integration_tests.BaseIntegrationTestSuite) — one container
// with the robust readiness wait (port + "ready" ×2 + pg_isready) and
// connect-retry — and runs the real embedded Goose schema. Do NOT reintroduce a
// module-local SetupTestDatabase: the bespoke copies used a port-only wait that
// flaked in CI ("connection reset by peer"); the shared base is the single
// source of truth. Reuses TestDB/TenantID/UserID/Ctx from the base; adds the
// maintenance-specific PropertyID.
type IntegrationTestSuite struct {
	integration_tests.BaseIntegrationTestSuite
	PropertyID domain.ID
}

// SetupSuite provisions the shared container + the authoritative Goose schema.
func (suite *IntegrationTestSuite) SetupSuite(t *testing.T) {
	suite.BaseIntegrationTestSuite.SetupSuite(t, "maintenance")

	// The clone is already goose-migrated; this Up() is a no-op (all versions
	// applied) and is kept only as a defensive guarantee the schema is current.
	if err := appdb.NewGooseMigrator(suite.TestDB.SQL, nil).Up(); err != nil {
		t.Fatalf("Failed to run Goose migrations: %v", err)
	}

	suite.PropertyID = domain.NewID()
}

// TearDownSuite terminates the shared container.
func (suite *IntegrationTestSuite) TearDownSuite(t *testing.T) {
	suite.BaseIntegrationTestSuite.TearDownSuite(t)
}

// SetupTest truncates the maintenance tables before each test.
func (suite *IntegrationTestSuite) SetupTest(t *testing.T) {
	suite.BaseIntegrationTestSuite.SetupTest(t, []string{
		"maintenance.work_orders",
		"maintenance.maintenance_requests",
		"maintenance.contractors",
	})
}

// CreateTestMaintenanceRequest creates a test maintenance request for integration tests
func CreateTestMaintenanceRequest(propertyID, requestorID, tenantID, createdBy domain.ID) (*maintenanceDomain.MaintenanceRequest, error) {
	contactInfo := maintenanceDomain.RequestorContactInfo{
		Email:             "john.doe@example.com",
		Phone:             "771234567",
		PreferredContact:  "email",
		AvailableFrom: "09:00",
		AvailableTo:   "17:00",
	}

	return maintenanceDomain.NewMaintenanceRequest(
		propertyID,
		requestorID,
		maintenanceDomain.RequestorTypeTenant,
		contactInfo,
		maintenanceDomain.MaintenanceCategoryPlumbing,
		maintenanceDomain.MaintenancePriorityMedium,
		"Leaking faucet in kitchen",
		"The kitchen faucet has been leaking for 3 days",
		false,
		tenantID,
	)
}

// CreateTestWorkOrder creates a test work order for integration tests
func CreateTestWorkOrder(propertyID, tenantID, createdBy domain.ID, maintenanceRequestID *domain.ID) (*maintenanceDomain.WorkOrder, error) {
	budget := domain.Money{Amount: 100000, Currency: "XOF"} // 100k XOF

	return maintenanceDomain.NewWorkOrder(
		*maintenanceRequestID,
		propertyID,
		maintenanceDomain.MaintenanceCategoryPlumbing,
		maintenanceDomain.MaintenancePriorityMedium,
		maintenanceDomain.WorkOrderTypeReactive,
		"Fix kitchen faucet leak",
		"Replace faucet washers and check connections",
		&budget,
		nil,
		tenantID,
		createdBy,
	)
}

// CreateTestContractor creates a test contractor for integration tests
func CreateTestContractor(tenantID, createdBy domain.ID) (*maintenanceDomain.Contractor, error) {
	specialties := []maintenanceDomain.MaintenanceCategory{
		maintenanceDomain.MaintenanceCategoryPlumbing,
		maintenanceDomain.MaintenanceCategoryElectrical,
	}

	certifications := []maintenanceDomain.Certification{
		{
			Name:                "Plumbing License",
			IssuingBody:         "Senegal Plumbing Association",
			CertificationNumber: "PL-2023-001",
			IssueDate:           time.Now().AddDate(-2, 0, 0),
			ExpiryDate:          &[]time.Time{time.Now().AddDate(1, 0, 0)}[0],
			IsVerified:          true,
		},
	}

	insuranceInfo := maintenanceDomain.ContractorInsurance{
		HasInsurance:       true,
		Provider:           "Assurance Générale du Sénégal",
		PolicyNumber:       "POL-2023-12345",
		CoverageAmount:     &domain.Money{Amount: 10000000, Currency: "XOF"}, // 10M XOF coverage
		ExpiryDate:         &[]time.Time{time.Now().AddDate(0, 6, 0)}[0], // 6 months from now
		LiabilityInsurance: true,
		WorkersComp:        true,
	}

	workingHours := maintenanceDomain.WorkingHours{
		Monday:    maintenanceDomain.DaySchedule{StartTime: "08:00", EndTime: "17:00", IsWorkingDay: true},
		Tuesday:   maintenanceDomain.DaySchedule{StartTime: "08:00", EndTime: "17:00", IsWorkingDay: true},
		Wednesday: maintenanceDomain.DaySchedule{StartTime: "08:00", EndTime: "17:00", IsWorkingDay: true},
		Thursday:  maintenanceDomain.DaySchedule{StartTime: "08:00", EndTime: "17:00", IsWorkingDay: true},
		Friday:    maintenanceDomain.DaySchedule{StartTime: "08:00", EndTime: "17:00", IsWorkingDay: true},
		Saturday:  maintenanceDomain.DaySchedule{StartTime: "09:00", EndTime: "13:00", IsWorkingDay: true},
		Sunday:    maintenanceDomain.DaySchedule{IsWorkingDay: false},
	}

	availability := maintenanceDomain.ContractorAvailability{
		IsActive:           true,
		WorkingHours:       workingHours,
		EmergencyAvailable: true,
		MaxConcurrentJobs:  3,
	}

	return maintenanceDomain.NewContractor(
		"Test Plumbing Services",
		"testplumbing@example.com",
		"771234567",
		"123 Main Street, Dakar, Senegal",
		specialties,
		certifications,
		insuranceInfo,
		availability,
		tenantID,
		createdBy,
	)
}

// ApproveTestMaintenanceRequest approves a test maintenance request. The domain
// state machine only allows approval from reviewing/assessing, so move the
// request through review first (submitted → reviewing → approved).
func ApproveTestMaintenanceRequest(request *maintenanceDomain.MaintenanceRequest, approvedBy domain.ID) error {
	if err := request.StartReview(approvedBy); err != nil {
		return err
	}

	estimatedCost := domain.Money{Amount: 75000, Currency: "XOF"}
	return request.Approve(approvedBy, &estimatedCost)
}

// AssignTestMaintenanceRequest assigns a test maintenance request
func AssignTestMaintenanceRequest(request *maintenanceDomain.MaintenanceRequest, assignedTo, assignedBy domain.ID, workOrderID *domain.ID) error {
	return request.Assign(assignedTo, assignedBy)
}

// AssignTestWorkOrder assigns a test work order to a contractor
func AssignTestWorkOrder(workOrder *maintenanceDomain.WorkOrder, contractorID, assignedBy domain.ID) error {
	scheduledStart := time.Now().AddDate(0, 0, 1) // Tomorrow
	scheduledEnd := time.Now().AddDate(0, 0, 2)   // Day after tomorrow

	return workOrder.AssignToContractor(contractorID, assignedBy, "Assigned to available contractor", &scheduledStart, &scheduledEnd)
}

// CompleteTestWorkOrder completes a test work order
func CompleteTestWorkOrder(workOrder *maintenanceDomain.WorkOrder, completedBy domain.ID) error {
	actualCost := domain.Money{Amount: 85000, Currency: "XOF"}
	workDetails := "Replaced faucet washers and tightened connections. Leak fixed."

	materialsUsed := []maintenanceDomain.WorkOrderMaterial{
		{
			Name:      "Faucet washers",
			Quantity:  2,
			Unit:      "pieces",
			UnitCost:  domain.Money{Amount: 500, Currency: "XOF"},
			TotalCost: domain.Money{Amount: 1000, Currency: "XOF"},
		},
		{
			Name:      "Thread seal tape",
			Quantity:  1,
			Unit:      "roll",
			UnitCost:  domain.Money{Amount: 1500, Currency: "XOF"},
			TotalCost: domain.Money{Amount: 1500, Currency: "XOF"},
		},
	}

	return workOrder.Complete(workDetails, materialsUsed, &actualCost)
}

// ActivateTestContractor activates a test contractor
func ActivateTestContractor(contractor *maintenanceDomain.Contractor) error {
	return contractor.Activate()
}
