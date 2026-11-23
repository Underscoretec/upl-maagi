# MAAGI v1.0 MVP Release Notes

**Release Date:** TBD
**Branch:** `main`
**Codename:** Foundation

---

## Version History

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0.0 | 2026-02-16 | Team | Initial release notes, feature inventory, baseline strategy |
| 1.0.1 | 2026-02-21 | Team | Bug fixes (RLS, payments, ledger), event-driven ledger integration, ZIP import, document generation, VPS production deployment guide |
| 1.0.2 | 2026-03-06 | Team | Agency onboarding fixes, tenant soft-delete, activation flow, Hetzner AMD64 2-server production deployment |
| 1.0.3 | 2026-03-15 | Team | Vault dynamic DB credentials in production, OIDC secrets cleanup, frontend i18n fixes, log redaction, sidebar navigation renames |

---

## Table of Contents

1. [Release Overview](#1-release-overview)
2. [Implemented Features - Backend](#2-implemented-features---backend)
3. [Implemented Features - Frontend](#3-implemented-features---frontend)
4. [Database Schema Summary](#4-database-schema-summary)
5. [Infrastructure & DevOps](#5-infrastructure--devops)
6. [Feature Prioritization for MVP](#6-feature-prioritization-for-mvp)
7. [Feature Flag Candidates](#7-feature-flag-candidates)
8. [Database Baseline Strategy](#8-database-baseline-strategy)
9. [Release Checklist](#9-release-checklist)
10. [Known Limitations](#10-known-limitations)
11. [Changes Since Initial Draft (v1.0.1)](#11-changes-since-initial-draft-v101)
12. [VPS Production Deployment Guide](#12-vps-production-deployment-guide)
13. [Hetzner AMD64 Production Deployment (2-Server)](#13-hetzner-amd64-production-deployment-2-server)
    - [13.6 Terraform Server Provisioning](#136-server-provisioning-with-terraform)
    - [13.10 Domain-Based Frontend Routing](#1310-domain-based-frontend-routing)
    - [13.11 S3 Storage: Hetzner Object Storage](#1311-s3-storage-hetzner-object-storage)
    - [13.12 PostgreSQL Version Assessment](#1312-postgresql-version-assessment)
    - [13.13 AI Feature Readiness](#1313-ai-feature-readiness-vector-search-and-time-series)
14. [Security & Infrastructure Hardening (v1.0.3)](#14-security--infrastructure-hardening-v103)

---

## 1. Release Overview

MAAGI v1.0 is a production-grade real estate management platform built as a modular monolith with a Vue.js frontend. It targets **property management agencies** operating in West Africa (XOF currency) with full multi-tenancy, role-based access control (7 UI profiles), and bilingual support (English/French).

### Technology Stack

| Layer | Technology |
|-------|-----------|
| Backend | Go 1.25+, Gin HTTP framework |
| Frontend | Vue 3 + TypeScript, Pinia, Tailwind CSS |
| Database | PostgreSQL 17, 16 schemas, ~140 tables |
| Messaging | NATS JetStream (event-driven) |
| Storage | S3-compatible (Garage self-hosted or external provider) |
| Auth | JWT + hybrid RBAC/PBAC |
| Observability | OpenTelemetry, Grafana LGTM stack |
| Secrets | HashiCorp Vault (production mode supported) |
| Reverse Proxy | Traefik v3 with SSL/TLS |
| CI/CD | GitHub Actions, self-hosted runner, GHCR |

---

## 2. Implemented Features - Backend

### 2.1 Authentication & Authorization (`auth` module)

| Feature | API Endpoints | Status |
|---------|--------------|--------|
| JWT login/logout | `POST /api/v1/auth/login`, `/logout`, `/refresh` | Done |
| User registration | `POST /api/v1/auth/register` | Done |
| Password reset | `POST /api/v1/auth/forgot-password`, `/reset-password` | Done |
| Email verification | `POST /api/v1/auth/verify-email` | Done |
| Account activation | `POST /api/v1/auth/activate` | Done |
| Two-factor auth (TOTP) | `POST /api/v1/auth/2fa/*` | Done |
| Magic link auth | `POST /api/v1/auth/magic-link/*` | Done |
| WebAuthn/Passkey | `POST /api/v1/auth/webauthn/*` | Done |
| OAuth providers | `GET /api/v1/auth/oauth/*` | Done |
| API key management | `POST /api/v1/auth/api-keys` | Done |
| Permission checking | Middleware-based (`RequireAuth`, `RequirePermission`) | Done |
| Multi-tenant context | `TenantContextMiddleware`, `DataAccessMiddleware` | Done |

### 2.2 User Management (`user` module)

| Feature | API Endpoints | Status |
|---------|--------------|--------|
| User CRUD | `GET/POST/PUT/DELETE /api/v1/users` | Done |
| Role management | `GET/POST/PUT/DELETE /api/v1/roles` | Done |
| Permission management | `GET /api/v1/permissions` | Done |
| Role assignment | `POST /api/v1/users/:id/roles` | Done |
| Team invitations | `POST /api/v1/invitations` | Done |
| Bulk user import | `POST /api/v1/import/*` | Done |

### 2.3 Tenant Management (`tenant` module)

| Feature | API Endpoints | Status |
|---------|--------------|--------|
| Tenant CRUD | `GET/POST/PUT /api/v1/tenants` | Done |
| Tenant settings | `GET/PUT /api/v1/tenants/:id/settings` | Done |
| Tenant self-registration | `POST /api/v1/tenants/register` | Done |
| Tenant activation | `POST /api/v1/tenants/activate` | Done |
| Health monitoring | `GET /api/v1/admin/tenants/health` | Done |
| Platform analytics | `GET /api/v1/admin/analytics` | Done |
| Tenant status enforcement | Middleware blocks inactive/suspended tenants | Done (v1.0.1) |

### 2.4 Property Management (`property` module)

| Feature | API Endpoints | Status |
|---------|--------------|--------|
| Property CRUD | `GET/POST/PUT/DELETE /api/v1/properties` | Done |
| Property search | `POST /api/v1/properties/search` | Done |
| Property documents | `GET/POST /api/v1/properties/:id/documents` | Done |
| Property images | `GET/POST /api/v1/properties/:id/images` | Done |
| Multi-unit support | `GET/POST /api/v1/properties/:id/units` | Done |
| Property listings | `GET/POST /api/v1/listings` | Done |
| Bulk import | `POST /api/v1/properties/import` | Done |

### 2.5 Owner Management (`owner` module)

| Feature | API Endpoints | Status |
|---------|--------------|--------|
| Owner CRUD | `GET/POST/PUT/DELETE /api/v1/owners` | Done |
| Owner documents | `GET/POST /api/v1/owners/:id/documents` | Done |
| Owner-property linking | `GET/POST /api/v1/owners/:id/properties` | Done |
| Owner groups | `GET/POST/PUT/DELETE /api/v1/owners/groups` | Done |
| Bulk status update | `PATCH /api/v1/owners/bulk-status` | Done |
| Owner financial accounts | `GET/POST /api/v1/owners/:id/financial-accounts` | Done |
| Owner payments & expenses | `GET/POST /api/v1/owners/:id/payments`, `/expenses` | Done |
| Revenue sharing rules | `GET/POST /api/v1/owners/:id/revenue-sharing` | Done |
| Management agreements | `GET/POST/PUT/DELETE /api/v1/agreements` | Done |
| Agreement lifecycle | `POST /api/v1/agreements/:id/submit`, `/sign/*`, `/terminate` | Done |
| Owner portal APIs | `GET /api/v1/owner-portal/home`, `/properties`, `/financial/*`, `/messages` | Done |

### 2.6 Rental Management (`rental` module)

| Feature | API Endpoints | Status |
|---------|--------------|--------|
| Lease CRUD | `GET/POST/PUT /api/v1/rental/leases` | Done |
| Lease lifecycle | `POST /api/v1/rental/leases/:id/sign`, `/activate`, `/terminate`, `/cancel`, `/renew` | Done |
| Lease validation | `POST /api/v1/rental/leases/:id/validate` | Done |
| Multi-party leases | `GET/POST/PATCH/DELETE /api/v1/rental/leases/:id/parties` | Done |
| Lease queries | `GET /active`, `/expiring`; `POST /search` | Done |
| Bulk status update | `POST /api/v1/rental/leases/bulk/status` | Done |
| Rent payments | `GET/POST /api/v1/rental/payments` | Done |
| Payment processing | `POST /api/v1/rental/payments/:id/process`, `/late-fee`, `/refund` | Done |
| Overdue processing | `POST /api/v1/rental/payments/process-overdue` | Done |
| Renter profiles | `GET/POST/PUT/DELETE /api/v1/rental/renters` | Done |
| Renter identity verification | `POST /api/v1/rental/renters/:id/identity` | Done |
| Prospect management | `GET/POST /api/v1/rental/prospects` | Done |
| Settlement calculation | `POST /api/v1/rental/leases/:id/settlement/calculate`, `/finalize` | Done |
| Payment-to-ledger event | `PaymentReceivedEvent` auto-posts to renter financial account | Done (v1.0.1) |

### 2.7 Financial Management (`financial` module)

| Feature | API Endpoints | Status |
|---------|--------------|--------|
| Invoice CRUD | `GET/POST /api/v1/invoices` | Done |
| Invoice lifecycle | `PUT /status`, `POST /send`, `/mark-paid`, `/cancel` | Done |
| Overdue processing | `POST /api/v1/invoices/process-overdue` | Done |
| Payment processing | `GET/POST /api/v1/payments`, `/refund` | Done |
| Revenue tracking | `GET/POST /api/v1/revenue`, `/stats`, `/projections` | Done |
| Account ledger (renter) | `GET /api/v1/accounts/renter`, `POST /charge`, `/payment`, `/refund` | Done |
| Account ledger (owner) | `GET /api/v1/accounts/owner`, `POST /credit`, `/debit`, `/payout` | Done |
| Account ledger (agency) | `GET /api/v1/accounts/agency`, `POST /income`, `/expense` | Done |
| Double-entry payments | `POST /api/v1/accounts/renter/:id/double-entry-payment` | Done |
| Batch ledger operations | `POST /api/v1/accounts/batch/*` | Done |
| Settlement workflow | `POST /api/v1/accounts/renter/:id/settlement/*` | Done |
| Account stats/KPIs | `GET /api/v1/accounts/renter/stats`, `/owner/stats`, `/agency/stats` | Done |
| Commission tracking | `GET /api/v1/commissions` | Done |
| Budget management | `GET/POST /api/v1/budgets` | Done |
| Event-driven ledger sync | Payment & settlement events auto-post ledger entries | Done (v1.0.1) |

### 2.8 Maintenance Management (`maintenance` module)

| Feature | API Endpoints | Status |
|---------|--------------|--------|
| Request CRUD | `GET/POST/PUT /api/v1/maintenance/requests` | Done |
| Request workflow | `POST /approve`, `/reject`, `/assign`, `/complete`, `/cancel`, `/transition` | Done |
| Emergency requests | `GET /api/v1/maintenance/requests/emergency` | Done |
| Work order CRUD | `GET/POST/PUT /api/v1/maintenance/work-orders` | Done |
| Work order lifecycle | `POST /assign`, `/schedule`, `/start`, `/complete`, `/cancel` | Done |
| Contractor management | `GET/POST/PUT/DELETE /api/v1/maintenance/contractors` | Done |
| Contractor selection | Automatic matching based on specialty and availability | Done |
| Preventive schedules | `GET/POST /api/v1/maintenance/preventive-schedules` | Done |
| Satisfaction ratings | `POST /api/v1/maintenance/requests/:id/rating` | Done |

### 2.9 Engagement Management (`engagement` module)

| Feature | API Endpoints | Status |
|---------|--------------|--------|
| Engagement CRUD | `GET/POST/PUT /api/v1/engagements` | Done |
| Status transitions | `POST /api/v1/engagements/:id/activate`, `/pause`, `/close` | Done |
| Type filtering | Query by rental, sales, tax | Done |

### 2.10 Tax Management (`tax` module)

| Feature | API Endpoints | Status |
|---------|--------------|--------|
| Tax account management | `GET/POST /api/v1/tax/accounts` | Done |
| Tax declarations | `GET/POST /api/v1/tax/declarations` | Done |
| Tax payments | `GET/POST /api/v1/tax/payments` | Done |
| Country configs | `GET /api/v1/tax/country-configs` | Done |
| Legal proceedings | `GET/POST /api/v1/tax/legal-proceedings` | Done |
| Tax exemptions | `GET/POST /api/v1/tax/exemptions` | Done |
| Property tax accounts | `GET/POST /api/v1/property-tax/accounts` | Done |

### 2.11 Document Management (`documents` module)

| Feature | API Endpoints | Status |
|---------|--------------|--------|
| Document generation | `POST /api/v1/documents/generate` | Done |
| Template management | `GET/POST/PUT /api/v1/documents/templates` | Done |
| Template versioning | Automatic version tracking | Done |
| Brand settings | `GET/PUT /api/v1/documents/brand-settings` | Done |
| Document sequences | Auto-incrementing per tenant per type | Done |
| Event-driven generation | Automatic document creation on lease events | Done (v1.0.1) |
| Scheduled batch generation | Cron-based batch document processing | Done (v1.0.1) |
| Files/Documents unification | Unified file + document storage and browsing | Done (v1.0.1) |
| ZIP document import | Upload ZIP archive with manifest for bulk document import | Done (v1.0.1) |
| Company stamp support | Custom stamps in brand settings for generated PDFs | Done (v1.0.1) |

### 2.12 Reporting & Analytics (`reporting` module)

| Feature | API Endpoints | Status |
|---------|--------------|--------|
| Financial reports | `GET /api/v1/reports/financial/*` | Done |
| Occupancy analytics | `GET /api/v1/reports/occupancy` | Done |
| Maintenance reports | `GET /api/v1/reports/maintenance` | Done |
| Admin dashboard data | `GET /api/v1/admin/dashboard` | Done |

### 2.13 Cross-Cutting Infrastructure

| Feature | Status |
|---------|--------|
| Multi-tenancy with RLS (Row Level Security) | Done |
| RLS in async event handlers (background tenant context) | Done (v1.0.1) |
| Transactional Outbox/Inbox pattern (NATS JetStream) | Done |
| S3 file storage (Garage or external) with encryption | Done |
| WebSocket real-time updates | Done |
| OpenTelemetry traces/metrics/logs | Done |
| Automatic database migrations (Goose, embedded) | Done |
| gRPC services (auth, user, notification) | Done (behind feature flags) |
| Health check endpoints (`/health`, per-module) | Done |
| Scheduling system (cron-based) | Done |
| Cache invalidation events | Done |
| Audit logging | Done |
| Tenant status middleware (blocks inactive/suspended) | Done (v1.0.1) |

---

## 3. Implemented Features - Frontend

### 3.1 Feature Modules (27 total)

| Module | Views | Key Functionality |
|--------|-------|-------------------|
| **Auth** | 13 | Login, register, signup flows (agency/owner/renter), password reset, magic link, OTP, profile |
| **Properties** | 5 | CRUD, advanced search, document management, image gallery |
| **Owners** | 12 | CRUD, portal home, payments, documents, messages, statements, announcements |
| **Leases** | 5 | Dashboard, CRUD, multi-step creation wizard (4 form steps), payment recording |
| **Renters** | 30+ | Full lifecycle: onboarding, screening, payments, maintenance, lease management, move-in/out |
| **Financial** | 8 | Dashboard, account ledger, statements, commissions, transfers, batch operations |
| **Property Tax** | 12 | Dashboard, notices, declarations, payments, legal proceedings, reports |
| **Maintenance** | 5 | Dashboard with KPIs, requests, contractor management, status workflows |
| **Engagements** | 4 | CRUD, status management, commission tracking |
| **Agreements** | 3 | Owner agreement lifecycle, digital signature flow |
| **Communication** | 1 | Unified messaging center with templates, announcements, threads |
| **Admin** | 5 | System overview, platform intelligence, security compliance, operations center |
| **Users** | 4 | User CRUD, role assignment |
| **Roles** | 5 | Role CRUD, permission matrix editor |
| **Tenants** | 9 | Tenant management, health monitoring, analytics, self-registration |
| **Dashboard** | 3 | Role-adaptive dashboard, widget system |
| **Analytics** | 1 | Revenue charts, occupancy, property performance, maintenance metrics |
| **Import** | 1 | Bulk import wizard with validation, progress tracking, and ZIP upload |
| **Operations** | 2 | Staff management, performance analytics |
| **Prospects** | 2 | Lead tracking, prospect detail |
| **Reports** | 1 | Report generation and export |
| **Onboarding** | 1 | Guided tenant onboarding |
| **Notifications** | 1 | Notification center |
| **Security** | 1 | Security monitoring dashboard |
| **Settings** | 1 | Application settings |
| **Sales** | - | Type definitions ready, views in progress |
| **Scheduling** | 2 | Schedule management, calendar view |

### 3.2 Role-Based UI Profiles (7 profiles)

| Profile | Target User | Key Screens |
|---------|-------------|-------------|
| **ADMIN_DASHBOARD** | System administrator | Platform overview, tenant management, security, user/role admin |
| **AGENCY_DASHBOARD** | Agency admin/manager | Agency KPIs, property/owner/renter management, team, financial ops |
| **PROPERTY_DASHBOARD** | Property manager | Property portfolio, performance, maintenance, owner relationships |
| **FINANCIAL_DASHBOARD** | Finance manager | Financial overview, payment processing, transfers, reports |
| **OWNER_PORTAL** | Property owner | My properties, payments, statements, tax center, documents, messages |
| **VENDOR_PORTAL** | Contractor/vendor | Work orders, service requests |
| **RENTER_PORTAL** | Tenant/renter | Rent payment, maintenance requests, lease info, move-in/out, documents |

### 3.3 Internationalization

- **Languages:** English (en), French (fr) - both complete
- **Translation files:** 35+ per language covering all modules
- **Role-aware translations:** Context-specific labels per UI profile
- **Locale-aware formatting:** Dates, currency, and numbers adapt to active locale (v1.0.1)

### 3.4 Real-Time Features

- WebSocket integration for live dashboard KPIs
- Real-time bulk import progress tracking
- Notification streaming
- Activity feed updates

---

## 4. Database Schema Summary

| Schema | Tables | Purpose |
|--------|--------|---------|
| `auth` | 12 | Sessions, tokens, 2FA, WebAuthn, OAuth, magic links |
| `user_management` | 5 | Users, roles, permissions, assignments |
| `tenant` | 2 | Organizations, tenant settings |
| `property` | 3 | Properties, documents, images |
| `owner` | 8 | Owners, property ownership, financials, communications |
| `financial` | 14 | Invoices, payments, ledger entries, accounts, commissions |
| `rental` | 4 | Leases, renters, rent payments, renewals |
| `maintenance` | 4 | Requests, work orders, contractors, preventive schedules |
| `tax` | 9 | Tax accounts, declarations, payments, exemptions, legal |
| `messaging` | 9 | Event outbox/inbox, scheduling, notifications |
| `documents_management` | 6 | Templates, documents, branding, sequences |
| `engagement` | 1 | Agency-property service engagements |
| `sales` | 4 | Listings, offers, viewings, transactions |
| `file` | 2 | File metadata, encryption keys |
| `audit_management` | 2 | Audit logs, partitioned tables |
| `health_management` | 3 | Health scores, platform analytics |
| **Total** | **~88 core** | **16 schemas, 225+ migrations** |

---

## 5. Infrastructure & DevOps

| Component | Details |
|-----------|---------|
| **CI/CD** | GitHub Actions with self-hosted ARM64 runner |
| **Container Registry** | GHCR (GitHub Container Registry) |
| **Deployment** | Docker Compose on VPS via GitHub Actions |
| **Reverse Proxy** | Traefik v3 with configurable TLS (Tailscale or Let's Encrypt) |
| **Monitoring** | Grafana LGTM (Loki, Grafana, Tempo, Mimir) |
| **Host Metrics** | OpenTelemetry Collector |
| **S3 Storage** | Hetzner Object Storage (production), Garage v2.1 (development), or any S3-compatible provider |
| **Secrets** | HashiCorp Vault (dev or production mode), dynamic DB credentials (v1.0.3), OIDC for CI/CD (v1.0.3) |
| **Backup** | PostgreSQL backup profile in docker-compose, Vault Agent dynamic backup credentials (v1.0.3) |

---

## 6. Feature Prioritization for MVP

### Tier 1 - Core MVP (Must Ship)

These features form the minimum viable product for an agency to operate:

- **Authentication & login** (JWT, email/password)
- **Property management** (CRUD, search, documents)
- **Owner management** (CRUD, property linking, portal basics)
- **Lease management** (CRUD, lifecycle: create -> sign -> activate -> terminate)
- **Renter management** (CRUD, basic profile)
- **Financial account ledger** (renter charges/payments, owner credits/debits/payouts, agency income/expense)
- **Payment recording** with automatic ledger sync (v1.0.1)
- **Engagement management** (agency-property service tracking)
- **Agency dashboard** (KPIs, property overview)
- **Role-based access** (agency admin, property manager, finance manager roles)
- **Bilingual support** (English/French)

### Tier 2 - High Value (Should Ship)

Features that significantly increase value but aren't strictly required on day 1:

- **Maintenance requests & work orders** (renter submission, contractor assignment)
- **Owner portal** (self-service: view properties, payments, statements, messages)
- **Renter portal** (self-service: pay rent, submit maintenance, view lease)
- **Batch ledger operations** (bulk charges, payments, payouts)
- **Financial statements & reports**
- **Management agreements** (owner-agency contracts)
- **Commission tracking** (per-engagement commission rates)
- **Document generation** (invoice/receipt/statement templates with company branding)
- **ZIP document import** (bulk upload with manifest file)

### Tier 3 - Nice to Have (Can Defer)

Features that can launch behind feature flags or in a subsequent release:

- **Property tax management** (declarations, notices, legal proceedings)
- **Sales module** (listings, offers, viewings, transactions)
- **Advanced analytics** (revenue projections, growth analysis, occupancy charts)
- **Bulk import** (CSV import for properties, owners, renters)
- **Prospect/lead management**
- **Scheduling system** (cron-based preventive maintenance)
- **System admin dashboard** (platform intelligence, tenant health)
- **Vendor portal** (contractor self-service)
- **Communication center** (messaging, announcements, templates)
- **WebAuthn/Passkey authentication**
- **Two-factor authentication**
- **OAuth providers**
- **gRPC services**

---

## 7. Feature Flag Candidates

Features to hide behind feature flags for controlled rollout:

```json
{
  "modules": {
    "sales_module_enabled": false,
    "tax_module_enabled": false,
    "analytics_advanced_enabled": false,
    "bulk_import_enabled": true,
    "prospect_management_enabled": false,
    "scheduling_module_enabled": false,
    "communication_center_enabled": false,
    "vendor_portal_enabled": false
  },
  "auth": {
    "webauthn_enabled": false,
    "two_factor_enabled": false,
    "oauth_enabled": false,
    "magic_link_enabled": false
  },
  "infrastructure": {
    "grpc_server_enabled": false,
    "grpc_traffic_percent": 0,
    "realtime_websocket_enabled": true,
    "vault_encryption_enabled": false
  }
}
```

**Frontend implementation:** Use the existing `requireTenantFeature()` route guard and `PermissionGuard` component to conditionally render navigation items and route access.

**Backend implementation:** Check feature flags in middleware or at the module bootstrap level to skip registering routes for disabled modules.

---

## 8. Database Baseline Strategy

### Problem

Running 225+ incremental Goose migrations on every fresh deployment is slow and fragile. Many migrations are schema-refinement patches that are no longer individually meaningful.

### Recommended Approach: Squashed Baseline Migration

**Step 1: Create a frozen schema dump from the current database**

```bash
# On the running VPS or dev environment with all migrations applied:
pg_dump -U maagi_user -d maagi_db \
  --schema-only \
  --no-owner \
  --no-privileges \
  --exclude-schema=public \
  > docs/deployment/releases/1.0/v1.0_baseline_schema.sql
```

**Step 2: Create three baseline migration files**

The Step 1 dump is a reference artifact. From it, create 3 clean migration files that replace all 242 incremental migrations:

```
internal/infrastructure/database/migrations/
  20260301000000_v1.0_baseline.sql    <-- NEW: complete schema
  20260301000001_v1.0_seed_data.sql   <-- NEW: required seed data
  20260301000002_v1.0_rls_grants.sql  <-- NEW: RLS policies + grants
```

#### File 1: `20260301000000_v1.0_baseline.sql` (Schema)

This file contains every `CREATE` statement needed for a fresh database. Generate it as follows:

```bash
# 1. Start from the Step 1 pg_dump output
cp docs/deployment/releases/1.0/v1.0_baseline_schema.sql \
   internal/infrastructure/database/migrations/20260301000000_v1.0_baseline.sql

# 2. Add Goose markers at the top and bottom
```

Edit the file to wrap it with Goose directives:

```sql
-- +goose Up
-- Migration: v1.0 Baseline Schema
-- Purpose: Complete schema for fresh deployments (replaces 242 incremental migrations)
-- Generated: 2026-03-01 from pg_dump of fully-migrated database

-- ============================================================================
-- Extensions
-- ============================================================================
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ============================================================================
-- Schemas (16 application schemas)
-- ============================================================================
CREATE SCHEMA IF NOT EXISTS tenant;
CREATE SCHEMA IF NOT EXISTS user_management;
CREATE SCHEMA IF NOT EXISTS auth;
CREATE SCHEMA IF NOT EXISTS owner;
CREATE SCHEMA IF NOT EXISTS property;
CREATE SCHEMA IF NOT EXISTS rental;
CREATE SCHEMA IF NOT EXISTS financial;
CREATE SCHEMA IF NOT EXISTS maintenance;
CREATE SCHEMA IF NOT EXISTS tax;
CREATE SCHEMA IF NOT EXISTS files;
CREATE SCHEMA IF NOT EXISTS audit_management;
CREATE SCHEMA IF NOT EXISTS messaging;
CREATE SCHEMA IF NOT EXISTS documents_management;
CREATE SCHEMA IF NOT EXISTS import_management;
CREATE SCHEMA IF NOT EXISTS reporting;
CREATE SCHEMA IF NOT EXISTS health_management;
CREATE SCHEMA IF NOT EXISTS notifications;

-- ============================================================================
-- Tables, Indexes, Constraints, Functions, Triggers
-- (paste the pg_dump output here, with these modifications):
-- ============================================================================

-- ... (full pg_dump schema content) ...

-- +goose Down
-- WARNING: This drops ALL application schemas and data. Use with extreme caution.
DROP SCHEMA IF EXISTS notifications CASCADE;
DROP SCHEMA IF EXISTS health_management CASCADE;
DROP SCHEMA IF EXISTS reporting CASCADE;
DROP SCHEMA IF EXISTS import_management CASCADE;
DROP SCHEMA IF EXISTS documents_management CASCADE;
DROP SCHEMA IF EXISTS messaging CASCADE;
DROP SCHEMA IF EXISTS audit_management CASCADE;
DROP SCHEMA IF EXISTS files CASCADE;
DROP SCHEMA IF EXISTS tax CASCADE;
DROP SCHEMA IF EXISTS maintenance CASCADE;
DROP SCHEMA IF EXISTS financial CASCADE;
DROP SCHEMA IF EXISTS rental CASCADE;
DROP SCHEMA IF EXISTS property CASCADE;
DROP SCHEMA IF EXISTS owner CASCADE;
DROP SCHEMA IF EXISTS auth CASCADE;
DROP SCHEMA IF EXISTS user_management CASCADE;
DROP SCHEMA IF EXISTS tenant CASCADE;
```

**Key modifications to the pg_dump output:**

1. **Remove** any `SET` statements at the top (`SET statement_timeout`, `SET client_encoding`, etc.)
2. **Remove** `OWNER TO` clauses (pg_dump adds them even with `--no-owner`)
3. **Remove** the `public` schema references (we excluded it, but double-check)
4. **Add** `IF NOT EXISTS` to all `CREATE TABLE`, `CREATE INDEX`, `CREATE SCHEMA` statements
5. **Preserve** the dependency order: schemas first, then tables without FKs, then tables with FKs, then indexes, then triggers/functions
6. **Wrap** any multi-statement procedural blocks (DO $$ ... $$) with `-- +goose StatementBegin` / `-- +goose StatementEnd`

#### File 2: `20260301000001_v1.0_seed_data.sql` (Seed Data)

This file contains the minimum data required for the application to function. Extract it from the existing seed migrations:

```bash
# Identify all seed/insert migrations:
grep -l "INSERT INTO" internal/infrastructure/database/migrations/2025*.sql \
                      internal/infrastructure/database/migrations/2026*.sql
```

The seed data file must include (in dependency order):

```sql
-- +goose Up
-- Migration: v1.0 Seed Data
-- Purpose: Required seed data for fresh deployments

-- +goose StatementBegin

-- 1. System tenant (from 20250930000003_insert_system_tenant.sql)
INSERT INTO tenant.organizations (id, tenant_id, name, slug, status, tenant_type,
    is_system_tenant, cross_tenant_access_enabled, domain, agency_type,
    onboarding_state, settings, company_info, localization, created_at, updated_at)
VALUES (
    '00000000-0000-0000-0000-000000000001'::uuid,
    '00000000-0000-0000-0000-000000000001'::uuid,
    'MAAGI System Administration', 'maagi-system', 'active', 'system',
    true, true, 'system.maagi.com', 'independent_agency',
    '{}'::jsonb, '{}'::jsonb, '{}'::jsonb, '{}'::jsonb, NOW(), NOW()
) ON CONFLICT (id) DO NOTHING;

-- 2. System admin department
INSERT INTO user_management.departments (id, tenant_id, name, slug, description,
    settings, created_at, updated_at)
VALUES (
    '00000000-0000-0000-0000-000000000001'::uuid,
    '00000000-0000-0000-0000-000000000001'::uuid,
    'System Administration', 'system-admin', 'Core system administration department',
    '{}'::jsonb, NOW(), NOW()
) ON CONFLICT (id) DO NOTHING;

-- 3. Default role templates (from 20250930000004, 20250910000007, 20251012000002)
--    Extract all INSERT INTO user_management.roles statements from:
--    - 20250930000004_create_system_admin_role.sql (platform_administrator)
--    - 20250910000007_cleanup_and_standardize_roles.sql (all agency roles)
--    - 20251012000002_add_missing_agency_roles.sql (additional roles)
--    Use ON CONFLICT DO NOTHING for idempotency.

-- 4. Default permissions (from 20250907070500, 20251217000008, etc.)
--    Extract all INSERT INTO user_management.permissions statements.
--    Use ON CONFLICT DO NOTHING.

-- 5. Role-permission mappings
--    Extract from 20250828120011_seed_comprehensive_data.sql and later migrations.

-- 6. Schedule definitions (from 20251122000002, 20260118000001)
--    Invoice schedule templates, tax schedules, etc.

-- 7. Document/invoice templates (from 20251105000001, 20260131100000, etc.)
--    HTML templates stored in documents_management schema.

-- +goose StatementEnd

-- +goose Down
-- Seed data removal is intentionally minimal - only remove system tenant data
DELETE FROM user_management.departments WHERE id = '00000000-0000-0000-0000-000000000001'::uuid;
DELETE FROM tenant.organizations WHERE id = '00000000-0000-0000-0000-000000000001'::uuid;
```

**How to extract seed data from existing migrations:**

```bash
# 1. List all migrations that contain INSERT statements
grep -rl "INSERT INTO" internal/infrastructure/database/migrations/*.sql | sort

# 2. For each file, extract the INSERT blocks. Key source files:
#    - 20250828120011_seed_comprehensive_data.sql  (demo tenant, users, properties)
#    - 20250930000003_insert_system_tenant.sql      (system tenant - REQUIRED)
#    - 20250930000004_create_system_admin_role.sql   (platform admin role - REQUIRED)
#    - 20251003000001_add_missing_demo_users.sql     (demo users - OPTIONAL for prod)
#    - 20251012000002_add_missing_agency_roles.sql   (agency roles - REQUIRED)
#    - 20251105000001_create_invoice_html_templates.sql (templates - REQUIRED)
#    - 20251122000002_seed_schedule_definitions.sql  (schedules - REQUIRED)

# 3. Alternatively, dump data from a running database:
pg_dump -U maagi_user -d maagi_db \
  --data-only \
  --no-owner \
  --exclude-schema=public \
  --exclude-table='goose_db_version' \
  --exclude-table='*.sessions' \
  --exclude-table='*.activation_codes' \
  > docs/deployment/releases/1.0/v1.0_seed_data_dump.sql

# 4. IMPORTANT: Review the dump and remove demo/test data
#    Keep only: system tenant, roles, permissions, role_permissions,
#    schedule_definitions, document templates
#    Remove: demo company, demo users, demo properties, demo leases
```

#### File 3: `20260301000002_v1.0_rls_grants.sql` (RLS + Grants)

This file sets up Row-Level Security policies and grants the `maagi_app` role access. Extract from:
- `20260201160000_enable_rls_tenant_isolation.sql` (main RLS setup)
- `20260225000002_fix_organizations_rls_for_tenant_creation.sql`
- `20260225000003_fix_platform_admin_rls_all_variants.sql`
- `20260225000004_platform_admin_update_delete_policies.sql`
- All `*_permissions.sql` files in 202603* range

```sql
-- +goose Up
-- Migration: v1.0 RLS Policies and Application Role Grants
-- Purpose: Defense-in-depth tenant isolation + maagi_app role setup

-- ============================================================================
-- STEP 1: Create application role
-- ============================================================================

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maagi_app') THEN
        CREATE ROLE maagi_app LOGIN PASSWORD 'maagi_password'
            NOSUPERUSER NOCREATEDB NOCREATEROLE;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
BEGIN
    EXECUTE format('GRANT CONNECT ON DATABASE %I TO maagi_app', current_database());
END $$;
-- +goose StatementEnd

-- ============================================================================
-- STEP 2: Grant schema access to maagi_app
-- ============================================================================

GRANT USAGE ON SCHEMA
    tenant, user_management, auth, owner, property, rental,
    financial, maintenance, tax, files, audit_management,
    messaging, documents_management, import_management,
    reporting, health_management, notifications
TO maagi_app;

-- +goose StatementBegin
DO $$
DECLARE
    schema_name TEXT;
    schemas TEXT[] := ARRAY[
        'tenant', 'user_management', 'auth', 'owner', 'property', 'rental',
        'financial', 'maintenance', 'tax', 'files', 'audit_management',
        'messaging', 'documents_management', 'import_management',
        'reporting', 'health_management', 'notifications'
    ];
BEGIN
    FOREACH schema_name IN ARRAY schemas LOOP
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA %I TO maagi_app', schema_name);
        EXECUTE format('GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA %I TO maagi_app', schema_name);
        EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO maagi_app', schema_name);
        EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I GRANT USAGE, SELECT ON SEQUENCES TO maagi_app', schema_name);
    END LOOP;
END $$;
-- +goose StatementEnd

-- ============================================================================
-- STEP 3: Enable RLS on all tenant-scoped tables
-- (Extract from 20260201160000_enable_rls_tenant_isolation.sql)
-- ============================================================================

-- For each table with a tenant_id column:
-- ALTER TABLE schema.table_name ENABLE ROW LEVEL SECURITY;
-- ALTER TABLE schema.table_name FORCE ROW LEVEL SECURITY;
-- CREATE POLICY tenant_isolation_policy ON schema.table_name
--     USING (tenant_id::text = current_setting('app.current_tenant_id', true));

-- ============================================================================
-- STEP 4: Platform admin bypass policies
-- (Extract from 20260225000003 and 20260225000004)
-- ============================================================================

-- CREATE POLICY platform_admin_read_policy ON schema.table_name
--     FOR SELECT USING (
--         current_setting('app.current_role', true) = 'platform_administrator'
--         OR tenant_id::text = current_setting('app.current_tenant_id', true)
--     );

-- ============================================================================
-- STEP 5: Special policies (organizations, user_roles join tables)
-- (Extract from 20260225000002 and 20260306000001)
-- ============================================================================

-- +goose Down
-- Disable RLS on all tables (reverse of Step 3)
-- Drop all policies
-- Revoke grants from maagi_app
```

**How to extract RLS policies:**

```bash
# 1. List all RLS-related migrations
grep -rl "ROW LEVEL SECURITY\|CREATE POLICY\|FORCE ROW LEVEL" \
    internal/infrastructure/database/migrations/*.sql | sort

# 2. Key source files to consolidate:
#    20260201160000_enable_rls_tenant_isolation.sql     <- Main RLS setup
#    20260201200000_fix_platform_admin_rls_role_check.sql
#    20260211000003_enable_rls_account_ledger_tables.sql
#    20260213000001_create_engagement_tables.sql        <- engagement RLS
#    20260220000002_fix_engagement_rls_policy.sql
#    20260225000002_fix_organizations_rls_for_tenant_creation.sql
#    20260225000003_fix_platform_admin_rls_all_variants.sql
#    20260225000004_platform_admin_update_delete_policies.sql
#    20260303000001..006  <- lease amendments/transfers RLS
#    20260306000001_add_rls_policies_user_roles_join_tables.sql

# 3. Alternatively, dump current RLS state from the database:
psql -U maagi_user -d maagi_db -c "
    SELECT schemaname, tablename, policyname, permissive, roles, cmd, qual, with_check
    FROM pg_policies
    WHERE schemaname NOT IN ('pg_catalog', 'information_schema', 'public')
    ORDER BY schemaname, tablename, policyname;
" > docs/deployment/releases/1.0/v1.0_rls_policies.txt

# 4. List all tables with RLS enabled:
psql -U maagi_user -d maagi_db -c "
    SELECT schemaname, tablename, rowsecurity
    FROM pg_tables
    WHERE rowsecurity = true
    ORDER BY schemaname, tablename;
" > docs/deployment/releases/1.0/v1.0_rls_tables.txt
```

#### Validation

After creating all 3 files, verify them against a fresh database:

```bash
# 1. Create a temporary test database
podman exec maagi-postgres-dev psql -U maagi_user -c "CREATE DATABASE maagi_baseline_test;"

# 2. Run the 3 baseline migrations against it
goose -dir internal/infrastructure/database/migrations postgres \
    "postgres://maagi_user:maagi_password@localhost:5432/maagi_baseline_test?sslmode=disable" up

# 3. Compare table counts between the test DB and your current DB
psql -U maagi_user -d maagi_baseline_test -c "
    SELECT table_schema, COUNT(*) FROM information_schema.tables
    WHERE table_schema NOT IN ('pg_catalog', 'information_schema', 'public')
    GROUP BY table_schema ORDER BY table_schema;"

psql -U maagi_user -d maagi_db -c "
    SELECT table_schema, COUNT(*) FROM information_schema.tables
    WHERE table_schema NOT IN ('pg_catalog', 'information_schema', 'public')
    GROUP BY table_schema ORDER BY table_schema;"

# 4. Verify RLS policies match
psql -U maagi_user -d maagi_baseline_test -c "SELECT COUNT(*) FROM pg_policies;"
psql -U maagi_user -d maagi_db -c "SELECT COUNT(*) FROM pg_policies;"

# 5. Clean up
podman exec maagi-postgres-dev psql -U maagi_user -c "DROP DATABASE maagi_baseline_test;"
```

**Step 3: Use Goose's `fix` command to reconcile**

For **existing deployments** (VPS with all migrations already applied):

```sql
-- Mark the baseline as "already applied" without running it:
INSERT INTO goose_db_version (version_id, is_applied)
VALUES (20260301000000, true);
INSERT INTO goose_db_version (version_id, is_applied)
VALUES (20260301000001, true);
INSERT INTO goose_db_version (version_id, is_applied)
VALUES (20260301000002, true);
```

For **new deployments** (fresh database):
- Only the 3 baseline migrations run (fast, atomic)
- Future migrations (v1.1+) are numbered after `20260301000002`

**Step 4: Archive old migrations**

```bash
# Move old migrations to an archive directory (keep for reference)
mkdir -p internal/infrastructure/database/migrations/archive/pre-v1.0
mv internal/infrastructure/database/migrations/2025*.sql \
   internal/infrastructure/database/migrations/archive/pre-v1.0/

# Update go:embed to only include current migrations
# In goose_migrator.go, the embed directive stays the same since
# archived files are no longer in the migrations/ directory
```

**Step 5: Update GooseMigrator for baseline awareness**

Add logic to `GooseMigrator` to detect if the baseline has been applied:

```go
func (m *GooseMigrator) isBaselineApplied() (bool, error) {
    var count int
    err := m.db.QueryRow(
        "SELECT COUNT(*) FROM goose_db_version WHERE version_id = 20260301000000 AND is_applied = true",
    ).Scan(&count)
    return count > 0, err
}
```

### Migration Workflow After v1.0

```
v1.0 baseline (20260301000000-02)  <-- frozen
v1.1 feature A (20260315000001)    <-- incremental
v1.1 feature B (20260315000002)    <-- incremental
v1.2 ...                           <-- incremental
```

When the migration count grows large again (e.g., at v2.0), repeat the squash process.

### Important: Do NOT Delete the goose_db_version Table

The `goose_db_version` table tracks which migrations have been applied. Existing deployments rely on it. The baseline approach works by:
- Keeping old version entries for existing deployments
- Only running the baseline on fresh databases where the table is empty

---

## 9. Release Checklist

### Pre-Release (Development)

- [ ] All Tier 1 features are functional and tested end-to-end
- [ ] Feature flags are configured to disable Tier 3 features
- [ ] All backend unit tests pass (`make test`)
- [ ] All backend integration tests pass (`make test-integration-docker`)
- [ ] Frontend builds without errors (`npm run build`)
- [ ] Frontend type-check passes (`npm run type-check`)
- [ ] No critical or high security vulnerabilities (Trivy scan)
- [ ] All translations complete for Tier 1 & 2 features (en + fr)
- [ ] API documentation (Swagger) is up to date for active endpoints
- [ ] Database baseline migration created and tested on a fresh database
- [ ] Seed data migration includes all required roles, permissions, and system tenant

### Pre-Release (Staging)

- [ ] Deploy to staging environment (fresh database with baseline migration)
- [ ] Verify all Tier 1 features work with production-like data
- [ ] Verify role-based access for all 7 UI profiles
- [ ] Test login flows: agency admin, property manager, finance manager, owner, renter
- [ ] Test financial workflows end-to-end: charge -> payment -> owner credit -> payout
- [ ] Test lease lifecycle: create -> sign -> activate -> terminate
- [ ] Test maintenance workflow: request -> approve -> assign -> complete
- [ ] Verify payment recording updates renter ledger automatically (event-driven)
- [ ] Verify agency income/expense posting works correctly
- [ ] Verify TLS certificates work correctly
- [ ] Verify S3 storage file upload/download works
- [ ] Verify NATS event delivery works (including RLS context in handlers)
- [ ] Verify RLS tenant isolation (ensure one tenant cannot see another's data)
- [ ] Verify inactive/suspended tenants are blocked at middleware level
- [ ] Load test: verify response times under expected concurrency
- [ ] Verify backup/restore procedure works

### Release Day

- [ ] Create git tag `v1.0.0` on `main`
- [ ] Trigger production deployment via GitHub Actions
- [ ] Verify all containers pull and start successfully
- [ ] Run post-deployment health checks (backend `/api/health`, frontend `/`)
- [ ] Verify database migrations applied successfully
- [ ] Verify `maagi_app` role has correct permissions
- [ ] Create first agency tenant account
- [ ] Verify login works with the new tenant
- [ ] Monitor Grafana dashboards for errors/performance

### Post-Release

- [ ] Monitor error rates in Grafana/Loki for first 48 hours
- [ ] Monitor database connection pool health
- [ ] Verify automated backups are running
- [ ] Document any issues found and create fix tickets
- [ ] Update CHANGELOG.md with release notes
- [ ] Communicate release to stakeholders

---

## 10. Known Limitations

### v1.0 Scope Limitations

1. **No payment gateway integration** - Payments are recorded manually (no Stripe/mobile money integration yet)
2. **No email/SMS notifications** - Event handlers exist but no SMTP/Twilio configuration (see Section 12.5 for integration guide)
3. **No PDF export** - Document generation templates exist but PDF rendering is server-side only
4. **Single VPS deployment** - No horizontal scaling or HA setup
5. **No automated lease renewal reminders** - Expiring leases visible in dashboard but no email alerts
6. **gRPC behind feature flags** - gRPC services exist but REST is the primary API

### Technical Debt

1. 225+ Goose migrations need squashing (see Section 8)
2. Some frontend TypeScript type-check warnings (non-blocking, `continue-on-error` in CI)
3. Frontend linting issues exist (non-blocking)
4. Some test files exist but need expanded coverage

---

## 11. Changes Since Initial Draft (v1.0.1)

### Bug Fixes

#### RLS (Row-Level Security) Fixes

| Issue | Root Cause | Fix |
|-------|-----------|-----|
| Tenant provisioning fails | RLS policy blocked queries during tenant creation flow | Fixed tenant context middleware to properly set `app.current_tenant_id` |
| Payment recording returns 500 | Legacy NOT NULL columns in `rental.rent_payments` | Migration `20260225000001` makes legacy columns nullable |
| Ledger not updated after payment | NATS event handler runs with `context.Background()` (no tenant context), so RLS blocks all rows | Wrapped `PaymentReceivedEventHandler` in `database.RunInBackgroundRLSContext()` |
| Settlement handler fails silently | Same RLS issue as payment handler | Wrapped `SettlementEventHandler` in `database.RunInBackgroundRLSContext()` |
| Agency ledger posting returns 500 | `updated_by` column missing from `financial.agency_accounts` | Migration `20260225000005` adds the column |
| Inactive/suspended tenants not blocked | No middleware enforcement of tenant status | Added `TenantStatusMiddleware` to reject requests from inactive/suspended tenants |

#### Frontend Fixes

| Issue | Fix |
|-------|-----|
| Date format inconsistency (French locale for timestamps, English for dates) | Unified `formatDateTime` to use `locale` from `useI18n()` with Intl.DateTimeFormat |
| Double minus sign (`--50 000 F CFA`) for agency expenses | Used `Math.abs()` on amount before formatting; template prefix provides single sign |
| Duplicate error display (modal + page behind modal) | Added `errorMessage` prop to `PostLedgerEntryModal`; page-level alert hidden when modal is open |
| Inconsistent modal button colors | Replaced inline `bg-indigo-600` with standard `btn-primary`/`btn-outline` classes |
| Back button not returning to list view | Fixed navigation in engagement table |
| Floating menu in engagement table | Resolved z-index/positioning issue |
| PDF viewer not loading in modal | Fixed modal dialog to properly render PDF previews |
| Payment history showing same payments for all leases | Fixed query filtering by lease ID |
| Payment ID undefined after create | Fixed API response mapping |
| Blank payment history rows | Fixed column binding for payment data |
| Placeholder pages for core features | Replaced with concrete implementations |

### New Features

#### Event-Driven Ledger Integration

When a rent payment is recorded, a `PaymentReceivedEvent` is now published via NATS JetStream. The `PaymentReceivedEventHandler` in the financial module automatically:
1. Looks up the renter's financial account by lease ID
2. Posts a payment entry to the renter's ledger
3. Uses idempotent inbox processing to prevent duplicate entries
4. Runs within an RLS-scoped database context for tenant isolation

Similarly, `SettlementEventHandler` processes settlement calculations with proper RLS context.

#### Document Generation (Phases 1-4)

- **Phase 1-2:** Template management UI, company branding with stamps/watermarks
- **Phase 3:** Event-driven document generation (invoices/receipts on lease events)
- **Phase 4:** Scheduled batch document generation via cron

#### ZIP Document Import

- Upload ZIP archives containing a `manifest.json` and document files
- Entity resolver automatically links documents to properties, owners, leases, renters
- Temp file optimization for large uploads before S3 transfer

#### Files/Documents Unification

- Unified file and document storage under a single browsing interface
- Entity document browser shows documents for any entity type
- Documents hub added to sidebar navigation

#### Lease & Payment UI Improvements

- Record Payment modal on Lease Detail view
- Payment history with transaction date column
- Lease creation flow polish (status, edit access, renter links)
- Renter code display in UI

### Database Migrations Added (v1.0.1)

| Migration | Purpose |
|-----------|---------|
| `20260225000001_fix_rent_payments_legacy_columns.sql` | Makes legacy NOT NULL columns nullable |
| `20260225000005_add_updated_by_to_agency_accounts.sql` | Adds missing `updated_by` column for Entity base struct |
| `20260223000001_create_agency_accounts.sql` | Creates `financial.agency_accounts` table |
| `20260223000002_agency_accounts_permissions.sql` | Grants `maagi_app` permissions on agency accounts |

---

## 12. VPS Production Deployment Guide

This section provides a complete guide for deploying MAAGI to a VPS with external services for production use.

### 12.1 Architecture Overview

```
                    ┌──────────────────────────────────────────────┐
                    │              Hetzner VPS (CX32+)             │
                    │                                              │
  Internet ────►    │  ┌─────────┐    ┌───────────┐               │
  (HTTPS:443)       │  │ Traefik │───►│ MAAGI API │               │
                    │  │ (proxy) │    │  (Go)     │               │
                    │  │  + SSL  │    └─────┬─────┘               │
                    │  │         │          │                      │
                    │  │         │    ┌─────┴─────┐               │
                    │  │         │───►│ Frontend  │               │
                    │  └─────────┘    │  (Nginx)  │               │
                    │                 └───────────┘               │
                    │                                              │
                    │  ┌─────────┐  ┌──────┐  ┌────────────────┐  │
                    │  │  NATS   │  │Redis │  │ Vault (prod)   │  │
                    │  │JetStream│  │      │  │ file storage   │  │
                    │  └─────────┘  └──────┘  └────────────────┘  │
                    │                                              │
                    │  ┌──────────────────────────────────────┐   │
                    │  │ Grafana LGTM (Loki+Tempo+Mimir)     │   │
                    │  │ + OpenTelemetry Collector            │   │
                    │  └──────────────────────────────────────┘   │
                    └──────────────────────────────────────────────┘
                            │              │             │
                    ┌───────┴──┐   ┌───────┴──┐  ┌──────┴───────┐
                    │ Hosted   │   │ External │  │ External     │
                    │ Postgres │   │ S3       │  │ Email / WA   │
                    │ (Aiven/  │   │ (Wasabi/ │  │ (Brevo/      │
                    │  Supabase│   │  Backblaze│ │  Twilio)     │
                    │  Neon)   │   │  Minio)  │  │              │
                    └──────────┘   └──────────┘  └──────────────┘
```

### 12.2 VPS Sizing & Pricing Estimates

#### Recommended: Hetzner Cloud

| Component | Specification | Monthly Cost |
|-----------|--------------|-------------|
| **VPS (CX32)** | 4 vCPU (AMD), 8 GB RAM, 80 GB NVMe, 20 TB traffic | ~$7.50 |
| **VPS (CX42)** | 8 vCPU (AMD), 16 GB RAM, 160 GB NVMe, 20 TB traffic | ~$14.50 |
| **VPS (CAX31) ARM** | 8 vCPU (Ampere), 16 GB RAM, 160 GB disk, 20 TB traffic | ~$11.50 |

#### External Services

| Service | Provider | Specification | Monthly Cost |
|---------|----------|--------------|-------------|
| **Hosted PostgreSQL** | Aiven (Hobbyist) | 1 CPU, 1 GB RAM, 5 GB storage | Free |
| | Aiven (Startup) | 2 CPU, 2 GB RAM, 90 GB storage, HA | ~$19 |
| | Supabase (Pro) | 2 CPU, 1 GB RAM, 8 GB storage | $25 |
| | Neon (Scale) | Autoscaling, 50 GB storage | $19 |
| **S3 Storage** | Garage (self-hosted, included) | Uses VPS disk, S3-compatible | $0 |
| | Wasabi | 1 TB, no egress fees | $7 |
| | Backblaze B2 | 10 GB free, then $6/TB | $0-6 |
| | Hetzner Object Storage | 1 TB | ~$5 |
| **Email (Transactional)** | Brevo (Sendinblue) | 300 emails/day free, 20K/mo | Free-$25 |
| | Resend | 3,000 emails/mo free | Free-$20 |
| | Amazon SES | $0.10 per 1,000 emails | ~$1-5 |
| **WhatsApp Business** | Twilio WhatsApp | First 1,000 convos/mo free | $0-50 |
| | Meta Cloud API (direct) | 1,000 service convos/mo free | $0-30 |
| **SSL Certificate** | Let's Encrypt (via Traefik) | Automatic, free | $0 |
| **Domain** | Namecheap / Cloudflare | .com domain | $10-15/yr |

#### Total Estimated Monthly Cost

| Tier | Setup | Monthly |
|------|-------|---------|
| **Starter** (self-hosted PG + Garage) | CX32 + free email | ~$8-10 |
| **Standard** (hosted PG + external S3) | CX32 + Aiven Free + Wasabi + Brevo Free | ~$15-20 |
| **Production** (HA database + all services) | CX42 + Aiven Startup + Wasabi + Brevo + WhatsApp | ~$55-80 |

### 12.3 VPS Initial Setup

#### Step 1: Provision Server

```bash
# Hetzner Cloud CLI (or use web console)
hcloud server create \
  --name maagi-prod \
  --type cx32 \
  --image ubuntu-24.04 \
  --location fsn1 \
  --ssh-key your-ssh-key

# Connect
ssh root@<your-server-ip>
```

#### Step 2: System Setup

```bash
# Create deploy user
adduser deploy
usermod -aG sudo deploy
rsync --archive --chown=deploy:deploy ~/.ssh /home/deploy

# Switch to deploy user
su - deploy

# Run automated setup script
curl -fsSL https://raw.githubusercontent.com/<your-org>/maagi/main/scripts/vps-setup.sh \
  -o vps-setup.sh
chmod +x vps-setup.sh
./vps-setup.sh --domain yourdomain.com
```

The setup script installs Docker, Docker Compose, configures UFW firewall (allows 22, 80, 443 only), sets up fail2ban, and creates the application directory structure.

#### Step 3: Firewall Configuration

```bash
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow 22/tcp    # SSH
sudo ufw allow 80/tcp    # HTTP (redirect to HTTPS)
sudo ufw allow 443/tcp   # HTTPS
sudo ufw enable
```

### 12.4 External PostgreSQL Setup

#### Option A: Aiven PostgreSQL

```bash
# 1. Create an Aiven PostgreSQL service via their console or CLI
# 2. Note the connection string: postgres://user:pass@host:port/db?sslmode=require

# 3. Create the application roles on the managed database
psql "postgres://avnadmin:<password>@<host>:<port>/defaultdb?sslmode=require" <<'SQL'
-- Create migration user (full access)
CREATE ROLE maagi_user WITH LOGIN PASSWORD 'strong-password-here' SUPERUSER;
CREATE DATABASE maagi_db OWNER maagi_user;

-- Create application user (RLS-restricted)
\c maagi_db
CREATE ROLE maagi_app WITH LOGIN PASSWORD 'different-strong-password';

-- The app grants permissions via Goose migrations automatically
SQL
```

> **Note:** Some managed PostgreSQL providers don't allow true SUPERUSER. In that case, ensure `maagi_user` has `CREATEDB`, `CREATEROLE`, and is the database owner. RLS policies and grants will still work.

#### Option B: Supabase / Neon

Both provide PostgreSQL-compatible hosted databases. Use the connection string from their dashboard and create the `maagi_user` and `maagi_app` roles as above.

#### Environment Configuration for External PostgreSQL

```bash
# In your .env file on the VPS:
DB_HOST=<managed-pg-host>
DB_PORT=<managed-pg-port>        # Usually 5432 or a custom port
DB_NAME=maagi_db
DB_USER=maagi_user
DB_PASSWORD=<migration-user-password>
DB_APP_USER=maagi_app
DB_APP_PASSWORD=<app-user-password>
DB_SSL_MODE=require              # Always require SSL for external databases
```

Remove or comment out the `postgres` service from `docker-compose.vps.yml` when using external PostgreSQL.

### 12.5 External S3-Compatible Storage

#### Option A: Wasabi / Backblaze B2

```bash
# 1. Create an account and a bucket (e.g., "maagi-storage")
# 2. Create an access key with read/write permissions on the bucket
# 3. Configure environment:

S3_ENDPOINT=https://s3.wasabisys.com          # Wasabi
# S3_ENDPOINT=https://s3.us-west-004.backblazeb2.com  # Backblaze
S3_REGION=us-east-1                            # Wasabi default region
S3_ACCESS_KEY_ID=<your-access-key>
S3_SECRET_ACCESS_KEY=<your-secret-key>
S3_BUCKET_DOCUMENTS=maagi-storage
S3_BUCKET_FILES=maagi-storage
S3_USE_SSL=true                                # Always true for external
S3_FORCE_PATH_STYLE=true                       # Required for most S3-compatible providers
```

#### Option B: Garage (Self-Hosted on VPS, Included by Default)

Garage v2.1 is already included in `docker-compose.vps.yml` and provides the same S3-compatible API. No changes needed — just configure the access credentials during Garage setup. See `docs/implementation/s3-support/VPS_GARAGE_CONFIGURATION.md` for initial bucket creation and key generation.

When using an external S3 provider instead of Garage, remove the `garage` service from the compose file and update the S3 environment variables accordingly.

### 12.6 External Email Service

#### Option A: Brevo (Sendinblue) SMTP

```bash
# Environment variables for SMTP:
SMTP_HOST=smtp-relay.brevo.com
SMTP_PORT=587
SMTP_USER=<your-brevo-login>
SMTP_PASSWORD=<your-smtp-key>
SMTP_FROM=noreply@yourdomain.com
SMTP_FROM_NAME=MAAGI
SMTP_TLS=true
```

#### Option B: Amazon SES

```bash
SMTP_HOST=email-smtp.us-east-1.amazonaws.com
SMTP_PORT=587
SMTP_USER=<ses-smtp-username>
SMTP_PASSWORD=<ses-smtp-password>
SMTP_FROM=noreply@yourdomain.com
SMTP_FROM_NAME=MAAGI
SMTP_TLS=true
```

> **DNS Requirements:** Configure SPF, DKIM, and DMARC records for your domain to ensure email deliverability. Most providers give you the DNS records to add.

### 12.7 WhatsApp Business API Integration

#### Option A: Twilio WhatsApp

```bash
# Environment variables:
WHATSAPP_PROVIDER=twilio
TWILIO_ACCOUNT_SID=<your-account-sid>
TWILIO_AUTH_TOKEN=<your-auth-token>
TWILIO_WHATSAPP_FROM=whatsapp:+14155238886    # Your Twilio WhatsApp number
```

#### Option B: Meta Cloud API (Direct)

```bash
# Environment variables:
WHATSAPP_PROVIDER=meta
WHATSAPP_PHONE_NUMBER_ID=<your-phone-number-id>
WHATSAPP_BUSINESS_ACCOUNT_ID=<your-business-account-id>
WHATSAPP_ACCESS_TOKEN=<your-permanent-access-token>
WHATSAPP_WEBHOOK_VERIFY_TOKEN=<random-string-for-webhook-verification>
```

Meta Cloud API setup steps:
1. Create a Meta Business account at business.facebook.com
2. Register a WhatsApp Business app at developers.facebook.com
3. Add a phone number and verify it
4. Generate a permanent access token (System User token recommended)
5. Configure webhook URL: `https://yourdomain.com/api/v1/webhooks/whatsapp`

### 12.8 SSL Certificate with Custom Domain

#### Option A: Let's Encrypt via Traefik (Recommended)

Update `configs/deployment/traefik/traefik.yml`:

```yaml
entryPoints:
  web:
    address: ":80"
    http:
      redirections:
        entryPoint:
          to: websecure
          scheme: https
  websecure:
    address: ":443"
    http:
      tls:
        certResolver: letsencrypt

certificatesResolvers:
  letsencrypt:
    acme:
      email: admin@yourdomain.com
      storage: /etc/traefik/acme/acme.json
      httpChallenge:
        entryPoint: web
```

Add volume mount for certificate storage in `docker-compose.vps.yml`:

```yaml
traefik:
  volumes:
    - traefik-certs:/etc/traefik/acme
```

Update Traefik router labels to use Let's Encrypt:

```yaml
maagi-api:
  labels:
    - "traefik.http.routers.api.tls.certResolver=letsencrypt"
    - "traefik.http.routers.api.rule=Host(`yourdomain.com`) && PathPrefix(`/api`)"
```

#### DNS Configuration

```
# A records pointing to your VPS IP:
yourdomain.com        A    <vps-ip>
www.yourdomain.com    A    <vps-ip>

# Or use a CNAME if your VPS has a hostname:
www.yourdomain.com    CNAME    maagi-prod.yourdomain.com
```

#### Option B: Tailscale TLS (Internal Access / Staging)

The existing `docker-compose.vps.yml` uses Tailscale certificates. This is suitable for internal/staging access where the app is only available on the Tailscale network. See the existing Traefik configuration for this approach.

### 12.9 HashiCorp Vault in Production Mode

#### Understanding Vault's Role vs `.env`

**Vault does NOT replace `.env`.** The `.env` file (or OS-level environment variables) remains the primary configuration source for all infrastructure settings. Here's why:

| Config Category | Source | Reason |
|----------------|--------|--------|
| DB host, port, credentials | `.env` | Needed before app can connect to anything |
| Redis, NATS URLs | `.env` | Infrastructure bootstrap |
| JWT secret, CORS origins | `.env` | Required at startup before any Vault connection |
| S3 endpoint and credentials | `.env` | Required at startup |
| SMTP / WhatsApp config | `.env` | Required at startup |
| `VAULT_ADDR`, `VAULT_TOKEN` | `.env` | Chicken-and-egg: Vault connection details must come from environment |
| **Encryption keys (AES-256)** | **Vault** | Only secrets managed by Vault today |

**How it works at startup:**

```
1. godotenv.Load()       → reads .env into OS environment
2. config.Load()         → builds Config struct from os.Getenv() calls
3. Database connects     → using DB_HOST/DB_USER/DB_PASSWORD from .env
4. Module bootstrap      → checks USE_VAULT_ENCRYPTION env var
5. If Vault enabled:
   ├── Connects to VAULT_ADDR with VAULT_TOKEN (from .env)
   ├── Fetches encryption keys from Vault KV store
   └── Falls back to ENCRYPTION_MASTER_KEY (from .env) on failure
```

The app uses `os.Getenv()` directly (not Viper or any config framework) in `internal/shared/config/config.go`. Vault integration lives in `internal/shared/infrastructure/encryption/vault_key_provider.go` and only manages encryption key storage/rotation — not general application configuration.

**To make Vault manage more secrets in the future**, the config loading layer (`config.Load()`) would need to be extended to optionally fetch values from Vault's KV store after the initial Vault connection is established. This is a post-v1.0 enhancement.

**For production today:** keep `.env` with all infrastructure config, and use Vault for encryption key management plus manual secret rotation without redeployment.

#### Phased Vault Adoption Roadmap

While Vault currently only manages encryption keys, it can be expanded to manage all secrets using `envconsul` — a HashiCorp tool that reads secrets from Vault KV and injects them as environment variables before launching the application. This requires **zero code changes** to MAAGI.

**Phase 1 — v1.0 (Current):** `.env` + Vault for encryption keys only
- All config in `.env` file
- Vault manages AES-256 encryption keys via `vault_key_provider.go`
- Simple, minimal operational overhead

**Phase 2 — v1.1 (Recommended Next Step):** `envconsul` + Vault KV for all secrets
- Move all sensitive values (DB passwords, JWT secret, API keys, SMTP credentials) into Vault KV store
- Use `envconsul` as the Docker entrypoint to inject secrets as environment variables
- `.env` retains only non-secret configuration (hostnames, ports, feature flags, log levels)
- Zero code changes required — `os.Getenv()` calls work unchanged

**Phase 3 — v2.0 (Advanced):** Dynamic database credentials
- Enable Vault's PostgreSQL secrets engine for short-lived, per-instance DB credentials
- Credentials auto-rotate and are revoked when the container stops
- Requires code changes to handle credential renewal (Vault SDK integration)

##### Implementing Phase 2 with `envconsul`

1. **Store secrets in Vault KV:**
```bash
docker exec maagi-vault vault kv put maagi/config \
  DB_PASSWORD=<db-password> \
  DB_APP_PASSWORD=<app-password> \
  JWT_SECRET=<jwt-secret> \
  ENCRYPTION_KEY=<encryption-key> \
  S3_ACCESS_KEY_ID=<s3-key> \
  S3_SECRET_ACCESS_KEY=<s3-secret> \
  SMTP_PASSWORD=<smtp-key> \
  REDIS_PASSWORD=<redis-password>
```

2. **Update Docker entrypoint to use `envconsul`:**
```dockerfile
# Add to backend Dockerfile
RUN wget -qO- https://releases.hashicorp.com/envconsul/0.13.2/envconsul_0.13.2_linux_amd64.tgz | tar xz -C /usr/local/bin/

ENTRYPOINT ["envconsul", \
  "-vault-addr=http://vault:8200", \
  "-vault-token=$VAULT_TOKEN", \
  "-secret=maagi/data/config", \
  "-upcase", \
  "-sanitize", \
  "./maagi-api"]
```

3. **Slim down `.env` to non-secrets only:**
```bash
# .env (Phase 2 — secrets live in Vault, not here)
APP_ENV=production
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
LOG_LEVEL=info
LOG_FORMAT=json

DB_HOST=<managed-pg-host>
DB_PORT=5432
DB_NAME=maagi_db
DB_USER=maagi_user
DB_APP_USER=maagi_app
DB_SSL_MODE=require

REDIS_HOST=redis
REDIS_PORT=6379
NATS_URL=nats://nats:4222
CORS_ORIGINS=https://yourdomain.com

VAULT_ADDR=http://vault:8200
VAULT_TOKEN=<vault-app-token>
USE_VAULT_ENCRYPTION=true

OTEL_ENABLED=true
OTEL_SERVICE_NAME=maagi-api
```

> **Benefit:** If Vault credentials are rotated, restart the container and `envconsul` automatically injects the new values. No `.env` edit needed for secret rotation.

#### Step 1: Update Docker Compose

Replace the dev-mode Vault configuration in `docker-compose.vps.yml`:

```yaml
vault:
  image: hashicorp/vault:1.21
  container_name: maagi-vault
  restart: unless-stopped
  cap_add:
    - IPC_LOCK
  command: server -config=/vault/config/vault.hcl
  environment:
    - VAULT_ADDR=http://127.0.0.1:8200
  volumes:
    - vault-file:/vault/file
    - ./docker/vault/config/vault-production.hcl:/vault/config/vault.hcl:ro
  ports:
    - "127.0.0.1:8200:8200"
  networks:
    - maagi-network
  healthcheck:
    test: ["CMD", "vault", "status", "-address=http://127.0.0.1:8200"]
    interval: 30s
    timeout: 10s
    retries: 3
```

#### Step 2: Configure Vault (File Storage Backend)

The production config (`docker/vault/config/vault-production.hcl`) uses file storage:

```hcl
listener "tcp" {
  address     = "0.0.0.0:8200"
  tls_disable = true    # TLS handled by Traefik; Vault is localhost-only
}

storage "file" {
  path = "/vault/file"
}

ui = true
disable_mlock = true    # Required for Docker containers

default_lease_ttl = "768h"
max_lease_ttl = "8760h"

telemetry {
  prometheus_retention_time = "30s"
  disable_hostname = true
}
```

#### Step 3: Initialize and Unseal

```bash
# After first start, initialize Vault:
docker exec maagi-vault vault operator init \
  -key-shares=5 \
  -key-threshold=3

# CRITICAL: Save the unseal keys and root token securely!
# Store them in a password manager or separate secure location.

# Unseal with 3 of 5 keys:
docker exec maagi-vault vault operator unseal <key-1>
docker exec maagi-vault vault operator unseal <key-2>
docker exec maagi-vault vault operator unseal <key-3>

# Login with root token:
docker exec maagi-vault vault login <root-token>
```

#### Step 4: Configure Secrets Engine

```bash
# Enable KV secrets engine
docker exec maagi-vault vault secrets enable -path=maagi kv-v2

# Store application secrets
docker exec maagi-vault vault kv put maagi/database \
  user=maagi_user \
  password=<db-password> \
  app_user=maagi_app \
  app_password=<app-password>

docker exec maagi-vault vault kv put maagi/jwt \
  secret=<jwt-secret>

docker exec maagi-vault vault kv put maagi/encryption \
  key=<encryption-key>

docker exec maagi-vault vault kv put maagi/s3 \
  access_key_id=<s3-key> \
  secret_access_key=<s3-secret>
```

#### Step 5: Auto-Unseal on Reboot (Optional)

For unattended restarts, create a systemd service:

```bash
# /etc/systemd/system/vault-unseal.service
[Unit]
Description=Unseal Vault after Docker restart
After=docker.service
Requires=docker.service

[Service]
Type=oneshot
# Store unseal keys in a root-only-readable file
ExecStart=/usr/local/bin/vault-unseal.sh
RemainAfterExit=true

[Install]
WantedBy=multi-user.target
```

```bash
# /usr/local/bin/vault-unseal.sh (chmod 700, owned by root)
#!/bin/bash
sleep 10  # Wait for Vault container to start
export VAULT_ADDR=http://127.0.0.1:8200
vault operator unseal "$(cat /root/.vault-keys/key1)"
vault operator unseal "$(cat /root/.vault-keys/key2)"
vault operator unseal "$(cat /root/.vault-keys/key3)"
```

> **Security Note:** Auto-unseal with local keys is a trade-off between availability and security. For higher security, consider cloud KMS auto-unseal (AWS KMS, GCP Cloud KMS) as documented in `vault-production.hcl`.

#### Environment Variables for Vault Integration

```bash
VAULT_ADDR=http://vault:8200
VAULT_TOKEN=<your-root-or-app-token>
USE_VAULT_ENCRYPTION=true
```

### 12.10 Complete Environment File Template

> **This `.env` file is required even when Vault is enabled.** Vault manages encryption keys only; all other configuration must be present in this file or as OS-level environment variables. See Section 12.9 for details.

```bash
# ============================================================
# MAAGI Production Environment Configuration
# Required: Vault does NOT replace this file (see Section 12.9)
# ============================================================

# --- Application ---
APP_ENV=production
APP_NAME=MAAGI Real Estate Management
APP_VERSION=1.0.0
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
LOG_LEVEL=info
LOG_FORMAT=json

# --- Database (External Hosted PostgreSQL) ---
DB_HOST=<managed-pg-host>
DB_PORT=5432
DB_NAME=maagi_db
DB_USER=maagi_user
DB_PASSWORD=<strong-password>
DB_APP_USER=maagi_app
DB_APP_PASSWORD=<different-strong-password>
DB_SSL_MODE=require

# --- Redis (Local) ---
REDIS_HOST=redis
REDIS_PORT=6379
REDIS_PASSWORD=<redis-password>

# --- NATS (Local) ---
NATS_URL=nats://nats:4222

# --- Security ---
JWT_SECRET=<64-char-random-string>
JWT_EXPIRES_IN=3600s
ENCRYPTION_KEY=<32-byte-hex-string>
CORS_ORIGINS=https://yourdomain.com

# --- S3 Storage (External) ---
S3_ENDPOINT=https://s3.wasabisys.com
S3_REGION=us-east-1
S3_ACCESS_KEY_ID=<access-key>
S3_SECRET_ACCESS_KEY=<secret-key>
S3_BUCKET_DOCUMENTS=maagi-storage
S3_BUCKET_FILES=maagi-storage
S3_USE_SSL=true
S3_FORCE_PATH_STYLE=true

# --- Vault (Production) ---
VAULT_ADDR=http://vault:8200
VAULT_TOKEN=<vault-token>
USE_VAULT_ENCRYPTION=true

# --- Email (Brevo / SES) ---
SMTP_HOST=smtp-relay.brevo.com
SMTP_PORT=587
SMTP_USER=<smtp-user>
SMTP_PASSWORD=<smtp-api-key>
SMTP_FROM=noreply@yourdomain.com
SMTP_FROM_NAME=MAAGI
SMTP_TLS=true

# --- WhatsApp (Optional) ---
WHATSAPP_PROVIDER=twilio
TWILIO_ACCOUNT_SID=<account-sid>
TWILIO_AUTH_TOKEN=<auth-token>
TWILIO_WHATSAPP_FROM=whatsapp:+<your-number>

# --- Monitoring ---
GRAFANA_ADMIN_PASSWORD=<grafana-password>
OTEL_ENABLED=true
OTEL_SERVICE_NAME=maagi-api
OTEL_EXPORTER_OTLP_ENDPOINT=observability:4317

# --- gRPC (Optional) ---
GRPC_SERVER_ENABLED=false
GRPC_SERVER_PORT=9090

# --- Container Images ---
BACKEND_IMAGE=ghcr.io/<your-org>/maagi/backend:latest
FRONTEND_IMAGE=ghcr.io/<your-org>/maagi/frontend:latest
```

### 12.11 Deployment Procedure

#### First Deployment

```bash
# 1. Clone configuration to VPS
ssh deploy@<vps-ip>
mkdir -p /opt/maagi && cd /opt/maagi

# 2. Copy compose and config files
scp docker-compose.vps.yml deploy@<vps-ip>:/opt/maagi/
scp -r configs/ deploy@<vps-ip>:/opt/maagi/
scp -r docker/vault/ deploy@<vps-ip>:/opt/maagi/docker/vault/

# 3. Create and populate .env
cp configs/deployment/env.template .env
# Edit .env with your actual values (see Section 12.10)

# 4. Login to container registry
echo $GITHUB_TOKEN | docker login ghcr.io -u <username> --password-stdin

# 5. Pull images
docker compose -f docker-compose.vps.yml pull

# 6. Start infrastructure services first
docker compose -f docker-compose.vps.yml up -d redis nats vault

# 7. Initialize Vault (first time only — see Section 12.9)

# 8. Start the API (runs migrations automatically)
docker compose -f docker-compose.vps.yml up -d maagi-api

# 9. Verify migrations
docker logs maagi-api 2>&1 | grep -i "migration"

# 10. Start frontend and reverse proxy
docker compose -f docker-compose.vps.yml up -d traefik maagi-frontend

# 11. Verify health
curl -k https://yourdomain.com/api/health
```

#### Subsequent Deployments (CI/CD)

The GitHub Actions workflow (`deploy-vps.yml`) handles:
1. Building and pushing Docker images to GHCR
2. SSH into VPS via Tailscale or direct connection
3. Pulling updated images
4. Rolling restart of services
5. Health check verification
6. Automatic rollback on failure

### 12.12 Production Deployment Checklist

#### Infrastructure Setup

- [ ] VPS provisioned (Hetzner CX32 or better)
- [ ] Ubuntu 24.04 LTS installed and updated
- [ ] Deploy user created with sudo access
- [ ] SSH key-based authentication configured (password auth disabled)
- [ ] UFW firewall enabled (ports 22, 80, 443 only)
- [ ] fail2ban installed and configured
- [ ] Docker and Docker Compose installed

#### Domain & SSL

- [ ] Domain registered and DNS configured
- [ ] A record points to VPS IP
- [ ] Traefik configured with Let's Encrypt ACME
- [ ] SSL certificate auto-renewal verified (curl https://yourdomain.com)
- [ ] HTTP-to-HTTPS redirect working
- [ ] HSTS header present in responses

#### Database

- [ ] PostgreSQL provisioned (hosted or local)
- [ ] `maagi_user` role created (migration/superuser)
- [ ] `maagi_app` role created (RLS-restricted runtime role)
- [ ] `maagi_db` database created, owned by `maagi_user`
- [ ] SSL connection enforced (`DB_SSL_MODE=require` for hosted)
- [ ] Connection from VPS IP whitelisted in provider's firewall
- [ ] Automatic daily backups configured (provider-side or pg_dump cron)
- [ ] Backup restore procedure tested

#### S3 Storage

- [ ] S3-compatible bucket created (`maagi-storage`)
- [ ] Access key and secret key generated
- [ ] CORS policy configured if needed (for pre-signed URL uploads)
- [ ] Upload/download verified from VPS
- [ ] Lifecycle policy set for old objects (optional)

#### Email Service

- [ ] SMTP credentials obtained (Brevo, SES, or Resend)
- [ ] SPF record added to DNS (`v=spf1 include:<provider> ~all`)
- [ ] DKIM record added to DNS (provider-specific)
- [ ] DMARC record added (`v=DMARC1; p=quarantine; rua=mailto:admin@yourdomain.com`)
- [ ] Test email sent and received successfully
- [ ] From address verified with provider

#### WhatsApp (Optional)

- [ ] Meta Business account verified
- [ ] WhatsApp Business API access approved
- [ ] Phone number registered and verified
- [ ] Message templates created and approved by Meta
- [ ] Webhook URL configured and verified
- [ ] Test message sent successfully

#### Vault

- [ ] Vault container running in production mode (not dev mode)
- [ ] Initialized with 5 key shares, 3 threshold
- [ ] Unseal keys stored securely in separate locations
- [ ] Root token stored securely (not in .env file)
- [ ] KV secrets engine enabled at `maagi/` path
- [ ] Application secrets stored in Vault
- [ ] Auto-unseal configured for unattended restarts (optional)

#### Application

- [ ] `.env` file populated with all production values
- [ ] Container images pulled successfully from GHCR
- [ ] All containers start without errors (`docker compose ps`)
- [ ] Goose migrations applied successfully on startup
- [ ] `maagi_app` role has correct schema permissions
- [ ] Health endpoint returns 200: `curl https://yourdomain.com/api/health`
- [ ] Frontend loads correctly: `curl https://yourdomain.com/`

#### Security

- [ ] All database passwords are unique, 32+ characters
- [ ] JWT secret is unique, 64+ characters
- [ ] No secrets committed to git (check `.env` is in `.gitignore`)
- [ ] CORS restricted to your domain only
- [ ] Rate limiting active (Traefik middleware)
- [ ] Security headers configured (HSTS, CSP, X-Frame-Options)
- [ ] Container images scanned for vulnerabilities (Trivy)

#### Monitoring & Observability

- [ ] Grafana accessible (via Tailscale or port-forwarded)
- [ ] Grafana admin password changed from default
- [ ] Loki receiving application logs
- [ ] Tempo receiving traces
- [ ] Mimir receiving metrics
- [ ] Alert rules configured for critical errors
- [ ] Dashboard loaded with API performance metrics

#### Functional Verification

- [ ] Agency admin can log in
- [ ] Property manager can log in
- [ ] Create a property
- [ ] Create an owner and link to property
- [ ] Create a renter
- [ ] Create and activate a lease
- [ ] Record a payment and verify ledger entry appears
- [ ] Post agency income and agency expense
- [ ] Upload a document and download it
- [ ] Submit a maintenance request
- [ ] Verify tenant isolation (login as different tenant, confirm no cross-visibility)
- [ ] Verify all 7 UI profiles load the correct dashboard

#### Post-Deployment

- [ ] Monitor Grafana for errors during first 48 hours
- [ ] Verify database connection pool is stable
- [ ] Verify S3 storage usage is as expected
- [ ] Verify email delivery rates (check provider dashboard)
- [ ] Create runbook for common operational tasks
- [ ] Document the recovery procedure (Vault unseal + service restart)
- [ ] Schedule regular security updates (`apt update && apt upgrade`)

### 12.13 Alternative: Infisical (Self-Hosted Secrets Manager)

[Infisical](https://infisical.com) is an open-source (MIT license) secrets management platform that provides a simpler alternative to HashiCorp Vault. It offers a modern web dashboard, native environment variable injection, and lower operational complexity — making it a strong fit for teams that find Vault's operational overhead excessive.

#### Why Consider Infisical Over Vault

| Aspect | HashiCorp Vault | Infisical |
|--------|----------------|-----------|
| **License** | BSL 1.1 (not open source since Aug 2023) | MIT (fully open source) |
| **Operational complexity** | High — init, unseal, seal/unseal on restart, policy language | Low — PostgreSQL + Redis backend, standard web app |
| **Seal/Unseal ceremony** | Required on every restart (unless auto-unseal configured) | Not applicable — stateless app backed by PostgreSQL |
| **Web UI** | Functional but basic | Modern, developer-friendly dashboard |
| **Secret injection** | `envconsul` CLI or Vault Agent | `infisical run` CLI (built-in) |
| **Dynamic DB credentials** | Yes (PostgreSQL secrets engine) | Yes (dynamic secrets for PostgreSQL, AWS, etc.) |
| **Secret rotation** | Manual or via custom policies | Built-in automatic rotation |
| **Secret versioning** | KV v2 with versioning | Built-in versioning with audit trail |
| **Encryption** | Transit secrets engine | Built-in end-to-end encryption |
| **SSO/SAML** | Enterprise only | Included in open-source |
| **Self-hosted cost** | Free (BSL terms apply) | Free (MIT, no restrictions) |

#### Deploying Infisical Self-Hosted

Add to `docker-compose.vps.yml`:

```yaml
infisical:
  image: infisical/infisical:latest
  container_name: maagi-infisical
  restart: unless-stopped
  environment:
    - ENCRYPTION_KEY=<32-hex-char-encryption-key>
    - AUTH_SECRET=<random-64-char-string>
    - DB_CONNECTION_URI=postgresql://infisical_user:<password>@postgres:5432/infisical_db
    - REDIS_URL=redis://redis:6379
    - SITE_URL=https://secrets.yourdomain.com
  ports:
    - "127.0.0.1:8300:8080"
  networks:
    - maagi-network
  depends_on:
    - redis
```

> **Note:** Infisical requires its own PostgreSQL database. You can use the same hosted PostgreSQL instance as MAAGI but with a separate database (`infisical_db`) and user (`infisical_user`).

#### Injecting Secrets into MAAGI

Infisical's CLI (`infisical run`) works identically to `envconsul` — it fetches secrets and injects them as environment variables before launching the application subprocess:

1. **Install the Infisical CLI in the backend Docker image:**
```dockerfile
RUN curl -1sLf 'https://dl.cloudsmith.io/public/infisical/infisical-cli/setup.deb.sh' | bash \
    && apt-get install -y infisical
```

2. **Store MAAGI secrets in Infisical:**
   - Create a project "MAAGI" in the Infisical web dashboard
   - Add all secrets (DB_PASSWORD, JWT_SECRET, S3_ACCESS_KEY_ID, etc.) under the "Production" environment
   - Generate a machine identity token for the API container

3. **Update Docker entrypoint:**
```dockerfile
ENTRYPOINT ["infisical", "run", \
  "--token", "$INFISICAL_TOKEN", \
  "--projectId", "$INFISICAL_PROJECT_ID", \
  "--env", "prod", \
  "--", "./maagi-api"]
```

4. **Add to `.env`:**
```bash
INFISICAL_TOKEN=<machine-identity-token>
INFISICAL_PROJECT_ID=<project-id>
```

The same Phase 2 approach applies: `.env` keeps non-secret configuration, Infisical manages all sensitive values, and `infisical run` injects them as environment variables with zero code changes.

#### Infisical Pricing (Self-Hosted)

| Plan | Cost | Features |
|------|------|----------|
| Community (self-hosted) | Free forever | Unlimited secrets, projects, users. Full API. MIT license. |
| Enterprise (self-hosted) | Contact sales | SCIM, custom roles, audit log streaming, dedicated support |

### 12.14 Alternative: OpenBao (Vault-Compatible Open Source Fork)

[OpenBao](https://openbao.org) is a Linux Foundation fork of HashiCorp Vault, created from Vault's last MPL 2.0 release (pre-BSL license change). It maintains full API compatibility with Vault while remaining under a truly open-source license.

#### When to Choose OpenBao

- You want Vault's architecture and ecosystem (seal/unseal, secrets engines, policies) but are concerned about the BSL license
- Existing Vault tutorials, tooling, and `envconsul` work identically with OpenBao
- The community is actively maintaining and extending the fork under Linux Foundation governance

#### Deploying OpenBao

Replace the Vault container in `docker-compose.vps.yml`:

```yaml
vault:
  image: quay.io/openbao/openbao:latest
  container_name: maagi-vault
  restart: unless-stopped
  cap_add:
    - IPC_LOCK
  command: server -config=/vault/config/vault.hcl
  environment:
    - BAO_ADDR=http://127.0.0.1:8200
  volumes:
    - vault-file:/vault/file
    - ./docker/vault/config/vault-production.hcl:/vault/config/vault.hcl:ro
  ports:
    - "127.0.0.1:8200:8200"
  networks:
    - maagi-network
```

> **Drop-in replacement:** OpenBao uses the same configuration format, API endpoints, and CLI commands as Vault. The existing Vault init/unseal/secrets-engine steps in Section 12.9 apply unchanged. The only difference is the container image and the `BAO_ADDR` environment variable name (though `VAULT_ADDR` is also supported for compatibility).

### 12.15 Secrets Manager Comparison Summary

| Criteria | HashiCorp Vault | Infisical | OpenBao |
|----------|----------------|-----------|---------|
| **Best for** | Teams already invested in Vault ecosystem | Teams wanting simplicity + modern UX | Teams wanting Vault without BSL license |
| **License** | BSL 1.1 | MIT | MPL 2.0 (open source) |
| **Operational overhead** | High (seal/unseal, policy authoring) | Low (standard web app) | High (same as Vault) |
| **Zero-code secret injection** | `envconsul` | `infisical run` CLI | `envconsul` (compatible) |
| **MAAGI integration effort** | Dockerfile entrypoint change only | Dockerfile entrypoint change only | Dockerfile entrypoint change only |
| **Dynamic DB credentials** | Yes | Yes | Yes |
| **Maturity** | Very high (10+ years) | Growing (2+ years, well-funded) | Early (forked 2024, active development) |
| **Community/support** | Large, commercial backing | Active, commercial backing | Linux Foundation governance |
| **Recommendation** | Default choice for v1.0 | Recommended for v1.1+ if Vault feels heavy | Consider if BSL license is a concern |

> **MAAGI Recommendation:** Start with HashiCorp Vault (or OpenBao) for v1.0 as documented in Section 12.9 — it handles the current encryption key use case well. When expanding to full secrets management (Phase 2), evaluate Infisical for its simpler operational model and developer experience. All three options support the same zero-code-change integration via environment variable injection.

---

## 13. Hetzner AMD64 Production Deployment (2-Server)

### 13.1 Architecture Overview

Production runs on **2 Hetzner Cloud AMD64 VPS instances** connected via Hetzner private network:

```
+---------------------------+          +---------------------------+
|   Server 1 (DB Server)    |          |   Server 2 (App Server)   |
|   Hetzner AMD64 VPS       |          |   Hetzner AMD64 VPS       |
|                           |          |                           |
|   PostgreSQL 17           | <------> |   Traefik (TLS)           |
|   Automated Backups       | private  |   MAAGI API (Go)          |
|                           | network  |   Frontend (Vue.js)       |
|   Port 5432 (private IP)  |          |   Redis, NATS, Vault      |
|                           |          |   Observability           |
+---------------------------+          +---------------------------+
                                                  |
                                       +----------+----------+
                                       | Hetzner Object      |
                                       | Storage (S3)        |
                                       +---------------------+
```

### 13.2 Why 2 Servers

| Concern | Benefit |
|---------|---------|
| **Isolation** | DB failures don't affect app server resources and vice versa |
| **Security** | DB only accessible via private network, not exposed to internet |
| **Scaling** | Scale app server independently (more CPU/RAM for API) |
| **Backups** | DB backups don't compete with app workloads for I/O |
| **Maintenance** | Restart app containers without affecting DB connections/transactions |

### 13.3 Architecture Change from Development

| Aspect | Development (ARM) | Production (AMD64) |
|--------|-------------------|---------------------|
| **CPU Architecture** | ARM64 (Apple Silicon / Hetzner ARM) | AMD64 (Hetzner Cloud x86) |
| **Server Count** | 1 (all-in-one) | 2 (DB + App) |
| **DB Access** | localhost / Docker network | Hetzner private network IP |
| **Image Builds** | Multi-arch (ARM64 + AMD64) | AMD64-only (faster CI) |
| **Self-hosted Runner** | Required (ARM64 native build) | Not required (GitHub ubuntu-latest) |
| **Container Runtime** | Podman (local dev) / Docker (CI) | Docker |

### 13.4 New Files

| File | Purpose |
|------|---------|
| `.github/workflows/build-production-images.yml` | Automatic AMD64 image builds on push to `main` |
| `.github/workflows/deploy-production-hetzner.yml` | Manual deployment to 2-server Hetzner infrastructure |
| `docker-compose.production-db.yml` | DB server compose (PostgreSQL + backup) |
| `docker-compose.production-app.yml` | App server compose (everything except PostgreSQL) |
| `infrastructure/terraform/hetzner/main.tf` | Terraform provisioning for 2 Hetzner AMD64 servers |
| `infrastructure/terraform/hetzner/variables.tf` | Terraform input variables |
| `infrastructure/terraform/hetzner/outputs.tf` | Terraform outputs (IPs, network ID) |
| `infrastructure/terraform/hetzner/templates/` | Docker Compose templates for Terraform provisioning |

### 13.5 GitHub Secrets Required

The following secrets must be configured in the GitHub repository for the production environment:

#### Hetzner Server Access

| Secret | Description |
|--------|-------------|
| `DB_VPS_HOST` | DB server hostname or Tailscale IP |
| `DB_VPS_USER` | SSH user on DB server |
| `APP_VPS_HOST` | App server hostname or Tailscale IP |
| `APP_VPS_USER` | SSH user on App server |
| `DB_VPS_PRIVATE_IP` | DB server's Hetzner private network IP (e.g., `10.0.0.2`) |

#### Tailscale (VPN connectivity from GitHub Actions)

| Secret | Description |
|--------|-------------|
| `TS_OAUTH_CLIENT_ID` | Tailscale OAuth client ID |
| `TS_OAUTH_SECRET` | Tailscale OAuth secret |

#### Application Secrets

| Secret | Description |
|--------|-------------|
| `DB_PASSWORD` | PostgreSQL superuser password |
| `DB_APP_PASSWORD` | RLS application role password |
| `REDIS_PASSWORD` | Redis authentication |
| `JWT_SECRET` | JWT signing key |
| `ENCRYPTION_KEY` | Data encryption key |
| `CORS_ORIGINS` | Allowed CORS origins |
| `GRAFANA_ADMIN_PASSWORD` | Grafana web UI password |
| `S3_ACCESS_KEY_ID` | Hetzner Object Storage access key |
| `S3_SECRET_ACCESS_KEY` | Hetzner Object Storage secret key |
| `S3_ENDPOINT` | Hetzner Object Storage endpoint (e.g., `https://fsn1.your-objectstorage.com`) |
| `S3_REGION` | Hetzner Object Storage region (e.g., `fsn1`) |
| `S3_BACKUP_BUCKET` | Hetzner Object Storage bucket for DB backups (e.g., `maagi-db-backups`) |

#### Domain Routing (Optional)

| Secret | Description | Example |
|--------|-------------|---------|
| `FRONTEND_ROUTER_RULE` | Traefik rule for maagi-ui | ``Host(`app.maagi.com`)`` |
| `FRONTEND_V2_ROUTER_RULE` | Traefik rule for maagi-ui-final | ``Host(`app2.maagi.com`)`` |
| `API_ROUTER_RULE` | Traefik rule for API | ``Host(`app.maagi.com`) && PathPrefix(`/api`)`` |
| `TLS_CERT_RESOLVER` | TLS certificate resolver | `letsencrypt` or `tailscale` |

### 13.6 Server Provisioning with Terraform

Both servers are provisioned using the [`sprantic/terraform-hcloud-tailscale-server`](https://github.com/sprantic/terraform-hcloud-tailscale-server) Terraform module. This automates:

- Hetzner Cloud VPS creation (AMD64)
- Docker installation via cloud-init
- Tailscale VPN setup for secure CI/CD access
- Private network configuration between DB and App servers
- Firewall rules (DB: PostgreSQL on private network only; App: HTTP/HTTPS public)

#### Quick Start

```bash
cd infrastructure/terraform/hetzner

# 1. Copy and fill in your variables
cp terraform.tfvars.example terraform.tfvars
# Edit terraform.tfvars with your Hetzner token, SSH key, Tailscale credentials, etc.

# 2. Initialize and apply
terraform init
terraform plan    # Review changes
terraform apply   # Provision both servers

# 3. Note the outputs
terraform output
# db_server_public_ip  = "x.x.x.x"
# app_server_public_ip = "y.y.y.y"
# db_server_private_ip = "10.0.1.2"
# app_server_private_ip = "10.0.1.3"
```

#### What Terraform Provisions

| Resource | Details |
|----------|---------|
| `maagi-db` server | cx22 (2 vCPU, 4 GB), PostgreSQL + S3 backup via Docker Compose, UFW firewall |
| `maagi-app` server | cx32 (4 vCPU, 8 GB), pre-created `/opt/maagi` directories, UFW firewall |
| Private network | `10.0.0.0/16` with `10.0.1.0/24` subnet, DB at `10.0.1.2`, App at `10.0.1.3` |
| Tailscale | Both servers join your tailnet for secure SSH access from CI/CD |
| SSH key | Deployed to both servers for initial access |
| S3 buckets | `maagi-documents`, `maagi-files`, `maagi-db-backups` on Hetzner Object Storage |
| Backup lifecycle | S3 lifecycle rule auto-expires backups after retention period (default 30 days) |

#### After Terraform

Once servers are provisioned, configure the GitHub secrets listed in Section 13.5 (use Tailscale hostnames for `DB_VPS_HOST` / `APP_VPS_HOST` and private IPs for `DB_VPS_PRIVATE_IP`), then trigger the deploy workflow.

#### Manual Setup (Alternative)

If not using Terraform, provision servers manually:

**DB Server:**
```bash
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER
# Enable Hetzner private network (via Console), assign 10.0.1.2
sudo ufw default deny incoming
sudo ufw allow from 10.0.1.0/24 to any port 5432
sudo ufw allow ssh
sudo ufw enable
curl -fsSL https://tailscale.com/install.sh | sh
sudo tailscale up --ssh
```

**App Server:**
```bash
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER
# Enable Hetzner private network (same network), assign 10.0.1.3
sudo ufw default deny incoming
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw allow ssh
sudo ufw enable
curl -fsSL https://tailscale.com/install.sh | sh
sudo tailscale up --ssh
ping 10.0.1.2  # Verify connectivity to DB server
```

### 13.7 Deployment Workflow

The `deploy-production-hetzner.yml` workflow supports selective deployment:

```bash
# Deploy everything (DB + App)
# GitHub Actions -> workflow_dispatch -> deploy_target: "all"

# Deploy only the database server
# GitHub Actions -> workflow_dispatch -> deploy_target: "db-only"

# Deploy only the application server (e.g., after code changes)
# GitHub Actions -> workflow_dispatch -> deploy_target: "app-only"

# Build images without deploying
# GitHub Actions -> workflow_dispatch -> deploy_target: "images-only"
```

### 13.8 CI/CD Pipeline Flow

The CI/CD is split into two separate workflows:

**1. `build-production-images.yml`** - Runs automatically on every push to `main`:

```
 Push to main
       |
 [Detect Changes]  (paths-filter)
       |
   [Run Tests]
       |
 [Build AMD64 Images]  (ubuntu-latest, parallel)
   |         |         |
backend  frontend  frontend-final
   |         |         |
 [Push to GHCR with :latest and :sha tags]
```

**2. `deploy-production-hetzner.yml`** - Manual trigger only (`workflow_dispatch`):

```
 Manual dispatch (choose: all / db-only / app-only)
       |
 [Deploy DB]     [Deploy App]
 (Server 1)      (Server 2)
       |               |
 [Health Checks + Summary]
```

Key design decisions:
- **Images always build on push** - latest images are always available in GHCR
- **Deployment is manual** - prevents accidental production deploys
- **Image tag selection** - deploy workflow accepts a custom `image_tag` (defaults to `latest`)
- **AMD64-only builds** - no ARM64 build step, no self-hosted runner needed
- **Separate deploy phases** - DB and App servers deployed independently
- **Remote DB connection** - App server connects to DB via `DB_HOST` (private IP)

### 13.9 Monitoring and Maintenance

#### Database Backups to Hetzner Object Storage

Backups are automated via the `eeshugerman/postgres-backup-s3` container, which runs alongside PostgreSQL on the DB server. It performs `pg_dump`, compresses the output, and uploads it directly to a dedicated Hetzner Object Storage bucket.

**Schedule:** Daily at 02:00 UTC (configurable via `BACKUP_SCHEDULE` in `.env`)
**Retention:** 30 days in S3, enforced both by the container (`BACKUP_KEEP_DAYS`) and by an S3 lifecycle policy on the bucket
**Bucket:** `maagi-db-backups` (created automatically by Terraform)

```bash
# Manual backup
ssh db-server "cd /opt/maagi-db && docker compose exec backup sh backup.sh"

# Check backup logs
ssh db-server "cd /opt/maagi-db && docker compose logs --tail=20 backup"

# Manual restore from S3 (download first, then restore)
# 1. List backups
aws --endpoint-url=https://fsn1.your-objectstorage.com s3 ls s3://maagi-db-backups/backups/

# 2. Download a backup
aws --endpoint-url=https://fsn1.your-objectstorage.com s3 cp \
  s3://maagi-db-backups/backups/maagi_db_20260306_020000.sql.gz ./restore.sql.gz

# 3. Restore
gunzip -c restore.sql.gz | docker compose exec -T postgres psql -U maagi_user -d maagi_db
```

#### Observability (App Server)

- **Grafana**: `https://<tailscale-hostname>:3001` (via SSH tunnel or Tailscale)
- **Traefik Dashboard**: `https://<tailscale-hostname>/traefik`
- **API Health**: `https://<tailscale-hostname>/api/health`

#### Log Access

```bash
# API logs
ssh app-server "cd /opt/maagi && docker compose logs --tail=100 maagi-api"

# DB logs
ssh db-server "cd /opt/maagi-db && docker compose logs --tail=100 postgres"

# All services
ssh app-server "cd /opt/maagi && docker compose logs --tail=50"
```

### 13.10 Domain-Based Frontend Routing

The production compose supports two routing strategies, configured via environment variables:

#### Strategy 1: Path-Based (Default)

Both frontends share a single domain, differentiated by path:

```
https://app.maagi.com/       -> maagi-ui (v1)
https://app.maagi.com/v2/    -> maagi-ui-final (v2)
https://app.maagi.com/api/   -> MAAGI API
```

`.env` configuration (or leave defaults):
```bash
FRONTEND_ROUTER_RULE=PathPrefix(`/`)
FRONTEND_V2_ROUTER_RULE=PathPrefix(`/v2`)
API_ROUTER_RULE=PathPrefix(`/api`)
TLS_CERT_RESOLVER=tailscale
```

#### Strategy 2: Domain-Based (Recommended for Production)

Each frontend gets its own subdomain, serving at `/`:

```
https://app.maagi.com/       -> maagi-ui (v1)
https://app2.maagi.com/      -> maagi-ui-final (v2)
https://app.maagi.com/api/   -> MAAGI API (shared with v1 domain)
```

`.env` configuration:
```bash
FRONTEND_ROUTER_RULE=Host(`app.maagi.com`)
FRONTEND_V2_ROUTER_RULE=Host(`app2.maagi.com`)
API_ROUTER_RULE=Host(`app.maagi.com`) && PathPrefix(`/api`)
TLS_CERT_RESOLVER=letsencrypt
```

#### TLS Certificate Setup for Custom Domains

When using custom domains instead of Tailscale hostnames, switch from Tailscale cert resolver to Let's Encrypt. Add to your Traefik static config (`traefik.yml`):

```yaml
certificatesResolvers:
  letsencrypt:
    acme:
      email: admin@maagi.com
      storage: /certs/acme.json
      httpChallenge:
        entryPoint: web
```

Ensure both `app.maagi.com` and `app2.maagi.com` DNS A records point to the App server's public IP.

#### Strategy 3: Hybrid (Domain + Path)

Use separate domains but keep `/api` accessible from both:

```bash
FRONTEND_ROUTER_RULE=Host(`app.maagi.com`) && PathPrefix(`/`)
FRONTEND_V2_ROUTER_RULE=Host(`app2.maagi.com`) && PathPrefix(`/`)
API_ROUTER_RULE=(Host(`app.maagi.com`) || Host(`app2.maagi.com`)) && PathPrefix(`/api`)
```

### 13.11 S3 Storage: Hetzner Object Storage

Production uses **Hetzner Object Storage** instead of self-hosted Garage. This eliminates a local container and provides managed, scalable S3-compatible storage.

#### Setup

1. Create an Object Storage bucket in the [Hetzner Cloud Console](https://console.hetzner.cloud)
2. Create S3 credentials (access key + secret key)
3. Configure the following GitHub secrets:

| Secret | Example Value |
|--------|---------------|
| `S3_ACCESS_KEY_ID` | Your Hetzner S3 access key |
| `S3_SECRET_ACCESS_KEY` | Your Hetzner S3 secret key |
| `S3_ENDPOINT` | `https://fsn1.your-objectstorage.com` |
| `S3_REGION` | `fsn1` |

4. Create two buckets: `maagi-documents` and `maagi-files`

#### Differences from Development (Garage)

| Aspect | Development (Garage) | Production (Hetzner S3) |
|--------|---------------------|------------------------|
| **Hosting** | Self-hosted container | Managed service |
| **Endpoint** | `http://garage:3902` | `https://fsn1.your-objectstorage.com` |
| **SSL** | No (internal Docker network) | Yes (always) |
| **Maintenance** | Manual (layout init, key setup) | None (managed) |
| **Cost** | Included in server | Pay-per-use storage |
| **Backups** | Manual | Managed redundancy |

### 13.12 PostgreSQL Version Assessment

#### Current: PostgreSQL 17 (17-alpine)

| Factor | PostgreSQL 17 | PostgreSQL 18 |
|--------|--------------|--------------|
| **Release** | Oct 2024 (mature, 17.9 latest minor) | Feb 2026 (newly released, 18.3 latest) |
| **EOL** | November 2029 | November 2030 |
| **pgvector support** | Full (v0.8.2+) | Full (v0.8.2+) |
| **TimescaleDB support** | Full (official images) | Available (`pg18` Docker tag) |
| **Production stability** | Battle-tested, 5+ minor releases | Newly GA, fewer production deployments |
| **Docker images** | `postgres:17-alpine` (widely used) | `postgres:18-alpine` (available) |

#### Recommendation: Stay on PostgreSQL 17

- **PG 17 is supported until November 2029** - no urgency to upgrade
- **PG 17 has full ecosystem support** for pgvector, TimescaleDB, and all extensions MAAGI needs
- **PG 18 is too new** for production workloads (released Feb 2026) - wait for 2-3 minor releases
- **Upgrade path**: PG 17 -> 18 migration can be done later via `pg_upgrade` or logical replication when PG 18 is more mature (target: Q4 2026)
- **No PG 18 features are required** by MAAGI's current or planned workloads

The `postgres_version` variable in Terraform defaults to `17-alpine` and can be changed when ready.

### 13.13 AI Feature Readiness: Vector Search and Time Series

MAAGI plans to support AI features in the next development round. The PostgreSQL 17 stack is fully compatible with the required extensions.

#### pgvector - Vector Similarity Search

| Aspect | Details |
|--------|---------|
| **Extension** | [pgvector](https://github.com/pgvector/pgvector) v0.8.2 |
| **PG compatibility** | PostgreSQL 13+ (fully supports PG 17) |
| **Index types** | HNSW (recommended for most queries), IVFFlat (lower memory) |
| **Vector dimensions** | Up to 16,000 dimensions |
| **Distance functions** | L2, inner product, cosine, L1, Hamming, Jaccard |
| **Docker image** | `pgvector/pgvector:pg17` (drop-in replacement for `postgres:17`) |

**Use cases for MAAGI:**
- Property similarity search (embeddings from descriptions, features, photos)
- Semantic search across documents (leases, contracts, maintenance reports)
- Tenant/owner profile matching
- AI-powered property recommendations

**Integration approach:**
```sql
-- Enable extension
CREATE EXTENSION IF NOT EXISTS vector;

-- Add embedding column to properties
ALTER TABLE property_management.properties
ADD COLUMN embedding vector(1536);  -- OpenAI ada-002 dimension

-- Create HNSW index for fast similarity search
CREATE INDEX ON property_management.properties
USING hnsw (embedding vector_cosine_ops);
```

#### TimescaleDB - Time Series Data

| Aspect | Details |
|--------|---------|
| **Extension** | [TimescaleDB](https://github.com/timescale/timescaledb) |
| **PG compatibility** | PG 14-18 (official `pg17` and `pg18` Docker images) |
| **Docker image** | `timescale/timescaledb:latest-pg17` |
| **License** | Apache 2.0 (community) / Timescale License (enterprise features) |

**Use cases for MAAGI:**
- Financial time series (rent payments, commission tracking, revenue trends)
- Property value history and market analysis
- Maintenance request patterns and prediction
- Occupancy rate tracking over time
- IoT sensor data (smart building integration)

**Integration approach:**
```sql
-- Enable extension
CREATE EXTENSION IF NOT EXISTS timescaledb;

-- Convert existing tables to hypertables
SELECT create_hypertable('financial_management.payments', 'payment_date');

-- Continuous aggregates for dashboards
CREATE MATERIALIZED VIEW monthly_revenue
WITH (timescaledb.continuous) AS
SELECT time_bucket('1 month', payment_date) AS month,
       tenant_id, SUM(amount) AS total_revenue
FROM financial_management.payments
GROUP BY month, tenant_id;
```

#### Docker Image Strategy for AI Features

When AI features are ready, update the DB server's PostgreSQL image:

| Option | Image | Includes |
|--------|-------|----------|
| **pgvector only** | `pgvector/pgvector:pg17` | PostgreSQL 17 + pgvector |
| **TimescaleDB only** | `timescale/timescaledb:latest-pg17` | PostgreSQL 17 + TimescaleDB |
| **Both** | Custom Dockerfile based on TimescaleDB + pgvector installed | PostgreSQL 17 + both extensions |

A custom Dockerfile combining both is straightforward:

```dockerfile
FROM timescale/timescaledb:latest-pg17
RUN apt-get update && apt-get install -y postgresql-17-pgvector && rm -rf /var/lib/apt/lists/*
```

The Terraform `postgres_version` variable can be updated to reference this custom image when the AI features are implemented.

#### Recommended Rollout Plan

| Phase | Timeline | Scope |
|-------|----------|-------|
| **Phase 1** (current) | v1.0.x | PostgreSQL 17 vanilla - stable production baseline |
| **Phase 2** | v1.1.x | Add pgvector extension for property similarity search |
| **Phase 3** | v1.2.x | Add TimescaleDB for financial time series and analytics |
| **Phase 4** | v1.3.x+ | AI-powered features (embeddings pipeline, semantic search, predictions) |

---

## 14. Security & Infrastructure Hardening (v1.0.3)

### Vault Dynamic Database Credentials (Phase 5.1-5.6)

Short-lived PostgreSQL credentials issued by Vault's database secrets engine, replacing static passwords for the API application pool.

| Component | Details |
|-----------|---------|
| **Feature flag** | `USE_VAULT_DYNAMIC_DB=true` |
| **Vault path** | `database/creds/maagi-app-dynamic` |
| **Credential TTL** | 1 hour (renewed at 2/3 TTL by background goroutine) |
| **Connection pool** | Custom `dynamicDSNConnector` builds fresh DSN per-connection |
| **Fallback** | Static credentials when flag is disabled |
| **Backup creds** | Vault Agent renders `backup-dynamic-creds.env` for backup containers |

**Production deployment (2026-03-13):**
- Vault database engine configured with `DB_NAME=maagi_db`, `DB_SUPERUSER=maagi_user`, `DB_HOST=10.0.1.2`
- Dynamic roles created: `maagi-app-dynamic` (API), `maagi-backup-dynamic` (backup)
- End-to-end verified: Vault issues credentials, dynamic user connects, `SET ROLE app_user` works

**Issues fixed during deployment:**
- `agent.hcl` permissions changed from `0640` to `0644` (Vault Agent runs as root, backup container reads as non-root)
- Added `USE_VAULT_DYNAMIC_DB=true` to deploy workflow `.env` template (flag was lost on redeploy)
- Log redaction: truncated dynamic username to 12 chars, removed lease ID from log output to prevent credential leakage

### GitHub Actions OIDC Secrets Cleanup (Phase 6.6.1)

Removed 5 static GitHub Actions secrets now read from Vault via OIDC token exchange:

| Secret Removed | Replacement |
|----------------|-------------|
| `DB_VPS_USER` | Vault KV `secret/maagi/deployment/servers` |
| `DB_VPS_HOST` | Vault KV `secret/maagi/deployment/servers` |
| `DB_VPS_PRIVATE_IP` | Vault KV `secret/maagi/deployment/servers` |
| `APP_VPS_USER` | Vault KV `secret/maagi/deployment/servers` |
| `APP_VPS_PRIVATE_IP` | Vault KV `secret/maagi/deployment/servers` |

`APP_VPS_HOST` retained as GitHub secret (chicken-and-egg: needed as Vault OIDC target before Vault is reachable).

### Frontend i18n Fixes

#### French Translation: "Propriete" to "Bien" (Masculine Gender Agreement)

Comprehensive replacement of "Propriete/Proprietes" with "Bien/Biens" across all French translation files, with proper masculine gender agreement:
- "Creer une Nouvelle Propriete" to "Creer un Nouveau Bien"
- "la Propriete" to "le Bien", "de la Propriete" to "du Bien"
- Preserved legal terms: "Acte de Propriete" (deed), "Proprietaire" (owner), "Copropriete" (co-ownership)
- ~25 files updated across `fr.json`, `fr/*.json` enhanced locale files, E2E tests, and `fieldMapping.ts`

#### Sidebar Navigation Renames

| Before | After | Scope |
|--------|-------|-------|
| "Property Owners" | "Owners" | EN translations, route titles, navigation components, test mocks |
| "Prospects & Screening" | "Prospects" | EN + FR translations, sidebar components |

### Files Modified (v1.0.3)

| Category | Files |
|----------|-------|
| **Vault/Security** | `internal/shared/config/vault_dynamic_db.go`, `internal/shared/config/config.go`, `configs/vault/agent/agent.hcl`, `.github/workflows/deploy-production-hetzner.yml` |
| **French i18n** | `src/locales/fr.json`, `src/locales/enhanced/fr/{navigation,errors,communication,success,sales,wizard,dashboard,actions,property}.json` |
| **English i18n** | `src/locales/en.json`, `src/locales/enhanced/en/{navigation,property,dashboard,import}.json` |
| **Components** | `SimpleEnhancedNavigation.vue`, `StableEnhancedNavigation.vue` |
| **Router** | `src/router/index.ts` |
| **Utils** | `src/utils/fieldMapping.ts` |
| **Tests** | 8 E2E test files (selector updates), `NewFinalSidebar.test.ts` |

---

*Document generated: February 2026*
*Last updated: March 15, 2026*
*MAAGI Platform - v1.0.3 Release*
