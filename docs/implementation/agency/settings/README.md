# Agency Configuration Portal - Implementation Documentation

This directory contains comprehensive implementation documentation for the Agency Configuration Portal (Option 2: Modular Configuration Dashboard).

## 🚨 IMPORTANT: Start with the Roadmap

**New to this project? Start here:** [IMPLEMENTATION_ROADMAP.md](./IMPLEMENTATION_ROADMAP.md) 🎯

**For detailed specifications, use:** [REVISED_IMPLEMENTATION_PLAN.md](./REVISED_IMPLEMENTATION_PLAN.md) ⭐

The REVISED plan maximizes reuse of existing infrastructure and reduces implementation effort by **50%** (12-14 weeks vs. 26 weeks)!

## Overview

The Agency Configuration Portal provides a modern, card-based dashboard interface for managing all aspects of agency configuration including team management, roles & permissions, notifications, document templates, payment gateways, and agency settings.

## Documentation

### Main Documents

- **[REVISED_IMPLEMENTATION_PLAN.md](./REVISED_IMPLEMENTATION_PLAN.md)** ⭐ **USE THIS ONE** - Revised plan maximizing reuse of existing infrastructure:
  - Reuses existing `team_invitations`, `tenant_settings`, `brand_settings` tables
  - Extends existing APIs instead of creating new ones
  - **12-14 weeks** total effort (vs 26 weeks in original)
  - Minimal new tables (0-2 instead of 5)

- **[IMPLEMENTATION_PLAN.md](./IMPLEMENTATION_PLAN.md)** (Superseded) - Original comprehensive plan with detailed specifications for backend and frontend development, including:
  - Architecture overview and system design
  - Database schemas for all configuration tables
  - Complete API endpoint specifications
  - Frontend component structure and implementation
  - Full i18n translations (English & French)
  - Testing strategy (unit tests, E2E tests)
  - Deployment plan and rollback procedures
  - **Gap analysis** identifying all missing backend and frontend components

- **[SCHEDULING_AND_EVENTS_ARCHITECTURE.md](./SCHEDULING_AND_EVENTS_ARCHITECTURE.md)** - Reusable scheduling framework and event-driven architecture:
  - Universal scheduler service abstraction
  - Database schema for schedule definitions and tenant schedules
  - NATS JetStream integration for event-driven execution
  - Outbox/Inbox pattern for reliable event delivery
  - Migration strategy from module-specific to universal scheduler
  - Complete implementation guide with code examples

- **[IMPLEMENTATION_ROADMAP.md](./IMPLEMENTATION_ROADMAP.md)** 🎯 **START HERE** - Complete implementation roadmap:
  - 6 phases broken down into 2-week sprints
  - Clear task checklists and deliverables
  - Documentation navigation guide
  - Development patterns and best practices
  - Testing strategy and success criteria
  - Common pitfalls and solutions
  - Immediate next steps to get started

- **[IMPORT_MODULE_ANALYSIS.md](./IMPORT_MODULE_ANALYSIS.md)** 🔍 **TECHNICAL ANALYSIS** - Import module job system comparison:
  - Analysis of existing `import_management.import_jobs` system
  - Reusable patterns: status tracking, progress metrics, JSONB errors, real-time notifications
  - Gaps identified: outbox/inbox pattern, horizontal scalability, idempotency
  - Alignment recommendations for scheduling framework
  - Goose migration format patterns

- **[SCHEDULE_CONFIGURATION_UX.md](./SCHEDULE_CONFIGURATION_UX.md)** 🎨 **UX & TIMEZONE STRATEGY** - How agencies configure schedules:
  - Complete UI/UX designs for schedule configuration
  - Three timezone strategies: agency, tenant, custom
  - Vue component examples with timezone preview
  - User workflows and edge case handling
  - Database schema for timezone support

- **[EXISTING_ENDPOINTS_ANALYSIS.md](./EXISTING_ENDPOINTS_ANALYSIS.md)** ✅ **ENDPOINT REUSE ANALYSIS** - Which endpoints exist vs. needed:
  - Team invitations: **All endpoints exist** - `/api/v1/users/invitations/*` (reuse!)
  - Notification schedules: **New endpoints needed** - `/api/v1/schedules/*`
  - Effort savings: 1 week backend work eliminated
  - Detailed API specifications and integration examples
  - Async/sync endpoint categorization

- **[RECURRING_SCHEDULES_DEPRECATION.md](./RECURRING_SCHEDULES_DEPRECATION.md)** 🔄 **DEPRECATION & MIGRATION PLAN** - How to sunset invoice-specific schedules:
  - Analysis of existing `/api/v1/recurring-schedules` endpoints (11 total)
  - Migration strategy from invoice-specific to universal scheduling framework
  - 6-month deprecation timeline with soft sunset
  - Data migration scripts with automatic and manual options
  - Backward compatibility approach during coexistence period
  - Frontend impact and service adapter updates
  - Rollback plan and testing strategy

### Related Documents

- [Agency Configuration Proposal (Option 2)](../../../proposals/agency-portal/configuration/agency-configuration-portal-proposal.md#alternative-2-modular-configuration-dashboard)
- [Implementation Guide](../../../proposals/agency-portal/configuration/IMPLEMENTATION_GUIDE.md#alternative-2-modular-configuration-dashboard)
- [Design System](../../../proposals/agency-portal/configuration/design-system.md)

## Quick Reference

### Implementation Phases

| Phase | Timeline | Focus Area |
|-------|----------|------------|
| Phase 1 | Weeks 1-4 | Foundation & Core Infrastructure |
| Phase 2 | Weeks 5-8 | Team Management & Roles |
| Phase 3 | Weeks 9-12 | Communication & Notifications |
| Phase 4 | Weeks 13-16 | Documents & Payments |
| Phase 5 | Weeks 17-20 | Settings & Polish |

**Original Estimated Duration**: 20 weeks (5 months)
**REVISED Estimated Duration**: **12-14 weeks** (3-3.5 months) - See [REVISED_IMPLEMENTATION_PLAN.md](./REVISED_IMPLEMENTATION_PLAN.md)

### Key Features

- ✅ **Team Management** - Invitation system with role assignment, bulk uploads, status tracking
- ✅ **Custom Roles** - Permission builder with granular access control
- ✅ **Multi-Channel Notifications** - Email, SMS, WhatsApp configuration with automated scheduling
- ✅ **Document Templates** - Visual template editor and customization
- ✅ **Payment Gateways** - Stripe, Orange Money, Wave, MTN Money, Bank Transfer
- ✅ **Agency Settings** - Branding, regional settings, general information

### Technology Stack

**Frontend:**
- Vue 3 + Composition API + TypeScript
- Pinia (state management)
- Tailwind CSS (styling)
- Vue-i18n (translations: English/French)

**Backend:**
- Go 1.21+ with Gin framework
- PostgreSQL 17 (data persistence)
- Domain-Driven Design (DDD)
- NATS JetStream (events)

## Gap Analysis Summary

### What Already Exists (REUSE THIS!)

- ✅ **Team Invitations Table** - `user_management.team_invitations` (complete!)
- ✅ **Tenant/Agency Info** - `tenant.organizations` table (complete!)
- ✅ **Tenant Settings** - `tenant.tenant_settings` key-value store (complete!)
- ✅ **Brand Settings** - `documents_management.brand_settings` with full API (complete!)
- ✅ **Document Templates** - `documents_management.templates` (complete!)
- ✅ **Notification Infrastructure** - Routes, handlers, preferences system (complete!)
- ✅ **Payment Handlers** - Payment processing infrastructure (complete!)

### Backend Gaps (Minimal - Just Extensions!)

- ⚠️ Team Invitation API - Verify if handler exists, add if missing (0-2 days)
- ⚠️ Tenant Settings API - Extend to expose settings CRUD (3-5 days)
- ❌ Scheduling Infrastructure - New tables in `messaging` schema (2-3 days):
  - `messaging.schedule_definitions` (global templates)
  - `messaging.tenant_schedules` (per-tenant instances)
  - `messaging.schedule_execution_history` (optional)
  - **Note**: `messaging.event_outbox` and `messaging.event_inbox` already exist!
- ❌ Universal Scheduler Service - Event-driven scheduler implementation (3-5 days)
- ❌ Notification Schedule Handlers - Event consumers for notifications (2-3 days)
- ❌ Communication Channel Config - Store in tenant_settings (2-3 days)
- ❌ Payment Gateway Config - Store in tenant_settings (2-3 days)

**Total Backend Effort**: **2-3 weeks** (vs 10 weeks in original!)

### Frontend Gaps (Complete Module Needed)

- ❌ Complete configuration module structure (1 week)
- ❌ Configuration dashboard and cards (1 week)
- ❌ Team invitation components (1 week)
- ❌ Notification configuration UI (1 week)
- ❌ Agency settings components (reuses existing APIs!) (1 week)
- ❌ Payment configuration UI (1 week)
- ❌ Services, stores, i18n (1 week)

**Total Frontend Effort**: **6-7 weeks** (vs 12 weeks in original!)

### Third-Party Integrations (Not Integrated)

- ❌ WhatsApp Business API (Twilio)
- ❌ Orange Money API
- ❌ Wave API
- ❌ MTN Money API

**REVISED Total Implementation Effort**: **12-14 weeks** (including testing and documentation)

## Database Schema

### Existing Tables to Reuse

1. ✅ `user_management.team_invitations` - Team member invitations (complete)
2. ✅ `tenant.tenant_settings` - Configuration key-value store (use for all configs)
3. ✅ `documents_management.brand_settings` - Agency branding (complete)
4. ✅ `messaging.event_outbox` - Reliable event publishing (complete)
5. ✅ `messaging.event_inbox` - Idempotent event processing (complete)

### New Tables Required

1. `messaging.schedule_definitions` - Global schedule type templates
2. `messaging.tenant_schedules` - Per-tenant schedule instances
3. `messaging.schedule_execution_history` - Execution audit trail (optional)

**Total New Tables**: 2 required + 1 optional (vs. 5 new schemas in original plan)

All migration files are documented in the main implementation plan.

## API Endpoints

### Team Management
```
GET    /api/v1/configuration/team/invitations
POST   /api/v1/configuration/team/invitations
POST   /api/v1/configuration/team/invitations/:id/resend
POST   /api/v1/configuration/team/invitations/:id/revoke
POST   /api/v1/configuration/team/invitations/bulk
```

### Notification Configuration
```
GET    /api/v1/configuration/notifications/schedules
POST   /api/v1/configuration/notifications/schedules
PUT    /api/v1/configuration/notifications/schedules/:id
DELETE /api/v1/configuration/notifications/schedules/:id
GET    /api/v1/configuration/notifications/channels
POST   /api/v1/configuration/notifications/channels
POST   /api/v1/configuration/notifications/channels/:type/test
```

### Payment Configuration
```
GET    /api/v1/configuration/payments/gateways
POST   /api/v1/configuration/payments/gateways
PUT    /api/v1/configuration/payments/gateways/:type
POST   /api/v1/configuration/payments/gateways/:type/test
POST   /api/v1/configuration/payments/gateways/:type/activate
```

### Agency Settings
```
GET    /api/v1/configuration/agency
PUT    /api/v1/configuration/agency
POST   /api/v1/configuration/agency/branding/logo
PUT    /api/v1/configuration/agency/regional
```

Full API specifications with request/response examples are in the main implementation plan.

## Internationalization (i18n)

All visible text must use the i18n framework with complete translations in:

- **English**: `frontend/maagi-ui/src/locales/enhanced/en/configuration.json`
- **French**: `frontend/maagi-ui/src/locales/enhanced/fr/configuration.json`

Complete translation structures (500+ keys) are provided in the implementation plan.

## Testing

### Unit Tests
- Component tests (Vitest)
- Composable tests
- Service tests
- Store tests

### E2E Tests (Playwright)
- Team invitation workflows
- Notification configuration
- Payment gateway setup
- Multi-language validation
- Accessibility compliance (WCAG 2.1 AA)

### Integration Tests
- Backend API integration tests
- Database repository tests
- Service layer tests

## Development Setup

### Backend
```bash
# Start development services
make dev-services

# Run migrations
make migrate

# Run backend
make run-local
```

### Frontend
```bash
cd frontend/maagi-ui

# Install dependencies
npm install

# Run development server
npm run dev

# Run tests
npm run test:unit
npm run test:e2e
```

## Deployment

### Pre-Deployment Checklist

**Backend:**
- [ ] Database migrations tested
- [ ] API endpoints tested
- [ ] Unit tests passing (>80% coverage)
- [ ] API documentation updated

**Frontend:**
- [ ] Components built and tested
- [ ] TypeScript compilation successful
- [ ] Accessibility audit passed
- [ ] All translations complete
- [ ] Cross-browser testing completed

### Deployment Sequence

1. Database migrations
2. Backend deployment
3. Frontend deployment
4. Smoke testing
5. Monitoring and verification

Full deployment procedures are in the main implementation plan.

## Contributing

When working on this implementation:

1. **Follow existing patterns** - Use established MAAGI patterns for services, stores, and components
2. **Use i18n for all text** - No hardcoded strings; all visible text must be translatable
3. **Write tests first** - TDD approach for better code quality
4. **Document as you go** - Update this documentation with any changes
5. **Follow API guidelines** - See `/docs/api/API_GUIDELINES.md` for backend API standards

## Support

For questions or issues:
- Review the main [IMPLEMENTATION_PLAN.md](./IMPLEMENTATION_PLAN.md)
- Check the [Gap Analysis](#gap-analysis-summary) section
- Consult the [Agency Configuration Proposal](../../../proposals/agency-portal/configuration/agency-configuration-portal-proposal.md)

---

**Last Updated**: 2025-11-22
**Status**: Planning Phase - Documentation Complete
**Version**: 1.4
