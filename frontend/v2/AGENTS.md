# MAAGI UI v2: instructions for AI agents

Before changing anything in this folder, read [docs/DEVELOPMENT_GUIDE.md](docs/DEVELOPMENT_GUIDE.md). It is the source of truth; this file is only its summary.

Non-negotiables:

- Vue 3 `<script setup lang="ts">`, Tailwind tokens from `src/assets/main.css` (no hard-coded colours).
- **shadcn first, always.** Use the shadcn-vue component from `src/components/ui` whenever one exists: `Button` (no raw `<button>`), `Input`/`InputGroup`/`Textarea`, `Select`, `Checkbox`, `RadioGroup`, `Table` (no raw `<table>`), `DatePicker` (shadcn `Popover` + `Calendar`; no `<input type="date">`), `Dialog`, `DropdownMenu`, `Collapsible`… Missing one? Add it with `npx shadcn-vue@latest add <name>` (answer **no** to overwriting existing primitives). Build custom only when shadcn has no equivalent.
- **Mockups are matched by restyling shadcn components** (`variant`, `size`, `class`, a new `cva` variant), never by hand-rolling an element. Keep primitives consistent with each other (same field height, `rounded-sm` radius, focus ring).
- Every page under `/:locale`; link with named routes. Every user-facing string in `src/locales/en` **and** `src/locales/fr`.
- **Forms, always: zod + vee-validate** (the Vue counterpart of react-hook-form; shadcn-vue's `Form` is built on it). zod 4 schemas with i18n keys as messages, `useForm` with `toTypedSchema` from `@/lib/zodSchema`, fields through `FormField`/`FormItem`/`FormControl`/`FormMessage`. No hand-rolled refs and manual checks, even for a one-field dialog.
- API: only through the shared client; check endpoints in `../../docs/api/openapi.yaml`, never invent them. Money is integers in minor units (XOF has none); dates are UTC from the API.
- Security: the backend is the security boundary; no `v-html` with API data; no secrets in `VITE_*`; tokens only in the auth store/API client.
- Light and dark mode, keyboard access and labels on icon-only buttons, for every screen.
- Before reporting done, run `npm run type-check`, `npm run lint`, `npx vitest run`, `npm run build` and report the real results.
- Do not touch `frontend/maagi-ui`, `frontend/maagi-ui-final` or the backend unless asked.
