# Admin views

Views and pages for **system administrators** (platform-level) and **agency administrators** (administration section).

## System Overview (`SystemOverviewPage.vue`)

- **Route:** `system-overview` (path `/system-overview`).
- **Access:** System admin / platform admin only (sidebar shows “System overview” first under Administration).
- **Content:** Renters count and table (from `GET /rental/renters` per RENTAL_API_FRONTEND_FLOWS_AUDIT.md), platform health (from `GET {base}/health`, e.g. `/v2/health` when server base is `/v2`), quick links to Audit trail, Import history, Bulk import. Placeholders for “Platform users” and “System audit activity” until backend exposes aggregate APIs.

## Gaps (not yet implemented)

- **System-level User Management:** No page that lists users across all tenants (docs: System Admin has “User Management – All Users”).
- **Tenant management (full UI):** Backend has tenant list/search; only the list on System Overview exists. Full CRUD or “Tenant management” page (filters, create tenant) is a follow-up.
- **System Settings:** No system-wide settings page (docs: System Admin has “System Settings”). Agency Settings is blocked for system admin.

See also: `docs/archive/QA_APPLICATION_OVERVIEW.md` § 3.11 (System administrator experience and gaps).
