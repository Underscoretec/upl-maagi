package integration_tests

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	maintenanceRepos "maagi/internal/modules/maintenance/infrastructure/repositories"
	maintenanceServices "maagi/internal/modules/maintenance/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/events"
)

// CrossModuleIntegrationTestSuite tests integration between maintenance and other modules
type CrossModuleIntegrationTestSuite struct {
	suite.Suite
	maintenanceRepos.IntegrationTestSuite
	maintenanceRequestService *maintenanceServices.MaintenanceRequestService
	workOrderService          *maintenanceServices.WorkOrderService
	contractorService         *maintenanceServices.ContractorService
	maintenanceRequestRepo    maintenanceDomain.MaintenanceRequestRepository
	workOrderRepo             maintenanceDomain.WorkOrderRepository
	contractorRepo            maintenanceDomain.ContractorRepository
	pool                      *pgxpool.Pool
}

func (suite *CrossModuleIntegrationTestSuite) SetupSuite() {
	suite.IntegrationTestSuite.SetupSuite(suite.T())

	// The maintenance repositories are pgx-backed; open a pilot pgx pool over the
	// clone DSN.
	pool, err := database.NewPilotPgxPool(context.Background(), suite.TestDB.DSN)
	require.NoError(suite.T(), err, "open pilot pgx pool over clone DSN")
	suite.pool = pool

	// Initialize repositories
	suite.maintenanceRequestRepo = maintenanceRepos.NewMaintenanceRequestRepository(pool)
	suite.workOrderRepo = maintenanceRepos.NewWorkOrderRepository(pool)
	suite.contractorRepo = maintenanceRepos.NewContractorRepository(pool)

	// Initialize event publisher backed by an in-memory bus (a bare
	// &EventPublisherService{} has a nil eventBus and panics on publish).
	eventPublisher := events.NewEventPublisherService(events.NewInMemoryEventBus(nil), nil)

	// Initialize services with correct constructors
	suite.maintenanceRequestService = maintenanceServices.NewMaintenanceRequestService(
		suite.maintenanceRequestRepo,
		suite.workOrderRepo,
		suite.contractorRepo,
		eventPublisher,
	)

	suite.workOrderService = maintenanceServices.NewWorkOrderService(
		suite.workOrderRepo,
		suite.maintenanceRequestRepo,
		suite.contractorRepo,
		eventPublisher,
		nil, // kpiTracker not needed for integration tests
	)

	suite.contractorService = maintenanceServices.NewContractorService(
		suite.contractorRepo,
		suite.workOrderRepo,
		eventPublisher,
		nil, // vendorRepo not needed for maintenance integration tests
	)
}

func (suite *CrossModuleIntegrationTestSuite) TearDownSuite() {
	if suite.pool != nil {
		suite.pool.Close()
	}
	suite.IntegrationTestSuite.TearDownSuite(suite.T())
}

func (suite *CrossModuleIntegrationTestSuite) SetupTest() {
	suite.IntegrationTestSuite.SetupTest(suite.T())
}

func (suite *CrossModuleIntegrationTestSuite) TestCompleteMaintenanceWorkflow() {
	// This test simulates a complete maintenance workflow:
	// 1. Create a maintenance request (tenant reports issue)
	// 2. Create and register a contractor
	// 3. Approve the maintenance request
	// 4. Create a work order for the request
	// 5. Assign work order to contractor
	// 6. Start work order
	// 7. Complete work order
	// 8. Complete maintenance request
	// 9. Rate the contractor's work

	// Step 1: Create maintenance request (simulating tenant reporting leak)
	createReq := maintenanceServices.CreateMaintenanceRequestRequest{
		PropertyID:    suite.PropertyID,
		RequestorID:   suite.UserID,
		RequestorType: maintenanceDomain.RequestorTypeTenant,
		ContactInfo: maintenanceDomain.RequestorContactInfo{
			Email:             "tenant@example.com",
			Phone:             "771234567",
			PreferredContact:  "email",
			AvailableFrom: "09:00",
			AvailableTo:   "17:00",
		},
		Category:    maintenanceDomain.MaintenanceCategoryPlumbing,
		Priority:    maintenanceDomain.MaintenancePriorityMedium,
		Title:       "Kitchen faucet leaking",
		Description: "The kitchen faucet has been leaking for 3 days, water pooling on counter",
		// IsEmergency field not available - emergency is determined by priority
	}

	requestResult, err := suite.maintenanceRequestService.CreateMaintenanceRequest(suite.Ctx, &createReq, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), requestResult)
	assert.Equal(suite.T(), maintenanceDomain.MaintenanceRequestStatusSubmitted, requestResult.Status)

	maintenanceRequestID := requestResult.ID

	// Step 2: Create and register contractor
	contractorReq := maintenanceServices.CreateContractorRequest{
		CompanyName: "Best Plumbing Services",
		ContactName: "Moussa Diop",
		Email:       "contact@bestplumbing.sn",
		Phone:       "772345678",
		BusinessType: maintenanceDomain.BusinessTypeCorporation,
		Address: &maintenanceDomain.ContractorAddress{
			Street:  "15 Avenue Cheikh Anta Diop",
			City:    "Dakar",
			Country: "Senegal",
		},
		Specialties: []maintenanceDomain.MaintenanceCategory{
			maintenanceDomain.MaintenanceCategoryPlumbing,
			maintenanceDomain.MaintenanceCategoryHVAC,
		},
		InsuranceInfo: &maintenanceDomain.ContractorInsurance{
			HasInsurance:       true,
			Provider:           "CNAAS",
			PolicyNumber:       "INS-2023-789",
			CoverageAmount:     &domain.Money{Amount: 50000000, Currency: "XOF"}, // 50M XOF
			LiabilityInsurance: true,
			WorkersComp:        true,
		},
		AvailabilitySchedule: &maintenanceDomain.ContractorAvailability{
			IsActive: true,
			WorkingHours: maintenanceDomain.WorkingHours{
				Monday:    maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
				Tuesday:   maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
				Wednesday: maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
				Thursday:  maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
				Friday:    maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
				Saturday:  maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "09:00", EndTime: "13:00"},
				Sunday:    maintenanceDomain.DaySchedule{IsWorkingDay: false},
			},
			EmergencyAvailable: true,
			MaxConcurrentJobs:  5,
		},
	}

	contractorResult, err := suite.contractorService.CreateContractor(suite.Ctx, &contractorReq, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), contractorResult)

	contractorID := contractorResult.Contractor.ID

	// Activate contractor
	_, err = suite.contractorService.ActivateContractor(suite.Ctx, contractorID, suite.TenantID)
	assert.NoError(suite.T(), err)

	// Step 3: Approve maintenance request (property manager approves)
	estimatedCost := domain.Money{Amount: 75000, Currency: "XOF"}

	approveReq := maintenanceServices.ApproveMaintenanceRequestRequest{
		ApprovedBy:    suite.UserID,
		Notes:         "Approved - faucet needs repair to prevent water damage",
		EstimatedCost: &estimatedCost,
	}

	// Domain requires submitted -> reviewing before approval.
	_, err = suite.maintenanceRequestService.TransitionMaintenanceRequest(suite.Ctx, maintenanceRequestID,
		&maintenanceServices.TransitionMaintenanceRequestRequest{Action: maintenanceServices.TransitionActionStartReview},
		suite.UserID, suite.TenantID)
	assert.NoError(suite.T(), err)

	approvedResult, err := suite.maintenanceRequestService.ApproveMaintenanceRequest(suite.Ctx, maintenanceRequestID, &approveReq, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), maintenanceDomain.MaintenanceRequestStatusApproved, approvedResult.Status)

	// Step 4: Create work order for the approved request
	workOrderBudget := domain.Money{Amount: 80000, Currency: "XOF"}

	workOrderReq := maintenanceServices.CreateWorkOrderRequest{
		MaintenanceRequestID: &maintenanceRequestID,
		PropertyID:          suite.PropertyID,
		Category:            maintenanceDomain.MaintenanceCategoryPlumbing,
		Priority:            maintenanceDomain.MaintenancePriorityMedium,
		Type:                maintenanceDomain.WorkOrderTypeReactive,
		Title:               "Fix kitchen faucet leak",
		Description:         "Replace faucet washers, check connections, and test for leaks",
		EstimatedCost:       workOrderBudget,
	}

	workOrderResult, err := suite.workOrderService.CreateWorkOrder(suite.Ctx, &workOrderReq, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), workOrderResult)

	workOrderID := workOrderResult.WorkOrder.ID

	// Step 5: Assign work order to contractor

	assignReq := maintenanceServices.AssignWorkOrderRequest{
		ContractorID: contractorID,
		AssignedBy:   suite.UserID,
		Notes:        "Assigned to Best Plumbing - available and qualified",
	}

	assignedResult, err := suite.workOrderService.AssignWorkOrder(suite.Ctx, workOrderID, &assignReq, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), maintenanceDomain.WorkOrderStatusAssigned, assignedResult.WorkOrder.Status)

	// Creating the work order above already linked it to the request and moved
	// the request to "scheduled" (MaintenanceRequest.CreateWorkOrder). A request
	// in that state is no longer independently assignable; it advances to
	// in-progress when the work order is started (Step 6).
	linkedRequest, err := suite.maintenanceRequestService.GetMaintenanceRequest(suite.Ctx, maintenanceRequestID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), maintenanceDomain.MaintenanceRequestStatusScheduled, linkedRequest.Status)

	// Step 6: Start work order (contractor begins work)
	startReq := maintenanceServices.StartWorkOrderRequest{
		StartedBy: suite.UserID,
		Notes:     "Contractor arrived on time and began diagnosing the leak",
	}

	startedResult, err := suite.workOrderService.StartWorkOrder(suite.Ctx, workOrderID, &startReq, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), maintenanceDomain.WorkOrderStatusInProgress, startedResult.WorkOrder.Status)

	// Step 7: Complete work order
	actualCost := domain.Money{Amount: 72000, Currency: "XOF"} // Under budget!

	completeWorkOrderReq := maintenanceServices.CompleteWorkOrderRequest{
		WorkPerformed: "Replaced worn faucet washers and O-rings. Tightened connections. Tested extensively - no leaks detected.",
		MaterialsUsed: []maintenanceDomain.WorkOrderMaterial{
			{
				Name:      "Faucet washers",
				Quantity:  2,
				Unit:      "pieces",
				UnitCost:  domain.Money{Amount: 5000, Currency: "XOF"},
				TotalCost: domain.Money{Amount: 10000, Currency: "XOF"},
			},
			{
				Name:      "O-rings",
				Quantity:  3,
				Unit:      "pieces", 
				UnitCost:  domain.Money{Amount: 2000, Currency: "XOF"},
				TotalCost: domain.Money{Amount: 6000, Currency: "XOF"},
			},
		},
		ActualCost: &actualCost,
	}

	completedWorkOrderResult, err := suite.workOrderService.CompleteWorkOrder(suite.Ctx, workOrderID, &completeWorkOrderReq, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), maintenanceDomain.WorkOrderStatusCompleted, completedWorkOrderResult.WorkOrder.Status)

	// Step 8: Completing the work order cascades to the linked maintenance request
	// (WorkOrderService.completeRelatedMaintenanceRequest copies the work order's
	// completion notes and actual cost), so the request is already completed here —
	// a separate completion call would be invalid.
	completedRequestResult, err := suite.maintenanceRequestService.GetMaintenanceRequest(suite.Ctx, maintenanceRequestID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), maintenanceDomain.MaintenanceRequestStatusCompleted, completedRequestResult.Status)

	// Step 9: Rate the contractor's work
	qualityRatingReq := maintenanceServices.SetQualityRatingRequest{
		Rating: 5,
		Notes:  "Excellent work! Professional, on time, and fixed the issue completely. Highly recommend.",
	}

	ratedResult, err := suite.workOrderService.SetQualityRating(suite.Ctx, workOrderID, &qualityRatingReq, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), ratedResult.WorkOrder.QualityRating)
	assert.Equal(suite.T(), 5, *ratedResult.WorkOrder.QualityRating)

	// Verify the complete workflow results
	finalRequest, err := suite.maintenanceRequestService.GetMaintenanceRequest(suite.Ctx, maintenanceRequestID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), maintenanceDomain.MaintenanceRequestStatusCompleted, finalRequest.Status)
	assert.NotNil(suite.T(), finalRequest.CompletedAt)
	assert.Equal(suite.T(), actualCost, *finalRequest.ActualCost)

	finalWorkOrder, err := suite.workOrderService.GetWorkOrder(suite.Ctx, workOrderID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), maintenanceDomain.WorkOrderStatusCompleted, finalWorkOrder.WorkOrder.Status)
	assert.NotNil(suite.T(), finalWorkOrder.WorkOrder.ActualEndDate)
	assert.Equal(suite.T(), 5, *finalWorkOrder.WorkOrder.QualityRating)

	// Test querying capabilities
	
	// Find completed requests
	completedRequests, err := suite.maintenanceRequestRepo.FindByStatus(suite.Ctx, maintenanceDomain.MaintenanceRequestStatusCompleted, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), completedRequests, 1)

	// Find completed work orders
	completedWorkOrders, err := suite.workOrderRepo.FindByStatus(suite.Ctx, maintenanceDomain.WorkOrderStatusCompleted, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), completedWorkOrders, 1)

	// Find work orders by contractor
	contractorWorkOrders, err := suite.workOrderRepo.FindByContractor(suite.Ctx, contractorID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), contractorWorkOrders, 1)

	// Find requests by property
	propertyRequests, err := suite.maintenanceRequestRepo.FindByProperty(suite.Ctx, suite.PropertyID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), propertyRequests, 1)
}

func (suite *CrossModuleIntegrationTestSuite) TestEmergencyMaintenanceWorkflow() {
	// Test emergency maintenance workflow with priority handling

	// Step 1: Create emergency maintenance request (burst pipe)
	urgentBy := time.Now().AddDate(0, 0, 1) // 24 hours

	createReq := maintenanceServices.CreateMaintenanceRequestRequest{
		PropertyID:    suite.PropertyID,
		RequestorID:   suite.UserID,
		RequestorType: maintenanceDomain.RequestorTypeTenant,
		ContactInfo: maintenanceDomain.RequestorContactInfo{
			Email:             "emergency@example.com",
			Phone:             "773456789",
			PreferredContact:  "phone",
			AvailableFrom:     "00:00",
			AvailableTo:       "23:59",
		},
		Category:    maintenanceDomain.MaintenanceCategoryPlumbing,
		Priority:    maintenanceDomain.MaintenancePriorityEmergency,
		Title:       "EMERGENCY: Burst pipe flooding apartment",
		Description: "Main water pipe has burst in the bathroom. Water is flooding the apartment and potentially affecting neighboring units.",
		UrgentBy:    &urgentBy,
	}

	requestResult, err := suite.maintenanceRequestService.CreateMaintenanceRequest(suite.Ctx, &createReq, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), requestResult.IsEmergency())
	assert.Equal(suite.T(), maintenanceDomain.MaintenancePriorityEmergency, requestResult.Priority)

	maintenanceRequestID := requestResult.ID

	// Step 2: Auto-approve emergency request (would typically be automated)
	estimatedCost := domain.Money{Amount: 200000, Currency: "XOF"} // Higher cost for emergency

	approveReq := maintenanceServices.ApproveMaintenanceRequestRequest{
		ApprovedBy:    suite.UserID,
		Notes:         "EMERGENCY AUTO-APPROVED - immediate repair required to prevent property damage",
		EstimatedCost: &estimatedCost,
	}

	// Domain requires submitted -> reviewing before approval.
	_, err = suite.maintenanceRequestService.TransitionMaintenanceRequest(suite.Ctx, maintenanceRequestID,
		&maintenanceServices.TransitionMaintenanceRequestRequest{Action: maintenanceServices.TransitionActionStartReview},
		suite.UserID, suite.TenantID)
	assert.NoError(suite.T(), err)

	_, err = suite.maintenanceRequestService.ApproveMaintenanceRequest(suite.Ctx, maintenanceRequestID, &approveReq, suite.TenantID)
	assert.NoError(suite.T(), err)

	// Step 3: Create emergency contractor with 24/7 availability
	emergencyContractorReq := maintenanceServices.CreateContractorRequest{
		CompanyName:  "24/7 Emergency Plumbing",
		ContactName:  "Emergency Coordinator",
		Email:        "emergency@24hplumbing.sn",
		Phone:        "776543210",
		BusinessType: maintenanceDomain.BusinessTypeIndividual,
		Address: &maintenanceDomain.ContractorAddress{
			Street:  "Emergency Response Center",
			City:    "Dakar",
			Country: "Senegal",
		},
		Specialties: []maintenanceDomain.MaintenanceCategory{
			maintenanceDomain.MaintenanceCategoryPlumbing,
		},
		InsuranceInfo: &maintenanceDomain.ContractorInsurance{
			HasInsurance:       true,
			Provider:           "Emergency Coverage Inc",
			PolicyNumber:       "EMG-2023-999",
			CoverageAmount:     &domain.Money{Amount: 100000000, Currency: "XOF"}, // 100M XOF
			ExpiryDate:         &[]time.Time{time.Now().AddDate(1, 0, 0)}[0],
			LiabilityInsurance: true,
			WorkersComp:        true,
		},
		// Flat field is what CreateContractor persists to the emergency_available
		// column (FindContractorsForEmergency filters on it).
		EmergencyAvailable: true,
		AvailabilitySchedule: &maintenanceDomain.ContractorAvailability{
			IsActive: true,
			WorkingHours: maintenanceDomain.WorkingHours{
				Monday:    maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "00:00", EndTime: "23:59"},
				Tuesday:   maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "00:00", EndTime: "23:59"},
				Wednesday: maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "00:00", EndTime: "23:59"},
				Thursday:  maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "00:00", EndTime: "23:59"},
				Friday:    maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "00:00", EndTime: "23:59"},
				Saturday:  maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "00:00", EndTime: "23:59"},
				Sunday:    maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "00:00", EndTime: "23:59"},
			},
			EmergencyAvailable: true,
			MaxConcurrentJobs:  10,
		},
	}

	contractorResult, err := suite.contractorService.CreateContractor(suite.Ctx, &emergencyContractorReq, suite.TenantID)
	assert.NoError(suite.T(), err)

	contractorID := contractorResult.Contractor.ID

	// Activate emergency contractor
	_, err = suite.contractorService.ActivateContractor(suite.Ctx, contractorID, suite.TenantID)
	assert.NoError(suite.T(), err)

	// Step 4: Test finding emergency contractors
	availableContractors, err := suite.contractorService.FindContractorsForEmergency(suite.Ctx, maintenanceDomain.MaintenanceCategoryPlumbing, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), availableContractors, 1)
	assert.True(suite.T(), availableContractors[0].AvailableForEmergency)

	// Step 5: Create emergency work order with immediate scheduling
	workOrderBudget := domain.Money{Amount: 250000, Currency: "XOF"}

	workOrderReq := maintenanceServices.CreateWorkOrderRequest{
		MaintenanceRequestID: &maintenanceRequestID,
		PropertyID:          suite.PropertyID,
		Category:            maintenanceDomain.MaintenanceCategoryPlumbing,
		Priority:            maintenanceDomain.MaintenancePriorityEmergency,
		Type:                maintenanceDomain.WorkOrderTypeEmergency,
		Title:               "EMERGENCY: Fix burst pipe",
		Description:         "Stop water leak immediately, repair burst pipe, and assess damage",
		EstimatedCost:       workOrderBudget,
	}

	workOrderResult, err := suite.workOrderService.CreateWorkOrder(suite.Ctx, &workOrderReq, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), maintenanceDomain.WorkOrderTypeEmergency, workOrderResult.WorkOrder.Type)

	workOrderID := workOrderResult.WorkOrder.ID

	// Step 6: Immediate assignment and start
	assignReq := maintenanceServices.AssignWorkOrderRequest{
		ContractorID: contractorID,
		AssignedBy:   suite.UserID,
		Notes:        "EMERGENCY DISPATCH - contractor en route",
	}

	_, err = suite.workOrderService.AssignWorkOrder(suite.Ctx, workOrderID, &assignReq, suite.TenantID)
	assert.NoError(suite.T(), err)

	// Test that emergency requests can be found
	emergencyRequests, err := suite.maintenanceRequestRepo.FindEmergencyRequests(suite.Ctx, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), emergencyRequests, 1)
	assert.True(suite.T(), emergencyRequests[0].IsEmergency())
}

func (suite *CrossModuleIntegrationTestSuite) TestPreventiveMaintenanceWorkflow() {
	// Test preventive maintenance workflow

	// Step 1: Create contractor specialized in HVAC maintenance
	contractorReq := maintenanceServices.CreateContractorRequest{
		CompanyName: "Climate Control Specialists",
		ContactName: "HVAC Specialist",
		Email:       "service@climatecontrol.sn",
		Phone:       "775432108",
		Address:     &maintenanceDomain.ContractorAddress{
			Street:  "Industrial Zone",
			City:    "Dakar",
			Country: "Senegal",
		},
		BusinessType: maintenanceDomain.BusinessTypeCorporation,
		Specialties: []maintenanceDomain.MaintenanceCategory{
			maintenanceDomain.MaintenanceCategoryHVAC,
			maintenanceDomain.MaintenanceCategoryElectrical,
		},
		Certifications: []maintenanceDomain.Certification{
			{
				Name:                "HVAC Technician Certification",
				IssuingBody:         "International HVAC Association",
				CertificationNumber: "HVAC-2023-456",
				IssueDate:           time.Now().AddDate(-1, 0, 0),
				ExpiryDate:          &[]time.Time{time.Now().AddDate(2, 0, 0)}[0],
			},
		},
		InsuranceInfo: &maintenanceDomain.ContractorInsurance{
			HasInsurance:       true,
			Provider:           "Professional Liability Insurance",
			PolicyNumber:       "PLI-2023-456",
			CoverageAmount:     &domain.Money{Amount: 25000000, Currency: "XOF"},
			ExpiryDate:         &[]time.Time{time.Now().AddDate(0, 6, 0)}[0],
			LiabilityInsurance: true,
			WorkersComp:        false,
		},
		AvailabilitySchedule: &maintenanceDomain.ContractorAvailability{
			IsActive:          true,
			EmergencyAvailable: true,
			MaxConcurrentJobs:  3,
			CurrentWorkload:    0,
			WorkingHours: maintenanceDomain.WorkingHours{
				Monday:    maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "07:00", EndTime: "16:00"},
				Tuesday:   maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "07:00", EndTime: "16:00"},
				Wednesday: maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "07:00", EndTime: "16:00"},
				Thursday:  maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "07:00", EndTime: "16:00"},
				Friday:    maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "07:00", EndTime: "16:00"},
				Saturday:  maintenanceDomain.DaySchedule{IsWorkingDay: false},
				Sunday:    maintenanceDomain.DaySchedule{IsWorkingDay: false},
			},
		},
	}

	contractorResult, err := suite.contractorService.CreateContractor(suite.Ctx, &contractorReq, suite.TenantID)
	assert.NoError(suite.T(), err)

	contractorID := contractorResult.Contractor.ID

	// Activate contractor
	_, err = suite.contractorService.ActivateContractor(suite.Ctx, contractorID, suite.TenantID)
	assert.NoError(suite.T(), err)

	// Step 2: Create preventive maintenance work order (no maintenance request needed)
	budget := domain.Money{Amount: 150000, Currency: "XOF"}
	scheduledStart := time.Now().AddDate(0, 0, 14) // ~2 weeks from now
	// The specialist works weekdays only; roll forward to the next weekday so the
	// work order can be scheduled (ScheduleWorkOrder checks contractor availability).
	for scheduledStart.Weekday() == time.Saturday || scheduledStart.Weekday() == time.Sunday {
		scheduledStart = scheduledStart.AddDate(0, 0, 1)
	}
	scheduledEnd := scheduledStart.AddDate(0, 0, 1) // 1 day work

	workOrderReq := maintenanceServices.CreateWorkOrderRequest{
		MaintenanceRequestID: nil, // Preventive maintenance has no associated request
		PropertyID:          suite.PropertyID,
		Category:            maintenanceDomain.MaintenanceCategoryHVAC,
		Priority:            maintenanceDomain.MaintenancePriorityLow,
		Type:                maintenanceDomain.WorkOrderTypePreventive,
		Title:               "Quarterly HVAC Maintenance",
		Description:         "Quarterly preventive maintenance: filter replacement, coil cleaning, system inspection, and performance testing",
		EstimatedCost:       budget,
	}

	workOrderResult, err := suite.workOrderService.CreateWorkOrder(suite.Ctx, &workOrderReq, suite.TenantID)
	assert.NoError(suite.T(), err)
	// WorkOrder.MaintenanceRequestID is a value type; preventive work orders have none.
	assert.True(suite.T(), workOrderResult.WorkOrder.MaintenanceRequestID.IsEmpty())
	assert.Equal(suite.T(), maintenanceDomain.WorkOrderTypePreventive, workOrderResult.WorkOrder.Type)
	// A freshly created work order is pending until scheduled.
	assert.Equal(suite.T(), maintenanceDomain.WorkOrderStatusPending, workOrderResult.WorkOrder.Status)

	workOrderID := workOrderResult.WorkOrder.ID

	// Step 3: Assign to specialized contractor
	assignReq := maintenanceServices.AssignWorkOrderRequest{
		ContractorID: contractorID,
		AssignedBy:   suite.UserID,
		Notes:        "Assigned to Climate Control Specialists for quarterly maintenance",
	}

	_, err = suite.workOrderService.AssignWorkOrder(suite.Ctx, workOrderID, &assignReq, suite.TenantID)
	assert.NoError(suite.T(), err)

	// Step 4: Schedule the preventive work for the planned window so it surfaces
	// in the scheduled-date-range query below.
	scheduleReq := maintenanceServices.ScheduleWorkOrderRequest{
		ScheduledStartDate: scheduledStart,
		ScheduledEndDate:   scheduledEnd,
		Notes:              "Scheduled quarterly HVAC maintenance window",
	}
	scheduledResult, err := suite.workOrderService.ScheduleWorkOrder(suite.Ctx, workOrderID, &scheduleReq, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), maintenanceDomain.WorkOrderStatusScheduled, scheduledResult.WorkOrder.Status)

	// Test finding preventive work orders
	preventiveWorkOrders, err := suite.workOrderRepo.FindByType(suite.Ctx, maintenanceDomain.WorkOrderTypePreventive, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), preventiveWorkOrders, 1)

	// Test finding work orders by date range
	rangeStart := scheduledStart.AddDate(0, 0, -1)
	rangeEnd := scheduledEnd.AddDate(0, 0, 1)
	scheduledWorkOrders, err := suite.workOrderRepo.FindScheduledForDateRange(suite.Ctx, rangeStart, rangeEnd, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), scheduledWorkOrders, 1)

	// Test contractor specialties search
	hvacContractors, err := suite.contractorRepo.FindBySpecialty(suite.Ctx, maintenanceDomain.MaintenanceCategoryHVAC, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), hvacContractors, 1)
	assert.Contains(suite.T(), hvacContractors[0].Specialties, maintenanceDomain.MaintenanceCategoryHVAC)
}

func TestCrossModuleIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(CrossModuleIntegrationTestSuite))
}
