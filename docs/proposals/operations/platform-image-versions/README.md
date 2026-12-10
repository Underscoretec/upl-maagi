# Platform Image Versions — Pinning, Upgrades and Image Size

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-11-27 | First version: audit of every container image, version policy, production findings, image-size analysis, upgrade backlog and the reusable upgrade process. |
| 0.2 | 2026-11-27 | Policy agreed (minor tags for build bases, exact patches for running services). Added detailed proposals: PDF rendering service, OCR trim + RapidOCR PoC, PostgreSQL 17 → 18/19 upgrade with pgvector. |
| 0.4 | 2026-11-30 | OCR pinned to its last build (`ocr:a79a116`) instead of `latest`; `pdf-renderer` added (versioned by `docker/pdf-renderer/VERSION`). |
| 0.3 | 2026-11-27 | PDF proposal compares Gotenberg, WeasyPrint (no browser) and Typst (ruled out for agency templates). Postgres proposal: what pgvector gives MAAGI. Linked the French-ready search proposal. |

Tracking: [IMPLEMENTATION-PLAN.md](IMPLEMENTATION-PLAN.md).

Detailed proposals:
- [pdf-rendering-service.md](pdf-rendering-service.md): move Chromium out of the API image (phase 3).
- [ocr-rapidocr-poc.md](ocr-rapidocr-poc.md): trim the OCR image, and a RapidOCR PoC (phase 4).
- [postgres-upgrade.md](postgres-upgrade.md): PostgreSQL 17 → 18 (or 19) with pgvector (phase 6).
- Related, not image work: [French-ready search](../../architecture/search/french-accent-insensitive-search.md), a must that works on today's Postgres.

## 1. Why

Two problems surfaced in one day:

- **Silent drift at build time.** CI asked for Node `>=24`; when the GitHub runner gained Node 26, 12 frontend test files failed although no code changed (fixed in #1288/#1289 by `.nvmrc`).
- **Frozen versions at run time.** Production and staging start infrastructure with `docker compose up -d` and never pull. A floating tag such as `postgres:17-alpine` therefore resolves once, when a server first downloads it, and then never moves. Production was found running Postgres **17.9** while 17.12 is current, and NATS **2.12.5** under `nats:2-alpine`.

Neither shows up anywhere until something breaks. There was also no automation proposing image updates (no Dependabot or Renovate).

## 2. Inventory and findings (2026-11-27)

### What production actually runs

Observed with `docker ps` / `--version` on the servers.

| Service | Server | Tag | Actual version | Newest in line | Newest overall |
|---|---|---|---|---|---|
| Postgres | DB | `postgres:17-alpine` | 17.9 | 17.12 | 19.0 |
| Vault (agent) | DB | `hashicorp/vault:1.21` | 1.21.x | 1.21.4 | 2.2.2 |
| NATS | App | `nats:2-alpine` | 2.12.5 | 2.15.3 (2.13 was skipped) | 2.15.3 |
| Redis | App | `redis:7-alpine` | 7.x | 7.4.12 | 8.12.0 |
| Vault (+ unseal) | App | `hashicorp/vault:1.21` | 1.21.x | 1.21.4 | 2.2.2 |
| Traefik | App | `traefik:v3.6` | 3.6.x | v3.6.25 | v3.8.0 |
| Temporal server / admin-tools | App | `1.31.0` | 1.31.0 | 1.31.5 | 1.32.2 |
| Temporal UI | App | `2.51.0` | 2.51.0 | 2.51.1 | 2.58.1 |
| OTel collector | App | `0.141.0` | 0.141.0 | — | 0.166.0 |
| otel-lgtm | App | `0.28.0` | 0.28.0 | — | 0.41.2 |
| OCR | App | `ghcr.io/…/ocr:latest` → **`ocr:a79a116`** (pinned 2026-11-30) | moving tag | — | — |
| PDF renderer | App | `ghcr.io/…/pdf-renderer:1.0.0` (added 2026-11-30) | `docker/pdf-renderer/VERSION` | — | — |
| API / frontends | App | `…:latest-amd64` | moving tag | — | — |

Dev differs from production: Redis 8 on dev against Redis 7 in production, and NATS 2.12 on dev.

### Images we build

| Image | Base (build → runtime) | Notes |
|---|---|---|
| backend | `golang:1.27-alpine` → `alpine:3.22` | runtime installs Chromium for PDF generation |
| frontend, frontend-final | `node:26-alpine` → `nginx:alpine` | nginx tag was fully floating |
| backup (DB server) | `alpine:3.21` | Alpine 3.21 reaches end of life in November 2026 |
| ocr | `python:3.11-slim` | PaddleOCR |
| pdf-renderer | `python:3.13.17-slim-trixie` (+ `alpine:3.24` for fonts) | WeasyPrint 70.0, Typst 0.15.2; released by bumping `docker/pdf-renderer/VERSION` |

Integration tests also pull `postgres:17-alpine` from Go code, which Dependabot cannot see.

## 3. Version policy

Status: **agreed 2026-11-27.** Images fall into three classes, each with its own rule.

| Class | Examples | Rule | Why |
|---|---|---|---|
| **Build bases**, rebuilt on every deploy | `golang`, `node`, `nginx`, `alpine` runtime, `python` | Pin to **minor** (`golang:1.27-alpine`, `node:26-alpine`) | Each build picks up the latest patch (security fixes). A build can change without a commit, but only within patches. `go.mod`'s `toolchain` already sets Go's minimum. |
| **Running services**, never re-pulled | Postgres, Redis, NATS, Vault, Traefik, Temporal, OTel, Garage | Pin to **exact patch** | A minor tag freezes at whatever a server first pulled: servers drift apart, security patches never arrive, and a re-pull (new host, image prune) upgrades on a day nobody chose. An exact tag turns every upgrade into a reviewed PR and a planned deploy. |
| **Our app images** | backend, frontends, OCR | Deploy by **commit SHA** (target) | `latest-*` tags move with every build, so a rollback can't name a known build. The deploy workflows already accept `image_tag`. |

Additional rules:

- **Never** use `latest`, ranges (`>=24`) or bare names for third-party images.
- **No downgrades of stateful services.** Pick the newest patch of the line the server already runs. Check the actual running version first (§6, step 2). JetStream and Postgres don't promise downgrade compatibility.
- **Major versions are projects, not bumps.** Postgres, Vault, Redis and NATS majors are excluded from Dependabot and planned in §5.
- **Dev mirrors production.** Dev compose uses the same version line as production for every service.
- Digest pinning (`image@sha256:…`) is not adopted for now. Exact tags plus Dependabot give most of the benefit at far less churn; revisit if a supply-chain requirement appears.

## 4. Image size

Production disk usage: backend **1.43 GB** (380 MB compressed), OCR **2.75 GB** (644 MB compressed).

### Backend (measured: 1.04 GB built locally, amd64)

| Layer | Size | Cause |
|---|---|---|
| `apk add ca-certificates curl chromium` | **818 MB** | Chromium and its libraries, fonts and codecs for headless PDF rendering (ChromeDP) |
| `COPY main` | 107 MB | the API binary (stripped) |
| `chown -R appuser … /home/appuser` | **108 MB** | rewrites the binary into a new layer: a second copy |
| Alpine base + configs | 10 MB | |

Options:

1. **`COPY --chown=appuser:appgroup`** instead of a later `chown -R`. This removes the duplicate copy (−108 MB). Trivial and no risk.
2. **Move PDF rendering out of the API image** into a dedicated renderer service (for example Gotenberg, or a small Chromium sidecar the API calls over HTTP). The API image drops to about 120 MB. Rendering then runs, scales and restarts independently, and Chromium security updates no longer require an API release. Cost: one more service, and a network hop per PDF.
3. Keep Chromium but trim it: drop `curl` (use a Go health probe) and skip optional font packages. Gains are small (tens of MB) compared with option 2.

Recommendation: do 1 now. Option 2 is detailed in [pdf-rendering-service.md](pdf-rendering-service.md): a PoC between WeasyPrint (no browser at all) and Gotenberg (Chromium in its own service). Typst is ruled out because agencies edit HTML/CSS templates. Today every PDF starts its own Chromium and nothing limits concurrency, so this also removes a memory risk during bulk generation.

### OCR (measured from the resolved wheels: 97 packages, 487 MB compressed, ~2 GB installed)

| Package(s) | Compressed | Note |
|---|---|---|
| `paddlepaddle` 2.6 | 121 MB | the inference engine (needed) |
| `opencv-python` + `opencv-contrib-python` + `opencv-python-headless` | **172 MB** | three copies of OpenCV; a server needs only `opencv-python-headless` |
| `scipy`, `scikit-image`, `pandas`, `matplotlib`, `visualdl`, `babel`, `fonttools`, … | ~90 MB | training and plotting extras pulled in by `paddleocr` 2.7, unused when serving |
| `onnxruntime`, `pymupdf`, `numpy` | 64 MB | needed |

The system packages `libgl1`, `libsm6`, `libxext6` and `libxrender1` exist only for the GUI OpenCV builds.

Options:

1. Install `paddleocr` without its declared extras (`--no-deps` plus an explicit list), keep only `opencv-python-headless`, and drop the X/GL system libraries. Expect roughly 1 GB saved. Verify recognition on a sample set before and after.
2. Evaluate a lighter runtime: RapidOCR on `onnxruntime` runs the same PaddleOCR models without PaddlePaddle (a few hundred MB in total). It would also lift the Python 3.11 constraint.
3. Multi-stage build (wheels built in one stage, only site-packages copied), for small extra savings.

Details, the PoC design, the sample set and the decision criteria are in [ocr-rapidocr-poc.md](ocr-rapidocr-poc.md).

## 5. Upgrade backlog

| Item | From → to | Kind | Notes |
|---|---|---|---|
| Exact pins (class 2) | floating → exact | patch | PR `chore/pin-docker-images` |
| NATS | 2.12 → 2.15.3 | minor ×2 | 2.13 skipped. 2.14 changed stream-sourcing dedup defaults and reports filestore I/O errors (stream freezes until restart). Verified on dev: streams and consumers kept, API reconnects, publish/consume round trip works. |
| Temporal | 1.31.0 → 1.31.5 → 1.32.x | patch, then minor | One minor at a time; schema update runs through admin-tools. |
| Temporal UI | 2.51.0 → 2.58.x | minor | |
| OTel collector | 0.141 → 0.166 | 0.x minors | Read the changelog for removed or renamed components in our config. |
| otel-lgtm | 0.28 → 0.41 | 0.x minors | dev and production |
| Traefik | 3.6 → 3.8 | minor | edge proxy; check the deprecations list |
| Garage | 2.1 → 2.6 | minor | object storage on staging and dev |
| MailHog (dev) | v1.0.1 → Mailpit | replace | MailHog has been unmaintained since 2020 |
| Redis | 7 (prod) / 8 (dev) → one version | **major** | Align. Redis 8 changed licensing (AGPLv3 among its options); Valkey is the BSD-licensed alternative. Decide, then upgrade. |
| Postgres | 17 → **18** (or 19 from 19.2) + pgvector | **major** | [postgres-upgrade.md](postgres-upgrade.md): `pgvector/pgvector` image, builtin `C.UTF-8` locale, dump and restore, rehearsed on dev, staging and a production copy. Target Q1 2027. |
| Vault | 1.21 → 2.x | **major** | Read the 2.0 upgrade notes and licence terms first. |
| Python (OCR) | 3.11 → newer | **major-ish** | Tied to PaddlePaddle support; may become moot with RapidOCR. 3.11 gets security fixes until October 2027. |
| App images by SHA | `latest-*` → SHA | deploy change | |
| Test Postgres image | `postgres:17-alpine` in Go → pinned constant | test infra | Single constant, kept in step with production. |

## 6. The upgrade process (reusable)

Run this quarterly, and for any single upgrade.

1. **Inventory.** Run `python3 scripts/ops/check-image-versions.py`. It lists every image in the Dockerfiles and compose files, the newest tag in its line and the newest overall.
2. **Check what's really running.** On each server, run `docker ps --format '{{.Names}}  {{.Image}}'` plus `--version` for stateful services (`postgres --version`, `nats-server --version`, `redis-server --version`, `vault version`). Never pin below what runs.
3. **Classify** each change: patch, minor, major or replacement, and the image class (§3). Majors and replacements get their own row in §5 and their own PR.
4. **Read release notes** for every minor and major: breaking changes, storage format, required upgrade order (Temporal goes one minor at a time).
5. **Change dev first**, in the same PR: dev compose plus server compose. Recreate only the affected service on dev (`podman-compose -f docker-compose.dev.yml up -d --no-deps <service>`).
6. **Verify on dev**:
   - the service is healthy and reports the new version;
   - its state survived (streams and consumers, row counts, keys);
   - the API reconnects without errors in `/tmp/app.log`;
   - a functional check passes (e.g. a JetStream round trip with `natsio/nats-box`, or the live e2e spec);
   - for built images: the image builds natively (`--platform linux/arm64` on Apple Silicon; emulated amd64 builds can segfault in esbuild regardless of version), and its size is compared with the previous one (`podman history`).
7. **PR** with the version table, the deploy impact (which services restart) and the dev evidence. Unit and integration suites must pass.
8. **Deploy in a window.** A changed tag recreates the container on the next deploy: Postgres, Redis, NATS, Vault and Traefik restart. Vault restarts sealed unless auto-unseal is set up.
9. **Verify on staging, then production**: the same checks as step 6, plus the running versions from step 2.
10. **Record** the outcome in IMPLEMENTATION-PLAN.md (date, versions, anything learned), and update §2.

Dependabot (`.github/dependabot.yml`) opens grouped weekly PRs for minor and patch updates of Dockerfile and compose images, excluding the stateful majors. Those PRs follow steps 4–10.
