# PDF Rendering Service

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-11-27 | First version: current rendering path, options, recommendation, PoC plan and rollout. |
| 0.2 | 2026-11-27 | Added WeasyPrint (no browser) and Typst to the options, with the template inventory that decides them. The PoC now compares Gotenberg and WeasyPrint, with our own Chromium sidecar as fallback. Typst ruled out for agency templates. |
| 0.3 | 2026-11-29 | Load: where renders happen today and how they fail under load (§1.1), a rendering pipeline independent of the engine (§4.1: render jobs, two queues, render once, backpressure, smaller payloads, scaling steps), more options (Prince, hosted services, browser print for previews), a month-start load test in the PoC, and open questions. |
| 0.4 | 2026-11-29 | Decisions recorded (§7): volume, delivery deadlines, no second host, no hosted or commercial renderer. Sizing from those numbers (§4.1). Typst brought back as a candidate for templates the Platform Admin authors (§3, §4.3); hardened WeasyPrint specified (§4.2). The PoC now compares hardened WeasyPrint and Typst, with Gotenberg as the identical-output fallback. Prince and the second-host step removed. |
| 0.5 | 2026-11-29 | A dedicated rendering server is allowed as the last scaling step, if the container needs to leave the app server; what that move requires (§4.1). |
| 0.6 | 2026-11-29 | One rendering solution for every PDF, current and future (leases, contracts, notices, reports): inventory of today's producers (§1.2), the legacy `gofpdf` lease generator retired into the same pipeline, the pipeline stages (render, merge annexes, seal, store) in one place (§4.4), lease contract added to the Typst port, and the implementation order (§8). |
| 0.7 | 2026-11-29 | Steps 1–4 of §8 implemented. §4.1 items 2–4 updated to what was built: one render queue plus a slot kept for on-screen requests, batch-size priority instead of a per-agency cap, a render failures list for agency admins. Template fixes found while moving the lease documents (§4.5). |
| 0.8 | 2026-11-29 | PoC results (§9): fidelity of hardened WeasyPrint against today's Chromium output for 37 documents, hardening checks for both engines, latency and memory per engine, image sizes, Typst port of the rent notice, owner statement and lease contract, template faults found, and the recommendation against the §5 acceptance criteria. |
| 0.9 | 2026-11-30 | Review accepted (§10): both engines in one renderer, WeasyPrint for agencies' HTML templates and Typst for templates the Platform Admin authors; Chromium removed after one release. Typst stamp, owner statement Deductions proposal, commercial lease and lease renewal added; two renderer memory settings. End-to-end design in [PDF Rendering: End-to-End Architecture](pdf-rendering-architecture.md). |

Part of [Platform Image Versions](README.md); tracked in [IMPLEMENTATION-PLAN.md](IMPLEMENTATION-PLAN.md), phase 3.

## 1. Current state

- **Where.** `internal/modules/documents/infrastructure/rendering`:
  - `PDFConverter` is the interface, with `GeneratePDF(ctx, html, options)`.
  - `ChromeDPPDFConverter` is the only implementation.
  - `rendering_service.go` calls it from three places, covering invoices, receipts, rent notices, statements and template previews (`template_handler.go`).
  - Lease PDFs in `rental/infrastructure/pdf` use `gofpdf` and are unaffected.
- **How.** Each `GeneratePDF` call starts its own Chromium:
  - `chromedp.NewExecAllocator`, then a new browser, then the HTML loaded as a `data:` URL, then `PrintToPDF`, then the browser exits;
  - paper size (A4, A5, Letter, Legal) and margins come from `PDFGenerationOptions`.
- **Templates** (dev inventory, `documents.templates`):

  | | Count |
  |---|---|
  | Templates | 27 |
  | Owned by agencies (edited in the template editor, with versions and rollback) | **25** |
  | System templates | 2 |
  | Using JavaScript | **0** |
  | Using `display: flex` or `grid` | **24** |
  | Using `@page` (print layout) | 13 |
  | Loading external URLs | 0 |

  Templates are HTML + CSS that agencies edit themselves. That decides which engines are possible.
- **Image cost.** The API image installs Chromium and its libraries, which is **818 MB of the 1.04 GB image**. Every API deploy (blue/green) pulls this layer again on each change to the base, and Chromium security updates arrive only with an API release.
- **Runtime risk.**
  - Nothing limits concurrency.
  - A bulk run (for example monthly rent notices for several hundred leases) can start one Chromium per document at the same time, each taking roughly 150–300 MB and about a second of start-up.
  - On the 4 vCPU / 8 GB app server, which the API shares with Temporal, NATS, Redis, Vault and OCR, that can push the host into memory pressure.
  - Chromium runs with `--no-sandbox` inside the API process tree.

### 1.1 Where renders happen, and how they fail under load

Every PDF goes through `DocumentGenerationService.GenerateDocument`, which renders, uploads the PDF to S3 and records the document. It runs synchronously in its caller:

| Trigger | Caller | Volume |
|---|---|---|
| A new invoice (daily 05:00 sweep, go-forward activation, reconciliation) | `InvoicePDFEventHandler` on `invoice.created` | one rent notice per lease per period; the month-start sweep issues most of them in one run |
| End of an import | `ImportCompletedAvisHandler` on `import.job.completed` → `EnsureLatestAvisForTenant` | one rent notice per invoice-mode lease of the agency, in a single handler call |
| A payment | receipt adapter | one receipt per payment; bursts when mobile money is connected |
| Owner statements | Finance › Statements › Generate for all owners, previews | one per owner per month |
| Template editor and document previews | HTTP request | interactive; one render per preview click |
| Leases, tax statements, workflow outputs | their services | low |

What goes wrong as volume grows:

1. **Rendering blocks the event consumer.** The NATS consumer runs every handler of an event one after the other (`nats_event_bus_consume.go`), so the rent notice PDF and the ledger posting for `invoice.created` share one sequential consumer. A slow render delays ledger posting for every invoice behind it.
2. **Long handlers outlive the acknowledgement.** The consumers set no `AckWait` (JetStream default: 30 s) and send no in-progress signal. The import avis handler renders every lease in one call, which takes minutes for a few hundred leases; the event is redelivered and run again (idempotent, but wasted), and after `MaxDeliver: 3` failures the event is dropped and the missing notices are found only later.
3. **Memory is unbounded and shared.** Each render starts a Chromium (150–300 MB) in the API's process tree. Two bulk triggers at the same time, or a burst of previews, can push the 8 GB host into memory pressure, and the kernel may kill the API rather than the renderer.
4. **Renders compete with API requests** for the same 4 vCPU.
5. **Re-renders.** Any path that renders on read (previews, regenerate) pays the full cost each time.
6. **Payload size.** Logos are inlined as base64 in every document's HTML (`resolveLogoDataURI`), downloaded from storage each time. Fine for one document, wasteful across 1,000.

Moving the engine into a container fixes 3 and 4 only. Items 1, 2, 5 and 6 need the pipeline in §4.1, whichever engine wins.

### 1.2 Every PDF the platform produces

| Producer | Documents | Engine today |
|---|---|---|
| Documents module (`GenerateDocument`) | rent notices, invoices, receipts, owner and renter statements, renter account statements, lease (`lease` template), move-in/out condition reports, move-out settlements (STC), tax statements, workflow outputs, proforma invoices, template previews | Chromium (`chromedp`) |
| Rental `PDFGenerator` (`rental/infrastructure/pdf`, marked legacy in `document_service.go`) | lease agreement, rent receipt, termination notice, renewal offer; routes `POST /api/v1/rental/documents/...` | `gofpdf`, layout written in Go, not editable, English labels |

The `gofpdf` routes are called only by the old frontend (`maagi-ui-final`); the active frontend (`maagi-ui`) uses the documents module. So there are two engines and two ways to lay out a lease today, and more document types are coming (contracts, mandates, letters, reports). **Every one of them goes through the single pipeline in §4.4; no module builds PDFs on its own.**

## 2. Goals

0. **One solution for every PDF**: one entry point (`GenerateDocument`), one render queue, one renderer container, one template store and editor, one storage and sealing path. A new document type is a new template and a data assembler, never a new engine or library.
1. Take Chromium out of the API image (target: API image about 120 MB) so API deploys are small and fast.
2. Bound rendering resources: a fixed concurrency, a queue, and a memory limit on one container.
3. No per-document start-up cost.
4. Isolate rendering: its own container, no outbound network, no access to API secrets.
5. Keep the `PDFConverter` interface so callers don't change, and keep the current path available behind config for rollback.
6. **Agencies' HTML/CSS templates keep working, and the template editor keeps working**, for as long as an agency uses its own HTML template.
7. Preferably, no browser at all: smaller footprint and attack surface.
8. **Bulk runs finish on time without hurting the API.** Month-start rent notices for every agency are rendered before they are sent, while API p95 stays as it is.
9. **Runs in our own container**, on the existing app server to start with, and movable to a dedicated server without code changes. No hosted renderer, no commercial licence (§7).
10. **No document is lost.** A failed render is retried and, if it keeps failing, shows up as a document to regenerate, not as a missing PDF found by the agency.

## 3. Options

| | A. Gotenberg (Chromium) | B. Own Chromium sidecar | C. Keep in API, warm browser | D. **WeasyPrint** | E. Typst |
|---|---|---|---|---|---|
| What | HTTP API in front of a warm Chromium; Apache-2.0 | small Go service reusing our chromedp code, one warm browser + page pool | reuse one browser inside the API, add a semaphore | HTML/CSS → PDF engine written for print, **no browser**; Python, BSD | typesetting language and compiler (Rust, single binary); Apache-2.0 |
| Input | HTML + CSS (+ JS) | HTML + CSS (+ JS) | HTML + CSS (+ JS) | HTML + CSS, **no JS** | **Typst markup, not HTML** |
| Fidelity for our templates | identical to today (same engine) | identical | identical | to be measured: strong on `@page`, page breaks and print CSS; flexbox and grid supported, but less complete than a browser (24 templates use them) | not comparable: each template is rewritten, so it is judged on a visual review against today's design |
| Image | 464 MB compressed (Debian + Chromium + fonts) | about 280 MB compressed | API stays about 1 GB | about 100–150 MB (Python slim + Pango + fonts) | about 40 MB |
| Memory per render | browser tab (tens to hundreds of MB) | same | same | tens of MB | a few MB |
| Concurrency, queue, timeouts | built in | to build | to build | to build (small service, same pattern as the OCR sidecar) | to build |
| Removes Chromium entirely | no (moves it) | no | no | **yes** | yes |
| Cost to adopt | low | medium | low | low to medium: thin HTTP wrapper and adapter, plus any template CSS fixes the PoC finds | medium for the system templates (one Typst template per document type, authored by the Platform Admin); high to hand template design to agencies (needs a designer, §4.3) |

### Typst (E)

Typst is fast, deterministic and small, and it is sandboxed by design: no network, no file access outside its project folder, no scripts that reach the system. Its cost is usability: agencies cannot write Typst markup the way they edit HTML today.

**Decision (2026-11-29): Typst is in the PoC.** The Platform Admin authors and maintains the Typst templates at first. Agencies adjust them through settings (logo, colours, header and footer text, legal mentions, which blocks show, line labels), not markup, until we give them a way to design their own templates (§4.3). An agency that has its own HTML template keeps it, rendered by the HTML engine, until it moves to a Typst one.

### Other options considered

| | What | Verdict |
|---|---|---|
| F. Commercial engines (Prince, DocRaptor) | licensed HTML/CSS → PDF engines | **Ruled out** (2026-11-29): no commercial licence. |
| G. Hosted rendering APIs (DocRaptor, PDFShift, managed browsers) | rendering as a service | **Ruled out** (2026-11-29) for every agency: documents carry renter and owner personal data and stay on our servers. |
| H. Browser print for previews | the template editor shows the HTML preview it already has (`PreviewDocumentHTML`), and the user's own browser prints it to PDF | **Adopt for HTML templates in the editor**, whatever the engine: previews stop costing a server render. The server PDF preview stays one click away for the exact output. Typst previews are rendered by the server (fast enough to be cheap). |
| I. Keep `gofpdf` for leases | layout in Go code | **Retire.** The lease and its notices move to templates in the documents module like every other document (§4.4). |

### C

Option C fixes the start-up cost and the unbounded concurrency but none of the image, deploy or isolation goals. It's only a stopgap.

### Recommendation: a PoC of **D (hardened WeasyPrint)** and **E (Typst)**, with A as fallback

The two answer different questions, so the likely result is both, in one `pdf-renderer` container:

- **HTML templates (agencies' own):** hardened WeasyPrint if it renders them faithfully, after at most small CSS adjustments we can apply automatically. Otherwise Gotenberg (A): identical output, but it keeps a browser.
- **Platform templates (system defaults):** Typst if the PoC shows it is clearly faster and lighter and the Platform Admin can maintain the templates comfortably. Otherwise the system templates stay HTML on the HTML engine.
- B only if Gotenberg is chosen and its footprint or behaviour is a problem.

## 4. Design

### 4.1 Rendering pipeline (any engine)

1. **Render as a job.** `GenerateDocument` keeps its signature for interactive callers. Bulk and event-driven callers enqueue a River job (`render_document`, args: tenant, document type, entity reference, language) inside their own transaction, and the job calls `GenerateDocument`. The event handlers (`invoice.created`, `import.job.completed`) only enqueue, so they return in milliseconds: ledger posting no longer waits for PDFs and no handler outlives its acknowledgement. The import avis handler enqueues one job per lease instead of rendering them all in one call.
2. **A render limit with a slot kept for users** (built). Every PDF render in the process goes through one gate, `PDF_RENDER_CONCURRENCY` (default 2). Render jobs, and synchronous callers rendering many documents in one request, are bulk renders: together they may hold all slots but one, so a user waiting on screen always has one. An on-screen render waits at most 20 s for a slot. One River queue, `pdf_bulk`, runs as many jobs as there are bulk slots. This replaces the two queues first planned: same result, nothing to keep in balance.
3. **One job per document** (built). River unique jobs keyed on kind, agency, entity and variant, among jobs still waiting or running (a document rendered earlier can be rendered again). Five attempts with backoff (about 1 s, 16 s, 1.5 min, 4 min). After the last one the document is recorded in `documents.render_failures` (row-level security per agency). Agency admins see the list in the Documents hub, with the reason in their language, and retry from there (`GET` and `PATCH /api/v1/documents/render_failures`). A later successful render removes the row. A request made while the document's job is still running is absorbed by that job.
4. **Fairness between agencies** (built differently). River's per-key concurrency limits are only in River Pro, so batches of 50 documents or more get a lower priority than smaller ones: an agency generating a few documents goes ahead of another agency's month of notices.
5. **Render once, serve the stored PDF.** Downloads, emails and portal views read the PDF from S3 and never render. Only creation, regeneration and previews render.
6. **Backpressure.** The renderer answers 429 or 503 when full; the adapter turns that into a retryable error and River retries later. The adapter's own concurrency limit equals the renderer's, so requests wait in the queue (in the database) rather than in memory. A circuit breaker stops sending for a short time after repeated failures.
7. **Smaller requests.** Fonts live in the renderer image. Logos and other images go as separate files in the request (multipart) with a content hash, and the renderer keeps a small cache by hash, so the same agency logo isn't sent and decoded 1,000 times.
8. **Render ahead of the delivery date.** Each agency sets when notices go out (default: renters on the 25th, owners on the 28th, §7). Bulk render jobs for a period are scheduled so they finish at least two days before that date, and sending waits for the PDF. An alert fires if any document of the period is still unrendered one day before.
9. **Metrics.** Queue depth and wait time per queue, render time per document type and engine, failures by cause, renderer memory. Alerts: queue wait over 30 min for bulk, over 10 s for interactive; any `render_failed`.

**Sizing** (figures from §7):

| | Documents |
|---|---|
| Large agency (500 owners, 500 renters, 2 notices a month each) | 2,000 a month, 24,000 a year |
| Planning ceiling for all agencies (assumption: 10 large-agency equivalents) | 20,000 a month |

Throughput is concurrency × 3,600 ÷ seconds per document, in documents per hour. At concurrency 2:

| Seconds per document | Per hour | Large agency (2,000) | Ceiling (20,000) |
|---|---|---|---|
| 1 | 7,200 | 17 min | 2.8 h |
| 3 | 2,400 | 50 min | 8.3 h |

Even at 3 seconds a document, a full month of the planning ceiling renders in one night, days before the 25th. **Throughput is not the constraint; memory on the shared host is.** So the renderer stays small and slow rather than wide: concurrency 2 by default, raised only if the PoC's memory per render allows it.

**Scaling steps**, each only when the metrics ask for it:
1. One renderer container on the app server, with a memory limit (for example 1 GB) and concurrency 2.
2. Raise concurrency within the memory limit, using the PoC's memory per render.
3. Lengthen the render window (start earlier in the month) rather than adding capacity.
4. **Move the container to a dedicated server**, when the app server can't spare the memory or CPU, or rendering slows the API despite the limits. WeasyPrint and Typst both run in the same container image, so nothing in the code changes; the move needs:
   - the same image and compose service on the new server, deployed by the same workflow;
   - a private network between the two servers (or a VPN), with the renderer reachable only from the API servers;
   - TLS and a shared token on `/render/*`, because the renderer is no longer on the internal Docker network;
   - `PDF_RENDERER_URL` pointing to it;
   - its metrics and logs sent to the same observability stack, and its health checked by the API's circuit breaker;
   - still no outbound internet route from the renderer.

The adapter sends the token and supports TLS from the start, so step 4 is a deployment change. Hosted rendering stays excluded (§7).

### 4.2 Engine adapters

Common to all engines:

- **Adapter.** A new `PDFConverter` implementation per HTML engine; callers are unchanged. Config `PDF_RENDERER=chromedp|gotenberg|weasyprint` (default `chromedp` until rollout) and `PDF_RENDERER_URL`. Typst templates go through their own port (§4.3). Bootstrap (`cmd/api/bootstrap/modules/documents.go`) picks the implementation and fails loudly if a remote renderer is chosen without a URL.
- **Assets.** Templates must be self-contained: fonts, logos and images inlined (data URIs or multipart asset files), because the renderer has no network access. The inventory found no external URLs; keep it that way through template validation on save.
- **Container.** One `pdf-renderer` service (WeasyPrint and Typst) in dev, staging and production compose:
  - on the internal network only, with no published port;
  - a memory limit;
  - bounded concurrency;
  - a per-request timeout;
  - an exact image tag (policy for running services).
- **Observability.** Prometheus metrics scraped by the OTel collector, and logs to the same stack.
- **API image.** After a full release cycle on the new renderer in production, remove `chromium` from `docker/backend/Dockerfile` and the `chromedp` converter.

A (Gotenberg):
- `POST /forms/chromium/convert/html`, multipart with `index.html`;
- form fields: `paperWidth`/`paperHeight` (inches), the four margins, `printBackground=true`;
- `--chromium-max-concurrency`, `--api-timeout`, and URL deny-listing in the service flags.

D (hardened WeasyPrint):
- `docker/pdf-renderer`: Python slim + WeasyPrint + fonts (the template fonts, DejaVu, Noto for accents) and a minimal FastAPI app, the same pattern as the OCR sidecar. `POST /render/html` takes HTML, assets and options and returns a PDF; `/health` and `/metrics`;
- paper size and margins are passed as an `@page` rule injected ahead of the template CSS, so a template's own `@page` still wins where it defines one.

WeasyPrint fetches any URL or local file a document points to unless told otherwise, and it is CPU-bound Python. Hardening:

| Area | Measure |
|---|---|
| What a document can load | A custom URL fetcher that serves only `data:` URIs and the assets attached to the request; `http(s)`, `file:` and everything else are refused. CSS `@import` of URLs is refused the same way. Fonts come only from the image. |
| Input limits | Maximum HTML size, maximum total asset size, maximum page count (rendering stops past it), checked before rendering. |
| Time and memory | Renders run in a pool of worker processes, not threads: each render has a hard timeout that kills its worker, and workers are recycled after a fixed number of renders so memory cannot creep. Pool size is the concurrency. |
| Container | Non-root user, read-only root filesystem, `/tmp` on tmpfs, all capabilities dropped, `no-new-privileges`, memory and process-count limits, internal network with no outbound route, no secrets in its environment. |
| Input on the API side | The existing sanitizer and security validator (`sanitizer.go`, `security_validator.go`) still run on every template save and render. |
| Updates | Exact versions of WeasyPrint, pydyf and the image; the image is scanned in CI and rebuilt monthly under the image version policy. |

### 4.3 Typst templates

- **Template.** A Typst file per document type and layout, stored in `documents.templates` with a new `engine` column (`html` or `typst`), so versions and rollback work as today. Text in both languages comes from a translations block in the template, chosen by the document's language.
- **Data.** The same entity data the Handlebars templates receive today (from the assemblers), passed as JSON. Amounts and dates are formatted in Go before they are passed, so FCFA formatting and French dates stay in one place.
- **Agency settings.** Logo, colours, fonts from an allowed list, header and footer text, legal mentions, which optional blocks show, and line labels. These are passed as data; agencies never edit Typst markup.
- **Who edits.** Platform Admin only, in the existing template editor with a server preview. Agencies see their documents and settings, not the markup.
- **Rendering.** `POST /render/typst` on the same `pdf-renderer` container (Typst's Python binding, or its CLI), with the template, the JSON data and the assets. Typst reads nothing outside the request's files and has no network access; the same timeout, size and page limits apply.
- **Port.** A `TypstRenderer` port next to `PDFConverter`; `RenderingService` picks the engine from the template's `engine`. Callers of `GenerateDocument` don't change.
- **Agency-designed templates, later.** Two possible paths, to choose after the PoC: a form-based designer that arranges predefined blocks (and writes Typst behind the scenes), or letting agencies edit a restricted Typst file with the server preview. Until then agencies with their own HTML templates keep them on the HTML engine.

### 4.4 One pipeline for every document

Every PDF, whatever its type, follows the same stages:

1. **Request:** `GenerateDocument` (interactive) or a `render_document` job (bulk and events), with the document type, the entity and the language.
2. **Data:** the assembler for that document type (rent notice, lease, condition report, settlement, statement, ...) builds the data. A new document type adds an assembler here.
3. **Template:** resolved as today (agency template, else the platform default), with its engine (`html` or `typst`).
4. **Render:** the renderer container, by engine.
5. **Assemble (when needed):** merge annexes into one PDF, for example a lease with its condition report and house rules, or a settlement with its photos. Done in the renderer container (`pypdf` or `qpdf`) so the API stays free of PDF libraries.
6. **Seal (when the document type asks for it):** the Tier-1 PAdES signature and timestamp from the [document sealing proposal](../../agency/move-out-document-sealing-and-esign.md) for signed leases, condition reports and settlements; a stage of this pipeline, not a separate path.
7. **Store and record:** S3 and the document record, numbered and versioned; downloads, emails and portals serve the stored file.

Long legal documents (lease contracts, mandates) need page numbers, running headers, "page X of Y", keep-together clauses and initials boxes on each page. Both WeasyPrint (CSS paged media) and Typst support these; the PoC checks them on the lease contract.

### 4.5 Template fixes found on the way

Moving the lease documents onto the shared templates showed three engine faults that affected every agency's documents:

- **Comparison helpers were always true.** `{{#if (eq language "fr")}}` and `{{#if (gt amount 0)}}` (148 uses in the platform templates) returned the enclosing block's content, never empty, so English documents printed their French text and every conditional section or status badge showed. The helpers now return a boolean. No template on dev uses them as blocks (`{{#eq a b}}…{{/eq}}`); production agency templates are to be checked before deploying.
- **`format_date` did not exist** (only `formatDate`), so the termination notice printed no dates. Added as an alias, with the `DD/MM/YYYY HH:mm` format.
- **`brand.*`** (used by the termination notice) was not set; it is now an alias of `branding.*`.

## 5. PoC plan (about 5 days)

1. **Fixtures:** render the real templates with dev data (invoice, receipt, rent notice, owner statement, statement preview, plus every agency-owned variant in dev), in EN and FR, A4 and A5. Baseline PDFs and PNGs from the current path.
2. **Fidelity:** convert each candidate's PDF to PNG (`pdftoppm -r 100`) and diff it against the baseline. For WeasyPrint, list every template that differs, why (flex or grid feature, font, page break), and whether a CSS change fixes it. Check accents (é, è, ç, «»), FCFA amounts and page breaks.
3. **Typst port:** write the rent notice, the owner statement and the lease contract (the long legal document: page numbers, running headers, clauses kept together, signature block) in Typst (EN and FR, A4 and A5), from the same data, with agency settings for logo, colours and footer. Review them side by side with today's PDFs, and note how long each port took and what was hard, as a guide to the effort for the remaining document types.
4. **Hardening checks (WeasyPrint and Typst):** documents that point to an external URL, a local file and an oversized image; a document of thousands of pages; a render that never ends. Each is refused or stopped, and the worker comes back.
5. **Performance:** p50 and p95 latency for one document, then for a burst of 50 at concurrency 2, 4 and 8, against the current path. Record peak memory (`podman stats`) and image size.
6. **Month-start load test:** 2,000 notices (one large agency's month) across three dev agencies through the `pdf_bulk` queue, while a script calls a few API endpoints and opens template previews. Record documents per minute, drain time, renderer peak memory, API p95 during the run compared with an idle run, and preview wait time. Kill the renderer once in the middle: no document lost, the queue resumes.
7. **Gotenberg (A)** only as a fallback: run steps 1, 2 and 5 if WeasyPrint fails on fidelity. **Option B spike** (half a day) only if A is then chosen and shows a problem.
8. **Result:** a table in this document, and the decision recorded in the plan.

**Acceptance:**
- **A:** visually identical output; p95 no worse than today; bounded memory under a burst.
- **D:** identical output for the system templates; agency templates identical or fixed by an automatic CSS adjustment; p95 no worse than today; bounded memory; every hardening check passes.
- **E:** the three ported documents accepted in the side-by-side review; render time and memory clearly below WeasyPrint's; every hardening check passes; the Platform Admin can make a layout change in the editor without help.
- In every case, the API image without Chromium builds and passes the suites.
- **Load:** the 2,000-notice run completes with bounded renderer memory, API p95 within 20 % of the idle run, previews served in under 5 s while it runs, and no lost document after the renderer is killed.

## 6. Rollout

0. The pipeline in §4.1 ships first, on the current `chromedp` converter with concurrency 2. It fixes the consumer blocking, the acknowledgement timeouts and the unbounded memory before any engine changes, and it is what the PoC load test runs on.
1. Dev: add the `pdf-renderer` service, set `PDF_RENDERER` to the chosen engine, and run the live e2e plus a bulk rent-notice generation.
2. Staging: the same, then one week of normal use, including agencies' template previews.
3. Production: enable through config (no image change). Keep the `chromedp` path one release for rollback (`PDF_RENDERER=chromedp`).
4. If D: apply any CSS adjustments to agency templates through a versioned template update (it shows in their version history and can be rolled back).
4a. If E: move the platform templates to Typst one document type at a time (rent notice first). Agencies without their own template switch automatically; agencies with one keep it until they choose a Typst template.
5. Remove Chromium from the API image. Record the before and after image size and deploy time in the plan's log.

## 7. Decisions (2026-11-29)

| Question | Answer |
|---|---|
| Volume | A large agency has more than 500 owners and 500 renters, with about 2 notices a month each to renters and owners: 2,000 documents a month, 24,000 a year. |
| Delivery deadline | Set per agency. Default: renters by the 25th of the month, owners by the 28th. |
| Second host for rendering | Not at first (cost): a separate container on the existing server. A dedicated server can be brought in later if the container needs to move off (scaling step 4). |
| Hosted renderer | No, for any agency. |
| Commercial engine | No. |
| Typst | In the PoC, with the Platform Admin authoring templates at first. |

## 8. Implementation order

Each step is one PR, shippable on its own. Steps 1–3 need no engine decision.

| Step | What | Plan tasks | Size |
|---|---|---|---|
| 1 | ✅ `COPY --chown` in the backend Dockerfile (108 MB smaller image) | 3.1 | trivial |
| 2 | ✅ **Render-job pipeline on today's Chromium:** `render_document` River jobs, `pdf_interactive` and `pdf_bulk` queues, unique job per document, per-agency cap, `render_failed` and a regenerate list, adapter concurrency limit and circuit breaker, metrics and alerts. Event handlers only enqueue; the import notices become one job per lease. | 3.1a–3.1c | 1 week |
| 3 | ✅ **One pipeline for leases:** the rental lease, termination notice, renewal offer and receipt routes go through `GenerateDocument` with platform templates (EN/FR); `gofpdf` and `rental/infrastructure/pdf` removed. | 3.1e | 3–4 days |
| 4 | ✅ Browser print for HTML previews | 3.1d | 1–2 days |
| 5 | **PoC:** fixtures and baselines, the hardened `pdf-renderer` container (WeasyPrint and Typst), Typst port of the rent notice, owner statement and lease contract, hardening checks, performance and the 2,000-notice load test; results table and decision | 3.2–3.7 | about 5 days |
| 6 | Production renderer: adapters, `engine` column, the container in every environment, TLS and token, then staging and production through config | 3.3, 3.4, 3.8 | 1 week |
| 7 | If Typst: platform templates moved one type at a time (rent notice, then owner statement, then lease) | 3.7b | per type |
| 8 | Remove Chromium and `chromedp` from the API image | 3.9 | small |
| 9 | Annex merge and Tier-1 sealing as pipeline stages | 3.11 | with the sealing proposal |

## 9. PoC results (2026-11-29)

Step 5 of §8, plan tasks 3.2–3.7. Branch `feat/pdf-renderer-poc`. Engine-level evidence only: the 2,000-notice load test through the `pdf_bulk` queue (§5 step 6) was not run.

### 9.1 Setup

| Part | What |
|---|---|
| Renderer | `docker/pdf-renderer`: `python:3.13.17-slim-trixie`, WeasyPrint 70.0, pydyf 0.13.0, Typst 0.15.2 (Python binding), Pillow 13.0.0, pypdf 7.0.1, FastAPI 0.162.5, uvicorn 0.54.0. `POST /render/html` and `POST /render/typst` (multipart: the document, options or JSON data, asset files), `/health`, `/metrics`. Fonts: the exact Open Sans files of the API image (copied from alpine `font-opensans`) plus DejaVu for missing glyphs; `fonts.conf` maps Arial, Helvetica, Segoe UI, Roboto and the generic families to Open Sans, which is what fontconfig does on the API image today. |
| Hardening | Worker processes (pool size = concurrency) with a hard 30 s timeout that kills and replaces the worker; workers recycled after 200 renders; 1 GB address-space limit per worker; a URL fetcher serving only `data:` URIs and attached assets (a refused resource stops the render); HTML ≤ 2 MB, request ≤ 16 MB, ≤ 300 pages (WeasyPrint layout stops at page 301), images ≤ 25 MP checked before decoding; Typst limited to the request's files, system fonts ignored. Container: user 1001, read-only root, `/tmp` on tmpfs with `noexec`, all capabilities dropped (`CapEff` 0), `no-new-privileges`, 1 GB memory, 128 processes, internal network only. |
| Dev compose | `docker/pdf-renderer/docker-compose.pdf-renderer.yml`: its own project (`pdfpoc`) and network, so the dev stack is untouched. |
| Harness | `tools/pdfpoc`: a Go program renders each fixture to HTML with the real `HandlebarsEngine` (through `RenderingService.RenderTemplateToHTML`) and to PDF with `ChromeDPPDFConverter` in an `alpine:3.24` + Chromium 158 container (the API runtime base): the current path. Python scripts send the same HTML to WeasyPrint, rasterise with `pdftoppm -r 100`, diff, and run the hardening checks and benchmarks. `bash tools/pdfpoc/run.sh` drives everything. |
| Fixtures | The 8 platform templates of `configs/reference/document_templates.json` (rent notice, invoice, receipt, owner statement, renter account statement, lease, termination notice, renewal offer) in EN and FR on A4, plus A5 for the invoice and receipt (the only ones without their own `@page` size): 20 documents. Plus the 19 agency templates kept in `docs/proposals/agency/templates`, with their sample data (FR): 39 in all. Agency branding with a PNG logo and stamp inlined as data URIs, FCFA amounts, accents. |
| Machine | Apple silicon laptop, podman VM with 4 vCPU and 6 GB. Absolute times are not production times; the ratios between engines are what matters. |

The agency templates stored in the dev database were not exported (the PoC did not touch the dev database); the 19 repository templates are the files agencies load them from.

### 9.2 Fidelity: WeasyPrint against today's Chromium

37 documents compared (two fail on the current path, see 9.6). Figures are for the whole document: `ink4` is the share of inked pixels with no ink within 4 px on the other engine's page (it ignores anti-aliasing and the small vertical drift from line-height rounding). Every page was also reviewed side by side (`out/diff/weasyprint/*.png`).

| Result | Documents | ink4 | Cause |
|---|---|---|---|
| Same layout | 22. Platform: lease, renewal offer, renter account statement, termination notice (EN/FR each), receipt A5 (EN/FR). Agency: lease, renewal, proforma (3), first invoice (2), owner statement (2), owner account statement, rental invoice, renter account statement. | 0–2.4 %; owner account statement 9.3 % (a 4 px shift on page 2) | Glyph positions differ by a pixel; same pages, same breaks. |
| Same content, a page break falls elsewhere | 6: invoice A4 and A5 (EN/FR), receipt A4 (EN/FR) | 19–50 % | Chromium splits the totals block (a flex box) across two pages; WeasyPrint does not fragment flex containers and moves the block whole to the next page. The WeasyPrint result reads better; nothing to fix. |
| Fixed by one automatic rewrite | 5: rent notice (EN/FR); agency rent notice, rental invoice and renter statement (modern) | 37–49 % before, 2.8–6.5 % after | WeasyPrint sizes `display: inline-flex` boxes too narrow, so the period "pill" wraps and everything below moves down 17 px. Rewriting `display: inline-flex;` to `display: inline-block; white-space: nowrap;` restores the layout. |
| Needs a manual CSS change | 4: agency rent receipt (standard, stamped, modern, modern stamped) | 4–40 % | `writing-mode: vertical-lr` (the vertical "printed by" strip) is not supported, so the strip prints horizontally. The two modern receipts also pin the signatures to the page bottom with `html, body { height: 100% }` and a flex column; WeasyPrint places them right after the content. Fix: `transform: rotate(-90deg)` for the strip and `position: fixed` for the signature block. On the modern stamped receipt, today's Chromium output spills onto a second page; WeasyPrint keeps one. |

Text: no word of the baseline is lost apart from the vertical strip above. Accents, `« »`, FCFA amounts with the French narrow no-break space, and `@page` sizes and margins match. One glyph differs in WeasyPrint's favour: the receipt's "✓ PAYMENT RECEIVED" check mark is blank today (Open Sans has no ✓ and the API image has no other font) and drawn by WeasyPrint from DejaVu.

Fonts matter more than the engine: with Debian's own Open Sans (an older build), or with DejaVu picked for "Arial", every document differed by 50–90 %. Shipping the same font files and the same family mapping as the API image removed that.

### 9.3 Hardening checks

Every hostile document was refused or stopped, and the next normal render on the same renderer succeeded every time (`tools/pdfpoc/scripts/hardening.py`).

| Check | WeasyPrint | Typst |
|---|---|---|
| External URL: `<img src="https://…">`, CSS `@import`, `@font-face url()`; Typst `image("https://…")` | 422 `resource_refused`, nothing fetched | 422: read as a file path inside the project, not found |
| Local file: `file:///etc/passwd` as image and as stylesheet, relative `../../../etc/passwd`; Typst `read("/etc/passwd")`, `read("../../../../etc/passwd")` | 422 `resource_refused` | 422: "file not found" inside the project root, or "would escape the project root" |
| Oversized image: 20,000 × 20,000 PNG (400 MP, a few kB on disk) as data URI or attached asset | 422 `image_too_large`, before decoding | 422 `image_too_large`, before compiling |
| 5,000 pages | 422 `too_many_pages` after 1.5 s (layout stops at page 301) | 422 `too_many_pages` after 1.5 s (5,001 pages compiled, then refused) |
| Endless or runaway render | 30,000-row table (1.9 MB): worker reached its 1 GB limit after 16 s and was replaced (500 `render_crashed`). 2,000 nested flex boxes: 422 `too_complex`. HTML over 2 MB: 413. | Loop of 10¹² steps: 504 `render_timeout` at 30 s, worker killed and replaced. `while true`: refused by Typst itself (422, "condition is always true"). 100 M-element array: worker reached 1 GB and was replaced. Exponential recursion `f(60)` renders in 20 ms (Typst memoises it). |
| Container | No route out: "Network is unreachable" to an IP address, no DNS. User 1001, all capabilities 0, `NoNewPrivs` 1, root filesystem read-only, only `/tmp` writable. Same for both engines (one container). | |

Worker restarts are counted in `pdf_renderer_worker_restarts_total{reason}` (`timeout`, `memory_limit`, `crashed`, `recycled`).

### 9.4 Performance

One-page rent notice (FR, A4, logo). Single: 20 sequential renders after warm-up. Burst: 50 documents sent `c` at a time to a renderer (or Chromium render gate) of concurrency `c`. Peak memory is the container's cgroup `memory.peak`, with a fresh container for each run. Chromium is today's path: one Chromium started per document, through the process render gate.

| | Chromium (today) | WeasyPrint | Typst |
|---|---|---|---|
| Single, p50 / p95 | 650–770 / 820–850 ms (3.3 s for the very first render) | 140 / 150 ms | 18 / 21 ms |
| Burst c=2: p50 / p95, wall time | 964 / 1,349 ms, 24.7 s | 152 / 235 ms, 4.1 s | 21 / 104 ms, 1.0 s |
| Burst c=4 | 1,974 / 5,757 ms, 29.2 s | 260 / 592 ms, 4.0 s | 26 / 33 ms, 0.35 s |
| Burst c=8 | 6,095 / 10,483 ms, 44.9 s | 314 / 535 ms, 2.2 s | 68 / 212 ms, 0.64 s |
| Peak memory c=2 / 4 / 8 | 699 MB / 1.05 GB / 1.77 GB | 291 / 385 / 628 MB | 256 / 371 / 600 MB |
| Throughput at c=2 | 2 documents/s | 12 documents/s | 48 documents/s |

Renderer memory is mostly idle workers (about 95 MB each, with both engines loaded in every worker: 206 MB idle at c=2); renders add 40–90 MB at c=2. Chromium's memory grows with every concurrent browser. On this 4-vCPU VM Chromium gets slower beyond c=2, because every browser start competes for CPU, while WeasyPrint and Typst keep scaling. The 2-page lease contract took about 115 ms with WeasyPrint and 50 ms with Typst, HTTP included. Single-run figures vary by up to 2× between runs on this laptop (the c=4 WeasyPrint single run measured p50 400 ms); the table gives the stable values.

At c=2 a large agency's month (2,000 documents, §4.1) takes about 3 min with WeasyPrint and under 1 min with Typst, against about 17 min today.

| Image | Uncompressed | Compressed (gzip) |
|---|---|---|
| `pdf-renderer` (WeasyPrint + Typst + fonts) | 353 MB | 116 MB |
| alpine 3.24 + Chromium 158 (the rendering part of today's API image, plus a 20 MB test binary) | 878 MB | 359 MB |

### 9.5 Typst port

Ported: the rent notice (platform template), the owner statement (the agency `owner_statement_modern` layout, because the platform owner statement fails today, see 9.6) and the lease contract (platform lease plus nine standard clauses from the data, so it runs to several pages). Files are in `tools/pdfpoc/typst/`; `maagi.typ` holds the shared helpers (data loading, labels, footer, cards). The data is the fixture JSON with amounts and dates already formatted by the Go helpers (`*_fmt` keys added by the harness, the contract of §4.3). Agency settings (logo, primary colour, tagline, footer text, address, phone, website) come from the `branding` object; labels come from a translations block chosen by `language`.

| Document | Port time | Result |
|---|---|---|
| Rent notice | about 15 min, including the shared helpers | Same design as the HTML (accent bar, tenant card, pills, property table, items table, amount in words, signature, penalty notice, footer pinned to the bottom). EN and FR. On A5 it flows onto 2 pages: the design is for A4. |
| Owner statement | about 10 min | Owner card, collections per site, collections summary, expenses, general summary, payout, signatures; running header from page 2; section headings never left alone at a page bottom; summary, payout and signatures kept together. The stamp was left out. |
| Lease contract | about 10 min | Running header from page 2, "Page X of Y", initials boxes for both parties on every page, every article kept whole, signature block never split. EN and FR texts. |

These times are for the PoC author, who knew Typst. A Platform Admin new to Typst should plan about a day for the first template and two to four hours for each further one.

What was hard:
- **CSS habits do not carry over.** Line boxes differ: matching the HTML row heights needed `top-edge: "ascender"`, `bottom-edge: "descender"` and a tuned `leading`. Rounded tables need a clipping block around the table. Everything else (grids, fills, borders, running headers, page counters, keep-together) was shorter to write than in CSS.
- **Error messages.** The Python binding's exception text has no location. The renderer now returns Typst's diagnostic with file, line and column, which made the remaining errors quick to fix. Two of the three errors in the port were dictionary keys that are Typst keywords (`and`, `none`).
- **Formatting stays in Go.** The templates only print `*_fmt` strings, so the assemblers (or the adapter, as the harness does) must provide them; FCFA amounts and French dates keep one implementation.

Not done: the side-by-side review by the product owner, and a layout change by a Platform Admin in the editor (both part of the acceptance in §5).

### 9.6 Template faults found on the way

These affect today's documents, whatever the engine:

- **The platform "Default Owner Statement Template" does not render.** It calls `{{formatCurrency data.previousBalance}}` with one argument; the helper takes three (amount, currency, locale), so the Handlebars render fails. It is not the default (`is_default: false`), but an agency that selects it gets an error.
- **CSS in `css_content` is never applied.** The generation path passes only `version.HTMLTemplate` to the renderer. The termination notice, move-out condition report, move-out settlement and tax statement keep their styles in `css_content` and have no `<style>` in their HTML, so they print unstyled today.
- **The receipt's payment method is empty.** The template calls `upperCase`; the registered helper is `uppercase`.
- **Missing glyphs.** The API image has Open Sans only, so any character Open Sans lacks (✓ on the receipt) prints blank.

### 9.7 Recommendation against the §5 acceptance criteria

| Criterion | WeasyPrint (D) | Typst (E) |
|---|---|---|
| Output | System templates: same layout for 10 of 18 documents, the rent notice (2) after one automatic rewrite, invoice and A4 receipt (6) differ only in where a page breaks. Agency templates: 15 of 19 same layout or fixed by the rewrite; the 4 rent receipts need a manual CSS change. | Three documents ported; awaiting the side-by-side review. |
| p95 no worse than today | Yes: 150 ms single and 235 ms in a burst at c=2, against 850 ms and 1.35 s. | Yes: 21 ms and 104 ms. |
| Bounded memory under a burst | Yes: 291 MB peak at c=2, under the 1 GB limit (Chromium 699 MB). | Yes, same container (256 MB at c=2). |
| Clearly faster and lighter than WeasyPrint | — | About 7× faster per document. Memory per render cannot be separated in one container; the idle workers dominate. |
| Every hardening check passes | Yes | Yes |
| Platform Admin makes a layout change without help | — | Not tested |
| API image without Chromium builds and passes the suites | Not done in the PoC (§8 step 8) | |
| Load test: 2,000 notices, renderer killed | Not done | |

**Recommendation:**

1. **HTML templates: hardened WeasyPrint.** It meets the fidelity bar once the `inline-flex` rewrite is applied as a versioned template update (§6 step 4), it is about 5× faster than today with less than half the memory, and it passes every hardening check. The four rent receipt templates get a manual, versioned CSS change before the agencies using them switch. Gotenberg is not needed.
2. **Platform templates: Typst, starting with the rent notice** (§8 step 7), once the product owner accepts the three ported documents side by side and a Platform Admin has made one layout change in the editor. It is another 7× faster than WeasyPrint, and its long-document features (running headers, page X of Y, keep-together, initials) were the easiest part of the port.
3. **One `pdf-renderer` container as built here:** concurrency 2, 1 GB limit, 300-page cap, 30 s timeout. Keep the per-worker memory cap, or lower the HTML limit to 1 MB: a 1.9 MB table reaches 1 GB in WeasyPrint.
4. **Fix the template faults in 9.6** independently of the engine: the owner statement helper call, the ignored `css_content`, the `upperCase` helper, and DejaVu next to Open Sans in whichever image renders.
5. **Before rollout:** run the 2,000-notice load test (§5 step 6) on the production adapter (§8 step 6), and run the same harness on the agency templates stored in staging and production.

## 10. Review and next step (2026-11-30)

The product owner reviewed the outputs:
- **WeasyPrint:** the moved page breaks and the slightly taller cards on the modern receipts are accepted.
- **Typst:** the designs of the rent notice, owner statement and lease are accepted.

Done after the review:
- **Modern receipts on A5:** the worst case (cheque, part payment, late fee, cheque note) fits on one page in both engines. Overpayment shows as a green "Avoir reporté" row; a part payment stays red. The stamp sits higher.
- **Typst stamp:** shared helper `stamp()`, drawn when the agency has a stamp.
- **Owner statement Deductions:** a section separate from Expenses (proposal; the assembler change is listed in the architecture document, §8).
- **New French Typst templates:** commercial lease (`commercial_lease.typ`, 25 articles) and lease renewal (`lease_renewal.typ`), from an agency's contracts. They share `contract.typ` and carry the "Agent immobilier agréé" licence mark with its order number and date. Contract terms are worked out from a start date and a number of months.
- **Renderer:** `RAYON_NUM_THREADS=1` and `MALLOC_ARENA_MAX=2`. Without them, workers hit their address-space limit after many renders (Typst threads and glibc arenas), and 1 render in 15 crashed. With them, 126 renders in a row succeeded.

**Decision:** keep both engines in the one renderer. The target architecture, how each existing API uses it, and the path from PoC to production are in [PDF Rendering: End-to-End Architecture](pdf-rendering-architecture.md).
