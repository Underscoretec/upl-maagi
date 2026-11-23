# Quick Start Guide - Agency Configuration Portal Implementation

This guide helps developers quickly get started with implementing the Agency Configuration Portal (Option 2: Modular Dashboard).

## Prerequisites

- Go 1.21+ installed
- Node.js 18+ and npm installed
- PostgreSQL 17 running
- MAAGI development environment set up
- Familiarity with Vue 3 Composition API
- Familiarity with Go and DDD patterns

## Step-by-Step Implementation

### Phase 1: Backend Foundation (Week 1-2)

#### Step 1: Create Database Migrations

```bash
cd internal/infrastructure/database/migrations

# Create new migration files
touch 20251122000001_create_team_invitations.sql
touch 20251122000002_create_notification_schedules.sql
touch 20251122000003_create_communication_channels.sql
touch 20251122000004_create_payment_gateway_config.sql
touch 20251122000005_create_agency_settings.sql
```

Copy the SQL schema definitions from `IMPLEMENTATION_PLAN.md` into each migration file.

#### Step 2: Run Migrations

```bash
# Test migrations in development
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db \
  -c "SELECT version_id FROM goose_db_version ORDER BY id DESC LIMIT 1;"

# Apply migrations
make migrate

# Verify new tables exist
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db \
  -c "SELECT table_name FROM information_schema.tables
      WHERE table_schema = 'configuration_management';"
```

#### Step 3: Create Module Structure

```bash
# Create new configuration module
mkdir -p internal/modules/configuration/{domain,application/services,infrastructure/repositories,presentation/{handlers,routes}}

# Create domain entities
touch internal/modules/configuration/domain/team_invitation.go
touch internal/modules/configuration/domain/notification_schedule.go
touch internal/modules/configuration/domain/payment_gateway_config.go
touch internal/modules/configuration/domain/agency_settings.go
touch internal/modules/configuration/domain/repositories.go
```

#### Step 4: Implement Team Invitation Domain Entity

```go
// File: internal/modules/configuration/domain/team_invitation.go
package domain

import (
    "time"
    "github.com/google/uuid"
)

type InvitationStatus string

const (
    InvitationStatusPending  InvitationStatus = "pending"
    InvitationStatusAccepted InvitationStatus = "accepted"
    InvitationStatusExpired  InvitationStatus = "expired"
    InvitationStatusRevoked  InvitationStatus = "revoked"
)

type TeamInvitation struct {
    ID             uuid.UUID
    TenantID       uuid.UUID
    InvitedByID    uuid.UUID
    Email          string
    RoleID         uuid.UUID
    DepartmentID   *uuid.UUID
    InvitationCode string
    Status         InvitationStatus
    CustomMessage  *string
    InvitedAt      time.Time
    ExpiresAt      time.Time
    AcceptedAt     *time.Time
    RevokedAt      *time.Time
    CreatedAt      time.Time
    UpdatedAt      time.Time
}

// Business methods
func NewTeamInvitation(
    tenantID, invitedByID uuid.UUID,
    email string,
    roleID uuid.UUID,
    departmentID *uuid.UUID,
    customMessage *string,
) (*TeamInvitation, error) {
    // Validation logic
    if email == "" {
        return nil, ErrInvalidEmail
    }

    // Generate unique invitation code
    code := generateInvitationCode()

    // Set expiration (7 days from now)
    expiresAt := time.Now().Add(7 * 24 * time.Hour)

    return &TeamInvitation{
        ID:             uuid.New(),
        TenantID:       tenantID,
        InvitedByID:    invitedByID,
        Email:          email,
        RoleID:         roleID,
        DepartmentID:   departmentID,
        InvitationCode: code,
        Status:         InvitationStatusPending,
        CustomMessage:  customMessage,
        InvitedAt:      time.Now(),
        ExpiresAt:      expiresAt,
        CreatedAt:      time.Now(),
        UpdatedAt:      time.Now(),
    }, nil
}

func (i *TeamInvitation) Revoke() error {
    if i.Status != InvitationStatusPending {
        return ErrInvalidStatus
    }

    now := time.Now()
    i.Status = InvitationStatusRevoked
    i.RevokedAt = &now
    i.UpdatedAt = now

    return nil
}

func (i *TeamInvitation) IsExpired() bool {
    return time.Now().After(i.ExpiresAt)
}

func generateInvitationCode() string {
    // Implementation: Generate unique code (e.g., ABC-DEF-123-XYZ)
    // Use crypto/rand for secure random generation
    return "..." // Implement secure random generation
}
```

#### Step 5: Implement Repository Interface

```go
// File: internal/modules/configuration/domain/repositories.go
package domain

import (
    "context"
    "github.com/google/uuid"
)

type TeamInvitationRepository interface {
    Create(ctx context.Context, invitation *TeamInvitation) error
    GetByID(ctx context.Context, id uuid.UUID) (*TeamInvitation, error)
    GetByCode(ctx context.Context, code string) (*TeamInvitation, error)
    List(ctx context.Context, tenantID uuid.UUID, status *InvitationStatus) ([]*TeamInvitation, error)
    Update(ctx context.Context, invitation *TeamInvitation) error
    Delete(ctx context.Context, id uuid.UUID) error
}

type NotificationScheduleRepository interface {
    // Define methods
}

type CommunicationChannelRepository interface {
    // Define methods
}

type PaymentGatewayRepository interface {
    // Define methods
}

type AgencySettingsRepository interface {
    // Define methods
}
```

#### Step 6: Implement PostgreSQL Repository

```go
// File: internal/modules/configuration/infrastructure/repositories/postgres_invitation_repo.go
package repositories

import (
    "context"
    "database/sql"
    "github.com/google/uuid"
    "your-module/internal/modules/configuration/domain"
)

type PostgresInvitationRepository struct {
    db *sql.DB
}

func NewPostgresInvitationRepository(db *sql.DB) *PostgresInvitationRepository {
    return &PostgresInvitationRepository{db: db}
}

func (r *PostgresInvitationRepository) Create(ctx context.Context, inv *domain.TeamInvitation) error {
    query := `
        INSERT INTO configuration_management.team_invitations (
            id, tenant_id, invited_by_user_id, email, role_id, department_id,
            invitation_code, status, custom_message, invited_at, expires_at,
            created_at, updated_at
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
    `

    _, err := r.db.ExecContext(ctx, query,
        inv.ID, inv.TenantID, inv.InvitedByID, inv.Email, inv.RoleID, inv.DepartmentID,
        inv.InvitationCode, inv.Status, inv.CustomMessage, inv.InvitedAt, inv.ExpiresAt,
        inv.CreatedAt, inv.UpdatedAt,
    )

    return err
}

func (r *PostgresInvitationRepository) List(
    ctx context.Context,
    tenantID uuid.UUID,
    status *domain.InvitationStatus,
) ([]*domain.TeamInvitation, error) {
    query := `
        SELECT id, tenant_id, invited_by_user_id, email, role_id, department_id,
               invitation_code, status, custom_message, invited_at, expires_at,
               accepted_at, revoked_at, created_at, updated_at
        FROM configuration_management.team_invitations
        WHERE tenant_id = $1
    `

    args := []interface{}{tenantID}

    if status != nil {
        query += " AND status = $2"
        args = append(args, *status)
    }

    query += " ORDER BY created_at DESC"

    rows, err := r.db.QueryContext(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var invitations []*domain.TeamInvitation
    for rows.Next() {
        inv := &domain.TeamInvitation{}
        err := rows.Scan(
            &inv.ID, &inv.TenantID, &inv.InvitedByID, &inv.Email, &inv.RoleID, &inv.DepartmentID,
            &inv.InvitationCode, &inv.Status, &inv.CustomMessage, &inv.InvitedAt, &inv.ExpiresAt,
            &inv.AcceptedAt, &inv.RevokedAt, &inv.CreatedAt, &inv.UpdatedAt,
        )
        if err != nil {
            return nil, err
        }
        invitations = append(invitations, inv)
    }

    return invitations, rows.Err()
}

// Implement other methods...
```

#### Step 7: Implement Application Service

```go
// File: internal/modules/configuration/application/services/team_invitation_service.go
package services

import (
    "context"
    "github.com/google/uuid"
    "your-module/internal/modules/configuration/domain"
)

type TeamInvitationService struct {
    repo         domain.TeamInvitationRepository
    emailService EmailService // Inject email service
    logger       Logger
}

type CreateInvitationRequest struct {
    Email         string
    RoleID        uuid.UUID
    DepartmentID  *uuid.UUID
    CustomMessage *string
}

func (s *TeamInvitationService) CreateInvitation(
    ctx context.Context,
    tenantID, invitedByID uuid.UUID,
    req *CreateInvitationRequest,
) (*domain.TeamInvitation, error) {
    // Create domain entity
    invitation, err := domain.NewTeamInvitation(
        tenantID, invitedByID,
        req.Email,
        req.RoleID,
        req.DepartmentID,
        req.CustomMessage,
    )
    if err != nil {
        return nil, err
    }

    // Persist to database
    if err := s.repo.Create(ctx, invitation); err != nil {
        return nil, err
    }

    // Send invitation email
    if err := s.sendInvitationEmail(ctx, invitation); err != nil {
        s.logger.Error("Failed to send invitation email", "error", err)
        // Don't fail the request if email fails
    }

    return invitation, nil
}

func (s *TeamInvitationService) sendInvitationEmail(
    ctx context.Context,
    invitation *domain.TeamInvitation,
) error {
    // Compose email with invitation link and code
    // Use email service to send
    return nil // Implement
}

// Implement other methods...
```

#### Step 8: Implement HTTP Handler

```go
// File: internal/modules/configuration/presentation/handlers/team_invitation_handler.go
package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "your-module/internal/presentation"
    "your-module/internal/modules/configuration/application/services"
)

type TeamInvitationHandler struct {
    service *services.TeamInvitationService
    logger  Logger
}

func (h *TeamInvitationHandler) ListInvitations(c *gin.Context) {
    tenantID, err := presentation.ExtractTenantID(c)
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusUnauthorized, "TENANT_REQUIRED",
            "Tenant context required", err)
        return
    }

    statusParam := c.Query("status")
    var status *domain.InvitationStatus
    if statusParam != "" {
        s := domain.InvitationStatus(statusParam)
        status = &s
    }

    invitations, err := h.service.ListInvitations(c.Request.Context(), tenantID, status)
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusInternalServerError, "LIST_FAILED",
            "Failed to retrieve invitations", err)
        return
    }

    presentation.SendSuccessResponse(c, http.StatusOK, invitations,
        "Invitations retrieved successfully")
}

// Implement other handler methods...
```

#### Step 9: Register Routes

```go
// File: internal/modules/configuration/presentation/routes/configuration_routes.go
package routes

import (
    "github.com/gin-gonic/gin"
    "your-module/internal/modules/configuration/presentation/handlers"
)

func RegisterConfigurationRoutes(router *gin.RouterGroup, handler *handlers.TeamInvitationHandler) {
    config := router.Group("/configuration")
    {
        team := config.Group("/team")
        {
            team.GET("/invitations", handler.ListInvitations)
            team.POST("/invitations", handler.CreateInvitation)
            team.POST("/invitations/:id/resend", handler.ResendInvitation)
            team.POST("/invitations/:id/revoke", handler.RevokeInvitation)
            team.POST("/invitations/bulk", handler.BulkInvite)
        }
    }
}
```

### Phase 2: Frontend Foundation (Week 3-4)

#### Step 1: Create Frontend Module Structure

```bash
cd frontend/maagi-ui/src

# Create directory structure
mkdir -p features/configuration/{views,components/{dashboard,team,roles,notifications,payments,templates,agency},composables,types}

# Create service files
mkdir -p services
touch services/configurationService.ts
touch services/teamInvitationService.ts
touch services/notificationConfigService.ts
touch services/paymentConfigService.ts
touch services/agencySettingsService.ts

# Create store files
mkdir -p stores
touch stores/configurationDashboard.ts
touch stores/teamInvitations.ts
touch stores/notificationConfig.ts
touch stores/paymentConfig.ts
touch stores/agencySettings.ts
```

#### Step 2: Create Types

```typescript
// File: frontend/maagi-ui/src/features/configuration/types/invitation.ts
export interface TeamInvitation {
  id: string
  tenantId: string
  invitedById: string
  email: string
  roleId: string
  departmentId?: string
  invitationCode: string
  status: 'pending' | 'accepted' | 'expired' | 'revoked'
  customMessage?: string
  invitedAt: string
  expiresAt: string
  acceptedAt?: string
  revokedAt?: string
  createdAt: string
  updatedAt: string
}

export interface CreateInvitationRequest {
  email: string
  roleId: string
  departmentId?: string
  customMessage?: string
}

export interface BulkInvitationRequest {
  invitations: CreateInvitationRequest[]
}

export interface BulkInvitationResult {
  total: number
  successful: number
  failed: number
  errors: Array<{
    email: string
    error: string
  }>
}
```

#### Step 3: Create Service

Copy the `teamInvitationService.ts` implementation from `IMPLEMENTATION_PLAN.md`.

#### Step 4: Create Pinia Store

Copy the `teamInvitations.ts` store implementation from `IMPLEMENTATION_PLAN.md`.

#### Step 5: Create Components

```bash
cd frontend/maagi-ui/src/features/configuration/components

# Create dashboard components
touch dashboard/ConfigurationCard.vue
touch dashboard/ModuleCard.vue
touch dashboard/StatCard.vue
touch dashboard/StatusBadge.vue

# Create team components
touch team/InvitationForm.vue
touch team/InvitationList.vue
touch team/InvitationModal.vue
```

#### Step 6: Add i18n Translations

```bash
# Create configuration translation files
touch src/locales/enhanced/en/configuration.json
touch src/locales/enhanced/fr/configuration.json
```

Copy the translation JSON from `IMPLEMENTATION_PLAN.md`.

#### Step 7: Create Routes

```typescript
// File: frontend/maagi-ui/src/router/routes/configuration.ts
import type { RouteRecordRaw } from 'vue-router'

export const configurationRoutes: RouteRecordRaw[] = [
  {
    path: '/configuration',
    name: 'configuration',
    component: () => import('@/features/configuration/views/ConfigurationDashboard.vue'),
    meta: {
      requiresAuth: true,
      requiredPermissions: ['settings:read'],
      title: 'Agency Configuration'
    }
  },
  {
    path: '/configuration/team',
    name: 'configuration-team',
    component: () => import('@/features/configuration/views/TeamManagementView.vue'),
    meta: {
      requiresAuth: true,
      requiredPermissions: ['users:read'],
      title: 'Team Management'
    }
  },
  // Add more routes...
]
```

Register routes in main router file.

## Testing Your Implementation

### Backend Tests

```bash
# Run unit tests
go test ./internal/modules/configuration/...

# Run integration tests
go test -tags=integration ./internal/modules/configuration/...

# Test API endpoints with curl
curl -X GET "http://localhost:8080/api/v1/configuration/team/invitations" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "X-Tenant-ID: YOUR_TENANT_ID"
```

### Frontend Tests

```bash
cd frontend/maagi-ui

# Run unit tests
npm run test:unit

# Run E2E tests
npm run test:e2e

# Run specific test file
npx vitest run tests/unit/composables/useTeamInvitations.spec.ts
```

## Common Issues & Solutions

### Issue: Database Migration Fails

**Solution:**
```bash
# Check migration version
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db \
  -c "SELECT version_id, is_applied FROM goose_db_version ORDER BY id DESC LIMIT 5;"

# Rollback if needed
goose -dir internal/infrastructure/database/migrations postgres "connectionString" down
```

### Issue: API Returns 401 Unauthorized

**Solution:**
- Verify JWT token is included in request headers
- Check tenant ID is extracted correctly
- Ensure user has required permissions

### Issue: Frontend i18n Keys Not Found

**Solution:**
```bash
# Verify translation files are registered
# Check src/i18n/index.ts includes configuration.json

# Test translation key
console.log(i18n.global.t('configuration.dashboard.title'))
```

### Issue: Component Not Rendering

**Solution:**
- Check component is properly imported
- Verify props are correctly typed
- Check browser console for errors
- Verify route is registered

## Next Steps

1. **Complete Phase 1 Backend** - Implement all domain entities, services, and handlers
2. **Complete Phase 1 Frontend** - Build dashboard shell and base components
3. **Integration Testing** - Test backend + frontend integration
4. **Move to Phase 2** - Implement team management features
5. **Iterate** - Continue with subsequent phases

## Resources

- [Full Implementation Plan](./IMPLEMENTATION_PLAN.md)
- [MAAGI API Guidelines](/docs/api/API_GUIDELINES.md)
- [MAAGI DDD Architecture](/docs/architecture/)
- [Vue 3 Composition API](https://vuejs.org/guide/extras/composition-api-faq.html)
- [Pinia Documentation](https://pinia.vuejs.org/)
- [Tailwind CSS](https://tailwindcss.com/)

## Getting Help

- Review existing patterns in the codebase
- Check the gap analysis in the implementation plan
- Consult team members for architecture decisions
- Update documentation as you implement

---

**Happy Coding!** 🚀
