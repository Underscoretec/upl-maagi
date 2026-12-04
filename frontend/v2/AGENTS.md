# MAAGI UI v2: instructions for AI agents

Before changing anything in this folder, read [docs/DEVELOPMENT_GUIDE.md](docs/DEVELOPMENT_GUIDE.md). It is the source of truth; this file is only its summary.

Non-negotiables:

- Vue 3 `<script setup lang="ts">`, Tailwind tokens from `src/assets/main.css` (no hard-coded colours), shadcn-vue primitives from `src/components/ui`.
- Every page under `/:locale`; link with named routes. Every user-facing string in `src/locales/en` **and** `src/locales/fr`.
- Forms: zod 4 schemas with i18n keys as messages + vee-validate via `toTypedSchema` from `@/lib/zodSchema`.
- API: only through the shared client; check endpoints in `../../docs/api/openapi.yaml`, never invent them. Money is integers in minor units (XOF has none); dates are UTC from the API.
- Security: the backend is the security boundary; no `v-html` with API data; no secrets in `VITE_*`; tokens only in the auth store/API client.
- Light and dark mode, keyboard access and labels on icon-only buttons, for every screen.
- Before reporting done, run `npm run type-check`, `npm run lint`, `npx vitest run`, `npm run build` and report the real results.
- Do not touch `frontend/maagi-ui`, `frontend/maagi-ui-final` or the backend unless asked.
