package integration_tests

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	// maintenanceDomain "maagi/internal/modules/maintenance/domain"
	// maintenanceServices "maagi/internal/modules/maintenance/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	propertyServices "maagi/internal/modules/property/application/services"
	userDomain "maagi/internal/modules/user/domain"
	userServices "maagi/internal/modules/user/application/services"
	"maagi/internal/shared/domain"
)

// IntegrationTestSuite holds the test dependencies
type AuditLoggingIntegrationTestSuite struct {
	userActivityService *userServices.UserActivityService
	propertyService     *propertyServices.AuditedPropertyService
	paymentService      *financialServices.AuditedPaymentService
	invoiceService      *financialServices.AuditedInvoiceService
	// maintenanceService  *maintenanceServices.AuditedMaintenanceRequestService
	// workOrderService    *maintenanceServices.AuditedWorkOrderService
	
	// Test data
	tenantID domain.ID
	userID   domain.ID
}

func setupAuditLoggingIntegrationTest(t *testing.T) *AuditLoggingIntegrationTestSuite {
	// Note: In a real integration test, these would be connected to actual databases
	// TODO: Re-enable when all repository mocks are properly implemented
	t.Skip("Integration tests temporarily disabled - need complete repository mock implementations")

	return &AuditLoggingIntegrationTestSuite{
		tenantID: domain.NewID(),
		userID:   domain.NewID(),
	}
}

func TestAuditLogging_PropertyLifecycleIntegration(t *testing.T) {
	suite := setupAuditLoggingIntegrationTest(t)
	ctx := context.Background()
	
	// Test 1: Create a property
	t.Run("Create Property", func(t *testing.T) {
		createReq := propertyServices.CreatePropertyRequest{
			Title:        "Integration Test Property",
			Description:  "A property for integration testing",
			PropertyType: propertyDomain.PropertyTypeResidential,
			Address: domain.Address{
				Street:     "123 Integration St",
				City:       "Test City",
				PostalCode: "12345",
				Country:    "Test Country",
			},
			City:    "Test City",
			OwnerID: domain.NewID(),
		}
		
		response, err := suite.propertyService.CreateProperty(ctx, createReq, suite.userID, suite.tenantID)
		require.NoError(t, err)
		require.NotNil(t, response)
		require.NotNil(t, response.Property)
		
		// Verify audit trail was created
		activities, err := suite.userActivityService.GetUserActivities(ctx, suite.userID, suite.tenantID, 10, 0)
		require.NoError(t, err)
		assert.Len(t, activities, 1)
		
		activity := activities[0]
		assert.Equal(t, "create_property", activity.Action)
		assert.Equal(t, userDomain.ActivityCategoryProperty, activity.Category)
		assert.Equal(t, userDomain.ActivitySeverityInfo, activity.Severity)
		assert.True(t, activity.IsCompleted())
		assert.Contains(t, activity.Tags, "property")
		assert.Contains(t, activity.Tags, "create")
	})
	
	// Test 2: Update the property
	t.Run("Update Property", func(t *testing.T) {
		// First, get a property to update
		propertiesResp, err := suite.propertyService.ListProperties(ctx, suite.tenantID, 10, 0, nil, nil, nil)
		require.NoError(t, err)
		require.Len(t, propertiesResp.Properties, 1)

		propertyID := propertiesResp.Properties[0].ID
		newTitle := "Updated Integration Test Property"
		updateReq := propertyServices.UpdatePropertyRequest{
			Title: &newTitle,
		}
		
		response, err := suite.propertyService.UpdateProperty(ctx, propertyID, updateReq, suite.userID, suite.tenantID)
		require.NoError(t, err)
		require.NotNil(t, response)
		
		// Verify audit trail was updated
		activities, err := suite.userActivityService.GetUserActivities(ctx, suite.userID, suite.tenantID, 10, 0)
		require.NoError(t, err)
		assert.Len(t, activities, 2) // Create + Update
		
		// Check the latest activity (update)
		updateActivity := activities[0] // Should be sorted by most recent
		assert.Equal(t, "update_property", updateActivity.Action)
		assert.Equal(t, userDomain.ActivityCategoryProperty, updateActivity.Category)
		assert.True(t, updateActivity.IsCompleted())
		assert.Len(t, updateActivity.Changes, 1) // Title change
		assert.Equal(t, "title", updateActivity.Changes[0].Field)
	})
	
	// Test 3: Transfer ownership
	t.Run("Transfer Property Ownership", func(t *testing.T) {
		propertiesResp, err := suite.propertyService.ListProperties(ctx, suite.tenantID, 10, 0, nil, nil, nil)
		require.NoError(t, err)
		require.Len(t, propertiesResp.Properties, 1)

		propertyID := propertiesResp.Properties[0].ID
		newOwnerID := domain.NewID()
		reason := "Sale to new owner"
		
		response, err := suite.propertyService.TransferOwnership(ctx, propertyID, newOwnerID, reason, suite.userID, suite.tenantID)
		require.NoError(t, err)
		require.NotNil(t, response)
		
		// Verify audit trail includes ownership transfer
		activities, err := suite.userActivityService.GetUserActivities(ctx, suite.userID, suite.tenantID, 10, 0)
		require.NoError(t, err)
		assert.Len(t, activities, 3) // Create + Update + Transfer
		
		transferActivity := activities[0] // Most recent
		assert.Equal(t, "transfer_property_ownership", transferActivity.Action)
		assert.Equal(t, userDomain.ActivitySeverityWarning, transferActivity.Severity) // High severity for ownership changes
		assert.Contains(t, transferActivity.ComplianceFlags, "ownership_change")
		assert.Len(t, transferActivity.Changes, 1) // Owner change
		assert.Equal(t, "owner_id", transferActivity.Changes[0].Field)
	})
}

func TestAuditLogging_FinancialWorkflowIntegration(t *testing.T) {
	suite := setupAuditLoggingIntegrationTest(t)
	ctx := context.Background()
	
	clientID := domain.NewID()
	
	// Test 1: Create an invoice
	t.Run("Create Invoice", func(t *testing.T) {
		dueDate := time.Now().Add(30 * 24 * time.Hour)
		createReq := financialServices.CreateInvoiceRequest{
			ClientID:    clientID,
			ClientName:  "Test Client",
			ClientEmail: "client@example.com",
			Title:       "Integration test invoice",
			Description: "Integration test invoice",
			Currency:    "USD",
			DueDate:     &dueDate,
			Type:        "rental",
		}
		
		response, err := suite.invoiceService.CreateInvoice(ctx, createReq, suite.tenantID, suite.userID)
		require.NoError(t, err)
		require.NotNil(t, response)
		
		// Verify audit trail
		activities, err := suite.userActivityService.GetUserActivities(ctx, suite.userID, suite.tenantID, 10, 0)
		require.NoError(t, err)
		assert.Len(t, activities, 1)
		
		activity := activities[0]
		assert.Equal(t, "create_invoice", activity.Action)
		assert.Equal(t, userDomain.ActivityCategoryFinancial, activity.Category)
		assert.Contains(t, activity.ComplianceFlags, "invoice_created")
	})
	
	// Test 2: Process payment for invoice
	t.Run("Process Payment", func(t *testing.T) {
		// First create an invoice to pay
		invoices, _, err := suite.invoiceService.ListInvoices(ctx, suite.tenantID, financialServices.InvoiceFilter{}, 10, 0)
		require.NoError(t, err)
		require.Len(t, invoices, 1)
		
		invoiceID := invoices[0].ID
		
		paymentReq := financialServices.InitiatePaymentRequest{
			Amount:        domain.Money{Amount: 1000, Currency: "USD"},
			Description:   "Payment for invoice",
			PaymentMethod: financialDomain.PaymentMethodCard,
			Provider:      "stripe",
			PaymentType:   financialDomain.PaymentTypeRent,
			Payer: financialDomain.PayerInfo{
				Email: "test@example.com",
				Phone: "1234567890",
			},
			InvoiceID: &invoiceID,
		}
		
		response, err := suite.paymentService.InitiatePayment(ctx, paymentReq, suite.tenantID, suite.userID)
		require.NoError(t, err)
		require.NotNil(t, response)
		
		// Verify audit trail includes payment
		activities, err := suite.userActivityService.GetUserActivities(ctx, suite.userID, suite.tenantID, 10, 0)
		require.NoError(t, err)
		assert.Len(t, activities, 2) // Invoice + Payment
		
		paymentActivity := activities[0] // Most recent
		assert.Equal(t, "initiate_payment", paymentActivity.Action)
		assert.Equal(t, userDomain.ActivityCategoryFinancial, paymentActivity.Category)
		assert.Contains(t, paymentActivity.ComplianceFlags, "payment_initiated")
	})
}

// TestAuditLogging_MaintenanceWorkflowIntegration is currently disabled due to maintenance services refactoring
/*func TestAuditLogging_MaintenanceWorkflowIntegration(t *testing.T) {
	suite := setupAuditLoggingIntegrationTest(t)
	ctx := context.Background()

	propertyID := domain.NewID()
	
	// Test 1: Create maintenance request
	t.Run("Create Maintenance Request", func(t *testing.T) {
		createReq := &maintenanceServices.CreateMaintenanceRequestRequest{
			PropertyID:      propertyID,
			Category:        maintenanceDomain.CategoryPlumbing,
			Priority:        maintenanceDomain.PriorityHigh,
			Title:           "Leaky faucet repair",
			Description:     "Kitchen faucet is leaking badly",
			TenantReported:  true,
			CreatedBy:       suite.userID,
		}
		
		response, err := suite.maintenanceService.CreateMaintenanceRequest(ctx, createReq, suite.tenantID)
		require.NoError(t, err)
		require.NotNil(t, response)
		
		// Verify audit trail
		activities, err := suite.userActivityService.GetUserActivities(ctx, suite.userID, suite.tenantID, 10, 0)
		require.NoError(t, err)
		assert.Len(t, activities, 1)
		
		activity := activities[0]
		assert.Equal(t, "create_maintenance_request", activity.Action)
		assert.Equal(t, userDomain.ActivityCategoryMaintenance, activity.Category)
		assert.Equal(t, userDomain.ActivitySeverityWarning, activity.Severity) // High priority = warning
		assert.Contains(t, activity.ComplianceFlags, "maintenance_request_created")
	})
	
	// Test 2: Create and complete work order
	t.Run("Complete Work Order Workflow", func(t *testing.T) {
		// Create work order
		createReq := &maintenanceServices.CreateWorkOrderRequest{
			PropertyID:        propertyID,
			Title:            "Repair leaky faucet",
			Description:      "Replace faucet gaskets and tighten connections",
			Priority:         maintenanceDomain.PriorityHigh,
			EstimatedCost:    150.0,
			EstimatedDuration: 2 * time.Hour,
			CreatedBy:        suite.userID,
		}
		
		workOrderResponse, err := suite.workOrderService.CreateWorkOrder(ctx, createReq, suite.tenantID)
		require.NoError(t, err)
		require.NotNil(t, workOrderResponse)
		
		workOrderID := workOrderResponse.WorkOrder.ID
		
		// Complete the work order
		completeReq := &maintenanceServices.CompleteWorkOrderRequest{
			CompletedBy:      suite.userID,
			CompletionNotes:  "Successfully replaced gaskets and stopped leak",
			ActualCost:       125.0, // Under budget
			WorkDescription:  "Replaced kitchen faucet gaskets",
		}
		
		_, err = suite.workOrderService.CompleteWorkOrder(ctx, workOrderID, completeReq, suite.tenantID)
		require.NoError(t, err)
		
		// Verify comprehensive audit trail
		activities, err := suite.userActivityService.GetUserActivities(ctx, suite.userID, suite.tenantID, 10, 0)
		require.NoError(t, err)
		assert.Len(t, activities, 3) // Maintenance request + Work order create + Work order complete
		
		completeActivity := activities[0] // Most recent
		assert.Equal(t, "complete_work_order", completeActivity.Action)
		assert.Equal(t, userDomain.ActivityCategoryMaintenance, completeActivity.Category)
		assert.Contains(t, completeActivity.ComplianceFlags, "work_order_completed")
		assert.Contains(t, completeActivity.ComplianceFlags, "maintenance_work_performed")
		
		// Verify field changes tracked actual vs estimated cost
		assert.Len(t, completeActivity.Changes, 2) // Status + actual cost
		actualCostChange := findFieldChange(completeActivity.Changes, "actual_cost")
		assert.NotNil(t, actualCostChange)
		assert.Equal(t, "125.000000", actualCostChange.NewValue)
	})
}*/

func TestAuditLogging_SecurityAndCompliance(t *testing.T) {
	suite := setupAuditLoggingIntegrationTest(t)
	ctx := context.Background()

	// Test 1: Emergency maintenance triggers security flags
	// Temporarily disabled due to maintenance services refactoring
	/*t.Run("Emergency Maintenance Security Flags", func(t *testing.T) {
		createReq := &maintenanceServices.CreateMaintenanceRequestRequest{
			PropertyID:      domain.NewID(),
			Category:        maintenanceDomain.CategoryEmergency,
			Priority:        maintenanceDomain.PriorityEmergency,
			Title:           "Gas leak emergency",
			Description:     "Detected gas leak in basement",
			TenantReported:  true,
			CreatedBy:       suite.userID,
		}

		response, err := suite.maintenanceService.CreateMaintenanceRequest(ctx, createReq, suite.tenantID)
		require.NoError(t, err)
		require.NotNil(t, response)

		// Verify security flags are added for emergency requests
		activities, err := suite.userActivityService.GetUserActivities(ctx, suite.userID, suite.tenantID, 10, 0)
		require.NoError(t, err)
		assert.Len(t, activities, 1)

		activity := activities[0]
		assert.Equal(t, userDomain.ActivitySeverityCritical, activity.Severity)
		assert.Contains(t, activity.Tags, "maintenance")
		// In a real implementation, emergency requests would trigger additional security flags
	})*/

	// Test 2: High-value transactions trigger compliance flags
	t.Run("High Value Payment Compliance", func(t *testing.T) {
		paymentReq := financialServices.InitiatePaymentRequest{
			Amount:        domain.Money{Amount: 10000, Currency: "USD"}, // High value
			Description:   "Large payment transaction",
			PaymentMethod: financialDomain.PaymentMethodBankTransfer,
			Provider:      "bank",
			PaymentType:   financialDomain.PaymentTypeRent,
			Payer: financialDomain.PayerInfo{
				Email: "highvalue@example.com",
				Phone: "1234567890",
			},
		}
		
		response, err := suite.paymentService.InitiatePayment(ctx, paymentReq, suite.tenantID, suite.userID)
		require.NoError(t, err)
		require.NotNil(t, response)
		
		// Verify audit trail
		activities, err := suite.userActivityService.GetUserActivities(ctx, suite.userID, suite.tenantID, 10, 0)
		require.NoError(t, err)
		assert.Len(t, activities, 1)
		
		activity := activities[0]
		assert.Equal(t, "initiate_payment", activity.Action)
		assert.Equal(t, userDomain.ActivityCategoryFinancial, activity.Category)
		
		// In a real implementation, high-value payments would trigger additional compliance flags
		assert.Contains(t, activity.ComplianceFlags, "payment_initiated")
	})
	
	// Test 3: Audit trail search and analytics
	t.Run("Audit Analytics", func(t *testing.T) {
		// Get analytics for the user
		analytics, err := suite.userActivityService.GetUserAnalytics(ctx, suite.userID, suite.tenantID, time.Now().Add(-24*time.Hour))
		require.NoError(t, err)
		require.NotNil(t, analytics)
		
		// Verify analytics structure
		assert.Contains(t, analytics, "summary")
		assert.Contains(t, analytics, "behavior")
		assert.Contains(t, analytics, "trends")
		
		// Get security analytics
		securityAnalytics, err := suite.userActivityService.GetSecurityAnalytics(ctx, suite.tenantID, time.Now().Add(-24*time.Hour))
		require.NoError(t, err)
		require.NotNil(t, securityAnalytics)
	})
}

// Helper function to find a field change by field name
func findFieldChange(changes []userDomain.FieldChange, fieldName string) *userDomain.FieldChange {
	for _, change := range changes {
		if change.Field == fieldName {
			return &change
		}
	}
	return nil
}

// Mock implementations for testing (in practice, these would be actual database repositories)

type mockUserActivityRepository struct{}

func (m *mockUserActivityRepository) Create(ctx context.Context, activity *userDomain.UserActivity) error {
	return nil
}

func (m *mockUserActivityRepository) Update(ctx context.Context, activity *userDomain.UserActivity) error {
	return nil
}

func (m *mockUserActivityRepository) GetByID(ctx context.Context, id, tenantID domain.ID) (*userDomain.UserActivity, error) {
	return userDomain.NewUserActivity(
		domain.NewID(),
		tenantID,
		"test_action",
		"test_resource",
		userDomain.ActivityCategorySystem,
		userDomain.ActivitySeverityInfo,
	), nil
}

func (m *mockUserActivityRepository) GetByUserID(ctx context.Context, userID, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	return []*userDomain.UserActivity{}, nil
}

func (m *mockUserActivityRepository) GetActivitiesByFilters(ctx context.Context, filters userDomain.ActivityFilters, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	return []*userDomain.UserActivity{}, nil
}

func (m *mockUserActivityRepository) GetHighRiskActivities(ctx context.Context, tenantID domain.ID, minRiskScore float64, limit, offset int) ([]*userDomain.UserActivity, error) {
	return []*userDomain.UserActivity{}, nil
}

func (m *mockUserActivityRepository) GetSuspiciousActivities(ctx context.Context, tenantID domain.ID, since time.Time) ([]*userDomain.UserActivity, error) {
	return []*userDomain.UserActivity{}, nil
}

func (m *mockUserActivityRepository) GetAuditTrail(ctx context.Context, resourceType, resourceID string, tenantID domain.ID) ([]*userDomain.UserActivity, error) {
	return []*userDomain.UserActivity{}, nil
}

func (m *mockUserActivityRepository) GetActivitySummary(ctx context.Context, userID, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	return map[string]interface{}{"total": 0}, nil
}

func (m *mockUserActivityRepository) GetUserBehaviorAnalytics(ctx context.Context, userID, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	return map[string]interface{}{"patterns": []string{}}, nil
}

func (m *mockUserActivityRepository) GetUserActivityTrends(ctx context.Context, userID, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	return map[string]interface{}{"trends": []string{}}, nil
}

func (m *mockUserActivityRepository) GetSecurityAnalytics(ctx context.Context, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	return map[string]interface{}{"security_events": 0}, nil
}

func (m *mockUserActivityRepository) GetPerformanceMetrics(ctx context.Context, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	return map[string]interface{}{"performance": "good"}, nil
}

func (m *mockUserActivityRepository) BulkCreate(ctx context.Context, activities []*userDomain.UserActivity) error {
	return nil
}

func (m *mockUserActivityRepository) SearchActivities(ctx context.Context, query string, tenantID domain.ID, filters map[string]interface{}, limit, offset int) ([]*userDomain.UserActivity, error) {
	return []*userDomain.UserActivity{}, nil
}

func (m *mockUserActivityRepository) GetTopActions(ctx context.Context, tenantID domain.ID, period time.Time, limit int) ([]userDomain.ActionCount, error) {
	return []userDomain.ActionCount{}, nil
}

func (m *mockUserActivityRepository) GetTopResources(ctx context.Context, tenantID domain.ID, period time.Time, limit int) ([]userDomain.ResourceCount, error) {
	return []userDomain.ResourceCount{}, nil
}

func (m *mockUserActivityRepository) DeleteOldActivities(ctx context.Context, tenantID domain.ID, cutoffDate time.Time) (int64, error) {
	return 0, nil
}

func (m *mockUserActivityRepository) GetComplianceReport(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) ([]*userDomain.UserActivity, error) {
	return []*userDomain.UserActivity{}, nil
}

func (m *mockUserActivityRepository) ArchiveActivities(ctx context.Context, activityIDs []domain.ID, tenantID domain.ID) error {
	return nil
}

// Additional mock implementations would be needed for other repositories...
// This is abbreviated for brevity

type mockPropertyRepository struct{}
type mockPaymentRepository struct{}
type mockInvoiceRepository struct{}
type mockMaintenanceRequestRepository struct{}
type mockWorkOrderRepository struct{}
type mockContractorRepository struct{}
type mockPaymentWorkflowRepository struct{}
type mockEventBus struct{}
type mockLogger struct{}