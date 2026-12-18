# MAAGI UI v2

The new MAAGI frontend, built from scratch. It replaces `frontend/maagi-ui` over time and is organised in three workspaces: **Platform Admin**, **Agency** (manager, property and finance views) and **Portals** (owner, renter, vendor).

This folder is currently the starter app: stack, styling, component library and route-based i18n. Workspaces, auth and screens come next.

## Stack

- Vue 3 (Composition API, `<script setup>`), TypeScript, Vite
- Vue Router, Pinia
- Tailwind CSS v4 (via `@tailwindcss/vite`, no `tailwind.config.js`)
- [shadcn-vue](https://www.shadcn-vue.com/) components on Reka UI, `lucide` icons, Geist font (self-hosted)
- vue-i18n (English and French)
- Vitest, ESLint + Oxlint, Prettier

## Run it

Node `^22.18` or `>=24.12`.

```bash
cd frontend/v2
npm install
npm run dev          # http://localhost:5174 (maagi-ui keeps 5173)
```

The environment lives in `.env` (copy `.env.example` to `.env` if it is missing: git ignores `.env` files). By default `/api` is proxied to the hosted dev backend, `https://dev.api.maagi.utplco.com` (API reference at `/api-docs`), so no local backend or CORS setup is needed. To use a local Go API instead, set `VITE_API_PROXY_TARGET=http://localhost:8080` in `.env.local` and start it from the repo root with `make dev-services && make run-local`.

| Script | What it does |
|---|---|
| `npm run dev` | Dev server with hot reload |
| `npm run build` | Type-check and production build to `dist/` |
| `npm run type-check` | `vue-tsc` (also catches missing French translations) |
| `npm run lint` | Oxlint, then ESLint (both with `--fix`) |
| `npm run format` | Prettier on `src/` |
| `npm run test:unit` | Vitest in watch mode (`npx vitest run` for one pass) |

Environment: copy `.env.example` to `.env.local`. `VITE_API_BASE_URL` defaults to `/api/v1`.

## Languages and URLs

Every page lives under its language: `/en/...` and `/fr/...`.

- `/` and any path without a language (e.g. `/properties`) redirect to the user's language: their last choice, then the browser's language, then English.
- The language in the URL decides the translations and `<html lang>`, and is remembered for next time.
- **Links:** use named routes, `{ name: 'home' }`. The current `:locale` is reused automatically, so a link never needs to set it.
- **Switching language:** change only the `:locale` param of the current route; see `src/components/LanguageSwitcher.vue`.

### Adding translations

Messages are in `src/locales/{en,fr}/<namespace>.json` and used as `t('<namespace>.<key>')`.

1. Add the key to the English file and the French file.
2. For a new namespace, create `<namespace>.json` in both folders and add it to `src/locales/en/index.ts` and `src/locales/fr/index.ts`.

French is typed against English, so a key missing from French fails `npm run type-check`.

To add a language, add its code to `SUPPORTED_LOCALES` in `src/i18n/locales.ts` and create its folder under `src/locales/`.

## Route groups

Each group is a pathless layout route under `/:locale`:

| Group | Layout | Pages |
|---|---|---|
| Public | `layouts/PublicLayout.vue` (navbar) | home, 404 |
| Auth | `layouts/AuthLayout.vue` (logo, language, theme; no navigation) | `/:locale/login`; add forgot/reset password and invitations in `features/auth/routes.ts` |
| Platform Admin | `workspaces/shared/WorkspaceLayout.vue` (temporary) | `/:locale/admin` |
| Agency | `workspaces/agency/AgencyLayout.vue` (sidebar-07, top bar, ⌘K search) | `/:locale/agency/...`, one route per menu page |
| Portals | same | `/:locale/portal/{owner,renter,vendor}` |

Set `meta.titleKey` on a route to an i18n key to get a translated tab title ("Connexion · MAAGI").

Access is declared in route `meta` and enforced by the one guard in `src/router/index.ts`:

- `requiresAuth`: signed-out visitors go to login with `?redirect=` and come back after.
- `guestOnly`: signed-in users go to their workspace (login page).
- `profiles`: the UI profiles allowed in a workspace; anyone else goes to their own workspace home.

The guard is for user experience; the backend checks every request.

## Agency workspace

- **Menu:** `src/workspaces/agency/navigation.ts` is the one definition of the agency menu. The sidebar, the routes and the ⌘K search are built from it. Each section or page can require a permission (`"tax:view"`); the menu hides it and the router guard refuses it. Wildcards work as on the backend (`*:*`, `owners:*`).
- **New page:** it already has a route and a "coming soon" view. Build the view and register it in `BUILT` in `workspaces/agency/routes.ts`.
- **Sidebar:** shadcn sidebar-07, floating; collapses to icons with ⌘B / Ctrl+B, and groups then open as a menu beside the icon. On mobile it is a sheet.
- **Brand colour:** the workspace loads `GET /settings/brand` and paints `--primary` in the agency's colour (`src/lib/brand.ts`), adjusted to stay readable in light and dark mode. Everything brand-coloured derives from `--primary` in `main.css`. The colour is cached so the next visit paints in it at once, and reset on sign-out. Without a colour, MAAGI's teal is used.

## Sign-in and session

Code: `src/features/auth/`. Flow: email → `POST /auth/discover` → (agency picker when the email belongs to several agencies, or after a `409 tenant_selection_required`) → password → `POST /auth/login` → the workspace for the user's `ui_profile` (`workspace.ts`).

- The access token stays in memory; the refresh token is in `localStorage` (`maagi.refresh`) until the backend can set an httpOnly cookie. Both only in `store.ts` and the API client.
- The session is restored on load from the refresh token, renewed at 80% of its life, and on a `401` the API client refreshes once and retries. Refresh tokens rotate, so one tab refreshes at a time (Web Locks).
- Signing out in one tab signs out the others. An expired session sends the user to login with a notice and a way back.
- Only password sign-in exists so far. Phone (SMS code), magic link and passkey show a "not available yet" message; they come next, with forgot/reset password and invitations.

Tests use a fake backend (`mockApi` in `src/__tests__/helpers.ts`) with the real API client and store.

## Light and dark mode

`ThemeToggle` offers Light, Dark and System. `useTheme()` (`src/composables/useTheme.ts`) toggles the `dark` class on `<html>`, which switches the CSS variables in `main.css`; the choice is saved as `maagi.theme`. A small inline script in `index.html` applies it before the first paint, so there is no white flash. Style with the theme tokens (`bg-background`, `text-muted-foreground`, …) rather than fixed colours, and both modes work.

## Forms (zod + vee-validate)

React Hook Form is React-only; the Vue equivalent used by shadcn-vue's Form components is **vee-validate**. Schemas are **zod 4**.

1. Write the schema in the feature, e.g. `features/auth/schemas.ts`. Use **i18n keys as error messages**: `z.string().min(1, { error: 'auth.validation.passwordRequired' })`. `FormMessage` translates them when shown, so errors follow a language switch.
2. In the page: `useForm({ validationSchema: toTypedSchema(schema), initialValues })` with `toTypedSchema` from `@/lib/zodSchema` (our adapter: the official `@vee-validate/zod` only supports zod 3; remove it once vee-validate 5 is stable).
3. Render fields with `FormField` → `FormItem` → `FormLabel` / `FormControl` / `FormMessage`; see `features/auth/views/LoginView.vue`.

In translation files, `@ $ | { }` are vue-i18n syntax: write a literal `@` as `{'@'}` (e.g. `name{'@'}agency.com`). A test compiles every message, so a mistake fails `npm run test:unit`.

## UI components

shadcn-vue copies components into `src/components/ui/`; they are ours to edit.

```bash
npx shadcn-vue@latest add dialog input label   # add components
```

Theme colours and radius are CSS variables in `src/assets/main.css` (light and `.dark`). Use `cn()` from `@/lib/utils` to merge classes.

## Layout

```
src/
├── assets/main.css         Tailwind + shadcn theme
├── components/ui/          shadcn-vue components (generated, editable; FormMessage translates errors)
├── components/             app-wide components (AppNavbar, AppLogo, LanguageSwitcher, ThemeToggle)
├── composables/            useTheme
├── features/<feature>/     routes.ts, schemas.ts, views/ (auth so far)
├── i18n/                   vue-i18n setup, supported locales, detection
├── layouts/                PublicLayout (navbar), AuthLayout
├── lib/                    cn(), zod → vee-validate adapter
├── locales/{en,fr}/        translation files
├── router/                 /:locale + route groups
├── views/                  public pages (home, 404)
└── __tests__/              unit tests
```
