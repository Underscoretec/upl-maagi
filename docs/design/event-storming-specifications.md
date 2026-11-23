# MAGGI Real Estate Management System - Event Storming Specifications

## Executive Summary

The MAGGI system is a comprehensive event-driven real estate management platform built as a modular monolith, designed to handle property transactions (sales/purchases) and rental management. This document outlines the domain model, events, commands, and modules identified through event storming sessions.

## 1. Domain Overview

### Core Business Capabilities
- **Property Transaction Management**: Handling property sales and purchases
- **Rental Management**: Managing rental properties, tenants, and lease agreements
- **Financial Management**: Rent collection, owner payments, commission tracking
- **Tax Management**: Property tax tracking and payment management
- **Maintenance Management**: Work orders, repairs, and property maintenance
- **Document Management**: Legal documents, contracts, and compliance tracking

## 2. Module Architecture (Modular Monolith)

### Module Design Principles
- **High Cohesion**: Each module encapsulates related functionality
- **Loose Coupling**: Modules communicate through well-defined interfaces
- **Clear Boundaries**: Each module owns its data and business logic
- **Shared Kernel**: Common domain objects and utilities
- **Internal Events**: Domain events for inter-module communication

### 2.1 Property Management Module
**Purpose**: Manage property inventory and characteristics
**Core Entities**:
- Property (Aggregate Root)
- PropertyDocument
- PropertyImage
- PropertyFeature
**Database Schema**: `property_management`
**API Namespace**: `/api/properties`

### 2.2 Sales Transaction Module
**Purpose**: Handle property sales and purchase transactions
**Core Entities**:
- SalesMandate (Aggregate Root)
- PurchaseRequest
- PropertyListing
- Offer
- Negotiation
**Database Schema**: `sales`
**API Namespace**: `/api/sales`

### 2.3 Rental Management Module
**Purpose**: Manage rental operations and tenant lifecycle
**Core Entities**:
- LeaseAgreement (Aggregate Root)
- Tenant
- RentPayment
- SecurityDeposit
- Inspection
**Database Schema**: `rentals`
**API Namespace**: `/api/rentals`

### 2.4 Owner Management Module
**Purpose**: Manage property owners and their portfolios
**Core Entities**:
- Owner (Aggregate Root)
- ManagementMandate
- OwnerPortfolio
- CommissionAgreement
**Database Schema**: `owners`
**API Namespace**: `/api/owners`

### 2.5 Financial Module
**Purpose**: Handle all financial transactions and accounting
**Core Entities**:
- Account (Aggregate Root)
- Transaction
- Invoice
- Receipt
- MonthlyStatement
- PaymentMethod
**Database Schema**: `financial`
**API Namespace**: `/api/financial`

### 2.6 Tax Management Module
**Purpose**: Manage property taxes and compliance
**Core Entities**:
- TaxAccount (Aggregate Root)
- TaxNotice
- TaxPayment
- TaxDeclaration
- TaxInstallment
**Database Schema**: `tax_management`
**API Namespace**: `/api/taxes`

### 2.7 Maintenance Module
**Purpose**: Handle property maintenance and repairs
**Core Entities**:
- WorkOrder (Aggregate Root)
- MaintenanceRequest
- Contractor
- InventoryReport
- Estimate
**Database Schema**: `maintenance`
**API Namespace**: `/api/maintenance`

### 2.8 Legal & Compliance Module
**Purpose**: Manage legal documents and compliance
**Core Entities**:
- LegalCase (Aggregate Root)
- Document
- CourtProceeding
- ComplianceRecord
**Database Schema**: `legal_compliance`
**API Namespace**: `/api/legal`

### 2.9 Shared Kernel
**Purpose**: Common domain objects and utilities
**Components**:
- Value Objects (Money, Address, ContactInfo)
- Domain Events Interface
- Common Exceptions
- Audit Fields (CreatedAt, UpdatedAt, CreatedBy)
- Base Entity Classes

## 3. Domain Events

### Property Management Events
```
PropertyRegistered
PropertyDetailsUpdated
PropertyDocumentUploaded
PropertyImageAdded
PropertyStatusChanged
PropertyOwnershipTransferred
```

### Sales Transaction Events
```
SalesMandateCreated
SalesMandateExpired
SalesMandateRenewed
PropertyListingPublished
PropertyListingUpdated
PurchaseRequestSubmitted
ViewingScheduled
ViewingCompleted
OfferSubmitted
OfferAccepted
OfferRejected
SaleContractSigned
SaleCompleted
CommissionCalculated
```

### Rental Management Events
```
RentalPropertyListed
TenantApplicationReceived
TenantScreeningCompleted
TenantApproved
TenantRejected
LeaseAgreementCreated
LeaseAgreementSigned
LeaseAgreementRegistered
KeysHandedOver
MoveInInspectionCompleted
RentInvoiceGenerated
RentPaymentReceived
RentPaymentOverdue
LateFeeApplied
LeaseRenewalOffered
LeaseTerminationRequested
MoveOutScheduled
MoveOutInspectionCompleted
SecurityDepositRefunded
SecurityDepositDeducted
TenantMovedOut
```

### Owner Management Events
```
OwnerRegistered
ManagementMandateSigned
ManagementMandateExpired
ManagementMandateRenewed
CommissionRateUpdated
OwnerBankAccountUpdated
OwnerDocumentVerified
MonthlyStatementGenerated
OwnerPaymentProcessed
```

### Financial Events
```
InvoiceGenerated
PaymentReceived
PaymentFailed
RefundProcessed
ExpenseRecorded
CommissionDeducted
BankTransferInitiated
BankTransferCompleted
CashPaymentReceived
MobileMoneyPaymentReceived
AccountStatementGenerated
```

### Tax Management Events
```
TaxNoticeReceived
TaxAssessmentUpdated
TaxPaymentScheduled
TaxInstallmentPaid
TaxPaymentOverdue
PenaltyApplied
TaxDeclarationSubmitted
AmendmentDeclarationFiled
TaxClearanceObtained
```

### Maintenance Events
```
MaintenanceRequestSubmitted
WorkOrderCreated
ContractorAssigned
EstimateProvided
EstimateApproved
EstimateRejected
WorkStarted
WorkCompleted
WorkInspected
WorkAccepted
WorkRejected
MaintenanceExpenseRecorded
```

### Legal & Compliance Events
```
LegalNoticeReceived
CourtSummonsIssued
RentOppositionFiled
PropertySeizureInitiated
ComplianceCheckCompleted
DocumentLegalized
ContractRegistered
```

## 4. Commands

### Property Management Commands
```
RegisterProperty
UpdatePropertyDetails
UploadPropertyDocument
AddPropertyImage
ChangePropertyStatus
TransferPropertyOwnership
```

### Sales Transaction Commands
```
CreateSalesMandate
RenewSalesMandate
PublishPropertyListing
SubmitPurchaseRequest
ScheduleViewing
SubmitOffer
AcceptOffer
RejectOffer
SignSaleContract
CompleteSale
```

### Rental Management Commands
```
ListRentalProperty
SubmitTenantApplication
ApproveTenant
RejectTenant
CreateLeaseAgreement
SignLeaseAgreement
RegisterLeaseAgreement
HandOverKeys
ConductMoveInInspection
GenerateRentInvoice
RecordRentPayment
ApplyLateFee
OfferLeaseRenewal
RequestLeaseTermination
ScheduleMoveOut
ConductMoveOutInspection
RefundSecurityDeposit
DeductFromSecurityDeposit
```

### Owner Management Commands
```
RegisterOwner
SignManagementMandate
RenewManagementMandate
UpdateCommissionRate
UpdateOwnerBankAccount
VerifyOwnerDocument
GenerateMonthlyStatement
ProcessOwnerPayment
```

### Financial Commands
```
GenerateInvoice
RecordPayment
ProcessRefund
RecordExpense
DeductCommission
InitiateBankTransfer
RecordCashPayment
RecordMobileMoneyPayment
GenerateAccountStatement
```

### Tax Management Commands
```
RecordTaxNotice
UpdateTaxAssessment
ScheduleTaxPayment
PayTaxInstallment
ApplyPenalty
SubmitTaxDeclaration
FileAmendmentDeclaration
ObtainTaxClearance
```

### Maintenance Commands
```
SubmitMaintenanceRequest
CreateWorkOrder
AssignContractor
ProvideEstimate
ApproveEstimate
RejectEstimate
StartWork
CompleteWork
InspectWork
AcceptWork
RejectWork
RecordMaintenanceExpense
```

### Legal & Compliance Commands
```
RecordLegalNotice
IssueCourtSummons
FileRentOpposition
InitiatePropertySeizure
CompleteComplianceCheck
LegalizeDocument
RegisterContract
```

## 5. Aggregates and Entity Relationships

### Property Aggregate
```yaml
Property:
  - id: UUID
  - type: PropertyType (Land, Villa, Apartment, Building)
  - address: Address
  - ownerId: UUID
  - status: PropertyStatus
  - documents: PropertyDocument[]
  - images: PropertyImage[]
  - features: PropertyFeatures
  - cadastralReference: string
  
PropertyDocument:
  - id: UUID
  - type: DocumentType
  - documentNumber: string
  - issuedDate: Date
  - expiryDate: Date
  - fileUrl: string
```

### LeaseAgreement Aggregate
```yaml
LeaseAgreement:
  - id: UUID
  - propertyId: UUID
  - tenantId: UUID
  - startDate: Date
  - endDate: Date
  - monthlyRent: Money
  - securityDeposit: Money
  - status: LeaseStatus
  - registrationNumber: string
  - paymentSchedule: PaymentSchedule
  
RentPayment:
  - id: UUID
  - leaseId: UUID
  - dueDate: Date
  - amount: Money
  - paidDate: Date
  - paymentMethod: PaymentMethod
  - status: PaymentStatus
  - lateFees: Money
```

### Owner Aggregate
```yaml
Owner:
  - id: UUID
  - name: string
  - identityDocument: IdentityDocument
  - contactInfo: ContactInfo
  - bankAccounts: BankAccount[]
  - properties: PropertyPortfolio
  - managementMandates: ManagementMandate[]
  
ManagementMandate:
  - id: UUID
  - ownerId: UUID
  - propertyId: UUID
  - startDate: Date
  - endDate: Date
  - commissionRate: Percentage
  - commissionType: CommissionType
  - terms: MandateTerms
```

## 6. Read Models (Projections)

### Owner Dashboard Projection
- Real-time tenant payment status
- Property occupancy rates
- Monthly revenue summary
- Expense breakdown
- Tax payment status
- Maintenance requests status

### Tenant Portal Projection
- Rent payment history
- Current balance
- Lease agreement details
- Maintenance request status
- Document access

### Agency Management Projection
- Portfolio overview
- Commission tracking
- Property vacancy rates
- Tenant screening pipeline
- Financial performance metrics
- Compliance status

## 7. Process Managers / Sagas

### Rental Onboarding Saga
1. Tenant application received
2. Background check initiated
3. Owner approval requested
4. Lease agreement generated
5. Payment collected
6. Contract registration scheduled
7. Keys handover coordinated
8. Move-in inspection arranged
9. Utility transfer facilitated

### Monthly Rent Collection Saga
1. Generate rent invoices (5 days before due)
2. Send payment reminders
3. Process payments on due date
4. Apply late fees after grace period
5. Send overdue notices
6. Escalate to legal if necessary
7. Update owner statements
8. Process owner payouts

### Property Tax Management Saga
1. Receive annual tax notice
2. Calculate quarterly installments
3. Schedule payment reminders
4. Process installment payments
5. Track payment confirmations
6. File amendments if required
7. Update owner statements
8. Maintain compliance records

### Tenant Move-Out Saga
1. Receive termination notice
2. Schedule move-out inspection
3. Coordinate key return
4. Conduct final inspection
5. Calculate deposit deductions
6. Process deposit refund
7. Update property status
8. Initiate re-listing process

## 8. Integration Events (External Systems)

### Banking Integration Events
```
BankTransferRequested
BankTransferConfirmed
BankTransferFailed
AccountBalanceUpdated
```

### Government Integration Events
```
TaxRegistrationSubmitted
TaxPaymentConfirmed
LegalDocumentRegistered
ComplianceReportSubmitted
```

### Payment Gateway Events
```
MobileMoneyPaymentInitiated
MobileMoneyPaymentConfirmed
OnlinePaymentProcessed
PaymentGatewayError
```

### Communication Events
```
SMSNotificationSent
EmailNotificationSent
WhatsAppMessageSent
NotificationDeliveryConfirmed
```

## 9. Inter-Module Communication

### Communication Patterns

#### 9.1 Direct Method Calls (Synchronous)
- Used for read operations within transaction boundaries
- Module exposes service interfaces
- Dependency injection for loose coupling

#### 9.2 Domain Events (Asynchronous)
- Used for notifying other modules of state changes
- In-memory event bus for same-transaction events
- Message queue for background processing

#### 9.3 Database Views
- Read-only views for cross-module queries
- Materialized views for performance
- No direct table access across modules

### Event Structure (Domain Events)
```json
{
  "eventId": "uuid",
  "eventType": "RentPaymentReceived",
  "occurredAt": "2024-01-15T10:00:00Z",
  "aggregateId": "lease-123",
  "aggregateType": "LeaseAgreement",
  "moduleSource": "rental_management",
  "userId": "user-456",
  "metadata": {
    "correlationId": "uuid",
    "tenantId": "tenant-789"
  },
  "payload": {
    "leaseId": "lease-123",
    "amount": 1500.00,
    "paymentDate": "2024-01-15"
  }
}
```

### Module Communication Rules
1. Modules cannot directly access other modules' databases
2. All inter-module communication through defined interfaces
3. Async events for non-critical updates
4. Sync calls only when required for consistency
5. Shared kernel for common domain objects

## 10. Business Rules and Invariants

### Property Management
- A property can only have one active sales mandate at a time
- Property ownership transfer requires legal documentation
- Property status transitions must follow defined workflow

### Rental Management
- Security deposit must equal 2 months' rent
- Lease agreements require registration within 30 days
- Late fees apply after 5-day grace period
- Maximum 10% annual rent increase

### Financial
- Owner payments processed monthly by 10th
- Commission deducted before owner payment
- All transactions require audit trail
- Negative balances trigger alerts

### Tax Management
- Quarterly installments due: Mar 15, Jun 15, Sep 15, Dec 15
- Late payments incur penalties
- Annual declarations required by year-end
- Amendments filed within 90 days of changes

## 11. Security and Compliance Events

### Audit Events
```
UserActionLogged
DataAccessRecorded
PermissionGranted
PermissionRevoked
SuspiciousActivityDetected
```

### Compliance Events
```
GDPRDataRequested
DataRetentionPolicyApplied
ComplianceViolationDetected
AuditReportGenerated
```

## 12. Performance Considerations

### Database Optimization
- Proper indexing strategy per module
- Database connection pooling
- Query optimization and N+1 prevention
- Read replicas for reporting queries

### Caching Strategy
- Application-level caching (Redis)
- Query result caching
- Static data caching
- Cache invalidation through domain events

### Scalability
- Vertical scaling initially (simpler operations)
- Horizontal scaling through load balancing
- Database sharding by tenant if needed
- Async processing for heavy operations

## 13. Monitoring and Observability

### Key Metrics
- Event processing latency
- Command success/failure rates
- Saga completion times
- System throughput
- Error rates by bounded context

### Alerts
- Failed payment processing
- Overdue rent collection
- Tax payment deadlines
- Lease expiration warnings
- System performance degradation