# MAAGI Rental Module - Comprehensive Implementation Plan

## 🎯 Overview

The Rental Module is a critical business component that manages the entire rental lifecycle for properties, from listing to lease management, tenant relations, and financial tracking. This plan outlines a robust, test-driven implementation following DDD principles.

## 📋 Current State Analysis

### ✅ **Existing Components**
- **Database Schema**: `rental` schema exists but empty
- **API Design**: Lease endpoints defined in Bruno API collections
- **Financial Integration**: Payment types for `rent`, `rental_commission`, `rental_income` exist
- **Property Integration**: Listings can have status `rented`
- **Multi-tenant Architecture**: Tenant isolation patterns established

### ❌ **Missing Components**
- Domain models and business logic
- Repository implementations
- Application services
- API handlers and routes
- Database tables and migrations
- Test suites
- Documentation

## 🏗️ Architecture Design

### Domain-Driven Design Structure

```
rental/
├── domain/                    # Core business logic
│   ├── entities/
│   │   ├── lease.go           # Lease aggregate root
│   │   ├── rental_agreement.go # Rental agreement entity  
│   │   ├── rent_payment.go    # Rent payment entity
│   │   └── tenant_profile.go  # Tenant profile entity
│   ├── value_objects/
│   │   ├── lease_terms.go     # Lease terms VO
│   │   ├── payment_schedule.go # Payment schedule VO
│   │   └── rental_conditions.go # Rental conditions VO
│   ├── services/             # Domain services
│   │   ├── lease_calculator.go
│   │   └── rent_scheduler.go
│   ├── events/               # Domain events
│   │   ├── lease_created.go
│   │   ├── lease_renewed.go
│   │   └── payment_overdue.go
│   └── repositories/         # Repository interfaces
├── application/              # Application layer
│   ├── services/            # Application services
│   │   ├── lease_service.go
│   │   ├── tenant_service.go
│   │   └── rental_workflow_service.go
│   ├── commands/            # Command handlers
│   └── queries/             # Query handlers
├── infrastructure/          # Infrastructure layer
│   ├── repositories/       # Repository implementations
│   ├── integrations/       # External service integrations
│   └── events/             # Event handlers
└── presentation/           # Presentation layer
    ├── handlers/           # HTTP handlers
    ├── dto/               # Data transfer objects
    └── routes/            # Route definitions
```

## 🔄 Implementation Phases

### **Phase 1: Domain Foundation (Week 1-2)**

#### 1.1 Core Domain Entities

**Lease Aggregate Root**
```go
type Lease struct {
    domain.AggregateRoot
    
    // Basic Information
    PropertyID      domain.ID
    TenantID        domain.ID
    LandlordID      domain.ID
    
    // Financial Terms
    MonthlyRent     domain.Money
    SecurityDeposit domain.Money
    
    // Timeline
    StartDate       time.Time
    EndDate         time.Time
    
    // Terms and Conditions
    LeaseTerms      LeaseTerms
    Status          LeaseStatus
    
    // Relationships
    RentPayments    []RentPayment
    Documents       []LeaseDocument
}
```

**Key Value Objects**
- `LeaseTerms`: Payment day, grace period, late fees, renewal options
- `PaymentSchedule`: Automated payment scheduling logic
- `RentalConditions`: Pet policy, smoking policy, maintenance responsibilities

#### 1.2 Domain Services

**Lease Calculator Service**
```go
type LeaseCalculatorService struct {
    // Calculate prorated rent for partial months
    CalculateProratedRent(lease *Lease, fromDate, toDate time.Time) Money
    
    // Calculate late fees based on lease terms
    CalculateLateFee(lease *Lease, payment *RentPayment) Money
    
    // Calculate early termination costs
    CalculateEarlyTerminationCost(lease *Lease, terminationDate time.Time) Money
}
```

#### 1.3 Domain Events

```go
type LeaseCreatedEvent struct {
    LeaseID     domain.ID
    PropertyID  domain.ID
    TenantID    domain.ID
    StartDate   time.Time
    MonthlyRent Money
}

type PaymentOverdueEvent struct {
    LeaseID     domain.ID
    PaymentID   domain.ID
    DaysOverdue int
    AmountOwed  Money
}
```

### **Phase 2: Infrastructure & Persistence (Week 2-3)**

#### 2.1 Database Schema Design

**Core Tables**
```sql
-- Leases table
CREATE TABLE rental.leases (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    version BIGINT DEFAULT 0,
    
    -- Tenant isolation (CRITICAL)
    tenant_id UUID NOT NULL,
    
    -- Core relationships
    property_id UUID NOT NULL,
    tenant_profile_id UUID NOT NULL,
    landlord_id UUID NOT NULL,
    
    -- Financial terms
    monthly_rent_amount BIGINT NOT NULL,
    monthly_rent_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    security_deposit_amount BIGINT NOT NULL,
    security_deposit_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Timeline
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    signed_date DATE,
    move_in_date DATE,
    move_out_date DATE,
    
    -- Terms (JSONB for flexibility)
    lease_terms JSONB NOT NULL,
    
    -- Status management
    status rental.lease_status NOT NULL DEFAULT 'draft',
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    -- Indexes for performance
    INDEX idx_leases_tenant_status (tenant_id, status),
    INDEX idx_leases_property (tenant_id, property_id),
    INDEX idx_leases_tenant_profile (tenant_id, tenant_profile_id),
    INDEX idx_leases_dates (tenant_id, start_date, end_date),
    
    -- Foreign key constraints
    CONSTRAINT fk_leases_property FOREIGN KEY (property_id) REFERENCES properties(id),
    CONSTRAINT fk_leases_tenant_profile FOREIGN KEY (tenant_profile_id) REFERENCES rental.tenant_profiles(id)
);

-- Tenant Profiles table
CREATE TABLE rental.tenant_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    tenant_id UUID NOT NULL,
    
    -- Personal Information
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL,
    phone VARCHAR(20),
    date_of_birth DATE,
    
    -- Employment Information
    employment_info JSONB,
    
    -- Financial Information
    monthly_income_amount BIGINT,
    monthly_income_currency VARCHAR(3) DEFAULT 'XOF',
    credit_score INTEGER,
    
    -- References
    references JSONB,
    
    -- Documents
    identity_document_url TEXT,
    income_proof_url TEXT,
    
    -- Status
    verification_status rental.verification_status DEFAULT 'pending',
    created_by UUID NOT NULL,
    
    INDEX idx_tenant_profiles_tenant (tenant_id),
    INDEX idx_tenant_profiles_email (email),
    INDEX idx_tenant_profiles_verification (verification_status)
);

-- Rent Payments table
CREATE TABLE rental.rent_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Tenant isolation
    tenant_id UUID NOT NULL,
    
    lease_id UUID NOT NULL,
    
    -- Payment details
    amount_due_amount BIGINT NOT NULL,
    amount_due_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    amount_paid_amount BIGINT DEFAULT 0,
    amount_paid_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Timeline
    due_date DATE NOT NULL,
    paid_date DATE,
    
    -- Status
    payment_status rental.payment_status DEFAULT 'pending',
    payment_method VARCHAR(50),
    
    -- Late fees
    late_fee_amount BIGINT DEFAULT 0,
    late_fee_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Integration with financial module
    financial_transaction_id UUID,
    
    INDEX idx_rent_payments_lease (tenant_id, lease_id),
    INDEX idx_rent_payments_due_date (tenant_id, due_date),
    INDEX idx_rent_payments_status (tenant_id, payment_status),
    
    CONSTRAINT fk_rent_payments_lease FOREIGN KEY (lease_id) REFERENCES rental.leases(id)
);
```

#### 2.2 Repository Implementations

**Lease Repository**
```go
type PostgresLeaseRepository struct {
    db     *gorm.DB
    logger domain.Logger
}

func (r *PostgresLeaseRepository) Create(ctx context.Context, lease *domain.Lease) error {
    // Implement with proper tenant validation
    return r.db.WithContext(ctx).Create(lease).Error
}

func (r *PostgresLeaseRepository) FindByTenantAndStatus(
    ctx context.Context, 
    tenantID domain.ID, 
    status domain.LeaseStatus,
) ([]*domain.Lease, error) {
    // Implement with tenant filtering
}
```

### **Phase 3: Application Services (Week 3-4)**

#### 3.1 Core Application Services

**Lease Service**
```go
type LeaseService struct {
    leaseRepo           domain.LeaseRepository
    tenantRepo          domain.TenantProfileRepository
    propertyService     property.PropertyService
    financialService    financial.PaymentService
    notificationService notification.NotificationService
    eventBus           domain.EventBus
    logger             domain.Logger
}

// Core lease lifecycle operations
func (s *LeaseService) CreateLease(ctx context.Context, req CreateLeaseRequest) (*LeaseResponse, error)
func (s *LeaseService) RenewLease(ctx context.Context, leaseID domain.ID, req RenewLeaseRequest) (*LeaseResponse, error)
func (s *LeaseService) TerminateLease(ctx context.Context, leaseID domain.ID, req TerminateLeaseRequest) error
```

**Rental Workflow Service**
```go
type RentalWorkflowService struct {
    // Orchestrates complex rental processes
    ProcessLeaseApplication(ctx context.Context, req LeaseApplicationRequest) (*WorkflowResponse, error)
    ProcessMoveIn(ctx context.Context, leaseID domain.ID, req MoveInRequest) error
    ProcessMoveOut(ctx context.Context, leaseID domain.ID, req MoveOutRequest) error
    ProcessRentPayment(ctx context.Context, paymentID domain.ID) error
}
```

### **Phase 4: API Layer (Week 4-5)**

#### 4.1 HTTP Handlers

**Lease Handler**
```go
type LeaseHandler struct {
    leaseService    *services.LeaseService
    workflowService *services.RentalWorkflowService
    logger          domain.Logger
}

// RESTful API endpoints
func (h *LeaseHandler) CreateLease(c *gin.Context)        // POST /api/v1/leases
func (h *LeaseHandler) GetLease(c *gin.Context)           // GET /api/v1/leases/:id
func (h *LeaseHandler) ListLeases(c *gin.Context)         // GET /api/v1/leases
func (h *LeaseHandler) UpdateLease(c *gin.Context)        // PUT /api/v1/leases/:id
func (h *LeaseHandler) TerminateLease(c *gin.Context)     // POST /api/v1/leases/:id/terminate
func (h *LeaseHandler) RenewLease(c *gin.Context)         // POST /api/v1/leases/:id/renew
```

#### 4.2 Advanced Endpoints

**Payment Management**
```http
GET    /api/v1/leases/:id/payments           # List rent payments
POST   /api/v1/leases/:id/payments           # Record payment
GET    /api/v1/leases/:id/payments/overdue   # Get overdue payments
```

**Document Management**
```http
POST   /api/v1/leases/:id/documents          # Upload lease documents
GET    /api/v1/leases/:id/documents          # List lease documents
GET    /api/v1/leases/:id/contract           # Generate lease contract
```

### **Phase 5: Integration & Workflows (Week 5-6)**

#### 5.1 Module Integration

**Property Module Integration**
```go
// Update property status when lease is created
func (s *LeaseService) CreateLease(ctx context.Context, req CreateLeaseRequest) (*LeaseResponse, error) {
    // Create lease
    lease, err := s.createLeaseEntity(ctx, req)
    if err != nil {
        return nil, err
    }
    
    // Update property status to 'rented'
    err = s.propertyService.UpdateStatus(ctx, req.PropertyID, property.StatusRented)
    if err != nil {
        // Rollback lease creation
        return nil, fmt.Errorf("failed to update property status: %w", err)
    }
    
    // Publish domain event
    s.eventBus.Publish(domain.LeaseCreatedEvent{LeaseID: lease.ID})
    
    return lease, nil
}
```

**Financial Module Integration**
```go
// Auto-generate rent payment schedules
func (s *LeaseService) generatePaymentSchedule(lease *domain.Lease) error {
    payments := s.calculateMonthlyPayments(lease)
    
    for _, payment := range payments {
        // Create payment record in financial module
        _, err := s.financialService.CreateScheduledPayment(ctx, financial.CreatePaymentRequest{
            Amount:      payment.Amount,
            DueDate:     payment.DueDate,
            PaymentType: "rent",
            LeaseID:     lease.ID,
            TenantID:    lease.TenantID,
        })
        if err != nil {
            return fmt.Errorf("failed to create payment schedule: %w", err)
        }
    }
    
    return nil
}
```

#### 5.2 Event-Driven Workflows

**Automated Notifications**
```go
type RentalEventHandler struct {
    notificationService notification.NotificationService
    emailService        email.EmailService
    smsService         sms.SMSService
}

func (h *RentalEventHandler) HandlePaymentOverdue(event domain.PaymentOverdueEvent) error {
    // Send overdue payment notification to tenant
    notification := notification.CreateNotificationRequest{
        RecipientID: event.TenantID,
        Type:       "payment_overdue",
        Title:      "Rent Payment Overdue",
        Message:    fmt.Sprintf("Your rent payment of %s is %d days overdue", event.AmountOwed, event.DaysOverdue),
        Channel:    []string{"email", "sms", "in_app"},
    }
    
    return h.notificationService.SendNotification(ctx, notification)
}
```

## 🧪 Comprehensive Testing Strategy

### **Unit Testing (Target: 90%+ Coverage)**

#### Domain Testing
```go
// Test lease business logic
func TestLease_CalculateMonthlyPayment(t *testing.T) {
    lease := createTestLease()
    payment := lease.CalculateMonthlyPayment(time.Date(2024, 1, 1))
    
    assert.Equal(t, 500000, payment.Amount.Amount) // 500,000 XOF
    assert.Equal(t, "XOF", payment.Amount.Currency)
}

func TestLease_ApplyLateFee(t *testing.T) {
    lease := createTestLeaseWithLateFeeTerms()
    payment := createOverduePayment(lease, 5) // 5 days overdue
    
    lateFee := lease.ApplyLateFee(payment)
    
    assert.Equal(t, 10000, lateFee.Amount) // 2% of 500,000
}
```

#### Repository Testing
```go
func TestLeaseRepository_Create(t *testing.T) {
    // Test with proper tenant isolation
    lease1 := createTestLease(tenantA.ID)
    lease2 := createTestLease(tenantB.ID)
    
    err1 := repo.Create(ctx, lease1)
    err2 := repo.Create(ctx, lease2)
    
    assert.NoError(t, err1)
    assert.NoError(t, err2)
    
    // Verify tenant isolation
    leasesA, _ := repo.FindByTenant(ctx, tenantA.ID)
    leasesB, _ := repo.FindByTenant(ctx, tenantB.ID)
    
    assert.Len(t, leasesA, 1)
    assert.Len(t, leasesB, 1)
    assert.Equal(t, lease1.ID, leasesA[0].ID)
    assert.Equal(t, lease2.ID, leasesB[0].ID)
}
```

### **Integration Testing**

#### Database Integration
```go
func TestLeaseIntegration_CreateLeaseWithPaymentSchedule(t *testing.T) {
    // Setup test database and services
    db, cleanup := setupTestDatabase(t)
    defer cleanup()
    
    leaseService := setupLeaseService(db)
    
    // Test full lease creation workflow
    req := CreateLeaseRequest{
        PropertyID:      propertyID,
        TenantID:        tenantID,
        MonthlyRent:     Money{Amount: 500000, Currency: "XOF"},
        StartDate:       time.Date(2024, 1, 1),
        EndDate:         time.Date(2024, 12, 31),
    }
    
    lease, err := leaseService.CreateLease(ctx, req)
    assert.NoError(t, err)
    
    // Verify payment schedule was created
    payments, err := leaseService.GetPaymentSchedule(ctx, lease.ID)
    assert.NoError(t, err)
    assert.Len(t, payments, 12) // 12 monthly payments
}
```

#### API Integration
```go
func TestLeaseAPI_FullWorkflow(t *testing.T) {
    server := setupTestServer(t)
    
    // Create lease
    createResp := server.POST("/api/v1/leases").
        WithJSON(createLeaseRequest).
        WithHeader("Authorization", "Bearer "+token).
        Expect().Status(201).JSON().Object()
    
    leaseID := createResp.Value("id").String().NotEmpty().Raw()
    
    // Get lease details
    server.GET("/api/v1/leases/"+leaseID).
        WithHeader("Authorization", "Bearer "+token).
        Expect().Status(200).
        JSON().Object().Value("status").Equal("active")
    
    // Terminate lease
    server.POST("/api/v1/leases/"+leaseID+"/terminate").
        WithJSON(terminateRequest).
        WithHeader("Authorization", "Bearer "+token).
        Expect().Status(200)
}
```

### **Performance Testing**

#### Load Testing
```go
func TestLeaseService_Performance(t *testing.T) {
    service := setupLeaseService()
    
    // Test concurrent lease creation
    concurrency := 100
    leaseCount := 1000
    
    start := time.Now()
    
    var wg sync.WaitGroup
    errors := make(chan error, concurrency)
    
    for i := 0; i < concurrency; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            
            for j := 0; j < leaseCount/concurrency; j++ {
                req := generateCreateLeaseRequest()
                _, err := service.CreateLease(ctx, req)
                if err != nil {
                    errors <- err
                    return
                }
            }
        }()
    }
    
    wg.Wait()
    close(errors)
    
    duration := time.Since(start)
    
    // Verify no errors
    for err := range errors {
        t.Errorf("Concurrent lease creation failed: %v", err)
    }
    
    // Performance assertions
    assert.Less(t, duration, 30*time.Second) // Should complete within 30s
    
    // Verify all leases were created
    count, _ := service.CountLeases(ctx)
    assert.Equal(t, leaseCount, count)
}
```

### **Security Testing**

#### Tenant Isolation Tests
```go
func TestLeaseSecurity_TenantIsolation(t *testing.T) {
    // Create leases for different tenants
    leaseA := createLeaseForTenant(tenantA.ID)
    leaseB := createLeaseForTenant(tenantB.ID)
    
    // Verify tenant A cannot access tenant B's lease
    userClaimsA := &middleware.UserClaims{TenantID: tenantA.ID}
    
    _, err := service.GetLease(ctx, leaseB.ID, userClaimsA)
    assert.Error(t, err)
    assert.IsType(t, &domain.NotFoundError{}, err) // Should return 404, not 403
}

func TestLeaseSecurity_UnauthorizedAccess(t *testing.T) {
    // Test access without proper authentication
    server.GET("/api/v1/leases/"+leaseID).
        Expect().Status(401)
        
    // Test access with invalid token
    server.GET("/api/v1/leases/"+leaseID).
        WithHeader("Authorization", "Bearer invalid-token").
        Expect().Status(401)
}
```

## 📊 Monitoring & Observability

### Key Metrics to Track

**Business Metrics**
- Total active leases
- Average lease duration
- Rental income trends
- Payment collection rates
- Late payment percentages
- Lease renewal rates

**Technical Metrics**
- API response times
- Database query performance
- Event processing latency
- Error rates by endpoint
- Tenant isolation violations

### Alerting Rules

```yaml
# Critical business alerts
- alert: PaymentCollectionRateDropped
  expr: (rent_payments_collected / rent_payments_due) < 0.95
  for: 1h
  labels:
    severity: warning
  annotations:
    summary: "Payment collection rate below 95%"

- alert: LeaseCreationFailures
  expr: lease_creation_errors > 5
  for: 5m
  labels:
    severity: critical
  annotations:
    summary: "High number of lease creation failures"

# Security alerts
- alert: TenantIsolationViolation
  expr: tenant_isolation_violations > 0
  for: 0m
  labels:
    severity: critical
  annotations:
    summary: "CRITICAL: Tenant isolation violation detected"
```

## 📈 Success Criteria

### **Functional Requirements**
- [ ] Complete lease lifecycle management (create, update, renew, terminate)
- [ ] Automated payment scheduling and tracking
- [ ] Multi-tenant security with zero cross-tenant access
- [ ] Integration with property and financial modules
- [ ] Document management for lease agreements
- [ ] Notification system for rent reminders and overdue payments
- [ ] Reporting and analytics dashboard

### **Non-Functional Requirements**
- [ ] API response time < 200ms for 95% of requests
- [ ] Support 10,000+ concurrent users
- [ ] 99.9% uptime availability
- [ ] 90%+ test coverage across all layers
- [ ] Zero data loss during operations
- [ ] Complete audit trail for all operations

### **Security Requirements**
- [ ] Perfect tenant isolation (0 cross-tenant access attempts)
- [ ] Encrypted sensitive data (SSN, banking info)
- [ ] Role-based access control
- [ ] Comprehensive audit logging
- [ ] Compliance with data protection regulations

## 🚀 Deployment Strategy

### **Staging Environment**
1. Deploy to staging with full test data
2. Run end-to-end test suites
3. Performance testing with realistic load
4. Security penetration testing
5. Business user acceptance testing

### **Production Rollout**
1. Blue-green deployment with zero downtime
2. Gradual traffic shifting (10%, 50%, 100%)
3. Real-time monitoring of key metrics
4. Rollback plan ready with automated triggers
5. Post-deployment verification tests

## 📚 Documentation Deliverables

1. **Technical Documentation**
   - Architecture decision records (ADR)
   - API reference documentation
   - Database schema documentation
   - Deployment runbooks

2. **User Documentation**
   - Property manager user guide
   - Tenant portal user guide
   - Administrative interface guide
   - Mobile app documentation

3. **Developer Documentation**
   - Getting started guide
   - Integration guide for other modules
   - Testing guide
   - Troubleshooting guide

This comprehensive plan ensures a robust, scalable, and secure rental module that meets all business requirements while maintaining the highest standards of code quality and system reliability.