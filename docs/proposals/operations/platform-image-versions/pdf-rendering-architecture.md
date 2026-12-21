# PDF Rendering: End-to-End Architecture

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-11-30 | First version: engine decision after the PoC, components, how each existing API uses the renderer, request flows, template and data contracts, deployment, and the steps from PoC to production. |
| 0.2 | 2026-11-30 | Simpler diagrams. New §2.1: which steps are synchronous and which are asynchronous, and how the API container talks to the renderer container. |
| 0.3 | 2026-11-30 | Improvements taken from a review of a counter-proposal. Every generation becomes a job, with a short wait so users still get their PDF at once (§4). Issued documents are immutable and record exactly what produced them (§5). A field catalogue per document type, mandatory blocks locked per country, separate template permissions, and preview caching (§6). What was considered and not adopted (§11). The agency designer as the future editing path (§12). The sequence diagrams are replaced by flow diagrams and numbered steps. |
| 0.4 | 2026-11-30 | Agency legal details and collection accounts (§6.4, §6.5): legal details in the tenant record, with the fields defined per country; collection accounts in the existing, unused `financial.bank_accounts` table, with bank fields per country; how both differ from the ledger accounts and from payment destinations. Added to the PR scope (§10). |
| 1.0 | 2026-11-30 | PR 2 (renderer adapters) implemented, shipped with the rent notice actions: `maagi-pdf-renderer` in every stack on an internal network, pinned image built for amd64 and arm64, bearer token, `PDF_RENDERER` switch with Chromium as the default, renderer client with retries and a circuit breaker, `template_versions.engine`. OCR image pinned (§9, §10). |
| 0.9 | 2026-11-30 | Delivery split into four PRs (§10). |
| 0.8 | 2026-11-30 | Typst ports print the legal line and payment details; payments record the receiving collection account; payment reference on notices. |
| 0.7 | 2026-11-30 | Templates print the agency's legal line and payment details. Platform template fixes ship as new versions: the reference seeder adds versions numbered above a base template's highest and makes the file's current version current. |
| 0.6 | 2026-11-30 | §6.4 and §6.5 implemented: country forms for Côte d'Ivoire and France, legal details saved and validated server-side, collection accounts on `/payment-destinations` (admins only), the `agency` template object, and the lease contract no longer printing fixed AGIRE Group details. Côte d'Ivoire identification is the IDU, or RCCM + DFE + NCC. The licence fields are optional (not every agency is licensed). |
| 1.1 | 2026-12-05 | §4.1 as built: the waiting request hears of the result from an in-process signal, or by reading the revision every 250 ms when another instance ran the job, instead of `LISTEN/NOTIFY` (no connection held per waiting request). Users' renders run on their own queue. |
| 0.5 | 2026-11-30 | Accounts consolidated: one `financial.party_accounts` table for the agency, owners, vendors and renters, replacing four stores (§6.5), delivered in its own PR before this one. It also fixes the owner bank accounts' missing agency isolation. Cross-module touchpoints listed. The go-live gate is an open decision. |

Companion to the [PDF Rendering Service proposal](pdf-rendering-service.md): that document covers the options, the PoC and its results (§9). This one describes the target system end to end, using the APIs that exist today.

## 1. Decisions

| Area | Decision |
|---|---|
| Renderer | **One `pdf-renderer` container with two engines.** WeasyPrint renders agencies' own HTML templates. Typst renders the templates the Platform Admin writes: platform defaults, leases, and agency-specific contracts. Chromium is removed after one production release kept for rollback. |
| Execution | **Every generation is a job**, including the ones users start. A user's request waits a few seconds for its job and usually gets the PDF in the same response. If the job takes longer, the user is told when it is ready. Only previews render directly. |
| Issued documents | **Immutable.** Each render is a new revision with its own file. Each revision records the template version, engine, renderer version, branding, input data and a hash of the PDF. A retry re-renders the same revision from the same inputs. |
| Data | **A field catalogue per document type** defines what templates may use, how each value is formatted, and which values a country makes mandatory. |
| Agency editing | Today: agencies edit their HTML templates, and change settings (logo, stamp, colours, legal mentions) for Typst templates. Later: a block designer and a contract clause editor (§12). Agencies never write Typst. |

**Why both engines.**
- **WeasyPrint only** would work: every document stays HTML, with one template language. But the contracts and other platform documents are better, and easier to maintain, in Typst.
- **Typst only** would force every agency template to be rewritten, and agencies could no longer edit their documents in HTML. That is only possible once the designer in §12 exists.

The second engine adds a few tens of MB to the image (116 MB compressed for both) and nothing in operations: same container, same pipeline, same limits. Each template version records its engine.

## 2. Components

Two containers take part:
- **The API container** (the Go application, blue or green) gathers the data, runs the jobs, stores the PDFs and records the documents.
- **The `pdf-renderer` container** turns a template and its data into a PDF, and nothing else.

```mermaid
flowchart LR
  B["Browser"] -->|"HTTPS"| API["API container"]
  API -->|"HTTP, internal network"| R["pdf-renderer"]
  API --> PG[("Postgres: documents, jobs")]
  API --> S3[("S3: PDFs, logos")]
  API -->|"PDF ready"| SSE["Notifications stream"]
  SSE --> B
```

- **The renderer is stateless.** It has no database, no S3 access, no route out and no secrets apart from its token. It receives the template, data and images in one request and answers with the PDF.
- **Jobs live in Postgres (River).** A job is recorded in the same transaction as the change that needs the document, so a committed invoice always has its rent notice job. A job survives a deploy or a crash.
- **Real-time updates** use the notifications stream the UI already listens to (`/sse/notifications`, subject `notification.<agency>.<user>`).

| Component | Status | Where |
|---|---|---|
| `DocumentGenerationService`, assemblers, template store, numbering, S3 storage | Exists | `internal/modules/documents/application/services` |
| `render_document` River jobs, render gate, `documents.render_failures` | Exists | `infrastructure/jobs`, `infrastructure/rendering/render_gate.go`, `internal/shared/documentrender` |
| Chromium `PDFConverter` | Exists; rollback for one release | `infrastructure/rendering/pdf_converter_chromedp.go` |
| WeasyPrint adapter, Typst adapter, data formatter for Typst | **New** | `infrastructure/rendering` |
| Document revisions, field catalogue, template engine column | **New** | §5, §6 |
| `pdf-renderer` container | PoC, to finish for production | `docker/pdf-renderer` |

## 3. Synchronous or asynchronous?

| Step | Synchronous? |
|---|---|
| API container → renderer | **Synchronous HTTP**: one request, the PDF in the response, about 20 ms (Typst) to 150 ms (WeasyPrint), 30 s limit. It always runs **inside a job**, never in a user's request. |
| User clicks Generate or Regenerate | **Job, with a short wait.** The request waits up to 3 s for its job. In the usual case the response carries the PDF (201). Otherwise it returns 202, and the UI updates when the notification arrives. |
| Events: a new invoice, an import, a payment, owner statements | **Job, no wait.** The handler records the job and returns in milliseconds. |
| Template preview | **Direct, synchronous.** Previews are throwaway and never stored. HTML previews don't render at all: the browser displays and prints the HTML. |
| Template upload of a `.typ` file | **Direct, synchronous**: one validation render, so errors show at once with their line and column. |
| Download, email, portal view | **No render.** The stored PDF is read from S3. |

What this removes compared with rendering inside the user's request:
- No connection held for up to 50 s.
- No proxy timeouts.
- A double-click doesn't create two documents: the second request joins the first one's job.
- A renderer outage becomes "ready in a moment" instead of an error.
- A blue/green switch doesn't lose work in flight.
- One code path for users and events, with the same retries and failure list.

## 4. Generation flow: always a job

```mermaid
flowchart LR
  A["Request or event"] --> B["Document revision recorded, status rendering"]
  B --> C["River job"]
  C --> D["Renderer"]
  D --> E["PDF stored, status ready"]
  E --> F["Notification to the user"]
  D -->|"fails 5 times"| G["Status failed, render failures list"]
```

### 4.1 A user generates a document

| # | Where | What happens |
|---|---|---|
| 1 | Browser | `POST /api/v1/documents/generate` (or `/:id/regenerate`) |
| 2 | API, request | Checks access, resolves the template version, runs the assembler, and records a **document revision** with status `rendering` and its inputs (§5). Records the River job at the highest priority, in the same transaction. |
| 3 | API, request | Waits up to `PDF_INTERACTIVE_WAIT` (default 3 s) for the revision to leave `rendering`: a signal from the job when it ran in the same API instance, otherwise by reading the revision every 250 ms. |
| 4 | API, job worker | Takes the job from the `pdf_interactive` queue, apart from bulk renders. Using any free render slot, including the one kept for users, it sends the template, data and images to the renderer. |
| 5 | Renderer | One worker process renders. The PDF comes back in the HTTP response. |
| 6 | API, job worker | Stores the PDF under the revision's own key, saves its hash, sets the status to `ready`, and publishes `document.rendered` to the user's notifications. |
| 7a | API, request | Ready in time (the usual case): **201** with the document and its download link, as today. |
| 7b | API, request | Not ready: **202** with the document and status `rendering`. The UI shows "Preparing the PDF…" and updates on the `document.rendered` or `document.render_failed` notification, or on `GET /documents/:id`. |

A second Generate for the same document while its job runs joins that job (River unique jobs) and returns the same document.

### 4.2 An event or a batch

| # | Where | What happens |
|---|---|---|
| 1 | API, event handler | `invoice.created` (or an import, a payment, a statement run) arrives from NATS. |
| 2 | API, event handler | Records the revision and the River job. A batch of 50 or more runs at a lower priority. Acknowledges the event in milliseconds. |
| 3–6 | API, job worker; renderer | As in §4.1, using the bulk render slots. |
| 7 | — | Nobody waits. The ledger posting for the invoice goes ahead without the PDF. Sending a rent notice waits until its PDF is `ready`. |

**Failures.**
- A busy renderer (429), an unreachable renderer (503) or a timeout: the job retries with backoff, up to five attempts, and re-renders the same inputs each time.
- After the fifth attempt: the revision becomes `failed`, and the document is listed in `render_failures` for agency admins, who retry from there.
- A document error (a template fault, too many pages, a refused resource) is not retried. It goes straight to the list with its reason.

### 4.3 Previews and template uploads

| Action | Flow |
|---|---|
| Preview an HTML template (`POST /templates/:id/preview`) | Handlebars → HTML → shown and printed by the browser. No renderer call. |
| Preview a Typst template | One direct render with sample data, watermarked. The editor debounces requests and cancels stale ones; results are cached for 10 minutes by the hash of template, data and branding. |
| Preview with a real document's data | Needs the `preview_real_data` permission (§6.3) and access to that entity. |
| Upload or new version (`POST /documents/setup`, `POST /templates/:id/versions`) | The file type sets the engine. A `.typ` file gets one validation render. Validation against the field catalogue and the country's mandatory blocks runs before the version can be published (§6). |

## 5. Issued documents are immutable

**Today:**
- Regenerate renders again from live data and the current branding.
- The new PDF overwrites the earlier one at the same storage path.
- The document row records the template version number, and nothing else about how the PDF was produced.

So we cannot show which data or which logo an issued receipt or contract was made from. A logo change also quietly alters every re-render.

**Target: each render is a revision.**

| `documents.document_revisions` | Purpose |
|---|---|
| `document_id`, `revision` (1, 2, …) | The document and its revision number; the document row points to its current revision |
| `status` | `rendering`, `ready`, `failed` |
| `template_version_id`, `engine`, `renderer_version` | Exactly which template and which engine build |
| `branding_hash`, `asset_hashes` | The branding and images used, which are kept while any revision refers to them |
| `render_input` (jsonb) | The data the renderer received. Retries and re-renders of this revision use it, never live data. Row-level security; kept according to the retention policy. |
| `pdf_path`, `pdf_sha256`, `pdf_size` | The file, at a key unique to the revision (`…/<document number>/r<revision>.pdf`), never overwritten |
| `reason`, `created_by`, `created_at` | Why the revision exists (first issue, correction, new data) and who asked for it |

**Rules:**
- **A retry** of a failed render reuses the revision and its inputs.
- **Regenerate** creates a new revision from current data and current branding. The earlier revision and its PDF stay available, labelled as superseded.
- **Downloads** serve the current revision. Earlier ones are listed in the document's history.
- **Sealing and signatures** (proposal §4.4, step 6) apply to one revision and its hash. A signed revision is never re-rendered.
- **Retention:** issued PDFs follow the documents retention policy. `render_input` can be deleted after the retention period while the PDF and its hash are kept.

## 6. Templates: field catalogue, locked blocks, permissions

### 6.1 Field catalogue per document type

A Go-defined catalogue for each document type and data-schema version. Each field has:
- a stable key, such as `lease.startDate` or `invoice.total`;
- a type: text, money, date, collection or image;
- a label in French and English;
- whether it is optional;
- its formatting rule. Money becomes `*_fmt` in FCFA with French grouping, and dates are written out in French or English.

It is used in four places:
- **The assemblers** produce exactly the catalogue's fields. A test fails when an assembler and its catalogue drift apart.
- **The data formatter for Typst** adds the `_fmt` values from the catalogue's rules, so formatting stays in one place.
- **Template validation** on upload and publish: a template that uses a field outside the catalogue is refused with the field's name. Templates can't reach data that wasn't meant for them.
- **The template editor** lists the fields a template can use. The existing `documents.template_variables` table is the starting point.

### 6.2 Mandatory blocks per country

Some content must appear whatever the agency chooses, such as the "Agent immobilier agréé" mark with its order number and date in Côte d'Ivoire.

| Template engine | How it is enforced |
|---|---|
| Typst | The shared modules (`contract.typ`) draw these blocks from the country's policy. Agency settings can't turn them off. |
| HTML | On publish, validation checks that the template includes the required fields (for example `agency.agrementNumber` on a Côte d'Ivoire contract). If one is missing, the version is refused, with the missing item named. |

The required blocks per document type come from the country's configuration (the Country level of the configuration admin), not from code.

### 6.3 Permissions

Separate permissions, through the existing role model:

| Permission | Who has it by default |
|---|---|
| `documents.template.edit` | Agency admins (their templates), Platform Admin (platform templates) |
| `documents.template.publish` | Same |
| `documents.template.assign` (which version is used for a document type) | Same |
| `documents.preview_real_data` | Agency admins, agency managers |
| `documents.render_failures.manage` | Agency admins |

### 6.4 Agency legal details

Contracts need the agency's legal identity. Which details apply depends on the country:
- **Côte d'Ivoire:** legal form, share capital, then either the Identifiant Unique (IDU), which supersedes the other numbers, or the RCCM, DFE and NCC (CNPS optional), as the IDU is not yet issued to every company; the post office box; the representative's name and title. The licence (agrément by ministerial order) is optional, as not every agency is licensed; the contract prints its line only when it is filled.
- **France, for example:** SIREN/SIRET, RCS city, professional card number, financial guarantee and liability insurance.

| | Design |
|---|---|
| Field definitions | The country pack's `business_registration` schema, in the existing country-adaptive forms framework (`docs/proposals/customizations/02-country-adaptive-forms.md`, served by `GET /api/v1/customizations/ui-schemas/:name`). The schema was planned but never populated; today only `phone` and `property_address` exist. Changing a country's fields is a country-pack change, not a release. |
| Where the values are stored | The tenant record, `tenant.organizations.company_info.legal`, keyed by the schema's field keys and validated against the agency's country schema on save |
| Where agencies edit them | Agency Configuration → Agency information → Edit profile, in a new "Legal details" section built from the schema |
| Status (2026-11-30) | Implemented: `PUT /api/v1/tenants/current/legal-details` (agency admins), validated server-side against the schema (required, `applies_when`, patterns, options); the "Legal details" tab in Edit profile; select options carry printed names (`translations`) for documents. |
| What documents receive | `agency.legal.<field>`, plus `<field>_label`, `registration_number` (IDU, else RCCM) and `summary` ("SARL au capital de 1 000 000 FCFA"); declared in the field catalogue of each contract (§6.1). The country's mandatory blocks (§6.2) name the required fields, so a Côte d'Ivoire contract can't be published without the licence number and date. |
| Company renters | The commercial lease needs the same kind of details for a company tenant. Renter profiles use the same `business_registration` schema, and the planned `person_identifier` schema for individuals. |

**Contact details are held twice today.** Brand settings (the Branding Settings dialog, `/api/v1/settings/brand`) and the tenant's `company_info` both hold the name, tax ID, address, phone and email.
- **In this PR:** documents read legal details from the tenant record. Contact details keep today's order: brand settings first, then the tenant record.
- **Follow-up:** the tenant record becomes the only source for legal and contact details, and brand settings keep only the visual side (logo, stamp, colours, tagline).

### 6.5 Accounts of the agency, owners, vendors and renters: `financial.party_accounts`

The agency's collection accounts (bank accounts and Mobile Money numbers renters pay into) are printed on contracts, notices and receipts. Nothing captures them today. The accounts of owners, vendors and renters, which the agency pays out to, are spread over four stores:

| Store today | Whose accounts | Agency isolation | Encrypted | Rows in production (2026-11-30) |
|---|---|---|---|---|
| `owner.owner_financial_accounts` | owners | **none**: no `tenant_id`, and the routes don't check the owner's agency | yes | 0 |
| `financial.payment_destination` | owners, vendors, renters, tax authority, other | forced row-level security | no | 2 |
| `financial.vendors.bank_details` | vendors, one each | through the vendor row | no | 0 |
| `financial.bank_accounts` | the agency | forced row-level security | no | 0 (unused) |

The ledger accounts (`financial.agency_accounts`, `owner_accounts`, `renter_accounts`, `vendor_accounts`) are a different thing: they hold balances, not the places money is paid. They are not changed.

**One table, `financial.party_accounts`,** built from `payment_destination` (rename plus new columns, so its foreign keys and routes keep working):

| Column or rule | Content |
|---|---|
| `holder_type`, `holder_id` | `agency`, `owner`, `vendor`, `renter`, `tax_authority`, `other` (today's `payee_type`, `payee_id`) |
| `kind` | `bank_account`, `mobile_money`, `cash_pickup`, `cheque`, `wire`, `other` |
| `details` | Checked against the country's `bank_account` schema: bank code, branch code, account number and RIB key for Côte d'Ivoire; IBAN and BIC elsewhere. Account numbers and IBANs are encrypted, with the shared field encryptor and key versions the owner table uses today. |
| `bank_id` | Points to `financial.bank_catalog`, the existing list of banks per country |
| `purposes` | `collection`, `payout`, or both |
| Defaults | One primary account per holder, kind and purpose (for example the agency's default Orange Money collection number) |
| `show_on_documents`, `sort_order` | Which of the agency's collection accounts documents print, and in what order |
| `label`, `currency`, `active`, verification, soft delete, created and updated by | As today |
| Isolation | `tenant_id` with forced row-level security. A request made through an owner, vendor or renter route also checks that the account belongs to that holder. |

**Owned by the financial module.** One `PartyAccountService` does every read and write. Other modules call it through ports, the same pattern as today's destination syncer, and never query the table directly.

**Cross-module touchpoints**, checked in the code:

| Module or tool | Uses today | Change |
|---|---|---|
| Owner: bank account routes (`/owners/:id/bank-accounts`), `BankAccountService`, `SensitiveDataService` | `owner_financial_accounts`, then copies each account into `payment_destination` | Same routes and responses, served by `PartyAccountService` with `holder_type = owner`, after checking the owner belongs to the caller's agency. The copy step is removed. |
| Owner: import (`import_service.go`, through `shared/presentation/routes/repository_adapters.go`) | Writes owner accounts through a repository adapter. Neither the service nor the adapter is constructed anywhere: dead code. | Compiles against the same port; nothing to change. |
| Owner: `owner.payment_schedules.bank_account_id` (foreign key) | `owner_financial_accounts` | The foreign key points to `party_accounts`; the migration re-points existing links. (The owner portal query that joined this table is commented out.) |
| Owner: encryption tooling (`cmd/encrypt-data`, `owner/infrastructure/encryption`) | Encrypts the owner table | Points to `party_accounts.details`, or is retired once the migration has run. |
| Financial: disbursements (`disbursement.destination_id` foreign key), `PaymentDestinationService`, `/api/v1/payment-destinations`, the disbursement screens | `payment_destination` | The rename keeps the foreign key. The routes and screens are unchanged and read `party_accounts`. |
| Financial: vendors (`vendor_service`, `vendor.sql`, vendor DTO and handler) | `vendors.bank_details` | Vendor bank details become a `holder_type = vendor` account. The vendor API keeps its `bank_details` field, filled from the primary account, for one release. |
| Maintenance: contractors | Contractors share their UUID with vendors; `bank_details` there is only a document type | None: a contractor's accounts are its vendor's accounts. |
| Tenant: the agency deletion list (`tenant_service.go`) | Lists the four tables | Lists `party_accounts`. |
| Database docs and tests | sqlc `schema.sql`, the RLS table inventory, the RLS coverage test | Updated. `owner_financial_accounts` was never caught by the coverage test, because it has no `tenant_id`. |
| Events | No event is published when an account is created or changed | None |

**Migration:** rename the table and add the columns. Copy the owner rows, keeping their encrypted values, and the vendors' `bank_details`. Re-point `payment_schedules.bank_account_id`. Drop `owner.owner_financial_accounts`, `financial.bank_accounts` and `vendors.bank_details` in the same release. Production holds 2 rows in all. The 2026-11-27 migration that allowed several owner bank destinations stays valid.

**Agency collection accounts** use the same table: `holder_type = agency`, purpose `collection`, one default per payment method (one bank account, one number per Mobile Money operator). Agencies edit them in Agency Configuration, in a "Collection accounts" section next to Payment methods.

**What documents receive:**
- `agency.collection.accounts[]`: every active account marked "show on documents", in display order;
- `agency.collection.bank`: the default bank account;
- `agency.collection.mobile_money`: the default numbers.

All are declared in the field catalogue. A missing value prints as a blank to fill in.

**Delivery:** a separate PR **before** the PDF PR, because it also closes the owner accounts' isolation gap. The PDF PR then only adds the agency's collection accounts screen and the document data.

**Later, if needed:** a lease that collects on a specific account, and recording which account received each transfer, for bank reconciliation.

## 7. Existing APIs and what changes

No route is added or removed. The job status is the document's status, read through the existing endpoints.

| API | Change |
|---|---|
| `POST /api/v1/documents/generate`, `POST /:id/regenerate` | May answer **202** with status `rendering` when the PDF takes longer than 3 s. Regenerate creates a new revision. |
| `GET /api/v1/documents/:id`, `GET /api/v1/documents` | Add `status`, `revision` and the revision history. |
| `GET /:id/content`, `/presigned` | Serve the current revision. `?revision=n` serves an earlier one. |
| `POST /:id/send` | Waits for status `ready`; refuses a `failed` document with a translated message. |
| `GET`, `PATCH /api/v1/documents/render_failures` | Failure reasons gain the renderer's codes (`render_timeout`, `too_many_pages`, `resource_refused`…), shown as translated sentences. |
| `POST /api/v1/documents/setup`, `POST /templates/:id/versions` | Accept `.typ` files. Validation against the field catalogue and the country's mandatory blocks. |
| `GET /templates`, `/:id`, `/default/:documentType` | Include `engine`. |
| `POST /templates/:id/preview` | Typst templates return a watermarked PDF. |
| `/sse/notifications` | New messages: `document.rendered`, `document.render_failed`. |
| `GET`/`PUT /api/v1/settings/brand` | None. Branding changes affect only new revisions. |

**Internal API of the renderer** (Docker network only, bearer token): `POST /render/html`, `POST /render/typst`, `GET /health`, `GET /metrics`.

**UI:** `GenerateDocumentModal` and the document lists handle `rendering` (a spinner, then the PDF on the notification) and show a document's revision history.

## 8. Contracts

### 8.1 HTML engine (WeasyPrint)

| Item | Contract |
|---|---|
| Input | The HTML from Handlebars with `css_content` injected (`TemplateVersion.RenderableHTML`), plus the page options. A template's own `@page` rule wins. |
| Pre-render rewrites (Go) | `formatDate`, `formatCurrency` with one argument, and `\|default:` filters are normalised (done on the branch). |
| Assets | Logo, stamp and images sent as files with a content hash. The renderer refuses any other URL. |
| Agency template migration | `inline-flex` pills become `inline-block` plus `nowrap`, and the receipts get their CSS changes. Each change is a new published version the agency can roll back. |

### 8.2 Typst engine

```json
{
  "language": "fr",
  "page_size": "A4",
  "branding": { "company_name": "…", "primary_color": "#0F4C81", "logo": "logo.png", "stamp": "stamp.png" },
  "data": { "…": "the catalogue fields, with *_fmt for amounts and dates" }
}
```

| Item | Contract |
|---|---|
| Formatting | Done in Go from the field catalogue. Typst prints strings and never formats money. |
| Computed terms | Contracts take an ISO start date and a number of months. `contract.typ` works out the end date and writes out the duration. |
| Shared modules | `maagi.typ` and `contract.typ`, stored as versioned platform templates of type `typst_module`. They are sent with each request and cached by hash in the renderer. |
| Assets | Logo and stamp from the brand settings. Country marks (the Côte d'Ivoire licence mark) are platform assets. |
| Agency content | Always data, never code. No agency-supplied Typst is compiled. |

## 9. Deployment and operations

| | Dev | Staging | Production |
|---|---|---|---|
| `pdf-renderer` | dev compose | staging compose | app server, shared by `maagi-api-blue` and `-green` |
| Image | local build | CI, exact tag | same tag as staging |
| `PDF_RENDERER` | `weasyprint` | `weasyprint` | `chromedp`, then switched by config |
| `PDF_RENDERER_URL`, `PDF_RENDERER_TOKEN` | `.env.local` | GitHub environment secrets | GitHub environment secrets |

Renderer settings, validated in the PoC:

| Setting | Value |
|---|---|
| `POOL_SIZE` | 2, matching `PDF_RENDER_CONCURRENCY`, so work waits in the job queue, not in memory |
| Container memory | 1 GB (peak 291 MB measured at 2) |
| `WORKER_MEMORY_MB` | 1024 |
| `MAX_RENDERS_PER_WORKER` | 200 |
| `RENDER_TIMEOUT_S` | 30 |
| `MAX_PAGES` | 300 |
| `RAYON_NUM_THREADS` | 1 |
| `MALLOC_ARENA_MAX` | 2 |

The last two stopped workers hitting their memory limit after many renders. Without them, 1 render in 15 crashed.

**Security:** user 1001, read-only root, `/tmp` tmpfs `noexec`, all capabilities dropped, `no-new-privileges`, 128 processes, internal network, no secrets apart from the token.

**As built (PR 2):**
- **Service** `maagi-pdf-renderer`, image `ghcr.io/ethoscloud/maagi/pdf-renderer:<VERSION>` from `docker/pdf-renderer/VERSION`. `build-pdf-renderer-image.yml` builds amd64 (production) and arm64 (the staging Pi), refuses to overwrite a published version, and checks that the three compose files pin it. A change to the renderer ships by bumping `VERSION` and the pins together.
- **Network:** staging and production put the renderer alone with the API on `maagi-render`, an internal network (no route out). Production creates it with `docker network create --internal`; the blue and green API containers join it. Dev publishes `127.0.0.1:8090` because the API runs on the host.
- **Token:** the render routes need `PDF_RENDERER_TOKEN` and refuse every render when none is set. The deploys take it from the `PDF_RENDERER_TOKEN` secret or, when that is absent, derive it from `ENCRYPTION_KEY` (HMAC), so nothing new has to be provisioned. `/health` reports whether a token is set.
- **Deploys** fail when the renderer isn't healthy, and when `PDF_RENDERER=weasyprint` has no token.
- **Switch:** `PDF_RENDERER` comes from the GitHub variable of the same name (default `chromedp`).

**Observability:**
- **Renderer:** renders and their duration by engine and type, failures by code, worker restarts.
- **API:** job queue depth and age, the share of user requests answered within the wait (201 against 202), revisions in `rendering` for more than 5 minutes.
- **Alerts:** bulk queue older than 30 min; more than 5 % of user requests answered 202 over an hour; any `render_failed`; renderer unhealthy.

**Scaling:** the job workers run inside the API process. If batch data-gathering ever shows on API latency, the same image can start in a worker-only mode (River workers, no HTTP) as a separate container. No code split is needed, and it isn't needed now: rendering already runs in its own container.

## 10. From PoC to production

Split (agreed 2026-11-30) into four PRs, each tested in full (unit, integration, harness) before it is pushed:

1. **Agency details and document updates** (the PoC branch): template fixes, country forms, legal details, collection accounts with payment reconciliation and the payment reference, templates shipped as new versions, Typst ports updated. Works on the current Chromium path.
2. **Renderer adapters** (from `main` after 1): renderer token, `PDF_RENDERER` switch (Chromium stays the default), WeasyPrint and Typst clients with retries and a circuit breaker, `template_versions.engine`, the renderer in compose. **Done 2026-11-30**, in the same PR as the rent notice actions. The Typst client is ready; rendering a Typst version waits for the Typst template store (4).
3. **Jobs and revisions**: every generation as a job, document revisions, the `rendering` state in the UI, the 2,000-notice load test.
4. **Catalogues and permissions**: field catalogues, country mandatory blocks, the five permissions, Typst templates stored as versions.

The table below is the full content across the four.

| Part | Content |
|---|---|
| Template fixes (done) | `css_content` applied; the one-argument `formatCurrency`, the `upperCase` alias and the `default` filter handled; DejaVu in the API image; the rent notice pill |
| Renderer | `docker/pdf-renderer` with the settings above, the bearer token, the asset cache, and the compose service in each environment |
| Jobs for every generation | Generate and Regenerate record a revision and a job, then wait up to 3 s. 201 or 202. `document.rendered` and `document.render_failed` notifications. |
| Document revisions | Migration for `documents.document_revisions` with row-level security; existing documents get revision 1 from their current row; one storage key per revision; PDF hash |
| Field catalogue | Catalogues for the document types on the branch (rent notice, receipt, invoice, owner statement, lease, commercial lease, renewal), the assembler drift tests, and validation on publish |
| Engine column, adapters | `template_versions.engine`; WeasyPrint and Typst adapters with retryable errors, circuit breaker and translated codes |
| Country mandatory blocks | Côte d'Ivoire licence mark for contracts, through the country configuration |
| Permissions | The five permissions in §6.3, seeded into the role templates |
| Agency legal details (§6.4) | **Done 2026-11-30.** Côte d'Ivoire and France `business_registration` schemas; `company_info.legal` with server validation; "Legal details" tab in Edit profile; `agency.legal.*` in every document's data; the lease contract's agency block built from it. Handlebars templates print `agency.legal.line` in their footer (system defaults shipped as version 2; agency templates in `docs/proposals/agency/templates` updated, to re-upload per agency). Typst ports: the shared footer prints it; the contracts take the agency's identity from the contract data (`agrementNumber`, `agrementDate`, `representativeTitle` added). |
| Collection accounts (§6.5) | **Done 2026-11-30.** Côte d'Ivoire and France `bank_account` schemas; `payee_type=agency` on `/payment-destinations`, writes limited to agency admins; the "Collection accounts" section in the Payments tab; `agency.collection.*` (accounts, default bank with its RIB, Mobile Money numbers) in every document's data. Rent notices, invoices, first invoices and proformas print the payment details block (Handlebars, same rollout as the legal line), with the reference to quote (the document number); the Typst rent notice prints the same block beside the signature, still on one A4 page. Payments record the collection account they arrived in, and each account lists what it received (statement import and direct connections deferred). |
| Typst templates | Rent notice, owner statement, lease, commercial lease, lease renewal, stored but **not yet defaults** |
| UI | `rendering` state in the generate modal and document lists; revision history |
| Tests | Adapters against a fake renderer; an integration test with a real renderer container; the 201/202 paths; retry reusing a revision's inputs; replay creating no duplicate document |

**After the PR, configuration only:**
1. Dev: `PDF_RENDERER=weasyprint`, live e2e, the load test, then kill the renderer mid-run.
2. Staging, then one week of normal use.
3. Production, with `chromedp` kept one release.
4. Typst defaults, one document type at a time, starting with the rent notice.
5. The commercial lease and renewal assigned to the agency that uses them.
6. Remove Chromium: a small code change, one release later.

## 11. Considered and not adopted

From the counter-proposal review (2026-11-30):

| Idea | Why not |
|---|---|
| JetStream to carry render jobs, with a transactional outbox | River already records the job in the same transaction as the business change, which is what an outbox provides, with nothing more to run. JetStream stays for domain events. |
| Temporal to orchestrate document steps | Temporal is behind a kill switch in production and kept off staging. Document flows must not depend on it. |
| Typst command-line program, one process per render, inside the API or worker image | Long-lived worker processes with Typst loaded render in about 20 ms with fonts loaded once. The separate container is a stronger sandbox than Typst's own file restriction. |
| Community WASM build of Typst | An unofficial dependency, unproven on memory and cancellation, for no measured gain |
| New `document_templates`, `/document-templates` and `/document-jobs` tables and routes | They duplicate `documents.templates`, versions, rollback, brand settings and `render_failures`. Job status is the document's status (§7). |
| Older HTML templates kept on Chromium | WeasyPrint renders them after small CSS fixes (PoC §9.2), so Chromium can go. |
| PrinceXML; Go PDF layout libraries (Maroto, gpdf) | No commercial licence; `gofpdf` was just retired. |
| A new inventory and benchmark phase | Done in the PoC: 39 fixtures, baselines, hardening checks, benchmarks, Typst ports. |

## 12. Future: agency designer

When agencies need to change layouts themselves, rather than only settings, the path is:
- **Transactional documents** (notices, receipts, statements): a block designer. The agency arranges approved blocks (header, parties, items table, totals, notes, signatures), chooses table columns and optional sections, and picks from allowed fonts and colours. The design is stored as validated JSON. A trusted Typst component library draws each block, so agency input stays data. Mandatory blocks (§6.2) are fixed in place.
- **Contracts**: a rich-text clause editor (Tiptap) with approved clauses and field insertion from the catalogue (§6.1). Each text element maps to a trusted Typst function, and no raw HTML or expressions are accepted.
- **Preview** is always the real server render, shown with PDF.js.

This builds on §5 and §6: revisions, the field catalogue, the mandatory blocks and the permissions are the foundations the designer needs. It starts only when agencies ask for layout changes the settings can't give them.

## 13. Gaps to close

| Gap | Needed by | Proposal |
|---|---|---|
| **Contract assemblers:** the activity, the length in months, the due day, the deposit and advance months, and for a renewal the original registration and the rent history. Company tenant details come from §6.4. | Commercial lease, renewal | Check the lease, then add what is missing. |
| **Contact details held twice** (brand settings and `company_info`) | Every document | Follow-up described in §6.4 |
| **Owner statement deductions:** `deductions[]` and `totalDeductions` from the assembler | Owner statement | Decide whether "paid for the owner" is an expense or a deduction, and whether the commission moves into Deductions. |
| **Licence mark resolution:** 145 × 130 px today | Côte d'Ivoire contracts | A high-resolution file from the agency. |
| **Retention period for `render_input`** | §5 | Set it with the data-retention policy. |
| **What gates an agency's go-live on its setup** (legal details, collection accounts) | Setup status | **Open, deferred.** Not the `billing.go_live_month` setting. Until decided, missing items are shown in Agency Configuration but nothing is blocked; contracts still refuse to publish without their country's mandatory fields (§6.2). |
| **Platform Admin layout change in the editor** | Typst rollout | Test it before the rent notice becomes the Typst default. |
