# MAAGI API — Bruno collection

Git-versioned [Bruno](https://www.usebruno.com/) collection for exercising the
MAAGI REST API. Runs headless in CI via `@usebruno/cli` (**v4+**). Kept honest
against the OpenAPI spec by a drift gate.

## Run

```bash
make api-test      # full suite (auto-login, bearer injected) — LOCAL/STAGING only
make api-smoke     # read-only subset (--tags read) — safe against ANY target incl. prod
make api-drift     # report OpenAPI operations with no covering request (report-only)
```

Point it anywhere with `BRUNO_BASE_URL` (defaults to `http://localhost:8080/api/v1`):

```bash
make api-test  BRUNO_BASE_URL=https://staging.example/api/v1 \
               MAAGI_TEST_EMAIL=… MAAGI_TEST_PASSWORD=…
```

Credentials come from `MAAGI_TEST_EMAIL` / `MAAGI_TEST_PASSWORD` (default:
`admin@maagi-demo.com` / `password123` — a real-tenant user, **not** sysadmin).
Nothing environment-specific is committed.

## How auth works

`auth/login.bru` (runs first, `seq: 1`) POSTs the credentials to `/auth/login`
and a post-response script stashes the JWT in a **run-scoped** variable:

```
bru.setVar("token", res.body.data.access_token)   // NOT setEnvVar — see below
```

`collection.bru` sets `Authorization: Bearer {{token}}` at the collection level,
so every other request inherits it automatically.

> **Bruno v4:** use `bru.setVar`, **not** `bru.setEnvVar`. As of v4, `setEnvVar`
> persists to disk — it would write the JWT into `environments/*.bru`. `setVar`
> keeps it in memory for the run only.

## Layout

```
bruno/
├── bruno.json                 # collection manifest
├── collection.bru            # collection-level bearer auth (inherited)
├── environments/default.bru  # baseUrl from $BRUNO_BASE_URL (no committed hostnames)
├── auth/                     # login (token capture) + profile smoke
├── invoices/ · expenses/     # per-domain requests, mirroring docs/api/paths/*.yaml
└── scenarios/                # multi-step end-to-end business flows (see scenarios/README.md)
```

The per-domain folders are **per-endpoint smoke** (one list/get each). `scenarios/`
holds **multi-step real-world flows** (create → act → assert → teardown), tagged
`scenario`+`mutating` so `make api-smoke` skips them and only `make api-test`
runs them. See [`scenarios/README.md`](scenarios/README.md) for the catalogue and
their teardown limits — run them against a local/disposable tenant only.

## Conventions

- **`meta.name` = `METHOD /path`** (spec-style, e.g. `PATCH /invoices/{id}`) — the
  drift gate (`scripts/bruno-drift-check.js`) matches these against the bundled
  OpenAPI so no operation goes untested.
- Tag every read-only request `read` so it runs under `make api-smoke`. Mutating
  requests (`POST`/`PATCH`/`DELETE`) are **not** tagged `read` and run only under
  `make api-test` (local/staging) — never the smoke path against prod.
