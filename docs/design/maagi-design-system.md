# MAAGI Design System

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-12-20 | First cut: self-hosted Inter, tokens, 12 base components, `/design-system` style guide, global class uplift |
| 0.2 | 2026-12-28 | `DsProgressBar` (segmented bar) and `DsAlert` (banner with an action); actions use icons or icon + text |

## 1. Principles

1. **Crisp, not decorated.** White cards, hairline borders, one blue. Colour carries meaning (status, selection), never decoration.
2. **One way to do each thing.** One button, one badge, one input height (44 px). If a screen needs a variant, add it to the system.
3. **Compact but generous.** 8 px grid; 20 px card padding; 16-24 px between blocks.
4. **Accessible by default.** Visible focus rings, 4.5:1 text contrast, labelled controls, colour never the only signal.
5. **Localised.** Every visible string goes through i18n (EN and FR). DS components take text as props/slots and never hard-code copy.

Reference looks: Owners dashboard mock, Owner Implementation and Owner Onboarding v2 PDFs.

## 2. Typography

Font: **Inter Variable**, self-hosted (`@fontsource-variable/inter`, latin + latin-ext subsets, declared in `src/assets/fonts.css`, no CDN request). Covers French accents, the euro sign and tabular figures.

| Role | Tailwind class | Size / line | Weight | Use |
|------|----------------|-------------|--------|-----|
| Page title | `text-page-title` | 24 / 32 | 700 | One `h1` per page |
| Section title | `text-section-title` | 18 / 28 | 600 | Sections, drawer titles |
| Card title | `text-card-title` | 15 / 22 | 600 | Card headers, empty-state titles |
| Body | `text-body` | 14 / 22 | 400 | Default text, inputs |
| Small | `text-small` | 13 / 20 | 400 | Table cells, helper text |
| Caption | `text-caption` | 12 / 16 | 500 | Labels, badges, table headers |

Amounts and any right-aligned number column use `tabular-nums` (or `.tabular`) so digits align. Opt in per column; it is not global because tabular digits are wider.

## 3. Tokens

Defined in `tailwind.config.js` (`theme.extend`) and mirrored as CSS variables (`--ds-*`) in `src/assets/base.css` for non-Tailwind code. Existing keys (`primary`, `secondary`, `success`, `warning`, `danger`, shadows) keep working.

| Token | Tailwind | CSS variable | Value |
|-------|----------|--------------|-------|
| Primary | `primary-600` (hover `700`, soft `50`) | `--ds-primary`, `--ds-primary-soft` | #2563EB / #1D4ED8 / #EFF6FF |
| Text | `text-ink` / `-ink-muted` / `-ink-subtle` | `--ds-text`, `-muted`, `-subtle` | #0F172A / #475569 / #64748B |
| Border | `border-line` (`line-strong`) | `--ds-border` | #E2E8F0 (#CBD5E1) |
| Surface | `bg-white`, `bg-surface-muted`, `bg-surface-selected` | `--ds-surface*`, `--ds-selected` | #FFF / #F8FAFC / #EFF6FF |
| Success | `success-50` bg, `success-700` text, `600` strong | `--ds-success(-soft)` | #F0FDF4 / #15803D |
| Warning | `warning-50`, `warning-700` | `--ds-warning(-soft)` | #FFFBEB / #B45309 |
| Danger | `danger-50`, `danger-700`, `600` strong | `--ds-danger(-soft)` | #FEF2F2 / #B91C1C |
| Info | `info-50`, `info-700` | `--ds-info(-soft)` | #EFF6FF / #1D4ED8 |
| Category tints | `bg-tint-{hue}-bg text-tint-{hue}-fg` for blue, violet, teal, amber, rose, emerald, orange, slate | n/a | soft bg, dark fg |
| Radius | `rounded-sm/md/lg/xl` | `--ds-radius-*` | 6 / 8 / 10 / 12 px |
| Shadow | `shadow-card`, `shadow-popover`, `shadow-drawer` | n/a | subtle / menu / side panel |
| Control height | `h-control`, `h-control-sm` | `--ds-control-height(-sm)` | 44 / 36 px |

Spacing: card padding `p-5`; gaps `gap-2` (controls), `gap-4` (fields), `gap-6`/`space-y-6` (blocks); page gutter `px-6`.

## 4. Components (`src/shared/components/ds/`)

Import from `@/shared/components/ds`. See them live at `/design-system` (agency admins).

| Component | Purpose and rules |
|-----------|-------------------|
| `DsButton` | `variant` primary / secondary / ghost / danger; `size` md (44) / sm (36); slots `icon`, `trailing`; `loading` sets `aria-busy` and blocks clicks. One primary per view. Destructive actions use danger and a confirm dialog. |
| `DsIconButton` | Icon only; `label` is required (aria-label and tooltip). |
| `DsBadge` / `DsPill` | Soft pill. Tones `neutral info success warning danger` are status; the 8 tints are categories. Always include text. `dot` adds a status dot. |
| `DsCard` | Surface with optional header (`title`, `subtitle`, `actions`), body, `footer`. `padding="none"` for tables. Exposes `el` (root element) so a parent can measure it: `cardRef.value?.el`. Use it for every overview card, including those with their own header actions. |
| `DsKpiTile` | Label, big tabular value, `icon` slot. `interactive` makes it a toggle button (`selected`, `aria-pressed`, emits `select`). `action` is a value-less link tile (icon, label, chevron, button; `short-label` under 640 px; `selected` rotates the chevron). `compact` (or `compact="mobile"`, only under 640 px) gives the tight layout for a one-row scrollable strip. |
| `DsPageHeader` | The `h1`, subtitle, `eyebrow` (breadcrumbs), `actions`. |
| `DsDrawer` | Right panel (`size` sm 400 default, md 440, lg 560), `subtitle`, `testid` on the panel, `v-model`, focus trap, Escape and scrim close, focus restored. Pass translated `close-label`. Put `data-autofocus` on the control to focus first. |
| `DsField` + `DsInput` | Label, hint, error (role=alert); wires `for`, `aria-describedby`, `aria-invalid` automatically. For other controls use the scoped slot `{ id, describedBy, invalid }`. |
| `DsEmptyState` | Icon, title, description, actions. |
| `DsDialog` | Centred modal on desktop, bottom sheet under 640 px (`open`, `title`, `subtitle`, `size` sm/md/lg, `testid`, `close-label`; slots default and `footer`). Same a11y as the drawer (labelled by title, focus trap, Escape, focus restored) plus page scroll lock. Emits `update:open` and `close`. |
| `DsTabs` | Tablist with roving tabindex and arrow/Home/End keys. Each tab can carry an `icon` (component) and a `count` badge. Panels are the caller's (`ds-panel-{value}`). |
| `DsProgressBar` | Segmented bar (`segments`: value, tone success/warning/neutral/danger/info, label; optional `total`). An image with `label` as accessible name; put a clickable legend next to it. Used for coverage. |
| `DsAlert` | Banner for something to act on: `title`, description in the default slot, one button in `actions`. Tones warning (default), danger, info. |

Do not duplicate: **selects** use `ui/SelectMenu.vue` (the DS select); **confirmations** use the existing `confirmDialog` / `promptDialog`; never native `alert/confirm/prompt`.

## 5. Global classes (compatibility layer)

`src/assets/main.css` maps the legacy classes to the tokens so unmigrated screens get the new look: `.btn*` (10 px radius, focus-visible ring), `.card` (1 px #E2E8F0 border, 12 px radius, card shadow), `.input`/`.input-error` (#E2E8F0 border, 10 px radius, soft focus ring), `.label`. Native inputs now use weight 400 and slate-900 text. Sizes and paddings are unchanged, so layouts do not move. New code should use `Ds*` components, not these classes.

## 6. Do and don't

| Do | Don't |
|----|-------|
| Use `text-page-title` etc. | Use arbitrary `text-[17px]` or `font-extrabold` |
| `border-line`, `rounded-lg`, `shadow-card` | `border-gray-300`, `rounded-[7px]`, ad-hoc shadows |
| Status via `DsBadge tone=...` | Hand-made `bg-green-100 text-green-800` spans |
| `h-control` (44) for inputs and buttons, `h-control-sm` in dense toolbars | Mix 38/40/42 px heights |
| Hex only via tokens or `--ds-*` | Hard-code `#111827` or `#e5e7eb` |
| Put text in i18n (EN and FR) | Hard-code English in a component |
| Row actions as `DsIconButton` (label = tooltip) or icon + text for the main one; give the actions column a header | Text-only action links, whose width changes with the language |

## 7. Adopting in a screen

1. Replace the title block with `DsPageHeader`; actions go in its slot.
2. Wrap sections in `DsCard`; tables inside `DsCard padding="none"`.
3. Swap buttons for `DsButton`/`DsIconButton`, status spans for `DsBadge`, KPI blocks for `DsKpiTile`.
4. Wrap each form control in `DsField` (+ `DsInput` / `SelectMenu`).
5. Add `tabular-nums` to amount cells.
6. Check at 1440 and 390 px; add or update unit tests; keep both locale files in sync.

Suggested order: Owners (in progress elsewhere), Leases list, Renters list, Payment Center, Invoices, Properties, Overview KPIs, Settings/Configuration forms, auth/login, then modals (move to `DsDrawer` or `DsDialog`).
