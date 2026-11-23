# Proposal: Decouple Hardcoded Email HTML Templates from Go Code

**Date:** 2026-05-02
**Status:** Proposal — awaiting approval
**Related:** Bug #390 (backend i18n)

---

## Problem Statement

The email service (`internal/modules/notifications/infrastructure/email/email_service.go`) contains **21 hardcoded HTML templates** as Go backtick string literals inside `LoadDefaultTemplates()` (lines 364-1206). Additional templates are hardcoded in module-specific services. The system currently works well with EN+FR support via the `_en`/`_fr` suffix convention, but the approach has significant maintenance and extensibility costs.

### Current Template Inventory

| Location | Template IDs | Languages | Status |
|----------|-------------|-----------|--------|
| `email_service.go` | `registration_activation_{en,fr}` | EN, FR | Active |
| `email_service.go` | `magic_link_{en,fr}` | EN, FR | Active |
| `email_service.go` | `team_invitation_{en,fr}` | EN, FR | Active |
| `email_service.go` | `renter_invitation_{en,fr}` | EN, FR | Active |
| `email_service.go` | `password_reset_{en,fr}` | EN, FR | Active |
| `email_service.go` | `password_reset_confirmation_{en,fr}` | EN, FR | Active |
| `email_service.go` | `welcome`, `property_alert`, `viewing_reminder` | EN only | Active |
| `membership_notification_email_service.go` | Inline (not template IDs) | EN, FR | Active |
| `email_notification_adapter.go` | Inline (message + announcement) | EN only | Active |

**Total: 21 templates across 3 files, ~850 lines of HTML in Go strings.**

### Why This Matters

1. **Developer friction** — Editing HTML inside backtick strings has no IDE syntax highlighting, no HTML validation, no auto-formatting
2. **Review difficulty** — HTML changes in Go files are hard to review (diffs mix logic and presentation)
3. **No reuse** — Shared layout (header, footer, branding CSS) is duplicated across all 12+ bilingual templates
4. **Adding a language** — Requires duplicating every template and all shared layout code
5. **Binary bloat** — ~850 lines of HTML compiled into the Go binary

### What's Working Well (Do Not Break)

- `SendLocalizedTemplatedEmail(baseID, language, ...)` convention with `_en`/`_fr` suffix
- Go `html/template` rendering with `{{.Variable}}` interpolation
- `LoadTemplate()` / `LoadTemplatesFromMap()` API on `EmailService`
- All 6 bilingual template pairs render correctly in production
- Callers (auth, user, rental modules) pass the right template IDs and data

---

## Proposed Solution: Embedded HTML Files with Shared Layout

### Architecture

```
internal/modules/notifications/infrastructure/email/
├── email_service.go              # Unchanged API surface
├── templates/                    # NEW: embedded HTML files
│   ├── layout.html               # Shared layout (header, footer, branding)
│   ├── registration_activation/
│   │   ├── en.html
│   │   └── fr.html
│   ├── magic_link/
│   │   ├── en.html
│   │   └── fr.html
│   ├── team_invitation/
│   │   ├── en.html
│   │   └── fr.html
│   ├── renter_invitation/
│   │   ├── en.html
│   │   └── fr.html
│   ├── password_reset/
│   │   ├── en.html
│   │   └── fr.html
│   ├── password_reset_confirmation/
│   │   ├── en.html
│   │   └── fr.html
│   ├── welcome/
│   │   └── en.html
│   ├── property_alert/
│   │   └── en.html
│   ├── viewing_reminder/
│   │   └── en.html
│   ├── membership_notification/
│   │   ├── en.html
│   │   └── fr.html
│   ├── message_notification/
│   │   └── en.html
│   └── announcement/
│       └── en.html
```

### Key Design Decisions

#### 1. `//go:embed` — No external file dependencies

Templates are embedded in the binary at compile time using `//go:embed templates/**/*.html`. This preserves the current zero-config deployment (no file paths to configure, no missing template errors at runtime) while moving the HTML out of Go strings.

```go
//go:embed templates
var templateFS embed.FS
```

#### 2. Shared layout via Go template composition

Go's `html/template` supports `{{template "name" .}}` for composition. The shared layout (`layout.html`) defines the HTML skeleton, CSS, header, and footer. Each email template only defines the content block.

**`templates/layout.html`:**
```html
{{define "layout"}}
<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    /* Shared CSS — currently duplicated across all 12 bilingual templates */
    body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; ... }
    .container { max-width: 600px; margin: 0 auto; ... }
    .header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); ... }
    .btn-primary { background: linear-gradient(135deg, #667eea, #764ba2); ... }
    .footer { text-align: center; color: #b0b0b0; ... }
  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <h1>{{.HeaderTitle}}</h1>
      <p>{{.HeaderSubtitle}}</p>
    </div>
    <div class="content">
      {{template "content" .}}
    </div>
    <div class="footer">
      <p>&copy; {{.CurrentYear}} MAAGI. All rights reserved.</p>
    </div>
  </div>
</body>
</html>
{{end}}
```

**`templates/magic_link/fr.html`:**
```html
{{define "content"}}
<h2>Connexion sécurisée</h2>
<p>Bonjour,</p>
<p>Cliquez sur le bouton ci-dessous pour accéder à votre compte MAAGI :</p>
<a href="{{.MagicLinkURL}}" class="btn-primary">Accéder à mon compte</a>
<p class="info">Ce lien expire le {{.ExpiresAt}} (dans {{.ExpiresIn}}).</p>
{{end}}
```

#### 3. LoadDefaultTemplates() becomes LoadEmbeddedTemplates()

The existing `LoadDefaultTemplates()` method is replaced with one that reads from `embed.FS`:

```go
func (s *EmailService) LoadEmbeddedTemplates() error {
    layoutBytes, err := templateFS.ReadFile("templates/layout.html")
    if err != nil {
        return fmt.Errorf("failed to read layout template: %w", err)
    }
    layoutContent := string(layoutBytes)

    // Walk template directories
    entries, err := templateFS.ReadDir("templates")
    if err != nil {
        return err
    }

    for _, entry := range entries {
        if !entry.IsDir() {
            continue // skip layout.html
        }
        templateName := entry.Name() // e.g. "magic_link"

        langFiles, _ := templateFS.ReadDir("templates/" + templateName)
        for _, langFile := range langFiles {
            lang := strings.TrimSuffix(langFile.Name(), ".html") // "en" or "fr"
            templateID := templateName + "_" + lang               // "magic_link_en"

            content, _ := templateFS.ReadFile(
                fmt.Sprintf("templates/%s/%s", templateName, langFile.Name()),
            )

            // Parse layout + content together
            tmpl, err := template.New(templateID).Parse(layoutContent + "\n" + string(content))
            if err != nil {
                return fmt.Errorf("failed to parse template %s: %w", templateID, err)
            }

            s.templates[templateID] = tmpl
        }
    }

    return nil
}
```

#### 4. `LoadDefaultTemplates()` preserved as fallback

During the migration, `LoadDefaultTemplates()` is kept but deprecated. The bootstrap code calls `LoadEmbeddedTemplates()` first, falling back to `LoadDefaultTemplates()` only if it fails. This eliminates any regression risk — if the new code has a bug, the old templates still work.

```go
// In notification module Startup():
if err := m.emailService.LoadEmbeddedTemplates(); err != nil {
    logger.Warn("Failed to load embedded templates, falling back to defaults", ...)
    m.emailService.LoadDefaultTemplates()
}
```

Once validated in staging, `LoadDefaultTemplates()` and the inline strings are deleted.

#### 5. Module-specific inline templates migrated last

The templates in `membership_notification_email_service.go` and `email_notification_adapter.go` are moved into the same `templates/` directory and loaded as part of the embedded set. The services then use `SendLocalizedTemplatedEmail()` instead of inline HTML generation. This is a separate PR to keep the blast radius small.

---

## Migration Plan

### Phase A: Extract templates to files (zero behavior change)

1. Create `templates/` directory with `layout.html`
2. Extract each template from `LoadDefaultTemplates()` into `{name}/{lang}.html` files
3. Factor out duplicated CSS/header/footer into `layout.html`
4. Implement `LoadEmbeddedTemplates()` that parses `layout.html` + content files
5. Wire `LoadEmbeddedTemplates()` in bootstrap with fallback to `LoadDefaultTemplates()`

**Verification:** For each template, render with identical test data via both old and new paths, assert HTML output matches (ignoring whitespace). This is the critical regression test.

### Phase B: Migrate module-specific inline templates

1. Move `membership_notification_email_service.go` inline HTML to `templates/membership_notification/{en,fr}.html`
2. Move `email_notification_adapter.go` inline HTML to `templates/message_notification/en.html` and `templates/announcement/en.html`
3. Update those services to call `SendLocalizedTemplatedEmail()` instead of building HTML inline

### Phase C: Remove old code

1. Delete `LoadDefaultTemplates()` method and all inline HTML strings (~850 lines)
2. Update bootstrap to call `LoadEmbeddedTemplates()` without fallback

### Phase D: Add missing FR templates (optional, lower priority)

The following templates currently exist only in English:
- `welcome` — generic welcome
- `property_alert` — property status notifications
- `viewing_reminder` — viewing appointment reminders
- `message_notification` — messaging notifications
- `announcement` — announcement notifications

Adding French versions is a copy+translate task once the files are externalized.

---

## Phase E: DB-Backed Templates with Admin UI (Runtime Configurability)

Phases A-D decouple HTML from Go code but still require a rebuild to change templates. Phase E eliminates that constraint by making templates editable at runtime by platform admins, with no rebuild required.

### Existing Infrastructure (Already Built, Not Wired)

The notification module already has the full DB infrastructure for this — it's just not connected to the email service:

| Component | Status | Location |
|-----------|--------|----------|
| `NotificationTemplate` entity | Exists | `notifications/domain/repositories.go:110-123` |
| `NotificationTemplateRepository` interface | Exists | `notifications/domain/repositories.go:125-148` |
| Postgres repository implementation | Exists | `notifications/infrastructure/repositories/notification_template_repository.go` |
| `GetByTypeAndChannel()` with default fallback | Exists | Same file, line 152 |
| `SetDefault()` (unsets other defaults atomically) | Exists | Same file, line 181 |
| `CloneSystemDefaultsForTenant()` | Exists | Same file, line 246 |
| `GetSystemDefaults()` | Exists | Same file, line 231 |
| `BulkCreate()` | Exists | Same file, line 219 |

The `NotificationTemplate` entity has: `Name`, `Type`, `Channel`, `Subject`, `Template` (HTML content), `Variables` (JSONB), `IsDefault`, `IsActive`, `TenantID`, `CreatedBy`.

### Template Resolution Chain (3-Tier)

When sending an email, the `EmailService` resolves the template in this order:

```
1. Tenant-specific DB template (agency customization)
   └─ notification_templates WHERE tenant_id = :tenant AND name = :name AND is_active = true
2. System default DB template (platform admin's version)
   └─ notification_templates WHERE tenant_id = SYSTEM_TENANT AND name = :name AND is_default = true
3. Embedded fallback (compiled into binary)
   └─ //go:embed templates/{name}/{lang}.html
```

This means:
- **Platform admins** edit system defaults in the DB → all tenants see the change instantly, no rebuild
- **Agency admins** can override any template for their tenant → their version takes precedence
- **Embedded templates** are the safety net → if DB is empty (fresh install, migration failure), emails still work

### Schema Changes

The existing `notification_templates` table needs a `language` column to support the EN/FR convention:

```sql
-- Migration: Add language column to notification_templates
ALTER TABLE notifications.notification_templates
ADD COLUMN IF NOT EXISTS language VARCHAR(5) NOT NULL DEFAULT 'en';

-- Drop the old unique index and create a new one including language
DROP INDEX IF EXISTS notifications.idx_template_tenant;
CREATE UNIQUE INDEX idx_template_tenant_lang
ON notifications.notification_templates(name, tenant_id, language);

-- Add comment
COMMENT ON COLUMN notifications.notification_templates.language
IS 'ISO 639-1 language code (en, fr). Templates are resolved by name + language.';
```

### Seed Migration

A seed migration inserts all 21 templates as system defaults (tenant_id = system tenant UUID):

```sql
-- Seed system default email templates from embedded HTML
-- These are the "golden copies" that platform admins can edit via the API
INSERT INTO notifications.notification_templates
  (id, name, type, channel, subject, template, variables, language, is_default, is_active, tenant_id, created_by)
VALUES
  (gen_random_uuid(), 'registration_activation', 'account', 'email',
   'Welcome to MAAGI — Activate Your Account', '<embedded HTML>', '["FirstName","ActivationURL"]',
   'en', true, true, '00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001'),
  -- ... one row per template per language
ON CONFLICT (name, tenant_id, language) DO NOTHING;
```

### EmailService Changes

`SendLocalizedTemplatedEmail` gains a DB lookup step before falling back to in-memory templates:

```go
func (s *EmailService) SendLocalizedTemplatedEmail(
    ctx context.Context, baseTemplateID, language, subject, to string,
    data map[string]interface{}, tenantID sharedDomain.ID,
) (*interfaces.EmailResponse, error) {

    // 1. Try tenant-specific DB template
    if s.templateRepo != nil {
        if dbTmpl, err := s.templateRepo.GetByNameAndLang(ctx, baseTemplateID, language, tenantID); err == nil {
            return s.renderAndSend(ctx, dbTmpl.Template, dbTmpl.Subject, to, data)
        }

        // 2. Try system default DB template
        if dbTmpl, err := s.templateRepo.GetByNameAndLang(ctx, baseTemplateID, language, systemTenantID); err == nil {
            return s.renderAndSend(ctx, dbTmpl.Template, dbTmpl.Subject, to, data)
        }
    }

    // 3. Fall back to embedded/in-memory template (existing behavior)
    templateID := baseTemplateID + "_" + language
    tmpl, exists := s.templates[templateID]
    if !exists {
        templateID = baseTemplateID + "_en"
        tmpl, exists = s.templates[templateID]
    }
    // ... existing render logic
}
```

The `templateRepo` dependency is optional — if nil, behavior is identical to today (pure in-memory). This is injected during bootstrap only when the notification module is fully initialized.

### API Signature Change

`SendLocalizedTemplatedEmail` needs `tenantID` to look up tenant-specific overrides. Currently it doesn't accept one. Two options:

**Option A (Preferred):** Add `tenantID` as an optional parameter to the existing method. Callers that don't pass it get the system default + embedded fallback (no tenant override). This is backward-compatible because all current callers already have `tenantID` available in their context.

**Option B:** Extract `tenantID` from the `ctx` (already set by `TenantContextMiddleware`). Simpler for callers but implicit.

### Admin API Endpoints

Platform admins (ADMIN_DASHBOARD profile) manage system default templates. Agency admins manage their tenant's overrides.

```
GET    /api/v1/notifications/email-templates
       — List templates for current tenant (includes system defaults if no override)
GET    /api/v1/notifications/email-templates/:name/:language
       — Get specific template with HTML content
PUT    /api/v1/notifications/email-templates/:name/:language
       — Create or update template for current tenant
DELETE /api/v1/notifications/email-templates/:name/:language
       — Remove tenant override (reverts to system default)
POST   /api/v1/notifications/email-templates/:name/:language/preview
       — Render template with sample data and return HTML (no email sent)
POST   /api/v1/notifications/email-templates/:name/:language/reset
       — Reset system default to the embedded version (platform admin only)
```

The preview endpoint is important — admins must be able to see the rendered result before saving.

### Template Editor Data Contract

Each template type has a known set of variables (e.g., `magic_link` uses `MagicLinkURL`, `ExpiresAt`, `ExpiresIn`). The `Variables` JSONB field on `NotificationTemplate` stores this list. The admin UI can:

1. Show available variables as pills/tags the admin can insert
2. Validate that the HTML uses `{{.VarName}}` syntax
3. Render a preview with sample values for each variable

### Tenant Onboarding

When a new tenant is created, `CloneSystemDefaultsForTenant()` (already implemented) copies all system default templates to the new tenant. The agency admin can then customize their copies. If they delete a customization, the system default is used.

### Cache Strategy

DB lookups on every email send are unnecessary. Templates change rarely.

```go
type templateCache struct {
    mu       sync.RWMutex
    entries  map[string]*template.Template // key: "tenantID:name:lang"
    ttl      time.Duration                 // 5 minutes
    expiry   map[string]time.Time
}
```

Cache is invalidated on PUT/DELETE via the admin API (same process), or expires after TTL (cross-process). For a single-process deployment like MAAGI's current VPS, same-process invalidation is sufficient.

### Frontend (Admin UI)

A template management page under Settings (ADMIN_DASHBOARD):

1. **Template list** — table showing all email types, languages, whether tenant has a custom override
2. **Template editor** — HTML editor (CodeMirror or Monaco) with variable insertion toolbar
3. **Live preview** — renders template with sample data, shown in an iframe beside the editor
4. **Reset button** — reverts to system default (deletes tenant override)
5. **Language tabs** — switch between EN/FR for the same template type

This mirrors the existing document template management UI pattern in the Documents module.

---

## Effort Estimate

| Phase | Effort | Risk |
|-------|--------|------|
| A — Extract to files + shared layout | 4 hours | Low (fallback preserves current behavior) |
| B — Migrate module-specific templates | 2 hours | Low (same pattern) |
| C — Remove old code | 0.5 hours | None (just deletion) |
| D — Missing FR translations | 2 hours | None (additive) |
| E — DB-backed templates + admin API | 8 hours | Low (existing DB infra, additive) |
| E (frontend) — Template editor UI | 6 hours | Low (follows document template pattern) |
| Regression tests | 3 hours | — |
| **Total** | **~25.5 hours** | |

---

## Recommended Phasing

**Ship first (Phases A-C):** Extract templates to embedded files, eliminate code duplication. This is a pure refactoring with zero behavior change and unblocks Phase E.

**Ship second (Phase E backend):** Add DB resolution layer + admin API. Once this ships, platform admins can edit templates via API calls (or a tool like Postman) without a rebuild.

**Ship third (Phase E frontend):** Build the template editor UI. Until this ships, admins use the API directly — functional but not user-friendly.

**Phase D** can happen at any time — it's additive.

---

## What This Does NOT Change

- **`EmailService` core API** — `SendEmail()`, `LoadTemplate()` remain identical
- **Template variable contracts** — `{{.MagicLinkURL}}`, `{{.InviterName}}`, etc. stay the same
- **Language resolution** — `_en`/`_fr` convention stays (extended with `language` column in DB)
- **Caller code** — No changes to auth, user, rental modules that send emails
- **Embedded fallback** — Templates always work even if DB is empty

## What This Enables

- **No-rebuild template updates** — Platform admins edit templates in the DB via API/UI
- **Per-agency customization** — Each tenant can override any template with their own branding/wording
- **Easy language additions** — Add a new language by inserting rows or creating files, no code changes
- **Preview before send** — Admin API renders template with sample data
- **Audit trail** — DB records `created_by`, `updated_at` on every template change
- **Template versioning (future)** — Add a `version` column to track changes over time

---

## Files Modified

| File | Change |
|------|--------|
| `email_service.go` | Add `LoadEmbeddedTemplates()`, DB resolution in `SendLocalizedTemplatedEmail()` |
| `templates/layout.html` | **New** — shared HTML layout |
| `templates/{name}/{lang}.html` | **New** — 21 template files |
| `notification.go` (bootstrap) | Wire `templateRepo` into `EmailService`, call `LoadEmbeddedTemplates()` |
| `membership_notification_email_service.go` | Phase B: remove inline HTML, use `SendLocalizedTemplatedEmail()` |
| `email_notification_adapter.go` | Phase B: remove inline HTML, use `SendLocalizedTemplatedEmail()` |
| `notifications/domain/repositories.go` | Add `Language` field, `GetByNameAndLang()` to interface |
| `notification_template_repository.go` | Implement `GetByNameAndLang()` |
| Migration `.sql` | Add `language` column, seed system default templates |
| **New**: `email_template_handler.go` | Admin API handler for CRUD + preview |
| **New**: `EmailTemplateEditor.vue` | Frontend template editor component |
