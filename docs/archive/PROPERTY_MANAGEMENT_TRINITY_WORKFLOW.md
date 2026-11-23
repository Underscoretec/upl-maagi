# Property Management Trinity: Complete Workflow Integration

## Overview

The **Property Management Trinity** represents the core business workflow of MAAGI: **Property → Owner → Rental Tenant**. This document outlines the complete end-to-end integration between these three modules using Event-Driven Architecture (EDA) and Domain-Driven Design (DDD) principles.

## Architecture Components

### 1. **Property Module**
- Property registration and management
- Property ownership tracking
- Listing management
- Property status updates

### 2. **Owner Module** 
- Property owner registration and verification
- Financial statement generation (monthly/quarterly)
- Bi-monthly payment processing (11th and 20th)
- Commission and expense tracking
- Tax management (self-managed vs agency-managed)

### 3. **Rental Module**
- Tenant profile management and verification
- Lease agreement creation and lifecycle
- Rent payment processing
- Property occupancy tracking
- Maintenance request integration

## Complete Workflow Integration

### Phase 1: Property & Owner Setup

```mermaid
sequenceDiagram
    participant PM as Property Manager
    participant PS as Property Service
    participant OS as Owner Service
    
    PM->>PS: Register Property
    PS->>PS: Create Property Record
    PS->>OS: Emit PropertyRegisteredEvent
    
    PM->>OS: Register Property Owner
    OS->>OS: Create Owner Profile
    OS->>OS: Setup Payment Schedule
    OS->>PS: Link Owner to Property
```

**1.1 Property Registration**
```bash
POST /api/v1/properties
{
  "address": "123 Rue de la Paix, Dakar",
  "property_type": "apartment",
  "bedrooms": 3,
  "bathrooms": 2,
  "rent_amount": {
    "amount": 50000000,
    "currency": "XOF"
  }
}
```

**1.2 Owner Registration**
```bash
POST /api/v1/owners
{
  "owner_type": "natural_person",
  "first_name": "Amadou",
  "last_name": "Diallo",
  "email": "amadou.diallo@example.com",
  "tax_management_preference": "agency_managed",
  "default_commission_type": "percentage",
  "default_commission_value": 10.0
}
```

**1.3 Link Owner to Property**
```bash
POST /api/v1/owners/{owner_id}/properties
{
  "property_id": "uuid",
  "ownership_percentage": 100.0,
  "commission_type": "percentage",
  "commission_value": 10.0,
  "management_start_date": "2024-01-01"
}
```

### Phase 2: Tenant Onboarding & Lease Creation

```mermaid
sequenceDiagram
    participant T as Tenant
    participant RS as Rental Service
    participant OS as Owner Service
    participant PS as Property Service
    
    T->>RS: Create Tenant Profile
    RS->>RS: Verify Tenant Information
    T->>RS: Create Lease Application
    RS->>PS: Check Property Availability
    RS->>OS: Emit TenantApplicationEvent
    RS->>RS: Create Active Lease
    RS->>OS: Emit LeaseActivatedEvent
    OS->>OS: Update Property Income Tracking
```

**2.1 Tenant Profile Creation**
```bash
POST /api/v1/rental/tenant-profiles
{
  "tenant_user_id": "uuid",
  "first_name": "Fatou",
  "last_name": "Ndiaye",
  "email": "fatou.ndiaye@example.com",
  "phone": "+221771234567",
  "employment_info": {
    "employer_name": "Sonatel",
    "job_title": "Engineer",
    "monthly_salary": 800000
  },
  "monthly_income": {
    "amount": 80000000,
    "currency": "XOF"
  }
}
```

**2.2 Lease Agreement Creation**
```bash
POST /api/v1/rental/leases
{
  "property_id": "uuid",
  "tenant_id_ref": "uuid",
  "landlord_id": "uuid",
  "monthly_rent": {
    "amount": 50000000,
    "currency": "XOF"
  },
  "security_deposit": {
    "amount": 10000000,
    "currency": "XOF"
  },
  "start_date": "2024-02-01",
  "end_date": "2025-01-31",
  "lease_terms": {
    "payment_due_day": 5,
    "late_fee_rate": 5.0,
    "utilities_included": false
  }
}
```

### Phase 3: Monthly Rent Collection & Owner Payments

```mermaid
sequenceDiagram
    participant T as Tenant
    participant RS as Rental Service
    participant OS as Owner Service
    participant FS as Financial Service
    participant Bank as Bank/Payment
    
    T->>RS: Pay Monthly Rent
    RS->>RS: Process Payment
    RS->>OS: Emit PaymentReceivedEvent
    OS->>OS: Record Rental Income
    OS->>OS: Update Monthly Statement
    
    Note over OS: 11th & 20th of Month
    OS->>FS: Generate Bi-Monthly Payment
    FS->>Bank: Process Owner Payment
    FS->>OS: Emit PaymentProcessedEvent
    OS->>OS: Update Statement Status
```

**3.1 Rent Payment Processing**
```bash
POST /api/v1/rental/payments
{
  "lease_id": "uuid",
  "amount_due": {
    "amount": 50000000,
    "currency": "XOF"
  },
  "due_date": "2024-02-05",
  "payment_method": "orange_money"
}
```

**3.2 Owner Financial Statement Generation**
```bash
POST /api/v1/owners/financial/statements/generate
{
  "year": 2024,
  "month": 2
}
```

**3.3 Bi-Monthly Payment Processing**
```bash
POST /api/v1/owners/financial/payments/bi-monthly
{
  "payment_date": "2024-02-11"
}
```

## Event-Driven Integration Points

### 1. Rental → Owner Events

#### PaymentReceivedEvent → RentCollectedEvent
```go
// Rental Module publishes
type PaymentReceivedEvent struct {
    PaymentID        domain.ID
    LeaseID          domain.ID
    AmountPaid       domain.Money
    PaymentMethod    string
    PaidAt           time.Time
}

// Owner Module receives
type RentCollectedEvent struct {
    PropertyID       domain.ID
    OwnerID          uuid.UUID
    AmountCollected  domain.Money
    CollectionDate   time.Time
}
```

#### LeaseActivatedEvent → PropertyOccupancyChangedEvent
```go
// Updates property status from 'vacant' to 'occupied'
// Triggers monthly statement generation setup
```

#### LeaseTerminatedEvent → VacancyPeriodEvent  
```go
// Handles final settlements and vacancy tracking
// Generates final statement for the owner
```

### 2. Owner → Rental Events

#### OwnerPaymentScheduleUpdatedEvent
```go
// Notifies rental module of owner payment preferences
// Affects rent collection timing and methods
```

#### StatementGeneratedEvent
```go
// Triggers tenant notification about rent collection status
// Updates property financial performance metrics
```

## Database Schema Integration

### Property-Owner Relationship
```sql
-- Owner property ownership
CREATE TABLE owner.property_owners (
    id UUID PRIMARY KEY,
    owner_id UUID REFERENCES owner.owners(id),
    property_id UUID, -- References property module
    ownership_percentage DECIMAL(5,2),
    commission_type owner.commission_type,
    commission_value DECIMAL(8,2),
    management_start_date DATE,
    status VARCHAR(20) DEFAULT 'active'
);
```

### Rental-Property-Owner Chain
```sql
-- Lease connects tenant to property (and indirectly to owner)
CREATE TABLE rental.leases (
    id UUID PRIMARY KEY,
    property_id UUID, -- Links to property module
    tenant_id_ref UUID, -- Links to tenant profile
    monthly_rent JSONB, -- Money object
    start_date DATE,
    end_date DATE,
    status rental.lease_status
);
```

### Financial Flow Tracking
```sql
-- Owner financial statements include rental income
CREATE TABLE owner.owner_rental_incomes (
    id UUID PRIMARY KEY,
    statement_id UUID REFERENCES owner.owner_statements(id),
    property_id UUID, -- Property reference
    lease_id UUID,    -- Lease reference (optional)
    monthly_rent JSONB,
    rent_received JSONB,
    commission_amount JSONB,
    tenant_name VARCHAR(255)
);
```

## API Endpoint Integration

### Complete Workflow API Calls

#### 1. Monthly Rent Collection Workflow
```bash
# Step 1: Process rent payment
POST /api/v1/rental/payments
# Triggers: PaymentReceivedEvent → Owner rental income recording

# Step 2: Check owner statement generation
GET /api/v1/owners/{owner_id}/financial/statements?month=current
# Shows updated rental income from tenant payment

# Step 3: Process bi-monthly owner payments (automated)
POST /api/v1/owners/financial/payments/bi-monthly
# Processes all owners with pending statements
```

#### 2. Property Status Integration
```bash
# When lease becomes active
POST /api/v1/rental/leases/{lease_id}/activate
# Triggers: PropertyOccupancyChangedEvent → Owner income tracking starts

# When lease terminates  
POST /api/v1/rental/leases/{lease_id}/terminate
# Triggers: PropertyVacancyEvent → Owner final settlement
```

#### 3. Cross-Module Reporting
```bash
# Owner financial summary (includes rental data)
GET /api/v1/owners/{owner_id}/financial/summary
{
  "current_balance": 2500000,
  "pending_income": 5000000,
  "active_properties": 3,
  "occupied_properties": 2,
  "monthly_rental_income": 1500000,
  "last_statement_date": "2024-02-01",
  "next_payment_date": "2024-02-20"
}

# Property performance (includes tenant and owner data)
GET /api/v1/properties/{property_id}/performance
{
  "occupancy_rate": 95.5,
  "average_rent": 500000,
  "owner_payments_timely": true,
  "tenant_payment_history": "excellent",
  "maintenance_costs": 125000
}
```

## Testing the Complete Workflow

### Integration Test Scenario
```go
func TestCompletePropertyManagementWorkflow(t *testing.T) {
    // 1. Setup: Create Property + Owner + Tenant
    property := createTestProperty()
    owner := createTestOwner()
    linkOwnerToProperty(owner.ID, property.ID)
    tenant := createTestTenant()
    
    // 2. Create and activate lease
    lease := createTestLease(property.ID, tenant.ID)
    activateLease(lease.ID)
    
    // 3. Process monthly rent payment
    payment := processRentPayment(lease.ID, 500000) // 5000 XOF
    
    // 4. Verify owner receives rental income
    statement := getOwnerStatement(owner.ID, currentMonth)
    assert.Equal(t, 500000, statement.GrossRentalIncome.Amount)
    assert.Equal(t, 50000, statement.AgencyCommission.Amount) // 10%
    assert.Equal(t, 450000, statement.NetAmount.Amount)
    
    // 5. Process bi-monthly owner payment
    processBiMonthlyPayments()
    
    // 6. Verify payment completed
    updatedStatement := getOwnerStatement(owner.ID, currentMonth)
    assert.Equal(t, "paid", updatedStatement.Status)
}
```

### End-to-End API Test
```bash
#!/bin/bash
# Complete Property Management Trinity Test

# 1. Register property
PROPERTY_ID=$(curl -X POST /api/v1/properties -d '{...}' | jq -r '.data.id')

# 2. Register owner  
OWNER_ID=$(curl -X POST /api/v1/owners -d '{...}' | jq -r '.data.id')

# 3. Link owner to property
curl -X POST "/api/v1/owners/$OWNER_ID/properties" -d "{\"property_id\":\"$PROPERTY_ID\"}"

# 4. Create tenant profile
TENANT_ID=$(curl -X POST /api/v1/rental/tenant-profiles -d '{...}' | jq -r '.data.id')

# 5. Create lease
LEASE_ID=$(curl -X POST /api/v1/rental/leases -d "{\"property_id\":\"$PROPERTY_ID\",\"tenant_id_ref\":\"$TENANT_ID\"}" | jq -r '.data.id')

# 6. Activate lease
curl -X POST "/api/v1/rental/leases/$LEASE_ID/activate"

# 7. Process rent payment
curl -X POST /api/v1/rental/payments -d "{\"lease_id\":\"$LEASE_ID\",\"amount_due\":{\"amount\":50000000,\"currency\":\"XOF\"}}"

# 8. Check owner financial statement
curl -X GET "/api/v1/owners/$OWNER_ID/financial/statements?month=$(date +%m)&year=$(date +%Y)"

# 9. Process bi-monthly payments
curl -X POST /api/v1/owners/financial/payments/bi-monthly -d "{\"payment_date\":\"$(date +%Y-%m-11)\"}"

echo "Property Management Trinity workflow test completed!"
```

## Business Value & ROI

### For Property Managers
- **Automated Financial Flow**: Rent collection → Owner payments with zero manual intervention
- **Real-time Tracking**: Complete visibility into property performance and owner relationships
- **Compliance**: Proper tax management and financial reporting

### For Property Owners  
- **Transparency**: Real-time access to rental income and property performance
- **Reliability**: Guaranteed bi-monthly payments with detailed statements
- **Tax Management**: Agency-managed or self-managed tax options

### For Tenants
- **Streamlined Process**: Simple rent payments with automatic landlord notification
- **Digital Records**: Complete payment history and lease documentation
- **Responsive Service**: Integrated maintenance and support requests

## Future Enhancements

### 1. Advanced Analytics
- Predictive vacancy modeling
- Rent optimization recommendations  
- Owner portfolio performance analytics

### 2. Automation Expansion
- Auto-renewal of leases
- Dynamic rent adjustments
- Predictive maintenance scheduling

### 3. Mobile Integration
- Owner mobile dashboard
- Tenant payment app
- Property manager field tools

The Property Management Trinity represents a complete, event-driven property management ecosystem that automates the entire rental income flow while providing transparency and efficiency for all stakeholders.