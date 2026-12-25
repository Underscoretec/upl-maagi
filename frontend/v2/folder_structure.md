# MAAGI UI v2 — Folder and Code Structure

This document is an implementation-oriented map of `frontend/v2`. It was written from the current source tree and key source files, not just from the planned architecture. It helps developers and AI agents find the right place for a change and distinguishes working code from placeholders.

> **Scope:** this describes the `frontend/v2` workspace only. `node_modules/`, Git internals, build output, coverage output, and local environment values are intentionally excluded. Do not copy `.env` values into documentation or source control. Use `.env.example` as the safe configuration template.

## 1. Project at a glance

- **Product:** MAAGI property-management frontend for platform administrators, agency staff, and agency customers.
- **Framework:** Vue 3 Composition API with `<script setup lang="ts">`, TypeScript, Vite, Vue Router, Pinia, and vue-i18n.
- **UI:** Tailwind CSS v4 with theme tokens in `src/assets/main.css`; local shadcn-vue/Reka UI primitives in `src/components/ui/`.
- **Server data:** shared API client under `src/lib/api/`, with TanStack Query for query caching and mutations.
- **Languages:** English and French, URL-prefixed as `/en/...` and `/fr/...`.
- **Implemented business areas:** password authentication/session lifecycle, agency context and branding, owner list/create/edit, property list/create/edit.
- **Mostly scaffolding/placeholders:** platform-admin screens, owner/renter/vendor portals, and most agency menu destinations (leases, renters, finance, maintenance, documents, and similar areas).

## 2. Directory tree

The tree emphasizes source ownership and meaningful files. The many generated UI primitive files are grouped by component family in the tree and listed in detail in [Shared UI primitives](#6-shared-ui-and-composables).

```text
frontend/v2/
├── AGENTS.md                     AI contribution rules for this workspace
├── CLAUDE.md                     Includes AGENTS.md
├── README.md                     Getting started and feature overview
├── folder_structure.md           This architecture and file-location guide
├── docs/
│   └── DEVELOPMENT_GUIDE.md      Canonical development rules and definition of done
├── public/
│   └── favicon.ico               Static public asset
├── src/
│   ├── App.vue                   Root shell: route progress + RouterView
│   ├── main.ts                   Application bootstrap and plugin wiring
│   ├── assets/
│   │   └── main.css              Tailwind entry, CSS theme tokens, light/dark theme
│   ├── components/               App-wide visual building blocks
│   │   ├── AppLogo.vue
│   │   ├── AppNavbar.vue
│   │   ├── ConfirmLeaveDialog.vue
│   │   ├── CopyButton.vue
│   │   ├── CopyChip.vue
│   │   ├── FilterPill.vue
│   │   ├── FormSection.vue
│   │   ├── LanguageSwitcher.vue
│   │   ├── ListPagination.vue
│   │   ├── RouteProgress.vue
│   │   ├── StatCard.vue
│   │   ├── ThemeToggle.vue
│   │   └── ui/                   Reusable shadcn-vue/Reka UI primitives
│   ├── composables/              Cross-feature reactive behavior
│   │   ├── useLeaveGuard.ts
│   │   └── useTheme.ts
│   ├── features/                 Business capabilities; feature owns its API/UI
│   │   ├── agency/
│   │   │   └── api.ts            Current agency lookup
│   │   ├── auth/
│   │   │   ├── api.ts            Discover/login/refresh/logout API operations
│   │   │   ├── errors.ts         Translate/map authentication errors
│   │   │   ├── permissions.ts    Permission checks and wildcard matching
│   │   │   ├── routes.ts         Login route registration
│   │   │   ├── schemas.ts        Login and identifier validation schemas
│   │   │   ├── session.ts        Auth/API lifecycle integration
│   │   │   ├── store.ts          Pinia auth and session state
│   │   │   ├── types.ts          Auth/session API and domain types
│   │   │   ├── workspace.ts      UI-profile to workspace landing route mapping
│   │   │   ├── components/       LoginIdentifierStep, LoginAgencyStep,
│   │   │   │                     LoginPasswordStep
│   │   │   └── views/
│   │   │       └── LoginView.vue  Login flow orchestration
│   │   ├── branding/
│   │   │   ├── api.ts            Fetch agency brand settings
│   │   │   └── useAgencyBrand.ts Load/apply/cache agency brand
│   │   ├── owners/
│   │   │   ├── api.ts            Owner list/detail/create/update + query keys
│   │   │   ├── columns.ts        Owner table column definitions
│   │   │   ├── created.ts        One-time post-create/update result state
│   │   │   ├── display.ts        Owner display/format helpers
│   │   │   ├── payload.ts        Form-to-API payload mapping
│   │   │   ├── placeholders.ts   Static/demo values not backed by API
│   │   │   ├── schemas.ts        Owner form validation
│   │   │   ├── types.ts          Owner API/domain types
│   │   │   ├── components/       Owner table, toolbar, forms, KPI and summary,
│   │   │   │                     quick-create dialog
│   │   │   ├── composables/
│   │   │   │   └── useOwnerList.ts URL filters + owner list query
│   │   │   └── views/            OwnersListView, OwnerCreateView,
│   │   │                         OwnerEditView
│   │   └── properties/
│   │       ├── api.ts            Property CRUD and property photo operations
│   │       ├── created.ts        One-time post-create/update result state
│   │       ├── display.ts        Property display/format helpers
│   │       ├── placeholders.ts   Static/demo values not backed by API
│   │       ├── types.ts          Property API/domain types
│   │       ├── components/       Property card, toolbar, KPI cards
│   │       ├── composables/       Property list query and owner-name lookup
│   │       ├── create/            Shared multi-step create/edit form flow
│   │       │   ├── payload.ts     Form-to-API payload mapping
│   │       │   ├── photos.ts      Local photo checks and photo sync helpers
│   │       │   ├── schema.ts      Create/edit validation schema
│   │       │   └── components/    Wizard, step panels, photo picker, form
│   │       └── views/            Property list/create/edit pages
│   ├── i18n/
│   │   ├── index.ts              vue-i18n setup and typed message registration
│   │   └── locales.ts            Supported locale, detection and persistence
│   ├── layouts/
│   │   ├── AuthLayout.vue        Shared authentication shell
│   │   └── PublicLayout.vue      Public site shell and navigation
│   ├── lib/                      Cross-feature utilities and infrastructure
│   │   ├── brand.ts              Brand color validation, palette and cache
│   │   ├── format.ts             Locale-aware numbers, dates and currency
│   │   ├── query.ts              Shared TanStack Query client/defaults
│   │   ├── safeRedirect.ts       Internal post-login redirect validation
│   │   ├── utils.ts              Class-name and small general utilities
│   │   ├── zodSchema.ts          Zod 4 to vee-validate schema adapter
│   │   └── api/
│   │       ├── client.ts         Shared fetch client, auth, locale, response handling
│   │       ├── errors.ts         Normalized API error type/helpers
│   │       ├── index.ts          API client exports
│   │       └── pagination.ts     Standardized paginated response helpers
│   ├── locales/
│   │   ├── en/                   English JSON namespaces + index.ts registry
│   │   └── fr/                   French equivalents, typed against English
│   ├── router/
│   │   ├── index.ts              Locale routes, guards, titles and redirects
│   │   └── progress.ts           Navigation progress state
│   ├── views/
│   │   ├── HomeView.vue          Public landing page
│   │   └── NotFoundView.vue      Not-found page
│   ├── workspaces/
│   │   ├── admin/
│   │   │   └── routes.ts         Platform-admin route group (placeholder shell)
│   │   ├── agency/
│   │   │   ├── AgencyLayout.vue  Agency shell: sidebar, topbar, routed content
│   │   │   ├── navigation.ts     Canonical agency menu/page/permission config
│   │   │   ├── routes.ts         Agency route definitions and built-page mapping
│   │   │   ├── useAgencyContext.ts Agency name/context and brand loading
│   │   │   ├── components/       Sidebar, nav groups, user menu, topbar, search
│   │   │   └── views/            Agency home and generic ComingSoon page
│   │   ├── portal/
│   │   │   └── routes.ts         Owner/renter/vendor route group (placeholder)
│   │   └── shared/
│   │       ├── UserMenu.vue
│   │       ├── WorkspaceHomeView.vue Generic workspace landing placeholder
│   │       └── WorkspaceLayout.vue Temporary shared admin/portal shell
│   └── __tests__/                App-level Vitest specs and shared test helpers
├── components.json               shadcn-vue generator configuration
├── env.d.ts                      Vite environment type declarations
├── eslint.config.ts              ESLint setup
├── index.html                    HTML shell and pre-paint theme/brand setup
├── package.json                  Dependencies and scripts
├── package-lock.json             npm lockfile
├── pnpm-lock.yaml                pnpm lockfile also present
├── pnpm-workspace.yaml           pnpm workspace declaration
├── tsconfig*.json                TypeScript project configurations
├── vite.config.ts                Vite app/build configuration
├── vitest.config.ts              Vitest configuration
├── .oxlintrc.json                Oxlint rules
├── .prettierrc.json              Prettier rules
├── .editorconfig                 Editor defaults
├── .env.example                  Safe environment-variable template
└── s-tasks.md                    Implementation task plan
```

The English and French locale folders currently contain the same message namespaces: `agency`, `auth`, `common`, `home`, `nav`, `owners`, `properties`, `theme`, and `workspace`. For exact UI primitive filenames, inspect the matching subfolder under `src/components/ui/` (for example `button/`, `dialog/`, `form/`, `sidebar/`, `table/`, `tabs/`, and `tooltip/`). Each family exports through its `index.ts`.

## 3. Application startup and navigation

### Startup sequence

1. `index.html` provides the initial document and applies saved theme (and cached agency brand on agency URLs) before first render to avoid a theme flash.
2. `src/main.ts` creates the Vue app and installs Pinia, i18n, and the shared TanStack Query client. It connects auth lifecycle hooks before installing the router, waits for initial navigation, then mounts the app.
3. `src/App.vue` remains deliberately small: it renders route progress and the active `RouterView`.
4. `src/router/index.ts` owns locale-prefixed route construction, locale setup, route guards, document title updates, workspace permission/profile checks, and workspace-specific brand cleanup/application.

### Route ownership

- `src/features/auth/routes.ts`: login route.
- `src/workspaces/admin/routes.ts`: admin route group; currently generic/placeholder destination(s).
- `src/workspaces/agency/routes.ts`: agency home and feature routes; Owners and Properties list/create/edit are connected, while unbuilt menu destinations use `ComingSoonView.vue`.
- `src/workspaces/portal/routes.ts`: owner/renter/vendor route group; currently placeholder destinations.
- `src/router/index.ts`: combines route groups and applies global policy; avoid adding per-page authorization checks in place of its global guard.
- `src/features/auth/permissions.ts` and `src/features/auth/workspace.ts`: permission matching and profile/workspace landing decisions.

Use named route links, preserve the current `:locale`, set translated page-title metadata, and keep shareable list state in the URL query. Route access checks improve UX; API/backend authorization remains the security boundary.

## 4. Business feature map and maturity

### Authentication (`src/features/auth/`) — implemented, password-based

`LoginView.vue` orchestrates identifier discovery, optional agency selection, and password submission. Step UI is split among `LoginIdentifierStep.vue`, `LoginAgencyStep.vue`, and `LoginPasswordStep.vue`. `api.ts` calls auth endpoints via the shared client; `schemas.ts` validates input; `types.ts` defines API/session shapes; `errors.ts` maps errors; `permissions.ts` handles permission rules; `workspace.ts` maps user profiles; `store.ts` holds auth state; and `session.ts` wires refresh, restore, logout, query-cache cleanup, and cross-tab behavior.

Password sign-in and session renewal are implemented. SMS OTP, magic link and passkey sign-in are not implemented. Forgot/reset password and invitation acceptance are.

`views/AcceptInvitationView.vue` (`/invitations/accept`) validates the token, then creates an account or joins an existing one. It removes the token from the address bar and keeps it in the tab's history state. `/invitation/accept` and `/rental/invitations/accept` redirect to it, for links in older emails. Team invitation links carry no language; renter links add `?lang=`.

### Agency context and branding (`features/agency`, `features/branding`) — implemented support modules

- `features/agency/api.ts` loads the current agency context.
- `workspaces/agency/useAgencyContext.ts` fills in agency context and triggers branding.
- `features/branding/api.ts` retrieves brand settings; `features/branding/useAgencyBrand.ts` applies them.
- `lib/brand.ts` validates/caches brand colors and derives theme-compatible values.

These modules support the agency workspace and are not separate user-facing feature pages.

### Owners (`src/features/owners/`) — list/create/edit implemented; other features partial

- `api.ts`: owner list, directory, detail, create, and update requests plus query keys.
- `composables/useOwnerList.ts`: list query and URL-backed filters/pagination.
- `views/OwnersListView.vue`, `OwnerCreateView.vue`, and `OwnerEditView.vue`: page-level loading, composition, and form flows.
- `components/`: table, toolbar, form fields/edit form, summary/KPI cards, and quick-create dialog. The quick-create dialog is also consumed by property creation.
- `schemas.ts`, `payload.ts`, `display.ts`, `columns.ts`, `types.ts`, and `created.ts`: validation, mapping, presentation, table config, data shapes, and one-time result feedback.
- `placeholders.ts`: demo/static values; do not mistake these for API-derived data.

Known incomplete areas include owner groups/details, import/export, bulk operations, some assignment/filter controls, and static KPI/demo data. Search support exists in the list data path, but the current toolbar has no visible search field.

### Properties (`src/features/properties/`) — list/create/edit implemented; some data/UI incomplete

- `api.ts`: property list/detail/create/update and photo operations.
- `composables/usePropertyList.ts`: URL-backed list filters and query; `useOwnerNames.ts` resolves owner IDs for display.
- `views/PropertiesListView.vue`, `PropertyCreateView.vue`, `PropertyEditView.vue`: page orchestration.
- `components/`: property list toolbar, property card, and KPI cards.
- `create/`: shared create/edit wizard. `schema.ts` validates, `payload.ts` maps form values, `photos.ts` supports photo checks/synchronization, and `components/` contains the stepper, step panels, photo picker, and `PropertyForm.vue`.
- `types.ts`, `display.ts`, `created.ts`, and `placeholders.ts`: API/domain types, display helpers, one-time feedback, and static/demo data.

Known gaps include placeholder KPIs/activity, disabled or incomplete filters/actions, and no visible search field despite query-layer support. Draft status is not confirmed as supported by the backend; check the API contract before extending that behavior.

### Team and invitations (`src/features/team/`) — Operations → Team

`views/TeamView.vue` holds four tabs, kept in `?tab=`: Staff, Owners, Renters, Vendors.

- `components/StaffPanel.vue`, `TeamTable.vue`, `InviteMemberDialog.vue` (+ `InvitePeopleStep.vue`), `EditMemberDialog.vue`: staff accounts and pending invitations.
- `components/PartyPanel.vue`, `InvitePartyDialog.vue`: owner, renter and vendor invitations. Vendors cannot be invited yet.
- `composables/useTeamList.ts`: queries plus URL-backed search, filters and paging.
- `api.ts`, `parties.ts`: requests. Staff use `/users/invitations` (the bulk, resend and revoke routes are deprecated by the server, sunset 31 Dec 2026; the replacements are `POST /invitations/bulk` and `PATCH /invitations/{id}`). Party lists use `/invitations?party_type=`.
- `members.ts`, `edit.ts`, `invite.ts`, `errors.ts`, `display.ts`, `types.ts`: rules and mapping.

Permissions (`users:read`, `users:write`, `roles:assign`) only hide or disable controls here; the server has to enforce them. The custom message and the first/last names in the invite dialog are collected but not sent.

### Schedules and Calendar (`src/features/schedules/`, `src/features/calendar/`)

Operations → Schedules (also `/admin/schedules` for platform admins) and Operations → Calendar. Plan and decisions: `docs/SCHEDULES_CALENDAR_PLAN.md`.

- `schedules/`: `views/SchedulesListView.vue`, `views/ScheduleDetailView.vue`; form fields are built from each type's `config_schema` (`config.ts`), rules in `schemas.ts`, cron in `cron.ts`.
- `calendar/`: `views/CalendarView.vue` (FullCalendar, loaded only by this route). `composables/useCalendarItems.ts` merges calendar events, preventive maintenance and lease expiries (`events.ts`). View and date are kept in the URL.

### Not implemented as feature modules yet

No dedicated feature folders currently exist for engagements/leases, renters, vendors, finance, tax, maintenance, documents, or platform administration. Their presence in the navigation or workspace route groups is not evidence that the underlying business feature is implemented; most currently display generic placeholder views.

## 5. Shared platform code

### API and server state

All network calls should go through `src/lib/api/client.ts`. It centralizes fetch behavior, auth headers, locale headers, response-envelope handling, refresh/retry, cancellation, and JSON/FormData/blob responses. `errors.ts` normalizes failures; `pagination.ts` normalizes list responses; `index.ts` provides exports. Feature `api.ts` files define endpoint-specific requests and, where used, query keys. `src/lib/query.ts` configures the shared TanStack Query client.

Do not call `fetch`/Axios directly from a view or component. Check the backend contract at `../../docs/api/openapi.yaml` from this workspace before adding or changing endpoint behavior; do not invent fields or endpoints.

### Shared components, composables, and libraries

- `src/components/`: reusable app-level visual patterns, including logo/navbar, language/theme controls, pagination, copy affordances, filters, stat cards, form sections, route progress, and leave-confirmation UI.
- `src/components/ui/`: local shadcn-vue/Reka primitives grouped by component family. Treat these as design-system infrastructure, not business features.
- `src/composables/useTheme.ts`: theme preference and document theme class.
- `src/composables/useLeaveGuard.ts`: prompts on navigation/browser close for unsaved form changes.
- `src/lib/format.ts`: locale-aware date, number, relative-time, and money formatting.
- `src/lib/safeRedirect.ts`: rejects unsafe external or malformed login redirects.
- `src/lib/zodSchema.ts`: shared adapter for Zod 4 and vee-validate.
- `src/lib/utils.ts`: class-merging and small framework-independent helpers.

### Localization and styling

`src/i18n/` configures vue-i18n and supported locale behavior. `src/locales/en/` and `src/locales/fr/` contain matching namespace JSON files and `index.ts` registries. Add user-facing strings to both languages and register any new namespace in both registries. `src/assets/main.css` defines Tailwind and light/dark semantic tokens; prefer these tokens over fixed colors.

## 6. Shared UI and composables

### App-level components (`src/components/`)

| File | Purpose |
|---|---|
| `AppLogo.vue` | Product mark/wordmark |
| `AppNavbar.vue` | Public navigation bar |
| `ConfirmLeaveDialog.vue` | Shared confirmation dialog for leaving unsaved work |
| `CopyButton.vue`, `CopyChip.vue` | Copy-to-clipboard affordances |
| `FilterPill.vue` | Compact filter/status control |
| `FormSection.vue` | Reusable form section layout |
| `LanguageSwitcher.vue` | Switches locale while preserving current route |
| `ListPagination.vue` | Shared list pagination controls |
| `RouteProgress.vue` | Navigation progress indicator |
| `StatCard.vue` | Shared KPI/stat presentation |
| `ThemeToggle.vue` | Light/dark/system preference control |

### UI primitive families (`src/components/ui/`)

Current folders: `alert`, `avatar`, `badge`, `button`, `card`, `checkbox`, `collapsible`, `command`, `dialog`, `dropdown-menu`, `form`, `input`, `input-group`, `kbd`, `label`, `radio-group`, `select`, `separator`, `sheet`, `sidebar`, `skeleton`, `table`, `tabs`, `textarea`, and `tooltip`. These are generated/local component-library copies. Prefer reusing them over building another primitive; follow `docs/DEVELOPMENT_GUIDE.md` before modifying them.

## 7. Tests

App-level unit and integration-style specs live in `src/__tests__/`; `helpers.ts` provides shared mounting and fake-API utilities. Current specs cover agency shell, auth/session, branding, locale routing, login, translation message compilation, owner list/create/edit, property list/create/edit, route progress, and theme. Test behavior at the API boundary, and add/adjust a spec alongside each relevant change.

## 8. Root configuration and reference files

| Path | Responsibility |
|---|---|
| `AGENTS.md` | Workspace-specific constraints for AI changes; says to read the development guide first |
| `CLAUDE.md` | Re-uses `AGENTS.md` instructions |
| `docs/DEVELOPMENT_GUIDE.md` | Source of truth for architecture conventions, security, accessibility, API, tests, and completion checks |
| `README.md` | Local setup, stack overview, routing, auth, and common workflows |
| `s-tasks.md` | Staged task/implementation plan; verify task status against code because it may lag |
| `package.json` | Scripts, runtime requirements, dependencies |
| `vite.config.ts` | Vite, Vue, Tailwind plugin and dev/build setup |
| `vitest.config.ts` | Test runner configuration |
| `eslint.config.ts`, `.oxlintrc.json`, `.prettierrc.json` | Lint and formatting rules |
| `tsconfig*.json`, `env.d.ts` | TypeScript project and environment types |
| `components.json` | shadcn-vue component generator configuration |
| `.env.example` | Safe list/template of environment settings; local `.env` is ignored |
| `package-lock.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml` | Package-manager lock/workspace metadata (both npm and pnpm files exist) |

The API contract and backend source are outside this frontend workspace. From `frontend/v2`, the OpenAPI contract is at `../../docs/api/openapi.yaml`; backend handlers may be needed where the spec is incomplete.

## 9. Important architecture flows

### Login and session

`LoginView` → auth feature API → shared API client → auth store/session hooks → workspace/profile route. Access token state is held in memory; refresh/session behavior is centralized in the auth store/session layer and API client. On sign-out, query data and user-specific state are cleared.

### Agency navigation

`workspaces/agency/navigation.ts` is the menu source of truth. Agency routes are derived/registered in `workspaces/agency/routes.ts`; the sidebar and command search consume the same navigation configuration. Built routes point to feature views; other destinations render `ComingSoonView.vue`.

### Owner list and forms

View → owner composable → feature API/query key → shared API client. URL query parameters represent shareable filters and page state. Create/edit pages validate with feature schemas, map values to API payloads, handle field errors, and invalidate relevant query keys after success.

### Property list and forms

View → property composable/API → shared query/API layers. The list resolves owner labels separately as needed. Create/edit share a multi-step property form; after saving property data, photo operations are synchronized and affected query data is refreshed.

### Locale and theme/brand

The locale in the URL drives translations, document language, persistence, and API `Accept-Language`. Theme is managed separately by `useTheme`. Agency brand is loaded/applied only in the agency context and removed when leaving that context.

## 10. Notes for future AI changes

1. Read `AGENTS.md` and `docs/DEVELOPMENT_GUIDE.md` before editing. The guide is authoritative; this file is a map, not a replacement for it.
2. Put business logic in its owning `src/features/<feature>/` directory. Put genuinely cross-feature UI in `src/components/` and framework-independent helpers in `src/lib/`.
3. Workspaces assemble layout, navigation, and route groups; feature modules implement screens and business behavior.
4. Do not assume a menu item, route, mock value, placeholder KPI, or `ComingSoonView` represents a completed backend feature.
5. Follow the shared API client and validate endpoint/field details against the OpenAPI specification or backend handler.
6. Add all user-visible strings in both `src/locales/en/` and `src/locales/fr/`; use semantic theme tokens and named locale-aware routes.
7. Before declaring a code change complete, run the type check, lint, test suite, and production build required by `AGENTS.md`; report actual outcomes.

## 11. Current documentation/code status caveats

- `README.md` describes the app as a starter and says workspaces/auth/screens are coming, while the current code already includes authentication, a substantial agency shell, and owner/property list and form flows. Treat source code as current behavior.
- `docs/DEVELOPMENT_GUIDE.md` describes intended architecture and policies. Some workspaces and business areas remain planned/placeholders.
- The guide refers to a separate `errors.json` namespace in one section, while current translated errors live in feature namespaces such as `auth`, `owners`, and `properties`.
- npm and pnpm metadata are both present. Follow the repository's current CI/team convention rather than inferring the package manager from only one lockfile.
- Search parameters exist in owner/property list logic, but the current toolbar components do not expose visible search inputs.
