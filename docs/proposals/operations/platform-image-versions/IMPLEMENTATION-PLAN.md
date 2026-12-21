# Platform Image Versions — Implementation Plan

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-11-27 | Initial plan: phases 0–7 from the proposal; phase 0 done, phase 1 in review. |
| 0.2 | 2026-11-27 | Policy agreed. Phases 3 (PDF renderer), 4 (OCR trim + RapidOCR PoC) and 6.2 (PostgreSQL 18/19 + pgvector) expanded into tasks from their proposals. |
| 0.3 | 2026-11-27 | Phase 3: WeasyPrint added to the PDF PoC, Typst ruled out. French-ready search linked (tracked in its own proposal). |
| 0.4 | 2026-11-29 | Phase 3: rendering pipeline for load (render jobs, two queues, backpressure) added as 3.1a–3.1d, shipped before the engine change; month-start load test in the PoC. |
| 0.5 | 2026-11-29 | Phase 3: PoC is now hardened WeasyPrint and Typst (Platform Admin templates), Gotenberg as fallback; no hosted or commercial renderer; a dedicated rendering server only as a later scaling step. |
| 0.6 | 2026-11-29 | Phase 3 covers every PDF: legacy `gofpdf` lease generator retired into the pipeline (3.1e), lease contract in the Typst port, annex merge and sealing as pipeline stages (3.11); implementation order in the proposal §8. |
| 0.7 | 2026-11-29 | Phase 3 steps 1–4 implemented in one PR (3.1, 3.1a, 3.1b, 3.1d, 3.1e; 3.1c partly): render gate, render jobs, render failures list, lease documents on the documents module, browser printing of previews. Found and fixed: comparison helpers always true in templates, missing `format_date`. |
| 0.8 | 2026-11-29 | Phase 3 PoC (step 5): 3.2 and 3.5b done, 3.4, 3.5, 3.5a and 3.6 in progress, 3.7 recommendation recorded (proposal §9). |
| 0.9 | 2026-11-30 | 3.3 and 3.4 done (renderer adapters, PR 2 of the PDF rendering architecture): `maagi-pdf-renderer` in every stack, pinned and built for amd64 and arm64, bearer token, `PDF_RENDERER` switch (Chromium stays the default), `template_versions.engine`. OCR image pinned. |
| 0.10 | 2026-12-04 | 3.12 added: generation jobs and document revisions (PR 3 of the PDF rendering architecture), one PR in five steps; 3.12a (revisions) done on the branch. |
| 0.11 | 2026-12-05 | 3.12b (user-started generation as a job) done on the branch; first-time rent notice generation moved to 3.12d. |
| 0.12 | 2026-12-05 | 3.12c (UI: preparing state, render notices, version history) done on the branch. |
| 0.13 | 2026-12-05 | 3.12d (remaining in-request renders moved to jobs) done on the branch. |
| 0.14 | 2026-12-05 | 3.12e load test passed on dev (2,000 documents, renderer stopped for a minute); all of 3.12 done on the branch, to push once reviewed. |
| 0.15 | 2026-12-05 | 3.12f: the documents hub pages, searches and sorts on the server (found by the load test). |
| 0.16 | 2026-12-05 | 3.12g: the Documents Hub shows documents only (rule agreed 2026-12-05); storage on the AWS SDK v2 without MinIO; document numbers taken in one statement (race found by the load test). |
| 0.17 | 2026-12-05 | Phase 2: OTel collector 0.166 (components renamed), Garage 2.6, otel-lgtm 0.41.2 and Mailpit 1.34.1 tested on dev, in one PR replacing Dependabot #1323–#1326. |
| 0.4 | 2026-11-28 | Phase 1b (urgent): production backups. Production rollout of phase 1 recorded. |
| 0.5 | 2026-11-28 | Phase 2: Temporal UI, Traefik 3.8 and Temporal 1.32 merged; Traefik dashboard fixed; otel-lgtm 0.41 with the Tempo 3 config. Temporal stays off on staging. |
| 0.6 | 2026-11-28 | Phase 6.2: target PostgreSQL 18 decided; open facts checked (pgvector not trusted, Alpine 3.24 has the 18 client, locale args, French search on 18); timing before production traffic grows. |

Proposal and process: [README.md](README.md). Update this file in the same PR as each change. Record the date, versions and anything learned in the log at the end.

Status: ✅ done · 🟡 in progress · ⬜ not started · ⏸ needs a decision

## Phase 0 — Stop build drift (✅)

| # | Item | Status | Where |
|---|---|---|---|
| 0.1 | Vitest keeps jsdom storage on Node 25+ (`--no-experimental-webstorage`) | ✅ | #1288 |
| 0.2 | CI reads Node from `.nvmrc`; no more `>=24` | ✅ | #1288 |
| 0.3 | Pre-push runs the frontend suite when `frontend/maagi-ui` changes; `core.hooksPath` made relative so each worktree runs its own hook | ✅ | #1288 |
| 0.4 | Node 26 (`.nvmrc`, `node:26-alpine` builders, local nvm default) | ✅ | #1289 |

## Phase 1 — Exact pins for running services, minor tags for build bases (🟡)

Branch `chore/pin-docker-images`.

| # | Item | Status | Notes |
|---|---|---|---|
| 1.1 | Postgres `17-alpine` → `17.12-alpine` (prod DB, staging, dev) | 🟡 | Prod runs 17.9, so this is a patch upgrade. |
| 1.2 | Redis `7-alpine` → `7.4.12-alpine` (prod, staging); dev `8-alpine` → `8.12.0-alpine` | 🟡 | Version alignment is phase 6. |
| 1.3 | NATS `2-alpine` / `2.12-alpine` → `2.15.3-alpine` everywhere | 🟡 | Prod runs 2.12.5. Dev upgraded and verified 2026-11-27. |
| 1.4 | Vault `1.21` → `1.21.4` | 🟡 | |
| 1.5 | Traefik `v3.6` → `v3.6.25` | 🟡 | |
| 1.6 | Build bases on minor tags: `nginx:1.31-alpine`, `alpine:3.22`, `python:3.11-slim`, `golang:1.27-alpine`, `node:26-alpine` | 🟡 | Policy §3. |
| 1.7 | Backup image `alpine:3.21` (end of life) → `alpine:3.22` | 🟡 | `pg_dump` 17.12 checked. |
| 1.8 | Dependabot for Dockerfile and compose images, excluding stateful majors | 🟡 | `.github/dependabot.yml` |
| 1.9 | `scripts/ops/check-image-versions.py` (inventory, step 1 of the process) | 🟡 | |
| 1.10 | Staging (automatic on merge): `compose up -d postgres redis nats` recreates all three on their new tags; verify | ⬜ | Checks: `nats-server --version` = 2.15.3; stream and consumer counts unchanged (`/jsz`); API log shows `NATS reconnected`; `postgres --version` = 17.12. |
| 1.11 | Production app server (manual deploy, in a window): infra `up -d` recreates NATS, Redis, Vault (+ unseal) and Traefik | ⬜ | The infra step hides failures (`2>/dev/null`), so check `docker ps` and versions after. Traefik restart briefly interrupts all traffic. Vault may need unsealing. |
| 1.12 | Production DB server: Postgres is started with `--no-recreate`, so the 17.12 pin does **not** apply on deploy. Take a backup, then `docker compose up -d postgres` in the window; verify `postgres --version` | ⬜ | 17.9 → 17.12 is a patch release; same data format. |

## Phase 1b — Production database backups (🟡 urgent)

Found on 2026-11-28 during the phase 1 rollout: production had **no backups in the bucket**. Runbook: [database-backup-runbook.md](../../../operations/database-backup-runbook.md). Branch `fix/db-backups`.

| # | Item | Status | Notes |
|---|---|---|---|
| 1b.1 | Vault backup role: `BYPASSRLS` + `pg_read_all_data` (read-only), and a `backup-role` command in the setup script | 🟡 | Old role: `NOINHERIT` + switch-only `app_readonly` could read nothing; 174 tables force RLS. |
| 1b.2 | `backup.sh`: credentials read per run, roles + all three databases (`maagi_db`, `temporal`, `temporal_visibility`) in custom format, archive check, upload size check, one folder per run, BusyBox-compatible retention, explicit failure | 🟡 | |
| 1b.3 | `entrypoint.sh`: settings captured for cron; job output to `docker logs` | 🟡 | cron jobs ran with an empty environment |
| 1b.4 | `healthcheck.sh` + compose healthcheck: unhealthy after a failed or overdue (26h) backup | 🟡 | |
| 1b.5 | Vault Agent renders the backup credentials into `secrets/backup/`, mounted as a directory | 🟡 | A single-file mount keeps the replaced (expired) file. |
| 1b.6 | Deploy: `up -d --no-deps --build backup` and copy `healthcheck.sh` | 🟡 | The backup step had recreated Postgres (2026-11-28 03:26) despite `--no-recreate`. |
| 1b.7 | Rehearsal in throwaway containers (copy of dev, S3 stand-in) | ✅ | See log. |
| 1b.8 | Production rollout (runbook §2): read-only checks, `backup-role`, DB deploy, manual run, restore test | ✅ | 2026-11-28: run `20261128T054204Z` uploaded to Hetzner and restored with identical counts. Rollout found three more bugs (fixed on `fix/vault-backup-role-prereqs`): `backup-role` demanded DB settings; a comment inside the continued `vault write` dropped the statements; the deploy never recreated Vault Agent. |
| 1b.12 | Vault revocation: `DROP OWNED` before `DROP ROLE` (API and backup roles); one-time clean-up of 587 expired users (runbook §5) | 🟡 | Bare `DROP ROLE` failed on users holding `USAGE ON SCHEMA app`. Clean-up done 2026-11-28: 587 dropped, 0 kept, 3 live users remain. Open: confirm Vault's revocation statements are updated in production and that expired users stop accumulating (recheck in a few days). |
| 1b.9 | Monthly restore test (runbook §4), first one with the rollout | ⬜ | Record in the runbook's log. |
| 1b.10 | Alert on an unhealthy backup container (beyond `docker ps`) | ⬜ | Hook into the existing monitoring. |
| 1b.11 | Staging backup (`maagi-backup`, local files) reviewed against the same problems | ⬜ | Separate service. |

## Phase 2 — Pinned but behind (⬜)

Expected through Dependabot PRs; follow process steps 4–10.

| # | Item | Status | Notes |
|---|---|---|---|
| 2.1 | Temporal server/admin-tools 1.31.0 → 1.31.5 | ➖ | Superseded by 2.2. |
| 2.2 | Temporal 1.31 → 1.32 | ✅ | #1298 + #1299 merged. No schema change in 1.32. Staging has never run Temporal and stays off (Temporal may be removed); production upgraded in place. Leftover 1.31 pins in `Makefile` and `scripts/ops/temporal-prod.sh` (CLI only). Production 2026-11-28. |
| 2.3 | Temporal UI 2.51 → 2.58 | ✅ | #1297. |
| 2.4 | OTel collector 0.141 → 0.166 | 🟡 | Replaces #1325. Our config ran unchanged but `hostmetrics` and `otlp` are deprecated aliases: renamed to `host_metrics` and `otlp_grpc` (0.141 rejects the new names, so they ship with the bump). The `/hostfs/hostfs` filesystem scrape errors of 0.141 are gone. Verified on dev. Staging's deploy doesn't recreate the collector (manual step, like observability); production at its next deploy. |
| 2.5 | otel-lgtm 0.28 → 0.41 | ✅ | Replaces #1295. Tempo 2 → 3: the old Tempo overlay makes Tempo exit at start; overlays rewritten from the 0.41.1 bundle, retention moved to `overrides.defaults.compaction.block_retention`. Verified on dev. Staging's deploy doesn't recreate observability (manual step). Production 2026-11-28. |
| 2.6 | Traefik 3.6 → 3.8 | ✅ | #1296 (staging OK). #1304 fixed the dashboard under `/traefik` (`api.basePath`; the problem predated 3.8). Follow-up: set `aliasHeadersStrategy` on the entry points (3.7.12+ warns when unset). Production 2026-11-28. |
| 2.7 | Garage 2.1 → 2.6 (staging, dev) | 🟡 | Replaces #1324. **No downgrade from 2.5 on**: take `garage meta snapshot` on staging before the deploy. Lifecycle endpoints need owner keys (2.5; unused here). `s3_api.public_endpoint` (2.5) optional: we presign our own URLs. 2.2, 2.3 and 2.6 fix checksum and signing cases the AWS SDK v2 client hits. Verified on dev: same 20,495 objects, existing PDFs read, new render stored, upload/download/delete. Production uses external S3. The staging deploy recreates Garage (seconds of storage downtime). |
| 2.8 | otel-lgtm 0.41.1 → 0.41.2 | 🟡 | Replaces #1323. Only bundled change: Tempo `query_end_cutoff: 5s`, merged into the dev overlay; production keeps Tempo's 30 s. Loki and Prometheus bundles unchanged. Verified on dev. Staging: manual recreate. |
| 2.9 | Mailpit 1.33.1 → 1.34.1 (staging) | 🟡 | Replaces #1326. Security fix (crafted message crashed the SMTP server). Removed deprecated settings: none used; `MP_MAX_AGE=30d` still accepted. Tested in a throwaway container with staging's settings. Recreated by the staging deploy. |
| 2.8 | MailHog → Mailpit (dev) | ⬜ | Replacement: SMTP and UI ports, env. |

## Phase 3 — Backend image size and the PDF renderer (⬜)

Proposal: [pdf-rendering-service.md](pdf-rendering-service.md).

| # | Item | Status | Notes |
|---|---|---|---|
| 3.1 | `COPY --chown` instead of `chown -R` (removes a duplicate 108 MB layer) | ✅ | Built locally: 959 MB, binary owned by `appuser`. |
| 3.1a | Event handlers (`invoice.created`, `import.job.completed`) and bulk callers enqueue a River `render_document` job instead of rendering; one job per lease for import notices | ✅ | Rent notices, import notices, online-payment receipts (sent after rendering) and owner statements. Receipts and statements render immediately if queuing fails. Proposal §4.1, items 1 and 3. |
| 3.1b | Render limit with a slot kept for on-screen requests, one `pdf_bulk` queue, unique jobs per document, small batches first, render failures list for agency admins | ✅ | Differs from §4.1: one queue plus a reserved slot instead of two queues; batch-size priority instead of a per-agency cap (River's per-key limits are in River Pro). `documents.render_failures`, `GET/PATCH /api/v1/documents/render_failures`. |
| 3.1c | Adapter concurrency limit, retryable 429/503, circuit breaker; logos sent once by content hash; TLS and a shared token supported so the renderer can later move to its own server | 🟡 | Concurrency limit (`PDF_RENDER_CONCURRENCY`, default 2) and metrics done. The rest belongs to the remote renderer adapter and moves to 3.3. |
| 3.1d | Template editor previews printed by the browser from the HTML preview | ✅ | "Print or save as PDF" on the document preview, the owner statement preview and the renter account statement. |
| 3.1e | Rental lease agreement, termination notice, renewal offer and receipt routes through `GenerateDocument` with platform templates (EN/FR); remove `gofpdf` and `rental/infrastructure/pdf` | ✅ | New platform template "Lease Renewal Offer - Default". The routes stay until the new path is confirmed (3.1f). |
| 3.1f | Remove the rental document routes (`/api/v1/rental/documents/...`) | ⬜ | After confirmation that the new implementation works; only the old frontend calls them. |
| 3.2 | PoC fixtures: the real templates (invoice, receipt, rent notice, owner statement, preview) × EN/FR × A4/A5 rendered by the current path | ✅ | `tools/pdfpoc`: 8 platform templates × EN/FR (A5 for invoice and receipt) + 19 agency templates from `docs/proposals/agency/templates`, rendered by the Handlebars engine and `ChromeDPPDFConverter` in alpine + Chromium 158; PNGs with `pdftoppm -r 100`. The platform owner statement fails on the current path (proposal §9.6). Agency templates in the dev database not exported. |
| 3.3 | `PDF_RENDERER=chromedp\|gotenberg\|weasyprint` and `PDF_RENDERER_URL` in bootstrap (fail loudly if the URL is missing); `WeasyPrintPDFConverter` (and `GotenbergPDFConverter` only if needed) implementing `PDFConverter`; `TypstRenderer` port and `engine` column on templates | ✅ | `PDFEngine` interface (Chromium, WeasyPrint); `PDF_RENDERER` = `chromedp` (default) or `weasyprint`, startup fails on an unknown engine or a missing URL/token. `PDFRendererClient` (HTML and Typst): bearer token, 3 attempts with backoff and Retry-After on 5xx/network errors, no retry on refused documents (4xx, code kept), circuit breaker (5 failures, 30 s). `documents.template_versions.engine` (`html`/`typst`, default `html`); a Typst version is refused by the HTML path until the Typst store (PR 4). Gotenberg not needed. |
| 3.4 | Dev compose: `docker/pdf-renderer` (WeasyPrint + Typst + fonts + FastAPI `/render/html`, `/render/typst`, `/health`, `/metrics`), hardened as in proposal §4.2 (restricted URL fetcher, input limits, process pool with timeouts, non-root read-only container, no outbound route); Gotenberg service only if the fallback is needed | ✅ | `maagi-pdf-renderer` in dev (loopback port 8090), staging and production (internal `maagi-render` network shared with the API only). Image `ghcr.io/ethoscloud/maagi/pdf-renderer:<docker/pdf-renderer/VERSION>`, built for amd64 and arm64 by `build-pdf-renderer-image.yml`, which refuses to overwrite a published version and checks the compose pins. Render routes need `PDF_RENDERER_TOKEN` (fail closed without one); the deploys write it from the secret, or derive it from `ENCRYPTION_KEY`. Deploys fail when the renderer isn't healthy. Gotenberg not needed. |
| 3.5 | Template audit: no external URLs; fonts and logos inlined | ✅ | The 8 platform and 19 repository agency templates load nothing external (the strict fetcher refused nothing). Stored templates checked on 2026-12-13 with `scripts/ops/pdf-template-audit.sh` (read-only; ignores comments): no template loads anything external or uses `{{#eq}}`-style block helpers in dev, staging or production. Dev (39 agency templates) and staging (29) have nothing to fix. Production (35) has 3 templates in demo agencies to fix before the switch: AGIRE Group DEMO "rental invoice modern" (`inline-flex`) and "rent receipt modern" (`writing-mode`), and MAAGI Demo Company "Invoice template" (`inline-flex`). In every environment 4 platform templates keep their CSS in `css_content`, which generation ignores with either engine (proposal §9.6): move-out condition report, move-out settlement, termination notice, tax statement. |
| 3.5a | Typst port of the rent notice, owner statement and lease contract (EN/FR, A4/A5) with agency settings; side-by-side review; port effort noted | 🟡 | Ported (`tools/pdfpoc/typst/`), about 10–15 min each for an author who knows Typst; lease with running header, page X of Y, initials, keep-together and signature block. A5 only for the rent notice (flows onto 2 pages). Side-by-side review by the product owner pending. |
| 3.5b | Hardening checks for both engines: external URL, local file, oversized image, huge page count, endless render | ✅ | All refused or stopped, worker recovers every time (proposal §9.3). |
| 3.6 | PoC measurements for WeasyPrint and Typst (Gotenberg only as fallback): visual diff against the current output (system and every agency template), list and fix WeasyPrint flex/grid differences, p50/p95, a burst of 50 at concurrency 2/4/8, peak memory, image size, month-start run of 2,000 notices with a renderer kill | 🟡 | Done except the 2,000-notice run (proposal §9.2, §9.4). WeasyPrint: 22 of 37 documents same layout, 6 differ only in a page break, 5 fixed by one automatic rewrite (`inline-flex`), 4 rent receipts need a manual change (`writing-mode`). p95 single: Chromium 850 ms, WeasyPrint 150 ms, Typst 21 ms; peak at c=2: 699 / 291 / 256 MB; renderer image 116 MB compressed. |
| 3.7 | Decision: hardened WeasyPrint for agency HTML templates if faithful, else Gotenberg; Typst for platform templates if it meets its acceptance | ⏸ | Recommendation in proposal §9.7: WeasyPrint for HTML templates (with the automatic rewrite and a manual fix for the 4 receipts); Typst for platform templates, rent notice first, after the side-by-side review and a Platform Admin editing trial. Awaiting sign-off. |
| 3.7a | If WeasyPrint: CSS adjustments applied to agency templates as a versioned template update | ✅ | Visible in their version history; can be rolled back. The repository templates are already fixed (`inline-block` + `nowrap`, a rotated strip, a fixed signature block), and dev and staging copies match them. The 3 production templates listed in 3.5 belong to demo agencies and stay as they are (product owner, 2026-12-13): agencies upload and maintain their own templates. |
| 3.7b | If Typst: platform templates moved one document type at a time (rent notice first) | ⬜ | Agencies with their own HTML template keep it. |
| 3.8 | Staging then production rollout through config; `chromedp` kept one release | ⬜ | |
| 3.9 | Remove Chromium and the `chromedp` converter from the API image; record image size and deploy time | ⬜ | Target: API image about 120 MB. |
| 3.11 | Annex merge and Tier-1 sealing (PAdES + timestamp) as pipeline stages in the renderer container | ⬜ | With the document sealing proposal. |
| 3.10 | Drop `curl` from the runtime if the health check moves to the binary | ⬜ | small |
| 3.12 | Generation jobs and document revisions (PDF rendering architecture §4, §5, §10 PR 3), one PR | ✅ | Branch `feat/document-render-jobs`; pushed once every step passes unit, integration and a live run on dev. |
| 3.12a | Revisions: `documents.document_revisions` (FORCE RLS), `documents.current_revision`; each render records template version, engine, renderer, branding hash, render input and PDF hash; render once instead of twice; a render again adds a revision and keeps the earlier PDF; a sent or archived document keeps its status; `POST /documents/:id/regenerate` renders from the recorded input (409 `document_regenerate_unavailable` without one) | ✅ | No backfill: a document issued before revisions gets revision 1 (`existing`, its PDF) the first time it is rendered again. Found: the template version was resolved separately for the HTML and the PDF; `/regenerate` rebuilt the document from three fields. |
| 3.12b | User-started generation as a job: revision `rendering` + River job in the same transaction, wait up to `PDF_INTERACTIVE_WAIT` (3 s), 201 or 202; retries re-render the recorded input; a busy renderer answers 503 | ✅ | `render_revision` jobs on their own `pdf_interactive` queue (a user's render never waits behind bulk notices), using any render slot. Covers `POST /documents/generate`, `POST /documents/:id/regenerate` and the rent notice regenerate (`PATCH /renter-statements/:id`, 202 with `pdf_status: rendering`; the earlier PDF serves downloads meanwhile). A new document is a draft until its PDF exists; `document.generated` is published when it does. A template fault fails at once (`render_template_error`); other errors retry five times, then the revision is `failed` and the document is listed in render failures, whose retry records the next revision from the same input. A second request for a document being rendered joins its job. The request hears of the result from an in-process signal, or by reading the revision every 250 ms when another instance ran the job. Busy renderer: 503 `document_renderer_busy` on the documents, rent notice and invoice routes. |
| 3.12c | UI: `document.rendered` and `document.render_failed` on the notifications stream; "Preparing the PDF…" on the rent notice card, Generate and document lists; revision history on the document | ✅ | The job tells the user who asked (`notification.<tenant>.<user>`). `GET /documents/:id/revisions` lists the renders, without their input data. Frontend: one waiter for every Generate (the notice, or reading the revisions every 3 s if a notice is missed); "Preparing the PDF…" on the rent notice card, the generate dialog, the move-out statement and condition report, and the lease document actions; after a minute the screen says the PDF is on its way and a toast with a download button follows when it is ready (a new tab opened that late would be blocked). Version history on the rent notice card. Error codes translated (renderer busy, render failed, regenerate unavailable, template error) instead of backend messages. The documents hub lists files, which exist only once the PDF does, so it has no "preparing" row. |
| 3.12d | Remaining in-request renders moved to jobs: automatic document handlers, scheduler, tax statements, lease contract goroutine, first receipt download, owner statement fallback, first-time rent notice generation (`EnsureInvoicePDF` from a request) | ✅ | Nobody waits (events, batches, scheduler, workflow outputs incl. the proforma, the tax handover report, the lease contract): the document and its job are recorded and the call returns; the job runs with the bulk renders. The lease contract no longer renders in an untracked goroutine: its job is recorded with the lease and retried. A user waits (first receipt download, owner statement fallback, tax statements, a rent notice's first PDF): the job runs at user priority and the request waits 3 s. A rent notice's first PDF runs the invoice's own render job (the one `invoice.created` queues), so the invoice records its PDF as before. A PDF still being prepared answers 202 where the response can say so (generate actions, tax statements, `pdf_status: rendering` on rent notices and receipts) and 503 `document_preparing` with `Retry-After` on downloads. A render asked for from inside a render job runs there instead of queueing another. Not moved: the rental document routes (`/api/v1/rental/documents/...`), unreachable from the current frontend and listed for removal in the backlog. |
| 3.12e | 2,000-notice load test with the renderer stopped mid-run | ✅ | Dev, 2026-12-05, this branch with `PDF_RENDERER=weasyprint`, E2E Test Agency, `scripts/ops/load-e2e-document-render.sh` (2,000 rent notices, 20 requests at a time, `PDF_RENDER_CONCURRENCY=2`). Renderer container stopped 40 s in for 62 s. Every request answered within the wait: 619 × 201, 1,381 × 202, mean 2.79 s, max 3.30 s. All 2,000 PDFs ready 340 s after the first request; 442 jobs retried (at most 4 attempts); no render failed, none listed for the agency, no API error. A first run was void: the Mac slept, the Podman VM clock fell 26 min behind and River left jobs it saw as scheduled in the future until the clock was set again (all then rendered, none failed). Closes the last part of 3.6. |
| 3.12f | Documents hub pages, searches, filters and sorts on the server | ✅ | Found by the load test: the hub loaded only the 200 newest files and paged, searched and counted them in the browser, so an agency with more files saw "(200)" and searched only those. `GET /files` now takes `q` (accent-insensitive, on the name and the person, property and lease), `name_prefix`, `exclude_name_prefix`, `sort`, `order`, `limit`, `offset`, and returns `{files, total, limit, offset}`; the hub fetches one page at a time with the real total (dev, E2E Test Agency: 4,093). Entity tabs (lease, property…) are unchanged. The Type filter now selects by the type of the document a file is the PDF of (matched by its number, unique per agency): Rent notices (new), Invoices, Receipts, Statements, and Other for every other file; before, it matched name prefixes (`INV-`, `REC-`, `STMT-`), so rent notices (`AVIS-…`) only showed under Other. Dev: 4,083 rent notices, 10 other files, 16–45 ms a page. The lease and prospect document sections use the same filter: a lease's Invoices section shows its rent notices and invoices, Receipts its receipts, Other everything else; a prospect's Factures everything but receipts. `GET /files` also takes `entity_type`/`entity_id` and repeated `type`/`exclude_type`. |
| 3.12g | Documents Hub rule, storage and numbering fixes found along the way | ✅ | **Hub rule (agreed 2026-12-05):** the hub shows documents: generated document PDFs, documents imported from a ZIP, and owner disbursement attachments (proof files from the disbursement ZIP import). Hidden from the hub, kept on their own screen: owner and property documents, import source files (CSV/XLSX), property, maintenance and move-in/out photos and signatures, cheque scans. Enforced by `storage.files.in_documents_hub`, off by default and set by the producer, so a new kind of file stays out until decided; backfilled from document numbers and import-adapter rows. Import files are encrypted at rest (all 13 on dev checked); ZIP-imported documents and attachments now download decrypted (served by the API, not a presigned link). A file uploaded without an entity keeps its category. **Storage:** AWS SDK for Go v2 (v1 out of support), MinIO code and `minio-go` removed, files recorded as `s3`/`local` instead of `minio` (existing rows relabelled). **Numbering:** `GetNextSequence` raced on the first documents of a type (4 of 2,000 load-test requests answered 500); one upsert now seeds or increments the counter. |

## Phase 4 — OCR image: trim, then RapidOCR PoC (⬜)

Proposal: [ocr-rapidocr-poc.md](ocr-rapidocr-poc.md).

| # | Item | Status | Notes |
|---|---|---|---|
| 4.0 | Check which backend production runs (startup log: ONNX or native) | ⬜ | Read-only log check. |
| 4.1 | Sample set: 30–50 real documents with hand-written ground truth (amount, currency, date, vendor, reference); redacted copies only in the repo | ⬜ | Needed by 4.2 and 4.5. |
| 4.2 | Trim: `paddleocr --no-deps` plus an explicit list, only `opencv-python-headless`, no X/GL libs, models baked into the image | ⬜ | Same `raw_text` and `fields` on the sample set before and after. About 1 GB saved. |
| 4.3 | `OCR_ENGINE=paddle\|rapid` engine interface in `app/main.py`; HTTP contract unchanged | ⬜ | The Go client doesn't change. |
| 4.4 | `docker/ocr/Dockerfile.rapid`: `rapidocr` + `onnxruntime`, PP-OCR detection plus Latin recognition (v3 official and v5 community, both compared), models baked in | ⬜ | Confirm model and dictionary names against the RapidOCR docs. |
| 4.5 | Comparison run on dev (both engines side by side): field accuracy, character error rate, accents/FCFA amounts, p50/p95, peak memory, image size, start-up | ⬜ | Report in the proposal. |
| 4.6 | Decision: switch to RapidOCR or keep trimmed Paddle | ⏸ | Criteria in proposal §4. |
| 4.7 | Rollout through staging (one week) to production; Paddle engine kept one release | ⬜ | |
| 4.8 | Remove PaddlePaddle; move Python to a current version (closes 6.4) | ⬜ | If RapidOCR is adopted. |

## Phase 5 — Deploy app images by SHA (⬜)

| # | Item | Status | Notes |
|---|---|---|---|
| 5.1 | Staging and production deploy pass the build's SHA tag, not `latest-*` | ⬜ | Workflows already accept `image_tag`. |
| 5.2 | OCR image tagged by SHA and referenced by tag in compose | ⬜ | |
| 5.3 | Rollback documented: redeploy the previous SHA | ⬜ | |

## Phase 6 — Major upgrades (⏸, each its own proposal or PR)

| # | Item | Status | Decision needed |
|---|---|---|---|
| 6.1 | Redis: align dev and production (7 vs 8) | ⏸ | Redis 8 (licensing) or Valkey |
| 6.2 | Postgres 17 → 18 + pgvector | ⬜ | Decided 2026-11-28: 18. See the phase 6.2 tasks below |
| 6.3 | Vault 1.21 → 2.x | ⏸ | After reading the 2.0 upgrade notes and licence terms |
| 6.4 | OCR Python 3.11 → newer | ⏸ | Depends on phase 4.2 |

### Phase 6.2 — PostgreSQL upgrade tasks

Proposal: [postgres-upgrade.md](postgres-upgrade.md) (v0.3). Target: while production is barely used, ideally before the KCRA go-live (December 2026).

| # | Item | Status | Notes |
|---|---|---|---|
| 6.2.1 | Decide target: 18 (recommended) or 19 (from 19.2) | ✅ | 18 (2026-11-28) |
| 6.2.2 | Check production for MD5 password hashes; move any to SCRAM | ⬜ | read-only query first |
| 6.2.3 | Check `vector` is a trusted extension; decide whether the migration creates it or it's created out of band | ✅ | Not trusted (0.8.7): created out of band by the superuser at cutover, and in the dev/sqlc/test bootstraps next to `pg_trgm` |
| 6.2.4 | Shared Postgres image constant for integration tests (7.1) set to `pgvector/pgvector:0.8.7-pg18-trixie` with the builtin-locale initdb args (`--locale=C.UTF-8`); both suites pass | ⬜ | Includes the French search cases (already checked on 18 by hand). |
| 6.2.5 | `scripts/gen-sqlc-schema.sh` on the same image; `make sqlc-schema`; review the `schema.sql` diff | ⬜ | never hand-edit |
| 6.2.6 | Compose (dev, staging, prod DB): new image, builtin-locale `POSTGRES_INITDB_ARGS`, **new volume mounted at `/var/lib/postgresql`** (PG 18 `PGDATA` is `/var/lib/postgresql/18/docker`) | ⬜ | The old volume stays untouched for rollback. |
| 6.2.7 | Backup sidecar: `postgresql17-client` → `postgresql18-client` (stays on Alpine 3.24, 18.7 available); runbook restore-test image updated; deploys with the cutover | ⬜ | A 17 client can't dump 18. |
| 6.2.8 | Out-of-band `CREATE EXTENSION vector` in the cutover runbook; the same line in `dev-bootstrap-db.sh`, `gen-sqlc-schema.sh` and the integration-test bootstraps | ⬜ | Not a Goose migration (see 6.2.3). |
| 6.2.9 | Dependabot: Postgres major ignore moves to `pgvector/pgvector` | ⬜ | |
| 6.2.10 | Dev cutover with the runbook (first rehearsal) | ⬜ | |
| 6.2.11 | Staging cutover and checks: row counts, sort-order spot checks, e2e, Temporal workflow, River job, Vault credentials, backup and restore | ⬜ | |
| 6.2.12 | Production-copy dry run: restore the latest backup into a scratch PG 18, run the checks, start a throwaway Temporal against it, time the dump and restore | ⬜ | Sets the window. Temporal can only be checked here (never ran on staging). |
| 6.2.13 | Production cutover (runbook §6), with PG 17 volume and dumps kept two weeks | ⬜ | Announce the window. |
| 6.2.14 | Remove the PG 17 volume and record the outcome in the log | ⬜ | after two weeks |

## Phase 7 — Test infrastructure (⬜)

| # | Item | Status | Notes |
|---|---|---|---|
| 7.1 | Integration tests' `postgres:17-alpine` in Go → one pinned constant matching production | ⬜ | Dependabot can't see Go strings. Add it to the checklist in process step 1. |

## Log

| Date | Change | Versions | Notes |
|---|---|---|---|
| 2026-11-27 | Audit and production inventory | prod: Postgres 17.9, NATS 2.12.5 | Floating tags frozen at first pull; no image automation. |
| 2026-11-27 | Dev NATS upgrade | 2.12.1 → 2.15.3 | 20 streams and 54 consumers kept; API reconnected in ~2 s; nats-box round trip OK. |
| 2026-11-27 | Image size measured | backend 1.04 GB (Chromium 818 MB, duplicate binary 108 MB); OCR wheels 487 MB compressed | |
| 2026-11-27 | PDF path reviewed | — | Every `GeneratePDF` starts its own Chromium; no concurrency limit. Gotenberg 9.10 `-chromium` is 464 MB compressed. |
| 2026-11-27 | Postgres upgrade facts | pgvector 0.8.7 supports pg18 and pg19; PG 18.7 / 19.0 latest | PG 18 image `PGDATA` = `/var/lib/postgresql/18/docker` (our mounts use `/var/lib/postgresql/data`). Alpine 3.23 has `postgresql18-client`, 3.22 doesn't. Databases use `en_US.utf8` libc on musl. |
| 2026-11-28 | Dependabot first run | #1291 (7 compose updates in one group), #1292 (alpine 3.24, python 3.12), #1293 (postgres 19) | The Postgres ignore rule didn't match `library/postgres`; grouping minors bundled Temporal 1.32 with Traefik 3.8 and others. Config now groups patches only, ignores both name forms for stateful majors, and leaves the OCR Python version to phase 4. Alpine 3.24 keeps postgresql17-client (pg_dump 17.12). |
| 2026-11-27 | Production rollout (phase 1) | prod app: NATS 2.15.3 (20 streams / 56 consumers), Redis 7.4.12, Vault 1.21.4, Traefik v3.6.25; DB: Postgres 17.12 | Postgres was recreated at 03:26 UTC by the deploy's backup step (no `--no-deps`), not by the planned manual step. |
| 2026-11-28 | Backups found broken | bucket empty | Manual `pg_dumpall` taken before the upgrade. Six causes, see the runbook. |
| 2026-11-28 | Backup fix rehearsal (throwaway containers, copy of dev) | — | Old Vault role reproduces "permission denied"; `app_readonly` also fails. New role: all three databases and roles dumped; restore from the S3 stand-in gives identical row counts (maagi_db 224 tables, temporal 40, temporal_visibility 3); a cron run logs to `docker logs`; expired credentials make it unhealthy and renewed ones recover it; retention deletes only old folders. S3Mock failed even a 3-byte upload with AWS CLI 2, SeaweedFS worked. |
| 2026-11-28 | Expired Vault users cleaned up | 590 → 3 users | 587 dropped, 0 kept; none owned objects. |
| 2026-11-28 | Traefik dashboard | staging v3.8.0; prod v3.6.25 | Empty dashboard on both: the router stripped `/traefik`, so the page fetched `/api/...` from the MAAGI backend. Fixed with `api.basePath: /traefik` and a redirect (#1304); tested on 3.6.25 and 3.8.0. |
| 2026-11-28 | Temporal on staging | none running | No Temporal containers ever ran on staging (databases empty). Left off by decision. |
| 2026-11-28 | otel-lgtm on dev | 0.28.0 → 0.41.1 (Grafana 13.3.1, Tempo 3) | With the 0.28 Tempo overlay, 0.41.1 exits at start. With the rewritten overlay: Grafana, four data sources, the disk alert, logs and new traces OK; Prometheus, Loki and Tempo kept their data; 7-day trace retention applied; 585 MB. Four dashboard files (three without `uid`, plus Sensitive Data Protection) don't load on 0.28 either: existing gap, not from the upgrade. |
| 2026-11-28 | PostgreSQL 18 facts (throwaway containers) | `pgvector/pgvector:0.8.7-pg18-trixie` = 18.7 | `vector.control` has no `trusted` line. Alpine 3.24 has `postgresql18-client` 18.7. `--builtin-locale` alone leaves `LC_COLLATE` at `en_US.utf8`; `--locale=C.UTF-8` sets all to `C.UTF-8`. French search cases pass and sort order matches dev's 17 (musl). |
| 2026-11-28 | Production deploy (all) | Traefik v3.8.0, Temporal 1.32.2 (schema 1.19 / 1.14, zero updates), Temporal UI 2.58.1, otel-lgtm 0.41.1 | All healthy. Temporal logged `Not enough hosts` (info) for 3 s at start while its services joined. New API release on blue, green kept on the previous image. |
| 2026-11-29 | PDF renderer PoC (local podman, throwaway `pdfpoc-*` containers) | WeasyPrint 70.0, Typst 0.15.2, Chromium 158 (alpine 3.24) | Matching today's output needs the API image's exact Open Sans files and family mapping; with other fonts every document differed by 50–90 %. WeasyPrint does not support `writing-mode` and does not fragment flex boxes. Results in proposal §9. |
| 2026-12-05 | Dev upgrade (Dependabot #1323–#1326) | Garage v2.1.0 → v2.6.0, otel collector 0.141.0 → 0.166.0, otel-lgtm 0.41.1 → 0.41.2; Mailpit 1.34.1 in a throwaway container | Garage volumes backed up first (174 MB meta, 1.9 GB data). Garage opened its 2.1 data with no migration: 20,495 objects, existing PDFs read through the API, a rent notice re-rendered and stored, upload/download/delete matched. Collector: host metrics flowing, no deprecation warnings after the rename. LGTM: Grafana, Prometheus, Loki and Tempo up, API traces arriving. Recreating observability on Podman/macOS needs `HOST_GATEWAY_IP=192.168.127.254`. |
