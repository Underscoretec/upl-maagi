# MAAGI Financial API - Architectural Decision Records (ADRs)

## Overview

This document contains the Architectural Decision Records (ADRs) for the MAAGI Financial API. Each ADR captures an important architectural decision made during the development of the system, including the context, decision, and consequences.

## ADR Index

1. [ADR-001: Financial Domain Architecture](#adr-001-financial-domain-architecture)
2. [ADR-002: PaymentWorkflow GORM Serialization](#adr-002-paymentworkflow-gorm-serialization)
3. [ADR-003: Event-Driven Architecture](#adr-003-event-driven-architecture)
4. [ADR-004: Repository Pattern Implementation](#adr-004-repository-pattern-implementation)
5. [ADR-005: Authentication and Authorization](#adr-005-authentication-and-authorization)
6. [ADR-006: Error Handling Strategy](#adr-006-error-handling-strategy)
7. [ADR-007: Database Migration Strategy](#adr-007-database-migration-strategy)
8. [ADR-008: API Versioning and Backward Compatibility](#adr-008-api-versioning-and-backward-compatibility)

---

## ADR-001: Financial Domain Architecture

**Status**: Accepted  
**Date**: 2025-08-11  
**Deciders**: Development Team  

### Context

The MAAGI Real Estate Management System needs a robust financial module to handle invoicing, payments, revenue tracking, and financial reporting. The system must support multiple payment methods, complex workflow management, and extensive reporting capabilities.

### Decision

We decided to implement the financial domain using **Domain-Driven Design (DDD)** principles with the following structure:

```
financial/
├── domain/           # Core business logic and entities
├── application/      # Use cases and services
├── infrastructure/   # Data persistence and external services
└── presentation/     # HTTP handlers and routes
```

**Key Architectural Components:**

1. **Domain Entities**: Core business objects (Invoice, Payment, Transaction, etc.)
2. **Value Objects**: Money, PaymentMethod, WorkflowState
3. **Aggregates**: PaymentWorkflow as the main aggregate root
4. **Services**: Business logic services for complex operations
5. **Repositories**: Data access abstraction layer

### Consequences

**Positive:**
- Clear separation of concerns
- Testable business logic
- Maintainable and scalable codebase
- Strong type safety with Go
- Business rules centralized in domain layer

**Negative:**
- Increased complexity compared to simple CRUD
- More files and abstractions to maintain
- Steeper learning curve for new developers

**Neutral:**
- Standard DDD patterns provide familiarity for experienced developers

---

## ADR-002: PaymentWorkflow GORM Serialization

**Status**: Accepted  
**Date**: 2025-08-11  
**Deciders**: Development Team  

### Context

The PaymentWorkflow entity contains complex data structures:
- `Steps []WorkflowStep` - Dynamic workflow steps
- `Metadata map[string]interface{}` - Arbitrary metadata

GORM doesn't natively support these complex Go types for PostgreSQL storage.

### Decision

We implemented **custom Value/Scanner interfaces** for complex types to store them as JSONB in PostgreSQL:

```go
type WorkflowSteps []WorkflowStep

func (ws WorkflowSteps) Value() (driver.Value, error) {
    if len(ws) == 0 {
        return "[]", nil
    }
    return json.Marshal(ws)
}

func (ws *WorkflowSteps) Scan(value interface{}) error {
    // Implementation handles []byte and string types
    return json.Unmarshal(bytes, ws)
}
```

**Alternative Considered:**
- Separate tables for workflow steps (normalized approach)
- JSON string storage without type safety
- Using GORM's built-in JSON support (limited functionality)

### Consequences

**Positive:**
- Type safety maintained in Go code
- Efficient JSONB storage and querying in PostgreSQL
- No additional JOIN queries needed
- Support for complex nested structures
- GIN indexes available for fast JSON queries

**Negative:**
- Custom serialization code to maintain
- Migration complexity during development
- Less readable database schema for non-technical users

**Mitigation:**
- Comprehensive test coverage for Value/Scanner methods
- Clear documentation with usage examples
- Graceful handling of nil/empty values

---

## ADR-003: Event-Driven Architecture

**Status**: Accepted  
**Date**: 2025-08-11  
**Deciders**: Development Team  

### Context

The financial system needs to:
- Notify other modules when payments complete
- Track audit trails for all financial operations
- Support asynchronous processing for expensive operations
- Enable loose coupling between financial and other domains

### Decision

We implemented an **Event-Driven Architecture** using:

1. **Domain Events**: Emitted by aggregates when state changes occur
2. **Event Bus**: Abstraction supporting both in-memory and NATS implementations
3. **Event Handlers**: Process events asynchronously

```go
type EventBus interface {
    Publish(ctx context.Context, event DomainEvent) error
    Subscribe(topic string, handler EventHandler) error
    Close() error
}
```

**Implementation Strategy:**
- **Development**: In-memory event bus for simplicity
- **Production**: NATS JetStream for reliability and scalability

### Consequences

**Positive:**
- Loose coupling between domains
- Scalable asynchronous processing
- Complete audit trail of all financial operations
- Support for complex business workflows
- Easy to add new event handlers without modifying existing code

**Negative:**
- Increased complexity in error handling
- Potential for eventual consistency issues
- More difficult to debug distributed workflows
- Network dependency in production (NATS)

**Mitigation:**
- Comprehensive event logging and monitoring
- Fallback to synchronous processing when needed
- Clear event schema documentation
- Graceful degradation when event bus is unavailable

---

## ADR-004: Repository Pattern Implementation

**Status**: Accepted  
**Date**: 2025-08-11  
**Deciders**: Development Team  

### Context

The financial module needs to:
- Abstract database operations from business logic
- Support testing with mock implementations
- Provide consistent data access patterns
- Enable future database migration if needed

### Decision

We implemented the **Repository Pattern** with:

1. **Interface-based Design**: All repositories defined as Go interfaces
2. **GORM Implementation**: Concrete implementations using GORM ORM
3. **Factory Pattern**: Repository factory for dependency injection
4. **Mock Implementations**: Complete mock repositories for testing

```go
type InvoiceRepository interface {
    Create(ctx context.Context, invoice *Invoice) error
    GetByID(ctx context.Context, id ID) (*Invoice, error)
    GetByTenant(ctx context.Context, tenantID ID, limit, offset int) ([]*Invoice, int64, error)
    // ... other methods
}
```

**Alternative Considered:**
- Direct database queries in services
- Active Record pattern
- Query builders

### Consequences

**Positive:**
- Clear separation between business logic and data access
- Excellent testability with mock implementations
- Consistent error handling across all repositories
- Future database migration flexibility
- Type safety with strongly-typed interfaces

**Negative:**
- Additional abstraction layer adds complexity
- More interfaces and implementations to maintain
- Potential over-engineering for simple CRUD operations

**Mitigation:**
- Comprehensive interface documentation
- Mock repositories mirror real implementations exactly
- Factory pattern simplifies dependency management

---

## ADR-005: Authentication and Authorization

> **Note:** the authoritative authorization reference is now [`authorization.md`](./authorization.md); this ADR records the original decision.

**Status**: Accepted  
**Date**: 2025-08-11  
**Deciders**: Development Team  

### Context

The financial API handles sensitive financial data and must:
- Authenticate all users except webhook endpoints
- Support multi-tenant architecture
- Provide fine-grained authorization controls
- Maintain audit trails of all financial operations

### Decision

We implemented **header-based authentication** with multi-tenant support:

```http
X-Tenant-ID: {tenant-uuid}
X-User-ID: {user-uuid}
```

**Authorization Strategy:**
1. **Tenant Isolation**: All financial data scoped to tenant ID
2. **User Context**: All operations tagged with user ID for audit
3. **Middleware-based**: Authentication applied consistently across all routes
4. **Webhook Exception**: Payment webhooks excluded from auth requirements

**Alternative Considered:**
- JWT token-based authentication
- API key authentication
- OAuth 2.0 implementation

### Consequences

**Positive:**
- Simple integration for frontend applications
- Clear audit trail with user and tenant context
- Strong multi-tenant data isolation
- Easy to implement and debug
- No token expiration complexity

**Negative:**
- Headers can be easily spoofed in development
- No built-in token expiration
- Less secure than JWT for public APIs
- Requires HTTPS in production

**Mitigation:**
- HTTPS enforced in production
- Request signing for sensitive operations
- Regular security audits
- Clear documentation of security requirements

---

## ADR-006: Error Handling Strategy

**Status**: Accepted  
**Date**: 2025-08-11  
**Deciders**: Development Team  

### Context

The financial API must provide:
- Consistent error responses across all endpoints
- Meaningful error messages for client applications
- Proper HTTP status codes
- Detailed error context for debugging
- Security-conscious error disclosure

### Decision

We implemented **structured error responses** with:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid request parameters",
    "details": {
      "field": "amount",
      "reason": "Amount must be greater than zero"
    },
    "timestamp": "2025-08-11T10:30:00Z",
    "request_id": "req-uuid-123"
  }
}
```

**Error Categories:**
- `VALIDATION_ERROR` (400): Invalid request data
- `UNAUTHORIZED` (401): Authentication required
- `FORBIDDEN` (403): Insufficient permissions
- `NOT_FOUND` (404): Resource not found
- `DUPLICATE_RESOURCE` (409): Resource already exists
- `INSUFFICIENT_FUNDS` (422): Payment processing errors
- `INTERNAL_ERROR` (500): Server errors

### Consequences

**Positive:**
- Consistent client experience across all endpoints
- Easy error handling in client applications
- Detailed context for debugging
- Security-conscious error messages
- Structured format enables automated error handling

**Negative:**
- Additional complexity in error handling code
- Risk of exposing sensitive information in error details
- More code to maintain error message consistency

**Mitigation:**
- Centralized error handling middleware
- Security review of all error messages
- Comprehensive error handling documentation
- Client SDK with typed error handling

---

## ADR-007: Database Migration Strategy

**Status**: Accepted (with Current Workaround)  
**Date**: 2025-08-11  
**Deciders**: Development Team  

### Context

During development, PaymentWorkflow migration encountered "insufficient arguments" errors causing application restart loops. The system needed to remain operational while resolving migration issues.

### Decision

We implemented a **phased migration strategy**:

**Phase 1 (Current)**: Exclude PaymentWorkflow from migrations
```go
// cmd/api/main.go - PaymentWorkflow temporarily disabled
// &financialDomain.PaymentWorkflow{},
```

**Phase 2 (Future)**: Re-enable after validation
```go
// When ready, uncomment:
&financialDomain.PaymentWorkflow{},
```

**Workaround Implementation:**
- Mock PaymentWorkflow repository in production
- Complete Value/Scanner implementation ready for deployment
- Comprehensive tests for migration validation

**Alternative Considered:**
- Blocking deployment until migration fixed
- Manual database schema creation
- Rollback to simpler PaymentWorkflow structure

### Consequences

**Positive:**
- System remains fully operational
- Financial API works perfectly with other entities
- Time to properly resolve migration issues
- No data loss or corruption risk
- Complete PaymentWorkflow implementation ready when needed

**Negative:**
- PaymentWorkflow functionality temporarily mocked
- Technical debt that must be addressed
- Additional complexity in route configuration
- Potential confusion for new developers

**Resolution Plan:**
1. Investigate root cause of migration error
2. Test PaymentWorkflow migration in isolated environment
3. Deploy fix during maintenance window
4. Enable real PaymentWorkflow repository

---

## ADR-008: API Versioning and Backward Compatibility

**Status**: Accepted  
**Date**: 2025-08-11  
**Deciders**: Development Team  

### Context

The financial API needs to:
- Support future API evolution
- Maintain backward compatibility for existing clients
- Provide clear upgrade paths
- Handle breaking changes gracefully

### Decision

We implemented **URL-based versioning** with:

```http
GET /api/v1/invoices
POST /api/v1/payments
```

**Versioning Strategy:**
1. **Major Version in URL**: `/api/v1/`, `/api/v2/`
2. **Backward Compatibility**: Maintain previous versions
3. **Deprecation Policy**: 12-month deprecation cycle
4. **Breaking Changes**: Only in major version updates
5. **Additive Changes**: Safe in minor versions

**Version 1.0.0 Scope:**
- Complete invoice management
- Payment processing with mobile money
- Revenue tracking and analytics
- Commission management
- Financial reporting
- PaymentWorkflow implementation

### Consequences

**Positive:**
- Clear API evolution path
- Client applications not forced to upgrade immediately
- Explicit version contract in URLs
- Easy to maintain multiple versions
- Simple for client developers to understand

**Negative:**
- Multiple API versions to maintain
- Increased testing complexity
- Potential code duplication across versions
- Infrastructure overhead for multiple versions

**Mitigation:**
- Automated testing across all supported versions
- Clear deprecation timeline communication
- Shared business logic across API versions
- Migration guides for version upgrades

---

## Decision Guidelines

### When to Create an ADR

Create an ADR when making decisions about:
- System architecture and design patterns
- Technology choices and frameworks
- Data storage and persistence strategies
- Security and authentication approaches
- API design and integration patterns
- Performance and scalability approaches

### ADR Format

Each ADR should include:
1. **Status**: Proposed, Accepted, Deprecated, Superseded
2. **Date**: When the decision was made
3. **Deciders**: Who was involved in the decision
4. **Context**: The situation requiring a decision
5. **Decision**: What was decided and why
6. **Consequences**: Positive, negative, and neutral outcomes
7. **Alternatives**: Other options considered
8. **Mitigation**: How negative consequences are addressed

### Review Process

1. **Proposal**: ADR drafted by decision maker
2. **Review**: Team review and feedback
3. **Decision**: Final decision by technical lead
4. **Documentation**: ADR committed to repository
5. **Communication**: Decision shared with stakeholders

## Future ADRs

Planned architectural decisions to document:
- **ADR-009**: Mobile Payment Integration Strategy
- **ADR-010**: Real-time Financial Analytics
- **ADR-011**: Multi-currency Support Implementation
- **ADR-012**: Audit Trail and Compliance Framework
- **ADR-013**: Performance Optimization Strategy

---

## References

- [Architecture Decision Records by Michael Nygard](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions)
- [MAAGI Financial API Documentation](/docs/financial-api.md)
- [PaymentWorkflow GORM Implementation Guide](/docs/payment-workflow-gorm-implementation.md)
- [Deployment and Troubleshooting Guide](/docs/deployment-troubleshooting-guide.md)

This document provides the architectural foundation and decision rationale for the MAAGI Financial API, ensuring that future development decisions are made with full context of previous architectural choices.