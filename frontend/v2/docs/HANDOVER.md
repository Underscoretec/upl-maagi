# Handover: v2 catch-up and end-to-end test (2026-12-31)

Written for whoever picks up v2 next, AI agent or developer. It says where the work stands, what to do next, and how this user wants it done. Read `frontend/v2/AGENTS.md` and `frontend/v2/docs/DEVELOPMENT_GUIDE.md` first: they are the coding rules.

## The apps

- **v2** (`frontend/v2`) is the app being built. Branch `feat/launch_scope`.
- **maagi-ui** (`frontend/maagi-ui`) is the live reference app. The backend team keeps adding UI there; it arrives in "Sync with maagi main" commits. When maagi-ui gains a feature, v2 needs it too, **in v2's own layout and components**, not maagi-ui's look.
- **maagi-ui-final** is no longer updated.
- **Backend problems** all go in one file: `frontend/v2/docs/BACKEND_ISSUES.md`. Do not create other lists.

## How this user works

- **Never branch or commit.** The user handles git.
- **Never change the backend**, `frontend/maagi-ui` or `frontend/maagi-ui-final`. A backend problem gets a note in `BACKEND_ISSUES.md`.
- **Check maagi-ui before** calling anything unsupported or asking the user. Read the backend Go code to confirm what an endpoint accepts.
- **Don't invent UI** that maagi-ui doesn't have.
- **Verify before claiming.** Read the code before stating a fact; say "not checked" otherwise.
- **Write in English**: notes, test data and captions. The app itself still needs every string in en **and** fr.
- **Scope is the rental flow.** Tax and sales engagements, the property-tax module and the task board come later.
- v2 rules the user insists on:
  - shadcn-vue components;
  - zod + vee-validate forms;
  - action results in toasts, not notice bars;
  - dialogs and drawers: title in the header, all actions in the footer;
  - short forms in a dialog, long forms on their own page.
- **pnpm only** in `frontend/v2` (`pnpm add` / `pnpm install`). `npm install` once broke the dev server.
- **Ask before outward actions.** Test emails use `@example.com`; never send real email.
- **Stop only processes you started.** The dev server on port **5174** belongs to the user.

## Where the work stands

**Done, not yet committed by the user:** owner screens caught up with maagi-ui's 12-29 sync.
- Owner edit page.
- Owners list: filters, sort, column picker, row menu, bulk "Assign a contact" / "Add to a group" / "Export selected".
- Owner groups tab.
- An independent review of that work, with its fixes:
  - postal address required parts;
  - clearing an estate's deceased details;
  - the list refreshing after a contact change;
  - the group "added" count;
  - the contact-skip rule;
  - phone numbers from unlisted countries keeping their country code.
- Large files split under ~250 lines.

`git status` shows the changed files. Last full check:
- type-check and build pass;
- lint shows only the 4 errors already in `SidebarRail.vue`;
- 1534 of 1536 tests pass. The 2 failures are in lease, property and settings files, and those files pass when run alone.

## Next steps, in order

### 1. Update statuses in `BACKEND_ISSUES.md`

After the last sync these were found changed but are not yet marked:
- fixed: **3** (new owners get an owner account), **16**, **21**, **28**, **39**;
- partly fixed: **29**;
- answered: **50**.

Re-check each on hosted or in the code before marking it, add a row to the "Changes" table, and update "Last updated".

### 2. Rental catch-up from the maagi-ui sync

The sync is commit `702d9189` (2026-12-29). List its files with:

```bash
git show --stat 702d9189 -- frontend/maagi-ui
```

**Some of this already exists in v2.** A 2026-12-30 commit (`d6700b1a`) added a lease renter tax-number step and a payout-held case in approvals. A renter representatives card has been there since 12-23. For each item, compare v2 with maagi-ui first and build only what is missing.

| # | Item | maagi-ui reference | v2 starting point |
|---|---|---|---|
| 2 | Ask for the renter's tax number when a lease is created | `leases/components/RenterTaxNumberPrompt.vue`, `CreateLeaseForm.vue` | `leases/create/components/LeaseRenterTaxNumber.vue` |
| 3 | Legal form and postal address for a new renter during lease create | `leases/components/forms/LeasePartiesForm.vue`, `composables/usePostalAddressSchema.ts` | `leases/create/` |
| 4 | Edit a lease party | `leases/components/LeasePartiesCard.vue` | `leases/components/LeasePartyForm.vue` (already calls `updateLeaseParty`), `LeasePartiesCard.vue` |
| 5 | Tax withholding based on the renter's type | `LeaseRentWithholdingCard.vue`, `createForm/RentWithholdingField.vue` | `leases/components/LeaseWithholdingCard.vue`, `LeaseWithholdingDialog.vue` |
| 6 | Show why an owner's payout is held | `approvals/PaymentCenterApprovalsTab.vue` | `payouts/components/ApprovalsPanel.vue` |
| 7 | Renter postal address, quick-add dialog, representatives | `renters/components/RenterPostalAddressDialog.vue`, `RenterRepresentativesCard.vue`, renter create/edit/detail views | `renters/components/`, `renters/views/` |
| 8 | Filter engagements by owner (`?owner_id=`) from the owner's page | `engagements/components/EngagementForm.vue` | `engagements/` |

All paths are under each app's `src/features/`, except maagi-ui's `composables/`, which sits under `src/`.

The owner work is a good pattern to follow:
- `features/owners/create/` uses the country's UI schemas (`useOwnerCountryLists`) for legal forms, capacities and postal address parts;
- the shared helpers in `features/renters/countryForms.ts` serve both owners and renters.

A feature must not import another feature's components, views or composables. Root files such as `countryForms.ts` and `types.ts` are fine.

### 3. Resume the watched end-to-end test

The user watches this test live in a visible browser, so go slowly and explain each step in plain words before and after doing it.

- **Data:** use realistic data in every field, in English; Indian names with a mix of +91 and +225 phone numbers worked well. The hosted database is test data and may be wiped; report bugs, don't plan data repairs.
- **Login:** ask the user for the test login. Pass it only as environment variables when running a script; never write it into a file.
- **API:** the app runs on the user's dev server (`http://localhost:5174`) against the hosted API `https://dev.api.maagi.utplco.com`.
- **Where to resume:** step 4, a rental engagement for the owner "Estate of the late Rajesh Nair" (owner code P-3NQWG). The owners Ananya Iyer and Mehta & Sons Properties also exist.
- **How:** the previous run drove Chrome for Testing through Playwright's `connectOverCDP('http://localhost:9333')`, using a separate browser profile. That browser has closed and must be started again.
  - Old look-only scripts are in `/private/tmp/claude-502/s/090939547649/scratchpad/e2e/` and may have been cleared.
  - Use only your own tab, and press save or create buttons only when that is the step being tested.

### Later

- Template maker branch `feat/document_editor`:
  - add `tax_statement` and the six tax message types to `catalog.ts`;
  - still unanswered by the user: hide or keep the six extra document kinds.
- Task board / My work: parked with the tax work.

## Before reporting anything done

Run these in `frontend/v2` and report the real results:

```bash
NODE_OPTIONS=--max-old-space-size=4096 npm run type-check
npm run lint
npx vitest run
NODE_OPTIONS=--max-old-space-size=4096 npm run build
```

If a test fails in a file you didn't touch, run that file alone before calling it flaky.
