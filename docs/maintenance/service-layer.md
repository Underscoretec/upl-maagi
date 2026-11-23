# Maintenance Module Service Layer

## Overview

The service layer contains the application's business logic, orchestrating domain objects and coordinating between different parts of the system.

## Core Services

### MaintenanceRequestService

Handles all business logic related to maintenance requests.

```go
type MaintenanceRequestService struct {
    maintenanceRequestRepo MaintenanceRequestRepository
    workOrderRepo         WorkOrderRepository
    eventPublisher        EventPublisher
}
```

#### Key Methods

##### CreateMaintenanceRequest
```go
func (s *MaintenanceRequestService) CreateMaintenanceRequest(
    ctx context.Context,
    request *CreateMaintenanceRequestDTO,
    tenantID domain.ID,
) (*MaintenanceRequest, error) {
    // 1. Validate input
    if err := request.Validate(); err != nil {
        return nil, fmt.Errorf("validation failed: %w", err)
    }
    
    // 2. Create domain entity
    maintenanceRequest, err := domain.NewMaintenanceRequest(
        request.Title,
        request.Description,
        request.Category,
        request.Priority,
        request.PropertyID,
        request.RequestedBy,
        request.ContactEmail,
        request.ContactPhone,
        request.Location,
        request.AccessInstructions,
        request.ImageURLs,
        tenantID,
        request.RequestedBy,
    )
    if err != nil {
        return nil, fmt.Errorf("failed to create maintenance request: %w", err)
    }
    
    // 3. Check for emergency
    if request.IsEmergency {
        maintenanceRequest.MarkAsEmergency(request.EmergencyLevel)
        // Auto-approve emergency requests
        maintenanceRequest.Status = MaintenanceRequestStatusApproved
    }
    
    // 4. Persist to repository
    if err := s.maintenanceRequestRepo.Create(ctx, maintenanceRequest); err != nil {
        return nil, fmt.Errorf("failed to save maintenance request: %w", err)
    }
    
    // 5. Publish domain event
    s.eventPublisher.Publish(MaintenanceRequestCreatedEvent{
        RequestID:   maintenanceRequest.ID,
        PropertyID:  maintenanceRequest.PropertyID,
        TenantID:    tenantID,
        Priority:    maintenanceRequest.Priority,
        IsEmergency: maintenanceRequest.IsEmergency,
        CreatedAt:   time.Now(),
    })
    
    // 6. If emergency, create immediate work order
    if maintenanceRequest.IsEmergency {
        s.createEmergencyWorkOrder(ctx, maintenanceRequest, tenantID)
    }
    
    return maintenanceRequest, nil
}
```

##### ApproveMaintenanceRequest
```go
func (s *MaintenanceRequestService) ApproveMaintenanceRequest(
    ctx context.Context,
    requestID, approverID, tenantID domain.ID,
    budgetLimit *domain.Money,
) (*MaintenanceRequest, error) {
    // 1. Retrieve request with tenant validation
    request, err := s.maintenanceRequestRepo.GetByIDWithTenant(ctx, requestID, tenantID)
    if err != nil {
        return nil, fmt.Errorf("failed to get maintenance request: %w", err)
    }
    
    // 2. Apply business rule
    if err := request.Approve(approverID); err != nil {
        return nil, fmt.Errorf("failed to approve request: %w", err)
    }
    
    // 3. Set budget limit if provided
    if budgetLimit != nil {
        request.BudgetLimit = budgetLimit
    }
    
    // 4. Update in repository
    if err := s.maintenanceRequestRepo.Update(ctx, request); err != nil {
        return nil, fmt.Errorf("failed to update maintenance request: %w", err)
    }
    
    // 5. Publish event
    s.eventPublisher.Publish(MaintenanceRequestApprovedEvent{
        RequestID:   requestID,
        ApprovedBy:  approverID,
        ApprovedAt:  time.Now(),
        BudgetLimit: budgetLimit,
    })
    
    // 6. Auto-create work order if configured
    if s.shouldAutoCreateWorkOrder(request) {
        s.createWorkOrderFromRequest(ctx, request, tenantID)
    }
    
    return request, nil
}
```

### WorkOrderService

Manages work order lifecycle and operations.

```go
type WorkOrderService struct {
    workOrderRepo          WorkOrderRepository
    maintenanceRequestRepo MaintenanceRequestRepository
    contractorRepo         ContractorRepository
    eventPublisher         EventPublisher
}
```

#### Key Methods

##### CreateWorkOrder
```go
func (s *WorkOrderService) CreateWorkOrder(
    ctx context.Context,
    request *CreateWorkOrderDTO,
    tenantID domain.ID,
) (*WorkOrder, error) {
    // 1. Validate maintenance request exists
    maintenanceRequest, err := s.maintenanceRequestRepo.GetByIDWithTenant(
        ctx, request.MaintenanceRequestID, tenantID,
    )
    if err != nil {
        return nil, fmt.Errorf("maintenance request not found: %w", err)
    }
    
    // 2. Ensure request is approved
    if maintenanceRequest.Status != MaintenanceRequestStatusApproved {
        return nil, ErrRequestNotApproved
    }
    
    // 3. Generate work order number
    sequenceNumber, err := s.workOrderRepo.GetNextSequenceNumber(
        ctx, maintenanceRequest.Category, tenantID,
    )
    if err != nil {
        return nil, fmt.Errorf("failed to generate sequence number: %w", err)
    }
    
    workOrderNumber := fmt.Sprintf("WO-%s-%06d", 
        maintenanceRequest.Category, sequenceNumber)
    
    // 4. Create work order
    workOrder := &WorkOrder{
        ID:                   domain.NewID(),
        TenantID:            tenantID,
        WorkOrderNumber:      workOrderNumber,
        MaintenanceRequestID: maintenanceRequest.ID,
        Title:               request.Title,
        Description:         request.Description,
        Type:                request.Type,
        Category:            maintenanceRequest.Category,
        Priority:            maintenanceRequest.Priority,
        Status:              WorkOrderStatusPending,
        PropertyID:          maintenanceRequest.PropertyID,
        Location:            maintenanceRequest.Location,
        EstimatedCost:       request.EstimatedCost,
        EstimatedDuration:   request.EstimatedDuration,
        RequiredSkills:      request.RequiredSkills,
        RequiredParts:       request.RequiredParts,
        CreatedAt:           time.Now(),
        CreatedBy:           request.CreatedBy,
    }
    
    // 5. Save work order
    if err := s.workOrderRepo.Create(ctx, workOrder); err != nil {
        return nil, fmt.Errorf("failed to create work order: %w", err)
    }
    
    // 6. Update maintenance request
    maintenanceRequest.WorkOrderID = &workOrder.ID
    maintenanceRequest.Status = MaintenanceRequestStatusInProgress
    if err := s.maintenanceRequestRepo.Update(ctx, maintenanceRequest); err != nil {
        return nil, fmt.Errorf("failed to update maintenance request: %w", err)
    }
    
    // 7. Publish event
    s.eventPublisher.Publish(WorkOrderCreatedEvent{
        WorkOrderID:  workOrder.ID,
        RequestID:    maintenanceRequest.ID,
        PropertyID:   workOrder.PropertyID,
        Priority:     workOrder.Priority,
        CreatedAt:    time.Now(),
    })
    
    return workOrder, nil
}
```

##### AssignWorkOrder
```go
func (s *WorkOrderService) AssignWorkOrder(
    ctx context.Context,
    workOrderID, contractorID, assignedBy, tenantID domain.ID,
) (*WorkOrder, error) {
    // 1. Get work order
    workOrder, err := s.workOrderRepo.GetByIDWithTenant(ctx, workOrderID, tenantID)
    if err != nil {
        return nil, fmt.Errorf("work order not found: %w", err)
    }
    
    // 2. Get contractor
    contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, contractorID, tenantID)
    if err != nil {
        return nil, fmt.Errorf("contractor not found: %w", err)
    }
    
    // 3. Validate contractor can be assigned
    if err := workOrder.CanBeAssignedTo(contractor); err != nil {
        return nil, fmt.Errorf("cannot assign to contractor: %w", err)
    }
    
    // 4. Check contractor availability
    if workOrder.ScheduledStartDate != nil {
        available := s.checkContractorAvailability(
            ctx, contractor, *workOrder.ScheduledStartDate, *workOrder.ScheduledEndDate,
        )
        if !available {
            return nil, ErrContractorNotAvailable
        }
    }
    
    // 5. Assign work order
    workOrder.AssignedContractorID = &contractorID
    workOrder.AssignedBy = &assignedBy
    workOrder.AssignedAt = timePtr(time.Now())
    workOrder.Status = WorkOrderStatusAssigned
    
    // 6. Update in repository
    if err := s.workOrderRepo.Update(ctx, workOrder); err != nil {
        return nil, fmt.Errorf("failed to update work order: %w", err)
    }
    
    // 7. Update contractor workload
    contractor.CurrentJobCount++
    if err := s.contractorRepo.Update(ctx, contractor); err != nil {
        // Log error but don't fail the assignment
        log.Printf("Failed to update contractor job count: %v", err)
    }
    
    // 8. Publish event
    s.eventPublisher.Publish(WorkOrderAssignedEvent{
        WorkOrderID:  workOrderID,
        ContractorID: contractorID,
        AssignedBy:   assignedBy,
        AssignedAt:   time.Now(),
    })
    
    // 9. Send notification to contractor
    s.notifyContractor(ctx, contractor, workOrder)
    
    return workOrder, nil
}
```

### ContractorService

Manages contractor operations and lifecycle.

```go
type ContractorService struct {
    contractorRepo ContractorRepository
    eventPublisher EventPublisher
}
```

#### Key Methods

##### RegisterContractor
```go
func (s *ContractorService) RegisterContractor(
    ctx context.Context,
    request *RegisterContractorDTO,
    tenantID domain.ID,
) (*Contractor, error) {
    // 1. Validate unique constraints
    existing, err := s.contractorRepo.FindByEmail(ctx, request.Email, tenantID)
    if err == nil && existing != nil {
        return nil, ErrContractorEmailExists
    }
    
    // 2. Create contractor entity
    contractor := &Contractor{
        ID:               domain.NewID(),
        TenantID:        tenantID,
        CompanyName:     request.CompanyName,
        ContactPerson:   request.ContactPerson,
        Email:          request.Email,
        Phone:          request.Phone,
        Address:        request.Address,
        Specialties:    request.Specialties,
        ServiceAreas:   request.ServiceAreas,
        Certifications: request.Certifications,
        Insurance:      request.Insurance,
        HourlyRate:     request.HourlyRate,
        Status:         ContractorStatusOnboarding,
        Rating:         0,
        CreatedAt:      time.Now(),
        CreatedBy:      request.CreatedBy,
    }
    
    // 3. Validate certifications
    if err := s.validateCertifications(contractor.Certifications); err != nil {
        return nil, fmt.Errorf("certification validation failed: %w", err)
    }
    
    // 4. Validate insurance
    if err := s.validateInsurance(contractor.Insurance); err != nil {
        return nil, fmt.Errorf("insurance validation failed: %w", err)
    }
    
    // 5. Save contractor
    if err := s.contractorRepo.Create(ctx, contractor); err != nil {
        return nil, fmt.Errorf("failed to create contractor: %w", err)
    }
    
    // 6. Start onboarding process
    s.startOnboardingProcess(ctx, contractor)
    
    // 7. Publish event
    s.eventPublisher.Publish(ContractorRegisteredEvent{
        ContractorID: contractor.ID,
        CompanyName:  contractor.CompanyName,
        Specialties:  contractor.Specialties,
        RegisteredAt: time.Now(),
    })
    
    return contractor, nil
}
```

### Advanced Services

#### ContractorSelectionService

Intelligent contractor matching and selection.

```go
type ContractorSelectionService struct {
    contractorRepo ContractorRepository
    workOrderRepo  WorkOrderRepository
}

func (s *ContractorSelectionService) FindBestContractors(
    ctx context.Context,
    criteria SelectionCriteria,
    tenantID domain.ID,
    limit int,
) ([]*ContractorMatch, error) {
    // 1. Get all active contractors
    contractors, err := s.contractorRepo.FindActive(ctx, tenantID)
    if err != nil {
        return nil, err
    }
    
    // 2. Filter by basic requirements
    eligible := s.filterEligibleContractors(contractors, criteria)
    
    // 3. Score each contractor
    matches := make([]*ContractorMatch, 0, len(eligible))
    for _, contractor := range eligible {
        score := s.calculateContractorScore(contractor, criteria)
        matches = append(matches, &ContractorMatch{
            Contractor: contractor,
            Score:     score,
            Factors:   s.getScoreFactors(contractor, criteria),
        })
    }
    
    // 4. Sort by score
    sort.Slice(matches, func(i, j int) bool {
        return matches[i].Score > matches[j].Score
    })
    
    // 5. Return top matches
    if len(matches) > limit {
        matches = matches[:limit]
    }
    
    return matches, nil
}

func (s *ContractorSelectionService) calculateContractorScore(
    contractor *Contractor,
    criteria SelectionCriteria,
) float64 {
    score := 0.0
    
    // Specialty match (30%)
    if contractor.HasSpecialty(criteria.Category) {
        score += 30.0
    }
    
    // Rating (20%)
    score += contractor.Rating * 4.0 // Max 20 points
    
    // Availability (15%)
    if contractor.IsAvailable(criteria.StartDate, criteria.EndDate) {
        score += 15.0
    }
    
    // Response time (10%)
    if contractor.AverageResponseTime < 2 {
        score += 10.0
    } else if contractor.AverageResponseTime < 4 {
        score += 5.0
    }
    
    // Location proximity (10%)
    distance := s.calculateDistance(contractor.Address, criteria.Location)
    if distance < 5 {
        score += 10.0
    } else if distance < 10 {
        score += 5.0
    }
    
    // Workload (10%)
    workloadRatio := float64(contractor.CurrentJobCount) / float64(contractor.MaxConcurrentJobs)
    if workloadRatio < 0.5 {
        score += 10.0
    } else if workloadRatio < 0.75 {
        score += 5.0
    }
    
    // Emergency capability (5%)
    if criteria.IsEmergency && contractor.EmergencyAvailable {
        score += 5.0
    }
    
    return score
}
```

#### PreventiveMaintenanceService

Manages preventive maintenance schedules and execution.

```go
type PreventiveMaintenanceService struct {
    workOrderRepo      WorkOrderRepository
    contractorRepo     ContractorRepository
    schedulerService   *WorkOrderSchedulerService
    eventPublisher     EventPublisher
}

func (s *PreventiveMaintenanceService) CreatePreventiveSchedule(
    ctx context.Context,
    request *CreatePreventiveScheduleDTO,
    tenantID domain.ID,
) (*PreventiveMaintenanceSchedule, error) {
    schedule := &PreventiveMaintenanceSchedule{
        ID:                domain.NewID(),
        TenantID:         tenantID,
        Name:             request.Name,
        Description:      request.Description,
        PropertyID:       request.PropertyID,
        Category:         request.Category,
        RecurrencePattern: request.RecurrencePattern,
        Frequency:        request.Frequency,
        StartDate:        request.StartDate,
        EndDate:          request.EndDate,
        EstimatedDuration: request.EstimatedDuration,
        EstimatedCost:    request.EstimatedCost,
        ChecklistItems:   request.ChecklistItems,
        IsActive:         true,
        CreatedAt:        time.Now(),
    }
    
    // Calculate next execution date
    schedule.NextExecutionDate = s.calculateNextExecutionDate(
        schedule.StartDate,
        schedule.RecurrencePattern,
        schedule.Frequency,
    )
    
    // Save schedule
    if err := s.scheduleRepo.Create(ctx, schedule); err != nil {
        return nil, err
    }
    
    // Create initial work order if start date is soon
    if schedule.NextExecutionDate.Before(time.Now().AddDate(0, 0, 7)) {
        s.generateWorkOrderFromSchedule(ctx, schedule, tenantID)
    }
    
    return schedule, nil
}

func (s *PreventiveMaintenanceService) ExecutePreventiveMaintenance(
    ctx context.Context,
    scheduleID, executorID, tenantID domain.ID,
    execution *PreventiveExecutionDTO,
) (*PreventiveExecutionRecord, error) {
    // 1. Get schedule
    schedule, err := s.scheduleRepo.GetByIDWithTenant(ctx, scheduleID, tenantID)
    if err != nil {
        return nil, err
    }
    
    // 2. Create execution record
    record := &PreventiveExecutionRecord{
        ID:              domain.NewID(),
        ScheduleID:      scheduleID,
        ExecutionDate:   execution.ExecutionDate,
        ExecutedBy:      executorID,
        ChecklistResults: execution.ChecklistResults,
        IssuesFound:     execution.IssuesFound,
        ActualDuration:  execution.ActualDuration,
        ActualCost:      execution.ActualCost,
        Notes:           execution.Notes,
        PhotoURLs:       execution.PhotoURLs,
        Status:          "completed",
        CreatedAt:       time.Now(),
    }
    
    // 3. Analyze effectiveness
    effectiveness := s.analyzeMaintenanceEffectiveness(schedule, record)
    record.EffectivenessScore = effectiveness.Score
    record.Recommendations = effectiveness.Recommendations
    
    // 4. Save execution record
    if err := s.executionRepo.Create(ctx, record); err != nil {
        return nil, err
    }
    
    // 5. Update schedule
    schedule.LastExecutionDate = &execution.ExecutionDate
    schedule.ExecutionCount++
    schedule.NextExecutionDate = s.calculateNextExecutionDate(
        execution.ExecutionDate,
        schedule.RecurrencePattern,
        schedule.Frequency,
    )
    
    if err := s.scheduleRepo.Update(ctx, schedule); err != nil {
        return nil, err
    }
    
    // 6. Create follow-up work orders if issues found
    for _, issue := range execution.IssuesFound {
        if issue.RequiresWorkOrder {
            s.createWorkOrderFromIssue(ctx, issue, schedule, tenantID)
        }
    }
    
    // 7. Generate next preventive work order
    s.generateWorkOrderFromSchedule(ctx, schedule, tenantID)
    
    return record, nil
}
```

#### ReportingService

Generates comprehensive reports and analytics.

```go
type ReportingService struct {
    maintenanceRequestRepo MaintenanceRequestRepository
    workOrderRepo         WorkOrderRepository
    contractorRepo        ContractorRepository
}

func (s *ReportingService) GenerateMaintenanceReport(
    ctx context.Context,
    request *GenerateReportRequest,
    tenantID domain.ID,
) (*MaintenanceReport, error) {
    // 1. Gather data
    requests, err := s.maintenanceRequestRepo.FindByDateRange(
        ctx, request.StartDate, request.EndDate, tenantID,
    )
    if err != nil {
        return nil, err
    }
    
    workOrders, err := s.workOrderRepo.FindByDateRange(
        ctx, request.StartDate, request.EndDate, tenantID,
    )
    if err != nil {
        return nil, err
    }
    
    contractors, err := s.contractorRepo.FindAll(ctx, tenantID)
    if err != nil {
        return nil, err
    }
    
    // 2. Build report structure
    report := &MaintenanceReport{
        ReportID:    domain.NewID(),
        TenantID:    tenantID,
        ReportType:  request.ReportType,
        StartDate:   request.StartDate,
        EndDate:     request.EndDate,
        GeneratedAt: time.Now(),
        GeneratedBy: request.GeneratedBy,
    }
    
    // 3. Calculate metrics based on report type
    switch request.ReportType {
    case ReportTypeComprehensive:
        s.generateComprehensiveMetrics(report, requests, workOrders, contractors)
    case ReportTypeFinancial:
        s.generateFinancialMetrics(report, workOrders)
    case ReportTypePerformance:
        s.generatePerformanceMetrics(report, requests, workOrders, contractors)
    case ReportTypePropertyBased:
        s.generatePropertyMetrics(report, requests, workOrders, request.PropertyIDs)
    }
    
    // 4. Generate insights and recommendations
    report.Insights = s.generateInsights(requests, workOrders)
    report.Recommendations = s.generateRecommendations(report.Insights)
    
    // 5. Save report for future reference
    if err := s.reportRepo.Save(ctx, report); err != nil {
        // Log error but don't fail report generation
        log.Printf("Failed to save report: %v", err)
    }
    
    return report, nil
}
```

## Service Patterns

### Transaction Management

```go
func (s *MaintenanceRequestService) CompleteRequestWithWorkOrder(
    ctx context.Context,
    requestID, workOrderID, completedBy, tenantID domain.ID,
) error {
    return s.db.Transaction(func(tx *gorm.DB) error {
        // Use transaction-scoped repositories
        requestRepo := NewMaintenanceRequestRepository(tx)
        workOrderRepo := NewWorkOrderRepository(tx)
        
        // 1. Complete work order
        workOrder, err := workOrderRepo.GetByIDWithTenant(ctx, workOrderID, tenantID)
        if err != nil {
            return err
        }
        
        workOrder.Status = WorkOrderStatusCompleted
        workOrder.CompletedBy = &completedBy
        workOrder.ActualEndDate = timePtr(time.Now())
        
        if err := workOrderRepo.Update(ctx, workOrder); err != nil {
            return err
        }
        
        // 2. Complete maintenance request
        request, err := requestRepo.GetByIDWithTenant(ctx, requestID, tenantID)
        if err != nil {
            return err
        }
        
        if err := request.Complete(workOrder.CompletionNotes); err != nil {
            return err
        }
        
        if err := requestRepo.Update(ctx, request); err != nil {
            return err
        }
        
        return nil
    })
}
```

### Error Handling

```go
type ServiceError struct {
    Code    string
    Message string
    Details map[string]interface{}
}

func (e ServiceError) Error() string {
    return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Common service errors
var (
    ErrRequestNotFound = ServiceError{
        Code:    "MAINT_001",
        Message: "Maintenance request not found",
    }
    
    ErrRequestNotApproved = ServiceError{
        Code:    "MAINT_002",
        Message: "Maintenance request must be approved before creating work order",
    }
    
    ErrContractorNotAvailable = ServiceError{
        Code:    "MAINT_003",
        Message: "Contractor is not available for the scheduled time",
    }
    
    ErrBudgetExceeded = ServiceError{
        Code:    "MAINT_004",
        Message: "Work order cost exceeds approved budget",
    }
)

// Error handling in service
func (s *WorkOrderService) handleError(err error) error {
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return ErrWorkOrderNotFound
    }
    
    if domainErr, ok := err.(domain.DomainError); ok {
        return ServiceError{
            Code:    "DOMAIN_ERROR",
            Message: domainErr.Error(),
            Details: domainErr.Details(),
        }
    }
    
    return fmt.Errorf("internal service error: %w", err)
}
```

### Caching Strategy

```go
type CachedMaintenanceRequestService struct {
    *MaintenanceRequestService
    cache cache.Cache
}

func (s *CachedMaintenanceRequestService) GetByID(
    ctx context.Context,
    id, tenantID domain.ID,
) (*MaintenanceRequest, error) {
    // Try cache first
    cacheKey := fmt.Sprintf("request:%s:%s", tenantID, id)
    
    if cached, found := s.cache.Get(cacheKey); found {
        return cached.(*MaintenanceRequest), nil
    }
    
    // Fetch from database
    request, err := s.MaintenanceRequestService.GetByID(ctx, id, tenantID)
    if err != nil {
        return nil, err
    }
    
    // Cache for 5 minutes
    s.cache.Set(cacheKey, request, 5*time.Minute)
    
    return request, nil
}

func (s *CachedMaintenanceRequestService) InvalidateCache(id, tenantID domain.ID) {
    cacheKey := fmt.Sprintf("request:%s:%s", tenantID, id)
    s.cache.Delete(cacheKey)
}
```

### Async Processing

```go
type AsyncWorkOrderService struct {
    *WorkOrderService
    taskQueue queue.Queue
}

func (s *AsyncWorkOrderService) ScheduleBatchWorkOrders(
    ctx context.Context,
    workOrderIDs []domain.ID,
    strategy SchedulingStrategy,
    tenantID domain.ID,
) error {
    // Create async task
    task := &SchedulingTask{
        ID:           domain.NewID(),
        WorkOrderIDs: workOrderIDs,
        Strategy:     strategy,
        TenantID:     tenantID,
        CreatedAt:    time.Now(),
    }
    
    // Queue for processing
    if err := s.taskQueue.Enqueue(task); err != nil {
        return fmt.Errorf("failed to queue scheduling task: %w", err)
    }
    
    // Return immediately
    return nil
}

// Background worker
func (s *AsyncWorkOrderService) ProcessSchedulingTasks(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return
        default:
            task, err := s.taskQueue.Dequeue()
            if err != nil {
                time.Sleep(1 * time.Second)
                continue
            }
            
            if schedulingTask, ok := task.(*SchedulingTask); ok {
                s.processSchedulingTask(ctx, schedulingTask)
            }
        }
    }
}
```

## Service Testing

### Unit Testing

```go
func TestMaintenanceRequestService_CreateMaintenanceRequest(t *testing.T) {
    // Setup
    mockRepo := new(MockMaintenanceRequestRepository)
    mockEventPublisher := new(MockEventPublisher)
    
    service := NewMaintenanceRequestService(
        mockRepo,
        nil, // workOrderRepo not needed
        mockEventPublisher,
    )
    
    // Test data
    request := &CreateMaintenanceRequestDTO{
        Title:       "Test Request",
        Description: "Test Description",
        Category:    MaintenanceCategoryPlumbing,
        Priority:    MaintenancePriorityMedium,
        PropertyID:  testPropertyID,
        RequestedBy: testUserID,
    }
    
    // Expectations
    mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*MaintenanceRequest")).
        Return(nil)
    
    mockEventPublisher.On("Publish", mock.AnythingOfType("MaintenanceRequestCreatedEvent")).
        Return(nil)
    
    // Execute
    result, err := service.CreateMaintenanceRequest(
        context.Background(),
        request,
        testTenantID,
    )
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, result)
    assert.Equal(t, request.Title, result.Title)
    assert.Equal(t, MaintenanceRequestStatusPending, result.Status)
    
    mockRepo.AssertExpectations(t)
    mockEventPublisher.AssertExpectations(t)
}
```

### Integration Testing

```go
func TestWorkOrderService_Integration(t *testing.T) {
    // Setup test database
    db := setupTestDatabase(t)
    defer cleanupDatabase(db)
    
    // Initialize repositories
    requestRepo := NewMaintenanceRequestRepository(db)
    workOrderRepo := NewWorkOrderRepository(db)
    contractorRepo := NewContractorRepository(db)
    
    // Initialize service
    service := NewWorkOrderService(
        workOrderRepo,
        requestRepo,
        contractorRepo,
        NewMockEventPublisher(),
    )
    
    // Create test data
    maintenanceRequest := createTestMaintenanceRequest(t, requestRepo)
    contractor := createTestContractor(t, contractorRepo)
    
    t.Run("CreateWorkOrder", func(t *testing.T) {
        request := &CreateWorkOrderDTO{
            MaintenanceRequestID: maintenanceRequest.ID,
            Title:               "Test Work Order",
            Description:         "Test Description",
            Type:                WorkOrderTypeRepair,
            EstimatedCost:       domain.Money{Amount: 10000, Currency: "XOF"},
            EstimatedDuration:   120,
        }
        
        workOrder, err := service.CreateWorkOrder(
            context.Background(),
            request,
            testTenantID,
        )
        
        assert.NoError(t, err)
        assert.NotNil(t, workOrder)
        assert.Equal(t, WorkOrderStatusPending, workOrder.Status)
    })
    
    t.Run("AssignWorkOrder", func(t *testing.T) {
        // Test assignment logic
    })
}
```

## Best Practices

1. **Single Responsibility**: Each service handles one aggregate
2. **Dependency Injection**: Dependencies are injected, not created
3. **Error Handling**: Consistent error handling with proper context
4. **Logging**: Structured logging with correlation IDs
5. **Metrics**: Track service performance and business metrics
6. **Testing**: Comprehensive unit and integration tests
7. **Documentation**: Clear documentation of business rules
8. **Validation**: Input validation at service boundaries
9. **Transactions**: Proper transaction management for data consistency
10. **Async Processing**: Use queues for long-running operations