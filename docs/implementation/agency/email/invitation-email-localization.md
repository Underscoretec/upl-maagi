# Invitation Email Localization

## Problem Statement

MAAGI sends invitation emails across three distinct flows: **team invitations**, **owner portal invitations**, and **renter portal invitations**. Each flow must deliver the email in the correct language for the recipient. However, at invitation time the recipient typically does not have a user account yet, making it impossible to derive their preferred language from a user profile.

Prior to this implementation, the system attempted to look up the recipient by email in the user database. For new invitations (the vast majority of cases), this lookup returned nothing and the system silently defaulted to English regardless of the inviting agency's language or the inviter's explicit choice.

### Core Tension: User Language vs. Tenant Language

A property management agency operating in Quebec will have French as its primary language (`tenant.localization.primary_language = "fr"`). However, an individual team member or property owner may prefer English. These are distinct concerns:

- **Tenant primary language** represents the agency's operating language and is the best default for outbound communication when no other signal exists.
- **User preferred language** is set per-user and governs the UI and emails once the user has an account.
- **Invitation-time locale** is an explicit choice made by the inviter at the moment of sending, which should take highest priority.

The system must respect all three, in the correct order of precedence.

## Language Resolution Priority

All invitation email paths now follow a single resolution chain:

```
1. Explicit locale (set by inviter in the UI)        -- highest priority
2. Existing user's PreferredLanguage (DB lookup)      -- for re-inviting known users
3. Tenant's PrimaryLanguage (from organization)       -- agency-level default
4. "en" (hardcoded fallback)                          -- lowest priority
```

This means:
- A French agency inviting a team member **without** selecting a language sends the email in French (tenant fallback).
- A French agency inviting a team member **with** English explicitly selected sends the email in English (explicit locale wins).
- Resending an invitation to an existing user who has set their preference to French sends in French (user preference).

## Architecture

### Interfaces

Two small interfaces decouple the locale resolution from module boundaries:

```go
// In team_invitation_service.go and invitation_email_handler.go
type TenantLanguageLookup interface {
    GetPrimaryLanguage(ctx context.Context, tenantID domain.ID) (string, error)
}
```

This avoids importing the tenant module into the user module directly.

### Adapter

```
cmd/api/bootstrap/modules/tenant_language_adapter.go
```

Implements `TenantLanguageLookup` by wrapping `TenantRepository.FindByID()` and extracting `tenant.Localization.PrimaryLanguage`. Created in the bootstrap layer where cross-module wiring is expected.

### Wiring Points

The adapter is injected in two places:

1. **`cmd/api/main.go`** -- into `TeamInvitationService` for direct email paths (fallback send, resend).
2. **`cmd/api/bootstrap/modules/user.go`** -- into `InvitationEmailHandler` for event-driven email paths.

## Flow-by-Flow Coverage

### 1. Team Invitations

| Path | Locale Source | Status |
|------|--------------|--------|
| Create (event-driven) | `invitation.Locale` from UI, then tenant fallback in event handler | Implemented |
| Create (direct fallback) | `invitation.Locale` from UI, then `resolveLocale()` in service | Implemented |
| Resend | `invitation.Locale` from DB, then `resolveLocale()` in service | Implemented |

**Key files:**
- `internal/modules/user/domain/team_invitation.go` -- `Locale` field on entity
- `internal/modules/user/domain/team_invitation_events.go` -- `Locale` field on event + payload
- `internal/modules/user/application/services/team_invitation_service.go` -- `resolveLocale()` helper
- `internal/modules/user/infrastructure/events/invitation_email_handler.go` -- tenant fallback in handler
- `internal/modules/user/infrastructure/email/team_invitation_email_service.go` -- accepts locale param
- `internal/modules/user/interfaces/http/handlers/team_invitation_handler.go` -- reads `locale` from request

**Database migration:**
- `internal/infrastructure/database/migrations/20260309000001_add_locale_to_team_invitations.sql`

**Frontend:**
- `frontend/maagi-ui/src/components/team/TeamInvitationModal.vue` -- locale selector in Step 2
- `frontend/maagi-ui/src/types/teamInvitation.ts` -- `locale` on `CreateInvitationData`

### 2. Owner Portal Invitations

Owner invitations flow through `OwnerInvitationAdapter` -> `TeamInvitationService.CreateInvitation()`, which means they use the same event-driven email path as team invitations.

| Path | Locale Source | Status |
|------|--------------|--------|
| Create (via adapter) | Tenant fallback (no explicit locale set) | Implemented via event handler tenant lookup |
| Resend | Same as team resend | Implemented |

The `CreateOwnerInvitationRequest` does not carry a locale field. The owner module does not track language preferences. The tenant's primary language is used automatically through the event handler's `TenantLanguageLookup`.

**Gap:** No UI exists for selecting locale when inviting an owner. This is acceptable because owner invitations are typically sent by the agency, and the tenant language is the correct default. If needed in the future, add a `Locale` field to `CreateOwnerInvitationRequest` and populate it in `OwnerInvitationAdapter`.

### 3. Renter Portal Invitations

Renter invitations use a completely separate flow with their own `RenterInvitationEmailService` interface.

| Path | Locale Source | Status |
|------|--------------|--------|
| Send invitation | None | **Not implemented** -- no email service implementation exists |
| Resend invitation | None | **Not implemented** -- delegates to SendInvitation |

**Gap:** The `RenterInvitationEmailService` interface does not accept a locale parameter:

```go
type RenterInvitationEmailService interface {
    SendRenterInvitationEmail(ctx context.Context, email, invitationURL, renterName, agencyName string) error
}
```

There is no concrete implementation of this interface. When implemented, it should:
1. Add a `locale string` parameter to the interface.
2. Follow the same resolution chain (explicit locale -> tenant primary language -> "en").
3. The `DefaultRenterInvitationService` has access to `renter.TenantID` and can resolve tenant language.

The renter entity (`rental/domain/renter.go`) does not have a `PreferredLanguage` field. If renter-specific language preferences are needed, this field should be added to the renter profile.

## Email Templates

Two localized templates exist for team/owner invitation emails:

| Template ID | Language | Location |
|------------|----------|----------|
| `team_invitation_en` | English | `internal/modules/notifications/infrastructure/email/email_service.go` (lines 719-790) |
| `team_invitation_fr` | French | `internal/modules/notifications/infrastructure/email/email_service.go` (lines 792-863) |

The `SendLocalizedTemplatedEmail` method selects the template by appending `_en` or `_fr` to the base ID. If the requested language template is not found, it falls back to English.

No renter-specific invitation email templates exist yet.

## Remaining Gaps and Future Work

### High Priority

1. **Renter invitation email implementation** -- The `RenterInvitationEmailService` interface has no concrete implementation. When built:
   - Add `locale` parameter to the interface
   - Create `renter_invitation_en` and `renter_invitation_fr` templates
   - Use `TenantLanguageLookup` for locale resolution

2. **Tenant name in invitation emails** -- The team invitation currently hardcodes `"Your Organization"` as the agency name (see `team_invitation_service.go` around the event creation). This should be resolved from the tenant record to show the actual agency name.

### Medium Priority

3. **Locale propagation on invitation acceptance** -- When a user accepts an invitation, their `PreferredLanguage` is set from `invitation.Locale` (see `AcceptInvitation` in `team_invitation_service.go`). If the invitation had no explicit locale (e.g., owner invitations), the user's language defaults to `"en"` regardless of the tenant language. Consider setting it from the tenant's primary language instead.

4. **Owner invitation locale UI** -- No UI exists for selecting a preferred language when inviting property owners. The tenant default is used, which is usually correct, but a locale selector could be added to the owner invitation flow if agencies commonly invite owners who speak a different language.

5. **Welcome/activation emails for self-registration** -- The self-registration flow in `self_registration_service.go` already handles locale via `PreferredLanguage` on the registration request. This is working correctly and is not affected by the changes documented here.

### Low Priority

6. **Additional language support** -- Only English and French templates exist. Adding new languages requires:
   - New email templates (`team_invitation_{lang}`)
   - Updated `getLocalizedSubject()` in the email service
   - Frontend locale selector options
   - Validation that the locale value is supported

7. **Renter entity language field** -- The renter profile does not store a preferred language. If renters need personalized email language (distinct from their tenant's language), add a `PreferredLanguage` field to `rental/domain/renter.go` and a corresponding migration.

## Testing

The existing test suite in `team_invitation_email_service_test.go` covers:
- English user preference
- French user preference
- New user (defaults to English)
- Invalid email handling
- Email service failures
- Users without language preference

All tests pass an empty string for locale (7th parameter), which triggers the fallback chain. Tests should be added for:
- Explicit locale overriding user preference
- Tenant language fallback when no locale and no user exist
