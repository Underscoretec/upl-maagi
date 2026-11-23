# MAAGI audit: synthesis of Phases 0–2

Date: 2026-11-19 · Commit audited: `4a1761f32` · Method: static review of code, configuration, deploy workflows, git history and dependencies, plus read-only scans. **Phases 3 (UI review and Playwright runs) and 4 (end-to-end flow runs) were not done and are handed to other tools** (see section 6).

## 1. Executive summary

- 425 findings from 19 reports merge into **48 root causes** (10 Critical, 25 High, 7 Medium, 6 Low); a root cause takes the severity of its worst instance.
- The dominant pattern: identity, privilege and tenant boundaries are enforced in scattered application code. Tokens are trusted without server-side checks, platform privilege hangs on a role name, many routes check only that the caller is logged in, and several tables have no database-level tenant scoping.
- The second pattern is financial correctness: unit and currency conversions, a ledger that does not have to balance, and money-moving operations with no idempotency or locking.
- The third is operations: backups are unproven, alerting is minimal, the audit trail stops on 2027-02-01, and the Go and test pipeline lacks gates.
- Several Critical items depend on state I could not see (flags that are off today, production data, firewalls). Seven checks on real environments are in section 4; they are yours to run.
- Suggested order: small, high-leverage fixes first (token validation, reserved platform names, the unvalidated sort field, the real-time tenant filter, gRPC, default credentials, audit partitions); then one permission model for route groups; then money and ledger work with tests written first. `97-backlog.md` has effort, dependencies and owners.
- Three severities were adjusted from the agents' ratings (two lowered, one raised; see the note under the counts).

## 2. Counts

| Severity | Findings, as the agents rated them | Findings, after my 3 adjustments | Root causes after dedup |
|---|---|---|---|
| Critical | 15 | 14 | 10 |
| High | 98 | 99 | 25 |
| Medium | 190 | 190 | 7 |
| Low | 92 | 92 | 6 |
| Info | 30 | 30 | 0 |
| **Total** | **425** | **425** | **48** |

Adjustments: the public self-registration finding was lowered to High (its enabling flag is off in every deployed config); the cross-agency template-version read was lowered to High (it needs an unguessable identifier); the stale import-archive finding was raised to Critical (cross-tenant data access with weak preconditions). Raw counts still contain overlaps between reports, for example two reports describing the same platform-privilege defect; the dedup column removes them.

## 3. Critical and High root causes

Mix is Critical / High / Medium / Low / Info instances. Confidence counts the Critical and High instances only.

### Critical

**RC-01 · Critical · Access tokens are trusted without server-side validation**  
Both login middlewares accept any correctly signed token and its self-declared claims: no user, session or revocation check, and expiry is optional. Some deployed configurations can run with a publicly known signing key.  
Instances (6; 1C / 2H / 3M / 0L / 0I): AUTH-04, ENV-01, ENV-02, AZB-07, PLT-08, RLEA-16  
Modules: auth, shared middleware, deploy config · Confidence: Confirmed 3/3

**RC-02 · Critical · Platform-administrator authority depends on a role name that agency administrators can influence**  
Cross-agency privileges (platform admin routes, row-level-security exemptions, suspension checks) are keyed on free-text role names carried in the token; roles are agency-editable and the names are not reserved.  
Instances (5; 2C / 2H / 1M / 0L / 0I): AUTH-02, TEN-01, AUTH-07, AUTH-08, PLT-19  
Modules: user/roles, auth, tenant, DB policies · Confidence: Confirmed 3/4, Likely 1

**RC-03 · Critical · Account-takeover paths: flows that trust caller-supplied identity**  
Registration, passkey enrolment, renter/owner/team invitation acceptance and owner-portal linking take user, tenant, role or owner references from the request or from staff-editable data instead of a verified binding.  
Instances (5; 2C / 3H / 0M / 0L / 0I): AUTH-03, RLEA-01, AUTH-01, AUTH-05, OWN-08  
Modules: auth, user invitations, rental (renter invitations), owner portal · Confidence: Confirmed 4/5, Likely 1

**RC-04 · Critical · Tenant isolation depends on application code: tables and identifiers without database-level tenant scoping**  
Some tables have no tenant column or row-level security, some policies key on a setting the app never sets, global uniqueness is applied to per-tenant numbers, and several endpoints accept storage paths or record IDs from the client without a tenant check.  
Instances (13; 1C / 4H / 8M / 0L / 0I): OWN-01, AZA-01, DOC-01, MNT-02, TEN-02, AZA-08, DOC-12, PLT-10, RLEA-11, RLEA-14, TEN-05, TEN-07, TEN-08  
Modules: owner, documents, files, tenant/DB, maintenance, rental, messaging · Confidence: Confirmed 5/5

**RC-05 · Critical · Process-wide mutable state and cross-agency sweeps mix tenants**  
Import processors are shared singletons that keep per-job state between jobs, and several scheduled sweeps and reminder jobs run without scoping to the owning tenant.  
Instances (4; 1C / 3H / 0M / 0L / 0I): IMP-04, FLED-11, IMP-03, PLT-07  
Modules: import, tax, financial, messaging · Confidence: Confirmed 2/4, Likely 2

**RC-06 · Critical · Real-time channel delivers other agencies' and other personas' events**  
The WebSocket/SSE hub subscribes to every module's events and forwards them without tenant or persona filtering; topic authorization is bypassable and its role checks never match real roles; one client can destabilise the hub.  
Instances (6; 1C / 2H / 3M / 0L / 0I): PLT-01, PLT-04, PLT-05, DOC-19, PLT-09, ROPS-14  
Modules: realtime, auth/password events, documents, rental · Confidence: Confirmed 2/3, Likely 1

**RC-07 · Critical · SQL built from an unvalidated sort field**  
A client-supplied sort field is concatenated into ORDER BY on several search paths and database errors are echoed back to the caller.  
Instances (1; 1C / 0H / 0M / 0L / 0I): PLT-02  
Modules: search · Confidence: Confirmed 1/1

**RC-08 · Critical · Payment ingress is not reliably authenticated or reconciled to what is owed**  
Webhooks can be accepted without verification material, are not bound to the payment's provider, amount or currency, and lack replay protection; mock/sandbox paths can settle real invoices; public links and a document-pay endpoint accept client-supplied amounts.  
Instances (10; 1C / 2H / 7M / 0L / 0I): FPAY-01, DOC-04, FPAY-02, FPAY-05, FPAY-06, FPAY-07, FPAY-08, FPAY-10, FPAY-13, FPAY-14  
Modules: financial payments, documents, deploy config · Confidence: Confirmed 3/3

**RC-09 · Critical · Money is converted between major and minor units inconsistently**  
Some handlers apply a fixed factor of 100 or use floats regardless of the currency's minor-unit exponent (XOF/XAF have none); importers, reports and notifications mix units and currencies.  
Instances (11; 2C / 1H / 8M / 0L / 0I): FLED-01, FLED-02, IMP-07, FBIL-08, FBIL-09, FLED-16, GAP-08, GAP-23, IMP-18, MNT-13, OWN-18  
Modules: financial (advances, expenses, billing), import, reporting, tax notifications, maintenance, owner · Confidence: Confirmed 3/3

**RC-10 · Critical · The ledger is not a trustworthy double-entry record**  
Postings are not forced to balance, owner-balance recomputation uses a different sign convention from the projector, reversals/cancellations/refunds do not reach the ledger, rebuilds double-apply, the append-only lock-down is ineffective, and some flows post the wrong amounts.  
Instances (14; 2C / 5H / 7M / 0L / 0I): FLED-03, PLT-03, FLED-05, FLED-06, FLED-07, FLED-08, ROPS-03, FBIL-05, FBIL-06, FBIL-07, FLED-14, FLED-18, FPAY-16, ROPS-09  
Modules: financial ledger, rental payments, sales, billing · Confidence: Confirmed 7/7

### High

**RC-11 · High · Renter, owner and vendor tokens reach agency-only endpoints**  
Route groups outside the persona allow-list expose agency functions (messaging, scheduling, workflow settings, files, agreements, OCR, tenant creation and configuration writes) to non-staff tokens.  
Instances (12; 0C / 10H / 2M / 0L / 0I): AZA-02, AZA-03, AZA-04, AZA-05, AZA-06, AZB-01, AZB-04, ROPS-04, TEN-03, TEN-04, AUTH-10, TEN-09  
Modules: messaging, scheduling, workflows, files, owner agreements, OCR, tenant · Confidence: Confirmed 10/10

**RC-12 · High · Any staff role can perform privileged operations: most write routes have no permission gate**  
Large route groups check only that the caller is logged in, and the permission catalog has no names for many actions, so they cannot be restricted by role.  
Instances (21; 0C / 8H / 13M / 0L / 0I): AUTH-06, AZB-02, AZB-03, DOC-06, FBIL-01, RLEA-02, RLEA-03, ROPS-01, AUTH-11, AZA-07, AZB-05, FBIL-04, FBIL-11, FPAY-15, MNT-08, OWN-15, PLT-18, PLT-20, RLEA-08, ROPS-10, ROPS-12  
Modules: user, owner, property, rental, financial, files, tax, maintenance, tenant · Confidence: Confirmed 8/8

**RC-13 · High · Object-level ownership checks are missing inside a tenant**  
Persona endpoints resolve the caller from the wrong identifier or skip checking that the object belongs to the caller; some responses over-expose the full record.  
Instances (5; 0C / 2H / 2M / 1L / 0I): FLED-04, RLEA-04, MNT-10, OWN-12, AZB-09  
Modules: financial (owner portal), rental (renter portal), owner portal, maintenance · Confidence: Confirmed 2/2

**RC-14 · High · Money-out controls are missing: approval, maker-checker, destination verification**  
Owner payouts, vendor payments, refunds and ledger adjustments can be prepared and completed without the approval workflow; edited payout destinations stay verified; bank-account edits are not mirrored to the payment destination.  
Instances (6; 0C / 1H / 5M / 0L / 0I): FLED-09, FLED-12, FLED-13, FPAY-17, FPAY-18, OWN-11  
Modules: financial disbursements, payment center, owner · Confidence: Confirmed 1/1

**RC-15 · High · Retries, concurrency and transaction boundaries are not safe for money and state changes**  
Read-modify-write updates without locks or versions, no idempotency keys on payment/payout/ledger operations, non-atomic multi-step writes and unique-key gaps cause lost updates and duplicates under retry or concurrency.  
Instances (22; 0C / 6H / 16M / 0L / 0I): FLED-10, FPAY-04, IMP-06, MNT-01, ROPS-02, ROPS-06, FBIL-03, FBIL-12, FBIL-13, FLED-15, FLED-17, FPAY-09, IMP-11, IMP-12, IMP-24, MNT-05, OWN-10, OWN-24, PLT-14, RLEA-12, ROPS-11, TEN-06  
Modules: financial, rental payments/settlements, maintenance, owner, import, shared DB layer · Confidence: Confirmed 4/6, Likely 2

**RC-16 · High · Event delivery is unreliable: unbound subjects, unpublished events, random event IDs, no consumer dedup**  
Emitted event types are not bound to any stream, some events are never published, event IDs are regenerated on each call so dedup cannot work, and handlers swallow failures or publish after commit.  
Instances (9; 0C / 2H / 7M / 0L / 0I): GAP-10, ROPS-08, GAP-15, IMP-22, OWN-19, PLT-11, RLEA-09, RLEA-10, SCAN-07  
Modules: events infrastructure, rental, property, sales/engagement, owner, messaging, import · Confidence: Confirmed 1/2, Likely 1

**RC-17 · High · Lifecycle rules are not enforced server-side**  
Lease, maintenance, agreement, settlement and document state machines accept invalid transitions, client-controlled values, or apply changes that bypass the domain rules.  
Instances (13; 0C / 6H / 7M / 0L / 0I): DOC-05, MNT-03, RLEA-05, RLEA-06, RLEA-07, ROPS-05, DOC-11, FBIL-10, MNT-04, MNT-06, MNT-09, MNT-11, OWN-14  
Modules: rental, maintenance, owner agreements, documents, billing · Confidence: Confirmed 6/6

**RC-18 · High · Owner statements lifecycle is unfinished and unsafe**  
The review/finalize/send lifecycle is not persisted, totals are recomputed from child rows the generator never saves, destructive operations lack status guards, sending is a stub, and generation under-reports silently.  
Instances (7; 0C / 5H / 2M / 0L / 0I): OWN-03, OWN-04, OWN-05, OWN-06, OWN-07, OWN-09, OWN-13  
Modules: owner, financial statements · Confidence: Confirmed 4/5, Likely 1

**RC-19 · High · The tax module is not production-ready**  
Installments are created without a tenant, reminder selection skips installments, payments have no idempotency or guards, deletes cascade away payment history, and declarations are created pre-accepted with client-supplied amounts.  
Instances (8; 0C / 5H / 3M / 0L / 0I): GAP-01, GAP-02, GAP-03, GAP-04, GAP-05, GAP-06, GAP-07, PLT-13  
Modules: tax · Confidence: Confirmed 3/5, Likely 2

**RC-20 · High · Sales, engagement and property flows are unfinished**  
Offer acceptance is non-atomic and prices are wrong for counter-offers, listings can be sold without an accepted offer, ownership transfers drop co-owners, and delete/status guards ignore leases.  
Instances (9; 0C / 3H / 6M / 0L / 0I): GAP-11, GAP-12, GAP-17, GAP-13, GAP-14, GAP-18, GAP-20, OWN-16, PLT-17  
Modules: sales, engagement, property · Confidence: Confirmed 3/3

**RC-21 · High · The import module is not transactional, resumable or safe to re-run**  
A whole job runs in one transaction, cancel is cosmetic, failures leave jobs pending, options are ignored, uploads are weakly limited, and errors or cell values are echoed back.  
Instances (10; 0C / 2H / 8M / 0L / 0I): IMP-01, IMP-02, IMP-09, IMP-10, IMP-13, IMP-14, IMP-15, IMP-16, IMP-20, IMP-23  
Modules: import · Confidence: Confirmed 1/2, Likely 1

**RC-22 · High · File and document storage controls are weak**  
Uploads are validated by extension and client MIME type, image decoding is unbounded, scanners are stubs, storage quota and pipeline integrity have gaps, and maintenance tools can mark files encrypted without encrypting them.  
Instances (7; 0C / 2H / 5M / 0L / 0I): DOC-07, DOC-08, DOC-13, DOC-14, DOC-16, DOC-18, DOC-20  
Modules: files, documents, OCR, tooling (cmd/) · Confidence: Confirmed 1/2, Likely 1

**RC-23 · High · User-controlled content reaches HTML, email, PDF and CSV output unescaped**  
Stored XSS through uploaded files and templates, header and HTML injection in emails, formula injection in CSV exports, headless-browser PDF rendering with scripting and no sandbox, server-side requests to client-chosen URLs, and no effective Content-Security-Policy.  
Instances (11; 0C / 3H / 8M / 0L / 0I): DOC-02, DOC-03, PLT-06, DOC-09, DOC-10, DOC-15, FPAY-12, PLT-12, PLT-16, SEC-12, SEC-13  
Modules: documents, files, messaging/notifications, exports, payments, edge config · Confidence: Confirmed 3/3

**RC-24 · High · Sensitive-data protection claims are not implemented**  
Bank-account details created through the API are stored in plaintext, imported documents use an envelope nothing else can read, and storage documentation claims controls that the code does not provide.  
Instances (3; 0C / 2H / 1M / 0L / 0I): IMP-08, OWN-02, DOC-17  
Modules: owner, import, files, docs · Confidence: Confirmed 2/2

**RC-25 · High · Default credentials, over-broad secret stores and secrets outside the secret store**  
Seeded administrator and demo accounts with a known default credential persist in environments that predate the baseline; Vault is exposed and over-privileged; deploy secrets travel on command lines; the API process holds more database privilege than it needs.  
Instances (11; 0C / 2H / 8M / 1L / 0I): SEC-01, SEC-03, AUTH-13, DOC-22, ENV-04, OPS-01, OPS-02, OPS-08, SEC-06, SEC-15, SCAN-06  
Modules: deploy, Vault, migrations, ops scripts · Confidence: Confirmed 2/2

**RC-26 · High · An unauthenticated gRPC server is enabled in production**  
The in-process gRPC server is on in every deployed environment with no authentication interceptor, no TLS and reflection enabled; services take tenant and user from the message. It is reachable only inside the Docker network today.  
Instances (4; 0C / 3H / 0M / 0L / 1I): GAP-19, OPS-32, SEC-02, FLED-23  
Modules: grpc, deploy config · Confidence: Confirmed 2/3, Likely 1

**RC-27 · High · Backups are unproven and incomplete; a production database cannot be rebuilt from the repo**  
The nightly dump very likely cannot read the data with its credentials and nothing alerts on failure; restore is untested; Vault, workflow-engine, NATS and Redis state are not backed up; dumps are unencrypted; staging has no backup.  
Instances (8; 0C / 4H / 4M / 0L / 0I): OPS-03, OPS-26, OPS-27, OPS-29, OPS-28, OPS-30, OPS-31, SEC-07  
Modules: ops, backup, Vault, migrations · Confidence: Confirmed 3/4, Likely 1

**RC-28 · High · The audit trail is incomplete, mutable and will stop on 1 February 2027**  
Audit partitions end in January 2027 and nothing creates more; sensitive actions are not audited; the audit table can be modified by the application role; some actor identities are client-asserted.  
Instances (5; 0C / 2H / 3M / 0L / 0I): GAP-28, OPS-24, GAP-29, MNT-07, OPS-05  
Modules: audit, all modules · Confidence: Confirmed 2/2

**RC-29 · High · There is effectively no alerting, and health checks are shallow**  
One alert rule with no contact point; the watchdog probes a route that does not exist; readiness checks only the database.  
Instances (2; 0C / 1H / 1M / 0L / 0I): OPS-20, OPS-21  
Modules: ops, observability · Confidence: Confirmed 1/1

**RC-30 · High · Availability and performance limits: no HTTP timeouts, unbounded queries, one shared connection pool, panics take the API down**  
No server timeouts or body limits, uncapped client limits on most list handlers, in-memory aggregation, a small connection pool shared by all traffic, and unrecovered panics in background goroutines.  
Instances (7; 0C / 1H / 6M / 0L / 0I): IMP-05, OPS-10, OPS-11, OPS-12, OPS-13, OPS-14, OPS-15  
Modules: platform, import, reporting, owner, rental · Confidence: Confirmed 1/1

**RC-31 · High · Payment reconciliation sweeps expire or block payments**  
The sweeper expires staged cheque/bank payments after 24 hours and a stuck payment blocks the sweep for all tenants.  
Instances (2; 0C / 1H / 1M / 0L / 0I): FPAY-03, FPAY-11  
Modules: financial payments (River jobs) · Confidence: Confirmed 1/1

**RC-32 · High · Period and due-date arithmetic defects**  
Legacy schedules drift and can re-bill, dunning treats the due date as late, and imports silently substitute dates.  
Instances (3; 0C / 1H / 2M / 0L / 0I): FBIL-02, IMP-19, ROPS-13  
Modules: financial billing, rental dunning, import · Confidence: Confirmed 1/1

**RC-33 · High · Features report success without doing the work, or show mock data**  
Rent reminders are never delivered, several maintenance features and analytics endpoints return success or fabricated figures, and some flows always fail.  
Instances (8; 0C / 1H / 6M / 1L / 0I): ROPS-07, GAP-25, GAP-26, IMP-21, MNT-12, PLT-15, RLEA-15, RLEA-17  
Modules: rental reminders, maintenance, reporting/analytics, search, import · Confidence: Confirmed 1/1

**RC-34 · High · Dependency and supply-chain exposure**  
Reachable vulnerabilities in the image decoders, HTTP/2 and gRPC stack and Go toolchain; a test harness with the Docker client compiled into the production binary; vulnerable frontend libraries bundled in both web apps.  
Instances (5; 0C / 1H / 4M / 0L / 0I): SCAN-01, SCAN-02, SCAN-03, SCAN-04, SCAN-05  
Modules: go.mod, maagi-ui, maagi-ui-final · Confidence: Confirmed 1/1

**RC-35 · High · There are no tests where the critical defects live**  
No tests cover the authorization middleware paths, tenant isolation invariants, webhook signatures, or money-unit handlers, and a large set of test files never runs in CI.  
Instances (2; 0C / 1H / 1M / 0L / 0I): OPS-37, OPS-36  
Modules: tests, CI · Confidence: Confirmed 1/1

### Medium and Low root causes (details in the backlog)

| RC | Sev | Root cause | Instances |
|---|---|---|---|
| RC-36 | Medium | Roles and personas are recognised by hard-coded names that don't match the catalog; two authorization engines disagree | 7 |
| RC-37 | Medium | Credentials and personal data are written to logs, URLs and audit rows | 5 |
| RC-38 | Medium | The build, deploy and migration pipeline lacks gates | 7 |
| RC-39 | Medium | Raw internal error text is returned to clients | 9 |
| RC-40 | Medium | Login and reset flows lack brute-force and enumeration defences | 4 |
| RC-41 | Medium | Environment configuration fails open | 2 |
| RC-42 | Medium | Documentation and config files contradict the code | 2 |
| RC-43 | Low | Residual Low/Info: authentication, tenant, environment | 22 |
| RC-44 | Low | Residual Low/Info: financial | 18 |
| RC-45 | Low | Residual Low/Info: rental, owner, maintenance | 21 |
| RC-46 | Low | Residual Low/Info: documents, files, import | 15 |
| RC-47 | Low | Residual Low/Info: platform, tax, sales, property | 16 |
| RC-48 | Low | Residual Low/Info: operations, security config, dependencies | 22 |

## 4. The seven checks on real environments (yours to run)

| # | Check | Why it matters | Related |
|---|---|---|---|
| 1 | On staging and production, are the platform-administrator and demo accounts still on the pre-baseline default credential? | If so, the platform-admin login is publicly known. Critical. | SEC-01, OPS-08 |
| 2 | In the backup bucket, check the date and size of the newest nightly dump, and test a restore into a scratch database. | The backup role very likely cannot read the data and nothing alerts; the bucket may hold no usable backup. | OPS-26, OPS-27, OPS-29 |
| 3 | Check whether audit partitions exist after January 2027 on staging and production. | Without them every audit insert fails from 2027-02-01. | GAP-28, OPS-05 |
| 4 | Is the production Vault port reachable from the internet (firewall)? | Plain-HTTP Vault bound to all interfaces with a broad API policy. | SEC-03, SEC-06 |
| 5 | Are the staging GitHub secrets for the signing key and encryption key set and non-empty, and what is staging's environment name? | A missing signing secret means a publicly known key is accepted. | ENV-01, ENV-02 |
| 6 | Can the application's object-storage credential read the backup bucket? | If yes, a storage-addressing flaw exposes an all-agency database dump. | DOC-01 |
| 7 | Is the key pair printed in the storage docs used by any deployed Garage? | Rotate if so; it looks like dev output. | DOC-22 |

## 5. Needs verification: requires a running app

| ID | What to test |
|---|---|
| AUTH-03 | Whether the WebAuthn library's own checks stop the cross-account credential at the login step (the code path is confirmed up to there). |
| RLEA-01 | Whether row-level security on `identity.users` is effective under the application role in each environment; it decides whether the invitation flaw is same-tenant only. |
| PLT-01, PLT-04 | Whether renter, owner and vendor tokens are accepted by the WebSocket endpoint and can subscribe to cross-tenant topics. |
| PLT-02 | Which database role runs the search queries, what the injection can reach, and whether errors are echoed in each environment. |
| IMP-04 | Whether a CSV-only documents job passes upload validation (inferred from IMP-05). |
| FLED-03, FLED-06 | Payout impact on real data; actual grants on the ledger table in staging and production. |
| FPAY-01, FPAY-04, FPAY-09 | Enabling a gateway without a webhook secret; concurrent payments to one invoice; webhook and sweeper settling the same payment. |
| OPS-32, SEC-02, GAP-19 | Reachability of the gRPC port from a sibling container and from outside; which RPCs succeed without a context. |
| GAP-10 | Event-outbox check that no engagement or sales events are ever written. |
| MNT-03 | Integration test of the auto-created work-order path with the real domain method. |
| OWN-02, OWN-03, OWN-04 | Database state: encryption status of bank-account rows, statement columns that stay empty, zeroed totals. |
| SCAN-01, DOC-07 | Whether the upload route decodes TIFF/BMP from untrusted input and how much memory a crafted image uses. |
| TEN-05 | Whether the row-level-security execution role is actually applied in each deployed environment. |
| FPAY-14 | Whether mock-provider mode can be enabled in production configuration. |
| Frontend (not started) | Role-by-role route reachability, console and network errors, and whether untrusted template content is compiled in the browser (DOC-03, SCAN-05). |

## 6. Not done: handed to other tools

- **Phase 3 (UI):** the code review of route guards against backend enforcement, translation completeness, date/currency formatting bypasses, error-code handling and accessibility, and the Playwright runs per role with screenshots. Only a structural inventory exists (`00-map.md` section 5); it already shows most routes check login only and the client-side permission check is permissive.
- **Phase 4 (flows):** the seven end-to-end flows were not traced or run as flows. The backend reports cover many of their individual steps; retry and partial-failure behaviour needs a running stack.
- **Not covered anywhere:** the gRPC file and document services, workflow-output handlers, and anything needing runtime state.

Reports: `00-map.md`, `10-backend-*.md`, `10-orchestrator-verifications.md`, `20-crosscutting*.md`. Backlog: `97-backlog.md`.
