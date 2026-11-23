package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	sharedServices "maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// Mock repositories
type MockMaintenanceRequestRepository struct {
	mock.Mock
}

func (m *MockMaintenanceRequestRepository) Create(ctx context.Context, request *maintenanceDomain.MaintenanceRequest) error {
	args := m.Called(ctx, request)
	return args.Error(0)
}

func (m *MockMaintenanceRequestRepository) GetByID(ctx context.Context, id domain.ID) (*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) Update(ctx context.Context, request *maintenanceDomain.MaintenanceRequest) error {
	args := m.Called(ctx, request)
	return args.Error(0)
}

func (m *MockMaintenanceRequestRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockMaintenanceRequestRepository) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, propertyID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindByRequestor(ctx context.Context, requestorID, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, requestorID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindByStatus(ctx context.Context, status maintenanceDomain.MaintenanceRequestStatus, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, status, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindByCategory(ctx context.Context, category maintenanceDomain.MaintenanceCategory, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, category, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindByPriority(ctx context.Context, priority maintenanceDomain.MaintenancePriority, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, priority, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindOverdueRequests(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindEmergencyRequests(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindPendingApproval(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindUnassigned(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindInProgress(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, tenantID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) CountByStatus(ctx context.Context, status maintenanceDomain.MaintenanceRequestStatus, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, status, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) CountByCategory(ctx context.Context, category maintenanceDomain.MaintenanceCategory, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, category, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindByAssignee(ctx context.Context, assignedTo domain.ID, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, assignedTo, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, startDate, endDate, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) Search(ctx context.Context, criteria maintenanceDomain.MaintenanceRequestSearchCriteria) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, criteria)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) SearchCount(ctx context.Context, criteria maintenanceDomain.MaintenanceRequestSearchCriteria) (int64, error) {
	args := m.Called(ctx, criteria)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindPendingRequests(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindRequiringApproval(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindRequestedInRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, startDate, endDate, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindCompletedInRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, startDate, endDate, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindWarrantyClaims(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindByOriginalWorkOrder(ctx context.Context, workOrderID, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, workOrderID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindRecurringRequests(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindByParentRequest(ctx context.Context, parentRequestID, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, parentRequestID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindRequestsNeedingFeedback(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockMaintenanceRequestRepository) FindByRatingRange(ctx context.Context, minRating, maxRating int, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, minRating, maxRating, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

// Mock work order repository
type MockWorkOrderRepository struct {
	mock.Mock
}

func (m *MockWorkOrderRepository) Create(ctx context.Context, workOrder *maintenanceDomain.WorkOrder) error {
	args := m.Called(ctx, workOrder)
	return args.Error(0)
}

func (m *MockWorkOrderRepository) GetByID(ctx context.Context, id domain.ID) (*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) Update(ctx context.Context, workOrder *maintenanceDomain.WorkOrder) error {
	args := m.Called(ctx, workOrder)
	return args.Error(0)
}

func (m *MockWorkOrderRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockWorkOrderRepository) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindByMaintenanceRequest(ctx context.Context, requestID, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, requestID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, propertyID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindByContractor(ctx context.Context, contractorID, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, contractorID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindByStatus(ctx context.Context, status maintenanceDomain.WorkOrderStatus, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, status, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindByCategory(ctx context.Context, category maintenanceDomain.MaintenanceCategory, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, category, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindByPriority(ctx context.Context, priority maintenanceDomain.MaintenancePriority, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, priority, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindByType(ctx context.Context, workOrderType maintenanceDomain.WorkOrderType, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, workOrderType, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindOverdueWorkOrders(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindPendingScheduling(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindScheduledForDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, startDate, endDate, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindRecurringWorkOrders(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindByQualityRatingRange(ctx context.Context, minRating, maxRating int, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, minRating, maxRating, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, tenantID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockWorkOrderRepository) CountByStatus(ctx context.Context, status maintenanceDomain.WorkOrderStatus, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, status, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockWorkOrderRepository) CountByContractor(ctx context.Context, contractorID, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, contractorID, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockWorkOrderRepository) FindAssignedWorkOrders(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindBudgetApproved(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) Search(ctx context.Context, criteria maintenanceDomain.WorkOrderSearchCriteria) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, criteria)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindByCostRange(ctx context.Context, minCost, maxCost int64, currency string, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, minCost, maxCost, currency, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) GetByMaintenanceRequest(ctx context.Context, requestID, tenantID domain.ID) (*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, requestID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindPendingWorkOrders(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindInProgressWorkOrders(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindOnHoldWorkOrders(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindByScheduledDate(ctx context.Context, date time.Time, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, date, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindUnscheduledWorkOrders(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, startDate, endDate, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindByParentWorkOrder(ctx context.Context, parentWorkOrderID, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, parentWorkOrderID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindDueForRecurrence(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindCompletedInRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, startDate, endDate, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindRequiringQualityReview(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindByQualityRating(ctx context.Context, minRating, maxRating int, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, minRating, maxRating, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindRequiringFollowUp(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindRequiringBudgetApproval(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindExpiringWarranties(ctx context.Context, withinDays int, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, withinDays, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) FindWarrantyWork(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.WorkOrder, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.WorkOrder), args.Error(1)
}

func (m *MockWorkOrderRepository) GetNextSequenceNumber(ctx context.Context, category maintenanceDomain.MaintenanceCategory, tenantID domain.ID) (int, error) {
	args := m.Called(ctx, category, tenantID)
	return args.Int(0), args.Error(1)
}

// Test Suite
type MaintenanceRequestServiceTestSuite struct {
	suite.Suite
	service       *MaintenanceRequestService
	requestRepo   *MockMaintenanceRequestRepository
	workOrderRepo *MockWorkOrderRepository
	ctx           context.Context
	tenantID      domain.ID
	userID        domain.ID
	propertyID    domain.ID
	requestorID   domain.ID
}

func (suite *MaintenanceRequestServiceTestSuite) SetupTest() {
	suite.requestRepo = new(MockMaintenanceRequestRepository)
	suite.workOrderRepo = new(MockWorkOrderRepository)
	// Using nil for contractorRepo to avoid MockContractorRepository redeclaration conflict
	// Tests that need contractor functionality should be in contractor_service_test.go
	// Use nil for event publisher in tests to avoid panics
	suite.service = NewMaintenanceRequestService(suite.requestRepo, suite.workOrderRepo, nil, nil)
	suite.ctx = context.Background()
	suite.tenantID = domain.NewID()
	suite.userID = domain.NewID()
	suite.propertyID = domain.NewID()
	suite.requestorID = domain.NewID()
}

func (suite *MaintenanceRequestServiceTestSuite) TestCreateMaintenanceRequest_Success() {
	// Arrange
	req := CreateMaintenanceRequestRequest{
		PropertyID:    suite.propertyID,
		RequestorID:   suite.requestorID,
		RequestorType: maintenanceDomain.RequestorTypeTenant,
		ContactInfo: maintenanceDomain.RequestorContactInfo{
			Email:            "john.doe@example.com",
			Phone:            "771234567",
			PreferredContact: "email",
			AvailableFrom:    "09:00",
			AvailableTo:      "17:00",
		},
		Category:    maintenanceDomain.MaintenanceCategoryPlumbing,
		Priority:    maintenanceDomain.MaintenancePriorityMedium,
		Title:       "Leaking faucet in kitchen",
		Description: "The kitchen faucet has been leaking for 3 days",
		UrgentBy:    nil,
	}

	suite.requestRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.MaintenanceRequest")).Return(nil)
	// Note: Auto work order creation is attempted but fails to link because
	// CreateWorkOrder requires status to be assigned or approved, but new requests are submitted
	suite.workOrderRepo.On("GetNextSequenceNumber", suite.ctx, maintenanceDomain.MaintenanceCategoryPlumbing, suite.tenantID).Return(1, nil)
	suite.workOrderRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.WorkOrder")).Return(nil)

	// Act
	result, err := suite.service.CreateMaintenanceRequest(suite.ctx, &req, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), req.PropertyID, result.PropertyID)
	assert.Equal(suite.T(), req.RequestorID, result.RequestorID)
	assert.Equal(suite.T(), req.Category, result.Category)
	assert.Equal(suite.T(), req.Priority, result.Priority)
	assert.Equal(suite.T(), req.Title, result.Title)
	assert.Equal(suite.T(), req.Description, result.Description)
	assert.Equal(suite.T(), maintenanceDomain.MaintenanceRequestStatusSubmitted, result.Status)
	suite.requestRepo.AssertExpectations(suite.T())
}

// The request (and its maintenance.request.created event) is authored by the signed-in user from the
// context, falling back to the requestor — never a random id (the real-time streams match on it).
func (suite *MaintenanceRequestServiceTestSuite) TestCreateMaintenanceRequest_AuthoredByTheSignedInUser() {
	newReq := func() *CreateMaintenanceRequestRequest {
		return &CreateMaintenanceRequestRequest{
			PropertyID: suite.propertyID, RequestorID: suite.requestorID, RequestorType: maintenanceDomain.RequestorTypeTenant,
			ContactInfo: maintenanceDomain.RequestorContactInfo{Email: "r@example.com", PreferredContact: "email"},
			Category:    maintenanceDomain.MaintenanceCategoryPlumbing, Priority: maintenanceDomain.MaintenancePriorityMedium,
			Title: "Leaking tap", Description: "Drips",
		}
	}
	var authors []domain.ID
	suite.requestRepo.On("Create", mock.Anything, mock.MatchedBy(func(r *maintenanceDomain.MaintenanceRequest) bool {
		authors = append(authors, r.CreatedBy)
		return true
	})).Return(nil)
	suite.workOrderRepo.On("GetNextSequenceNumber", mock.Anything, mock.Anything, suite.tenantID).Return(1, nil)
	suite.workOrderRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.WorkOrder")).Return(nil)

	signedIn := database.ContextWithUserID(suite.ctx, suite.userID.String())
	_, err := suite.service.CreateMaintenanceRequest(signedIn, newReq(), suite.tenantID)
	suite.Require().NoError(err)
	_, err = suite.service.CreateMaintenanceRequest(suite.ctx, newReq(), suite.tenantID)
	suite.Require().NoError(err)

	suite.Require().Len(authors, 2)
	suite.Equal(suite.userID, authors[0], "the signed-in user authors the request")
	suite.Equal(suite.requestorID, authors[1], "without a signed-in user, the requestor")
}

func (suite *MaintenanceRequestServiceTestSuite) TestCreateMaintenanceRequest_Emergency() {
	// Arrange
	urgentBy := time.Now().AddDate(0, 0, 1) // 24 hours
	req := CreateMaintenanceRequestRequest{
		PropertyID:    suite.propertyID,
		RequestorID:   suite.requestorID,
		RequestorType: maintenanceDomain.RequestorTypeTenant,
		ContactInfo: maintenanceDomain.RequestorContactInfo{
			Email:            "john.doe@example.com",
			Phone:            "771234567",
			PreferredContact: maintenanceDomain.ContactMethodPhone,
			AvailableFrom:    "00:00",
			AvailableTo:      "23:59",
		},
		Category:    maintenanceDomain.MaintenanceCategoryPlumbing,
		Priority:    maintenanceDomain.MaintenancePriorityEmergency,
		Title:       "Burst pipe flooding apartment",
		Description: "Main water pipe has burst and is flooding the apartment",
		UrgentBy:    &urgentBy,
	}

	suite.requestRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.MaintenanceRequest")).Return(nil)
	// Emergency requests don't require approval, so auto work order creation is attempted
	// Setup mocks for work order creation (even though linking to request will fail)
	suite.workOrderRepo.On("GetNextSequenceNumber", suite.ctx, maintenanceDomain.MaintenanceCategoryPlumbing, suite.tenantID).Return(1, nil)
	suite.workOrderRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.WorkOrder")).Return(nil)

	// Act
	result, err := suite.service.CreateMaintenanceRequest(suite.ctx, &req, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), req.PropertyID, result.PropertyID)
	assert.Equal(suite.T(), req.RequestorID, result.RequestorID)
	assert.True(suite.T(), result.IsEmergency())
	assert.Equal(suite.T(), maintenanceDomain.MaintenancePriorityEmergency, result.Priority)
	assert.NotNil(suite.T(), result.UrgentBy)
	assert.Equal(suite.T(), maintenanceDomain.MaintenanceRequestStatusSubmitted, result.Status)
	suite.requestRepo.AssertExpectations(suite.T())
}

func (suite *MaintenanceRequestServiceTestSuite) TestGetMaintenanceRequest_Success() {
	// Arrange
	requestID := domain.NewID()
	request := createTestMaintenanceRequest(requestID, suite.propertyID, suite.requestorID, suite.tenantID, suite.userID)

	suite.requestRepo.On("GetByIDWithTenant", suite.ctx, requestID, suite.tenantID).Return(request, nil)

	// Act
	result, err := suite.service.GetMaintenanceRequest(suite.ctx, requestID, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), requestID, result.ID)
	suite.requestRepo.AssertExpectations(suite.T())
}

func (suite *MaintenanceRequestServiceTestSuite) TestGetMaintenanceRequest_NotFound() {
	// Arrange
	requestID := domain.NewID()
	suite.requestRepo.On("GetByIDWithTenant", suite.ctx, requestID, suite.tenantID).Return(nil, domain.ErrNotFound)

	// Act
	result, err := suite.service.GetMaintenanceRequest(suite.ctx, requestID, suite.tenantID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), ErrMaintenanceRequestNotFound, err)
	suite.requestRepo.AssertExpectations(suite.T())
}

func (suite *MaintenanceRequestServiceTestSuite) TestApproveMaintenanceRequest_Success() {
	// Arrange
	requestID := domain.NewID()
	request := createTestMaintenanceRequest(requestID, suite.propertyID, suite.requestorID, suite.tenantID, suite.userID)
	// Set request to reviewing status so it can be approved
	request.Status = maintenanceDomain.MaintenanceRequestStatusReviewing

	estimatedCost := domain.Money{Amount: 75000, Currency: "XOF"}
	req := ApproveMaintenanceRequestRequest{
		ApprovedBy:    suite.userID,
		Notes:         "Approved for repair",
		EstimatedCost: &estimatedCost,
	}

	suite.requestRepo.On("GetByIDWithTenant", suite.ctx, requestID, suite.tenantID).Return(request, nil)
	suite.requestRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.MaintenanceRequest")).Return(nil)

	// Act
	result, err := suite.service.ApproveMaintenanceRequest(suite.ctx, requestID, &req, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), maintenanceDomain.MaintenanceRequestStatusApproved, result.Status)
	assert.NotNil(suite.T(), result.ApprovedBy)
	assert.Equal(suite.T(), req.ApprovedBy, *result.ApprovedBy)
	assert.Equal(suite.T(), &estimatedCost, result.EstimatedCost)
	suite.requestRepo.AssertExpectations(suite.T())
}

func (suite *MaintenanceRequestServiceTestSuite) TestRejectMaintenanceRequest_Success() {
	// Arrange
	requestID := domain.NewID()
	request := createTestMaintenanceRequest(requestID, suite.propertyID, suite.requestorID, suite.tenantID, suite.userID)

	req := RejectMaintenanceRequestRequest{
		RejectedBy: suite.userID,
		Reason:     "Request is not valid - no maintenance needed",
	}

	suite.requestRepo.On("GetByIDWithTenant", suite.ctx, requestID, suite.tenantID).Return(request, nil)
	suite.requestRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.MaintenanceRequest")).Return(nil)

	// Act
	result, err := suite.service.RejectMaintenanceRequest(suite.ctx, requestID, &req, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), maintenanceDomain.MaintenanceRequestStatusRejected, result.Status)
	suite.requestRepo.AssertExpectations(suite.T())
}

func (suite *MaintenanceRequestServiceTestSuite) TestAssignMaintenanceRequest_Success() {
	// Arrange
	requestID := domain.NewID()
	request := createTestMaintenanceRequest(requestID, suite.propertyID, suite.requestorID, suite.tenantID, suite.userID)

	// Approve the request first
	request.Status = maintenanceDomain.MaintenanceRequestStatusApproved
	request.InitialAssessment = &maintenanceDomain.InitialAssessment{
		AssessedBy:        suite.userID,
		AssessedAt:        time.Now(),
		Severity:          maintenanceDomain.SeverityMedium,
		UrgencyLevel:      maintenanceDomain.UrgencyLevelMedium,
		EstimatedDuration: 4.0,
		Notes:             "Approved for repair",
	}

	assigneeID := domain.NewID()
	req := AssignMaintenanceRequestRequest{
		AssignedTo:      assigneeID,
		AssignedBy:      suite.userID,
		Notes:           "Assigned to contractor",
		CreateWorkOrder: true,
	}

	suite.requestRepo.On("GetByIDWithTenant", suite.ctx, requestID, suite.tenantID).Return(request, nil)
	suite.requestRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.MaintenanceRequest")).Return(nil)
	// Mock work order creation
	suite.workOrderRepo.On("GetNextSequenceNumber", suite.ctx, request.Category, suite.tenantID).Return(1, nil)
	suite.workOrderRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.WorkOrder")).Return(nil)

	// Act
	result, err := suite.service.AssignMaintenanceRequest(suite.ctx, requestID, &req, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	// When CreateWorkOrder is true, the status becomes "scheduled" after work order creation
	assert.Equal(suite.T(), maintenanceDomain.MaintenanceRequestStatusScheduled, result.Status)
	assert.Equal(suite.T(), assigneeID, *result.AssignedTo)
	suite.requestRepo.AssertExpectations(suite.T())
	suite.workOrderRepo.AssertExpectations(suite.T())
}

func (suite *MaintenanceRequestServiceTestSuite) TestCompleteMaintenanceRequest_Success() {
	// Arrange
	requestID := domain.NewID()
	request := createTestMaintenanceRequest(requestID, suite.propertyID, suite.requestorID, suite.tenantID, suite.userID)

	// Set request as in progress
	request.Status = maintenanceDomain.MaintenanceRequestStatusInProgress
	assignedTo := domain.NewID()
	request.AssignedTo = &assignedTo

	actualCost := domain.Money{Amount: 85000, Currency: "XOF"}
	req := CompleteMaintenanceRequestRequest{
		CompletionNotes: "Repair completed successfully",
		ActualCost:      &actualCost,
	}

	suite.requestRepo.On("GetByIDWithTenant", suite.ctx, requestID, suite.tenantID).Return(request, nil)
	suite.requestRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.MaintenanceRequest")).Return(nil)

	// Act
	result, err := suite.service.CompleteMaintenanceRequest(suite.ctx, requestID, &req, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), maintenanceDomain.MaintenanceRequestStatusCompleted, result.Status)
	assert.NotNil(suite.T(), result.CompletedAt)
	assert.Equal(suite.T(), actualCost, *result.ActualCost)
	suite.requestRepo.AssertExpectations(suite.T())
}

func (suite *MaintenanceRequestServiceTestSuite) TestListMaintenanceRequests_Success() {
	// Arrange
	request1 := createTestMaintenanceRequest(domain.NewID(), suite.propertyID, suite.requestorID, suite.tenantID, suite.userID)
	request2 := createTestMaintenanceRequest(domain.NewID(), domain.NewID(), suite.requestorID, suite.tenantID, suite.userID)

	requests := []*maintenanceDomain.MaintenanceRequest{request1, request2}
	offset := 0
	limit := 20

	suite.requestRepo.On("List", suite.ctx, suite.tenantID, offset, limit).Return(requests, nil)

	// Act
	result, err := suite.service.ListMaintenanceRequests(suite.ctx, suite.tenantID, offset, limit)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result, 2)
	suite.requestRepo.AssertExpectations(suite.T())
}

// Helper function to create a test maintenance request
func createTestMaintenanceRequest(id, propertyID, requestorID, tenantID, createdBy domain.ID) *maintenanceDomain.MaintenanceRequest {
	contactInfo := maintenanceDomain.RequestorContactInfo{
		Email:            "john.doe@example.com",
		Phone:            "771234567",
		PreferredContact: maintenanceDomain.ContactMethodEmail,
		AvailableFrom:    "09:00",
		AvailableTo:      "17:00",
	}

	request, _ := maintenanceDomain.NewMaintenanceRequest(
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
	request.ID = id
	return request
}

// ============================================================================
// Config-driven GetAvailableTransitions tests
// ============================================================================

// stubWorkflowDefRepo is a minimal in-memory WorkflowDefinitionRepository used
// in unit tests so we can avoid real database connections.
type stubWorkflowDefRepo struct {
	def *domain.WorkflowDefinition
	err error
}

func (r *stubWorkflowDefRepo) GetByWorkflowType(_ context.Context, _ string) (*domain.WorkflowDefinition, error) {
	return r.def, r.err
}

func (r *stubWorkflowDefRepo) List(_ context.Context) ([]domain.WorkflowDefinition, error) {
	if r.def != nil {
		return []domain.WorkflowDefinition{*r.def}, nil
	}
	return nil, r.err
}

func (r *stubWorkflowDefRepo) GetByID(_ context.Context, _ domain.ID) (*domain.WorkflowDefinition, error) {
	return r.def, r.err
}
func (r *stubWorkflowDefRepo) ListAll(_ context.Context) ([]domain.WorkflowDefinition, error) {
	if r.def != nil {
		return []domain.WorkflowDefinition{*r.def}, nil
	}
	return nil, r.err
}
func (r *stubWorkflowDefRepo) Create(_ context.Context, _ *domain.WorkflowDefinition) error {
	return nil
}
func (r *stubWorkflowDefRepo) Update(_ context.Context, _ *domain.WorkflowDefinition) error {
	return nil
}

// stubRegulatoryProfileRepo satisfies domain.RegulatoryProfileRepository with no-ops.
type stubRegulatoryProfileRepo struct{}

func (r *stubRegulatoryProfileRepo) GetByID(_ context.Context, _ string) (*domain.RegulatoryProfile, error) {
	return nil, nil
}

func (r *stubRegulatoryProfileRepo) GetByCountry(_ context.Context, _ string) (*domain.RegulatoryProfile, error) {
	return nil, nil
}

func (r *stubRegulatoryProfileRepo) List(_ context.Context) ([]domain.RegulatoryProfile, error) {
	return nil, nil
}

func (r *stubRegulatoryProfileRepo) Create(_ context.Context, _ *domain.RegulatoryProfile) error {
	return nil
}
func (r *stubRegulatoryProfileRepo) Update(_ context.Context, _ *domain.RegulatoryProfile) error {
	return nil
}
func (r *stubRegulatoryProfileRepo) GetMostSpecificByCountry(_ context.Context, _ string) (*domain.RegulatoryProfile, error) {
	return nil, nil
}

// buildFullWorkflowDef builds the maintenance_request workflow definition
// with all optional stages enabled (mirrors the DB seed in 20260321000002).
func buildFullWorkflowDef() *domain.WorkflowDefinition {
	return &domain.WorkflowDefinition{
		WorkflowType: "maintenance_request",
		Name:         "Maintenance Request",
		Module:       "maintenance",
		Version:      1,
		IsActive:     true,
		Stages: []domain.StageConfig{
			{ID: "submitted", Required: true, Label: "maintenance.status.submitted"},
			{ID: "reviewing", Required: false, Label: "maintenance.status.reviewing"},
			{ID: "assessing", Required: false, Label: "maintenance.status.assessing"},
			{ID: "approved", Required: false, Label: "maintenance.status.approved"},
			{ID: "assigned", Required: false, Label: "maintenance.status.assigned"},
			{ID: "scheduled", Required: false, Label: "maintenance.status.scheduled"},
			{ID: "in_progress", Required: true, Label: "maintenance.status.in_progress"},
			{ID: "completed", Required: true, Label: "maintenance.status.completed"},
			{ID: "closed", Required: true, Label: "maintenance.status.closed"},
		},
		UniversalTransitions: []string{"rejected", "cancelled", "on_hold"},
		TerminalStates:       []string{"closed", "cancelled"},
		SuspendableStates:    []string{"on_hold"},
	}
}

// newWorkflowServiceWithDef builds a WorkflowConfigService backed by a stub repo that
// returns the given definition. Pass nil to simulate a repo error.
func newWorkflowServiceWithDef(def *domain.WorkflowDefinition) *sharedServices.WorkflowConfigService {
	var repoErr error
	if def == nil {
		repoErr = errors.New("workflow not found")
	}
	return sharedServices.NewWorkflowConfigService(
		&stubWorkflowDefRepo{def: def, err: repoErr},
		&stubRegulatoryProfileRepo{},
		nil, // no tenant-level overrides
	)
}

// TestMaintenanceService_GetAvailableTransitions_ConfigDriven verifies that when all
// workflow stages are enabled (default), the config-driven path produces the same
// transitions as the hardcoded switch.
func TestMaintenanceService_GetAvailableTransitions_ConfigDriven(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	svc := NewMaintenanceRequestService(nil, nil, nil, nil).
		WithWorkflowConfigService(newWorkflowServiceWithDef(buildFullWorkflowDef()))

	cases := []struct {
		status   maintenanceDomain.MaintenanceRequestStatus
		wantSome []TransitionAction // actions that MUST be present
		wantNone []TransitionAction // actions that must NOT be present
	}{
		{
			status:   maintenanceDomain.MaintenanceRequestStatusSubmitted,
			wantSome: []TransitionAction{TransitionActionStartReview, TransitionActionReject, TransitionActionCancel, TransitionActionPutOnHold},
		},
		{
			status:   maintenanceDomain.MaintenanceRequestStatusReviewing,
			wantSome: []TransitionAction{TransitionActionStartAssessment, TransitionActionReject, TransitionActionCancel, TransitionActionPutOnHold},
		},
		{
			status:   maintenanceDomain.MaintenanceRequestStatusAssessing,
			wantSome: []TransitionAction{TransitionActionApprove, TransitionActionReject, TransitionActionCancel, TransitionActionPutOnHold},
		},
		{
			status:   maintenanceDomain.MaintenanceRequestStatusApproved,
			wantSome: []TransitionAction{TransitionActionAssign, TransitionActionReject, TransitionActionCancel, TransitionActionPutOnHold},
		},
		{
			status:   maintenanceDomain.MaintenanceRequestStatusAssigned,
			wantSome: []TransitionAction{TransitionActionSchedule, TransitionActionReject, TransitionActionCancel, TransitionActionPutOnHold},
		},
		{
			status:   maintenanceDomain.MaintenanceRequestStatusInProgress,
			wantSome: []TransitionAction{TransitionActionComplete, TransitionActionReject, TransitionActionCancel, TransitionActionPutOnHold},
		},
		{
			// on_hold is a special case — only resume + cancel
			status:   maintenanceDomain.MaintenanceRequestStatusOnHold,
			wantSome: []TransitionAction{TransitionActionResume, TransitionActionCancel},
			wantNone: []TransitionAction{TransitionActionPutOnHold, TransitionActionReject},
		},
		{
			// completed leads to follow_up loop only
			status:   maintenanceDomain.MaintenanceRequestStatusCompleted,
			wantSome: []TransitionAction{TransitionActionRequireFollowUp},
			wantNone: []TransitionAction{TransitionActionCancel, TransitionActionReject},
		},
		{
			// follow_up is a loop — start_work or complete
			status:   maintenanceDomain.MaintenanceRequestStatusFollowUp,
			wantSome: []TransitionAction{TransitionActionStartWork, TransitionActionComplete},
			wantNone: []TransitionAction{TransitionActionCancel},
		},
	}

	for _, tc := range cases {
		t.Run(string(tc.status), func(t *testing.T) {
			got := svc.GetAvailableTransitions(ctx, tc.status, tenantID)
			for _, want := range tc.wantSome {
				assert.Contains(t, got, want, "expected action %s to be in transitions for status %s", want, tc.status)
			}
			for _, notWant := range tc.wantNone {
				assert.NotContains(t, got, notWant, "action %s should NOT be in transitions for status %s", notWant, tc.status)
			}
		})
	}
}

// TestMaintenanceService_GetAvailableTransitions_StagesDisabled verifies that when a
// tenant disables the "reviewing" and "assessing" stages, the forward transition from
// "submitted" skips directly to "approved".
func TestMaintenanceService_GetAvailableTransitions_StagesDisabled(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	def := buildFullWorkflowDef()

	// Build a WorkflowConfigService whose TenantWorkflowSettingsProvider returns overrides
	// that disable "reviewing" and "assessing".
	overrides := &domain.TenantWorkflowOverrides{
		EnabledStages: map[string]bool{
			"reviewing": false,
			"assessing": false,
		},
	}
	stubProvider := &stubTenantProvider{overrides: overrides}
	wfSvc := sharedServices.NewWorkflowConfigService(
		&stubWorkflowDefRepo{def: def},
		&stubRegulatoryProfileRepo{},
		stubProvider,
	)

	svc := NewMaintenanceRequestService(nil, nil, nil, nil).
		WithWorkflowConfigService(wfSvc)

	transitions := svc.GetAvailableTransitions(ctx, maintenanceDomain.MaintenanceRequestStatusSubmitted, tenantID)

	// With reviewing and assessing disabled, the next active stage after "submitted" is "approved".
	assert.Contains(t, transitions, TransitionActionApprove, "submitted should forward to approve when reviewing+assessing disabled")
	assert.NotContains(t, transitions, TransitionActionStartReview, "start_review should not be available when reviewing stage disabled")
	assert.NotContains(t, transitions, TransitionActionStartAssessment, "start_assessment should not be available when assessing stage disabled")
	// Universal transitions still present
	assert.Contains(t, transitions, TransitionActionReject)
	assert.Contains(t, transitions, TransitionActionCancel)
	assert.Contains(t, transitions, TransitionActionPutOnHold)
}

// stubTenantProvider implements services.TenantWorkflowSettingsProvider for tests.
type stubTenantProvider struct {
	overrides *domain.TenantWorkflowOverrides
}

func (p *stubTenantProvider) GetCountry(_ context.Context, _ domain.ID) (string, error) {
	return "", nil
}

func (p *stubTenantProvider) GetWorkflowOverrides(_ context.Context, _ domain.ID, _ string) (*domain.TenantWorkflowOverrides, error) {
	return p.overrides, nil
}

func (p *stubTenantProvider) SaveWorkflowOverrides(_ context.Context, _ domain.ID, _ string, _ *domain.TenantWorkflowOverrides) error {
	return nil
}

// TestMaintenanceService_GetAvailableTransitions_NilWorkflowService verifies that when no
// WorkflowConfigService is configured, the method falls back to the hardcoded switch and
// returns the same transitions as the legacy implementation.
func TestMaintenanceService_GetAvailableTransitions_NilWorkflowService(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	svc := NewMaintenanceRequestService(nil, nil, nil, nil)
	// workflowService is nil — fallback path must be used.

	// Spot-check a few statuses against the known hardcoded expected values.
	cases := []struct {
		status   maintenanceDomain.MaintenanceRequestStatus
		expected []TransitionAction
	}{
		{
			maintenanceDomain.MaintenanceRequestStatusSubmitted,
			[]TransitionAction{
				TransitionActionStartReview,
				TransitionActionStartAssessment,
				TransitionActionApprove,
				TransitionActionReject,
				TransitionActionPutOnHold,
				TransitionActionCancel,
			},
		},
		{
			maintenanceDomain.MaintenanceRequestStatusOnHold,
			[]TransitionAction{TransitionActionResume, TransitionActionCancel},
		},
		{
			maintenanceDomain.MaintenanceRequestStatusCompleted,
			[]TransitionAction{TransitionActionRequireFollowUp},
		},
	}

	for _, tc := range cases {
		t.Run(string(tc.status), func(t *testing.T) {
			got := svc.GetAvailableTransitions(ctx, tc.status, tenantID)
			assert.ElementsMatch(t, tc.expected, got,
				"fallback transitions for %s should match hardcoded expectations", tc.status)
		})
	}
}

// TestMaintenanceService_TransitionPreValidation verifies that TransitionMaintenanceRequest
// rejects an action that is not in the available transitions list for the current status.
func TestMaintenanceService_TransitionPreValidation(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	requestRepo := new(MockMaintenanceRequestRepository)

	// Build a request that is in "completed" status.
	propertyID := domain.NewID()
	requestorID := domain.NewID()
	requestID := domain.NewID()
	request := createTestMaintenanceRequest(requestID, propertyID, requestorID, tenantID, userID)
	request.Status = maintenanceDomain.MaintenanceRequestStatusCompleted

	requestRepo.On("GetByIDWithTenant", ctx, requestID, tenantID).Return(request, nil)

	svc := NewMaintenanceRequestService(requestRepo, nil, nil, nil)
	// No workflowService — uses hardcoded fallback. From "completed", only "require_follow_up"
	// is allowed.

	// Attempt to cancel a completed request — this is not in the allowed set.
	req := &TransitionMaintenanceRequestRequest{
		Action: TransitionActionCancel,
		Reason: "trying to cancel completed request",
	}
	_, err := svc.TransitionMaintenanceRequest(ctx, requestID, req, userID, tenantID)

	assert.Error(t, err, "cancelling a completed request should be rejected")
	assert.ErrorIs(t, err, ErrInvalidMaintenanceRequestTransition,
		"error should wrap ErrInvalidMaintenanceRequestTransition")

	requestRepo.AssertExpectations(t)
}

func TestMaintenanceRequestServiceTestSuite(t *testing.T) {
	suite.Run(t, new(MaintenanceRequestServiceTestSuite))
}

// Config schema & versioning Phase 2 — interface stubs (unused by this test).
func (*stubRegulatoryProfileRepo) ListVersions(_ context.Context, _ string) ([]domain.RegulatoryProfileVersion, error) {
	return nil, nil
}
func (*stubRegulatoryProfileRepo) Rollback(_ context.Context, _ string, _ int, _ *domain.ID, _ string) (*domain.RegulatoryProfile, error) {
	return nil, nil
}
