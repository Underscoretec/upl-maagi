# MAAGI UI v2 — Design System Analysis and Consistency Guide

This document records the current visual system as it exists in the source code, then gives rules for extending it consistently. It is an analysis of the implemented frontend, not a new visual redesign. If a future product/design decision intentionally changes the baseline, update the shared tokens and this guide together rather than introducing page-specific styles.

For project architecture and file ownership, see [folder_structure.md](folder_structure.md). For mandatory implementation and accessibility rules, see [docs/DEVELOPMENT_GUIDE.md](docs/DEVELOPMENT_GUIDE.md) and [AGENTS.md](AGENTS.md).

## Part I — Analysis of the current design

### 1. Visual direction

The implemented agency experience is a restrained, neutral property-management dashboard:

- **Neutral foundation:** near-white/light surfaces in light mode and charcoal surfaces in dark mode.
- **Brand used as an accent:** MAAGI teal by default; an agency can supply its own primary color. Most interface surfaces remain neutral so an agency-specific brand does not recolor the whole application.
- **Clear information hierarchy:** compact workspace navigation, a persistent top bar, page titles, KPI cards, filters and scannable list rows/cards.
- **Low visual ornament:** thin borders, subtle shadows, rounded containers, muted secondary text, and small icon accents rather than heavy gradients or decorative color blocks.
- **Responsive-first behavior:** the agency navigation collapses to an icon rail and becomes a mobile sheet; page content is designed to avoid widening the viewport when tables or long French strings are present.

The agency shell and Owners/Properties pages are the most complete references for this look. Public and authentication layouts are separate shells. Admin and portal routes currently use temporary shared layouts, so they should follow the same tokens when implemented but are not yet mature visual references.

### 2. Layout analysis: agency workspace

The main implemented dashboard frame is composed in `src/workspaces/agency/AgencyLayout.vue`:

1. A page-level muted background frames the workspace.
2. A floating agency sidebar sits at the left. Its configured width is `14rem` (224 CSS pixels); the UI library handles its collapsed icon-rail and mobile-sheet states.
3. A content inset fills the remaining width. At medium breakpoints and above it has small top/right margins, a border, rounded corners, and a subtle shadow. Its background uses the dedicated `workspace` surface token.
4. The agency top bar is `4rem` (64px) high. It contains the sidebar trigger, a wide search-dialog trigger, locale switching, and the theme control.
5. The route content follows below the top bar with horizontal padding (`px-3`, increasing to `sm:px-4`) and bottom spacing.

The sidebar uses the shadcn-vue floating-sidebar pattern. `AgencyNavMain.vue` uses compact 36px navigation rows, grouped/collapsible sections, and an active state supplied by sidebar tokens. The search control opens the command/search dialog; it is not itself a global business-record search implementation.

The list pages share a predictable vertical rhythm: `py-2` page inset, approximately `gap-5` between large sections, KPI cards at the top, then filters, content/loading/error/empty states, and pagination. The owner KPI grid is two columns on narrow screens and four at large widths. Property cards change from a stacked layout to a multi-column layout at `lg`.

This is the current implemented baseline, not a mandate to put a sidebar on public or authentication pages. Each workspace should use the correct shell, while shared controls and visual tokens keep the product coherent.

### 3. Palette and CSS-variable analysis

`src/assets/main.css` is the canonical theme source. It defines CSS custom properties for `:root` (light mode) and `.dark` (dark mode), then exposes them to Tailwind through `@theme inline`. Components use Tailwind semantic utilities generated from those variables.

#### Surface and text roles

| CSS variable                            | Design role                                                      | Typical utility                              |
| --------------------------------------- | ---------------------------------------------------------------- | -------------------------------------------- |
| `--background`                          | App/page base surface                                            | `bg-background`                              |
| `--foreground`                          | Primary text on the page                                         | `text-foreground`                            |
| `--card`, `--card-foreground`           | Raised card surface and its text                                 | `bg-card`, `text-card-foreground`            |
| `--popover`, `--popover-foreground`     | Menus, popovers, dialogs                                         | `bg-popover`, `text-popover-foreground`      |
| `--workspace`                           | Main agency content surface, distinct from the surrounding shell | `bg-workspace`                               |
| `--muted`, `--muted-foreground`         | Quiet fills and secondary text                                   | `bg-muted`, `text-muted-foreground`          |
| `--secondary`, `--secondary-foreground` | Secondary controls/surfaces                                      | `bg-secondary`, `text-secondary-foreground`  |
| `--accent`, `--accent-foreground`       | Hover/focusable menu and control emphasis                        | `bg-accent`, `text-accent-foreground`        |
| `--border`, `--input`, `--ring`         | Dividers, control outlines, focus ring                           | `border-border`, `border-input`, `ring-ring` |

In light mode, the app/page and card surfaces are white, while the agency shell is muted gray and the workspace inset is white. In dark mode, the page is a very dark neutral, cards and sidebar use a lighter charcoal, and `--workspace` is slightly darker than the card/sidebar. This preserves separation between the shell, workspace, and raised controls without a separate hard-coded dark palette in every component.

#### Brand and status colors

| CSS variable                                                                                     | Use                                                                                                                                                                                                                                                                                    | Guidance                                                                                                                                                           |
| ------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `--tag-violet`, `--tag-info`, `--tag-warning`, `--tag-success`, `--tag-danger` (+ `-foreground`) | Solid pale tags of the owner details design (`tag-success` `#DCFCE7`/`#166534` and `tag-danger` `#FEE2E2`/`#991B1B` are the Paid and Rejected expense statuses): Badge variants `tag-violet`, `tag-info`, `tag-warning`, `tag-success`, `tag-danger` and the `info` tone of `CopyChip` | Opt-in, details page only (`OwnerSummaryCard tagged`); same in light and dark. Do not use them for status meaning elsewhere; use success/warning/info/destructive. |
| `--tab-bar`                                                                                      | Background `#F4F4F5` of the pill tab bar (`TabsList` variant `pill`: full radius, 4px padding, 5px gap; dark mode uses `--muted`)                                                                                                                                                      |
| `--text-table`                                                                                   | Font size (13px) of dense data tables, used as `text-table` (the Expenses table)                                                                                                                                                                                                       |
| `--primary-accent`                                                                               | The brand as text and outlines (`Button` variant `outline-primary`): the brand colour, adjusted to at least 4.5:1 on the page                                                                                                                                                          | Defaults to teal `#208981`; overridden by agency branding.                                                                                                         |
| `--destructive-accent`                                                                           | Fixed red `#DB3750` of the "Reject" button (`Button` variant `outline-destructive`)                                                                                                                                                                                                    | Never follows the agency brand; same value in light and dark.                                                                                                      |
| `--primary`, `--primary-foreground`                                                              | Primary action, brand marks, active navigation, brand accents                                                                                                                                                                                                                          | Default to MAAGI teal; both may be overridden by agency branding.                                                                                                  |
| `--success`                                                                                      | Positive/complete status and positive KPI change                                                                                                                                                                                                                                       | Do not use as a general decorative color.                                                                                                                          |
| `--warning`                                                                                      | Caution, pending attention, risk                                                                                                                                                                                                                                                       | Pair with text/meaning; never communicate warning by color alone.                                                                                                  |
| `--info`                                                                                         | Informational state                                                                                                                                                                                                                                                                    | Reserve for informational UI, not arbitrary decoration.                                                                                                            |
| `--destructive`                                                                                  | Destructive actions, errors, negative status                                                                                                                                                                                                                                           | Use for destructive/error meaning only.                                                                                                                            |
| `--violet`                                                                                       | Existing category/accent token                                                                                                                                                                                                                                                         | Use only where product semantics call for the corresponding category; do not make it a second brand color.                                                         |
| `--chart-1` … `--chart-5`                                                                        | Chart series palette                                                                                                                                                                                                                                                                   | Use for data series with labels/legends; maintain distinguishability in both themes.                                                                               |

The current default brand is MAAGI teal (`#2f6b5e` in light mode and `#59897e` in dark mode). These literals belong to the palette implementation, not to page templates. An agency brand is computed in `src/lib/brand.ts`; the runtime override changes only `--primary`, `--primary-foreground` and `--primary-accent` in each theme. Ring, sidebar active styling, and tints derive from those variables. Status colors intentionally remain independent of agency branding.

#### Radius, typography, and focus

- `--radius` is `0.625rem` (10px). `@theme inline` derives the Tailwind radius scale (`sm`, `md`, `lg`, and larger sizes) from it; common cards use `rounded-xl` (the derived 1.4× radius).
- The design declares Geist Variable as the sans font through `--font-sans`; `--font-heading` aliases it. Use the same family for headings and body copy unless an approved system-wide typography change is made.
- Typical hierarchy in the agency shell is a `text-2xl` semibold page heading, `text-base` main navigation/row headings, `text-sm` supporting/list text, and `text-xs` compact metadata. KPI values use larger numerals, tight tracking, and tabular numerals where appropriate.
- Base elements receive a border token and a visible ring treatment from the `@layer base` rule. Focus styles must remain visible; do not remove outlines/rings to make components look cleaner.

### 4. Component and page patterns observed

- **Cards:** shared shadcn card primitives use `bg-card`, a subtle foreground ring, and rounded corners. KPI `StatCard.vue` uses a compact border/surface treatment and a muted circular icon container.
- **Lists:** Owners uses a table, Properties uses semantic property articles separated by borders. Both use the same general hierarchy: heading/identity first, supporting metadata muted, status represented with labeled badges, actions at the edge, and pagination below.
- **Loading and feedback:** page-level alert components communicate errors/success; skeletons match property-row structure; filtered and unfiltered empty states offer different guidance. A list should preserve these states rather than rendering a blank area.
- **Actions:** shadcn-vue Button variants centralize action appearance. Icon-only controls use localized accessible names. Destructive actions should use destructive styling only when the action is truly destructive.
- **Badges:** `Badge` supports shared variants. Feature-specific status-to-variant mapping belongs in the feature display helper (for example `src/features/properties/display.ts`), not as repeated raw color classes in each row.
- **Responsive content:** grids and row layouts use responsive breakpoints; `min-w-0` and `minmax(0, 1fr)` are used to keep long content inside its column. Tables should scroll within their container rather than expanding the whole page.

### 5. Consistency risks and observations

These are findings from the current code, not an instruction to silently redesign it:

1. **Token source is clear, but the palette contains raw values:** raw color values in `main.css` define the shared design tokens and are expected there. Similar values in individual page components would fragment the palette and should be avoided.
2. **The startup screen duplicates palette values:** `index.html` has pre-app CSS fallbacks so the boot screen can render before the app stylesheet loads. If the default brand colors change, update these fallbacks and the runtime brand bootstrap together with `main.css`.
3. **Font import duplication:** `main.css` imports both Google Fonts and the bundled `@fontsource-variable/geist` package, while its comment and README describe a self-hosted font. Confirm the desired source and remove the duplicate in a separate implementation change; do not add another font source per page.
4. **Workspace maturity differs:** agency is the visual baseline. Admin, portals, public, and auth are separate or temporary shells and should adopt shared tokens as they are developed rather than copying the agency shell wholesale.
5. **Status and placeholder data need semantic care:** existing owner KPI and property activity cards include placeholders. A visually polished display must still label or remove placeholder values when those screens are connected to real endpoints; do not treat static values as a design-system source.

## Part II — Rules for maintaining visual consistency

### 6. Source-of-truth rules

1. **Palette:** add or change shared color values in `src/assets/main.css`, in both `:root` and `.dark`. Never add page-local raw colors or Tailwind named color utilities such as `text-teal-700` / `bg-white` for product styling.
2. **Tailwind mapping:** whenever a new semantic CSS variable is added, expose it through `@theme inline` as a `--color-*` mapping before using the matching utility class.
3. **Runtime agency brand:** only `--primary`, `--primary-foreground` and `--primary-accent` are runtime-overridden today. Any expansion of dynamic branding must be intentional, tested in both modes, and coordinated with `src/lib/brand.ts` and the pre-paint script in `index.html`.
4. **Tokens over mode-specific patches:** prefer a semantic class such as `bg-card`, `text-muted-foreground`, or `border-border`. Add explicit `dark:` styling only for a real structural exception that cannot be represented by the semantic token.
5. **Components:** use existing primitives from `src/components/ui/` and app-wide patterns from `src/components/`. Put feature-only patterns inside that feature. Shared variants belong in the primitive/component implementation (for example a `Badge` variant), not duplicated long class lists.
6. **Keep the design documentation aligned:** when changing shared tokens, radius scale, typography, shell measurements, or global component conventions, update this document and relevant tests/screenshots in the same change.

### 7. Color application rules

- Use `bg-background` for app/page foundations, `bg-workspace` for the agency main inset, `bg-card` for elevated content, and `bg-muted` for subtle neutral fills. Do not select among them by hard-coding light/dark colors.
- Use `text-foreground` for essential copy and `text-muted-foreground` for supporting copy, metadata, and secondary labels. Keep important values, labels, and actions readable in both themes.
- Use `bg-primary`/`text-primary-foreground` for genuine primary actions and brand anchors, not for every clickable control. Use Button variants for standard actions.
- Use success/warning/info/destructive only to communicate those meanings. Status must also include understandable text or an icon/label; color is never the sole carrier of meaning.
- For a new semantic color: define light and dark values, name its role (not the specific hue), add its Tailwind mapping, assess text and non-text contrast, and update any runtime/boot behavior that relies on it.
- Verify agency branding with at least one non-default test color and test it in light and dark mode. Ensure body text, foreground on primary, focus rings, active navigation, and status colors remain distinguishable.

### 7a. Buttons

- There is one button: `src/components/ui/button` (`Button`). Do not hand-build a button from `<button>` plus classes, and do not repeat `rounded-*`, colour or border classes on it.
- **Variants** (all from tokens): `default` (filled `--primary`), `outline`, `secondary`, `ghost`, `destructive` (tinted), `link`, plus `outline-primary` (outline and text in `--primary-accent`, the agency brand made readable as text, e.g. "Email") and `outline-destructive` (outline and text in the fixed `--destructive-accent` red `#DB3750`, e.g. "Reject") and `solid-primary` (filled `--primary` with `--primary-foreground` text and a hover, e.g. "Approve").
- **Sizes:** use the existing `xs`, `sm`, `default`, `lg` and icon sizes. Small action buttons in rows and cards use `sm`.
- **Shape:** the default radius follows `--radius`. A screen that wants the pill of the designs sets `shape="pill"`, which uses the `--radius-button` token in `main.css`. The pill is opt-in per screen (today: the owner details page); change the token, never the pages. It is applied through `[data-shape=pill]`, so it wins over each size's own radius.
- A control the design shows but the API cannot do yet uses `ComingSoonButton` (a disabled pill with a tooltip), never a custom disabled style.

### 8. Layout and spacing rules

- Keep workspace composition in the workspace layout, not repeated inside each feature page. For the agency workspace, preserve the floating sidebar + inset content arrangement unless the design is deliberately revised.
- Keep the topbar controls and page-content start aligned. Use the shared page padding/section rhythm where practical; do not introduce unrelated per-screen page widths or margins.
- Build mobile-first. At 360px wide, controls must fit or wrap; cards/grids must collapse gracefully; horizontal overflow is confined to the table/list region that needs it.
- Use `min-w-0`, flexible tracks such as `minmax(0, 1fr)`, and text wrapping/truncation deliberately. Do not set fixed widths on translated text. French may be 20–30% longer than English.
- Reuse existing primitives for cards, buttons, tabs, dialogs, tables, skeletons, and tooltips. Use spacing and border tokens/classes consistently; avoid arbitrary `style` values for layout when Tailwind can express the same design.
- On responsive changes, preserve functional priority: primary page task first, filters/actions available without clipping, and sidebar accessible as a sheet on small screens.

### 9. Typography, icons, and data density

- Use Geist and a consistent hierarchy rather than custom font families/weights per page. Headings should establish page/section hierarchy; metadata remains secondary but readable.
- Use icons from `@lucide/vue`, imported by name. Match the size and visual weight of neighboring controls; icons supplement labels and never replace a translated accessible name.
- Use tabular numerals for KPIs, counts, currency, and aligned numeric columns. Format numbers, dates, and money through `src/lib/format.ts` with the active locale.
- Keep dashboard density scannable: one KPI row, one clear filter/action area, then the main list. Avoid nested cards around every row when a simple divider-based list is clearer.
- Use status badges consistently across list/detail contexts; centralize feature-specific mapping and labels.

### 10. Interaction, accessibility, and state patterns

- Preserve visible keyboard focus and semantic controls. Use real buttons for actions and links/router links for navigation. Dialogs/menus should use the shared Reka/shadcn primitives.
- Icon-only buttons require translated `aria-label`s; on desktop, include the appropriate tooltip where the component pattern calls for it.
- Provide loading, empty, and recoverable error states for data-driven screens. Skeletons should match the final layout; use a spinner only for a pending button action.
- Do not use color alone for active, success, warning, or error state. Ensure badges include text and alerts are announced appropriately.
- Respect reduced-motion preferences. Avoid adding decorative movement that competes with the information hierarchy.
- Check light and dark themes, keyboard-only navigation, and translated EN/FR layouts for every new or materially changed screen.

### 11. New screen review checklist

Before considering a screen consistent with the system, verify:

- [ ] Correct route/workspace layout is used; agency-only structure is not copied into public/auth pages.
- [ ] All colors use semantic tokens and work in both `:root` and `.dark` themes.
- [ ] Agency brand affects intended primary accents only and status semantics remain intact.
- [ ] Existing shadcn/app components and spacing patterns were reused where suitable.
- [ ] Typography, headings, card/list density, borders, radii, and icon sizing match neighboring screens.
- [ ] Layout works at 360px, tablet, and desktop; long French labels wrap without widening the viewport.
- [ ] Focus, labels, icon-only names, contrast, status text, and reduced motion are addressed.
- [ ] Loading, empty, error, and success states follow the same visual language.
- [ ] Theme/brand changes did not introduce raw colors in page templates or stale startup-screen colors.
