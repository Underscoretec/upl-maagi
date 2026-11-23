# User Module API Review

**Document Version:** 1.0
**Last Updated:** 2025-11-27
**Module Location:** `internal/modules/user/` and `internal/modules/auth/`

This document provides a comprehensive review of all implemented HTTP endpoints in the User module (including auth-related user endpoints).

---

## Summary

| Category | Endpoint Count |
|----------|---------------|
| Authentication | 24 |
| User Management | 4 |
| Role Management | 6 |
| Role Assignments | 3 |
| User Permissions | 1 |
| Team Invitations | 6 |
| User Preferences | 18 |
| User Communications | 15 |
| User Activities | 15 |
| Onboarding Progress | 8 |
| **Total** | **100** |

---

## 1. Authentication Endpoints

**File:** `internal/modules/auth/interfaces/http/routes.go`
**Handler Files:** `auth_handler.go`, `magic_link_handler.go`, `passkey_handler.go`, `tenant_switching_handler.go`

### 1.1 Core Authentication (Public)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| POST | `/api/v1/auth/login` | `AuthHandler.Login` | User login with email/password |
| POST | `/api/v1/auth/register` | `AuthHandler.Register` | New user registration |
| POST | `/api/v1/auth/refresh` | `AuthHandler.RefreshToken` | Refresh JWT access token |
| POST | `/api/v1/auth/logout` | `AuthHandler.Logout` | User logout |
| POST | `/api/v1/auth/activate` | `AuthHandler.ActivateUser` | Activate user account with code |
| POST | `/api/v1/auth/resend-activation` | `AuthHandler.ResendActivationCode` | Resend activation code |

### 1.2 Magic Link Authentication (Passwordless, Public)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| POST | `/api/v1/auth/magic-link/request` | `MagicLinkHandler.RequestMagicLink` | Request magic link for login |
| POST | `/api/v1/auth/magic-link/verify` | `MagicLinkHandler.VerifyMagicLink` | Verify magic link token |
| POST | `/api/v1/auth/magic-link/complete-signup` | `MagicLinkHandler.CompleteSignup` | Complete signup via magic link |
| GET | `/api/v1/auth/wizard-status/:correlation_id` | `MagicLinkHandler.GetWizardStatus` | Polling fallback for async signup |
| GET | `/api/v1/auth/wizard-status/:correlation_id/stream` | `MagicLinkHandler.StreamWizardStatus` | SSE stream for real-time updates |

### 1.3 Passkey/WebAuthn Authentication (Public)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| POST | `/api/v1/auth/passkey/register/begin` | `PasskeyHandler.BeginRegistration` | Begin passkey registration |
| POST | `/api/v1/auth/passkey/register/finish` | `PasskeyHandler.FinishRegistration` | Finish passkey registration |
| POST | `/api/v1/auth/passkey/login/begin` | `PasskeyHandler.BeginLogin` | Begin passkey login |
| POST | `/api/v1/auth/passkey/login/finish` | `PasskeyHandler.FinishLogin` | Finish passkey login |

### 1.4 Passkey/WebAuthn Authentication (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| POST | `/api/v1/auth/passkey/register/authenticated/begin` | `PasskeyHandler.BeginAuthenticatedRegistration` | Begin adding passkey to existing account |
| POST | `/api/v1/auth/passkey/register/authenticated/finish` | `PasskeyHandler.FinishAuthenticatedRegistration` | Finish adding passkey to existing account |
| GET | `/api/v1/auth/passkey/credentials` | `PasskeyHandler.GetCredentials` | List user's passkey credentials |
| DELETE | `/api/v1/auth/passkey/credentials/:id` | `PasskeyHandler.DeleteCredential` | Delete a passkey credential |
| PUT | `/api/v1/auth/passkey/credentials/:id` | `PasskeyHandler.RenameCredential` | Rename a passkey credential |

### 1.5 Tenant Switching (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| POST | `/api/v1/auth/switch-tenant` | `TenantSwitchingHandler.SwitchTenant` | Switch to a different tenant |
| GET | `/api/v1/auth/available-tenants` | `TenantSwitchingHandler.GetAvailableTenants` | List available tenants for user |

### 1.6 User Profile (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| GET | `/api/v1/users/profile` | `AuthHandler.GetProfile` | Get current user's profile |
| PUT | `/api/v1/users/profile` | `AuthHandler.UpdateProfile` | Update current user's profile |

---

## 2. User Management Endpoints

**File:** `cmd/api/bootstrap/modules/user.go`
**Handler File:** `internal/modules/user/interfaces/http/handlers/user_handler.go`

### 2.1 User CRUD (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| GET | `/api/v1/users` | `UserHandler.ListUsers` | List users with pagination (tenant-scoped) |
| GET | `/api/v1/users/me` | Inline handler | Get current user (backward compatibility) |
| GET | `/api/v1/users/:id` | `UserHandler.GetUser` | Get user by ID |
| GET | `/api/v1/users/:id/permissions` | `RoleHandler.GetUserEffectivePermissions` | Get user's effective permissions |

**Security Notes:**
- System administrators (tenant `00000000-0000-0000-0000-000000000001`) have cross-tenant access
- Regular users can only view users within their own tenant

---

## 3. Role Management Endpoints

**File:** `cmd/api/bootstrap/modules/user.go`
**Handler File:** `internal/modules/user/interfaces/http/handlers/role_handler.go`

### 3.1 Role CRUD (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| POST | `/api/v1/roles` | `RoleHandler.CreateRole` | Create a new role |
| GET | `/api/v1/roles` | `RoleHandler.ListRoles` | List roles (filtered by permissions) |
| GET | `/api/v1/roles/:id` | `RoleHandler.GetRole` | Get role by ID |
| PUT | `/api/v1/roles/:id` | `RoleHandler.UpdateRole` | Update role |
| DELETE | `/api/v1/roles/:id` | `RoleHandler.DeleteRole` | Delete role |
| GET | `/api/v1/roles/hierarchy` | `RoleHandler.GetRoleHierarchy` | Get role hierarchy |

**Query Parameters for GET `/api/v1/roles`:**
- `category`: Filter by role category (e.g., `agency`, `system`)

**Notes:**
- System roles are only visible to system administrators
- Users can only see roles at or below their organization level

---

## 4. Role Assignment Endpoints

**File:** `cmd/api/bootstrap/modules/user.go`
**Handler File:** `internal/modules/user/interfaces/http/handlers/role_handler.go`

### 4.1 Role Assignments (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| POST | `/api/v1/role-assignments` | `RoleHandler.AssignRole` | Assign role to user |
| POST | `/api/v1/role-assignments/bulk` | `RoleHandler.BulkAssignRoles` | Bulk assign roles |
| DELETE | `/api/v1/role-assignments/users/:user_id/roles/:role_id` | `RoleHandler.RemoveRole` | Remove role from user |

---

## 5. Team Invitation Endpoints

**File:** `cmd/api/bootstrap/modules/user.go`
**Handler File:** `internal/modules/user/interfaces/http/handlers/team_invitation_handler.go`

### 5.1 Invitation Management (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| POST | `/api/v1/users/invitations/bulk` | `TeamInvitationHandler.CreateBulkInvitations` | Create bulk team invitations |
| GET | `/api/v1/users/invitations` | `TeamInvitationHandler.ListInvitations` | List invitations |
| DELETE | `/api/v1/users/invitations/:id` | `TeamInvitationHandler.RevokeInvitation` | Revoke invitation |
| POST | `/api/v1/users/invitations/:id/resend` | `TeamInvitationHandler.ResendInvitation` | Resend invitation email |

**Query Parameters for GET `/api/v1/users/invitations`:**
- `status`: Filter by invitation status
- `email`: Filter by email address
- `role`: Filter by role
- `limit`: Pagination limit (default: 10)
- `offset`: Pagination offset (default: 0)

### 5.2 Public Invitation Endpoints

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| GET | `/api/v1/invitations/validate` | `TeamInvitationHandler.ValidateInvitation` | Validate invitation token |
| POST | `/api/v1/invitations/accept` | `TeamInvitationHandler.AcceptInvitation` | Accept invitation and create account |

**Query Parameters for GET `/api/v1/invitations/validate`:**
- `token`: Invitation token (required)

---

## 6. User Preferences Endpoints

**File:** `internal/modules/user/presentation/routes/user_routes.go`
**Handler File:** `internal/modules/user/presentation/handlers/user_preferences_handler.go`

### 6.1 User Preferences (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| GET | `/api/v1/users/:id/preferences` | `UserPreferencesHandler.GetPreferences` | Get user preferences |
| PUT | `/api/v1/users/:id/preferences/ui` | `UserPreferencesHandler.UpdateUIPreferences` | Update UI preferences |
| PUT | `/api/v1/users/:id/preferences/notifications` | `UserPreferencesHandler.UpdateNotificationPreferences` | Update notification preferences |
| PUT | `/api/v1/users/:id/preferences/working-hours` | `UserPreferencesHandler.UpdateWorkingHours` | Update working hours |
| POST | `/api/v1/users/:id/preferences/saved-searches` | `UserPreferencesHandler.AddSavedSearch` | Add saved search |
| DELETE | `/api/v1/users/:id/preferences/saved-searches/:searchId` | `UserPreferencesHandler.RemoveSavedSearch` | Remove saved search |
| POST | `/api/v1/users/:id/preferences/saved-searches/:searchId/use` | `UserPreferencesHandler.UseSavedSearch` | Mark saved search as used |
| POST | `/api/v1/users/:id/preferences/recent-searches` | `UserPreferencesHandler.AddRecentSearch` | Add recent search |
| PUT | `/api/v1/users/:id/preferences/dashboard-layout` | `UserPreferencesHandler.UpdateDashboardLayout` | Update dashboard layout |
| POST | `/api/v1/users/:id/preferences/favorite-reports` | `UserPreferencesHandler.AddFavoriteReport` | Add favorite report |
| DELETE | `/api/v1/users/:id/preferences/favorite-reports/:reportId` | `UserPreferencesHandler.RemoveFavoriteReport` | Remove favorite report |
| GET | `/api/v1/users/:id/working-status` | `UserPreferencesHandler.IsUserWorkingNow` | Check if user is currently working |
| POST | `/api/v1/users/:id/preferences/reset` | `UserPreferencesHandler.ResetToDefaults` | Reset preferences to defaults |

### 6.2 Bulk Preferences Operations (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| GET | `/api/v1/users/preferences/theme/:theme` | `UserPreferencesHandler.GetUsersByTheme` | Get users by theme preference |
| GET | `/api/v1/users/preferences/language/:language` | `UserPreferencesHandler.GetUsersByLanguage` | Get users by language preference |
| PUT | `/api/v1/users/preferences/notifications/bulk` | `UserPreferencesHandler.BulkUpdateNotifications` | Bulk update notification preferences |

---

## 7. User Communications Endpoints

**File:** `internal/modules/user/presentation/routes/user_routes.go`
**Handler File:** `internal/modules/user/presentation/handlers/user_communication_handler.go`

### 7.1 User Communications (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| POST | `/api/v1/users/:id/communications` | `UserCommunicationHandler.TrackCommunication` | Track a communication |
| GET | `/api/v1/users/:id/communications` | `UserCommunicationHandler.GetUserCommunications` | Get user's communications |
| GET | `/api/v1/users/:id/communications/stats` | `UserCommunicationHandler.GetCommunicationStatistics` | Get communication statistics |

### 7.2 Communication Status Updates (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| PUT | `/api/v1/communications/:id/sent` | `UserCommunicationHandler.MarkAsSent` | Mark communication as sent |
| PUT | `/api/v1/communications/:id/delivered` | `UserCommunicationHandler.MarkAsDelivered` | Mark as delivered |
| PUT | `/api/v1/communications/:id/read` | `UserCommunicationHandler.MarkAsRead` | Mark as read |
| PUT | `/api/v1/communications/:id/clicked` | `UserCommunicationHandler.MarkAsClicked` | Mark as clicked |
| PUT | `/api/v1/communications/:id/failed` | `UserCommunicationHandler.MarkAsFailed` | Mark as failed |
| PUT | `/api/v1/communications/:id/bounced` | `UserCommunicationHandler.MarkAsBounced` | Mark as bounced |

### 7.3 Communication Management (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| POST | `/api/v1/communications/:id/retry` | `UserCommunicationHandler.ScheduleRetry` | Schedule retry for failed communication |
| POST | `/api/v1/communications/:id/attachments` | `UserCommunicationHandler.AddAttachment` | Add attachment to communication |
| DELETE | `/api/v1/communications/:id/attachments/:attachmentId` | `UserCommunicationHandler.RemoveAttachment` | Remove attachment |
| POST | `/api/v1/communications/:id/tags` | `UserCommunicationHandler.AddTag` | Add tag to communication |
| DELETE | `/api/v1/communications/:id/tags/:tag` | `UserCommunicationHandler.RemoveTag` | Remove tag |
| GET | `/api/v1/communications/:id/metrics` | `UserCommunicationHandler.GetDeliveryMetrics` | Get delivery metrics |

---

## 8. User Activities Endpoints

**File:** `internal/modules/user/presentation/routes/user_routes.go`
**Handler File:** `internal/modules/user/presentation/handlers/user_activity_handler.go`

### 8.1 User Activities (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| POST | `/api/v1/users/:id/activities` | `UserActivityHandler.TrackActivity` | Track user activity |
| GET | `/api/v1/users/:id/activities` | `UserActivityHandler.GetUserActivities` | Get user's activities |
| GET | `/api/v1/users/:id/activities/analytics` | `UserActivityHandler.GetUserAnalytics` | Get user analytics |
| POST | `/api/v1/users/:id/activities/detect-suspicious` | `UserActivityHandler.DetectSuspiciousActivity` | Detect suspicious activity |

### 8.2 Global Activity Endpoints (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| GET | `/api/v1/activities` | `UserActivityHandler.GetActivitiesByFilters` | Get activities with filters |
| GET | `/api/v1/activities/high-risk` | `UserActivityHandler.GetHighRiskActivities` | Get high-risk activities |
| GET | `/api/v1/activities/suspicious` | `UserActivityHandler.GetSuspiciousActivities` | Get suspicious activities |
| GET | `/api/v1/activities/search` | `UserActivityHandler.SearchActivities` | Search activities |
| PUT | `/api/v1/activities/:id/complete` | `UserActivityHandler.CompleteActivity` | Mark activity complete |
| PUT | `/api/v1/activities/:id/fail` | `UserActivityHandler.FailActivity` | Mark activity failed |
| POST | `/api/v1/activities/:id/security-flags` | `UserActivityHandler.AddSecurityFlag` | Add security flag |

### 8.3 Audit and Compliance (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| GET | `/api/v1/activities/audit/:resourceType/:resourceId` | `UserActivityHandler.GetAuditTrail` | Get audit trail for resource |
| GET | `/api/v1/activities/compliance-report` | `UserActivityHandler.GenerateComplianceReport` | Generate compliance report |
| GET | `/api/v1/activities/analytics/security` | `UserActivityHandler.GetSecurityAnalytics` | Get security analytics |
| GET | `/api/v1/activities/analytics/performance` | `UserActivityHandler.GetPerformanceMetrics` | Get performance metrics |

---

## 9. Onboarding Progress Endpoints

**File:** `internal/modules/user/presentation/routes/user_routes.go`
**Handler File:** `internal/modules/user/presentation/handlers/onboarding_progress_handler.go`

### 9.1 User Onboarding (Protected)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| GET | `/api/v1/users/me/onboarding-progress` | `OnboardingProgressHandler.GetOnboardingProgress` | Get user's onboarding progress |
| POST | `/api/v1/users/me/onboarding-progress` | `OnboardingProgressHandler.InitializeOnboarding` | Initialize onboarding |
| PATCH | `/api/v1/users/me/onboarding-progress/step` | `OnboardingProgressHandler.UpdateCurrentStep` | Update current step |
| POST | `/api/v1/users/me/onboarding-progress/milestones/:milestone` | `OnboardingProgressHandler.MarkMilestoneComplete` | Mark milestone complete |
| PATCH | `/api/v1/users/me/onboarding-progress/milestones` | `OnboardingProgressHandler.UpdateMilestones` | Bulk update milestones |
| POST | `/api/v1/users/me/onboarding-progress/dismiss` | `OnboardingProgressHandler.DismissOnboarding` | Dismiss onboarding |
| POST | `/api/v1/users/me/onboarding-progress/complete` | `OnboardingProgressHandler.CompleteOnboarding` | Complete onboarding |

### 9.2 Tenant Onboarding Statistics (Protected - Admin)

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| GET | `/api/v1/tenants/current/onboarding-stats` | `OnboardingProgressHandler.GetCompletionStats` | Get tenant-wide onboarding statistics |

---

## Security Model

### Authentication

- **JWT Bearer Token**: Most endpoints require `Authorization: Bearer <token>` header
- **Middleware**: `authMiddleware.RequireAuth()` protects all authenticated endpoints
- **Audit Middleware**: Applied to auth routes for security logging

### Multi-Tenancy

- **Tenant Isolation**: All data is scoped to tenant context extracted from JWT
- **System Tenant**: `00000000-0000-0000-0000-000000000001` has cross-tenant access
- **Cross-Tenant Access**: System administrators can view all users/roles across tenants

### Role-Based Access Control

- **Role Visibility**: Users see roles at or below their organization level
- **System Roles**: Only visible to system administrators
- **Permission Inheritance**: Roles inherit permissions from parent roles in hierarchy

---

## Response Format

All endpoints use the standard MAAGI response wrapper:

### Success Response
```json
{
  "success": true,
  "message": "Operation completed successfully",
  "data": { ... }
}
```

### Error Response
```json
{
  "success": false,
  "error": "error_code",
  "message": "Human-readable error message"
}
```

### Paginated Response
```json
{
  "success": true,
  "message": "Data retrieved successfully",
  "data": {
    "data": [...],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 100,
      "total_pages": 5
    }
  }
}
```

---

## File References

| Component | File Path |
|-----------|-----------|
| Auth Routes | `internal/modules/auth/interfaces/http/routes.go` |
| Auth Handlers | `internal/modules/auth/interfaces/http/handlers/*.go` |
| User Module Bootstrap | `cmd/api/bootstrap/modules/user.go` |
| User Handler | `internal/modules/user/interfaces/http/handlers/user_handler.go` |
| Role Handler | `internal/modules/user/interfaces/http/handlers/role_handler.go` |
| Team Invitation Handler | `internal/modules/user/interfaces/http/handlers/team_invitation_handler.go` |
| User Routes (Presentation) | `internal/modules/user/presentation/routes/user_routes.go` |
| User Preferences Handler | `internal/modules/user/presentation/handlers/user_preferences_handler.go` |
| User Communication Handler | `internal/modules/user/presentation/handlers/user_communication_handler.go` |
| User Activity Handler | `internal/modules/user/presentation/handlers/user_activity_handler.go` |
| Onboarding Progress Handler | `internal/modules/user/presentation/handlers/onboarding_progress_handler.go` |
