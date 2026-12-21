# MAAGI UI v2 — Development Guide

How we build `frontend/v2`. It applies to every change, by a person or an AI agent. Read it once in full; afterwards, use the [checklist](#15-definition-of-done) on every pull request.

**Words used here.** **MUST** / **MUST NOT**: a reviewer will block the change. **SHOULD**: do it unless you can say why not, in the pull request. **Agency** is the customer company (the backend calls it a _tenant_); **renter** is the person renting a home. Never use "tenant" in the UI or in frontend names for renters.

---

## Contents

1. [The product in one page](#1-the-product-in-one-page)
2. [Stack and commands](#2-stack-and-commands)
3. [Project structure](#3-project-structure)
4. [Routing, workspaces and access](#4-routing-workspaces-and-access)
5. [Components and the design system](#5-components-and-the-design-system)
6. [Languages (EN/FR)](#6-languages-enfr)
7. [Talking to the API](#7-talking-to-the-api)
8. [State](#8-state)
9. [Forms and validation](#9-forms-and-validation)
10. [Money, dates and numbers](#10-money-dates-and-numbers)
11. [Security](#11-security)
12. [Performance](#12-performance)
13. [Accessibility](#13-accessibility)
14. [Testing](#14-testing)
15. [Definition of done](#15-definition-of-done)
16. [Git and pull requests](#16-git-and-pull-requests)
17. [Rules for AI agents](#17-rules-for-ai-agents)

---

## 1. The product in one page

MAAGI is property management software for real estate agencies, mainly in French-speaking West Africa (currency XOF, many users on mobile data and mid-range Android phones). Each agency is isolated from the others.

The frontend has **three workspaces**, one per kind of user:

| Workspace          | Who                    | What they do                                                                                                                                                                                                                     |
| ------------------ | ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Platform Admin** | MAAGI's own team       | Agencies, platform users, roles, system health                                                                                                                                                                                   |
| **Agency**         | The agency's employees | Owners, properties, leases, renters, money, maintenance, documents. One workspace; the menu and dashboard change with the job: **manager**, **property** (agents, leasing, maintenance) or **finance** (accountant, collections) |
| **Portals**        | The agency's customers | Three small self-service apps: **Owner**, **Renter**, **Vendor**                                                                                                                                                                 |

The backend is a Go API at `/api/v1`. Its contract is [`docs/api/openapi.yaml`](../../../docs/api/openapi.yaml) and its rules are in [`docs/api/API_GUIDELINES.md`](../../../docs/api/API_GUIDELINES.md). The previous frontends (`frontend/maagi-ui`, `frontend/maagi-ui-final`) are references for behaviour only: **do not copy their code**. They mix several generations of patterns that this guide replaces.

## 2. Stack and commands

| Concern      | Choice                                                                         |
| ------------ | ------------------------------------------------------------------------------ |
| Framework    | Vue 3, Composition API, `<script setup lang="ts">` only                        |
| Build        | Vite, TypeScript (strict, `noUncheckedIndexedAccess`)                          |
| Styling      | Tailwind CSS v4 + CSS variables in `src/assets/main.css`                       |
| Components   | shadcn-vue (Reka UI), icons from `@lucide/vue`                                 |
| Routing      | Vue Router, every page under `/:locale`                                        |
| i18n         | vue-i18n (Composition mode), English + French                                  |
| Forms        | vee-validate + zod 4 (via `@/lib/zodSchema`)                                   |
| Server data  | TanStack Query (`@tanstack/vue-query`), added with the first API-backed screen |
| Client state | Pinia, only for what is not server data (see [§8](#8-state))                   |
| Utilities    | `@vueuse/core` before writing your own                                         |
| Tests        | Vitest + Vue Test Utils; Playwright for end-to-end (to be added)               |
| Lint/format  | Oxlint + ESLint, Prettier                                                      |

```bash
npm run dev          # http://localhost:5174, /api proxied to VITE_API_PROXY_TARGET (.env; copy .env.example)
npm run type-check   # MUST pass
npm run lint         # MUST pass (it also fixes what it can)
npx vitest run       # MUST pass
npm run build        # MUST pass
```

**Dependencies.** A new package needs a reason in the pull request: what it does that we cannot do in under ~50 lines, its size (check [bundlephobia](https://bundlephobia.com)), its maintenance, and its licence. Prefer what we already have (VueUse, Reka UI, Intl). npm blocks install scripts by default; approve one only after reading what it runs.

## 3. Project structure

```
src/
├── assets/main.css           theme tokens (light + dark) and Tailwind
├── components/
│   ├── ui/                   shadcn-vue primitives (generated; see §5)
│   └── <Name>.vue            app-wide building blocks (AppLogo, ThemeToggle…)
├── composables/              app-wide composables (useTheme…)
├── features/<feature>/       one business area: auth, owners, properties…
│   ├── api.ts                API calls + query keys for this feature
│   ├── types.ts              API types (snake_case, as the API sends them)
│   ├── schemas.ts            zod schemas for its forms
│   ├── components/           components used only by this feature
│   ├── composables/
│   ├── views/                route pages
│   └── routes.ts             its routes
├── workspaces/<workspace>/   admin, agency, portal: layout, navigation, route group
├── i18n/                     setup, supported locales, detection
├── layouts/                  layouts shared by several workspaces (Auth, Public)
├── lib/                      framework-free helpers (cn, api client, formatting)
├── locales/{en,fr}/          translations, one JSON file per namespace
├── router/                   router, guards
└── views/                    public pages (home, 404)
```

Rules:

- **Features own their code.** A feature MUST NOT import from another feature's `components/`, `views/` or `composables/`. If two features need it, move it to `src/components` or `src/lib`, or expose it from the owning feature's `index.ts`.
- **Workspaces assemble; features implement.** A workspace holds its layout, its navigation config and its route group; the screens come from features. The same feature (e.g. properties) can appear in several workspaces with different permissions.
- **Names.** Components `PascalCase.vue`, at least two words (`OwnerCard`, not `Card`) outside `components/ui`. Composables `useThing.ts`. Route names `workspace.feature.page`, e.g. `agency.owners.list`.
- **Size.** Split a component that passes ~250 lines or mixes data loading with layout. Views load data and compose; child components display.

## 4. Routing, workspaces and access

**URLs.** Every page lives under its language: `/en/...`, `/fr/...`. Route groups are pathless layout routes under `/:locale`:

| Group          | Path                                        | Layout                  |
| -------------- | ------------------------------------------- | ----------------------- |
| Public         | `/:locale`                                  | `PublicLayout`          |
| Auth           | `/:locale/login`, …                         | `AuthLayout`            |
| Platform Admin | `/:locale/admin/...`                        | admin workspace layout  |
| Agency         | `/:locale/agency/...`                       | agency workspace layout |
| Portals        | `/:locale/portal/{owner,renter,vendor}/...` | portal layout           |

- Link with **named routes**: `{ name: 'agency.owners.list' }`. The current `:locale` is reused, so never build URLs by string concatenation and never pass `locale` yourself (except in `LanguageSwitcher`).
- Every route sets `meta.titleKey` (translated tab title).
- Filters, sort, page and search that a user may want to share or come back to MUST live in the **query string**, not only in component state.
- Load pages lazily: `component: () => import('...')`.

**Access.** Each workspace route group declares who may enter (UI profile / role / permission) in `meta`, and **one global guard** enforces it. Do not add per-route `beforeEnter` checks.

- The frontend check is for user experience only. **The backend is the security boundary**: it checks permissions and agency isolation on every request. Never assume a hidden button protects anything.
- Hide what a user cannot use (menu items, buttons) **and** handle a `403` from the API gracefully, since roles can change during a session.
- When a guard refuses, send the user to their own workspace home, not to a blank page.

## 5. Components and the design system

The design (sidebar with Portfolio → Owners / Properties / Engagements, KPI cards, filter pills, property rows) defines the visual language. Build it from **tokens and components**, never from one-off styles.

**Tokens.** Colours, radius and fonts are CSS variables in `src/assets/main.css`, for light **and** dark mode.

- Use semantic classes: `bg-background`, `bg-card`, `text-muted-foreground`, `border-border`, `bg-primary`, `ring-ring`… and the status tokens added for the design (success, warning, info…).
- MUST NOT hard-code colours (`#2f6b5e`, `text-teal-700`, `bg-white`). A colour the tokens lack is a design-system change: add a token in both themes, then use it.
- Every screen MUST work in light and dark mode. Check both before opening a pull request.

**shadcn-vue (`src/components/ui/`).** These are our copies of the primitives.

- **shadcn first, always.** Every control comes from shadcn-vue when it has one: `Button` (never a raw `<button>`), `Input` / `InputGroup` / `Textarea`, `Select`, `Checkbox`, `RadioGroup`, `Table` (never a raw `<table>`), dates with `DatePicker` (`src/components/DatePicker.vue`, shadcn `Popover` + `Calendar`; never `<input type="date">`), `Dialog`, `DropdownMenu`, `Collapsible`, `Tabs`, `Skeleton`… Build a custom element only when shadcn has no equivalent.
- **Mockups are matched by restyling shadcn**, not by hand-rolling: take the shadcn component and adjust it with `variant`/`size`/`class` (or a new `cva` variant). A design that "looks custom" is still a `Button`, a `Table`, a `Checkbox`.
- Add with `npx shadcn-vue@latest add <name>`; don't write a primitive that shadcn already has. When it asks to overwrite an existing primitive, answer **no**: ours carry MAAGI changes.
- Primitives stay consistent with each other: text fields (`Input`, `InputGroup`, `Textarea`, `SelectTrigger`, the `DatePicker` trigger) share the same height, `rounded-sm` radius and focus ring.
- Change them only for app-wide behaviour, mark the change with a `MAAGI change:` comment (as in `form/FormMessage.vue`), and remember that re-running `add` overwrites it.
- Variants go through `cva` in the component (e.g. a new `Badge` variant `status-rented`), not through long class strings repeated in pages.

**App building blocks.** Recurring pieces of the design become components with typed props, in `src/components` (or a feature if only it uses them): page header, KPI/stat card, filter pill, search box with shortcut, status badge, ID chip with copy, icon-only action button, empty state, list row skeleton. Before building, search for an existing one.

**Styling rules.**

- Tailwind classes in templates; `<style>` blocks only for what Tailwind cannot express. Merge external classes with `cn()`.
- Mobile first: the layout works at 360 px wide, then gets better at `sm`, `md`, `lg`.
- French text runs ~20–30% longer than English: no fixed widths on text, let rows wrap.
- Loading: skeletons matching the final layout for lists and cards; a spinner only inside buttons. Every list has an empty state and an error state with a retry.

## 6. Languages (EN/FR)

- **No hard-coded user-facing text**, including `aria-label`, `title`, `placeholder`, toast messages and page titles. Everything goes through `t()`.
- Add each key to `src/locales/en/<namespace>.json` **and** `src/locales/fr/<namespace>.json`. French is typed against English: a missing French key fails `npm run type-check`. One namespace per feature (`owners.json`, `properties.json`…), registered in both `index.ts` files.
- Write French yourself or flag it in the pull request for review; never ship English text in the French file.
- `@ $ | { }` are message syntax: write a literal `@` as `{'@'}`. The message test compiles every message.
- Use parameters and plurals, never concatenation: `"units": "no units | 1 unit | {count} units"` with `t('owners.units', count)`, not `count + ' units'`.
- Format numbers, money and dates with the helpers in [§10](#10-money-dates-and-numbers); they follow the active language.
- Validation messages are i18n keys in the zod schema ([§9](#9-forms-and-validation)).
- The API returns **error codes**; the frontend maps them to messages in `locales/*/errors.json`. Never show the API's English `message` text to users.

## 7. Talking to the API

**One client.** All requests go through the API client in `src/lib/api/` (to be added with the first API screen). Features MUST NOT call `fetch` or `axios` directly. The client:

- uses the base URL `import.meta.env.VITE_API_BASE_URL ?? '/api/v1'`;
- attaches the access token, and on a `401` refreshes once, then retries; if refresh fails, signs the user out and goes to login with a safe `redirect`;
- unwraps the success envelope `{ success, message, data }` and returns `data`;
- turns errors `{ error, message, code, details }` into one `ApiError` type with `status`, `code` and `details`;
- forwards an `AbortSignal` so cancelled screens cancel their requests;
- sends `Accept-Language` from the active locale.

**Per feature, `api.ts`** holds the calls and their query keys:

```ts
// features/owners/api.ts
export const ownerKeys = {
  all: ['owners'] as const,
  list: (filters: OwnerFilters) => [...ownerKeys.all, 'list', filters] as const,
  detail: (id: string) => [...ownerKeys.all, 'detail', id] as const,
}

export function listOwners(filters: OwnerFilters, signal?: AbortSignal) {
  return api.get<Paginated<Owner>>('/owners', { query: toQuery(filters), signal })
}
```

**Types.**

- Check the endpoint in [`docs/api/openapi.yaml`](../../../docs/api/openapi.yaml) before using it; the same spec is browsable at <https://dev.api.maagi.utplco.com/api-docs>. **Never invent an endpoint, field or query parameter.** If it does not exist, say so in the pull request.
- **The spec is incomplete in places** (many endpoints document only a generic `APIResponse`, and some fields are out of date: e.g. login returns `access_token`/`expires_in`, not the documented `token`/`expires_at`). When the spec is vague or disagrees, read the Go handler (`internal/modules/<module>/presentation/handlers/`): **the code is the truth**. Note the gap in the pull request so the spec gets fixed.
- Keep API types in `snake_case`, exactly as sent. Convert to display values in components or composables, not by renaming fields across the app.
- Generating types from the OpenAPI spec (`openapi-typescript`) is the target; until then, hand-write them in `features/<x>/types.ts`, mirroring the spec.

**Pagination.** The backend's standard helper (`SendPaginatedResponse`) takes `?page=` (from 1) and `?page_size=` (default 20, max 100) and returns `{ items, total, page, page_size, total_pages, has_next, has_previous }` inside `data`; owners use it. Some older endpoints still use `offset`/`limit` or a named list key (`engagements`, `accounts`…). Normalise every response into our one `Paginated<T>` type inside the feature's `api.ts`, so screens never care.

**Writes.** Respect the API style: state changes are `PATCH /resource/:id` (some workflow actions are `POST /resource/:id/<action>`; follow the spec). After a successful write, invalidate the affected query keys; do not patch the cache by hand unless the screen needs an optimistic update.

## 8. State

| Kind of state                                       | Where it lives                                        |
| --------------------------------------------------- | ----------------------------------------------------- |
| Data from the API (lists, details, stats)           | TanStack Query, never copied into Pinia               |
| Signed-in user, tokens, current agency, permissions | Pinia `auth` store                                    |
| UI preferences (theme, sidebar open, language)      | Composables backed by `localStorage` (`maagi.*` keys) |
| Filters, page, sort, search                         | The URL query                                         |
| A component's own UI (dialog open, hover)           | `ref` in the component                                |

- Do not keep the same data in two places.
- Use `shallowRef` for large arrays or objects that you replace rather than mutate.
- On sign-out: clear the query cache, the auth store and `maagi.*` keys that hold user data (keep theme and language).

## 9. Forms and validation

- **Every form, always: zod + vee-validate** (the Vue counterpart of react-hook-form, and what shadcn-vue's `Form` is built on). No hand-rolled `ref`s plus manual checks, not even for a one-field dialog.
- Schema in `features/<x>/schemas.ts` with zod; form in the view with `useForm({ validationSchema: toTypedSchema(schema), initialValues })`; fields with `FormField` / `FormItem` / `FormLabel` / `FormControl` / `FormMessage`. `LoginView.vue` is the reference.
- **Error messages are i18n keys** (`{ error: 'owners.validation.nameRequired' }`); `FormMessage` translates them.
- Mirror the backend's rules (required, formats, lengths); the backend still validates everything. Show its field errors (`details`) on the matching fields.
- Validate on blur; after the first submit, also on input (`:validate-on-model-update="submitCount > 0"`).
- Disable the submit button while submitting, and make submitting twice harmless.
- Correct `type` and `autocomplete` on every input (`email`, `tel`, `current-password`, `new-password`…), so phones show the right keyboard and password managers work.
- Ask before leaving a form with unsaved changes.

## 10. Money, dates and numbers

**Money.** Amounts are **integers in the currency's minor units** (ISO 4217 exponent). XOF has no minor unit, so 1 500 XOF is `1500`; for EUR, €15.00 is `1500`.

- MUST NOT multiply or divide by 100 anywhere. Use the money helpers in `src/lib/` (convert with the currency's exponent, format with `Intl.NumberFormat`).
- Never do money arithmetic with floats on display values; compute on integers.
- Always show the currency (`0 XOF`, `1 500 F CFA`, following the locale).

**Dates.** The API sends instants in UTC (`2026-09-28T22:15:00Z`).

- _Timestamps_ (`created_at`, `paid_at`): show in the user's time zone.
- _Calendar dates_ (`start_date`, `due_date`): show as the same calendar day for everyone, formatted in UTC.
- Use the shared date helpers built on `Intl.DateTimeFormat` with the active locale; MUST NOT format dates with string slicing or a date library added for one screen.
- Relative times ("1 month ago") use `Intl.RelativeTimeFormat`.

**Numbers.** `Intl.NumberFormat` with the active locale (French uses a narrow space for thousands and a comma for decimals).

## 11. Security

The frontend runs on the user's device: anything in it can be read and changed. It protects users (XSS, leaks, phishing); the backend protects data.

**Authorisation and agency isolation.**

- Never send an agency (`tenant_id`) or user id that the user could choose, unless the endpoint is designed for it (e.g. the agency picker at login). The backend takes them from the token.
- Never trust a permission check in the browser as protection ([§4](#4-routing-workspaces-and-access)).

**Tokens and sessions.**

- The API returns the access and refresh tokens in the response body. Keep the **access token in memory** (Pinia) only. The refresh token may be kept in `localStorage` (key `maagi.refresh`) until the backend can issue it as an `httpOnly` cookie; that change is the recommended next step on the backend.
- Only the API client and the auth store read or write tokens. Never log them, put them in URLs, or send them to any host but our API.
- Sign out on refresh failure; sign out other tabs too (listen to the `storage` event).

**XSS.**

- MUST NOT use `v-html` with data from the API or users (lint blocks `v-html`). If rich text is unavoidable (e.g. document templates), sanitise it with DOMPurify in one shared component, the only place the rule is disabled.
- Do not build URLs from user input without validation. For `href`, allow only `https:`, `mailto:`, `tel:` and our own routes.
- `target="_blank"` links MUST have `rel="noopener noreferrer"`.

**Redirects.** A `?redirect=` after login MUST be an internal path (starts with `/`, not `//`, and resolves to a known route). Anything else goes to the user's home.

**Secrets and configuration.** Every `VITE_*` variable is **public**: it ends up in the JavaScript sent to browsers. Never put a secret, API key with write access, or internal URL in one. Real `.env*` files are gitignored; only `.env.example` is committed.

**Personal data.** Owners and renters are real people. Do not put names, phone numbers, emails or IDs in `localStorage`, logs, error reports or analytics events. Lint blocks `console.log`/`console.info`/`console.debug`; `console.warn` and `console.error` are allowed but MUST NOT print API data.

**Files.** Uploads go to pre-signed URLs from the API. Check type and size in the browser for user experience only; the backend checks again. Show uploaded files through the API's signed URLs, never through user-provided URLs.

**Supply chain.** `package-lock.json` is committed and installs use `npm ci` in CI. Review `npm audit` output when adding packages; do not approve install scripts you have not read.

**Headers** (nginx, at deployment): `Content-Security-Policy` (no inline scripts except the hashed theme script), `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, `frame-ancestors 'none'`.

## 12. Performance

Target: a mid-range Android phone on a slow 3G/4G connection.

| Budget                               | Target                          |
| ------------------------------------ | ------------------------------- |
| JavaScript for the first page (gzip) | ≤ 150 kB                        |
| Largest Contentful Paint             | < 2.5 s on 4G, < 4 s on slow 3G |
| Interaction to Next Paint            | < 200 ms                        |
| Layout shift (CLS)                   | < 0.1                           |

- **Split code by route** (lazy routes, already the default). Heavy libraries (charts, PDF, rich text, maps, calendar) are imported only inside the screens that use them, with `defineAsyncComponent` if needed.
- **Import icons and components one by one** (`import { Eye } from '@lucide/vue'`); never import a whole library.
- **Do the work on the server.** Lists are paginated, filtered, sorted and searched by the API; never download everything to filter in the browser.
- **Search inputs** debounce (~300 ms, `useDebounceFn`) and cancel the previous request.
- **Long lists** (more than ~100 rows on screen) use virtual scrolling.
- **Query caching**: set a sensible `staleTime` per query (lists ~30 s, reference data minutes), so moving between pages does not refetch everything.
- **Images**: give width and height (no layout shift), `loading="lazy"` below the fold, ask the API for sized thumbnails.
- **Reactivity**: no deep watchers on large objects; `computed` over `watch` + `ref`; `shallowRef` for big data; `v-memo` only after measuring.
- **Check the bundle** when adding a dependency: `npx vite-bundle-visualizer`, and note the size change in the pull request.

## 13. Accessibility

Target: **WCAG 2.1 AA** in both themes and both languages.

- Everything works with the keyboard alone, with a visible focus ring (do not remove `outline` / `ring`).
- **Icon-only buttons** (edit, view, favourite, copy, theme, sidebar toggle) MUST have a translated `aria-label`, and a tooltip on desktop.
- Every input has a `<label>` (`FormLabel` does it); errors are linked to their input (`FormControl` does it).
- Do not rely on colour alone: a status badge has text, a "2 open repairs" warning has the number and words.
- Text contrast ≥ 4.5:1 (3:1 for large text and UI borders), checked in light and dark.
- Use real elements: `<button>` for actions, `<a>`/`RouterLink` for navigation, headings in order, one `<h1>` per page, landmarks (`<nav>`, `<main>`, `<header>`).
- Dialogs and menus come from shadcn/Reka (focus trap, `Esc`, return focus); do not hand-roll them.
- Respect `prefers-reduced-motion` for anything beyond small transitions.
- The page `lang` follows the URL locale (done by the router).

## 14. Testing

| What                                                      | How                                                  |
| --------------------------------------------------------- | ---------------------------------------------------- |
| Pure logic (formatting, schemas, mappers, guards)         | Unit tests, always                                   |
| Composables and stores                                    | Unit tests for their behaviour                       |
| Components with logic (forms, filters, role-dependent UI) | Mount with Vue Test Utils; assert what the user sees |
| Pages and journeys                                        | Playwright end-to-end (to be added), per workspace   |

- Test behaviour, not implementation: query by role, label or text the user sees; avoid testing internal state.
- For role-dependent UI, test **both** a role that should see the element and one that should not.
- For translated UI, assert in at least one test that French renders.
- Async validation and data take a few ticks: wait for the expected state (`vi.waitFor`), never for a fixed number of ticks or a timeout.
- Mock the API at the client boundary (`src/lib/api`), never deep inside components.
- Tests live in `__tests__/` next to the code they cover (or `src/__tests__/` for app-level tests) and are named `*.spec.ts`.
- A bug fix comes with a test that fails before the fix.

## 15. Definition of done

A change is done when all of these are true:

- [ ] `npm run type-check`, `npm run lint`, `npx vitest run` and `npm run build` pass.
- [ ] Every new text is in English **and** French; nothing is hard-coded.
- [ ] Checked in light and dark mode, at 360 px and on desktop.
- [ ] Works with the keyboard; icon-only buttons have labels.
- [ ] Loading, empty and error states exist for anything that fetches.
- [ ] Access is declared on new routes; role-dependent UI is tested both ways.
- [ ] No hard-coded colours, no `v-html` with API data, no secrets in `VITE_*`, no `console.log` of data.
- [ ] Endpoints and fields used exist in the OpenAPI spec (or the gap is stated in the pull request).
- [ ] New dependencies are justified with their size.
- [ ] Tests cover the new logic; bug fixes include a regression test.

## 16. Git and pull requests

Follows the repository's [CONTRIBUTING.md](../../../CONTRIBUTING.md).

- Branch from an up-to-date `main`: `feat/v2-<short-name>`, `fix/v2-<short-name>`, `chore/…`, `docs/…`, `test/…`.
- Small, focused pull requests: one screen or one concern. A screen is easier to review as API layer + components + page in separate commits.
- Commit messages say **what** changed and **why**.
- The pull request description lists: what changed, screenshots (light + dark, EN + FR for UI changes), how it was tested, and any API gap or follow-up.
- Merging to `main` deploys to staging. Never commit `.env` files, tokens, or real personal data (use invented names and numbers in fixtures).

## 17. Rules for AI agents

Everything above applies. In addition:

1. **Read before writing.** Before changing an area, read its existing files and this guide's relevant section. Reuse existing components, composables and helpers; search before creating.
2. **Never invent APIs.** Look up endpoints, fields and enum values in `docs/api/openapi.yaml` or the Go handlers. If it is not there, stop and say so; do not guess a shape.
3. **Stay in scope.** Change only what the task needs. Do not reformat, rename or "improve" unrelated code; mention it instead.
4. **Do not touch** `frontend/maagi-ui`, `frontend/maagi-ui-final`, or the backend from a v2 task unless asked.
5. **No new dependency** without stating why, as in [§2](#2-stack-and-commands).
6. **Run the checks** (type-check, lint, tests, build) and report their real result. Never claim something works without running it; say what you could not verify (e.g. visual checks).
7. **Both languages, both themes**, every time.
8. **Ask** when a business rule, permission or design detail is unclear, instead of choosing silently.
