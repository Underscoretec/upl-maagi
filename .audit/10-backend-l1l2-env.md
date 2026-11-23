# Phase 1 — L1/L2 deployment & logging side (orchestrator, static)

Scope: per-environment provisioning of `JWT_SECRET`, `SERVER_ENV`, `APP_ENV` and where request logs end up. The code side of the L1+L2 chain (token validation, role-claim origin, role creation, RLS policies) is in `10-backend-auth-user.md`. Secret values are never shown; the default JWT literal is referred to as **`<DEFAULT_JWT>`** (41 chars, begins `your…`).

## Key code facts (verified)
- Main config: `JWT.Secret = getEnv("JWT_SECRET", <DEFAULT_JWT>)` — `internal/shared/config/config.go:150`. `getEnv` treats an **empty** env var as unset (`config.go:395-399`).
- The only guard: `if c.JWT.Secret == <DEFAULT_JWT> && c.Server.Env == "production"` → refuse to start (`config.go:228-231`). `Server.Env = getEnv("SERVER_ENV", "development")` (`config.go:132`). **`APP_ENV` is not consulted.**
- Vault override (`USE_VAULT_SECRETS=true`) runs **before** `validate()` and also `os.Setenv("JWT_SECRET", v)` so middleware B sees the same value (`config.go:196-199, 512-570`).
- Middleware B: `JWT_SECRET` env, else `<DEFAULT_JWT>` when `SERVER_ENV` (or, if empty, `APP_ENV`) is `""` or `"development"`, else `""` → 500 (`internal/shared/presentation/middleware/auth.go:160-176`). Config default and B fallback are **byte-identical** (checked programmatically); the same literal is also the value of `JWT_SECRET` in `.env.example:39`.

## Per-environment verdict

| Environment | Where configured | SERVER_ENV | APP_ENV | JWT_SECRET source | If JWT_SECRET missing/empty: A (main) | …: B (legacy) |
|---|---|---|---|---|---|---|
| Local dev | `.env.local.example:10,33,61`, `make run-local` | development | development | developer generates (`openssl rand`) | `<DEFAULT_JWT>` → forgeable | `<DEFAULT_JWT>` → forgeable |
| `.env.example` copy | `.env.example:4,39,97` | development | development | **`<DEFAULT_JWT>` itself** | — public key in use | — public key in use |
| CI integration tests | `.github/workflows/integration-tests.yml` (no JWT/SERVER_ENV set) | unset → development | unset | none | `<DEFAULT_JWT>` (test only) | `<DEFAULT_JWT>` |
| **Staging (rpi5-01)** | `deploy-vps-self-hosted.yml:606,641-648`, `configs/deployment/env.template:45,88`, `docker-compose.vps.yml:60,86` | **unset → "development"** | production | GitHub secret `JWT_SECRET` substituted into `.env` by `sed`; empty if the secret is absent | **`<DEFAULT_JWT>` → forgeable, startup NOT blocked** | `""` → B routes return 500 |
| **Production (Hetzner)** | `deploy-production-hetzner.yml:695,749-750`, `docker-compose.production-app.yml:22,71,80` | production | production | Vault `secret/data/maagi/auth` (`USE_VAULT_SECRETS=true`) | startup fails (fail-closed) | same value via `os.Setenv` |

Conclusion: **production is fail-closed** (as long as the deployed `.env` matches the workflow). **Staging is fail-open**: one missing GitHub secret turns middleware A into a public-key verifier, and nothing stops the service from starting. Whether the staging secret is actually set cannot be verified statically.

## Findings

### ENV-01 | High | Config/Auth | Staging never sets `SERVER_ENV`, so the app treats staging as "development"
**Evidence:** `configs/deployment/env.template:88` and `docker-compose.vps.yml:60` set only `APP_ENV=production`; `config.go:132` defaults `Server.Env` to `"development"`; the default-secret guard `config.go:229` only fires for `"production"`; `cmd/api/bootstrap/router.go:17` (gin release mode only when production) and `:82` (`/swagger/*`, `/docs/swagger.json`, `/api-ui`, `/api-docs`, `/test` mounted when not production); `internal/shared/infrastructure/encryption/key_provider.go:337-341` (`""` env treated as development).
**Impact:** On staging: (1) if `JWT_SECRET` is absent/empty, the API starts and signs/accepts tokens with the public `<DEFAULT_JWT>` → anyone can mint a token for any user, tenant and role (full auth bypass, cross-tenant, and the role claim can be `Platform Administrator` — see L1 chain in `10-backend-auth-user.md`); (2) Swagger + `/test` exposed and gin runs in debug mode; (3) if `ENCRYPTION_KEY` is absent, field encryption silently uses a random key lost on restart → encrypted data (bank details, documents) unrecoverable. Affects every tenant whose data is on staging.
**Confidence:** Confirmed (config gap and code paths); Needs verification whether the staging GitHub secrets `JWT_SECRET` / `ENCRYPTION_KEY` are populated and whether staging holds real customer data.
**Suggested direction:** Set `SERVER_ENV` explicitly in every deployed environment and make the guards fail closed on anything that isn't an explicit dev/test value (and on an empty secret), rather than only on the literal string `"production"`.

### ENV-02 | High | Config/Auth | A public default JWT signing secret ships in code and in `.env.example`, with a fail-closed guard keyed on one exact string
**Evidence:** `config.go:150` (default), `auth.go:160-176` (identical fallback in B), `.env.example:39` (same literal as the value, with `SERVER_ENV=development` at `:4`); guard `config.go:229`.
**Impact:** Any deployment whose `SERVER_ENV` is anything other than exactly `production` (unset, `prod`, `staging`, a typo) and whose `JWT_SECRET` is missing or copied from `.env.example` runs with a publicly known key on both middlewares → complete authentication bypass across all tenants. Today this bites staging (ENV-01) and anyone bootstrapping from `.env.example`.
**Confidence:** Confirmed.
**Suggested direction:** Remove the literal default and fallback entirely (refuse to start without a secret of minimum length outside explicit test mode) and stop shipping a real-looking value in `.env.example`.

### ENV-03 | Medium | Observability/PII | Per-request JWT claims are printed to stdout and kept in unrotated Docker logs on the host
**Evidence:** B: `auth.go` `log.Printf("Authenticated user: %v", claims)` (full MapClaims: email, user_id, tenant_id, roles, role, session_id, iat/exp) on every request through B; A: `auth_middleware.go:103` `fmt.Printf("DEBUG AUTH: JWT Claims - UserID: %s, Roles: %v, Role: %s\n", …)` on every authenticated request. Shipping: the OTel collector only has a `hostmetrics` metrics pipeline (`configs/monitoring/otel-collector/otel-collector.yml:18-30,65-70`); no OTLP log exporter in the Go code; Alloy config is archived. So stdout is **not** shipped to Loki (Loki's 3-day prod / 7-day staging retention in `configs/monitoring/loki/*` does not apply to these lines). Retention is the Docker log driver: staging `json-file` 10 MB × 3 per container (`docker-compose.vps.yml:4-8`); **production `maagi-api` has no `logging:` block** (`docker-compose.production-app.yml:17-80`) and no `daemon.json`/`log-opts` is managed anywhere in the repo → Docker default `json-file` with no rotation.
**Impact:** Email addresses, user/tenant IDs and role sets for every request accumulate indefinitely on the production app server (also a disk-fill risk), readable by anyone with root or docker-group access and by `docker logs`; outside any retention/erasure process. Not directly replayable (no raw token), but personal data in logs without retention control.
**Confidence:** Confirmed for code and repo configs; Likely for production retention (host `daemon.json` could exist outside the repo — Needs verification on the server).
**Suggested direction:** Drop both claim prints (or log only a request ID/user ID at debug level), and set explicit log rotation for the production API container.

### ENV-04 | Medium | Deploy/Secrets | Staging deploy expands secrets into the SSH command line with host-key checking disabled
**Evidence:** `.github/workflows/deploy-vps-self-hosted.yml:639-660`: `ssh -o StrictHostKeyChecking=no … "cd /opt/maagi && … sed -i 's|__JWT_SECRET__|${JWT_SEC}|g' .env && …"` — values are interpolated on the runner into the remote command string.
**Impact:** Every secret (DB, JWT, encryption key, S3, Garage, Grafana) appears in the remote process list during the deploy and in any command auditing on the host; secrets containing `&` or `|` are silently corrupted by `sed` (an `&` expands to the placeholder text) → wrong secret written; no host-key verification (mitigated by Tailscale, not eliminated). Phase 2 will cover CI/CD more broadly.
**Confidence:** Confirmed.
**Suggested direction:** Ship secrets via a file over the SSH channel (or pull them from Vault on the host, as production does) instead of command-line substitution, and pin the host key.

### ENV-05 | Low | CORS | Localhost dev origins are always allow-listed, including production
**Evidence:** `config.go:355-385` `GetAllowedOrigins()` appends `http://localhost:5173`, `:5174`, `:3000`, `http://127.0.0.1:5173`, `:5174` unconditionally.
**Impact:** Any page served from a user's localhost on those ports gets credentialed CORS access to the production API. Minor on its own; overall CORS severity depends on L3 (cookie use) and the engine-wide reflective `CORS()` — see `10-backend-auth-user.md`.
**Confidence:** Confirmed.
**Suggested direction:** Add the dev origins only when the environment is explicitly development.

## Not verified statically
- Whether the staging/production GitHub secrets and Vault paths are populated (needs repo-settings / Vault access).
- The production host's Docker `daemon.json` log options.
- Whether staging holds real customer data.
