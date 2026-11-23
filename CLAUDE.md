# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

MAAGI is a production-grade real estate management system with a **dual architecture**: a Go backend API following Domain-Driven Design (DDD) and a Vue.js frontend with a sophisticated **unified role-based architecture**. The system features comprehensive role-based access control (RBAC) with 7 distinct UI profiles and adaptive user interfaces.

## Core Architecture

### Backend (Go + DDD)

- **Pattern**: Modular Monolith with Domain-Driven Design
- **Framework**: Go 1.21+ with Gin HTTP framework
- **Database**: PostgreSQL 17 with schema-per-module organization
- **Messaging**: NATS JetStream for event-driven architecture
- **gRPC**: Protocol Buffers with comprehensive service definitions and gradual migration support
- **Auth**: JWT with hybrid RBAC/PBAC authorization system

### Frontend (Vue.js + Role-Based UI)

- **Framework**: Vue 3 with Composition API and TypeScript
- **Architecture**: Unified role-based system with 7 UI profiles
- **State**: Pinia for state management
- **UI**: Tailwind CSS with adaptive, role-aware components
- **i18n**: Vue-i18n with contextual role-based translations (English/French)

### File Storage (S3)

- **Storage Backends**: AWS S3, Garage (self-hosted), MinIO, Local filesystem
- **Architecture**: Storage service abstraction with multiple implementations
- **Security**: Multi-tenant isolation via path-based and metadata validation
- **Encryption**: AES-256 at rest, TLS in transit
- **Features**: Pre-signed URLs, concurrent uploads, checksum verification
- **Migration**: Automated migration tool with resume capability

## Essential Commands

### Backend Development

```bash
# Start all services (PostgreSQL, NATS, Redis, Prometheus, Grafana)
make dev-services

# Run API locally with proper configuration
make run-local

# Run tests
make test              # Unit tests only
make test-integration  # Integration tests
make test-api         # API endpoint tests

# Build and lint
make build            # Build binary
make lint             # Run golangci-lint
make format           # Format code

# Database migrations (using Goose tool)
# Migrations are embedded in the Go binary and run automatically on startup
# For manual migration operations:
# Note: MAAGI uses programmatic Goose integration - see goose_migrator.go

# gRPC Protocol Buffers
make proto-gen            # Generate Go code from .proto files
make proto-lint           # Lint protobuf definitions
make proto-format         # Format .proto files
make proto-clean          # Clean generated code
make buf-setup            # Install required protobuf plugins
```

### Frontend Development

```bash
cd frontend/maagi-ui

# Development server
npm run dev

# Testing
npm run test:unit              # Unit tests with Vitest
npm run test:e2e              # Playwright E2E tests
npm run test:e2e:ui           # Playwright UI mode

# Build and validation
npm run build                 # Production build
npm run type-check           # TypeScript validation
npm run lint                 # ESLint
npm run format               # Prettier

# Run specific E2E test suites
npx playwright test tests/e2e/profiles/admin-dashboard.spec.ts
npx playwright test --project=admin-tests
```

### Environment Configuration

- **Backend**: Uses `.env.local` for local development (localhost connections)
- **Frontend**: Vite handles environment variables automatically
- **Default credentials**: `password123` for all test users

## Database Migrations (Goose)

### Overview

MAAGI uses [Goose](https://github.com/pressly/goose) for database schema management with embedded SQL migrations. Migrations run automatically on application startup and are versioned using timestamp-based filenames.

### Migration System Architecture

- **Embedded Migrations**: All `.sql` files in `internal/infrastructure/database/migrations/` are embedded in the Go binary
- **Automatic Execution**: Migrations run on startup via `GooseStartupCoordinator`
- **Version Tracking**: Uses `goose_db_version` table to track applied migrations
- **Schema-per-Module**: Follows DDD principles with separate schemas (tenant, user_management, property, etc.)
- **Retry Logic**: Built-in retry mechanism for handling temporary database connectivity issues

### Migration File Structure

```
internal/infrastructure/database/migrations/
├── 20250828120000_infrastructure.sql          # Core schemas and extensions
├── 20250828120001_tenant_tables.sql           # Multi-tenancy foundation
├── 20250828120002_user_management_tables.sql  # Auth and user tables
├── 20250828120004_property_tables.sql         # Property management
├── 20250828120006_financial_tables.sql        # Financial operations
├── 20250828120007_rental_tables.sql           # Lease management
├── 20250828120008_maintenance_tables.sql      # Maintenance requests
├── 20250828120009_tax_tables.sql             # Tax management
└── 20250911000001_add_department_id_to_users.sql # Recent schema fixes
```

### Creating New Migrations

#### Manual Creation (Recommended)

```bash
# Create new migration file with timestamp-based naming
# Format: YYYYMMDDHHMMSS_description.sql
cd internal/infrastructure/database/migrations/

# Example: Add new column
touch 20250912000001_add_feature_column.sql

# Edit the file with SQL commands:
# -- Migration: Add feature column
# -- Purpose: Enable new feature functionality
# -- Date: 2025-09-12

# ALTER TABLE schema.table_name
# ADD COLUMN IF NOT EXISTS feature_enabled BOOLEAN DEFAULT false;
```

#### Using Goose CLI (Optional)

```bash
# Install Goose CLI tool
go install github.com/pressly/goose/v3/cmd/goose@latest

# Create new migration
goose -dir internal/infrastructure/database/migrations create add_feature_column sql
```

### Migration Management

#### Programmatic Interface (Primary)

MAAGI uses programmatic Goose integration through `internal/infrastructure/database/goose_migrator.go`:

```go
// Get migration status
status, err := migrator.GetMigrationStatus()

// Run specific operations (normally automatic)
err := migrator.Up()           // Apply all pending migrations
err := migrator.UpByOne()      // Apply next migration only
err := migrator.Down()         // Rollback last migration
err := migrator.DownTo(version) // Rollback to specific version
err := migrator.Reset()        // Rollback all migrations
```

#### Manual Database Operations

```bash
# Apply new migration manually (if needed)
podman exec -i maagi-postgres-dev psql -U maagi_user -d maagi_db < new_migration.sql

# Check current schema version
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c \
  "SELECT version_id, is_applied FROM goose_db_version ORDER BY id DESC LIMIT 5;"

# List all schemas and table counts
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c \
  "SELECT table_schema, COUNT(*) as table_count FROM information_schema.tables
   WHERE table_schema NOT IN ('pg_catalog', 'information_schema', 'public')
   GROUP BY table_schema ORDER BY table_schema;"
```

### Migration Best Practices

#### Schema Design

- **Schema-per-Module**: Each DDD module has its own PostgreSQL schema
- **Idempotent Operations**: Use `IF NOT EXISTS` and `IF EXISTS` clauses
- **Backward Compatibility**: Avoid breaking changes; use graceful transitions
- **Index Creation**: Add performance indexes for foreign keys and query patterns

#### Migration Safety

```sql
-- Example of safe migration structure
-- Migration: Description of changes
-- Purpose: Business reason for the change
-- Date: YYYY-MM-DD

-- Add column safely
ALTER TABLE schema.table_name
ADD COLUMN IF NOT EXISTS new_column_name data_type DEFAULT default_value;

-- Add index with proper naming
CREATE INDEX IF NOT EXISTS idx_table_column_name
ON schema.table_name(column_name);

-- Add foreign key constraint with validation
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables
               WHERE table_schema = 'target_schema'
               AND table_name = 'target_table') THEN
        ALTER TABLE schema.table_name
        ADD CONSTRAINT fk_table_target
        FOREIGN KEY (target_id)
        REFERENCES target_schema.target_table(id)
        ON DELETE SET NULL;
    END IF;
END $$;

-- Add descriptive comments
COMMENT ON COLUMN schema.table_name.new_column_name IS 'Purpose and usage description';
```

### Troubleshooting Migrations

#### Common Issues

```bash
# Issue: Migration fails on startup
# Solution: Check migration syntax and database connectivity
podman logs maagi-postgres-dev | tail -20

# Issue: Schema mismatch errors
# Solution: Verify migration order and dependencies
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c \
  "SELECT schemaname, tablename FROM pg_tables WHERE schemaname NOT IN
   ('pg_catalog', 'information_schema', 'public') ORDER BY schemaname, tablename;"

# Issue: Column does not exist errors (like department_id example)
# Solution: Create targeted migration to add missing column
# See: internal/infrastructure/database/migrations/20250911000001_add_department_id_to_users.sql
```

#### Migration Health Checks

The system includes comprehensive health checks:

- **Database Connectivity**: Verifies connection before migration
- **Version Table**: Ensures `goose_db_version` table exists
- **Critical Tables**: Validates core tables exist after migration
- **Schema Validation**: Confirms expected schemas are present

#### Rollback Procedures

```bash
# Emergency rollback (use with extreme caution)
# This is handled programmatically through GooseMigrator
# Manual rollback should only be done in emergency situations

# Check current version first
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c \
  "SELECT version_id FROM goose_db_version WHERE is_applied = true ORDER BY id DESC LIMIT 1;"

# Note: Production rollbacks require careful planning and testing
```

## gRPC Implementation

### Overview

MAAGI implements a comprehensive gRPC layer alongside REST APIs for high-performance inter-service communication. The gRPC services are designed with gradual migration capabilities and feature flags for production rollouts.

### Protocol Buffer Services

#### Core Services

- **AuthService** (`proto/auth/v1/auth_service.proto`): Authentication and user management
- **AuthorizationService** (`proto/auth/v1/auth_service.proto`): Permission checking and role management
- **RoleManagementService** (`proto/user/v1/role_service.proto`): Unified role-based access control
- **UserService** (`proto/user/v1/user_service.proto`): User CRUD operations
- **PropertyService** (`proto/property/v1/property_service.proto`): Property management
- **PaymentService** (`proto/financial/v1/payment_service.proto`): Financial operations
- **NotificationService** (`proto/notification/v1/notification.proto`): Real-time notifications
- **ListingService** (`proto/listing/v1/listing_service.proto`): Property listings

#### Role Management gRPC Features

- **7 UI Profiles**: ADMIN_DASHBOARD, AGENCY_DASHBOARD, PROPERTY_DASHBOARD, FINANCIAL_DASHBOARD, OWNER_PORTAL, VENDOR_PORTAL, RENTER_PORTAL
- **Role Categories**: SYSTEM, AGENCY, EXTERNAL, SERVICE
- **Permission Categories**: USER_MANAGEMENT, PROPERTY_MANAGEMENT, FINANCIAL_MANAGEMENT, MAINTENANCE, REPORTING, SYSTEM_ADMIN
- **Bulk Operations**: Streaming support for bulk role assignments and revocations
- **Hierarchical Permissions**: Parent-child role relationships with inheritance

### gRPC Development Commands

```bash
# Protocol Buffer Code Generation
make buf-setup            # Install Go protobuf plugins
make proto-gen            # Generate Go code from .proto files using buf
make proto-lint           # Lint .proto files for consistency
make proto-format         # Format .proto files
make proto-clean          # Remove generated code

# gRPC Server Management
./scripts/grpc-integration.sh setup      # Setup gRPC development environment
./scripts/grpc-integration.sh start      # Start gRPC server in development mode
./scripts/grpc-integration.sh test       # Run gRPC integration tests
./scripts/grpc-integration.sh connectivity # Test gRPC server connectivity

# Feature Flag Management
./scripts/grpc-rollout.sh config         # Show current gRPC configuration
./scripts/grpc-rollout.sh enable-server  # Enable gRPC server
./scripts/grpc-rollout.sh start-rollout  # Start gradual traffic migration
./scripts/grpc-rollout.sh health-check   # Check gRPC server health

# Testing gRPC Services
go run test/grpc/notification/notification_client_test_main.go
make test-integration     # Includes gRPC integration tests
```

### gRPC Configuration

#### Feature Flags (`configs/feature_flags.json`)

```json
{
  "grpc_server_enabled": false,    # Enable/disable gRPC server
  "use_grpc_auth": false,          # Use gRPC for auth service calls
  "use_grpc_notify": false,        # Use gRPC for notifications
  "grpc_traffic_percent": 0,       # Percentage of traffic to route via gRPC
  "grpc_server_port": 9090,        # gRPC server port
  "grpc_server_address": "localhost:9090",
  "enable_fallback": true,         # Enable fallback to REST APIs
  "fallback_timeout": "5s",        # Timeout for fallback operations
  "circuit_breaker_threshold": 5   # Circuit breaker failure threshold
}
```

#### Running with gRPC Enabled

```bash
# Enable gRPC server with notification service
USE_GRPC_NOTIFICATION=true GRPC_SERVER_ENABLED=true make run-local

# Enable gRPC with traffic percentage
GRPC_SERVER_ENABLED=true GRPC_TRAFFIC_PERCENT=100 make run-local

# Full gRPC development mode
USE_GRPC_NOTIFICATION=true GRPC_SERVER_ENABLED=true GRPC_TRAFFIC_PERCENT=100 make run-local
```

### gRPC Architecture Patterns

#### Service Implementation

- **Bridge Pattern**: gRPC services bridge to existing domain services
- **Conversion Layer**: Automatic conversion between protobuf and domain models
- **Interceptors**: Logging, metrics, and authentication middleware
- **Connection Management**: Connection pooling and health checking
- **Circuit Breakers**: Automatic fallback to REST APIs on gRPC failures

#### Generated Code Structure

```
internal/grpc/generated/proto/
├── auth/v1/               # Authentication service generated code
├── user/v1/               # User and role management generated code
├── property/v1/           # Property service generated code
├── financial/v1/          # Financial service generated code
├── notification/v1/       # Notification service generated code
└── common/v1/            # Common types and utilities
```

#### Service Implementation Location

```
internal/grpc/server/     # gRPC server and service implementations (registered in server.go)
internal/grpc/bridge/     # Service bridges to domain layer
internal/grpc/client/     # gRPC client implementations
internal/grpc/metrics/    # gRPC metrics collection
```

### gRPC Testing

#### Integration Tests

- **Role Service Tests**: `internal/grpc/test/role_service_integration_test.go`
- **User Management Tests**: `internal/grpc/test/user_management_integration_test.go`
- **End-to-End Migration Tests**: `internal/grpc/test/grpc_migration_e2e_test.go`
- **Client Tests**: `test/grpc/notification/notification_client_test_main.go`

#### Testing Patterns

```bash
# Test gRPC server connectivity
grpc_health_probe -addr=localhost:9090

# Test specific gRPC services with grpcurl
grpcurl -plaintext localhost:9090 list
grpcurl -plaintext localhost:9090 user.v1.RoleManagementService/ListRoles

# Run notification client tests
go run test/grpc/notification/notification_client_test_main.go
```

### gRPC Monitoring & Metrics

#### Prometheus Metrics

- `grpc_server_requests_total`: Total gRPC requests by method and status
- `grpc_server_request_duration`: Request duration histograms
- `grpc_server_message_size_bytes`: Request/response size metrics
- `grpc_server_active_connections`: Active gRPC connections
- `grpc_server_errors_total`: Error count by method and code

#### Grafana Dashboard

- **gRPC Migration Dashboard**: `configs/grafana-dashboard-grpc.json`
- **Working Dashboard**: Includes gRPC metrics alongside REST API metrics
- **Service Health**: gRPC service availability and performance monitoring

#### Health Checks

- **gRPC Health Check**: Standard gRPC health checking protocol implemented
- **Connection Monitoring**: Automatic connection health validation
- **Circuit Breaker Status**: Monitor fallback activation and recovery

## Domain-Driven Design Architecture

### Module Structure

Each business domain follows strict DDD layering:

```
internal/modules/{module}/
├── domain/           # Business logic, entities, value objects
│   ├── {entity}.go   # Domain entities with business rules
│   ├── events.go     # Domain events for integration
│   └── repositories.go # Repository interfaces
├── application/      # Use cases and application services
│   ├── services/     # Application services
│   ├── commands/     # Command handlers (write operations)
│   └── queries/      # Query handlers (read operations)
├── infrastructure/   # External concerns
│   ├── repositories/ # Database implementations
│   └── external/     # Third-party integrations
└── interfaces/       # API layer
    └── http/         # REST endpoint handlers
```

### Key Business Modules

- **auth/user**: Authentication, authorization, user management with unified role system
- **property**: Property management, listings, ownership
- **rental**: Lease agreements, rental operations, tenant management
- **financial**: Payments, invoices, commissions, tax management
- **maintenance**: Work orders, maintenance requests, vendor management
- **reporting**: Analytics, dashboard data, report generation

### Database Schema Organization

PostgreSQL schemas mirror module structure:

- `user_management`: Users, roles, permissions, departments
- `property_management`: Properties, listings, ownership
- `rental_management`: Leases, tenants, rental operations
- `financial_management`: Payments, invoices, commissions
- `maintenance_management`: Work orders, requests, vendors
- `reporting`: Generated reports and analytics

## Configuration Management

### Directory Structure

MAAGI uses a consolidated configuration structure:

**Shared Configs**: `configs/`

- `app/` - Application runtime configuration (development.yaml, production.yaml)
- `features/` - Feature flags and experimental features
- `events/` - Event streaming configuration (NATS)
- `roles/` - RBAC role templates
- `monitoring/` - Shared monitoring configs (Prometheus, Grafana, Loki, Alloy)
- `deployment/` - VPS deployment configs (used by CI/CD)
- `performance/` - Performance tuning

**Service-Specific Configs**: `docker/{service}/`

- `docker/garage/garage.toml` - Garage S3 storage (referenced by CI/CD)
- `docker/frontend/nginx.conf` - Frontend nginx

### CI/CD Integration

Deployment configs in `configs/deployment/` are automatically copied by GitHub Actions workflows:

- `deploy-vps-self-hosted.yml` (staging on rpi5-01, on push to `main`; GitHub environment `staging`)
- `deploy-production-hetzner.yml` (production: Hetzner app + DB servers, manual; GitHub environment `production`)

Changes to these files affect production deployments.

### Configuration Loading

**Go Application**:

- Loads env configs from `configs/app/`
- Feature flags from `configs/features/feature_flags.json`
- Event streams from `configs/events/event_streams.json`
- Role templates from `configs/roles/`

**Docker Compose**:

- Mounts monitoring configs from `configs/monitoring/`
- Service-specific configs from `docker/{service}/`

See `configs/README.md` for complete documentation.

## API Development Guidelines

See details in [CLAUDE-API-GUIDELINES.md](./CLAUDE-API-GUIDELINES.md)

## Unified Role-Based Frontend Architecture

The frontend implements a sophisticated role-based UI system with **7 distinct UI profiles**:

### UI Profiles & Role Categories

```typescript
enum UIProfile {
  ADMIN_DASHBOARD = 'ADMIN_DASHBOARD', // System administration
  AGENCY_DASHBOARD = 'AGENCY_DASHBOARD', // Agency management
  PROPERTY_DASHBOARD = 'PROPERTY_DASHBOARD', // Property operations
  FINANCIAL_DASHBOARD = 'FINANCIAL_DASHBOARD', // Financial oversight
  OWNER_PORTAL = 'OWNER_PORTAL', // Property owner interface
  VENDOR_PORTAL = 'VENDOR_PORTAL', // Service provider workbench
  RENTER_PORTAL = 'RENTER_PORTAL', // Tenant self-service
}
```

### Core Composables

- **`useUserContext()`**: Manages user state, roles, permissions, organization context
- **`useRolePermissions()`**: Handles permission checking and role-based access control
- **`useAdaptiveUI()`**: Responsive design and UI adaptation based on roles/device
- **`useRoleAwareI18n()`**: Context-aware translations with role-specific content

### Adaptive Components

- **`PermissionGuard.vue`**: Conditional rendering based on permissions/roles
- **`RoleAwareComponent.vue`**: Universal wrapper for role-based UI adaptation
- **`AdaptiveNavigation.vue`**: Dynamic navigation menus per UI profile

### Translation Architecture

Role-aware i18n system with contextual translations:

```
src/locales/enhanced/
├── en/                 # English translations
│   ├── navigation.json # Role-specific menu labels
│   ├── dashboard.json  # UI profile-specific dashboard content
│   ├── actions.json    # Context-aware action buttons
│   └── errors.json     # Contextual error messages
└── fr/                 # French translations (complete mirror)
    ├── navigation.json
    ├── dashboard.json
    ├── actions.json
    └── errors.json
```

## Authentication & Authorization System

### Backend RBAC/PBAC Model

The system uses a hybrid approach combining role-based and policy-based access control:

```go
type User struct {
    // Core user data
    Email, FirstName, LastName string

    // Unified Role System
    Roles []Role                    // Multiple roles per user
    PrimaryRoleID *domain.ID       // Main role for UI determination
    DepartmentID *domain.ID        // Organizational structure

    // User preferences
    PreferredLanguage string       // 'en' or 'fr'
    Metadata domain.JSONMap        // Extensible user data
}

type Role struct {
    Name, Slug, Description string
    Category string                // system, agency, external, service
    UIProfile string               // Maps to frontend UI profile
    OrganizationLevel int          // Hierarchy level (1-9)
    Permissions []Permission       // Granular permissions
}
```

### Frontend Permission System

```typescript
// Check permissions in components
const { hasPermission, hasRole, hasAnyRole } = useRolePermissions()

// Conditional rendering
<PermissionGuard
  requires-permission="properties:write"
  requires-role="agency_manager"
  requires-ui-profile="AGENCY_DASHBOARD">
  <CreatePropertyButton />
</PermissionGuard>
```

### Default Test Users

All test users use password: `password123`

**System-Level Users (MAAGI System Administration tenant)**:

- `sysadmin@maagi.com` - Platform Administrator (ADMIN_DASHBOARD)
  - Tenant: `00000000-0000-0000-0000-000000000001` (MAAGI System Administration)
  - Role: Platform Administrator (system-level, cross-tenant access)

**Agency-Level Users (MAAGI Demo Company tenant)**:

- `admin@maagi-demo.com` - Agency Administrator (AGENCY_DASHBOARD)
  - Tenant: `550e8400-e29b-41d4-a716-446655440001` (MAAGI Demo Company)
  - Role: Agency Administrator (full agency access)
- `agency@maagi-demo.com` - Agency Manager (AGENCY_DASHBOARD)
- `finance@maagi-demo.com` - Finance Manager (FINANCIAL_DASHBOARD)
- `property@maagi-demo.com` - Property Manager (PROPERTY_DASHBOARD)
- `owner@maagi-demo.com` - Property Owner (OWNER_PORTAL)
- `vendor@maagi-demo.com` - Service Provider (VENDOR_PORTAL)
- `renter@maagi-demo.com` - Tenant (RENTER_PORTAL)

**Important Notes**:

- System administrators (`sysadmin@maagi.com`) belong to the system tenant and have platform-wide access
- Agency administrators (`admin@maagi-demo.com`) belong to their respective tenant and have full agency-level access
- See `docs/architecture/system-tenant-and-role-architecture.md` for detailed tenant and role alignment rules

## Event-Driven Architecture

The system uses NATS JetStream for domain event communication:

### Publishing Events

```go
// In domain entities
user.AddEvent(NewUserRegisteredEvent(user.ID, user.TenantID, user.Email.String()))

// Events are automatically published by the infrastructure layer
```

### Event Handlers

```go
// Cross-module event handling
func (h *NotificationHandler) HandleUserRegistered(ctx context.Context, event UserRegisteredEvent) error {
    return h.emailService.SendWelcomeEmail(event.Email)
}
```

## Testing Strategy

### Backend Testing

- **Unit Tests**: Domain logic testing with `*_test.go` files alongside source
- **Integration Tests**: Database and external service testing
- **API Tests**: Full HTTP endpoint testing with authentication
- **Repository Tests**: Database interaction validation

### Frontend Testing

- **Unit Tests**: Component and composable testing with Vitest
- **E2E Tests**: Comprehensive Playwright test suite covering:
  - All 7 UI profiles and user journeys
  - Role-based navigation and permissions
  - Cross-browser compatibility (Chrome, Firefox, Safari)
  - Mobile responsiveness and accessibility (WCAG 2.1 AA)
  - Multi-language support and i18n validation

### Key Test Files

```
tests/e2e/
├── auth.setup.ts              # Multi-role authentication setup
├── profiles/                  # Role-specific journey tests
│   ├── admin-dashboard.spec.ts
│   ├── agency-dashboard.spec.ts
│   └── renter-portal.spec.ts
├── adaptive/                  # Component behavior tests
│   ├── navigation.spec.ts
│   └── components.spec.ts
└── performance/               # Performance & accessibility
    ├── load-times.spec.ts
    └── accessibility.spec.ts
```

## Development Workflow

### Making Backend Changes

1. Follow DDD principles: start with domain logic, then application services, then infrastructure
2. **CRITICAL**: Follow API guidelines from `/docs/api/API_GUIDELINES.md` for all HTTP endpoints
   - Use `presentation.SendSuccessResponse()` and `presentation.SendErrorResponse()`
   - Always extract and validate tenant context
   - Follow RESTful URL design principles
   - Include proper error handling and status codes
3. Update database schema via migrations when needed
4. Write domain events for cross-module integration
5. Add comprehensive tests for business logic
6. Update API documentation (Swagger/OpenAPI annotations) if endpoints change

### Making Frontend Changes

1. Consider role-based implications for all UI changes
2. Use adaptive components for role-specific behavior
3. Add appropriate permission guards for new features
4. Update translations in both English and French
5. Test across all UI profiles that should have access
6. Run E2E tests to validate role-based functionality

### Common Patterns

- **New API Endpoint**:
  - Follow handler template from API guidelines
  - Use `presentation.SendSuccessResponse()` and `presentation.SendErrorResponse()`
  - Extract tenant and user context for security
  - Add Swagger/OpenAPI annotations
  - Write tests covering success and error cases
- **New Feature**: Check if it needs role-based access, add permission guards
- **API Changes**:
  - Update both backend handlers and frontend service adapters
  - Ensure response format matches standard wrapper
  - Update OpenAPI documentation
- **Translation Updates**: Always update both `en/` and `fr/` localization files
- **Database Changes**: Create migration script and apply via container exec
- **Role Changes**: Update both backend Role model and frontend UI profile mappings

## Troubleshooting

### Backend Issues

- **Database connection**: Ensure PostgreSQL container is running with `make dev-services`
- **NATS/Redis errors**: Verify all containers are healthy with `podman ps`
- **Permission errors**: Check role assignments and permission mappings in database
- **API 404s**: Verify correct API versioning (`/api/v1/`) in requests

### Frontend Issues

- **Role-based rendering**: Check user context loading and permission composables
- **Translation missing**: Ensure keys exist in both English and French files
- **Navigation issues**: Verify UI profile mapping and route guards
- **E2E test failures**: Check test user authentication setup and mock data

### Performance Considerations

- **Database**: Uses connection pooling and optimized queries
- **Frontend**: Lazy loading, component virtualization, translation caching
- **Load times**: Target <3s for dashboard loading, <4s mobile
- **Bundle size**: Monitor frontend bundle growth, use code splitting
