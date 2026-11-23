# Phase 2 — automated scans run by the orchestrator

Scope: git-history secret scan, Go vulnerability scan, npm audit of both frontends, event-binding cross-check. Static/read-only: the repo was mounted read-only into containers, scan output went to the session scratchpad, and `git status` stayed clean. Raw outputs are in the scratchpad (not in the repo): `…/scratchpad/out/`.

## What I ran (tools, versions, images)

| Tool | Version / image | How |
|---|---|---|
| Docker image | **`golang:1.27.3`** (Docker Official Image, explicit tag, matches `go.mod` toolchain) — the only image pulled | `docker run` with the repo bind-mounted `:ro`; Go module cache in the scratchpad |
| gitleaks | **v8.30.1** (`go install` inside the pinned image) | `gitleaks git --redact --log-opts="--all"` → 4,674 commits scanned (4,710 non-merge commits exist on all refs; 36 not scanned) |
| govulncheck | **v1.10.0**, vulnerability DB `vuln.go.dev` last modified 2026-11-11 | package-level scan of `./...`; symbol-level scans of `./internal/modules/files/...`, `./internal/grpc/...`, `./internal/shared/infrastructure/...`; `go list -deps ./cmd/api` for the shipped build graph |
| npm audit | npm 10.2.4 (host) | `--package-lock-only` on **copies** of `package.json` + `package-lock.json` (the registry received the lockfiles; nothing was written into the repo) |

Limits: a whole-program symbol-level govulncheck was OOM-killed (Docker VM has 3.8 GiB), so reachability is known only for the three slices above; the package-level scan covers everything as an upper bound. The first partial output was discarded. Containers created (`maagi-audit-*`) were all removed; no other container, volume or network was touched.

## Findings

### SCAN-01 | High | Dependencies | Reachable `golang.org/x/image` TIFF/BMP decoder DoS in the upload path; fixes need v0.43.0
**Evidence:** govulncheck symbol scan of `internal/modules/files/...`: GO-2026-4815 (`tiff.ReadAt`, fix v0.38.0), GO-2026-5031 (`bmp.Decode`), GO-2026-5032 / -5062 / -5066 (`tiff.Decode`; fix v0.43.0). Module in use: `golang.org/x/image v0.31.0`; 4 packages in the `cmd/api` build graph.
**Impact:** A crafted image uploaded by a renter (maintenance upload) or any staff user can exhaust memory or panic the decoder in the shared API process. Same attack surface as DOC-07 (image decompression bomb) — the library fixes address only part of it.
**Confidence:** Confirmed that the vulnerable functions are reachable from the files module; Needs verification that the upload route registers the TIFF/BMP decoders on untrusted input (DOC-07 traced the upload path).
**Suggested direction:** Upgrade `x/image` to ≥ v0.43.0 and also cap decoded pixel dimensions before decoding.

### SCAN-02 | Medium | Dependencies | Go toolchain and HTTP/2 stack behind the fixed versions; gRPC server enabled by default
**Evidence:** stdlib `go1.27.3` → fix 1.27.4 (GO-2026-6859, HTTP/1 server crash via `MaxBytesReader` header race); `golang.org/x/net v0.56.0` → v0.62.0 (GO-2026-6603/-6610/-6611/-6612/-6617/-6860/-6866 HTTP/2 and html parser issues; reachable in all three slices); `google.golang.org/grpc v1.81.1` → v1.83.1 (GO-2026-6348 HTTP/2 DATA-frame OOM, GO-2026-6443 server panic on missing `:authority`, GO-2026-6061 xDS RBAC, GO-2026-6441); 69 grpc packages in the `cmd/api` build graph; gRPC server started in-process with `grpc_server_enabled: true` (`configs/features/feature_flags.json`; map §2).
**Impact:** Remote unauthenticated crash/memory exhaustion of the whole API process if the gRPC port (9090) or the Go HTTP server is reachable by an attacker; the gRPC server has no auth interceptor (FLED-23). Behind nginx/traefik the HTTP/1 path is the exposure for the stdlib issue.
**Confidence:** Confirmed (versions, reachability); Needs verification whether port 9090 is published in any deployed compose file (the SEC/OPS agents are checking).
**Suggested direction:** Move to Go 1.27.4 and the fixed `x/net`/`grpc` releases, and run `govulncheck` in CI.

### SCAN-03 | Medium | Build/Supply chain | Test harness (testcontainers + Docker client) is compiled into the production API binary
**Evidence:** `internal/shared/integration_tests/testbed.go` imports testcontainers/docker; four production repository packages contain **non-`_test.go`, un-tagged** files that import it: `internal/modules/{rental,auth,property,maintenance}/infrastructure/repositories/integration_test_setup.go` (454 / 64 / 376 / 208 lines, no `//go:build`). `go list -deps ./cmd/api`: 24 `docker/docker`, 3 `moby/go-archive`, 2 `moby/sys/user` packages in the shipped build graph.
**Impact:** Larger attack surface and dependency exposure with no purpose in production (Moby advisories GO-2026-4883/-4887/-6253/-6686 are all in the binary; `init()` code from the Docker client packages runs at startup); inflates image size and build time; every test-only dependency now needs production-grade patching.
**Confidence:** Confirmed.
**Suggested direction:** Rename these files to `_test.go` or put them behind a build tag so they are not part of the `cmd/api` build.

### SCAN-04 | Medium | Frontend deps | `maagi-ui` bundles axios and vue-i18n with known high advisories, hidden by their devDependencies classification
**Evidence:** `frontend/maagi-ui/package.json`: `axios` (56 source files import it) and `vue-i18n` (550 files) are in **devDependencies**; `vue` and `pinia` are in dependencies. `npm audit` full: 43 vulnerabilities (5 critical, 19 high, 17 moderate, 2 low); `--omit=dev` reports only 10 and omits axios/vue-i18n. Relevant advisories: axios (prototype-pollution gadget in `validateStatus` merge, direct, fix available); `@intlify/shared`/`message-compiler`/`core-base` (vue-i18n `escapeParameter` does not prevent XSS through `srcdoc` in translation messages, high); `postcss` XSS in stringify output. Most "critical" entries (`vitest`, `@vitest/coverage-v8`, `tinypool`, `shell-quote`, `quasar`) are test/build tooling and not shipped.
**Impact:** Vite bundles whatever is imported regardless of the `package.json` section, so the SPA ships the vulnerable axios and vue-i18n; a production-only audit would miss them. The i18n advisory matters because the app also uses `srcdoc` iframes (DOC-03).
**Confidence:** Confirmed (versions, usage); exploitability of the i18n XSS Needs verification (Phase 3: is user-controlled data passed as translation parameters into `srcdoc`/`v-html`).
**Suggested direction:** Move runtime libraries to `dependencies`, upgrade axios and vue-i18n, and audit CI with the full tree.

### SCAN-05 | Medium | Frontend deps | `maagi-ui-final` (served at `/v2/`): 97 advisories, Handlebars JS-injection in code that compiles templates
**Evidence:** `npm audit`: 97 total (16 critical, 53 high), 79 with production-only scope (13 critical). Direct: `handlebars` (critical: JavaScript injection via AST type confusion; imported by 4 source files), `jspdf` (critical ReDoS; declared but **no** import found in `src/`), `axios`. Most other criticals are transitive Node/CLI packages (`request`, `tar`, `npm`, `minimist`, `deep-extend`, `rc`, `form-data`…), pointing at tooling packages declared as runtime dependencies. `@tiptap/core` `mergeAttributes()` prototype key issue (high) also present.
**Impact:** If agency-authored templates are compiled with Handlebars in the browser (DOC-03: templates are not validated on save), the AST-confusion issue turns a stored template into script execution in other users' sessions. The app is deployed publicly at `/v2/`.
**Confidence:** Confirmed (versions, imports); Needs verification (Phase 3) that untrusted template text reaches `Handlebars.compile` in the browser.
**Suggested direction:** Upgrade Handlebars, drop unused dependencies, and review whether `/v2/` should still be published.

### SCAN-06 | Low | Secrets | Git history holds 276 secret-scanner hits, none a currently valid credential; one committed browser auth state
**Evidence:** gitleaks (redacted): 276 hits — `jwt` 116, `generic-api-key` 96, `curl-auth-header` 63, `curl-auth-user` 1; 218 under `docs/`, 41 under `frontend/`, 4 in `internal/`, 28 outside docs/tests. Of **93 unique JWT-shaped tokens** found at the flagged commits, **81 verify against the public default signing secret** (dev tokens, all expired by 2025-11-06) and **12 use another secret**: one 2025 doc token carrying the `Platform Administrator` role (expired 2025-10-12), one 2024 spec token, and **10 in `frontend/maagi-ui-final/e2e/fixtures/.auth/agency.json`** — a tracked, not-gitignored Playwright storage state for a localhost dev stack (agency-owner persona "PrimeAxis Properties"; access + refresh tokens expired May 2026; contains the user's email, name and ids; 5 commits touch it). The remaining non-doc `generic-api-key` hits are: `.env.example:65`, `docker/config/garage/garage.toml:28`, `scripts/init-garage.sh:10` (Garage key material — assessed by the SEC agent, see `20-crosscutting-secrets-config.md`) and `frontend/maagi-ui/src/components/health/HealthTrendChart.vue:207` (looks like a false positive).
**Impact:** No live token or signing secret was exposed by these JWTs (all expired; none can be turned into the signing secret). Process risk: sessions and dev identities are committed, and 81 tokens prove that developer stacks run on the public default secret (ENV-02). Live-credential question for the Garage keys is open (SEC agent).
**Confidence:** Confirmed for the JWT analysis (signature check done locally, values not printed); gitleaks coverage 4,674 of 4,710 non-merge commits.
**Suggested direction:** Gitignore `.auth/` fixtures, purge them from history if the persona maps to a real tenant, and remove token examples from docs.

### SCAN-07 | Medium | Events | 18 emitted event types are bound to none of the three stream definitions; 39 more are bound in only some
**Evidence:** static cross-check — 94 event types are emitted via `GetEventType()` literals; definitions: `configs/events/event_streams.json` (244 subjects, 237 `event_types`), `event_type_registrar.go` (122), `nats_event_bus_streams.go` (149). Bound in **none**: `rental.lease.{amended, amendment_rejected, auto_renewal_due, auto_renewal_opted_out, auto_renewed, party_added, party_removed, transfer_completed}`, `rental.renter.{created, status_changed, verified}` (11 rental), `property.unit.{created, updated, deleted, occupied, vacated, status_changed}` (6), `messaging.message.read`. Also: 8 JSON subjects have no `event_types` entry, 1 `event_types` entry has no subject; 171 of 244 JSON subjects are never emitted through `GetEventType()` (other emit styles exist, so this is a lower bound for gaps).
**Impact:** A JetStream publish to a subject no stream captures is not persisted or delivered; with the outbox that means retries/dead-letters or silently dropped lease/renter/unit events (compare RLEA-10: rental's property-event handlers never fire; MNT report: maintenance hard-coded fallback subjects `maintenance.work_order.*` vs emitted `maintenance.workorder.*`). Runtime effect Needs verification (what the outbox does on "no stream matches").
**Confidence:** Confirmed (static); runtime behaviour Needs verification.
**Suggested direction:** Keep one source of truth for stream subjects and fail startup (or CI) when an emitted event type has no stream.

## Dependency inventory (for the summary)

| Area | Totals | Notes |
|---|---|---|
| Go (package-level, `./...`) | 43 advisories: 30 imported, 13 required-only | 24 have **reachable** vulnerable functions in the three scanned slices (x/image, grpc, x/net HTTP/2, stdlib, docker/moby, OTel, x/text, klauspost/compress) |
| Go, required-only | `aws-sdk-go v1.55.8` (EOL; 52 packages in the binary; S3 crypto advisories GO-2022-0635/-0646 not imported), `x/crypto` openpgp (not in binary), `x/mod` sumdb | informational |
| `maagi-ui` | 43 total (5 crit, 19 high, 17 mod, 2 low); runtime-relevant: axios, vue-i18n, postcss, vue | see SCAN-04 |
| `maagi-ui-final` | 97 total (16 crit, 53 high, 26 mod, 2 low) | see SCAN-05 |
