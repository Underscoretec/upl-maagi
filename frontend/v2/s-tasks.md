# Satyajit's tasks: 9-day plan (frontend/v2)

Each day lists the screens to build, the routes and the API calls they use. Every API call links to its section in the API reference.

- **API reference:** <https://dev.api.maagi.utplco.com/api-docs> (ReDoc). The raw spec is <https://dev.api.maagi.utplco.com/openapi.yaml>. The repo copy `docs/api/openapi.yaml` is out of date; use the live one.
- **Base path:** `/api/v1` (the Vite dev server proxies `/api`). Every call goes through `src/lib/api` (`api.get/post/put/patch/delete`, `toPaginated`).
- **Section links** are full URLs, `https://dev.api.maagi.utplco.com/api-docs#tag/<Tag-Name>`. A single endpoint is `…/api-docs#tag/<Tag-Name>/paths/~1path~1{id}/verb`, e.g. `https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Management/paths/~1owners~1{id}/get`.
- **Rules:** follow [docs/DEVELOPMENT_GUIDE.md](docs/DEVELOPMENT_GUIDE.md). In short: one feature folder per area (`api.ts`, `types.ts`, `schemas.ts`, `components/`, `views/`), TanStack Query for server data, vee-validate + zod for forms, EN and FR strings in `src/locales/{en,fr}`, light and dark mode, named routes, filters in the query string.
- **Terms:** "tenant" in the API is an _agency_. The person renting is a _renter_. Never write "tenant" in the UI for a renter.
- **Menu and routes:** pages are declared in `src/workspaces/agency/navigation.ts`. A page not built yet renders `ComingSoonView`. To ship a page, add it to `BUILT` in `src/workspaces/agency/routes.ts`, or add a hidden route (like `owners/new`) with `meta.permissions` and `navRoute`.

## Schedule

| Day | Task                                 | Agency route(s)                                                                   | Feature folder                             |
| --- | ------------------------------------ | --------------------------------------------------------------------------------- | ------------------------------------------ |
| D1  | Owners: edit, list, search, details  | `owners`, `owners/:id`, `owners/:id/edit`                                         | `features/owners`                          |
| D2  | Engagements: create, edit, list      | `engagements`, `engagements/new`, `engagements/:id/edit`                          | `features/engagements`                     |
| D3  | Renters: onboard, edit, list, detail | `renters`, `renters/new`, `renters/:id`, `renters/:id/edit`                       | `features/renters`                         |
| D4  | Tax Centre and Tax Documents         | `tax`, `tax/documents`                                                            | `features/tax`                             |
| D5  | Invoices, Advances                   | `finance/invoices`, owner advances                                                | `features/invoices`, `features/advances`   |
| D6  | Ledgers                              | `finance/ledger`                                                                  | `features/ledger`                          |
| D7  | Vendors, Maintenance                 | `operations/vendors`, `operations/maintenance`, `operations/maintenance/requests` | `features/vendors`, `features/maintenance` |
| D8  | Fix bugs                             |                                                                                   |                                            |
| D9  | Fix bugs                             |                                                                                   |                                            |

Responses use the standard wrapper. Lists are paginated `{ items, total, page, page_size }` and are read with `toPaginated`. Money is an integer in XOF minor units. Format it with `src/lib/format.ts`, never by hand. Dates are ISO 8601 strings.

---

## D1: Owners (edit, list, search, details)

**State today.** The list (`OwnersListView`), create (`OwnerCreateView`) and edit (`OwnerEditView`) screens exist, and so do `listOwners`, `getOwner` and `createOwner` in `src/features/owners/api.ts`. Still to do: finish edit, add real search, and build the **details** page.

**Permissions.** `owners:create`, `owners:write` (edit). Add `owners:view` or the existing read permission to the new details route.

### Screens

1. **List** (`agency.owners`). Table or cards, KPI cards, status filter pills, search box, pagination. Search, status and page live in the query string.
2. **Search.** The search box filters the list through `search` (name, company, email, owner code). Add the ⌘K quick search with `POST /search/owners`.
3. **Details** (`agency.owners.detail`, `owners/:id`). Header with name, code (`CopyChip`), status and actions. Tabs:
   - **Overview**: contact, address, verification status.
   - **Properties**: the owner's properties and their stats.
   - **Bank accounts**: list, add, edit, delete.
   - **Documents**: list and upload.
   - **Advances** (D5 reuses this tab).
   - **Analytics**: small KPI block.
4. **Edit** (`agency.owners.edit`). Reuse `OwnerFormFields`. Send only changed fields. Handle 409 and 422 errors through `src/lib/api/errors.ts`.
5. **Actions menu** on the details page: send the portal invitation, verify or reject the profile, verify or reject the ID.

### API

| UI need                                    | Call                                                                                                                                                                   | Section                                                             |
| ------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------- |
| List and filter                            | `GET /owners` (`page`, `page_size`, `search`, `status`, `verification_status`, `id_verification_status`)                                                               | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Management>    |
| Details                                    | `GET /owners/{id}` (sensitive fields masked)                                                                                                                           | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Management>    |
| Unmasked details (permission-gated reveal) | `GET /owners/{id}/full`                                                                                                                                                | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Management>    |
| Create                                     | `POST /owners`                                                                                                                                                         | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Management>    |
| Edit                                       | `PUT /owners/{id}` (full body)                                                                                                                                         | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Management>    |
| Actions                                    | `PATCH /owners/{id}` with `{ "action": "verify" \| "reject" \| "verify_identity" \| "reject_identity" }`                                                               | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Management>    |
| Bulk status                                | `PATCH /owners/bulk-status`                                                                                                                                            | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Management>    |
| Delete                                     | `DELETE /owners/{id}`                                                                                                                                                  | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Management>    |
| Find by code                               | `GET /owners/codes/{code}`                                                                                                                                             | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Management>    |
| Send portal invite                         | `POST /owners/{id}/send-invitation`                                                                                                                                    | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Management>    |
| Analytics                                  | `GET /owners/{id}/analytics`                                                                                                                                           | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Management>    |
| Properties tab                             | `GET /owners/{id}/properties`, `GET /owners/{id}/properties/stats`                                                                                                     | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Properties>    |
| Bank accounts                              | `GET/POST /owners/{id}/bank-accounts`, `PATCH/DELETE /owners/{id}/bank-accounts/{account_id}`, `GET /owners/{id}/bank-accounts/full`                                   | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Bank-Accounts> |
| Documents                                  | `GET/POST /owners/{id}/documents`                                                                                                                                      | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Documents>     |
| Owner groups (optional)                    | `GET/POST /owners/groups`, `GET/PUT/DELETE /owners/groups/{group_id}`, `POST /owners/groups/{group_id}/members`, `DELETE /owners/groups/{group_id}/members/{owner_id}` | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Groups>        |
| ⌘K search                                  | `POST /search/owners`, `GET /search/suggestions`                                                                                                                       | <https://dev.api.maagi.utplco.com/api-docs#tag/Search>              |

The `verify`, `reject` and `identity/*` POST routes are **deprecated**. Use `PATCH /owners/{id}` with an `action`.

### Owner details page: APIs used by the current UI

Found by reading the current app (`maagi-ui`, `OwnerDetailView.vue` and what it loads). This is the baseline the v2 details page must match or improve. "v2 call" is what to use in v2; check each one against the live OpenAPI spec before building.

| Page area                        | Current UI call                                                                                                                                                             | v2 call                                                           | Notes                                                                                                                                                                                                                                                                       |
| -------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Load owner (header, Overview)    | `GET /owners/{id}`                                                                                                                                                          | `GET /owners/{id}`                                                | Fields read: names, company, manager, phones, `owner_type`, `status`, `verification_status`, `invitation_status`, linked user, address, tax info (`taxManagementPreference`, default commission type and value), identity numbers, `owner_code`, created, updated, version. |
| Identity documents card          | the same `GET /owners/{id}` (numbers shown in plain text)                                                                                                                   | `GET /owners/{id}` masked, reveal through `GET /owners/{id}/full` | The old UI never masks. v2 masks by default and reveals only with permission.                                                                                                                                                                                               |
| Send or resend portal invite     | `POST /owners/{id}/send-invitation`                                                                                                                                         | `POST /owners/{id}/send-invitation`                               | Then set the invitation status to `pending`. Hide the button once the owner has a linked user.                                                                                                                                                                              |
| Deactivate (with reason)         | `PUT /owners/{id}` with `{ status: 'inactive', ... }`                                                                                                                       | confirm in the spec (`PUT` or `PATCH`)                            | The reason is sent in the body.                                                                                                                                                                                                                                             |
| Reactivate                       | `PUT /owners/{id}` with `{ status: 'active' }`                                                                                                                              | confirm in the spec                                               |                                                                                                                                                                                                                                                                             |
| Delete (with reason)             | `DELETE /owners/{id}` with the reason as a query param                                                                                                                      | `DELETE /owners/{id}`                                             | Then go back to the list.                                                                                                                                                                                                                                                   |
| Verify or reject profile and ID  | not on the old details page                                                                                                                                                 | `PATCH /owners/{id}` with `action`                                | New in v2 (the actions menu).                                                                                                                                                                                                                                               |
| Properties tab: stats            | `GET /properties/owner/{id}/stats`                                                                                                                                          | `GET /owners/{id}/properties/stats`                               | The old path is the legacy one.                                                                                                                                                                                                                                             |
| Properties tab: list             | `GET /owners/{id}/properties?limit=1000`                                                                                                                                    | `GET /owners/{id}/properties` (paginated)                         | Old UI loads up to 1000 rows and pages them on the client. v2 pages on the server.                                                                                                                                                                                          |
| Expenses tab                     | `GET /expenses?bearer_id={id}&bearer_type=owner` (plus status filters, pagination)                                                                                          | same, or the owner-scoped endpoint if the spec has one            | The old UI embeds the whole expense list screen with a pre-filter. Actions on it depend on the expense permissions.                                                                                                                                                         |
| Bank accounts tab                | `GET /owners/{id}/bank-accounts/full`, `POST /owners/{id}/bank-accounts`, `PATCH /owners/{id}/bank-accounts/{account_id}`, `DELETE /owners/{id}/bank-accounts/{account_id}` | same                                                              | The bank picker uses `GET /banks?country=CI` and `GET /banks/search`.                                                                                                                                                                                                       |
| Bank accounts summary (Overview) | `GET /owners/{id}/bank-accounts` (masked)                                                                                                                                   | same                                                              | The old UI shows this card and the full tab at once. v2 can keep only the tab, or the card as a shortcut.                                                                                                                                                                   |

**Not on the old details page, but planned for v2:** Documents (`/owners/{id}/documents`), Advances, Analytics (`/owners/{id}/analytics`). The old UI has them elsewhere, or not at all.

**Tabs in the old page:** Overview, Properties, Expenses, Bank accounts. v2 adds Documents, Advances and Analytics.

**Old-UI problems to avoid in v2:** the hardcoded company-type list (`corporate`, `company`, ...) is repeated in three places and `corporate` is not a real owner type. Use one display helper (`features/owners/display.ts`). The old page has no permission guards on delete and deactivate. Gate every action with `meta.permissions` and `PermissionGuard`.

### Done when

- [ ] The list filters by status and search, and the page is shareable by URL.
- [ ] The details page has all tabs, with loading, empty and error states.
- [ ] Edit saves, shows server validation errors on the matching fields, and warns before leaving unsaved changes (`useLeaveGuard`).
- [ ] EN and FR strings, light and dark, 360 px layout, unit test for the payload mapper.

---

## D2: Engagements (create, edit, list)

An _engagement_ is the management mandate between an agency and an owner for a property. It has a type, a commission rate and a period.

**Routes.** `agency.engagements` (the menu entry exists), `agency.engagements.new`, `agency.engagements.edit`. Add a detail drawer or page if time allows.

### Screens

1. **List.** Filters by type, status, property and owner. KPI cards from the statistics endpoint. Row actions: edit, activate, pause, close.
2. **Create.** Pick the property (the properties picker from `features/properties`, exposed through its `index.ts`) and the owner (`listOwnerDirectory`). Then fill in type, start and end dates, commission rate and notes. `property_id` and `engagement_type` are required.
3. **Edit.** `start_date`, `end_date`, `commission_rate`, `notes`, `metadata`. The type, property and owner are read-only after creation.
4. **Property page link.** The property detail shows its engagements through `GET /properties/{id}/engagements`.

### API

| UI need                            | Call                                                                                                                                                                                   | Section                                                                                                                               |
| ---------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| List                               | `GET /engagements` (`offset`, `limit`, `type`, `status`, `property_id`, `owner_id`). It paginates by offset and limit, not by page.                                                    | <https://dev.api.maagi.utplco.com/api-docs#tag/Engagement-Management>                                                                 |
| KPI cards                          | `GET /engagements/statistics`                                                                                                                                                          | <https://dev.api.maagi.utplco.com/api-docs#tag/Engagement-Management>                                                                 |
| Details                            | `GET /engagements/{id}`                                                                                                                                                                | <https://dev.api.maagi.utplco.com/api-docs#tag/Engagement-Management>                                                                 |
| Create                             | `POST /engagements` with `{ property_id*, engagement_type*, owner_id, start_date, end_date, commission_rate, metadata, notes }`                                                        | <https://dev.api.maagi.utplco.com/api-docs#tag/Engagement-Management>                                                                 |
| Edit                               | `PATCH /engagements/{id}` with `{ start_date, end_date, commission_rate, metadata, notes }`                                                                                            | <https://dev.api.maagi.utplco.com/api-docs#tag/Engagement-Management>                                                                 |
| Lifecycle (activate, pause, close) | `PATCH /engagements/{id}` with an `action`. The older `POST /engagements/{id}/activate`, `/pause` and `/close` are deprecated. Check the exact action names in the spec before wiring. | <https://dev.api.maagi.utplco.com/api-docs#tag/Engagement-Lifecycle>                                                                  |
| By property                        | `GET /properties/{id}/engagements`                                                                                                                                                     | <https://dev.api.maagi.utplco.com/api-docs#tag/Engagement-Management>                                                                 |
| Pickers                            | `GET /properties`, `GET /owners`                                                                                                                                                       | <https://dev.api.maagi.utplco.com/api-docs#tag/Property-Management>, <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Management> |

The list uses `offset` and `limit`, so convert from the UI's page number: `offset = (page - 1) * limit`.

### Done when

- [ ] Create validates the commission rate (0–100) and that the end date is after the start date.
- [ ] The list shows the owner and property names (the lookup cache `useOwnerNames` already exists).
- [ ] Status changes ask for confirmation and refresh the list.
- [ ] Translations, tests and dark mode as in D1.

---

## D3: Renters (onboard, edit, list, detail)

Onboarding a renter has several steps, matching the API: basics, identity, employment, financial, preferences, references, rental history and documents.

**Routes.** `agency.renters` (in the menu), `agency.renters.new` (stepper), `agency.renters.detail`, `agency.renters.edit`.

### Screens

1. **List.** Search, verification filter pills (all, verified, pending), pagination, CSV export button.
2. **Onboard (stepper).** Reuse the pattern of `features/properties/create` (`CreateStepper`). Create the renter on step 1, then save each later step on its own so a user can leave and resume.
   - Step 1, basics: `POST /renters`.
   - Step 2, identity: `PUT /renters/{id}/identity`.
   - Step 3, employment: `PUT /renters/{id}/employment`.
   - Step 4, financial: `PUT /renters/{id}/financial`.
   - Step 5, preferences: `PUT /renters/{id}/preferences`.
   - Step 6, references and rental history: `POST /renters/{id}/references`, `POST /renters/{id}/rental-history`.
   - Step 7, documents: `POST /renters/{id}/documents`.
   - Last, optionally invite the renter to the portal.
3. **Detail.** Tabs: Profile, Identity (masked, with a reveal action), Documents, Invoices, Account statement, Lease eligibility.
4. **Edit.** Basic fields through `PUT /renters/{id}`. The other sections reuse the stepper forms.
5. **Verification.** Verify or reject the renter, and verify or reject the identity. Show the "pending verification" queue.

### API

| UI need                     | Call                                                                                                                                                                               | Section                                                            |
| --------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| List                        | `GET /renters` (`page`, `page_size`, `verification_status`, `id_verification_status`)                                                                                              | <https://dev.api.maagi.utplco.com/api-docs#tag/Renters>            |
| Verified list, pending list | `GET /renters/verified`, `GET /renters/pending-verification`                                                                                                                       | <https://dev.api.maagi.utplco.com/api-docs#tag/Renters>            |
| CSV export                  | `GET /renters/export`                                                                                                                                                              | <https://dev.api.maagi.utplco.com/api-docs#tag/Renters>            |
| Details                     | `GET /renters/{id}`, `GET /renters/by-user/{user_id}`, `GET /renters/codes/{code}`                                                                                                 | <https://dev.api.maagi.utplco.com/api-docs#tag/Renters>            |
| Create                      | `POST /renters` with `{ user_id*, first_name*, last_name*, email*, phone*, secondary_phone, date_of_birth }`                                                                       | <https://dev.api.maagi.utplco.com/api-docs#tag/Renters>            |
| Edit                        | `PUT /renters/{id}`                                                                                                                                                                | <https://dev.api.maagi.utplco.com/api-docs#tag/Renters>            |
| Verify or reject            | `PATCH /renters/{id}` with `{ "action": "verify" \| "reject" }`                                                                                                                    | <https://dev.api.maagi.utplco.com/api-docs#tag/Renters>            |
| Identity                    | `GET /renters/{id}/identity` (masked), `GET /renters/{id}/identity/full`, `PUT /renters/{id}/identity`, `POST /renters/{id}/identity/verify`, `POST /renters/{id}/identity/reject` | <https://dev.api.maagi.utplco.com/api-docs#tag/Renters>            |
| Onboarding steps            | `PUT .../employment`, `PUT .../financial`, `PUT .../preferences`, `POST .../references`, `POST .../rental-history`                                                                 | <https://dev.api.maagi.utplco.com/api-docs#tag/Renters>            |
| Documents                   | `GET/POST /renters/{id}/documents`                                                                                                                                                 | <https://dev.api.maagi.utplco.com/api-docs#tag/Renters>            |
| Invoices tab                | `GET /renters/{id}/invoices`                                                                                                                                                       | <https://dev.api.maagi.utplco.com/api-docs#tag/Renters>            |
| Account statement           | `GET /renters/{id}/account-statement`, `GET /renters/{id}/account-statement/preview`                                                                                               | <https://dev.api.maagi.utplco.com/api-docs#tag/Renters>            |
| Lease eligibility           | `GET /renters/{id}/verify-for-lease`                                                                                                                                               | <https://dev.api.maagi.utplco.com/api-docs#tag/Renters>            |
| Portal invitation           | `POST /renters/{id}/invite`, `POST /renters/{id}/invite/resend`, `DELETE /renters/{id}/invite`                                                                                     | <https://dev.api.maagi.utplco.com/api-docs#tag/Renter-Invitations> |
| Renter account (balance)    | `GET /accounts/renters/{id}`, `GET /accounts/renters`                                                                                                                              | <https://dev.api.maagi.utplco.com/api-docs#tag/Renter-Accounts>    |
| Search                      | `POST /search/renters`                                                                                                                                                             | <https://dev.api.maagi.utplco.com/api-docs#tag/Search>             |

**Open question.** `POST /renters` requires `user_id`. Check with the backend whether the UI should create the user first (see <https://dev.api.maagi.utplco.com/api-docs#tag/User-Management> and <https://dev.api.maagi.utplco.com/api-docs#tag/Invitations>) or whether the API can create it. Settle this before building step 1.

`POST /renters/{id}/verify`, `/reject` and `POST /renters/search` are deprecated.

### Done when

- [ ] A half-finished onboarding can be resumed from the detail page.
- [ ] Identity numbers are masked until the user has the permission and clicks reveal.
- [ ] File uploads show progress and reject wrong types or sizes before sending.
- [ ] EN and FR, tests for the schemas, light and dark.

---

## D4: Tax Centre and Tax Documents

**Routes.** `agency.taxCenter` (`tax`) and `agency.taxDocuments` (`tax/documents`). Both need `tax:view`. Write actions need their own permission.

### Tax Centre (`tax`)

1. **Dashboard.** KPI cards and charts from `GET /tax/dashboard`.
2. **Tax accounts.** One account per owner and tax type. List, create, view, edit, delete. "Lookup or create by owner code" is the quick-add flow.
3. **Declarations.** List, create, view, delete, bulk delete.
4. **Assessments.** Property tax assessments per owner.
5. **Payments.** List and record a payment.
6. **Legal proceedings.** List with statistics, create, edit, delete.
7. **Reports.** Collection summary, delinquency, payment trends, owner status.

### Tax Documents (`tax/documents`)

1. List of generated tax documents, from the generic documents API filtered by tax document types.
2. Generate an **owner tax statement** or a **yearly summary** (PDF). Open it inline or download it.
3. Row actions: view PDF, download (presigned URL), send by email, archive.

### API

| UI need             | Call                                                                                                                                                                                                       | Section                                                               |
| ------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------- |
| Dashboard           | `GET /tax/dashboard`                                                                                                                                                                                       | <https://dev.api.maagi.utplco.com/api-docs#tag/Tax-Declarations>      |
| Accounts            | `GET/POST /tax/accounts`, `GET/PATCH/DELETE /tax/accounts/{id}`, `GET /tax/accounts/owner/{owner_id}`, `GET /tax/accounts/{id}/full`, `PUT /tax/accounts/{id}/account-number`, `POST /tax/accounts/lookup` | <https://dev.api.maagi.utplco.com/api-docs#tag/Tax-Accounts>          |
| Suspend or activate | `PATCH /tax/accounts/{id}`. `POST .../suspend` and `.../activate` are deprecated.                                                                                                                          | <https://dev.api.maagi.utplco.com/api-docs#tag/Tax-Accounts>          |
| Declarations        | `GET/POST /tax/declarations`, `GET/DELETE /tax/declarations/{id}`, `POST /tax/declarations/bulk-delete`                                                                                                    | <https://dev.api.maagi.utplco.com/api-docs#tag/Tax-Declarations>      |
| Assessments         | `POST /tax/assessments`, `GET /tax/assessments/{id}`, `GET /tax/assessments/owner/{owner_id}`                                                                                                              | <https://dev.api.maagi.utplco.com/api-docs#tag/Tax-Assessments>       |
| Payments            | `GET/POST /tax/payments`                                                                                                                                                                                   | <https://dev.api.maagi.utplco.com/api-docs#tag/Tax-Payments>          |
| Legal proceedings   | `GET/POST /tax/legal-proceedings`, `GET/PATCH/DELETE /tax/legal-proceedings/{id}`, `GET /tax/legal-proceedings/stats`, `GET /tax/accounts/{id}/legal-proceedings`                                          | <https://dev.api.maagi.utplco.com/api-docs#tag/Tax-Legal-Proceedings> |
| Reports             | `GET /tax/reports/collection-summary`, `/delinquency`, `/payment-trends`, `/owner-status`                                                                                                                  | <https://dev.api.maagi.utplco.com/api-docs#tag/Tax-Reports>           |
| Generate PDFs       | `POST /tax/statements/owner`, `POST /tax/statements/yearly-summary`                                                                                                                                        | <https://dev.api.maagi.utplco.com/api-docs#tag/Tax-Statements>        |
| Document list       | `GET /documents` (`document_type`, `status`, `date_from`, `date_to`, `related_entity`, `search`, `page`, `page_size`, `sort_by`, `sort_order`)                                                             | <https://dev.api.maagi.utplco.com/api-docs#tag/Document-Queries>      |
| View PDF, download  | `GET /documents/{id}/content`, `GET /documents/{id}/presigned`, `GET /documents/by-number/{number}`                                                                                                        | <https://dev.api.maagi.utplco.com/api-docs#tag/Document-Queries>      |
| Send, archive       | `POST /documents/{id}/send`, `POST /documents/{id}/archive`                                                                                                                                                | <https://dev.api.maagi.utplco.com/api-docs#tag/Document-Actions>      |
| Generate (generic)  | `POST /documents/generate` with `{ document_type*, title*, language*, data*, template_id, entity_ref }`, `POST /documents/{id}/regenerate`                                                                 | <https://dev.api.maagi.utplco.com/api-docs#tag/Document-Generation>   |
| Health              | `GET /tax/health`                                                                                                                                                                                          | <https://dev.api.maagi.utplco.com/api-docs#tag/Tax-Management>        |

The request bodies of the `/tax/*` POST routes are not described in the spec (empty schemas). **Read the handlers in `internal/modules/tax/interfaces/http`** or ask the backend team for the field list before building the forms.

### Done when

- [ ] Dashboard figures match the report endpoints.
- [ ] Amounts use the XOF formatter. French date and number formats.
- [ ] PDF actions work on mobile (open in a new tab or download).
- [ ] Hidden actions for users without the write permission; a `403` shows a clean message.

---

## D5: Invoices and Advances

### Invoices (`finance/invoices`)

1. **List.** Status filter pills (draft, sent, paid, overdue, cancelled), search, date range, KPI cards (outstanding, overdue, paid this month).
2. **Create.** Client (an owner or a renter), title, due date, currency, line items (description, quantity, unit price), tax rate, notes, terms, optional property. Live total. Button "Preview" shows the proforma HTML.
3. **Details.** Items, totals, history, HTML preview, actions: send by email, mark as paid (method, reference, date), cancel.
4. **Reconciliation and runs** (secondary). Create an invoice run (batch) and a reconciliation.

| UI need               | Call                                                                                                                                                                       | Section                                                          |
| --------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| List                  | `GET /invoices`                                                                                                                                                            | <https://dev.api.maagi.utplco.com/api-docs#tag/Invoices>         |
| KPI                   | `GET /invoices/stats`                                                                                                                                                      | <https://dev.api.maagi.utplco.com/api-docs#tag/Invoices>         |
| Create                | `POST /invoices` with `{ client_id*, client_name*, title*, due_date*, currency*, items*, client_email, description, tax_rate, notes, terms, property_id, tags, metadata }` | <https://dev.api.maagi.utplco.com/api-docs#tag/Invoices>         |
| Proforma preview      | `POST /invoices/preview` (draft), `GET /invoices/{id}/preview` (saved)                                                                                                     | <https://dev.api.maagi.utplco.com/api-docs#tag/Invoices>         |
| Details               | `GET /invoices/{id}`                                                                                                                                                       | <https://dev.api.maagi.utplco.com/api-docs#tag/Invoices>         |
| Actions               | `PATCH /invoices/{id}` with `{ action: "send" \| "mark-paid" \| "cancel", recipient_email, message, send_copy, payment_method, payment_reference, payment_date, notes }`   | <https://dev.api.maagi.utplco.com/api-docs#tag/Invoices>         |
| Status                | `PUT /invoices/{id}/status`                                                                                                                                                | <https://dev.api.maagi.utplco.com/api-docs#tag/Invoices>         |
| Overdue job           | `POST /invoices/process-overdue` (admin action, behind a confirm)                                                                                                          | <https://dev.api.maagi.utplco.com/api-docs#tag/Invoices>         |
| Runs, reconciliations | `POST /invoices/runs`, `POST /invoices/reconciliations`, `GET /invoices/reconciliations/{id}`                                                                              | <https://dev.api.maagi.utplco.com/api-docs#tag/Invoices>         |
| Monthly rent preview  | `GET /leases/{id}/invoice-preview`                                                                                                                                         | <https://dev.api.maagi.utplco.com/api-docs#tag/Rental-Invoices>  |
| Documents (PDF)       | `GET /documents/{id}/content`                                                                                                                                              | <https://dev.api.maagi.utplco.com/api-docs#tag/Document-Queries> |

### Advances

An advance is money the agency pays an owner before rent is collected. It is later recouped from the owner's income.

1. **Advances list** (cross-owner). Filters by status and owner. KPI cards: statistics, exposure summary, ageing.
2. **Owner advances tab** (on the owner details page from D1): list, request, details with ledger entries and recoupments.
3. **Create.** Principal amount, fee, recoupment mode (and rate or fixed amount), reason, notes, property, attachments.
4. **Decision.** Approve (which also disburses), reject, write off. Each asks for confirmation and, where relevant, a reason.

| UI need                | Call                                                                                                                                                                       | Section                                                         |
| ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------- |
| Cross-owner list       | `GET /owners/advances` (`page`, `page_size`, `status`, `owner_id`)                                                                                                         | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Advances>  |
| KPI                    | `GET /owners/advances/statistics`, `/exposure-summary`, `/aging`                                                                                                           | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Advances>  |
| Per owner              | `GET/POST /owners/{id}/advances`                                                                                                                                           | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Advances>  |
| Create body            | `{ principal_amount*, recoupment_mode*, reason*, fee_amount, recoupment_rate, recoupment_fixed, notes, property_id, attachment_file_ids }`                                 | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Advances>  |
| Details                | `GET /owners/{id}/advances/{advance_id}`                                                                                                                                   | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Advances>  |
| Decision               | `PATCH /owners/{id}/advances/{advance_id}` with `{ action: "approve" \| "reject" \| "write-off" }`. The old `POST .../approve`, `/reject` and `/write-off` are deprecated. | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Advances>  |
| Ledger and recoupments | `GET .../{advance_id}/ledger`, `GET .../{advance_id}/recoupments`                                                                                                          | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Advances>  |
| Attachments            | `POST /owners/{id}/documents` or the file API (<https://dev.api.maagi.utplco.com/api-docs#tag/File-Management>)                                                            | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Documents> |

#### Owner Advances tab: what the API gives, what it lacks

Implemented in `src/features/owners/api.ts` (`listOwnerAdvances`, `getOwnerAdvance`, `createOwnerAdvance`, `runAdvanceAction`, `listAdvanceRecoupments`, `getAdvanceLedger`, `checkAdvanceFunds`). The tab (`OwnerAdvancesPanel`, `OwnerAdvanceDialog`) uses the list and create calls; the others are ready for the details and decision screens.

| Design element                                                                  | Status                             | API                                                                                                                                                             |
| ------------------------------------------------------------------------------- | ---------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Rows (date, reason, amount, still to recover, status, source of fund, recovery) | Available                          | `GET /owners/advances?owner_id=` (`requested_at`, `reason`, `principal_amount`, `outstanding_amount`, `status`, `funding_source`, `recovery_start`)             |
| Status filter                                                                   | Available, server-side             | `GET /owners/advances?status=`. `GET /owners/{id}/advances` takes only `page` and `limit`, so the tab uses the agency route with `owner_id`.                    |
| Pagination                                                                      | Available                          | `page`, `limit` (max 100)                                                                                                                                       |
| Record an advance                                                               | Available                          | `POST /owners/{id}/advances` (`financial:create`; reason 20+ characters; rate 1 to 100 or a fixed amount by mode; `trust` funding only if the agency allows it) |
| Approve, reject, write off                                                      | Available, no button in the design | `PATCH /owners/{id}/advances/{advance_id}` (`financial:update`; large amounts also need `financial:advance_approve`)                                            |
| Details, recoupments, ledger, funds check                                       | Available, no screen yet           | `GET …/{advance_id}`, `…/recoupments`, `…/ledger`, `GET /owners/{id}/advances/funds-check`                                                                      |
| Search by name, email or phone                                                  | **Missing**                        | no `search` parameter on either list. Shown disabled, "Coming soon".                                                                                            |
| Sort (Date, Reason, Amount, Still to recover, Status)                           | **Missing**                        | no sort parameter. The arrows are not drawn.                                                                                                                    |
| Row checkboxes                                                                  | **Missing**                        | no bulk action. Shown disabled, "Coming soon".                                                                                                                  |
| Date-range filter                                                               | **Missing**                        | the repository filter has `RequestedFrom`/`RequestedTo`, but the handler does not read them from the query.                                                     |
| Per-owner figures (KPI cards)                                                   | **Missing**                        | `GET /owners/advances/statistics` is the agency-wide aging report, with no per-owner figures and no counts by status.                                           |

`/owners/me/financial/advances` is the **owner portal** version (self-service). It is not part of this plan.

### Done when

- [ ] Invoice totals are computed once and shown identically in the form, preview and details.
- [ ] A paid or cancelled invoice cannot be edited or acted on again (buttons hidden, `409` handled).
- [ ] Advance actions refresh the list, KPI cards and the owner tab.

---

## D6: Ledgers (`finance/ledger`)

Needs `financial_control:view`. The ledger is the audit trail of money movements for owner accounts and renter accounts.

### Screens

1. **Ledger home.** Two tabs: **Owners** and **Renters**. Search for an account, then open its ledger.
2. **Account ledger.** Table of entries (date, description, category, debit, credit, running balance, status). Filters: date range, category, entry type, status, source, amount range, free text. Export to CSV if the API allows it. Filters and page in the query string.
3. **Post an entry** (permission-gated): credit, debit or payout (owner); charge or payment (renter). A confirmation shows the effect on the balance.
4. **Adjustments.** List, pending approvals, create, detail, and the approval flow: submit, approve, second approval for high amounts, post, reject, reverse. Attach a supporting document.
5. **Batch posting** (optional): upload several entries at once.

### API

| UI need                      | Call                                                                                                                                                                                                                                         | Section                                                                 |
| ---------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------- |
| Owner ledger                 | `GET /accounts/owners/{id}/ledger` (`date_from`, `date_to`, `counterparty_account_id`, `property_code`, `renter_code`, `status`, `category`, `entry_type`, `source_type`, `source_id`, `q`, `amount_min`, `amount_max`, `page`, `page_size`) | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Account-Ledger>    |
| Owner ledger (filtered view) | `GET /accounts/owners/{id}/ledger/filtered`                                                                                                                                                                                                  | <https://dev.api.maagi.utplco.com/api-docs#tag/Accounts>                |
| Owner entries                | `POST /accounts/owners/{id}/ledger/credits`, `/debits`, `/payouts`                                                                                                                                                                           | <https://dev.api.maagi.utplco.com/api-docs#tag/Owner-Account-Ledger>    |
| Renter ledger                | `GET /accounts/renters/{id}/ledger`, `GET /accounts/renters/{id}/ledger/filtered`                                                                                                                                                            | <https://dev.api.maagi.utplco.com/api-docs#tag/Renter-Account-Ledger>   |
| Renter entries               | `POST /accounts/renters/{id}/ledger/charges`, `/payments` (`{ amount*, description*, currency, category, occurred_at, source_type, source_id, property_id, notes }`), `/double-entry-payment`                                                | <https://dev.api.maagi.utplco.com/api-docs#tag/Renter-Account-Ledger>   |
| Batch                        | `POST /accounts/owners/ledger/batch`, `POST /accounts/renters/ledger/batch`                                                                                                                                                                  | <https://dev.api.maagi.utplco.com/api-docs#tag/Batch-Ledger-Operations> |
| Account lists                | `GET /accounts/renters`, `GET /accounts/renters/{id}`, `GET /accounts/renters/stats`                                                                                                                                                         | <https://dev.api.maagi.utplco.com/api-docs#tag/Renter-Accounts>         |
| Adjustments list             | `GET /ledger-adjustments`, `GET /ledger-adjustments/pending`, `GET /ledger-adjustments/{id}`                                                                                                                                                 | <https://dev.api.maagi.utplco.com/api-docs#tag/Ledger-Adjustments>      |
| Create adjustment            | `POST /ledger-adjustments` with `{ target_account_id*, target_account_type*, amount*, entry_type*, description*, reason*, counterparty_account_id, counterparty_account_type, referenced_entry_id }`                                         | <https://dev.api.maagi.utplco.com/api-docs#tag/Ledger-Adjustments>      |
| Approval flow                | `PATCH /ledger-adjustments/{id}` with `{ action: "submit" \| "approve" \| "second-approve" \| "reject" \| "post" \| "reverse" }`. The separate POST routes are deprecated.                                                                   | <https://dev.api.maagi.utplco.com/api-docs#tag/Ledger-Adjustments>      |
| Supporting document          | `POST /ledger-adjustments/{id}/documents`                                                                                                                                                                                                    | <https://dev.api.maagi.utplco.com/api-docs#tag/Ledger-Adjustments>      |
| Statements (related)         | `GET /statements`, `GET /statements/{party_type}/{id}`                                                                                                                                                                                       | <https://dev.api.maagi.utplco.com/api-docs#tag/Statements>              |

### Done when

- [ ] Debits and credits are clearly separated and the running balance is right on page 2 and later.
- [ ] No double-submit on posting (disable the button, use an idempotency key if the API accepts one; check the guidelines).
- [ ] The adjustment flow shows only the actions allowed for the current status and the user's permission.
- [ ] Large tables stay fast (pagination, no full reload on filter change).

---

## D7: Vendors and Maintenance

### Vendors (`operations/vendors`)

Vendors are the agency's payees (suppliers, contractors). Maintenance **contractors** are a related, separate API.

1. **List.** Filters: kind, status, search. Payables ageing KPI.
2. **Create and edit.** `vendor_kind` and `display_name` are required. Other fields: legal name, business type, tax ID, email, phone, address, bank details, payment terms, currency, notes.
3. **Details.** Profile, payable balance (account), expenses.
4. **Contractors tab or section.** List and filters (available, emergency, expiring certifications or insurance). Create and edit. Status actions: activate, deactivate, suspend, blacklist. Update availability and rating.

| UI need              | Call                                                                                                                                                                     | Section                                                     |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------- |
| List                 | `GET /vendors` (`page`, `page_size`, `kind`, `status`, `search`)                                                                                                         | <https://dev.api.maagi.utplco.com/api-docs#tag/Vendors>     |
| Create               | `POST /vendors` with `{ vendor_kind*, display_name*, legal_name, business_type, tax_id, email, phone, address, bank_details, payment_terms, notes, metadata, currency }` | <https://dev.api.maagi.utplco.com/api-docs#tag/Vendors>     |
| Details, edit        | `GET /vendors/{id}`, `PATCH /vendors/{id}`                                                                                                                               | <https://dev.api.maagi.utplco.com/api-docs#tag/Vendors>     |
| Balance              | `GET /vendors/{id}/account`                                                                                                                                              | <https://dev.api.maagi.utplco.com/api-docs#tag/Vendors>     |
| Expenses             | `GET /vendors/{id}/expenses`                                                                                                                                             | <https://dev.api.maagi.utplco.com/api-docs#tag/Vendors>     |
| Payables ageing      | `GET /vendors/payables/aging`                                                                                                                                            | <https://dev.api.maagi.utplco.com/api-docs#tag/Vendors>     |
| Contractors          | `GET/POST /maintenance/contractors`, `GET/PUT /maintenance/contractors/{id}`                                                                                             | <https://dev.api.maagi.utplco.com/api-docs#tag/Contractors> |
| Contractor filters   | `GET /maintenance/contractors/available`, `/emergency`, `/expiring-certifications`, `/expiring-insurance`                                                                | <https://dev.api.maagi.utplco.com/api-docs#tag/Contractors> |
| Contractor status    | `POST /maintenance/contractors/{id}/activate`, `/deactivate`, `/suspend`, `/blacklist`                                                                                   | <https://dev.api.maagi.utplco.com/api-docs#tag/Contractors> |
| Availability, rating | `PUT /maintenance/contractors/{id}/availability`, `POST .../rating`                                                                                                      | <https://dev.api.maagi.utplco.com/api-docs#tag/Contractors> |
| Performance          | see <https://dev.api.maagi.utplco.com/api-docs#tag/Contractor-Performance>                                                                                               |                                                             |

### Maintenance (`operations/maintenance`, `operations/maintenance/requests`)

1. **Requests** (`maintenanceRequests` page). List with filters (status, priority, property, unit), emergency and overdue views, and a create form (`property_id`, `title`, `description` and `priority` are required, plus unit and category). The details page shows attachments, status history and the available transitions.
2. **Request workflow.** Approve, reject, assign (to a vendor or contractor), complete, cancel, rate satisfaction. Use the "available transitions" endpoint to decide which buttons to show.
3. **Work orders** (`maintenance` page). List and details with timeline. Create from a request. Actions: assign, schedule, approve budget, start, progress, suspend, resume, complete, cancel, rate quality. Show overdue ones.
4. **Overview KPIs.** Counts by status and priority, overdue, emergency.

| UI need                 | Call                                                                                                                                    | Section                                                              |
| ----------------------- | --------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| Request list            | `GET /maintenance/requests` (`propertyId`, `unitId`, `status`, `priority`, `page`, `limit`)                                             | <https://dev.api.maagi.utplco.com/api-docs#tag/Maintenance-Requests> |
| Emergency, overdue      | `GET /maintenance/requests/emergency`, `/overdue`                                                                                       | <https://dev.api.maagi.utplco.com/api-docs#tag/Maintenance-Requests> |
| Create                  | `POST /maintenance/requests`                                                                                                            | <https://dev.api.maagi.utplco.com/api-docs#tag/Maintenance-Requests> |
| Details, edit           | `GET/PUT /maintenance/requests/{id}`                                                                                                    | <https://dev.api.maagi.utplco.com/api-docs#tag/Maintenance-Requests> |
| Workflow                | `POST .../{id}/approve`, `/reject`, `/assign`, `/complete`, `/cancel`, `/rating`                                                        | <https://dev.api.maagi.utplco.com/api-docs#tag/Maintenance-Requests> |
| Generic transition      | `GET .../{id}/transitions`, `POST .../{id}/transition`                                                                                  | <https://dev.api.maagi.utplco.com/api-docs#tag/Maintenance-Requests> |
| Attachments             | `POST /maintenance/requests/{id}/attachments`                                                                                           | <https://dev.api.maagi.utplco.com/api-docs#tag/Maintenance-Requests> |
| Work order list         | `GET /maintenance/work-orders`, `GET /maintenance/work-orders/overdue`                                                                  | <https://dev.api.maagi.utplco.com/api-docs#tag/Work-Orders>          |
| Create                  | `POST /maintenance/work-orders` (body not documented; read the handler)                                                                 | <https://dev.api.maagi.utplco.com/api-docs#tag/Work-Orders>          |
| Details, edit, timeline | `GET/PUT /maintenance/work-orders/{id}`, `GET .../{id}/timeline`                                                                        | <https://dev.api.maagi.utplco.com/api-docs#tag/Work-Orders>          |
| Work order workflow     | `POST .../{id}/assign`, `/schedule`, `/approve-budget`, `/start`, `/progress`, `/suspend`, `/resume`, `/complete`, `/cancel`, `/rating` | <https://dev.api.maagi.utplco.com/api-docs#tag/Work-Orders>          |
| Reporting (KPIs)        | see <https://dev.api.maagi.utplco.com/api-docs#tag/Maintenance-Reporting>                                                               |                                                                      |
| Pickers                 | `GET /properties`, `GET /units` (see <https://dev.api.maagi.utplco.com/api-docs#tag/Unit-Management>)                                   | <https://dev.api.maagi.utplco.com/api-docs#tag/Property-Management>  |

Maintenance request list parameters use camelCase (`propertyId`, `unitId`) and `limit`; the vendors list uses `page_size`. Keep each feature's API layer faithful to its endpoint.

### Done when

- [ ] A request can go from created to completed using only the UI, and invalid transitions are never offered.
- [ ] Vendor forms validate email, phone and bank details; bank details are masked in the list.
- [ ] Emergency requests are visually obvious (a status badge token, no hard-coded colours).

---

## D8 and D9: Fix bugs

Work through this list in order. Spend D8 on the screens from D1 to D4 and D9 on D5 to D7.

1. **Triage.** Reproduce each reported bug, write the steps in the issue, and add a failing test where it is cheap.
2. **Sweep each feature** with this checklist:
   - Loading, empty and error states exist. A `403` and a `404` show a clear page, not a blank one.
   - Unsaved-changes guard on every form. No double submit.
   - Query-string filters survive reload and the back button.
   - EN and FR keys present for every string (`messages.spec.ts` catches gaps). French text does not break the layout.
   - Light and dark mode. Layout at 360 px. Keyboard use and focus order.
   - Money, dates and numbers go through `src/lib/format.ts`.
   - No colours hard-coded; no use of "tenant" for a renter.
   - Hidden controls match the permissions; the backend `403` is still handled.
3. **API contract check.** Compare each request and response with the live spec. Report differences to the backend team (for example the empty request schemas for `/tax/*`, `/owners` and `/maintenance/work-orders`, and the deprecated routes).
4. **Quality gates.** `npm run type-check`, `npm run lint`, `npx vitest run` and `npm run build` must all pass before each pull request.

---

## Conventions to apply on every day

- **Feature layout.** `src/features/<name>/{api.ts,types.ts,schemas.ts,components,composables,views,routes.ts}`. Query keys live in `api.ts` (see `ownerKeys`).
- **Types.** API types stay snake_case, as the API sends them. Convert in a mapper, not in components.
- **Errors.** Use the shared error helpers in `src/lib/api/errors.ts`. Field errors (422) map onto form fields; 409 shows the server's message.
- **Permissions.** Use the permission strings from `src/features/auth/permissions.ts` in `meta.permissions` and hide buttons with the same check.
- **Pull requests.** One per day or per feature, small, with the checklist from the guide's "Definition of done". Branch off `feat/v2-owners` or the team's current branch.
- **Unknowns.** If the spec has an empty schema (marked above), do not guess; read the Go handler in `internal/modules/<module>/interfaces/http` or ask.
