package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)



// Test Suite
type WorkOrderServiceTestSuite struct {
	suite.Suite
	service       *WorkOrderService
	workOrderRepo *MockWorkOrderRepository
	requestRepo   *MockMaintenanceRequestRepository
	contractorRepo *MockContractorRepository
	ctx           context.Context
	tenantID      domain.ID
	userID        domain.ID
	propertyID    domain.ID
	contractorID  domain.ID
}

func (suite *WorkOrderServiceTestSuite) SetupTest() {
	suite.workOrderRepo = new(MockWorkOrderRepository)
	suite.requestRepo = new(MockMaintenanceRequestRepository)
	suite.contractorRepo = new(MockContractorRepository)
	// Use nil for event publisher and KPI tracker in tests to avoid panics
	suite.service = NewWorkOrderService(suite.workOrderRepo, suite.requestRepo, suite.contractorRepo, nil, nil)
	suite.ctx = context.Background()
	suite.tenantID = domain.NewID()
	suite.userID = domain.NewID()
	suite.propertyID = domain.NewID()
	suite.contractorID = domain.NewID()
}

func (suite *WorkOrderServiceTestSuite) TestCreateWorkOrder_Success() {
	// Arrange
	maintenanceRequestID := domain.NewID()
	budget := domain.Money{Amount: 100000, Currency: "XOF"}
	
	req := CreateWorkOrderRequest{
		MaintenanceRequestID: &maintenanceRequestID,
		PropertyID:          suite.propertyID,
		Category:            maintenanceDomain.MaintenanceCategoryPlumbing,
		Priority:            maintenanceDomain.MaintenancePriorityMedium,
		Type:                maintenanceDomain.WorkOrderTypeReactive,
		Title:               "Fix kitchen faucet leak",
		Description:         "Replace faucet washers and check connections",
		EstimatedCost:       budget,
	}

	// Create test maintenance request
	maintenanceRequest := &maintenanceDomain.MaintenanceRequest{
		AggregateRoot: domain.NewAggregateRoot(maintenanceRequestID, suite.tenantID, suite.userID),
		PropertyID:    suite.propertyID,
		Title:         "Test Request",
		Description:   "Test description",
		Category:      maintenanceDomain.MaintenanceCategoryPlumbing,
		Priority:      maintenanceDomain.MaintenancePriorityMedium,
		Status:        maintenanceDomain.MaintenanceRequestStatusApproved,
	}

	suite.workOrderRepo.On("GetNextSequenceNumber", suite.ctx, maintenanceDomain.MaintenanceCategoryPlumbing, suite.tenantID).Return(1, nil)
	suite.requestRepo.On("GetByIDWithTenant", suite.ctx, maintenanceRequestID, suite.tenantID).Return(maintenanceRequest, nil)
	suite.requestRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.MaintenanceRequest")).Return(nil)
	suite.workOrderRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.WorkOrder")).Return(nil)

	// Act
	result, err := suite.service.CreateWorkOrder(suite.ctx, &req, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result.WorkOrder)
	assert.Equal(suite.T(), req.PropertyID, result.WorkOrder.PropertyID)
	assert.Equal(suite.T(), req.Category, result.WorkOrder.Category)
	assert.Equal(suite.T(), req.Priority, result.WorkOrder.Priority)
	assert.Equal(suite.T(), req.Type, result.WorkOrder.Type)
	assert.Equal(suite.T(), req.Title, result.WorkOrder.Title)
	assert.Equal(suite.T(), req.Description, result.WorkOrder.Description)
	assert.Equal(suite.T(), maintenanceDomain.WorkOrderStatusPending, result.WorkOrder.Status)
	assert.NotEmpty(suite.T(), result.WorkOrder.WorkOrderNumber)
	suite.workOrderRepo.AssertExpectations(suite.T())
}

func (suite *WorkOrderServiceTestSuite) TestCreateWorkOrder_Preventive() {
	// Arrange
	budget := domain.Money{Amount: 75000, Currency: "XOF"}
	
	req := CreateWorkOrderRequest{
		MaintenanceRequestID: nil, // Preventive maintenance has no request
		PropertyID:          suite.propertyID,
		Category:            maintenanceDomain.MaintenanceCategoryHVAC,
		Priority:            maintenanceDomain.MaintenancePriorityLow,
		Type:                maintenanceDomain.WorkOrderTypePreventive,
		Title:               "Monthly HVAC maintenance",
		Description:         "Regular maintenance check and filter replacement",
		EstimatedCost:       budget,
	}

	suite.workOrderRepo.On("GetNextSequenceNumber", suite.ctx, maintenanceDomain.MaintenanceCategoryHVAC, suite.tenantID).Return(2, nil)
	suite.workOrderRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.WorkOrder")).Return(nil)

	// Act
	result, err := suite.service.CreateWorkOrder(suite.ctx, &req, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result.WorkOrder)
	assert.True(suite.T(), result.WorkOrder.MaintenanceRequestID.IsEmpty())
	assert.Equal(suite.T(), maintenanceDomain.WorkOrderTypePreventive, result.WorkOrder.Type)
	assert.Equal(suite.T(), maintenanceDomain.WorkOrderStatusPending, result.WorkOrder.Status)
	suite.workOrderRepo.AssertExpectations(suite.T())
}

func (suite *WorkOrderServiceTestSuite) TestGetWorkOrder_Success() {
	// Arrange
	workOrderID := domain.NewID()
	workOrder := createTestWorkOrder(workOrderID, suite.propertyID, suite.tenantID, suite.userID)

	// Create a test maintenance request
	maintenanceRequest := &maintenanceDomain.MaintenanceRequest{
		AggregateRoot: domain.NewAggregateRoot(workOrder.MaintenanceRequestID, suite.tenantID, suite.userID),
		PropertyID:    suite.propertyID,
		Title:         "Test Maintenance Request",
		Description:   "Test description",
		Category:      maintenanceDomain.MaintenanceCategoryPlumbing,
		Priority:      maintenanceDomain.MaintenancePriorityMedium,
		Status:        maintenanceDomain.MaintenanceRequestStatusSubmitted,
	}
	maintenanceRequest.ID = workOrder.MaintenanceRequestID

	suite.workOrderRepo.On("GetByIDWithTenant", suite.ctx, workOrderID, suite.tenantID).Return(workOrder, nil)
	suite.requestRepo.On("GetByIDWithTenant", suite.ctx, workOrder.MaintenanceRequestID, suite.tenantID).Return(maintenanceRequest, nil)

	// Act
	result, err := suite.service.GetWorkOrder(suite.ctx, workOrderID, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), workOrderID, result.WorkOrder.ID)
	suite.workOrderRepo.AssertExpectations(suite.T())
	suite.requestRepo.AssertExpectations(suite.T())
}

func (suite *WorkOrderServiceTestSuite) TestGetWorkOrder_NotFound() {
	// Arrange
	workOrderID := domain.NewID()
	suite.workOrderRepo.On("GetByIDWithTenant", suite.ctx, workOrderID, suite.tenantID).Return(nil, domain.ErrNotFound)

	// Act
	result, err := suite.service.GetWorkOrder(suite.ctx, workOrderID, suite.tenantID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), ErrWorkOrderNotFound, err)
	suite.workOrderRepo.AssertExpectations(suite.T())
}

func (suite *WorkOrderServiceTestSuite) TestAssignWorkOrder_Success() {
	// Arrange
	workOrderID := domain.NewID()
	workOrder := createTestWorkOrder(workOrderID, suite.propertyID, suite.tenantID, suite.userID)

	contractor := createTestContractor(suite.contractorID, suite.tenantID, suite.userID)
	
	
	req := AssignWorkOrderRequest{
		ContractorID: suite.contractorID,
		AssignedBy:   suite.userID,
		Notes:        "Assigned to available contractor",
	}

	suite.workOrderRepo.On("GetByIDWithTenant", suite.ctx, workOrderID, suite.tenantID).Return(workOrder, nil)
	suite.contractorRepo.On("GetByIDWithTenant", suite.ctx, suite.contractorID, suite.tenantID).Return(contractor, nil)
	suite.contractorRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)
	suite.workOrderRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.WorkOrder")).Return(nil)

	// Act
	result, err := suite.service.AssignWorkOrder(suite.ctx, workOrderID, &req, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), maintenanceDomain.WorkOrderStatusAssigned, result.WorkOrder.Status)
	assert.Equal(suite.T(), suite.contractorID, *result.WorkOrder.ContractorID)
	assert.Equal(suite.T(), suite.userID, *result.WorkOrder.AssignedBy)
	suite.workOrderRepo.AssertExpectations(suite.T())
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *WorkOrderServiceTestSuite) TestStartWorkOrder_Success() {
	// Arrange
	workOrderID := domain.NewID()
	workOrder := createTestWorkOrder(workOrderID, suite.propertyID, suite.tenantID, suite.userID)
	workOrder.Status = maintenanceDomain.WorkOrderStatusScheduled
	workOrder.ContractorID = &suite.contractorID

	req := StartWorkOrderRequest{
		StartedBy: suite.userID,
		Notes:     "Starting work on faucet repair",
	}

	// Create test maintenance request with scheduled status (required for StartWork)
	maintenanceRequest := &maintenanceDomain.MaintenanceRequest{
		AggregateRoot: domain.NewAggregateRoot(workOrder.MaintenanceRequestID, suite.tenantID, suite.userID),
		PropertyID:    suite.propertyID,
		Title:         "Test Request",
		Description:   "Test description",
		Category:      maintenanceDomain.MaintenanceCategoryPlumbing,
		Priority:      maintenanceDomain.MaintenancePriorityMedium,
		Status:        maintenanceDomain.MaintenanceRequestStatusScheduled,
	}

	suite.workOrderRepo.On("GetByIDWithTenant", suite.ctx, workOrderID, suite.tenantID).Return(workOrder, nil)
	suite.workOrderRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.WorkOrder")).Return(nil)
	suite.requestRepo.On("GetByIDWithTenant", suite.ctx, workOrder.MaintenanceRequestID, suite.tenantID).Return(maintenanceRequest, nil)
	suite.requestRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.MaintenanceRequest")).Return(nil)

	// Act
	result, err := suite.service.StartWorkOrder(suite.ctx, workOrderID, &req, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), maintenanceDomain.WorkOrderStatusInProgress, result.WorkOrder.Status)
	assert.NotNil(suite.T(), result.WorkOrder.ActualStartDate)
	suite.workOrderRepo.AssertExpectations(suite.T())
	suite.requestRepo.AssertExpectations(suite.T())
}

func (suite *WorkOrderServiceTestSuite) TestCompleteWorkOrder_Success() {
	// Arrange
	workOrderID := domain.NewID()
	workOrder := createTestWorkOrder(workOrderID, suite.propertyID, suite.tenantID, suite.userID)
	workOrder.Status = maintenanceDomain.WorkOrderStatusInProgress
	workOrder.ContractorID = &suite.contractorID
	workOrder.ActualStartDate = &time.Time{}

	actualCost := domain.Money{Amount: 85000, Currency: "XOF"}
	req := CompleteWorkOrderRequest{
		WorkPerformed:   "Replaced faucet washers and tightened connections",
		MaterialsUsed:   []maintenanceDomain.WorkOrderMaterial{},
		ActualCost:      &actualCost,
		CompletionNotes: "Work completed successfully",
	}

	contractor := createTestContractor(suite.contractorID, suite.tenantID, suite.userID)

	// Create test maintenance request
	maintenanceRequest := &maintenanceDomain.MaintenanceRequest{
		AggregateRoot: domain.NewAggregateRoot(workOrder.MaintenanceRequestID, suite.tenantID, suite.userID),
		PropertyID:    suite.propertyID,
		Title:         "Test Request",
		Description:   "Test description",
		Category:      maintenanceDomain.MaintenanceCategoryPlumbing,
		Priority:      maintenanceDomain.MaintenancePriorityMedium,
		Status:        maintenanceDomain.MaintenanceRequestStatusInProgress,
	}

	suite.workOrderRepo.On("GetByIDWithTenant", suite.ctx, workOrderID, suite.tenantID).Return(workOrder, nil)
	suite.contractorRepo.On("GetByIDWithTenant", suite.ctx, suite.contractorID, suite.tenantID).Return(contractor, nil)
	suite.requestRepo.On("GetByIDWithTenant", suite.ctx, workOrder.MaintenanceRequestID, suite.tenantID).Return(maintenanceRequest, nil)
	suite.contractorRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)
	suite.requestRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.MaintenanceRequest")).Return(nil)
	suite.workOrderRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.WorkOrder")).Return(nil)

	// Act
	result, err := suite.service.CompleteWorkOrder(suite.ctx, workOrderID, &req, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), maintenanceDomain.WorkOrderStatusCompleted, result.WorkOrder.Status)
	assert.NotNil(suite.T(), result.WorkOrder.ActualEndDate)
	assert.Equal(suite.T(), req.WorkPerformed, result.WorkOrder.WorkPerformed)
	assert.Equal(suite.T(), req.MaterialsUsed, result.WorkOrder.MaterialsUsed)
	assert.Equal(suite.T(), actualCost, *result.WorkOrder.ActualCost)
	suite.workOrderRepo.AssertExpectations(suite.T())
}

func (suite *WorkOrderServiceTestSuite) TestCancelWorkOrder_Success() {
	// Arrange
	workOrderID := domain.NewID()
	workOrder := createTestWorkOrder(workOrderID, suite.propertyID, suite.tenantID, suite.userID)
	workOrder.Status = maintenanceDomain.WorkOrderStatusScheduled
	workOrder.ContractorID = &suite.contractorID

	reason := "Customer cancelled request"

	contractor := createTestContractor(suite.contractorID, suite.tenantID, suite.userID)

	suite.workOrderRepo.On("GetByIDWithTenant", suite.ctx, workOrderID, suite.tenantID).Return(workOrder, nil)
	suite.contractorRepo.On("GetByIDWithTenant", suite.ctx, suite.contractorID, suite.tenantID).Return(contractor, nil)
	suite.contractorRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)
	suite.workOrderRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.WorkOrder")).Return(nil)

	// Act
	result, err := suite.service.CancelWorkOrder(suite.ctx, workOrderID, reason, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), maintenanceDomain.WorkOrderStatusCancelled, result.WorkOrder.Status)
	assert.Equal(suite.T(), reason, result.WorkOrder.CompletionNotes)
	suite.workOrderRepo.AssertExpectations(suite.T())
}

func (suite *WorkOrderServiceTestSuite) TestSetQualityRating_Success() {
	// Arrange
	workOrderID := domain.NewID()
	workOrder := createTestWorkOrder(workOrderID, suite.propertyID, suite.tenantID, suite.userID)
	workOrder.Status = maintenanceDomain.WorkOrderStatusCompleted
	workOrder.ContractorID = &suite.contractorID

	req := SetQualityRatingRequest{
		Rating: 5,
		Notes:  "Excellent work, very professional",
	}

	contractor := createTestContractor(suite.contractorID, suite.tenantID, suite.userID)

	suite.workOrderRepo.On("GetByIDWithTenant", suite.ctx, workOrderID, suite.tenantID).Return(workOrder, nil)
	suite.contractorRepo.On("GetByIDWithTenant", suite.ctx, suite.contractorID, suite.tenantID).Return(contractor, nil)
	suite.contractorRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)
	suite.workOrderRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.WorkOrder")).Return(nil)

	// Act
	result, err := suite.service.SetQualityRating(suite.ctx, workOrderID, &req, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result.WorkOrder.QualityRating)
	assert.Equal(suite.T(), req.Rating, *result.WorkOrder.QualityRating)
	assert.Equal(suite.T(), req.Notes, result.WorkOrder.QualityNotes)
	suite.workOrderRepo.AssertExpectations(suite.T())
}

func (suite *WorkOrderServiceTestSuite) TestListWorkOrders_Success() {
	// Arrange
	workOrder1 := createTestWorkOrder(domain.NewID(), suite.propertyID, suite.tenantID, suite.userID)
	workOrder2 := createTestWorkOrder(domain.NewID(), domain.NewID(), suite.tenantID, suite.userID)
	
	workOrders := []*maintenanceDomain.WorkOrder{workOrder1, workOrder2}
	offset := 0
	limit := 20

	suite.workOrderRepo.On("List", suite.ctx, suite.tenantID, offset, limit).Return(workOrders, nil)

	// Act
	result, err := suite.service.ListWorkOrders(suite.ctx, suite.tenantID, offset, limit)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result, 2)
	suite.workOrderRepo.AssertExpectations(suite.T())
}

// Helper function to create a test work order
func createTestWorkOrder(id, propertyID, tenantID, createdBy domain.ID) *maintenanceDomain.WorkOrder {
	budget := domain.Money{Amount: 100000, Currency: "XOF"}
	
	workOrder, err := maintenanceDomain.NewWorkOrder(
		domain.NewID(), // Generate a valid maintenance request ID for this test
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
	if err != nil {
		panic(err)
	}
	workOrder.ID = id
	return workOrder
}

// Helper function to create a test contractor
func createTestContractor(id, tenantID, createdBy domain.ID) *maintenanceDomain.Contractor {
	specialties := []maintenanceDomain.MaintenanceCategory{
		maintenanceDomain.MaintenanceCategoryPlumbing,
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
		CoverageAmount:     &domain.Money{Amount: 10000000, Currency: "XOF"},
		ExpiryDate:         &[]time.Time{time.Now().AddDate(0, 6, 0)}[0],
		LiabilityInsurance: true,
		WorkersComp:        true,
	}

	workingHours := maintenanceDomain.WorkingHours{
		Monday:    maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
		Tuesday:   maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
		Wednesday: maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
		Thursday:  maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
		Friday:    maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
		Saturday:  maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "09:00", EndTime: "13:00"},
		Sunday:    maintenanceDomain.DaySchedule{IsWorkingDay: false},
	}

	availability := maintenanceDomain.ContractorAvailability{
		IsActive:           true,
		WorkingHours:       workingHours,
		EmergencyAvailable: true,
		MaxConcurrentJobs:  3,
	}

	contractor, _ := maintenanceDomain.NewContractor(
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
	contractor.ID = id
	contractor.Status = maintenanceDomain.ContractorStatusActive
	return contractor
}

func TestWorkOrderServiceTestSuite(t *testing.T) {
	suite.Run(t, new(WorkOrderServiceTestSuite))
}