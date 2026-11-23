# Agency Configuration Portal - Implementation Plan (Option 2: Modular Dashboard)

**Version**: 1.0
**Date**: 2025-11-22
**Status**: Planning Phase
**Related Proposal**: [Agency Configuration Portal - Option 2](../../../proposals/agency-portal/configuration/agency-configuration-portal-proposal.md)

---

## Table of Contents

1. [Executive Summary](#executive-summary)
2. [Architecture Overview](#architecture-overview)
3. [Implementation Phases](#implementation-phases)
4. [Backend Implementation](#backend-implementation)
5. [Frontend Implementation](#frontend-implementation)
6. [Internationalization (i18n)](#internationalization-i18n)
7. [Testing Strategy](#testing-strategy)
8. [Deployment Plan](#deployment-plan)
9. [Gap Analysis](#gap-analysis)

---

## Executive Summary

This document provides a comprehensive implementation plan for **Option 2: Modular Configuration Dashboard** from the agency configuration portal proposal. This approach features a card-based dashboard with visual status indicators, progressive disclosure, and action-oriented interfaces.

### Key Features to Implement

1. **Team Management Module** - Invitation system, member management, pending invitations
2. **Roles & Permissions Module** - Custom role creation, permission builder
3. **Notification Configuration Module** - Multi-channel setup (Email, SMS, WhatsApp), scheduling
4. **Document Templates Module** - Template library, visual editor, customization
5. **Payment Configuration Module** - Gateway setup (Stripe, Mobile Money: Orange, Wave, MTN)
6. **Agency Information Module** - Branding, regional settings, general information

### Technology Stack

**Frontend:**
- Vue 3 with Composition API & TypeScript
- Pinia for state management
- Tailwind CSS for styling
- Heroicons for icons
- Vue-i18n for translations (English/French)

**Backend:**
- Go 1.21+ with Gin framework
- PostgreSQL 17 for data persistence
- Domain-Driven Design (DDD) architecture
- NATS JetStream for event-driven communication

---

## Architecture Overview

### System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Frontend (Vue 3)                         │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ┌───────────────────────────────────────────────────────┐ │
│  │  ConfigurationDashboard.vue (Main Entry Point)        │ │
│  └───────────────────────────────────────────────────────┘ │
│                         │                                   │
│          ┌──────────────┼──────────────┬──────────────┐   │
│          │              │              │              │   │
│    ┌─────▼────┐  ┌─────▼────┐  ┌─────▼────┐  ┌─────▼────┐│
│    │  Team    │  │  Roles   │  │  Notify  │  │ Payment  ││
│    │  Module  │  │  Module  │  │  Module  │  │  Module  ││
│    └──────────┘  └──────────┘  └──────────┘  └──────────┘│
│                                                             │
│  ┌───────────────────────────────────────────────────────┐ │
│  │              Pinia Stores (State Management)          │ │
│  └───────────────────────────────────────────────────────┘ │
│                                                             │
│  ┌───────────────────────────────────────────────────────┐ │
│  │               Service Layer (API Clients)             │ │
│  └───────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
                           │ HTTP/REST
                           ▼
┌─────────────────────────────────────────────────────────────┐
│                    Backend API (Go)                         │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ┌───────────────────────────────────────────────────────┐ │
│  │           Presentation Layer (HTTP Handlers)          │ │
│  │   • TeamInvitationHandler                             │ │
│  │   • RoleManagementHandler                             │ │
│  │   • NotificationConfigHandler                         │ │
│  │   • TemplateManagementHandler                         │ │
│  │   • PaymentConfigHandler                              │ │
│  │   • AgencySettingsHandler                             │ │
│  └───────────────────────────────────────────────────────┘ │
│                           │                                 │
│  ┌───────────────────────────────────────────────────────┐ │
│  │            Application Layer (Services)               │ │
│  │   • TeamInvitationService                             │ │
│  │   • CustomRoleService                                 │ │
│  │   • NotificationSchedulingService                     │ │
│  │   • TemplateCustomizationService                      │ │
│  │   • PaymentGatewayService                             │ │
│  │   • AgencyBrandingService                             │ │
│  └───────────────────────────────────────────────────────┘ │
│                           │                                 │
│  ┌───────────────────────────────────────────────────────┐ │
│  │              Domain Layer (Business Logic)            │ │
│  └───────────────────────────────────────────────────────┘ │
│                           │                                 │
│  ┌───────────────────────────────────────────────────────┐ │
│  │         Infrastructure Layer (Repositories)           │ │
│  └───────────────────────────────────────────────────────┘ │
│                           │                                 │
└─────────────────────────────────────────────────────────────┘
                           │
                           ▼
                    PostgreSQL Database
```

### Module Structure

Following MAAGI's established DDD patterns:

```
internal/modules/
├── configuration/           # NEW MODULE
│   ├── domain/
│   │   ├── team_invitation.go
│   │   ├── notification_schedule.go
│   │   ├── payment_gateway_config.go
│   │   ├── agency_branding.go
│   │   └── repositories.go
│   ├── application/
│   │   └── services/
│   │       ├── team_invitation_service.go
│   │       ├── notification_config_service.go
│   │       ├── payment_config_service.go
│   │       └── agency_settings_service.go
│   ├── infrastructure/
│   │   └── repositories/
│   │       ├── postgres_invitation_repo.go
│   │       ├── postgres_notification_config_repo.go
│   │       └── postgres_agency_settings_repo.go
│   └── presentation/
│       ├── handlers/
│       │   ├── team_invitation_handler.go
│       │   ├── notification_config_handler.go
│       │   └── payment_config_handler.go
│       └── routes/
│           └── configuration_routes.go
├── auth/                    # EXTEND EXISTING
│   └── application/services/
│       └── custom_role_service.go    # NEW
└── documents/               # EXTEND EXISTING
    └── application/services/
        └── template_customization_service.go  # NEW
```

---

## Implementation Phases

### Phase 1: Foundation & Core Infrastructure (Weeks 1-4)

**Goals:**
- Set up module structure and database schemas
- Implement base API endpoints
- Create dashboard shell and routing
- Establish i18n translation framework

**Deliverables:**
- Database migration files
- Base API handlers with standard response formats
- Configuration dashboard view
- Core Pinia stores
- Translation key structure

### Phase 2: Team Management & Roles (Weeks 5-8)

**Goals:**
- Complete team invitation system
- Implement custom role creation
- Build permission management UI
- Integration testing

**Deliverables:**
- Team invitation module (frontend + backend)
- Custom role builder with permission matrix
- Bulk invitation upload
- E2E tests for team workflows

### Phase 3: Communication & Notifications (Weeks 9-12)

**Goals:**
- Multi-channel notification configuration
- Notification scheduling system
- Template management for notifications
- WhatsApp/SMS provider integration

**Deliverables:**
- Notification configuration module
- Channel setup interfaces (Email, SMS, WhatsApp)
- Schedule builder component
- Notification preview system

### Phase 4: Documents & Payments (Weeks 13-16)

**Goals:**
- Document template customization
- Payment gateway configuration
- Mobile money integration
- Visual template editor

**Deliverables:**
- Template library and editor
- Payment gateway configuration UI
- Stripe integration interface
- Mobile Money setup (Orange, Wave, MTN)

### Phase 5: Settings & Polish (Weeks 17-20)

**Goals:**
- Agency branding and information
- Regional settings
- Performance optimization
- Comprehensive testing

**Deliverables:**
- Agency information module
- Branding customization (logo, colors)
- Regional settings (currency, timezone, language)
- Complete E2E test suite
- Performance benchmarks

---

## Backend Implementation

### Database Schema

#### Team Invitations

```sql
-- Migration: 20251122000001_create_team_invitations.sql
CREATE SCHEMA IF NOT EXISTS configuration_management;

CREATE TABLE configuration_management.team_invitations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id) ON DELETE CASCADE,
    invited_by_user_id UUID NOT NULL REFERENCES user_management.users(id),

    -- Invitation details
    email VARCHAR(255) NOT NULL,
    role_id UUID NOT NULL REFERENCES user_management.roles(id),
    department_id UUID REFERENCES user_management.departments(id),

    -- Invitation code and status
    invitation_code VARCHAR(64) NOT NULL UNIQUE,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    -- 'pending', 'accepted', 'expired', 'revoked'

    -- Custom message
    custom_message TEXT,

    -- Timestamps
    invited_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP NOT NULL,
    accepted_at TIMESTAMP,
    revoked_at TIMESTAMP,

    -- Audit fields
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Indexes
    CONSTRAINT team_invitations_email_status_check
        CHECK (email ~ '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$')
);

CREATE INDEX idx_team_invitations_tenant
    ON configuration_management.team_invitations(tenant_id);
CREATE INDEX idx_team_invitations_email
    ON configuration_management.team_invitations(email);
CREATE INDEX idx_team_invitations_code
    ON configuration_management.team_invitations(invitation_code);
CREATE INDEX idx_team_invitations_status
    ON configuration_management.team_invitations(status);

COMMENT ON TABLE configuration_management.team_invitations IS
    'Team member invitations with role assignment and expiration';
```

#### Notification Schedules

```sql
-- Migration: 20251122000002_create_notification_schedules.sql
CREATE TABLE configuration_management.notification_schedules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id) ON DELETE CASCADE,

    -- Schedule details
    name VARCHAR(255) NOT NULL,
    description TEXT,
    schedule_type VARCHAR(50) NOT NULL,
    -- 'rent_reminder', 'lease_renewal', 'owner_statement', 'tax_reminder'

    -- Target audience
    target_audience VARCHAR(50) NOT NULL, -- 'renters', 'owners', 'all'

    -- Channels
    channels JSONB NOT NULL DEFAULT '[]', -- ['email', 'sms', 'whatsapp']

    -- Schedule configuration
    schedule_config JSONB NOT NULL,
    -- Example: {"days_before": [7, 3, 1], "time": "09:00", "timezone": "Africa/Abidjan"}

    -- Status
    is_active BOOLEAN NOT NULL DEFAULT true,
    last_run_at TIMESTAMP,
    next_run_at TIMESTAMP,

    -- Audit
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by UUID REFERENCES user_management.users(id),
    updated_by UUID REFERENCES user_management.users(id)
);

CREATE INDEX idx_notification_schedules_tenant
    ON configuration_management.notification_schedules(tenant_id);
CREATE INDEX idx_notification_schedules_type
    ON configuration_management.notification_schedules(schedule_type);
CREATE INDEX idx_notification_schedules_active
    ON configuration_management.notification_schedules(is_active);

COMMENT ON TABLE configuration_management.notification_schedules IS
    'Automated notification schedules for renters and owners';
```

#### Communication Channels Configuration

```sql
-- Migration: 20251122000003_create_communication_channels.sql
CREATE TABLE configuration_management.communication_channels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id) ON DELETE CASCADE,

    -- Channel details
    channel_type VARCHAR(50) NOT NULL, -- 'email', 'sms', 'whatsapp'
    provider VARCHAR(100) NOT NULL, -- 'sendgrid', 'twilio', 'twilio_whatsapp'

    -- Configuration (encrypted)
    configuration JSONB NOT NULL,
    -- Example for WhatsApp:
    -- {"account_sid": "encrypted", "auth_token": "encrypted",
    --  "phone_number": "+225...", "webhook_url": "..."}

    -- Status
    is_configured BOOLEAN NOT NULL DEFAULT false,
    is_active BOOLEAN NOT NULL DEFAULT false,
    is_test_mode BOOLEAN NOT NULL DEFAULT true,

    -- Testing
    last_test_at TIMESTAMP,
    last_test_success BOOLEAN,
    last_test_message TEXT,

    -- Audit
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    configured_by UUID REFERENCES user_management.users(id),

    UNIQUE(tenant_id, channel_type)
);

CREATE INDEX idx_communication_channels_tenant
    ON configuration_management.communication_channels(tenant_id);

COMMENT ON TABLE configuration_management.communication_channels IS
    'Communication channel configurations for multi-channel notifications';
```

#### Payment Gateway Configuration

```sql
-- Migration: 20251122000004_create_payment_gateway_config.sql
CREATE TABLE configuration_management.payment_gateways (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id) ON DELETE CASCADE,

    -- Gateway details
    gateway_type VARCHAR(50) NOT NULL,
    -- 'stripe', 'orange_money', 'wave', 'mtn_money', 'bank_transfer'
    provider_name VARCHAR(100) NOT NULL,

    -- Configuration (encrypted sensitive data)
    configuration JSONB NOT NULL,
    -- Example for Stripe:
    -- {"publishable_key": "pk_live_...", "secret_key": "encrypted",
    --  "webhook_secret": "encrypted"}

    -- Features
    accepted_cards JSONB, -- ['visa', 'mastercard', 'amex'] for card gateways
    transaction_fee_config JSONB,
    -- {"fee_type": "absorbed|passed", "percentage": 1.5, "fixed": 100}

    -- Status
    is_active BOOLEAN NOT NULL DEFAULT false,
    is_test_mode BOOLEAN NOT NULL DEFAULT true,
    is_default BOOLEAN NOT NULL DEFAULT false,

    -- Testing
    last_test_at TIMESTAMP,
    last_test_success BOOLEAN,

    -- Audit
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    configured_by UUID REFERENCES user_management.users(id),

    UNIQUE(tenant_id, gateway_type)
);

CREATE INDEX idx_payment_gateways_tenant
    ON configuration_management.payment_gateways(tenant_id);
CREATE INDEX idx_payment_gateways_active
    ON configuration_management.payment_gateways(is_active);

COMMENT ON TABLE configuration_management.payment_gateways IS
    'Payment gateway configurations for multiple payment methods';
```

#### Agency Branding & Settings

```sql
-- Migration: 20251122000005_create_agency_settings.sql
CREATE TABLE configuration_management.agency_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL UNIQUE REFERENCES tenant.tenants(id) ON DELETE CASCADE,

    -- Agency information
    agency_name VARCHAR(255) NOT NULL,
    legal_name VARCHAR(255),
    registration_number VARCHAR(100),
    tax_id VARCHAR(100),

    -- Contact information
    contact_email VARCHAR(255) NOT NULL,
    phone_number VARCHAR(50) NOT NULL,
    website VARCHAR(255),

    -- Address
    address JSONB NOT NULL,
    -- {"street": "...", "city": "...", "state": "...",
    --  "postal_code": "...", "country": "..."}

    -- Branding
    logo_url VARCHAR(500),
    favicon_url VARCHAR(500),
    primary_color VARCHAR(7) DEFAULT '#1A73E8',
    secondary_color VARCHAR(7) DEFAULT '#34A853',
    accent_color VARCHAR(7) DEFAULT '#FBBC04',

    -- Regional settings
    default_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    additional_currencies JSONB DEFAULT '[]',
    timezone VARCHAR(100) NOT NULL DEFAULT 'Africa/Abidjan',
    default_language VARCHAR(5) NOT NULL DEFAULT 'fr',
    date_format VARCHAR(20) DEFAULT 'DD/MM/YYYY',
    number_format VARCHAR(20) DEFAULT '1,234.56',

    -- Audit
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by UUID REFERENCES user_management.users(id)
);

CREATE INDEX idx_agency_settings_tenant
    ON configuration_management.agency_settings(tenant_id);

COMMENT ON TABLE configuration_management.agency_settings IS
    'Agency-wide branding and regional settings';
```

### API Endpoints

Following MAAGI's API guidelines from `/docs/api/API_GUIDELINES.md`:

#### Team Invitation Endpoints

```go
// File: internal/modules/configuration/presentation/handlers/team_invitation_handler.go
package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/yourusername/maagi/internal/presentation"
)

type TeamInvitationHandler struct {
    invitationService application.TeamInvitationService
    logger           *slog.Logger
}

// @Summary List team invitations
// @Tags Team Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string false "Filter by status" Enums(pending,accepted,expired,revoked)
// @Success 200 {object} presentation.SuccessResponse{data=[]TeamInvitationDTO}
// @Router /api/v1/configuration/team/invitations [get]
func (h *TeamInvitationHandler) ListInvitations(c *gin.Context) {
    // Extract tenant context
    tenantID, err := presentation.ExtractTenantID(c)
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusUnauthorized, "TENANT_REQUIRED",
            "Tenant context required", err)
        return
    }

    // Extract query parameters
    status := c.Query("status")

    // Call service
    invitations, err := h.invitationService.ListInvitations(c.Request.Context(), tenantID, status)
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusInternalServerError, "LIST_FAILED",
            "Failed to retrieve invitations", err)
        return
    }

    // Send success response
    presentation.SendSuccessResponse(c, http.StatusOK, invitations,
        "Invitations retrieved successfully")
}

// @Summary Create team invitation
// @Tags Team Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateInvitationRequest true "Invitation details"
// @Success 201 {object} presentation.SuccessResponse{data=TeamInvitationDTO}
// @Router /api/v1/configuration/team/invitations [post]
func (h *TeamInvitationHandler) CreateInvitation(c *gin.Context) {
    tenantID, err := presentation.ExtractTenantID(c)
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusUnauthorized, "TENANT_REQUIRED",
            "Tenant context required", err)
        return
    }

    userID, err := presentation.ExtractUserID(c)
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusUnauthorized, "USER_REQUIRED",
            "User context required", err)
        return
    }

    var req CreateInvitationRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST",
            "Invalid request body", err)
        return
    }

    // Validate request
    if err := req.Validate(); err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest, "VALIDATION_FAILED",
            err.Error(), err)
        return
    }

    invitation, err := h.invitationService.CreateInvitation(
        c.Request.Context(), tenantID, userID, &req)
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusInternalServerError, "CREATE_FAILED",
            "Failed to create invitation", err)
        return
    }

    presentation.SendSuccessResponse(c, http.StatusCreated, invitation,
        "Invitation created successfully")
}

// @Summary Resend team invitation
// @Tags Team Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Invitation ID"
// @Success 200 {object} presentation.SuccessResponse{data=TeamInvitationDTO}
// @Router /api/v1/configuration/team/invitations/{id}/resend [post]
func (h *TeamInvitationHandler) ResendInvitation(c *gin.Context) {
    // Implementation similar to above
}

// @Summary Revoke team invitation
// @Tags Team Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Invitation ID"
// @Success 200 {object} presentation.SuccessResponse
// @Router /api/v1/configuration/team/invitations/{id}/revoke [post]
func (h *TeamInvitationHandler) RevokeInvitation(c *gin.Context) {
    // Implementation similar to above
}

// @Summary Bulk invite team members
// @Tags Team Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body BulkInvitationRequest true "Bulk invitation details"
// @Success 201 {object} presentation.SuccessResponse{data=BulkInvitationResult}
// @Router /api/v1/configuration/team/invitations/bulk [post]
func (h *TeamInvitationHandler) BulkInvite(c *gin.Context) {
    // Implementation for bulk invitations
}
```

#### Notification Configuration Endpoints

```
GET    /api/v1/configuration/notifications/schedules
POST   /api/v1/configuration/notifications/schedules
PUT    /api/v1/configuration/notifications/schedules/:id
DELETE /api/v1/configuration/notifications/schedules/:id
GET    /api/v1/configuration/notifications/schedules/:id/preview

GET    /api/v1/configuration/notifications/channels
POST   /api/v1/configuration/notifications/channels
PUT    /api/v1/configuration/notifications/channels/:type
POST   /api/v1/configuration/notifications/channels/:type/test
DELETE /api/v1/configuration/notifications/channels/:type
```

#### Payment Configuration Endpoints

```
GET    /api/v1/configuration/payments/gateways
POST   /api/v1/configuration/payments/gateways
PUT    /api/v1/configuration/payments/gateways/:type
POST   /api/v1/configuration/payments/gateways/:type/test
DELETE /api/v1/configuration/payments/gateways/:type
POST   /api/v1/configuration/payments/gateways/:type/activate
POST   /api/v1/configuration/payments/gateways/:type/deactivate
```

#### Agency Settings Endpoints

```
GET    /api/v1/configuration/agency
PUT    /api/v1/configuration/agency
POST   /api/v1/configuration/agency/branding/logo
DELETE /api/v1/configuration/agency/branding/logo
PUT    /api/v1/configuration/agency/regional
```

---

## Frontend Implementation

### Directory Structure

```
frontend/maagi-ui/src/
├── features/
│   └── configuration/                    # NEW
│       ├── views/
│       │   ├── ConfigurationDashboard.vue
│       │   ├── TeamManagementView.vue
│       │   ├── RolesPermissionsView.vue
│       │   ├── NotificationConfigView.vue
│       │   ├── DocumentTemplatesView.vue
│       │   ├── PaymentConfigView.vue
│       │   └── AgencySettingsView.vue
│       ├── components/
│       │   ├── dashboard/
│       │   │   ├── ConfigurationCard.vue
│       │   │   ├── ModuleCard.vue
│       │   │   ├── StatCard.vue
│       │   │   ├── StatusBadge.vue
│       │   │   └── ConfigurationSection.vue
│       │   ├── team/
│       │   │   ├── InvitationForm.vue
│       │   │   ├── InvitationList.vue
│       │   │   ├── BulkInvitationUpload.vue
│       │   │   └── InvitationStatusBadge.vue
│       │   ├── roles/
│       │   │   ├── CustomRoleBuilder.vue
│       │   │   ├── PermissionMatrix.vue
│       │   │   ├── PermissionCategoryGroup.vue
│       │   │   └── RoleAssignmentModal.vue
│       │   ├── notifications/
│       │   │   ├── ChannelConfigurationCard.vue
│       │   │   ├── WhatsAppSetup.vue
│       │   │   ├── SMSSetup.vue
│       │   │   ├── ScheduleBuilder.vue
│       │   │   └── NotificationPreview.vue
│       │   ├── payments/
│       │   │   ├── GatewayCard.vue
│       │   │   ├── StripeSetup.vue
│       │   │   ├── OrangeMoneySetup.vue
│       │   │   ├── WaveSetup.vue
│       │   │   ├── MTNMoneySetup.vue
│       │   │   └── BankTransferSetup.vue
│       │   ├── templates/
│       │   │   ├── TemplateLibrary.vue
│       │   │   ├── TemplateCard.vue
│       │   │   ├── TemplateEditor.vue
│       │   │   └── TemplatePreview.vue
│       │   └── agency/
│       │       ├── AgencyInformationForm.vue
│       │       ├── BrandingEditor.vue
│       │       ├── LogoUploader.vue
│       │       ├── ColorPicker.vue
│       │       └── RegionalSettingsForm.vue
│       ├── composables/
│       │   ├── useConfigurationDashboard.ts
│       │   ├── useTeamInvitations.ts
│       │   ├── useNotificationConfig.ts
│       │   ├── usePaymentConfig.ts
│       │   ├── useDocumentTemplates.ts
│       │   └── useAgencySettings.ts
│       └── types/
│           ├── configuration.ts
│           ├── invitation.ts
│           ├── notification.ts
│           ├── payment.ts
│           └── agency.ts
├── services/
│   ├── configurationService.ts           # NEW
│   ├── teamInvitationService.ts          # NEW
│   ├── notificationConfigService.ts      # NEW
│   ├── paymentConfigService.ts           # NEW
│   ├── templateCustomizationService.ts   # NEW
│   └── agencySettingsService.ts          # NEW
├── stores/
│   ├── configurationDashboard.ts         # NEW
│   ├── teamInvitations.ts                # NEW
│   ├── notificationConfig.ts             # NEW
│   ├── paymentConfig.ts                  # NEW
│   └── agencySettings.ts                 # NEW
└── router/
    └── routes/
        └── configuration.ts              # NEW
```

### Core Components

#### ConfigurationDashboard.vue

```vue
<template>
  <div class="min-h-screen bg-gray-50 p-6">
    <!-- Header -->
    <div class="mb-8">
      <h1 class="text-3xl font-bold text-gray-900">
        {{ t('configuration.dashboard.title') }}
      </h1>
      <p class="mt-2 text-sm text-gray-600">
        {{ t('configuration.dashboard.subtitle') }}
      </p>
    </div>

    <!-- Quick Overview Stats -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <StatCard
        :title="t('configuration.dashboard.stats.teamMembers')"
        :value="dashboardStats.teamMembers"
        :subtitle="t('configuration.dashboard.stats.members')"
        icon="users"
        :status="teamStatus"
      />
      <StatCard
        :title="t('configuration.dashboard.stats.activeSchedules')"
        :value="dashboardStats.activeSchedules"
        :subtitle="t('configuration.dashboard.stats.schedules')"
        icon="bell"
        status="success"
      />
      <StatCard
        :title="t('configuration.dashboard.stats.templates')"
        :value="dashboardStats.customTemplates"
        :subtitle="t('configuration.dashboard.stats.custom')"
        icon="document"
        status="success"
      />
      <StatCard
        :title="t('configuration.dashboard.stats.paymentMethods')"
        :value="dashboardStats.enabledGateways"
        :subtitle="t('configuration.dashboard.stats.enabled')"
        icon="credit-card"
        :status="paymentStatus"
      />
    </div>

    <!-- Configuration Modules -->
    <div class="space-y-8">
      <!-- Core Settings -->
      <ConfigurationSection :title="t('configuration.sections.coreSettings')">
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <ModuleCard
            icon="building-office"
            :title="t('configuration.modules.agencyInfo.title')"
            :status="moduleStatus.agencyInfo"
            :description="agencyName"
            :secondaryText="t('configuration.modules.agencyInfo.lastUpdated',
              { time: formatRelativeTime(agencyLastUpdated) })"
            @view="navigateTo('agency-info')"
          />

          <ModuleCard
            icon="users"
            :title="t('configuration.modules.team.title')"
            :status="moduleStatus.team"
            :description="t('configuration.modules.team.members',
              { count: dashboardStats.teamMembers })"
            :secondaryText="t('configuration.modules.team.pending',
              { count: dashboardStats.pendingInvitations })"
            :primaryAction="t('configuration.modules.team.actions.invite')"
            @primary-action="showInviteModal = true"
            @view="navigateTo('team')"
          />
        </div>
      </ConfigurationSection>

      <!-- Communication & Automation -->
      <ConfigurationSection
        :title="t('configuration.sections.communication')"
      >
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <ModuleCard
            icon="bell"
            :title="t('configuration.modules.notifications.title')"
            :status="moduleStatus.notifications"
            :badges="notificationBadges"
            :description="t('configuration.modules.notifications.schedules',
              { count: dashboardStats.activeSchedules })"
            :primaryAction="t('configuration.modules.notifications.actions.setupWhatsApp')"
            @primary-action="navigateTo('notifications', { tab: 'whatsapp' })"
            @view="navigateTo('notifications')"
          />

          <!-- More module cards -->
        </div>
      </ConfigurationSection>

      <!-- Documents & Payments -->
      <ConfigurationSection
        :title="t('configuration.sections.documentsPayments')"
      >
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <ModuleCard
            icon="document-text"
            :title="t('configuration.modules.templates.title')"
            :status="moduleStatus.templates"
            :description="t('configuration.modules.templates.custom',
              { count: dashboardStats.customTemplates })"
            :secondaryText="t('configuration.modules.templates.generated',
              { count: dashboardStats.documentsGenerated })"
            :primaryAction="t('configuration.modules.templates.actions.create')"
            @primary-action="navigateTo('templates', { action: 'create' })"
            @view="navigateTo('templates')"
          />

          <ModuleCard
            icon="credit-card"
            :title="t('configuration.modules.payments.title')"
            :status="moduleStatus.payments"
            :badges="paymentBadges"
            :description="t('configuration.modules.payments.gateways',
              { count: dashboardStats.enabledGateways })"
            :primaryAction="t('configuration.modules.payments.actions.configure')"
            @primary-action="navigateTo('payments')"
            @view="navigateTo('payments')"
          />
        </div>
      </ConfigurationSection>
    </div>

    <!-- Invitation Modal -->
    <InvitationModal
      v-model="showInviteModal"
      @invited="handleInvitationCreated"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useConfigurationDashboard } from '@/features/configuration/composables/useConfigurationDashboard'
import StatCard from '@/features/configuration/components/dashboard/StatCard.vue'
import ModuleCard from '@/features/configuration/components/dashboard/ModuleCard.vue'
import ConfigurationSection from '@/features/configuration/components/dashboard/ConfigurationSection.vue'
import InvitationModal from '@/features/configuration/components/team/InvitationModal.vue'

const { t } = useI18n()
const router = useRouter()
const {
  dashboardStats,
  moduleStatus,
  loadDashboardData,
  formatRelativeTime
} = useConfigurationDashboard()

const showInviteModal = ref(false)

// Computed properties
const teamStatus = computed(() =>
  dashboardStats.value.pendingInvitations > 0 ? 'warning' : 'success'
)

const paymentStatus = computed(() =>
  dashboardStats.value.enabledGateways > 0 ? 'success' : 'warning'
)

const agencyName = computed(() =>
  dashboardStats.value.agencyName || 'MAAGI Demo Company'
)

const agencyLastUpdated = computed(() =>
  dashboardStats.value.agencyLastUpdated || new Date()
)

const notificationBadges = computed(() => [
  {
    label: `Email: ${dashboardStats.value.emailConfigured ? '✓' : '✗'}`,
    variant: dashboardStats.value.emailConfigured ? 'success' : 'error'
  },
  {
    label: `SMS: ${dashboardStats.value.smsConfigured ? '✓' : '✗'}`,
    variant: dashboardStats.value.smsConfigured ? 'success' : 'error'
  },
  {
    label: `WhatsApp: ${dashboardStats.value.whatsappConfigured ? '✓' : '✗'}`,
    variant: dashboardStats.value.whatsappConfigured ? 'success' : 'error'
  }
])

const paymentBadges = computed(() => {
  const badges = []
  if (dashboardStats.value.stripeActive) {
    badges.push({ label: 'Stripe: ✓', variant: 'success' })
  }
  if (dashboardStats.value.orangeMoneyActive) {
    badges.push({ label: 'Orange Money: ✓', variant: 'success' })
  }
  if (dashboardStats.value.waveActive) {
    badges.push({ label: 'Wave: ✓', variant: 'success' })
  }
  return badges
})

// Methods
const navigateTo = (module: string, params?: Record<string, any>) => {
  router.push({
    name: `configuration-${module}`,
    query: params
  })
}

const handleInvitationCreated = () => {
  showInviteModal.value = false
  loadDashboardData() // Refresh stats
}

// Lifecycle
onMounted(async () => {
  await loadDashboardData()
})
</script>
```

### Services

#### teamInvitationService.ts

```typescript
// File: frontend/maagi-ui/src/services/teamInvitationService.ts
import type { AxiosInstance } from 'axios'
import { createApiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type {
  TeamInvitation,
  CreateInvitationRequest,
  BulkInvitationRequest,
  BulkInvitationResult
} from '@/types/configuration/invitation'

class TeamInvitationService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 10000
    })
  }

  /**
   * List team invitations with optional status filter
   */
  async listInvitations(status?: string): Promise<TeamInvitation[]> {
    const params = status ? { status } : {}
    const response = await this.client.get<ApiResponse<TeamInvitation[]>>(
      '/configuration/team/invitations',
      { params }
    )
    return handleApiResponse(response)
  }

  /**
   * Get invitation details by ID
   */
  async getInvitation(id: string): Promise<TeamInvitation> {
    const response = await this.client.get<ApiResponse<TeamInvitation>>(
      `/configuration/team/invitations/${id}`
    )
    return handleApiResponse(response)
  }

  /**
   * Create a new team invitation
   */
  async createInvitation(data: CreateInvitationRequest): Promise<TeamInvitation> {
    const response = await this.client.post<ApiResponse<TeamInvitation>>(
      '/configuration/team/invitations',
      data
    )
    return handleApiResponse(response)
  }

  /**
   * Resend an invitation email
   */
  async resendInvitation(id: string): Promise<TeamInvitation> {
    const response = await this.client.post<ApiResponse<TeamInvitation>>(
      `/configuration/team/invitations/${id}/resend`
    )
    return handleApiResponse(response)
  }

  /**
   * Revoke a pending invitation
   */
  async revokeInvitation(id: string): Promise<void> {
    const response = await this.client.post<ApiResponse<void>>(
      `/configuration/team/invitations/${id}/revoke`
    )
    return handleApiResponse(response)
  }

  /**
   * Bulk invite team members
   */
  async bulkInvite(data: BulkInvitationRequest): Promise<BulkInvitationResult> {
    const response = await this.client.post<ApiResponse<BulkInvitationResult>>(
      '/configuration/team/invitations/bulk',
      data
    )
    return handleApiResponse(response)
  }

  /**
   * Accept an invitation using invitation code
   */
  async acceptInvitation(code: string, userData: any): Promise<void> {
    const response = await this.client.post<ApiResponse<void>>(
      `/configuration/team/invitations/accept/${code}`,
      userData
    )
    return handleApiResponse(response)
  }
}

export const teamInvitationService = new TeamInvitationService()
```

### Pinia Stores

#### teamInvitations.ts

```typescript
// File: frontend/maagi-ui/src/stores/teamInvitations.ts
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { teamInvitationService } from '@/services/teamInvitationService'
import type {
  TeamInvitation,
  CreateInvitationRequest
} from '@/types/configuration/invitation'

export const useTeamInvitationsStore = defineStore('teamInvitations', () => {
  // State
  const invitations = ref<TeamInvitation[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  // Getters
  const pendingInvitations = computed(() =>
    invitations.value.filter(inv => inv.status === 'pending')
  )

  const acceptedInvitations = computed(() =>
    invitations.value.filter(inv => inv.status === 'accepted')
  )

  const expiredInvitations = computed(() =>
    invitations.value.filter(inv => inv.status === 'expired')
  )

  const revokedInvitations = computed(() =>
    invitations.value.filter(inv => inv.status === 'revoked')
  )

  const invitationStats = computed(() => ({
    total: invitations.value.length,
    pending: pendingInvitations.value.length,
    accepted: acceptedInvitations.value.length,
    expired: expiredInvitations.value.length,
    revoked: revokedInvitations.value.length
  }))

  // Actions
  async function fetchInvitations(status?: string) {
    loading.value = true
    error.value = null
    try {
      invitations.value = await teamInvitationService.listInvitations(status)
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to load invitations'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function createInvitation(data: CreateInvitationRequest) {
    loading.value = true
    error.value = null
    try {
      const newInvitation = await teamInvitationService.createInvitation(data)
      invitations.value.unshift(newInvitation)
      return newInvitation
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to create invitation'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function resendInvitation(id: string) {
    loading.value = true
    error.value = null
    try {
      const updated = await teamInvitationService.resendInvitation(id)
      const index = invitations.value.findIndex(inv => inv.id === id)
      if (index !== -1) {
        invitations.value[index] = updated
      }
      return updated
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to resend invitation'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function revokeInvitation(id: string) {
    loading.value = true
    error.value = null
    try {
      await teamInvitationService.revokeInvitation(id)
      const index = invitations.value.findIndex(inv => inv.id === id)
      if (index !== -1) {
        invitations.value[index].status = 'revoked'
      }
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to revoke invitation'
      throw err
    } finally {
      loading.value = false
    }
  }

  function clearError() {
    error.value = null
  }

  return {
    // State
    invitations,
    loading,
    error,

    // Getters
    pendingInvitations,
    acceptedInvitations,
    expiredInvitations,
    revokedInvitations,
    invitationStats,

    // Actions
    fetchInvitations,
    createInvitation,
    resendInvitation,
    revokeInvitation,
    clearError
  }
})
```

---

## Internationalization (i18n)

### Translation Structure

Create comprehensive i18n translations for both English and French. All visible text MUST use the translation framework.

#### English Translations (`frontend/maagi-ui/src/locales/enhanced/en/configuration.json`)

```json
{
  "configuration": {
    "dashboard": {
      "title": "Agency Configuration",
      "subtitle": "Manage your agency settings and preferences",
      "stats": {
        "teamMembers": "Team Members",
        "activeSchedules": "Active Schedules",
        "templates": "Templates",
        "paymentMethods": "Payment Methods",
        "members": "members",
        "schedules": "schedules",
        "custom": "custom",
        "enabled": "enabled"
      }
    },
    "sections": {
      "coreSettings": "Core Settings",
      "communication": "Communication & Automation",
      "documentsPayments": "Documents & Payments",
      "advanced": "Advanced Configuration"
    },
    "modules": {
      "agencyInfo": {
        "title": "Agency Information",
        "description": "{name}",
        "lastUpdated": "Last updated: {time}"
      },
      "team": {
        "title": "Team Management",
        "members": "{count} Active Members",
        "pending": "{count} Pending Invitations",
        "actions": {
          "invite": "Invite Members",
          "manage": "Manage Team"
        }
      },
      "roles": {
        "title": "Roles & Permissions",
        "systemRoles": "{count} System Roles",
        "customRoles": "{count} Custom Roles",
        "actions": {
          "createCustom": "Create Custom Role",
          "viewAll": "View All Roles"
        }
      },
      "notifications": {
        "title": "Notification Center",
        "schedules": "{count} Active Schedules",
        "actions": {
          "setupWhatsApp": "Configure WhatsApp",
          "manageSchedules": "Manage Schedules"
        }
      },
      "templates": {
        "title": "Document Templates",
        "custom": "{count} Custom Templates",
        "generated": "{count} docs generated this month",
        "actions": {
          "create": "Create Template",
          "manage": "Manage Templates"
        }
      },
      "payments": {
        "title": "Payment Gateways",
        "gateways": "{count} Payment Methods Enabled",
        "transactions": "{count} transactions today",
        "actions": {
          "configure": "Configure Gateways"
        }
      }
    },
    "status": {
      "complete": "Complete",
      "incomplete": "Incomplete",
      "warning": "Action Needed",
      "ready": "Ready",
      "notConfigured": "Not Configured"
    },
    "teamInvitations": {
      "title": "Team Invitations",
      "subtitle": "Invite and manage team members",
      "inviteMembers": "Invite Team Members",
      "singleInvitation": "Single Invitation",
      "bulkInvitation": "Bulk Invitations",
      "recentInvitations": "Recent Invitations",
      "pendingInvitations": "Pending Invitations",
      "form": {
        "email": "Email Address",
        "emailPlaceholder": "email@example.com",
        "emailRequired": "Email is required",
        "emailInvalid": "Please enter a valid email address",
        "role": "Role",
        "selectRole": "Select Role",
        "roleRequired": "Role selection is required",
        "department": "Department (Optional)",
        "selectDepartment": "Select Department",
        "customMessage": "Custom Message (Optional)",
        "customMessagePlaceholder": "Welcome to MAAGI! We're excited to have you join our team...",
        "sendInvitation": "Send Invitation",
        "cancel": "Cancel"
      },
      "bulk": {
        "title": "Upload CSV File",
        "dragDrop": "Drag and drop or",
        "browse": "Browse Files",
        "format": "Format: email, role, department, message",
        "downloadTemplate": "Download Template",
        "uploadSuccess": "{count} invitations uploaded successfully",
        "uploadError": "Upload failed: {error}"
      },
      "list": {
        "email": "Email",
        "role": "Role",
        "department": "Department",
        "status": "Status",
        "invitedBy": "Invited By",
        "invitedDate": "Invited",
        "expiresDate": "Expires",
        "actions": "Actions",
        "resend": "Resend",
        "revoke": "Revoke",
        "view": "View Details",
        "noInvitations": "No invitations found",
        "expiringSoon": "Expiring in {days} days"
      },
      "status": {
        "pending": "Pending",
        "accepted": "Accepted",
        "expired": "Expired",
        "revoked": "Revoked"
      },
      "messages": {
        "invitationSent": "Invitation sent successfully",
        "invitationResent": "Invitation resent successfully",
        "invitationRevoked": "Invitation revoked",
        "bulkInviteSuccess": "{successful} of {total} invitations sent successfully",
        "confirmRevoke": "Are you sure you want to revoke this invitation?"
      }
    },
    "notificationConfig": {
      "title": "Notification Configuration",
      "subtitle": "Configure multi-channel notifications and automated schedules",
      "channels": {
        "title": "Communication Channels",
        "email": "Email",
        "sms": "SMS",
        "whatsapp": "WhatsApp Business",
        "status": {
          "configured": "Configured",
          "notConfigured": "Not Configured",
          "active": "Active",
          "testing": "Test Mode"
        },
        "actions": {
          "configure": "Configure",
          "test": "Test Connection",
          "activate": "Activate",
          "deactivate": "Deactivate"
        }
      },
      "whatsapp": {
        "title": "WhatsApp Business API Setup",
        "provider": "Provider",
        "selectProvider": "Select Provider",
        "accountSid": "Account SID",
        "authToken": "Auth Token",
        "phoneNumber": "WhatsApp Number",
        "webhookUrl": "Webhook URL",
        "autoConfigured": "Auto-configured",
        "connectionStatus": "Status",
        "lastTested": "Last tested: {time}",
        "testConnection": "Test Connection",
        "saveConfiguration": "Save Configuration",
        "templates": {
          "title": "Message Templates",
          "description": "WhatsApp requires pre-approved message templates",
          "name": "Template",
          "status": "Status",
          "actions": "Actions",
          "approved": "Approved",
          "pending": "Pending",
          "rejected": "Rejected",
          "edit": "Edit",
          "view": "View",
          "create": "Create New Template"
        }
      },
      "schedules": {
        "title": "Automated Notification Schedules",
        "forRenters": "For Renters",
        "forOwners": "For Owners",
        "rentReminders": {
          "title": "Rent Payment Reminders",
          "enabled": "Enabled",
          "sendVia": "Send via",
          "schedule": "Reminder Schedule",
          "days7Before": "7 days before due date",
          "days3Before": "3 days before due date",
          "days1Before": "1 day before due date",
          "onDueDate": "On due date (5th of month)",
          "days3After": "3 days after due date (late notice)",
          "days7After": "7 days after due date (urgent)",
          "messageTemplate": "Message Template",
          "viewEditTemplate": "View/Edit Template"
        },
        "leaseRenewal": {
          "title": "Lease Renewal Reminders",
          "days90Before": "90 days before expiration",
          "days60Before": "60 days before expiration",
          "days30Before": "30 days before expiration"
        },
        "ownerStatements": {
          "title": "Monthly Statement Generation",
          "generationSchedule": "Generation Schedule",
          "twiceMonthly": "Twice monthly (11th & 20th) - Default",
          "monthly": "Monthly (last day of month)",
          "customDates": "Custom dates",
          "statementTemplate": "Statement Template",
          "selectTemplate": "Select Template",
          "include": "Include",
          "rentCollected": "Rent collected",
          "expensesIncurred": "Expenses incurred",
          "commissionDeducted": "Commission deducted",
          "netPayment": "Net payment",
          "propertyTaxSummary": "Property tax summary"
        },
        "taxReminders": {
          "title": "Property Tax Reminders",
          "quarterlyDeadlines": "Quarterly Payment Deadlines",
          "march15": "March 15 (30 days before, 7 days before)",
          "june15": "June 15 (30 days before, 7 days before)",
          "sept15": "Sept 15 (30 days before, 7 days before)",
          "dec15": "Dec 15 (30 days before, 7 days before)"
        },
        "saveChanges": "Save Changes"
      }
    },
    "paymentConfig": {
      "title": "Payment Gateway Configuration",
      "subtitle": "Configure payment methods for your agency",
      "gateways": {
        "title": "Payment Methods Configuration"
      },
      "stripe": {
        "title": "Credit/Debit Cards (Stripe)",
        "publishableKey": "Publishable Key",
        "secretKey": "Secret Key",
        "webhookSecret": "Webhook Secret",
        "acceptedCards": "Accepted Cards",
        "visa": "Visa",
        "mastercard": "Mastercard",
        "amex": "American Express",
        "transactionFee": "Transaction Fee",
        "passToCustomer": "Pass to customer",
        "absorbByAgency": "Absorb by agency"
      },
      "orangeMoney": {
        "title": "Orange Money",
        "merchantCode": "Merchant Code",
        "apiUsername": "API Username",
        "apiPassword": "API Password",
        "apiKey": "API Key",
        "callbackUrl": "Callback URL",
        "transactionFee": "Transaction Fee: 1.5% + 100 XOF"
      },
      "wave": {
        "title": "Wave Mobile Money",
        "configure": "Configure Wave"
      },
      "mtn": {
        "title": "MTN Mobile Money",
        "configure": "Configure MTN"
      },
      "bankTransfer": {
        "title": "Bank Transfer",
        "bankName": "Bank Name",
        "accountName": "Account Name",
        "accountNumber": "Account Number",
        "swiftBic": "SWIFT/BIC",
        "instructions": "Instructions for Customers",
        "instructionsPlaceholder": "Please include your invoice number in the transfer reference..."
      },
      "defaultPaymentMethod": "Default Payment Method",
      "receiptSettings": {
        "title": "Payment Receipt Settings",
        "autoSend": "Send automatic receipt after successful payment",
        "includeDetails": "Include transaction details",
        "attachInvoice": "Attach payment invoice"
      },
      "actions": {
        "testConnection": "Test Connection",
        "save": "Save",
        "saveActivate": "Save & Activate",
        "activate": "Activate",
        "deactivate": "Deactivate",
        "disable": "Disable",
        "delete": "Delete",
        "saveAll": "Save All Changes"
      },
      "status": {
        "active": "Active",
        "configured": "Configured, Not Active",
        "testing": "In Test Mode",
        "notConfigured": "Not Configured"
      }
    },
    "agencySettings": {
      "title": "Agency Information",
      "subtitle": "Manage your agency's profile and branding",
      "agencyDetails": {
        "title": "Agency Details",
        "agencyName": "Agency Name",
        "legalName": "Legal Name",
        "registrationNumber": "Registration Number",
        "taxId": "Tax ID / TIN",
        "contactEmail": "Contact Email",
        "phoneNumber": "Phone Number",
        "address": "Address",
        "website": "Website"
      },
      "branding": {
        "title": "Branding",
        "logo": "Logo",
        "currentLogo": "Current Logo",
        "recommended": "Recommended: 300x100px, PNG",
        "maxSize": "Max size: 2MB",
        "uploadNewLogo": "Upload New Logo",
        "removeLogo": "Remove Logo",
        "primaryColor": "Primary Brand Color",
        "secondaryColor": "Secondary Brand Color",
        "accentColor": "Accent Color"
      },
      "regional": {
        "title": "Regional Settings",
        "defaultCurrency": "Default Currency",
        "additionalCurrencies": "Additional Currencies",
        "timezone": "Timezone",
        "defaultLanguage": "Default Language",
        "dateFormat": "Date Format",
        "numberFormat": "Number Format"
      },
      "currencies": {
        "xof": "XOF - West African CFA franc",
        "eur": "EUR - Euro",
        "usd": "USD - US Dollar",
        "ghs": "GHS - Ghanaian Cedi"
      },
      "languages": {
        "fr": "Français (French)",
        "en": "English"
      },
      "dateFormats": {
        "dmySlash": "DD/MM/YYYY (31/12/2025)",
        "mdySlash": "MM/DD/YYYY (12/31/2025)",
        "ymdDash": "YYYY-MM-DD (2025-12-31)"
      },
      "numberFormats": {
        "international": "1,234.56 (International)",
        "french": "1 234,56 (French)",
        "german": "1.234,56 (German)"
      },
      "actions": {
        "saveChanges": "Save Changes"
      }
    },
    "common": {
      "actions": {
        "save": "Save",
        "cancel": "Cancel",
        "edit": "Edit",
        "delete": "Delete",
        "view": "View",
        "create": "Create",
        "configure": "Configure",
        "test": "Test",
        "activate": "Activate",
        "deactivate": "Deactivate",
        "enable": "Enable",
        "disable": "Disable",
        "viewDetails": "View Details",
        "manageSettings": "Manage Settings"
      },
      "status": {
        "active": "Active",
        "inactive": "Inactive",
        "enabled": "Enabled",
        "disabled": "Disabled",
        "configured": "Configured",
        "notConfigured": "Not Configured",
        "healthy": "Healthy",
        "warning": "Warning",
        "error": "Error"
      },
      "messages": {
        "saveSuccess": "Changes saved successfully",
        "saveFailed": "Failed to save changes",
        "deleteSuccess": "Deleted successfully",
        "deleteFailed": "Failed to delete",
        "testSuccess": "Test successful",
        "testFailed": "Test failed",
        "loading": "Loading...",
        "noData": "No data available",
        "confirmDelete": "Are you sure you want to delete this item?",
        "unsavedChanges": "You have unsaved changes. Are you sure you want to leave?"
      }
    }
  }
}
```

#### French Translations (`frontend/maagi-ui/src/locales/enhanced/fr/configuration.json`)

```json
{
  "configuration": {
    "dashboard": {
      "title": "Configuration de l'Agence",
      "subtitle": "Gérez les paramètres et préférences de votre agence",
      "stats": {
        "teamMembers": "Membres de l'Équipe",
        "activeSchedules": "Planifications Actives",
        "templates": "Modèles",
        "paymentMethods": "Modes de Paiement",
        "members": "membres",
        "schedules": "planifications",
        "custom": "personnalisés",
        "enabled": "activés"
      }
    },
    "sections": {
      "coreSettings": "Paramètres Principaux",
      "communication": "Communication et Automatisation",
      "documentsPayments": "Documents et Paiements",
      "advanced": "Configuration Avancée"
    },
    "modules": {
      "agencyInfo": {
        "title": "Informations de l'Agence",
        "description": "{name}",
        "lastUpdated": "Dernière mise à jour : {time}"
      },
      "team": {
        "title": "Gestion de l'Équipe",
        "members": "{count} Membres Actifs",
        "pending": "{count} Invitations en Attente",
        "actions": {
          "invite": "Inviter des Membres",
          "manage": "Gérer l'Équipe"
        }
      },
      "roles": {
        "title": "Rôles et Permissions",
        "systemRoles": "{count} Rôles Système",
        "customRoles": "{count} Rôles Personnalisés",
        "actions": {
          "createCustom": "Créer un Rôle Personnalisé",
          "viewAll": "Voir Tous les Rôles"
        }
      },
      "notifications": {
        "title": "Centre de Notifications",
        "schedules": "{count} Planifications Actives",
        "actions": {
          "setupWhatsApp": "Configurer WhatsApp",
          "manageSchedules": "Gérer les Planifications"
        }
      },
      "templates": {
        "title": "Modèles de Documents",
        "custom": "{count} Modèles Personnalisés",
        "generated": "{count} documents générés ce mois",
        "actions": {
          "create": "Créer un Modèle",
          "manage": "Gérer les Modèles"
        }
      },
      "payments": {
        "title": "Passerelles de Paiement",
        "gateways": "{count} Modes de Paiement Activés",
        "transactions": "{count} transactions aujourd'hui",
        "actions": {
          "configure": "Configurer les Passerelles"
        }
      }
    },
    "status": {
      "complete": "Complet",
      "incomplete": "Incomplet",
      "warning": "Action Requise",
      "ready": "Prêt",
      "notConfigured": "Non Configuré"
    },
    "teamInvitations": {
      "title": "Invitations d'Équipe",
      "subtitle": "Inviter et gérer les membres de l'équipe",
      "inviteMembers": "Inviter des Membres de l'Équipe",
      "singleInvitation": "Invitation Individuelle",
      "bulkInvitation": "Invitations en Masse",
      "recentInvitations": "Invitations Récentes",
      "pendingInvitations": "Invitations en Attente",
      "form": {
        "email": "Adresse E-mail",
        "emailPlaceholder": "email@example.com",
        "emailRequired": "L'e-mail est requis",
        "emailInvalid": "Veuillez saisir une adresse e-mail valide",
        "role": "Rôle",
        "selectRole": "Sélectionner un Rôle",
        "roleRequired": "La sélection du rôle est requise",
        "department": "Département (Optionnel)",
        "selectDepartment": "Sélectionner un Département",
        "customMessage": "Message Personnalisé (Optionnel)",
        "customMessagePlaceholder": "Bienvenue chez MAAGI ! Nous sommes ravis de vous accueillir dans notre équipe...",
        "sendInvitation": "Envoyer l'Invitation",
        "cancel": "Annuler"
      },
      "bulk": {
        "title": "Télécharger un Fichier CSV",
        "dragDrop": "Glisser-déposer ou",
        "browse": "Parcourir les Fichiers",
        "format": "Format : email, rôle, département, message",
        "downloadTemplate": "Télécharger le Modèle",
        "uploadSuccess": "{count} invitations téléchargées avec succès",
        "uploadError": "Échec du téléchargement : {error}"
      },
      "list": {
        "email": "E-mail",
        "role": "Rôle",
        "department": "Département",
        "status": "Statut",
        "invitedBy": "Invité Par",
        "invitedDate": "Invité",
        "expiresDate": "Expire",
        "actions": "Actions",
        "resend": "Renvoyer",
        "revoke": "Révoquer",
        "view": "Voir les Détails",
        "noInvitations": "Aucune invitation trouvée",
        "expiringSoon": "Expire dans {days} jours"
      },
      "status": {
        "pending": "En Attente",
        "accepted": "Accepté",
        "expired": "Expiré",
        "revoked": "Révoqué"
      },
      "messages": {
        "invitationSent": "Invitation envoyée avec succès",
        "invitationResent": "Invitation renvoyée avec succès",
        "invitationRevoked": "Invitation révoquée",
        "bulkInviteSuccess": "{successful} invitations sur {total} envoyées avec succès",
        "confirmRevoke": "Êtes-vous sûr de vouloir révoquer cette invitation ?"
      }
    },
    "notificationConfig": {
      "title": "Configuration des Notifications",
      "subtitle": "Configurer les notifications multi-canaux et les planifications automatisées",
      "channels": {
        "title": "Canaux de Communication",
        "email": "E-mail",
        "sms": "SMS",
        "whatsapp": "WhatsApp Business",
        "status": {
          "configured": "Configuré",
          "notConfigured": "Non Configuré",
          "active": "Actif",
          "testing": "Mode Test"
        },
        "actions": {
          "configure": "Configurer",
          "test": "Tester la Connexion",
          "activate": "Activer",
          "deactivate": "Désactiver"
        }
      },
      "whatsapp": {
        "title": "Configuration de l'API WhatsApp Business",
        "provider": "Fournisseur",
        "selectProvider": "Sélectionner un Fournisseur",
        "accountSid": "SID du Compte",
        "authToken": "Jeton d'Authentification",
        "phoneNumber": "Numéro WhatsApp",
        "webhookUrl": "URL Webhook",
        "autoConfigured": "Configuré automatiquement",
        "connectionStatus": "Statut",
        "lastTested": "Dernier test : {time}",
        "testConnection": "Tester la Connexion",
        "saveConfiguration": "Enregistrer la Configuration",
        "templates": {
          "title": "Modèles de Messages",
          "description": "WhatsApp nécessite des modèles de messages pré-approuvés",
          "name": "Modèle",
          "status": "Statut",
          "actions": "Actions",
          "approved": "Approuvé",
          "pending": "En Attente",
          "rejected": "Rejeté",
          "edit": "Modifier",
          "view": "Voir",
          "create": "Créer un Nouveau Modèle"
        }
      },
      "schedules": {
        "title": "Planifications de Notifications Automatisées",
        "forRenters": "Pour les Locataires",
        "forOwners": "Pour les Propriétaires",
        "rentReminders": {
          "title": "Rappels de Paiement de Loyer",
          "enabled": "Activé",
          "sendVia": "Envoyer via",
          "schedule": "Planification des Rappels",
          "days7Before": "7 jours avant l'échéance",
          "days3Before": "3 jours avant l'échéance",
          "days1Before": "1 jour avant l'échéance",
          "onDueDate": "À l'échéance (5 du mois)",
          "days3After": "3 jours après l'échéance (avis de retard)",
          "days7After": "7 jours après l'échéance (urgent)",
          "messageTemplate": "Modèle de Message",
          "viewEditTemplate": "Voir/Modifier le Modèle"
        },
        "leaseRenewal": {
          "title": "Rappels de Renouvellement de Bail",
          "days90Before": "90 jours avant l'expiration",
          "days60Before": "60 jours avant l'expiration",
          "days30Before": "30 jours avant l'expiration"
        },
        "ownerStatements": {
          "title": "Génération de Relevés Mensuels",
          "generationSchedule": "Planification de Génération",
          "twiceMonthly": "Deux fois par mois (11 et 20) - Par Défaut",
          "monthly": "Mensuel (dernier jour du mois)",
          "customDates": "Dates personnalisées",
          "statementTemplate": "Modèle de Relevé",
          "selectTemplate": "Sélectionner un Modèle",
          "include": "Inclure",
          "rentCollected": "Loyer perçu",
          "expensesIncurred": "Dépenses engagées",
          "commissionDeducted": "Commission déduite",
          "netPayment": "Paiement net",
          "propertyTaxSummary": "Résumé de la taxe foncière"
        },
        "taxReminders": {
          "title": "Rappels de Taxe Foncière",
          "quarterlyDeadlines": "Échéances Trimestrielles de Paiement",
          "march15": "15 Mars (30 jours avant, 7 jours avant)",
          "june15": "15 Juin (30 jours avant, 7 jours avant)",
          "sept15": "15 Sept (30 jours avant, 7 jours avant)",
          "dec15": "15 Déc (30 jours avant, 7 jours avant)"
        },
        "saveChanges": "Enregistrer les Modifications"
      }
    },
    "paymentConfig": {
      "title": "Configuration de la Passerelle de Paiement",
      "subtitle": "Configurer les modes de paiement pour votre agence",
      "gateways": {
        "title": "Configuration des Modes de Paiement"
      },
      "stripe": {
        "title": "Cartes de Crédit/Débit (Stripe)",
        "publishableKey": "Clé Publique",
        "secretKey": "Clé Secrète",
        "webhookSecret": "Secret Webhook",
        "acceptedCards": "Cartes Acceptées",
        "visa": "Visa",
        "mastercard": "Mastercard",
        "amex": "American Express",
        "transactionFee": "Frais de Transaction",
        "passToCustomer": "Transférer au client",
        "absorbByAgency": "Absorber par l'agence"
      },
      "orangeMoney": {
        "title": "Orange Money",
        "merchantCode": "Code Marchand",
        "apiUsername": "Nom d'Utilisateur API",
        "apiPassword": "Mot de Passe API",
        "apiKey": "Clé API",
        "callbackUrl": "URL de Callback",
        "transactionFee": "Frais de Transaction : 1,5% + 100 XOF"
      },
      "wave": {
        "title": "Wave Mobile Money",
        "configure": "Configurer Wave"
      },
      "mtn": {
        "title": "MTN Mobile Money",
        "configure": "Configurer MTN"
      },
      "bankTransfer": {
        "title": "Virement Bancaire",
        "bankName": "Nom de la Banque",
        "accountName": "Nom du Compte",
        "accountNumber": "Numéro de Compte",
        "swiftBic": "SWIFT/BIC",
        "instructions": "Instructions pour les Clients",
        "instructionsPlaceholder": "Veuillez inclure votre numéro de facture dans la référence de virement..."
      },
      "defaultPaymentMethod": "Mode de Paiement Par Défaut",
      "receiptSettings": {
        "title": "Paramètres de Reçu de Paiement",
        "autoSend": "Envoyer automatiquement un reçu après un paiement réussi",
        "includeDetails": "Inclure les détails de transaction",
        "attachInvoice": "Joindre la facture de paiement"
      },
      "actions": {
        "testConnection": "Tester la Connexion",
        "save": "Enregistrer",
        "saveActivate": "Enregistrer et Activer",
        "activate": "Activer",
        "deactivate": "Désactiver",
        "disable": "Désactiver",
        "delete": "Supprimer",
        "saveAll": "Enregistrer Tous les Changements"
      },
      "status": {
        "active": "Actif",
        "configured": "Configuré, Non Actif",
        "testing": "En Mode Test",
        "notConfigured": "Non Configuré"
      }
    },
    "agencySettings": {
      "title": "Informations de l'Agence",
      "subtitle": "Gérer le profil et l'image de marque de votre agence",
      "agencyDetails": {
        "title": "Détails de l'Agence",
        "agencyName": "Nom de l'Agence",
        "legalName": "Raison Sociale",
        "registrationNumber": "Numéro d'Enregistrement",
        "taxId": "Numéro Fiscal / NIF",
        "contactEmail": "E-mail de Contact",
        "phoneNumber": "Numéro de Téléphone",
        "address": "Adresse",
        "website": "Site Web"
      },
      "branding": {
        "title": "Image de Marque",
        "logo": "Logo",
        "currentLogo": "Logo Actuel",
        "recommended": "Recommandé : 300x100px, PNG",
        "maxSize": "Taille max : 2 Mo",
        "uploadNewLogo": "Télécharger un Nouveau Logo",
        "removeLogo": "Supprimer le Logo",
        "primaryColor": "Couleur Primaire de la Marque",
        "secondaryColor": "Couleur Secondaire de la Marque",
        "accentColor": "Couleur d'Accent"
      },
      "regional": {
        "title": "Paramètres Régionaux",
        "defaultCurrency": "Devise Par Défaut",
        "additionalCurrencies": "Devises Supplémentaires",
        "timezone": "Fuseau Horaire",
        "defaultLanguage": "Langue Par Défaut",
        "dateFormat": "Format de Date",
        "numberFormat": "Format de Nombre"
      },
      "currencies": {
        "xof": "XOF - Franc CFA Ouest-africain",
        "eur": "EUR - Euro",
        "usd": "USD - Dollar Américain",
        "ghs": "GHS - Cedi Ghanéen"
      },
      "languages": {
        "fr": "Français",
        "en": "Anglais"
      },
      "dateFormats": {
        "dmySlash": "JJ/MM/AAAA (31/12/2025)",
        "mdySlash": "MM/JJ/AAAA (12/31/2025)",
        "ymdDash": "AAAA-MM-JJ (2025-12-31)"
      },
      "numberFormats": {
        "international": "1,234.56 (International)",
        "french": "1 234,56 (Français)",
        "german": "1.234,56 (Allemand)"
      },
      "actions": {
        "saveChanges": "Enregistrer les Modifications"
      }
    },
    "common": {
      "actions": {
        "save": "Enregistrer",
        "cancel": "Annuler",
        "edit": "Modifier",
        "delete": "Supprimer",
        "view": "Voir",
        "create": "Créer",
        "configure": "Configurer",
        "test": "Tester",
        "activate": "Activer",
        "deactivate": "Désactiver",
        "enable": "Activer",
        "disable": "Désactiver",
        "viewDetails": "Voir les Détails",
        "manageSettings": "Gérer les Paramètres"
      },
      "status": {
        "active": "Actif",
        "inactive": "Inactif",
        "enabled": "Activé",
        "disabled": "Désactivé",
        "configured": "Configuré",
        "notConfigured": "Non Configuré",
        "healthy": "Sain",
        "warning": "Avertissement",
        "error": "Erreur"
      },
      "messages": {
        "saveSuccess": "Modifications enregistrées avec succès",
        "saveFailed": "Échec de l'enregistrement des modifications",
        "deleteSuccess": "Supprimé avec succès",
        "deleteFailed": "Échec de la suppression",
        "testSuccess": "Test réussi",
        "testFailed": "Test échoué",
        "loading": "Chargement...",
        "noData": "Aucune donnée disponible",
        "confirmDelete": "Êtes-vous sûr de vouloir supprimer cet élément ?",
        "unsavedChanges": "Vous avez des modifications non enregistrées. Êtes-vous sûr de vouloir quitter ?"
      }
    }
  }
}
```

---

## Testing Strategy

### Unit Tests

```typescript
// File: frontend/maagi-ui/tests/unit/composables/useTeamInvitations.spec.ts
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useTeamInvitations } from '@/features/configuration/composables/useTeamInvitations'

describe('useTeamInvitations', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('should fetch invitations', async () => {
    const { fetchInvitations, invitations } = useTeamInvitations()

    await fetchInvitations()

    expect(invitations.value).toBeDefined()
    expect(Array.isArray(invitations.value)).toBe(true)
  })

  it('should filter pending invitations', async () => {
    const { fetchInvitations, pendingInvitations } = useTeamInvitations()

    await fetchInvitations()

    expect(pendingInvitations.value.every(inv => inv.status === 'pending')).toBe(true)
  })

  it('should create invitation', async () => {
    const { createInvitation, invitations } = useTeamInvitations()

    const newInvitation = await createInvitation({
      email: 'test@example.com',
      roleId: 'role-1',
      departmentId: null,
      customMessage: 'Welcome!'
    })

    expect(newInvitation).toBeDefined()
    expect(newInvitation.email).toBe('test@example.com')
  })
})
```

### E2E Tests

```typescript
// File: frontend/maagi-ui/tests/e2e/configuration/team-invitations.spec.ts
import { test, expect } from '@playwright/test'

test.describe('Team Invitation Flow', () => {
  test.beforeEach(async ({ page }) => {
    // Login as admin
    await page.goto('/login')
    await page.fill('[data-testid="email"]', 'admin@maagi-demo.com')
    await page.fill('[data-testid="password"]', 'password123')
    await page.click('[data-testid="login-button"]')
    await expect(page).toHaveURL(/\/dashboard/)
  })

  test('should navigate to configuration dashboard', async ({ page }) => {
    await page.goto('/configuration')

    await expect(page.locator('h1')).toContainText('Agency Configuration')
  })

  test('should create single invitation', async ({ page }) => {
    await page.goto('/configuration/team')

    // Click invite button
    await page.click('[data-testid="invite-member-button"]')

    // Fill form
    await page.fill('[data-testid="invitation-email"]', 'newmember@example.com')
    await page.selectOption('[data-testid="invitation-role"]', 'property-manager')
    await page.fill('[data-testid="custom-message"]', 'Welcome to our team!')

    // Submit
    await page.click('[data-testid="send-invitation-button"]')

    // Verify success
    await expect(page.locator('[data-testid="success-toast"]')).toBeVisible()
    await expect(page.locator('text=newmember@example.com')).toBeVisible()
  })

  test('should resend invitation', async ({ page }) => {
    await page.goto('/configuration/team')

    // Find pending invitation
    const invitationRow = page.locator('[data-testid="invitation-row"]').first()

    // Click resend
    await invitationRow.locator('[data-testid="resend-button"]').click()

    // Confirm in modal
    await page.click('[data-testid="confirm-resend"]')

    // Verify success
    await expect(page.locator('[data-testid="success-toast"]')).toContainText('resent')
  })

  test('should validate email format', async ({ page }) => {
    await page.goto('/configuration/team')

    await page.click('[data-testid="invite-member-button"]')
    await page.fill('[data-testid="invitation-email"]', 'invalid-email')
    await page.click('[data-testid="send-invitation-button"]')

    // Should show validation error
    await expect(page.locator('[data-testid="email-error"]')).toContainText('valid email')
  })
})

test.describe('Notification Configuration', () => {
  test('should configure WhatsApp channel', async ({ page }) => {
    await page.goto('/login')
    await page.fill('[data-testid="email"]', 'admin@maagi-demo.com')
    await page.fill('[data-testid="password"]', 'password123')
    await page.click('[data-testid="login-button"]')

    await page.goto('/configuration/notifications')

    // Navigate to WhatsApp tab
    await page.click('[data-testid="whatsapp-tab"]')

    // Fill configuration
    await page.selectOption('[data-testid="provider-select"]', 'twilio')
    await page.fill('[data-testid="account-sid"]', 'AC1234567890')
    await page.fill('[data-testid="auth-token"]', 'test_token_123')
    await page.fill('[data-testid="phone-number"]', '+22512345678')

    // Test connection
    await page.click('[data-testid="test-connection-button"]')

    // Wait for test result
    await expect(page.locator('[data-testid="connection-status"]')).toContainText('Connected')

    // Save configuration
    await page.click('[data-testid="save-configuration-button"]')

    // Verify success
    await expect(page.locator('[data-testid="success-toast"]')).toBeVisible()
  })
})
```

---

## Deployment Plan

### Pre-Deployment Checklist

**Backend:**
- [ ] All database migrations tested
- [ ] API endpoints tested with Postman/Insomnia
- [ ] Unit tests passing (>80% coverage)
- [ ] Integration tests passing
- [ ] API documentation updated (Swagger/OpenAPI)
- [ ] Sensitive data encryption verified
- [ ] Rate limiting configured
- [ ] Logging and monitoring configured

**Frontend:**
- [ ] All components built and tested
- [ ] Unit tests passing
- [ ] E2E tests passing
- [ ] TypeScript compilation successful
- [ ] Linting errors resolved
- [ ] Accessibility audit passed (WCAG 2.1 AA)
- [ ] Performance metrics within targets (<3s load time)
- [ ] All translations complete (English + French)
- [ ] Mobile responsiveness verified
- [ ] Cross-browser testing completed (Chrome, Firefox, Safari)

**Infrastructure:**
- [ ] Environment variables configured
- [ ] Third-party API keys configured (encrypted)
- [ ] Webhook endpoints configured
- [ ] SSL/TLS certificates verified
- [ ] CDN configuration updated

### Deployment Sequence

**Phase 1: Database Migration**
```bash
# Run database migrations
cd internal/infrastructure/database/migrations
goose -dir . postgres "user=maagi_user password=xxx dbname=maagi_db sslmode=disable" up

# Verify migration success
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c \
  "SELECT version_id FROM goose_db_version ORDER BY id DESC LIMIT 5;"
```

**Phase 2: Backend Deployment**
```bash
# Build backend
make build

# Run tests
make test
make test-integration

# Deploy to staging
make deploy-staging

# Smoke test staging
curl https://staging.maagi.com/api/v1/health
```

**Phase 3: Frontend Deployment**
```bash
cd frontend/maagi-ui

# Build production bundle
npm run build

# Run pre-deploy checks
npm run type-check
npm run lint

# Deploy to staging
npm run deploy:staging

# E2E tests on staging
npm run test:e2e -- --base-url=https://staging.maagi.com
```

**Phase 4: Production Deployment**
```bash
# Backend
make deploy-production

# Frontend
npm run deploy:production

# Monitor logs
docker-compose logs -f api
```

### Post-Deployment Verification

- [ ] Smoke test all endpoints
- [ ] Verify dashboard loads correctly
- [ ] Test invitation flow end-to-end
- [ ] Test notification configuration
- [ ] Test payment gateway configuration
- [ ] Verify i18n translations (French/English)
- [ ] Check analytics/monitoring dashboards
- [ ] Review error logs for any issues

### Rollback Plan

```bash
# Rollback backend
make rollback-production

# Rollback database migration
goose -dir internal/infrastructure/database/migrations \
  postgres "connectionString" down

# Rollback frontend
npm run rollback:production
```

---

## Gap Analysis

### Backend API Gaps

Based on codebase review, the following backend components are **MISSING** and must be implemented:

#### 1. Team Invitation Management

**Status**: ❌ **MISSING - Must Implement**

**Required:**
- `internal/modules/configuration/domain/team_invitation.go` - Domain entity
- `internal/modules/configuration/application/services/team_invitation_service.go` - Business logic
- `internal/modules/configuration/infrastructure/repositories/postgres_invitation_repo.go` - Persistence
- `internal/modules/configuration/presentation/handlers/team_invitation_handler.go` - HTTP handlers
- Database migration for `configuration_management.team_invitations` table

**Current State:**
- Basic user management exists in `internal/modules/auth`
- No invitation system with expiration, codes, or resend functionality

#### 2. Notification Configuration & Scheduling

**Status**: ⚠️ **PARTIAL - Needs Extension**

**Exists:**
- `internal/modules/notifications/application/services/notification_service.go` - Basic notification sending
- Email, SMS interfaces defined

**Missing:**
- Notification schedule configuration and storage
- Channel configuration management (WhatsApp, SMS providers)
- Automated scheduling engine
- Template management for notifications

**Required:**
- `internal/modules/configuration/domain/notification_schedule.go`
- `internal/modules/configuration/domain/communication_channel.go`
- `internal/modules/configuration/application/services/notification_config_service.go`
- Database migrations for schedules and channels

#### 3. Payment Gateway Configuration

**Status**: ❌ **MISSING - Must Implement**

**Exists:**
- `internal/modules/financial/presentation/handlers/payment_handler.go` - Payment processing
- Basic payment entities

**Missing:**
- Gateway configuration management
- Multi-gateway support (Stripe, Orange Money, Wave, MTN)
- Gateway testing interface
- Transaction fee configuration

**Required:**
- `internal/modules/configuration/domain/payment_gateway.go`
- `internal/modules/configuration/application/services/payment_config_service.go`
- Database migration for `configuration_management.payment_gateways` table

#### 4. Agency Branding & Settings

**Status**: ❌ **MISSING - Must Implement**

**Exists:**
- `internal/modules/tenant` module has basic tenant management
- No agency-specific branding configuration

**Required:**
- `internal/modules/configuration/domain/agency_settings.go`
- `internal/modules/configuration/application/services/agency_settings_service.go`
- Logo upload integration with file service
- Database migration for `configuration_management.agency_settings` table

#### 5. Custom Role Creation

**Status**: ⚠️ **PARTIAL - Needs Extension**

**Exists:**
- `internal/modules/auth/domain/role.go` - System roles defined
- Role assignment logic

**Missing:**
- Custom role creation API
- Dynamic permission assignment
- Role hierarchy management

**Required:**
- `internal/modules/auth/application/services/custom_role_service.go`
- Extended permission builder logic

#### 6. Document Template Customization

**Status**: ⚠️ **PARTIAL - Needs Extension**

**Exists:**
- `internal/modules/documents/application/services/template_service.go` - Template management
- `internal/modules/documents/application/services/brand_management_service.go` - Branding

**Missing:**
- Agency-specific template customization
- Visual template editor backend support
- Template variable management

**Required:**
- `internal/modules/documents/application/services/template_customization_service.go`
- Enhanced template rendering with custom variables

### Frontend Component Gaps

Based on codebase review:

#### 1. Configuration Module Structure

**Status**: ❌ **MISSING - Must Create**

**Required:**
- Entire `frontend/maagi-ui/src/features/configuration/` directory structure
- All views, components, composables, services, stores

#### 2. Dashboard Components

**Status**: ❌ **MISSING - Must Create**

**Required:**
- `ConfigurationDashboard.vue`
- `ModuleCard.vue`
- `StatCard.vue`
- `StatusBadge.vue`
- `ConfigurationSection.vue`

#### 3. Team Invitation Components

**Status**: ⚠️ **PARTIAL**

**Exists:**
- Basic invitation list component (may need enhancement)

**Missing:**
- Full invitation form
- Bulk upload component
- Invitation status tracking

#### 4. Notification Configuration UI

**Status**: ❌ **MISSING - Must Create**

All notification configuration components are missing.

#### 5. Payment Configuration UI

**Status**: ❌ **MISSING - Must Create**

All payment gateway configuration components are missing.

### Third-Party Integration Gaps

#### 1. WhatsApp Business API

**Status**: ❌ **NOT INTEGRATED**

**Required:**
- Twilio WhatsApp Business integration
- Message template approval workflow
- Webhook handling for delivery status

#### 2. Mobile Money Providers

**Status**: ❌ **NOT INTEGRATED**

**Required:**
- Orange Money API integration
- Wave API integration
- MTN Money API integration

### Security & Compliance Gaps

#### 1. Sensitive Data Encryption

**Status**: ⚠️ **NEEDS IMPLEMENTATION**

**Required:**
- Encryption for payment gateway credentials
- Encryption for communication channel secrets (API keys, tokens)
- Secure storage and retrieval

#### 2. Audit Logging

**Status**: ⚠️ **NEEDS ENHANCEMENT**

**Required:**
- Log all configuration changes
- Track who made changes and when
- Compliance audit trail

### Summary of Implementation Effort

| Component | Status | Effort (weeks) |
|-----------|--------|----------------|
| Team Invitation Backend | ❌ Missing | 2 weeks |
| Notification Config Backend | ⚠️ Partial | 3 weeks |
| Payment Config Backend | ❌ Missing | 2 weeks |
| Agency Settings Backend | ❌ Missing | 1 week |
| Custom Role Backend | ⚠️ Partial | 1 week |
| Template Customization Backend | ⚠️ Partial | 1 week |
| **Backend Total** | | **10 weeks** |
| Configuration Dashboard Frontend | ❌ Missing | 2 weeks |
| Team Management Frontend | ⚠️ Partial | 2 weeks |
| Notification Config Frontend | ❌ Missing | 3 weeks |
| Payment Config Frontend | ❌ Missing | 2 weeks |
| Template Management Frontend | ❌ Missing | 2 weeks |
| Agency Settings Frontend | ❌ Missing | 1 week |
| **Frontend Total** | | **12 weeks** |
| Testing & QA | | 3 weeks |
| Documentation | | 1 week |
| **GRAND TOTAL** | | **26 weeks** |

---

## Next Steps

1. **Review and Approval** - Stakeholder review of this implementation plan
2. **Resource Allocation** - Assign backend and frontend developers
3. **Sprint Planning** - Break down phases into 2-week sprints
4. **Backend Kickoff** - Start with Phase 1 (database schemas and base services)
5. **Frontend Kickoff** - Parallel development of dashboard shell and routing
6. **Integration Testing** - Continuous integration between frontend and backend
7. **User Acceptance Testing** - Test with real users from MAAGI Demo Company tenant
8. **Production Deployment** - Gradual rollout with monitoring

---

**Document Control:**
- Version: 1.0
- Last Updated: 2025-11-22
- Next Review: After Phase 1 completion
