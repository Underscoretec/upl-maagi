# Phase 2 — cross-cutting audit: index and summary

Reports (all static; scanners ran in read-only containers, see `20-crosscutting-scans.md`):

| File | Prefix | Scope | Critical | High | Medium | Low | Info | Total |
|---|---|---|---|---|---|---|---|---|
| `20-crosscutting-secrets-config.md` | SEC | secrets/history, seed users, config defaults, edge, CI/CD, deps (manual), docs claims | 0 (SEC-01 latent) | 3 | 14 | 10 | 3 | 30 |
| `20-crosscutting-ops.md` | OPS | migrations, performance, observability, backup/restore, dead code, test coverage | 0 | 8 | 21 | 8 | 1 | 38 |
| `10-backend-gaps.md` | GAP | tax, sales/engagement, property, reporting, search, messaging, health/audit leftovers | 0 | 11 | 12 | 6 | 1 | 30 |
| `20-crosscutting-scans.md` | SCAN | gitleaks, govulncheck, npm audit, event↔stream cross-check | 0 | 1 | 5 | 1 | 0 | 7 |
| **Phase 2 total** | | | **0** | **23** | **52** | **25** | **5** | **105** |

All phases so far (agent ratings, overlaps not removed): 15 Critical, 98 High, 190 Medium, 92 Low, 30 Info = 425.

## Items that are only "latent" or conditional — they need a check on a real environment (owner action)

| # | Check | Why it matters | Finding |
|---|---|---|---|
| 1 | Staging + production: are `sysadmin@maagi.com` / demo accounts still on the pre-baseline `password123` hash? | If yes: login as Platform Administrator with a known password → Critical | SEC-01 |
| 2 | Backup bucket: date + size of the newest `backups/maagi_db_<timestamp>.sql.gz`, and a restore test into a scratch DB | The backup role very likely cannot read the tables; if the bucket holds no good dump there is no usable backup | OPS-26/27/29 |
| 3 | `\d+ audit.audit_events` on staging/production: partitions after `audit_events_2027_01`? | Without them every audit insert fails from 2027-02-01 (74 days from 2026-11-19) | GAP-28 |
| 4 | Is production Vault `:8200` reachable from the internet (firewall)? | Plain-HTTP Vault on `0.0.0.0` with a broad API policy | SEC-03 |
| 5 | Staging GitHub secrets `JWT_SECRET` and `ENCRYPTION_KEY` present and non-empty; staging `SERVER_ENV` | Missing secret = public default signing key accepted (ENV-01/02) | ENV-01, ENV-02 |
| 6 | Can the app's S3 credential read the backup bucket (`maagi-db-backups`)? | If yes, DOC-01 lets any staff user presign an all-tenant database dump | DOC-01 |
| 7 | Is the Garage key pair printed in the docs used by any deployed Garage? | Rotate if so | SEC (Garage) |

## Phase 2 themes
- **Operations:** effectively no alerting (one Grafana rule with no contact point; the watchdog probes a route that doesn't exist), no tested restore, Vault/Temporal DBs/NATS/Redis not backed up although docs say so, sensitive actions not audited and `audit_events` is mutable by `app_user`, production DB TLS never enabled (`DB_SSL_MODE` unset; deploy passes `DB_SSLMODE`, which no code reads), production Postgres published on `0.0.0.0:5432`.
- **CI/test:** no Go vet/lint/govulncheck in CI; Trivy never fails the build; 131 test files never run in CI and 42 packages are excluded from unit tests; no tests where the Phase 1 Criticals live (auth middleware A/B, RLS invariants, Orange/Wave signatures, ×100 money handlers).
- **Dependencies:** reachable `x/image` decoder DoS in the upload path, old gRPC/HTTP-2 stack, Go 1.27.3 → 1.27.4, test harness (testcontainers + Docker client) compiled into the production API binary, axios and vue-i18n bundled in `maagi-ui` but classed as devDependencies, Handlebars (critical) in `maagi-ui-final`.
- **gRPC:** enabled in every deployed environment: 8 services, no auth interceptor, no TLS, reflection on, tenant/user taken from the message, `RegisterUser` bypasses the REST self-signup gate. Port 9090 is not published, so it is reachable only inside the Docker network.
- **Business logic gaps:** tax (installments created without tenant id, reminders skip `due` installments, payments not idempotent, hard-delete cascades), sales (two offers accepted on one listing, countered offers sell at the original price, engagement events never published), property (delete/status guards ignore leases).
- **Events:** 18 emitted event types are bound to none of the three stream definitions.
- **Secrets:** no live credential found in history; 276 scanner hits, all expired tokens, examples or docs; one tracked Playwright auth state.

## Verified by me (orchestrator)
SEC-01 hash = `password123` (offline), SEC-03 Vault bind, OPS-26 role chain, GAP-28 partitions, SCAN-01/03/04/05/06/07. See `10-orchestrator-verifications.md`.
