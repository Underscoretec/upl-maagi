# User Authentication Implementation

## Overview

This folder contains implementation documentation for the MAAGI authentication system enhancements, focusing on the Unified Auth UX initiative.

## Documents

| Document | Purpose |
|----------|---------|
| [UNIFIED_AUTH_UX_IMPLEMENTATION_PLAN.md](./UNIFIED_AUTH_UX_IMPLEMENTATION_PLAN.md) | Detailed implementation plan with API specs, code examples, and task breakdown |
| [UNIFIED_AUTH_UX_PROGRESS.md](./UNIFIED_AUTH_UX_PROGRESS.md) | Progress tracking with task status and acceptance criteria |

## Related Documents

| Document | Location |
|----------|----------|
| UX Design | [docs/design/auth-ux.md](../../../design/auth-ux.md) |
| Assessment | [docs/proposals/user/auth/UNIFIED_AUTH_UX_ASSESSMENT.md](../../../proposals/user/auth/UNIFIED_AUTH_UX_ASSESSMENT.md) |
| API Guidelines | [CLAUDE-API-GUIDELINES.md](../../../../CLAUDE-API-GUIDELINES.md) |
| Passwordless Architecture | [docs/proposals/agency-onboarding/15-PASSWORDLESS_AUTH_ARCHITECTURE.md](../../../proposals/agency-onboarding/15-PASSWORDLESS_AUTH_ARCHITECTURE.md) |

## Current Auth Features

### Implemented

| Feature | Status | Documentation |
|---------|--------|---------------|
| Email + Password | Production | Standard login |
| Magic Links | Production | Passwordless email |
| Passkeys (WebAuthn) | Production | FIDO2 authentication |

### Planned

| Feature | Status | Target |
|---------|--------|--------|
| SMS OTP | Planned | Phase 2 |
| Method Discovery | Planned | Phase 1 |
| Unified Login UI | Planned | Phase 3 |

## Quick Links

### Backend Implementation

- Auth Routes: `internal/modules/auth/interfaces/http/routes.go`
- Auth Handlers: `internal/modules/auth/interfaces/http/handlers/`
- Auth Services: `internal/modules/auth/application/services/`
- Auth Domain: `internal/modules/auth/domain/`

### Frontend Implementation

- Auth Services: `frontend/maagi-ui/src/services/authApi.ts`
- Magic Link Service: `frontend/maagi-ui/src/services/magicLink.service.ts`
- Passkey Service: `frontend/maagi-ui/src/services/passkey.service.ts`
- Auth Store: `frontend/maagi-ui/src/stores/auth.ts`

## API Endpoints

### Current Endpoints

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/api/v1/auth/login` | POST | Email + password login |
| `/api/v1/auth/register` | POST | User registration |
| `/api/v1/auth/logout` | POST | Session logout |
| `/api/v1/auth/refresh` | POST | Token refresh |
| `/api/v1/auth/magic-link/request` | POST | Request magic link |
| `/api/v1/auth/magic-link/verify` | POST | Verify magic link |
| `/api/v1/auth/passkey/register/begin` | POST | Begin passkey registration |
| `/api/v1/auth/passkey/register/finish` | POST | Complete registration |
| `/api/v1/auth/passkey/login/begin` | POST | Begin passkey login |
| `/api/v1/auth/passkey/login/finish` | POST | Complete login |

### Planned Endpoints

| Endpoint | Method | Purpose | Phase |
|----------|--------|---------|-------|
| `/api/v1/auth/discover` | POST | Discover auth methods | 1 |
| `/api/v1/auth/phone/request-otp` | POST | Request SMS OTP | 2 |
| `/api/v1/auth/phone/verify-otp` | POST | Verify OTP | 2 |

---

*Last Updated: 2026-01-24*
