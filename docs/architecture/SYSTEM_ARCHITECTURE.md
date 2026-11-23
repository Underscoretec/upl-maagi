# MAAGI Real Estate Management System - Architecture Documentation

## Table of Contents
- [System Overview](#system-overview)
- [Architecture Patterns](#architecture-patterns)
- [Module Structure](#module-structure)
- [Database Architecture](#database-architecture)
- [API Integration Points](#api-integration-points)
- [Authentication & Authorization](#authentication--authorization)
- [Technology Stack](#technology-stack)
- [Deployment Architecture](#deployment-architecture)

## System Overview

MAAGI is a comprehensive real estate management system built with Go, implementing Domain-Driven Design (DDD) principles and Clean Architecture patterns. The system manages the complete real estate workflow from property listings to financial transactions.

### Core Business Capabilities
- **Property Management**: Property creation, management, and documentation
- **Listing Management**: Sales and rental listings with complex JSONB data
- **Viewing Management**: Property viewing scheduling and tracking
- **Financial Management**: Invoice generation, payments, transactions, and commissions
- **User Management**: Authentication, authorization, and role-based access control

## Architecture Patterns

### 1. Domain-Driven Design (DDD)
The system is organized around business domains with clear bounded contexts:

```
internal/modules/
âââ auth/           # Authentication & Authorization domain
âââ property/       # Property management domain
âââ financial/      # Financial transactions domain
âââ shared/         # Shared domain concepts
```

### 2. Clean Architecture Layers
Each module follows clean architecture principles:

```
module/
âââ domain/         # Business entities and rules
âââ application/    # Use cases and business logic
âââ infrastructure/ # Data access and external services
âââ presentation/   # HTTP handlers and DTOs
```

### 3. CQRS Pattern
Command Query Responsibility Segregation is implemented through:
- **Commands**: Create, Update, Delete operations
- **Queries**: Read operations with optimized data structures
- **Event-Driven Communication**: Domain events for cross-module integration

## Module Structure

### Authentication Module (`internal/modules/auth`)
- **Domain**: User, Role, Session, Tenant entities
- **Services**: JWT authentication, role-based authorization
- **Features**: Login, token refresh, permission validation

### Property Module (`internal/modules/property`)
- **Domain**: Property, PropertyImage, PropertyDocument entities
- **Services**: Property CRUD, image management, document handling
- **Features**: Complex property characteristics stored as JSONB

### Listing Module (`internal/modules/property`)
- **Domain**: SalesListing, RentalListing, PropertyViewing entities
- **Services**: Listing management, viewing scheduling
- **Features**: JSONB arrays for marketing channels, utilities, conditions

### Financial Module (`internal/modules/financial`)
- **Domain**: Invoice, Payment, Transaction, Commission, Revenue entities
- **Services**: Invoice generation, payment processing, commission calculation
- **Features**: Multi-currency support, tax calculations, financial reporting

## Database Architecture

### Database Technology
- **PostgreSQL 17** with advanced JSONB support
- **GORM v1.30.1** for ORM with improved JSONB handling
- **UUID** primary keys for all entities
- **Soft deletes** for audit trails

### Key Schema Patterns

#### Multi-Tenancy
All entities include `tenant_id` for data isolation:
```sql
tenant_id UUID NOT NULL REFERENCES tenants(id)
```

#### Audit Fields
Standard audit fields across all tables:
```sql
created_at    TIMESTAMPTZ DEFAULT NOW()
updated_at    TIMESTAMPTZ DEFAULT NOW()
created_by    UUID NOT NULL
updated_by    UUID NOT NULL
version       BIGINT DEFAULT 0
```

#### JSONB Usage
Complex data structures stored as JSONB:
```sql
-- Property characteristics
characteristics JSONB

-- Listing marketing channels
marketing_channels JSONB

-- Financial metadata
metadata JSONB
```

### Critical Schema Fixes Applied
During development, several schema mismatches between Go models and SQL scripts were resolved:

1. **Invoice Address Fields**: Added `client_region`, `billing_region`
2. **Invoice Items**: Added `unit_amount`, `total_amount` for GORM embedding
3. **NOT NULL Constraints**: Relaxed constraints for optional fields
4. **Missing Columns**: Added `contract_id`, `project_id`, `payments`, `tags`

## API Integration Points

### Authentication Flow
```
POST /api/v1/auth/login
Authorization: Bearer <token>
```

### Property Management
```
GET    /api/v1/properties           # List properties
POST   /api/v1/properties           # Create property
GET    /api/v1/properties/{id}      # Get property details
PUT    /api/v1/properties/{id}      # Update property
DELETE /api/v1/properties/{id}      # Delete property
```

### Listing Management
```
GET    /api/v1/listings/sales       # List sales listings
POST   /api/v1/listings/sales       # Create sales listing
GET    /api/v1/listings/rentals     # List rental listings
POST   /api/v1/listings/rentals     # Create rental listing
POST   /api/v1/viewings             # Schedule viewing
```

### Financial Management
```
POST   /api/v1/invoices             # Create invoice
GET    /api/v1/invoices             # List invoices
POST   /api/v1/payments             # Process payment
GET    /api/v1/transactions         # List transactions
GET    /api/v1/commissions          # List commissions
```

## Authentication & Authorization

> **⚠️ Superseded (authorization).** See the authoritative [`authorization.md`](./authorization.md) for the current authz model (RBAC + Casbin, default-on enforcement, persona narrowing, tenant isolation). The content below is retained for historical context and may be out of date.

### JWT Token Structure
```json
{
  "user_id": "uuid",
  "tenant_id": "uuid", 
  "email": "user@example.com",
  "role": "system_admin",
  "exp": 1754956723,
  "iat": 1754953123
}
```

### Role-Based Permissions
- **system_admin**: Full system access
- **property_manager**: Property and listing management
- **agent**: Limited property and financial access
- **owner**: Own property access only

### Permission Matrix
| Resource | Create | Read | Update | Delete |
|----------|--------|------|--------|--------|
| Properties | admin, manager | all | admin, manager | admin |
| Listings | admin, manager, agent | all | admin, manager | admin |
| Financial | admin, manager | admin, manager, owner | admin, manager | admin |

## Technology Stack

### Backend
- **Go 1.24**: Modern Go with improved performance
- **Gin Framework**: HTTP web framework
- **GORM v1.30.1**: ORM with enhanced JSONB support
- **PostgreSQL 17**: Primary database
- **JWT**: Authentication tokens
- **Docker**: Containerization

### Infrastructure
- **Podman/Docker Compose**: Container orchestration
- **NATS**: Event streaming (optional)
- **Redis**: Caching (available)

### Development Tools
- **Air**: Hot reload for development
- **Migration Scripts**: SQL-based database setup
- **Seeding Scripts**: Sample data initialization

## Deployment Architecture

### Container Services
```yaml
services:
  postgres:    # PostgreSQL 17 with alpine
  nats:        # NATS JetStream for events  
  redis:       # Redis for caching
  app:         # Go application server
```

### Environment Configuration
- **Development**: Local Docker compose setup
- **Production**: Environment variables for config
- **Database**: Connection pooling and SSL support

### Health Checks
- **Application**: `/health` endpoint
- **Database**: `/health/db` endpoint
- **Container**: Built-in Docker health checks

## Critical Integration Patterns

### JSONB Data Handling
```go
// Using datatypes.JSON for complex data
type Property struct {
    Characteristics datatypes.JSON `gorm:"type:jsonb"`
}

// Helper conversion functions
func sliceToJSON(slice []string) datatypes.JSON {
    data, _ := json.Marshal(slice)
    return datatypes.JSON(data)
}
```

### Money Handling
```go
// Money stored as cents/centimes
type Money struct {
    Amount   int64  // Amount in smallest currency unit
    Currency string // ISO currency code
}
```

### Event-Driven Communication
```go
// Domain events for cross-module integration
type InvoiceCreatedEvent struct {
    InvoiceID   sharedDomain.ID
    TenantID    sharedDomain.ID
    Amount      Money
    CreatedAt   time.Time
}
```

## Performance Considerations

### Database Optimization
- **Indexes**: Strategic indexes on foreign keys and query patterns
- **JSONB Indexes**: GIN indexes for JSONB field queries
- **Connection Pooling**: Configured GORM connection pool
- **Query Optimization**: Preloading relationships to avoid N+1

### Memory Management
- **Struct Optimization**: Efficient field ordering
- **Context Propagation**: Proper context usage for cancellation
- **Resource Cleanup**: Defer statements for resource management

## Security Features

### Data Protection
- **SQL Injection Prevention**: Parameterized queries via GORM
- **XSS Protection**: Input validation and sanitization
- **CORS Configuration**: Proper cross-origin setup
- **Rate Limiting**: API rate limiting capabilities

### Access Control
- **JWT Validation**: Secure token validation
- **Permission Checking**: Granular permission system
- **Tenant Isolation**: Multi-tenant data segregation
- **Audit Logging**: Comprehensive audit trails

---

*This architecture documentation represents the current state as of the Go 1.24 upgrade and JSONB integration improvements.*