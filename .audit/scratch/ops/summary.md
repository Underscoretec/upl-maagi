| ID | Severity | Area | Title | Confidence |
|---|---|---|---|---|
| OPS-03 | High | Migrations / DR | A fresh or rebuilt production database cannot be bootstrapped from the repo | Confirmed |
| OPS-20 | High | Observability | Effectively no alerting on a payments system | Confirmed |
| OPS-24 | High | Audit | Sensitive actions are not audited; the audit table is mutable and covers only auth routes | Confirmed |
| OPS-26 | High | Backup | The nightly dump very likely cannot be produced with the credentials the design gives it, and nobody would notice | Likely |
| OPS-27 | High | Restore / DR | No documented or tested restore of `maagi_db`; nightly dump format drops owners, ACLs and roles | Confirmed |
| OPS-29 | High | Backup | Vault data, Temporal DBs and JetStream/Redis state are not backed up (docs claim they are) | Confirmed for "not backed up in the repo" |
| OPS-32 | High | gRPC | Unauthenticated, plaintext, reflection-enabled gRPC API is enabled in production and bypasses the self-signup flag | Confirmed |
| OPS-37 | High | Tests | Security- and money-critical paths have no test at the layer where the defect lives | Confirmed |
| OPS-01 | Medium | Migrations / Deploy | Production pre-flight `migrate up` runs as the Postgres superuser; `migration_role` is never used by Goose in prod | Confirmed |
| OPS-02 | Medium | Secrets / DB roles | The prod API process holds and uses the Postgres superuser credential | Confirmed |
| OPS-04 | Medium | Migrations | No migration lock; deploy workflows have no `concurrency` group | Confirmed |
| OPS-05 | Medium | DB / Audit | `audit.audit_events` partitions end 2027-01-31 and nothing creates new ones | Confirmed |
| OPS-06 | Medium | Migrations / Money | Ledger write lock-down is a manual, unrecorded step with a wrong runbook; fresh DBs re-grant the writes | Likely |
| OPS-07 | Medium | Config / Transport | DB connections are unencrypted in every environment; the deploy passes a variable nothing reads | Confirmed |
| OPS-08 | Medium | Data / Secrets | A migration encodes that the demo tenant and `admin@maagi-demo.com` exist on production | Needs verification |
| OPS-10 | Medium | Availability | HTTP server has no timeouts or body limits and is never shut down gracefully | Confirmed |
| OPS-11 | Medium | Performance / Connections | All tenant traffic shares a 5-connection pool; blue+green budget is ≈42 of Postgres' default 100 | Likely |
| OPS-12 | Medium | Performance / Validation | 36 of 53 ad-hoc list handlers accept an uncapped client `limit` | Confirmed for the cited sites |
| OPS-13 | Medium | Performance | `GET /statements` without `party_type` loads and sorts every statement in memory | Confirmed |
| OPS-14 | Medium | Performance / Correctness | N+1 and silent truncation in hot services | Confirmed |
| OPS-15 | Medium | Performance / SQL | Unbounded list queries, JSON money aggregates without indexes, leading-wildcard `ILIKE` with one trigram index | Confirmed |
| OPS-21 | Medium | Observability / Deploy | Readiness is a DB ping; the load balancer and staging healthcheck use a static 200 | Confirmed |
| OPS-22 | Medium | Observability | Logs are mixed-format, uncontrollable and cannot be correlated | Confirmed |
| OPS-23 | Medium | Observability / PII | Secrets and personal data written to logs (excluding ENV-03) | Confirmed |
| OPS-28 | Medium | Backup / Consistency | RPO 24 h with no WAL archiving; restore leaves outbox/inbox, NATS, River, Temporal and provider state inconsistent | Likely |
| OPS-30 | Medium | Backup | Dumps are unencrypted, retention is broken and the backup bucket shares the app's S3 endpoint/provider | Likely |
| OPS-31 | Medium | Backup | Staging has no scheduled backup | Confirmed |
| OPS-36 | Medium | Tests / CI | 131 test files (≈54 k LOC) never run in CI | Confirmed |
| OPS-38 | Medium | CI | Gaps in what CI verifies | Confirmed |
| OPS-09 | Low | Docs / Scripts | Stale or dangerous migration documentation and tooling | Confirmed |
| OPS-16 | Low | Performance / Schema | Missing tenant-leading and FK indexes | Confirmed |
| OPS-17 | Low | Reliability | Outbound HTTP calls without a timeout in request paths | Confirmed |
| OPS-18 | Low | Ingress | Edge rate-limit and resilience middlewares are crude or unattached | Confirmed |
| OPS-25 | Low | Observability | No HTTP RED metrics; tenant label; `/metrics` public | Confirmed |
| OPS-33 | Low | Dead code / Docs | Large unused gRPC layer and contradictory docs | Confirmed |
| OPS-34 | Low | Dead / duplicate code | Parallel auth middlewares, unwired routes, event-definition drift, TODO debt | Confirmed |
| OPS-35 | Low | API lifecycle | Eight deprecation sunsets have passed and the endpoints are still served | Confirmed |
| OPS-19 | Info | Observability | OTel sampling is 100 % by default and ignores the parent decision | Confirmed |