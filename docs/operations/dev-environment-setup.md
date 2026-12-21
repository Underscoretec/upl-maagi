# Development environment setup

How to set up MAAGI on a new machine, from a fresh clone to signing in to a working agency. Verified on 2026-11-15 by rebuilding the dev environment from empty volumes.

## Prerequisites

- **Podman** with a running machine (`podman machine start`). Docker works for most targets, but the Makefile targets below use Podman.
- **podman-compose** (`brew install podman-compose`).
- **Go 1.27** (see `go.mod`).
- **Node.js 20.19+ or 22.12+** for the frontend.
- Optional: the `nats` CLI (`brew install nats-io/nats-tools/nats`) to inspect event streams.

`air` (hot reload) is installed automatically by `make dev-hot`.

## 1. Settings

```bash
cp .env.local.example .env.local
```

Fill in two values now:

| Setting | Value |
|---|---|
| `JWT_SECRET` | `openssl rand -base64 48` |
| `ENCRYPTION_MASTER_KEY` | `openssl rand -base64 32` (32 bytes, AES-256) |

`VAULT_TOKEN`, `S3_ACCESS_KEY_ID` and `S3_SECRET_ACCESS_KEY` are filled in during steps 2 and 4. The database passwords and `SYSADMIN_BOOTSTRAP_PASSWORD` already hold the dev defaults.

`.env.local` is gitignored: never commit it.

## 2. Start the dev services

```bash
make dev-services
```

This starts the containers (all named `maagi-*-dev`) on the `maagi-network-dev` network, with data in `maagi_*_dev` volumes:

| Service | Port |
|---|---|
| PostgreSQL | 5432 |
| NATS (monitoring: http://localhost:8222) | 4222 |
| Redis | 6379 |
| MailHog (all outgoing email, SMS and WhatsApp in dev): http://localhost:8025 | 1025 |
| Garage (S3 storage); web admin: http://localhost:3900/ui/ (sign in with the admin token, `admin_token_change_me_in_production` unless `GARAGE_ADMIN_TOKEN` is set) | 3900–3903 (S3 API on 3902) |
| Vault | 8200 |
| Grafana / observability: http://localhost:3001 | 3001 |
| Temporal (UI: http://localhost:8088) | 7233 |

On a first run it also:

- **initializes Vault**: the keys are written to `tmp/vault-dev/` (gitignored). Copy the token into `.env.local`:
  `VAULT_TOKEN=$(cat tmp/vault-dev/root-token)`. The AppRole IDs it prints are throwaway dev values: ignore them.
- **registers the Temporal namespace** (`make temporal-bootstrap`).

Running `make dev-services` again is safe: it only starts what is not running.

## 3. Prepare the database (fresh volume only)

```bash
make dev-bootstrap-db
```

Creates the roles (`migration_role`, `app_user`, `app_readonly`, `maagi_app`), their grants and the PostgreSQL extensions that the migrations expect. Idempotent.

## 4. Prepare the storage (fresh volume only)

`make dev-services` has already written a `GARAGE_RPC_SECRET` to `.env.local` (Garage's internal secret, generated per machine, never committed).

```bash
bash scripts/init-garage.sh
```

Creates the Garage layout, the `maagi-*` buckets and an access key, then prints a `Configuration for .env.local` block. Copy `S3_ACCESS_KEY_ID` and `S3_SECRET_ACCESS_KEY` from it into `.env.local`.

To read the key again later:

```bash
podman exec maagi-garage-dev /garage key info --show-secret garage_dev_key
```

## 5. Start the API

```bash
make dev-hot          # hot reload with air (or: make run-local)
```

On its first start the API applies the database migrations and seeds the reference data and the platform administrator. Check it with:

```bash
curl -s localhost:8080/health
```

API logs go to `/tmp/app.log`. air reads `.env.local` only when it starts: restart it after changing settings.

## 6. Start the frontend

```bash
cd frontend/maagi-ui
npm ci
npm run dev           # http://localhost:5173
```

## 7. First sign-in and a first agency

1. Sign in at http://localhost:5173 as `sysadmin@maagi.com` with the `SYSADMIN_BOOTSTRAP_PASSWORD` value (`password123`).
2. Create an agency from the tenant management page (http://localhost:5173/tenants, or the "Onboard Tenant" quick action). **Choose its country** (Côte d'Ivoire by default): it applies that country's settings, such as the mobile money payment methods, and cannot be changed later. The agency starts in **onboarding**.
3. Open MailHog (http://localhost:8025): the agency owner received an activation email. Follow the link and set a password.
4. The agency becomes **active** as soon as its owner activates the account. Sign in as the owner.

For realistic data, import an agency's records through the agency's import screens.

## Day to day

```bash
make dev-services     # start the stack (idempotent)
make dev-hot          # API with hot reload
make stop-services    # stop the stack (data stays in the volumes)

make test-unit        # unit tests
make test-integration # integration tests (testcontainers; run alone, it is heavy)
```

Live end-to-end specs run against this environment: `cd frontend/maagi-ui && npx playwright test --project=live`.

## Starting over

To rebuild the dev environment from nothing:

```bash
make stop-services
podman volume ls --format '{{.Name}}' | grep '^maagi_.*_dev$' | xargs podman volume rm
rm -rf tmp/vault-dev
```

Then repeat steps 2 to 5. Refresh `VAULT_TOKEN` and the S3 keys in `.env.local`: they change with new volumes.

## Troubleshooting

| Symptom | Cause and fix |
|---|---|
| `make dev-bootstrap-db`: role or permission errors, or the first API start fails on the baseline migration | The database was not prepared: run `make dev-bootstrap-db`, then restart the API. |
| API exits with `Namespace default is not found` | Temporal namespace missing: `make temporal-bootstrap`. |
| `sysadmin@maagi.com` cannot sign in on a fresh database | `SYSADMIN_BOOTSTRAP_PASSWORD` was not set at the API's first start, so the account was seeded locked. Set it, reset the database (see Starting over) or use the password reset flow. |
| Uploads or PDFs fail with access errors | `S3_ACCESS_KEY_ID` / `S3_SECRET_ACCESS_KEY` do not match the Garage key: read it again (step 4) and restart the API. |
| Events seem ignored (no ledger entries, receipts or rent notices after an action) | Check the NATS consumers: `curl -s "localhost:8222/jsz?consumers=true&streams=true"`. A consumer stuck ahead of its stream is recreated at API start (log: "Event consumer is ahead of its stream"). |
| A side effect never happened after an action (e.g. a new agency has no owner) and the log shows a handler error | Once the cause is fixed, replay the event as platform admin: find it with `GET /api/v1/admin/outbox/events?aggregate_id=<id>&event_type=<type>`, then `PATCH /api/v1/admin/outbox/events/<event id>` with `{"action":"replay","reason":"..."}` (and an `X-Change-Reason` header). Handlers that already succeeded skip it. |
| Changes in `.env.local` have no effect | air reads the settings when it starts: restart it. |
