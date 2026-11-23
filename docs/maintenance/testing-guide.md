# Maintenance Module Testing Guide

## Overview

This guide covers the comprehensive testing strategy for the Maintenance Module, including unit tests, integration tests, and end-to-end tests.

## Testing Philosophy

- **Test-Driven Development (TDD)**: Write tests before implementation
- **Comprehensive Coverage**: Aim for >90% code coverage
- **Fast Feedback**: Unit tests should run in milliseconds
- **Realistic Integration**: Use real databases for integration tests
- **Automated Testing**: All tests run in CI/CD pipeline

## Testing Structure

```
tests/
├── unit/                    # Unit tests
│   ├── domain/             # Domain model tests
│   ├── services/           # Service layer tests
│   └── handlers/           # Handler tests
├── integration/            # Integration tests
│   ├── repositories/       # Database integration tests
│   ├── services/           # Service integration tests
│   └── api/               # API integration tests
├── e2e/                   # End-to-end tests
│   ├── scenarios/         # User journey tests
│   └── performance/       # Load and performance tests
└── fixtures/              # Test data and helpers
    ├── data/              # Static test data
    └── factories/         # Test data factories
```

## Unit Testing

### Domain Model Testing

#### Testing Entities

```go
// Test file: tests/unit/domain/maintenance_request_test.go
package domain_test

import (
    "testing"
    "time"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    
    "maagi/internal/modules/maintenance/domain"
    sharedDomain "maagi/internal/shared/domain"
)

func TestMaintenanceRequest_NewMaintenanceRequest(t *testing.T) {
    tests := []struct {
        name        string
        title       string
        description string
        category    domain.MaintenanceCategory
        priority    domain.MaintenancePriority
        propertyID  sharedDomain.ID
        requestedBy sharedDomain.ID
        tenantID    sharedDomain.ID
        wantErr     bool
    }{
        {
            name:        "valid_maintenance_request",
            title:       "Leaking faucet",
            description: "Kitchen faucet is dripping",
            category:    domain.MaintenanceCategoryPlumbing,
            priority:    domain.MaintenancePriorityMedium,
            propertyID:  sharedDomain.NewID(),
            requestedBy: sharedDomain.NewID(),
            tenantID:    sharedDomain.NewID(),
            wantErr:     false,
        },
        {
            name:        "empty_title",
            title:       "",
            description: "Kitchen faucet is dripping",
            category:    domain.MaintenanceCategoryPlumbing,
            priority:    domain.MaintenancePriorityMedium,
            propertyID:  sharedDomain.NewID(),
            requestedBy: sharedDomain.NewID(),
            tenantID:    sharedDomain.NewID(),
            wantErr:     true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            request, err := domain.NewMaintenanceRequest(
                tt.title,
                tt.description,
                tt.category,
                tt.priority,
                tt.propertyID,
                tt.requestedBy,
                "test@example.com",
                "+221771234567",
                "Kitchen",
                "Call before arriving",
                []string{},
                tt.tenantID,
                tt.requestedBy,
            )
            
            if tt.wantErr {
                assert.Error(t, err)
                assert.Nil(t, request)
            } else {
                require.NoError(t, err)
                require.NotNil(t, request)
                assert.Equal(t, tt.title, request.Title)
                assert.Equal(t, tt.category, request.Category)
                assert.Equal(t, domain.MaintenanceRequestStatusPending, request.Status)
                assert.False(t, request.ID.IsEmpty())
            }
        })
    }
}

func TestMaintenanceRequest_Approve(t *testing.T) {
    // Setup
    request := createValidMaintenanceRequest(t)
    approverID := sharedDomain.NewID()
    
    // Execute
    err := request.Approve(approverID)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, domain.MaintenanceRequestStatusApproved, request.Status)
    assert.Equal(t, &approverID, request.ApprovedBy)
    assert.NotNil(t, request.ApprovedAt)
}

func TestMaintenanceRequest_Approve_InvalidStatus(t *testing.T) {
    // Setup
    request := createValidMaintenanceRequest(t)
    request.Status = domain.MaintenanceRequestStatusCompleted
    approverID := sharedDomain.NewID()
    
    // Execute
    err := request.Approve(approverID)
    
    // Assert
    assert.Error(t, err)
    assert.Equal(t, domain.ErrInvalidStatusTransition, err)
}

func TestMaintenanceRequest_SetSatisfactionRating(t *testing.T) {
    tests := []struct {
        name     string
        status   domain.MaintenanceRequestStatus
        rating   int
        comments string
        wantErr  bool
    }{
        {
            name:     "valid_rating_completed_request",
            status:   domain.MaintenanceRequestStatusCompleted,
            rating:   4,
            comments: "Good service",
            wantErr:  false,
        },
        {
            name:     "invalid_rating_pending_request",
            status:   domain.MaintenanceRequestStatusPending,
            rating:   4,
            comments: "Good service",
            wantErr:  true,
        },
        {
            name:     "invalid_rating_value",
            status:   domain.MaintenanceRequestStatusCompleted,
            rating:   6,
            comments: "Excellent",
            wantErr:  true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            request := createValidMaintenanceRequest(t)
            request.Status = tt.status
            
            err := request.SetSatisfactionRating(tt.rating, tt.comments)
            
            if tt.wantErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
                assert.Equal(t, &tt.rating, request.SatisfactionRating)
                assert.Equal(t, tt.comments, request.FeedbackComments)
                assert.NotNil(t, request.FeedbackDate)
            }
        })
    }
}

// Helper function
func createValidMaintenanceRequest(t *testing.T) *domain.MaintenanceRequest {
    request, err := domain.NewMaintenanceRequest(
        "Test Request",
        "Test Description",
        domain.MaintenanceCategoryPlumbing,
        domain.MaintenancePriorityMedium,
        sharedDomain.NewID(),
        sharedDomain.NewID(),
        "test@example.com",
        "+221771234567",
        "Kitchen",
        "Call before arriving",
        []string{},
        sharedDomain.NewID(),
        sharedDomain.NewID(),
    )
    require.NoError(t, err)
    return request
}
```

### Service Layer Testing

#### Testing with Mocks

```go
// Test file: tests/unit/services/maintenance_request_service_test.go
package services_test

import (
    "context"
    "testing"
    "time"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/stretchr/testify/require"
    
    "maagi/internal/modules/maintenance/application/services"
    "maagi/internal/modules/maintenance/domain"
    sharedDomain "maagi/internal/shared/domain"
    "maagi/tests/mocks"
)

func TestMaintenanceRequestService_CreateMaintenanceRequest(t *testing.T) {
    // Setup mocks
    mockRepo := new(mocks.MockMaintenanceRequestRepository)
    mockWorkOrderRepo := new(mocks.MockWorkOrderRepository)
    mockEventPublisher := new(mocks.MockEventPublisher)
    
    service := services.NewMaintenanceRequestService(
        mockRepo,
        mockWorkOrderRepo,
        mockEventPublisher,
    )
    
    // Test data
    tenantID := sharedDomain.NewID()
    request := &services.CreateMaintenanceRequestDTO{
        Title:         "Test Request",
        Description:   "Test Description",
        Category:      domain.MaintenanceCategoryPlumbing,
        Priority:      domain.MaintenancePriorityMedium,
        PropertyID:    sharedDomain.NewID(),
        RequestedBy:   sharedDomain.NewID(),
        ContactEmail:  "test@example.com",
        ContactPhone:  "+221771234567",
        Location:      "Kitchen",
        IsEmergency:   false,
    }
    
    // Set expectations
    mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.MaintenanceRequest")).
        Return(nil)
    
    mockEventPublisher.On("Publish", mock.AnythingOfType("domain.MaintenanceRequestCreatedEvent")).
        Return(nil)
    
    // Execute
    result, err := service.CreateMaintenanceRequest(context.Background(), request, tenantID)
    
    // Assert
    require.NoError(t, err)
    require.NotNil(t, result)
    assert.Equal(t, request.Title, result.Title)
    assert.Equal(t, request.Category, result.Category)
    assert.Equal(t, domain.MaintenanceRequestStatusPending, result.Status)
    assert.Equal(t, tenantID, result.TenantID)
    
    // Verify mock expectations
    mockRepo.AssertExpectations(t)
    mockEventPublisher.AssertExpectations(t)
}

func TestMaintenanceRequestService_CreateMaintenanceRequest_Emergency(t *testing.T) {
    // Setup mocks
    mockRepo := new(mocks.MockMaintenanceRequestRepository)
    mockWorkOrderRepo := new(mocks.MockWorkOrderRepository)
    mockEventPublisher := new(mocks.MockEventPublisher)
    
    service := services.NewMaintenanceRequestService(
        mockRepo,
        mockWorkOrderRepo,
        mockEventPublisher,
    )
    
    // Test data for emergency request
    request := &services.CreateMaintenanceRequestDTO{
        Title:         "Emergency Leak",
        Description:   "Water flooding apartment",
        Category:      domain.MaintenanceCategoryPlumbing,
        Priority:      domain.MaintenancePriorityCritical,
        PropertyID:    sharedDomain.NewID(),
        RequestedBy:   sharedDomain.NewID(),
        ContactEmail:  "test@example.com",
        ContactPhone:  "+221771234567",
        IsEmergency:   true,
        EmergencyLevel: 5,
    }
    
    // Set expectations - emergency requests are auto-approved
    mockRepo.On("Create", mock.Anything, mock.MatchedBy(func(req *domain.MaintenanceRequest) bool {
        return req.Status == domain.MaintenanceRequestStatusApproved && req.IsEmergency
    })).Return(nil)
    
    mockEventPublisher.On("Publish", mock.AnythingOfType("domain.MaintenanceRequestCreatedEvent")).
        Return(nil)
    
    // Execute
    result, err := service.CreateMaintenanceRequest(context.Background(), request, sharedDomain.NewID())
    
    // Assert
    require.NoError(t, err)
    assert.True(t, result.IsEmergency)
    assert.Equal(t, domain.MaintenanceRequestStatusApproved, result.Status)
    
    mockRepo.AssertExpectations(t)
    mockEventPublisher.AssertExpectations(t)
}

func TestMaintenanceRequestService_ApproveRequest(t *testing.T) {
    // Setup
    mockRepo := new(mocks.MockMaintenanceRequestRepository)
    mockWorkOrderRepo := new(mocks.MockWorkOrderRepository)
    mockEventPublisher := new(mocks.MockEventPublisher)
    
    service := services.NewMaintenanceRequestService(
        mockRepo,
        mockWorkOrderRepo,
        mockEventPublisher,
    )
    
    // Test data
    requestID := sharedDomain.NewID()
    approverID := sharedDomain.NewID()
    tenantID := sharedDomain.NewID()
    
    existingRequest := &domain.MaintenanceRequest{
        ID:       requestID,
        TenantID: tenantID,
        Status:   domain.MaintenanceRequestStatusPending,
        Title:    "Test Request",
    }
    
    // Set expectations
    mockRepo.On("GetByIDWithTenant", mock.Anything, requestID, tenantID).
        Return(existingRequest, nil)
    
    mockRepo.On("Update", mock.Anything, mock.MatchedBy(func(req *domain.MaintenanceRequest) bool {
        return req.Status == domain.MaintenanceRequestStatusApproved &&
               req.ApprovedBy != nil && *req.ApprovedBy == approverID
    })).Return(nil)
    
    mockEventPublisher.On("Publish", mock.AnythingOfType("domain.MaintenanceRequestApprovedEvent")).
        Return(nil)
    
    // Execute
    result, err := service.ApproveMaintenanceRequest(
        context.Background(),
        requestID,
        approverID,
        tenantID,
        nil, // No budget limit
    )
    
    // Assert
    require.NoError(t, err)
    assert.Equal(t, domain.MaintenanceRequestStatusApproved, result.Status)
    assert.Equal(t, &approverID, result.ApprovedBy)
    assert.NotNil(t, result.ApprovedAt)
    
    mockRepo.AssertExpectations(t)
    mockEventPublisher.AssertExpectations(t)
}

func TestMaintenanceRequestService_ApproveRequest_NotFound(t *testing.T) {
    // Setup
    mockRepo := new(mocks.MockMaintenanceRequestRepository)
    mockWorkOrderRepo := new(mocks.MockWorkOrderRepository)
    mockEventPublisher := new(mocks.MockEventPublisher)
    
    service := services.NewMaintenanceRequestService(
        mockRepo,
        mockWorkOrderRepo,
        mockEventPublisher,
    )
    
    // Test data
    requestID := sharedDomain.NewID()
    approverID := sharedDomain.NewID()
    tenantID := sharedDomain.NewID()
    
    // Set expectations
    mockRepo.On("GetByIDWithTenant", mock.Anything, requestID, tenantID).
        Return(nil, domain.ErrRequestNotFound)
    
    // Execute
    result, err := service.ApproveMaintenanceRequest(
        context.Background(),
        requestID,
        approverID,
        tenantID,
        nil,
    )
    
    // Assert
    assert.Error(t, err)
    assert.Nil(t, result)
    assert.Contains(t, err.Error(), "failed to get maintenance request")
    
    mockRepo.AssertExpectations(t)
}
```

### Handler Testing

```go
// Test file: tests/unit/handlers/maintenance_request_handler_test.go
package handlers_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    
    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/stretchr/testify/require"
    
    "maagi/internal/modules/maintenance/presentation/handlers"
    "maagi/internal/modules/maintenance/domain"
    sharedDomain "maagi/internal/shared/domain"
    "maagi/tests/mocks"
)

func TestMaintenanceRequestHandler_CreateMaintenanceRequest(t *testing.T) {
    // Setup
    gin.SetMode(gin.TestMode)
    
    mockService := new(mocks.MockMaintenanceRequestService)
    handler := handlers.NewMaintenanceRequestHandler(mockService)
    
    // Test data
    requestPayload := map[string]interface{}{
        "title":         "Test Request",
        "description":   "Test Description",
        "category":      "plumbing",
        "priority":      "medium",
        "property_id":   sharedDomain.NewID().String(),
        "requested_by":  sharedDomain.NewID().String(),
        "contact_email": "test@example.com",
        "contact_phone": "+221771234567",
        "location":      "Kitchen",
    }
    
    expectedResponse := &domain.MaintenanceRequest{
        ID:       sharedDomain.NewID(),
        Title:    "Test Request",
        Category: domain.MaintenanceCategoryPlumbing,
        Priority: domain.MaintenancePriorityMedium,
        Status:   domain.MaintenanceRequestStatusPending,
    }
    
    // Set expectations
    mockService.On("CreateMaintenanceRequest", 
        mock.Anything, 
        mock.AnythingOfType("*services.CreateMaintenanceRequestDTO"),
        mock.AnythingOfType("domain.ID"),
    ).Return(expectedResponse, nil)
    
    // Setup request
    jsonPayload, _ := json.Marshal(requestPayload)
    req, _ := http.NewRequest("POST", "/requests", bytes.NewBuffer(jsonPayload))
    req.Header.Set("Content-Type", "application/json")
    
    // Setup response recorder
    w := httptest.NewRecorder()
    
    // Setup Gin context with middleware values
    c, _ := gin.CreateTestContext(w)
    c.Request = req
    c.Set("user_id", sharedDomain.NewID().String())
    c.Set("tenant_id", sharedDomain.NewID().String())
    
    // Execute
    handler.CreateMaintenanceRequest(c)
    
    // Assert
    assert.Equal(t, http.StatusCreated, w.Code)
    
    var response domain.MaintenanceRequest
    err := json.Unmarshal(w.Body.Bytes(), &response)
    require.NoError(t, err)
    assert.Equal(t, expectedResponse.Title, response.Title)
    assert.Equal(t, expectedResponse.Category, response.Category)
    
    mockService.AssertExpectations(t)
}

func TestMaintenanceRequestHandler_CreateMaintenanceRequest_ValidationError(t *testing.T) {
    // Setup
    gin.SetMode(gin.TestMode)
    
    mockService := new(mocks.MockMaintenanceRequestService)
    handler := handlers.NewMaintenanceRequestHandler(mockService)
    
    // Test data with missing required fields
    requestPayload := map[string]interface{}{
        "description": "Test Description",
        // Missing title, category, priority, etc.
    }
    
    // Setup request
    jsonPayload, _ := json.Marshal(requestPayload)
    req, _ := http.NewRequest("POST", "/requests", bytes.NewBuffer(jsonPayload))
    req.Header.Set("Content-Type", "application/json")
    
    // Setup response recorder
    w := httptest.NewRecorder()
    
    // Setup Gin context
    c, _ := gin.CreateTestContext(w)
    c.Request = req
    c.Set("user_id", sharedDomain.NewID().String())
    c.Set("tenant_id", sharedDomain.NewID().String())
    
    // Execute
    handler.CreateMaintenanceRequest(c)
    
    // Assert
    assert.Equal(t, http.StatusBadRequest, w.Code)
    
    var errorResponse map[string]interface{}
    err := json.Unmarshal(w.Body.Bytes(), &errorResponse)
    require.NoError(t, err)
    assert.Contains(t, errorResponse, "error")
    
    // Service should not be called
    mockService.AssertNotCalled(t, "CreateMaintenanceRequest")
}

func TestMaintenanceRequestHandler_GetMaintenanceRequest(t *testing.T) {
    // Setup
    gin.SetMode(gin.TestMode)
    
    mockService := new(mocks.MockMaintenanceRequestService)
    handler := handlers.NewMaintenanceRequestHandler(mockService)
    
    // Test data
    requestID := sharedDomain.NewID()
    tenantID := sharedDomain.NewID()
    
    expectedResponse := &domain.MaintenanceRequest{
        ID:       requestID,
        Title:    "Test Request",
        Category: domain.MaintenanceCategoryPlumbing,
        Status:   domain.MaintenanceRequestStatusPending,
        TenantID: tenantID,
    }
    
    // Set expectations
    mockService.On("GetMaintenanceRequest", mock.Anything, requestID, tenantID).
        Return(expectedResponse, nil)
    
    // Setup request
    req, _ := http.NewRequest("GET", "/requests/"+requestID.String(), nil)
    
    // Setup response recorder
    w := httptest.NewRecorder()
    
    // Setup Gin context
    c, _ := gin.CreateTestContext(w)
    c.Request = req
    c.Params = []gin.Param{{Key: "id", Value: requestID.String()}}
    c.Set("tenant_id", tenantID.String())
    
    // Execute
    handler.GetMaintenanceRequest(c)
    
    // Assert
    assert.Equal(t, http.StatusOK, w.Code)
    
    var response domain.MaintenanceRequest
    err := json.Unmarshal(w.Body.Bytes(), &response)
    require.NoError(t, err)
    assert.Equal(t, expectedResponse.ID, response.ID)
    assert.Equal(t, expectedResponse.Title, response.Title)
    
    mockService.AssertExpectations(t)
}
```

## Integration Testing

### Repository Integration Tests

```go
// Test file: tests/integration/repositories/maintenance_request_repository_test.go
package repositories_test

import (
    "context"
    "testing"
    "time"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    "github.com/stretchr/testify/suite"
    
    "maagi/internal/modules/maintenance/domain"
    "maagi/internal/modules/maintenance/infrastructure/repositories"
    sharedDomain "maagi/internal/shared/domain"
    "maagi/tests/integration"
)

type MaintenanceRequestRepositoryTestSuite struct {
    integration.DatabaseTestSuite
    repo domain.MaintenanceRequestRepository
}

func (suite *MaintenanceRequestRepositoryTestSuite) SetupTest() {
    suite.DatabaseTestSuite.SetupTest()
    suite.repo = repositories.NewMaintenanceRequestRepository(suite.DB)
}

func (suite *MaintenanceRequestRepositoryTestSuite) TestCreate() {
    // Setup
    request := suite.createTestMaintenanceRequest()
    
    // Execute
    err := suite.repo.Create(context.Background(), request)
    
    // Assert
    require.NoError(suite.T(), err)
    assert.False(suite.T(), request.ID.IsEmpty())
    assert.False(suite.T(), request.CreatedAt.IsZero())
}

func (suite *MaintenanceRequestRepositoryTestSuite) TestGetByID() {
    // Setup
    request := suite.createTestMaintenanceRequest()
    err := suite.repo.Create(context.Background(), request)
    require.NoError(suite.T(), err)
    
    // Execute
    retrieved, err := suite.repo.GetByID(context.Background(), request.ID)
    
    // Assert
    require.NoError(suite.T(), err)
    require.NotNil(suite.T(), retrieved)
    assert.Equal(suite.T(), request.ID, retrieved.ID)
    assert.Equal(suite.T(), request.Title, retrieved.Title)
    assert.Equal(suite.T(), request.Category, retrieved.Category)
}

func (suite *MaintenanceRequestRepositoryTestSuite) TestGetByIDWithTenant() {
    // Setup
    tenantID := sharedDomain.NewID()
    request := suite.createTestMaintenanceRequest()
    request.TenantID = tenantID
    err := suite.repo.Create(context.Background(), request)
    require.NoError(suite.T(), err)
    
    // Execute - correct tenant
    retrieved, err := suite.repo.GetByIDWithTenant(context.Background(), request.ID, tenantID)
    require.NoError(suite.T(), err)
    assert.Equal(suite.T(), request.ID, retrieved.ID)
    
    // Execute - wrong tenant
    wrongTenantID := sharedDomain.NewID()
    notFound, err := suite.repo.GetByIDWithTenant(context.Background(), request.ID, wrongTenantID)
    assert.Error(suite.T(), err)
    assert.Nil(suite.T(), notFound)
}

func (suite *MaintenanceRequestRepositoryTestSuite) TestFindByProperty() {
    // Setup
    propertyID := sharedDomain.NewID()
    tenantID := sharedDomain.NewID()
    
    // Create multiple requests for the same property
    request1 := suite.createTestMaintenanceRequest()
    request1.PropertyID = propertyID
    request1.TenantID = tenantID
    request1.Title = "Request 1"
    
    request2 := suite.createTestMaintenanceRequest()
    request2.PropertyID = propertyID
    request2.TenantID = tenantID
    request2.Title = "Request 2"
    
    // Create request for different property
    request3 := suite.createTestMaintenanceRequest()
    request3.PropertyID = sharedDomain.NewID()
    request3.TenantID = tenantID
    request3.Title = "Request 3"
    
    err := suite.repo.Create(context.Background(), request1)
    require.NoError(suite.T(), err)
    err = suite.repo.Create(context.Background(), request2)
    require.NoError(suite.T(), err)
    err = suite.repo.Create(context.Background(), request3)
    require.NoError(suite.T(), err)
    
    // Execute
    results, err := suite.repo.FindByProperty(context.Background(), propertyID, tenantID)
    
    // Assert
    require.NoError(suite.T(), err)
    assert.Len(suite.T(), results, 2)
    
    titles := []string{results[0].Title, results[1].Title}
    assert.Contains(suite.T(), titles, "Request 1")
    assert.Contains(suite.T(), titles, "Request 2")
}

func (suite *MaintenanceRequestRepositoryTestSuite) TestFindByStatus() {
    // Setup
    tenantID := sharedDomain.NewID()
    
    // Create requests with different statuses
    pendingRequest := suite.createTestMaintenanceRequest()
    pendingRequest.TenantID = tenantID
    pendingRequest.Status = domain.MaintenanceRequestStatusPending
    
    approvedRequest := suite.createTestMaintenanceRequest()
    approvedRequest.TenantID = tenantID
    approvedRequest.Status = domain.MaintenanceRequestStatusApproved
    
    err := suite.repo.Create(context.Background(), pendingRequest)
    require.NoError(suite.T(), err)
    err = suite.repo.Create(context.Background(), approvedRequest)
    require.NoError(suite.T(), err)
    
    // Execute
    pendingResults, err := suite.repo.FindByStatus(
        context.Background(),
        domain.MaintenanceRequestStatusPending,
        tenantID,
    )
    
    // Assert
    require.NoError(suite.T(), err)
    assert.Len(suite.T(), pendingResults, 1)
    assert.Equal(suite.T(), pendingRequest.ID, pendingResults[0].ID)
}

func (suite *MaintenanceRequestRepositoryTestSuite) TestFindByDateRange() {
    // Setup
    tenantID := sharedDomain.NewID()
    now := time.Now()
    
    // Create requests at different times
    oldRequest := suite.createTestMaintenanceRequest()
    oldRequest.TenantID = tenantID
    oldRequest.CreatedAt = now.AddDate(0, 0, -10) // 10 days ago
    
    recentRequest := suite.createTestMaintenanceRequest()
    recentRequest.TenantID = tenantID
    recentRequest.CreatedAt = now.AddDate(0, 0, -2) // 2 days ago
    
    err := suite.repo.Create(context.Background(), oldRequest)
    require.NoError(suite.T(), err)
    err = suite.repo.Create(context.Background(), recentRequest)
    require.NoError(suite.T(), err)
    
    // Execute
    startDate := now.AddDate(0, 0, -5) // 5 days ago
    endDate := now
    
    results, err := suite.repo.FindByDateRange(context.Background(), startDate, endDate, tenantID)
    
    // Assert
    require.NoError(suite.T(), err)
    assert.Len(suite.T(), results, 1)
    assert.Equal(suite.T(), recentRequest.ID, results[0].ID)
}

func (suite *MaintenanceRequestRepositoryTestSuite) createTestMaintenanceRequest() *domain.MaintenanceRequest {
    request, err := domain.NewMaintenanceRequest(
        "Test Request",
        "Test Description",
        domain.MaintenanceCategoryPlumbing,
        domain.MaintenancePriorityMedium,
        sharedDomain.NewID(),
        sharedDomain.NewID(),
        "test@example.com",
        "+221771234567",
        "Kitchen",
        "Call before arriving",
        []string{},
        sharedDomain.NewID(),
        sharedDomain.NewID(),
    )
    require.NoError(suite.T(), err)
    return request
}

func TestMaintenanceRequestRepositoryTestSuite(t *testing.T) {
    suite.Run(t, new(MaintenanceRequestRepositoryTestSuite))
}
```

### API Integration Tests

```go
// Test file: tests/integration/api/maintenance_request_api_test.go
package api_test

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "testing"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    "github.com/stretchr/testify/suite"
    
    "maagi/internal/modules/maintenance/domain"
    sharedDomain "maagi/internal/shared/domain"
    "maagi/tests/integration"
)

type MaintenanceRequestAPITestSuite struct {
    integration.APITestSuite
}

func (suite *MaintenanceRequestAPITestSuite) TestCreateMaintenanceRequest() {
    // Setup
    requestPayload := map[string]interface{}{
        "title":         "API Test Request",
        "description":   "Created via API test",
        "category":      "plumbing",
        "priority":      "medium",
        "property_id":   sharedDomain.NewID().String(),
        "requested_by":  sharedDomain.NewID().String(),
        "contact_email": "apitest@example.com",
        "contact_phone": "+221771234567",
        "location":      "Kitchen",
    }
    
    // Execute
    response := suite.PostJSON("/api/v1/maintenance/requests", requestPayload)
    
    // Assert
    assert.Equal(suite.T(), http.StatusCreated, response.Code)
    
    var createdRequest domain.MaintenanceRequest
    err := json.Unmarshal(response.Body.Bytes(), &createdRequest)
    require.NoError(suite.T(), err)
    
    assert.Equal(suite.T(), "API Test Request", createdRequest.Title)
    assert.Equal(suite.T(), domain.MaintenanceCategoryPlumbing, createdRequest.Category)
    assert.Equal(suite.T(), domain.MaintenanceRequestStatusPending, createdRequest.Status)
    assert.False(suite.T(), createdRequest.ID.IsEmpty())
}

func (suite *MaintenanceRequestAPITestSuite) TestGetMaintenanceRequest() {
    // Setup - create a request first
    request := suite.CreateTestMaintenanceRequest()
    
    // Execute
    response := suite.Get(fmt.Sprintf("/api/v1/maintenance/requests/%s", request.ID))
    
    // Assert
    assert.Equal(suite.T(), http.StatusOK, response.Code)
    
    var retrievedRequest domain.MaintenanceRequest
    err := json.Unmarshal(response.Body.Bytes(), &retrievedRequest)
    require.NoError(suite.T(), err)
    
    assert.Equal(suite.T(), request.ID, retrievedRequest.ID)
    assert.Equal(suite.T(), request.Title, retrievedRequest.Title)
}

func (suite *MaintenanceRequestAPITestSuite) TestListMaintenanceRequests() {
    // Setup - create multiple requests
    request1 := suite.CreateTestMaintenanceRequest()
    request2 := suite.CreateTestMaintenanceRequest()
    
    // Execute
    response := suite.Get("/api/v1/maintenance/requests")
    
    // Assert
    assert.Equal(suite.T(), http.StatusOK, response.Code)
    
    var listResponse struct {
        Items      []domain.MaintenanceRequest `json:"items"`
        Total      int                         `json:"total"`
        Page       int                         `json:"page"`
        Limit      int                         `json:"limit"`
        TotalPages int                         `json:"total_pages"`
    }
    
    err := json.Unmarshal(response.Body.Bytes(), &listResponse)
    require.NoError(suite.T(), err)
    
    assert.GreaterOrEqual(suite.T(), len(listResponse.Items), 2)
    assert.GreaterOrEqual(suite.T(), listResponse.Total, 2)
    
    // Verify our created requests are in the list
    requestIDs := make([]string, len(listResponse.Items))
    for i, item := range listResponse.Items {
        requestIDs[i] = item.ID.String()
    }
    assert.Contains(suite.T(), requestIDs, request1.ID.String())
    assert.Contains(suite.T(), requestIDs, request2.ID.String())
}

func (suite *MaintenanceRequestAPITestSuite) TestApproveMaintenanceRequest() {
    // Setup
    request := suite.CreateTestMaintenanceRequest()
    
    approvalPayload := map[string]interface{}{
        "notes": "Approved for immediate action",
        "budget_limit": map[string]interface{}{
            "amount":   50000,
            "currency": "XOF",
        },
    }
    
    // Execute
    url := fmt.Sprintf("/api/v1/maintenance/requests/%s/approve", request.ID)
    response := suite.PostJSON(url, approvalPayload)
    
    // Assert
    assert.Equal(suite.T(), http.StatusOK, response.Code)
    
    var approvedRequest domain.MaintenanceRequest
    err := json.Unmarshal(response.Body.Bytes(), &approvedRequest)
    require.NoError(suite.T(), err)
    
    assert.Equal(suite.T(), domain.MaintenanceRequestStatusApproved, approvedRequest.Status)
    assert.NotNil(suite.T(), approvedRequest.ApprovedBy)
    assert.NotNil(suite.T(), approvedRequest.ApprovedAt)
}

func (suite *MaintenanceRequestAPITestSuite) TestCreateMaintenanceRequest_ValidationErrors() {
    tests := []struct {
        name           string
        payload        map[string]interface{}
        expectedStatus int
        expectedError  string
    }{
        {
            name:           "missing_title",
            payload:        map[string]interface{}{"description": "Test"},
            expectedStatus: http.StatusBadRequest,
            expectedError:  "title",
        },
        {
            name: "invalid_category",
            payload: map[string]interface{}{
                "title":    "Test",
                "category": "invalid_category",
            },
            expectedStatus: http.StatusBadRequest,
            expectedError:  "category",
        },
        {
            name: "invalid_email",
            payload: map[string]interface{}{
                "title":         "Test",
                "category":      "plumbing",
                "priority":      "medium",
                "property_id":   sharedDomain.NewID().String(),
                "contact_email": "invalid-email",
            },
            expectedStatus: http.StatusBadRequest,
            expectedError:  "email",
        },
    }
    
    for _, tt := range tests {
        suite.T().Run(tt.name, func(t *testing.T) {
            response := suite.PostJSON("/api/v1/maintenance/requests", tt.payload)
            
            assert.Equal(t, tt.expectedStatus, response.Code)
            
            var errorResponse map[string]interface{}
            err := json.Unmarshal(response.Body.Bytes(), &errorResponse)
            require.NoError(t, err)
            
            assert.Contains(t, errorResponse, "error")
            errorMessage := fmt.Sprintf("%v", errorResponse["error"])
            assert.Contains(t, errorMessage, tt.expectedError)
        })
    }
}

func (suite *MaintenanceRequestAPITestSuite) CreateTestMaintenanceRequest() *domain.MaintenanceRequest {
    payload := map[string]interface{}{
        "title":         "Test Request",
        "description":   "Test Description",
        "category":      "plumbing",
        "priority":      "medium",
        "property_id":   sharedDomain.NewID().String(),
        "requested_by":  sharedDomain.NewID().String(),
        "contact_email": "test@example.com",
        "contact_phone": "+221771234567",
        "location":      "Kitchen",
    }
    
    response := suite.PostJSON("/api/v1/maintenance/requests", payload)
    require.Equal(suite.T(), http.StatusCreated, response.Code)
    
    var request domain.MaintenanceRequest
    err := json.Unmarshal(response.Body.Bytes(), &request)
    require.NoError(suite.T(), err)
    
    return &request
}

func TestMaintenanceRequestAPITestSuite(t *testing.T) {
    suite.Run(t, new(MaintenanceRequestAPITestSuite))
}
```

## End-to-End Testing

### User Journey Tests

```go
// Test file: tests/e2e/scenarios/maintenance_request_lifecycle_test.go
package scenarios_test

import (
    "encoding/json"
    "fmt"
    "net/http"
    "testing"
    "time"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    "github.com/stretchr/testify/suite"
    
    "maagi/internal/modules/maintenance/domain"
    sharedDomain "maagi/internal/shared/domain"
    "maagi/tests/e2e"
)

type MaintenanceRequestLifecycleTestSuite struct {
    e2e.E2ETestSuite
}

func (suite *MaintenanceRequestLifecycleTestSuite) TestCompleteMaintenanceRequestLifecycle() {
    // This test follows a complete maintenance request from creation to completion
    
    // 1. Create a maintenance request
    requestPayload := map[string]interface{}{
        "title":         "E2E Test - Leaking Faucet",
        "description":   "Kitchen faucet is dripping water",
        "category":      "plumbing",
        "priority":      "medium",
        "property_id":   suite.TestProperty.ID.String(),
        "requested_by":  suite.TestTenant.ID.String(),
        "contact_email": "tenant@example.com",
        "contact_phone": "+221771234567",
        "location":      "Kitchen",
    }
    
    response := suite.PostJSON("/api/v1/maintenance/requests", requestPayload)
    require.Equal(suite.T(), http.StatusCreated, response.Code)
    
    var request domain.MaintenanceRequest
    err := json.Unmarshal(response.Body.Bytes(), &request)
    require.NoError(suite.T(), err)
    
    assert.Equal(suite.T(), "E2E Test - Leaking Faucet", request.Title)
    assert.Equal(suite.T(), domain.MaintenanceRequestStatusPending, request.Status)
    
    // 2. Property manager approves the request
    suite.SwitchToUser(suite.TestPropertyManager)
    
    approvalPayload := map[string]interface{}{
        "notes": "Approved for maintenance",
        "budget_limit": map[string]interface{}{
            "amount":   100000,
            "currency": "XOF",
        },
    }
    
    approveURL := fmt.Sprintf("/api/v1/maintenance/requests/%s/approve", request.ID)
    response = suite.PostJSON(approveURL, approvalPayload)
    require.Equal(suite.T(), http.StatusOK, response.Code)
    
    err = json.Unmarshal(response.Body.Bytes(), &request)
    require.NoError(suite.T(), err)
    assert.Equal(suite.T(), domain.MaintenanceRequestStatusApproved, request.Status)
    
    // 3. Create work order
    workOrderPayload := map[string]interface{}{
        "maintenance_request_id": request.ID.String(),
        "title":                 "Fix kitchen faucet leak",
        "description":           "Replace washer and check for pipe damage",
        "type":                  "repair",
        "estimated_cost": map[string]interface{}{
            "amount":   50000,
            "currency": "XOF",
        },
        "estimated_duration": 120,
        "required_skills":    []string{"plumbing"},
    }
    
    response = suite.PostJSON("/api/v1/maintenance/work-orders", workOrderPayload)
    require.Equal(suite.T(), http.StatusCreated, response.Code)
    
    var workOrder domain.WorkOrder
    err = json.Unmarshal(response.Body.Bytes(), &workOrder)
    require.NoError(suite.T(), err)
    
    assert.Equal(suite.T(), request.ID, workOrder.MaintenanceRequestID)
    assert.Equal(suite.T(), domain.WorkOrderStatusPending, workOrder.Status)
    
    // 4. Assign work order to contractor
    assignPayload := map[string]interface{}{
        "contractor_id": suite.TestContractor.ID.String(),
        "notes":        "Contractor has plumbing expertise",
    }
    
    assignURL := fmt.Sprintf("/api/v1/maintenance/work-orders/%s/assign", workOrder.ID)
    response = suite.PostJSON(assignURL, assignPayload)
    require.Equal(suite.T(), http.StatusOK, response.Code)
    
    err = json.Unmarshal(response.Body.Bytes(), &workOrder)
    require.NoError(suite.T(), err)
    assert.Equal(suite.T(), domain.WorkOrderStatusAssigned, workOrder.Status)
    assert.Equal(suite.T(), &suite.TestContractor.ID, workOrder.AssignedContractorID)
    
    // 5. Schedule work order
    schedulePayload := map[string]interface{}{
        "scheduled_start": time.Now().Add(24 * time.Hour).Format(time.RFC3339),
        "scheduled_end":   time.Now().Add(26 * time.Hour).Format(time.RFC3339),
        "notes":          "Tenant will be present",
    }
    
    scheduleURL := fmt.Sprintf("/api/v1/maintenance/work-orders/%s/schedule", workOrder.ID)
    response = suite.PostJSON(scheduleURL, schedulePayload)
    require.Equal(suite.T(), http.StatusOK, response.Code)
    
    err = json.Unmarshal(response.Body.Bytes(), &workOrder)
    require.NoError(suite.T(), err)
    assert.Equal(suite.T(), domain.WorkOrderStatusScheduled, workOrder.Status)
    
    // 6. Contractor starts work
    suite.SwitchToUser(suite.TestContractor)
    
    startURL := fmt.Sprintf("/api/v1/maintenance/work-orders/%s/start", workOrder.ID)
    startPayload := map[string]interface{}{
        "actual_start_time": time.Now().Format(time.RFC3339),
        "notes":            "Starting work on faucet",
    }
    
    response = suite.PostJSON(startURL, startPayload)
    require.Equal(suite.T(), http.StatusOK, response.Code)
    
    err = json.Unmarshal(response.Body.Bytes(), &workOrder)
    require.NoError(suite.T(), err)
    assert.Equal(suite.T(), domain.WorkOrderStatusInProgress, workOrder.Status)
    
    // 7. Complete work order
    completePayload := map[string]interface{}{
        "actual_end_time": time.Now().Add(2 * time.Hour).Format(time.RFC3339),
        "actual_cost": map[string]interface{}{
            "amount":   45000,
            "currency": "XOF",
        },
        "completion_notes": "Replaced faucet washer and tightened connections",
        "parts_used": []map[string]interface{}{
            {
                "name":     "Faucet washer",
                "quantity": 2,
                "cost":     5000,
            },
        },
    }
    
    completeURL := fmt.Sprintf("/api/v1/maintenance/work-orders/%s/complete", workOrder.ID)
    response = suite.PostJSON(completeURL, completePayload)
    require.Equal(suite.T(), http.StatusOK, response.Code)
    
    err = json.Unmarshal(response.Body.Bytes(), &workOrder)
    require.NoError(suite.T(), err)
    assert.Equal(suite.T(), domain.WorkOrderStatusCompleted, workOrder.Status)
    
    // 8. Verify maintenance request is completed
    getURL := fmt.Sprintf("/api/v1/maintenance/requests/%s", request.ID)
    response = suite.Get(getURL)
    require.Equal(suite.T(), http.StatusOK, response.Code)
    
    err = json.Unmarshal(response.Body.Bytes(), &request)
    require.NoError(suite.T(), err)
    assert.Equal(suite.T(), domain.MaintenanceRequestStatusCompleted, request.Status)
    
    // 9. Tenant provides satisfaction rating
    suite.SwitchToUser(suite.TestTenant)
    
    ratingPayload := map[string]interface{}{
        "rating":   4,
        "feedback": "Quick response and professional service",
    }
    
    ratingURL := fmt.Sprintf("/api/v1/maintenance/requests/%s/rating", request.ID)
    response = suite.PostJSON(ratingURL, ratingPayload)
    require.Equal(suite.T(), http.StatusOK, response.Code)
    
    err = json.Unmarshal(response.Body.Bytes(), &request)
    require.NoError(suite.T(), err)
    assert.Equal(suite.T(), 4, *request.SatisfactionRating)
    assert.Equal(suite.T(), "Quick response and professional service", request.FeedbackComments)
}

func (suite *MaintenanceRequestLifecycleTestSuite) TestEmergencyMaintenanceRequestFlow() {
    // Test emergency request handling
    
    // 1. Create emergency request
    emergencyPayload := map[string]interface{}{
        "title":          "EMERGENCY - Water leak flooding apartment",
        "description":    "Major water leak causing flooding",
        "category":       "plumbing",
        "priority":       "critical",
        "property_id":    suite.TestProperty.ID.String(),
        "requested_by":   suite.TestTenant.ID.String(),
        "contact_email":  "tenant@example.com",
        "contact_phone":  "+221771234567",
        "is_emergency":   true,
        "emergency_level": 5,
    }
    
    response := suite.PostJSON("/api/v1/maintenance/requests", emergencyPayload)
    require.Equal(suite.T(), http.StatusCreated, response.Code)
    
    var request domain.MaintenanceRequest
    err := json.Unmarshal(response.Body.Bytes(), &request)
    require.NoError(suite.T(), err)
    
    // Emergency requests should be auto-approved
    assert.True(suite.T(), request.IsEmergency)
    assert.Equal(suite.T(), domain.MaintenanceRequestStatusApproved, request.Status)
    assert.NotNil(suite.T(), request.ApprovedAt)
    
    // 2. Verify emergency requests appear in emergency endpoint
    response = suite.Get("/api/v1/maintenance/requests/emergency")
    require.Equal(suite.T(), http.StatusOK, response.Code)
    
    var emergencyRequests []domain.MaintenanceRequest
    err = json.Unmarshal(response.Body.Bytes(), &emergencyRequests)
    require.NoError(suite.T(), err)
    
    found := false
    for _, req := range emergencyRequests {
        if req.ID == request.ID {
            found = true
            break
        }
    }
    assert.True(suite.T(), found, "Emergency request should appear in emergency list")
}

func TestMaintenanceRequestLifecycleTestSuite(t *testing.T) {
    suite.Run(t, new(MaintenanceRequestLifecycleTestSuite))
}
```

## Performance Testing

### Load Testing

```go
// Test file: tests/e2e/performance/load_test.go
package performance_test

import (
    "context"
    "fmt"
    "sync"
    "testing"
    "time"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    
    sharedDomain "maagi/internal/shared/domain"
    "maagi/tests/e2e"
)

func TestMaintenanceRequestCreationLoad(t *testing.T) {
    suite := &e2e.E2ETestSuite{}
    suite.SetupSuite()
    defer suite.TearDownSuite()
    
    concurrency := 50
    requestsPerWorker := 20
    totalRequests := concurrency * requestsPerWorker
    
    var wg sync.WaitGroup
    results := make(chan time.Duration, totalRequests)
    errors := make(chan error, totalRequests)
    
    start := time.Now()
    
    // Launch workers
    for i := 0; i < concurrency; i++ {
        wg.Add(1)
        go func(workerID int) {
            defer wg.Done()
            
            for j := 0; j < requestsPerWorker; j++ {
                requestStart := time.Now()
                
                payload := map[string]interface{}{
                    "title":         fmt.Sprintf("Load Test Request %d-%d", workerID, j),
                    "description":   "Generated by load test",
                    "category":      "plumbing",
                    "priority":      "medium",
                    "property_id":   sharedDomain.NewID().String(),
                    "requested_by":  sharedDomain.NewID().String(),
                    "contact_email": fmt.Sprintf("loadtest%d-%d@example.com", workerID, j),
                    "contact_phone": "+221771234567",
                    "location":      "Kitchen",
                }
                
                response := suite.PostJSON("/api/v1/maintenance/requests", payload)
                duration := time.Since(requestStart)
                
                if response.Code == 201 {
                    results <- duration
                } else {
                    errors <- fmt.Errorf("worker %d request %d failed with status %d", workerID, j, response.Code)
                }
            }
        }(i)
    }
    
    wg.Wait()
    close(results)
    close(errors)
    
    totalDuration := time.Since(start)
    
    // Collect results
    var durations []time.Duration
    for duration := range results {
        durations = append(durations, duration)
    }
    
    var errorList []error
    for err := range errors {
        errorList = append(errorList, err)
    }
    
    // Analyze results
    successCount := len(durations)
    errorCount := len(errorList)
    
    t.Logf("Load Test Results:")
    t.Logf("Total Requests: %d", totalRequests)
    t.Logf("Successful: %d", successCount)
    t.Logf("Failed: %d", errorCount)
    t.Logf("Total Duration: %v", totalDuration)
    t.Logf("Requests/second: %.2f", float64(successCount)/totalDuration.Seconds())
    
    if len(durations) > 0 {
        // Calculate percentiles
        sort.Slice(durations, func(i, j int) bool {
            return durations[i] < durations[j]
        })
        
        p50 := durations[len(durations)*50/100]
        p95 := durations[len(durations)*95/100]
        p99 := durations[len(durations)*99/100]
        
        t.Logf("Response Times:")
        t.Logf("  P50: %v", p50)
        t.Logf("  P95: %v", p95)
        t.Logf("  P99: %v", p99)
        
        // Performance assertions
        assert.Greater(t, successCount, totalRequests*80/100, "At least 80% of requests should succeed")
        assert.Less(t, p95, 1*time.Second, "95th percentile should be under 1 second")
        assert.Less(t, p99, 2*time.Second, "99th percentile should be under 2 seconds")
    }
    
    // Log errors
    for _, err := range errorList {
        t.Logf("Error: %v", err)
    }
}
```

## Test Utilities and Helpers

### Test Data Factories

```go
// File: tests/fixtures/factories/maintenance_request_factory.go
package factories

import (
    "time"
    
    "maagi/internal/modules/maintenance/domain"
    sharedDomain "maagi/internal/shared/domain"
)

type MaintenanceRequestFactory struct {
    Title         string
    Description   string
    Category      domain.MaintenanceCategory
    Priority      domain.MaintenancePriority
    PropertyID    sharedDomain.ID
    RequestedBy   sharedDomain.ID
    TenantID      sharedDomain.ID
    Status        domain.MaintenanceRequestStatus
    IsEmergency   bool
    ContactEmail  string
    ContactPhone  string
}

func NewMaintenanceRequestFactory() *MaintenanceRequestFactory {
    return &MaintenanceRequestFactory{
        Title:        "Test Request",
        Description:  "Test Description",
        Category:     domain.MaintenanceCategoryPlumbing,
        Priority:     domain.MaintenancePriorityMedium,
        PropertyID:   sharedDomain.NewID(),
        RequestedBy:  sharedDomain.NewID(),
        TenantID:     sharedDomain.NewID(),
        Status:       domain.MaintenanceRequestStatusPending,
        IsEmergency:  false,
        ContactEmail: "test@example.com",
        ContactPhone: "+221771234567",
    }
}

func (f *MaintenanceRequestFactory) WithTitle(title string) *MaintenanceRequestFactory {
    f.Title = title
    return f
}

func (f *MaintenanceRequestFactory) WithCategory(category domain.MaintenanceCategory) *MaintenanceRequestFactory {
    f.Category = category
    return f
}

func (f *MaintenanceRequestFactory) WithPriority(priority domain.MaintenancePriority) *MaintenanceRequestFactory {
    f.Priority = priority
    return f
}

func (f *MaintenanceRequestFactory) AsEmergency() *MaintenanceRequestFactory {
    f.IsEmergency = true
    f.Priority = domain.MaintenancePriorityCritical
    return f
}

func (f *MaintenanceRequestFactory) WithStatus(status domain.MaintenanceRequestStatus) *MaintenanceRequestFactory {
    f.Status = status
    return f
}

func (f *MaintenanceRequestFactory) Build() (*domain.MaintenanceRequest, error) {
    request, err := domain.NewMaintenanceRequest(
        f.Title,
        f.Description,
        f.Category,
        f.Priority,
        f.PropertyID,
        f.RequestedBy,
        f.ContactEmail,
        f.ContactPhone,
        "Kitchen",
        "Call before arriving",
        []string{},
        f.TenantID,
        f.RequestedBy,
    )
    if err != nil {
        return nil, err
    }
    
    request.Status = f.Status
    request.IsEmergency = f.IsEmergency
    
    return request, nil
}

func (f *MaintenanceRequestFactory) Create(repo domain.MaintenanceRequestRepository) (*domain.MaintenanceRequest, error) {
    request, err := f.Build()
    if err != nil {
        return nil, err
    }
    
    err = repo.Create(context.Background(), request)
    if err != nil {
        return nil, err
    }
    
    return request, nil
}
```

### Test Database Setup

```go
// File: tests/integration/test_database.go
package integration

import (
    "context"
    "fmt"
    "time"
    
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/wait"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

type TestDBContainer struct {
    Container testcontainers.Container
    DB        *gorm.DB
    DSN       string
}

func SetupTestDatabase(ctx context.Context) (*TestDBContainer, error) {
    req := testcontainers.ContainerRequest{
        Image:        "postgres:15-alpine",
        ExposedPorts: []string{"5432/tcp"},
        Env: map[string]string{
            "POSTGRES_DB":       "maintenance_test",
            "POSTGRES_USER":     "test",
            "POSTGRES_PASSWORD": "test",
        },
        WaitingFor: wait.ForAll(
            wait.ForLog("database system is ready to accept connections"),
            wait.ForListeningPort("5432/tcp"),
        ).WithDeadline(60 * time.Second),
    }
    
    container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
        ContainerRequest: req,
        Started:          true,
    })
    if err != nil {
        return nil, err
    }
    
    host, err := container.Host(ctx)
    if err != nil {
        return nil, err
    }
    
    port, err := container.MappedPort(ctx, "5432")
    if err != nil {
        return nil, err
    }
    
    dsn := fmt.Sprintf("host=%s port=%s user=test password=test dbname=maintenance_test sslmode=disable",
        host, port.Port())
    
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Silent),
    })
    if err != nil {
        return nil, err
    }
    
    // Run migrations
    if err := runMigrations(db); err != nil {
        return nil, err
    }
    
    return &TestDBContainer{
        Container: container,
        DB:        db,
        DSN:       dsn,
    }, nil
}

func (tdb *TestDBContainer) Cleanup(ctx context.Context) error {
    return tdb.Container.Terminate(ctx)
}

func runMigrations(db *gorm.DB) error {
    // Run your database migrations here
    // This would typically use your migration system
    return nil
}
```

## CI/CD Integration

### GitHub Actions Workflow

```yaml
# .github/workflows/maintenance-tests.yml
name: Maintenance Module Tests

on:
  push:
    branches: [ main, develop ]
    paths: 
      - 'internal/modules/maintenance/**'
      - 'tests/**'
  pull_request:
    branches: [ main ]
    paths:
      - 'internal/modules/maintenance/**'
      - 'tests/**'

jobs:
  unit-tests:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Go
      uses: actions/setup-go@v3
      with:
        go-version: 1.21
    
    - name: Cache Go modules
      uses: actions/cache@v3
      with:
        path: ~/go/pkg/mod
        key: ${{ runner.os }}-go-${{ hashFiles('**/go.sum') }}
        restore-keys: |
          ${{ runner.os }}-go-
    
    - name: Run unit tests
      run: |
        go test -v -race -coverprofile=coverage.out ./tests/unit/...
        
    - name: Generate coverage report
      run: |
        go tool cover -html=coverage.out -o coverage.html
        
    - name: Upload coverage reports
      uses: codecov/codecov-action@v3
      with:
        file: ./coverage.out

  integration-tests:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:15
        env:
          POSTGRES_PASSWORD: test
          POSTGRES_USER: test
          POSTGRES_DB: maintenance_test
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
        ports:
          - 5432:5432
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Go
      uses: actions/setup-go@v3
      with:
        go-version: 1.21
    
    - name: Run integration tests
      env:
        DATABASE_URL: postgres://test:test@localhost:5432/maintenance_test?sslmode=disable
      run: |
        go test -v -tags=integration ./tests/integration/...

  e2e-tests:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Go
      uses: actions/setup-go@v3
      with:
        go-version: 1.21
    
    - name: Build application
      run: |
        go build -o app ./cmd/server
    
    - name: Run E2E tests
      run: |
        go test -v -tags=e2e ./tests/e2e/...
```

## Best Practices

1. **Test Isolation**: Each test should be independent
2. **Fast Tests**: Unit tests should run in milliseconds
3. **Realistic Data**: Use realistic test data and scenarios
4. **Clear Assertions**: Make test assertions clear and specific
5. **Good Coverage**: Aim for >90% code coverage
6. **Integration Focus**: Test integration points thoroughly
7. **Performance Testing**: Include performance benchmarks
8. **CI/CD Integration**: Run tests in CI/CD pipeline
9. **Test Documentation**: Document complex test scenarios
10. **Maintenance**: Keep tests up-to-date with code changes