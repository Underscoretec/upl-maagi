
## 1. Scope covered

Read in full: `goose_migrator.go`, `goose_startup.go`, `cmd/api/main.go` (startup order), `cmd/api/migrate.go`, all 15 post-baseline migrations (read line by line + `scratch/ops/post.py` parse), `migrations/manual/*`, `migrations-baseline/README.md`, baseline header/guard/Down/GRANT/ALTER DEFAULT PRIVILEGES sections, `scripts/migrate.sh`, `scripts/deploy-blue-green.sh`, both deploy workflows (migration / env / health steps), `docker-compose.production-{app,db,infra}.yml`, `docker-compose.vps.yml` (service list), `docker/backup/*`, `configs/vault/agent/*`, `docs/operations/*`, `docs/implementation/security/dev-prod-role-parity/*`, `docs/proposals/architecture/config-schema-consolidation/baseline-cutover-runbook.md`.
Scripts (read-only python over repo files) are in `.audit/scratch/ops/` (`idx.py` index/FK parse, `q.py` sqlc query parse, `post.py` post-baseline RLS/grant parse).

### 1.1 Migration facts (static)

| Check | Result |
|---|---|
| Embedded set | `//go:embed migrations/*.sql` (non-recursive) → baseline + 15 post-baseline files only. `archive/` (543 files), `manual/` and `migrations-baseline/` are **not** embedded and cannot be applied by the binary. |
| Post-baseline idempotency | All 15 are re-runnable: DDL uses `IF NOT EXISTS`/`DROP … IF EXISTS`, DML uses `ON CONFLICT DO NOTHING`/`IS DISTINCT FROM`/`WHERE country_code='CI'`. The 5 CIV catalog `UPDATE`s overwrite the whole L1 `fee_catalog`/`payment_methods` JSON and `version = version + 1` on every re-run (benign, but not strictly idempotent; local edits to the L1 pack are clobbered). |
| Destructive statements in `Up` | None, except a targeted `DELETE FROM identity.user_roles` for `admin@maagi-demo.com` (20261105190043). `Down` of 5 files drops the new tables/columns or `DELETE`s `pispi` credentials; the 6 DML files have `SELECT 1` Down (irreversible by design). `main migrate down` is exposed on the CLI (`migrate.go:112-118`) and rolls back the *last* file only. |
| New tables (4: `commission_rules`, `prospect_proformas`, `payment_links`, `renter_payment_preferences`) | All have `tenant_id`, `ENABLE`+`FORCE` RLS, `tenant_isolation` policy and explicit `GRANT … TO app_user` (`post.py`). `payment_links`/`renter_payment_preferences` get no `app_readonly` grant and no DELETE (intentional). No FKs on any of the four; `prospect_proformas.lease_id`, `payment_links.renter_id/payment_id` unindexed. One new SECURITY DEFINER function `financial.lookup_payment_link_by_hash` (REVOKE PUBLIC, GRANT app_user) → count is now 33, not 32. |
| Baseline | Committed (31 530 lines, 1.16 MB, `Down` = `SELECT 1`); guard refuses to run if `identity.users` exists. `migrations-baseline/README.md` still says "NOT committed" (stale; the cutover commit `d52b459c8` shipped it). Baseline relies on 767 explicit `GRANT`s + `ALTER DEFAULT PRIVILEGES FOR ROLE migration_role`. |
| `financial.ledger_entries` | Baseline grants `SELECT,INSERT,DELETE,UPDATE` to `app_user` (`:29576`); the "P5 lock-down" REVOKE lives only in `migrations/manual/` — a DB built from the baseline (fresh env / DR rebuild) has the writes granted. No immutability trigger on `ledger_entries` or `audit.audit_events`. |

### 1.2 Manual steps production operators must remember (not applied by the binary)

| # | Step | Where documented | Recorded in a runbook? |
|---|---|---|---|
| 1 | `REVOKE INSERT,UPDATE,DELETE ON financial.ledger_entries FROM app_user` (`migrations/manual/20260520000001_*.sql`) | `docs/operations/p5-lockdown-runbook.md` (connects as **`app_user`**, which cannot revoke a grant it does not hold; uses `goose -dir manual up` on the shared `goose_db_version` table with a version *older* than the baseline → goose "missing migration" refusal without `-allow-missing`) | Yes, but wrong; **applied-or-not is unrecorded** |
| 2 | Version-stamp baseline `INSERT INTO public.goose_db_version … 20261103201816` + `baseline-public-hygiene.sql` on every pre-existing env | `baseline-cutover-runbook.md §4` (stated executed on dev/staging/prod 2026-11-05) | Yes (in `docs/proposals/…`, not `docs/operations/`) |
| 3 | `ALTER ROLE migration_role BYPASSRLS NOINHERIT` after role drift | `docs/operations/migration-role-bypassrls-fix.md` | Yes |
| 4 | `GRANT CREATE ON DATABASE … TO migration_role`; `ALTER ROLE migration_role PASSWORD`; Vault `secret/maagi/migration`; GH secret `DB_MIGRATION_PASSWORD` | `dev-prod-role-parity/PHASE5-RUNBOOK.md` | Yes (under `docs/implementation/`) |
| 5 | Fresh-env bootstrap: roles `migration_role/app_user/app_readonly/maagi_app`, memberships, `CREATE`/`USAGE` on `public`, extensions `uuid-ossp,btree_gin,pg_trgm`, `SYSADMIN_BOOTSTRAP_PASSWORD` | `baseline-cutover-runbook.md` "bootstrap layer"; `docs/BACKLOG.md:37` "PENDING"; `scripts/dev-bootstrap-db.sh` (dev only) | **No automation and no prod runbook.** `deploy-production-hetzner.yml:262-300` only creates `maagi_app`; `scripts/dev-bootstrap-db.sh:4` claims "Production gets them from the deploy workflow" — false |
| 6 | Create audit partitions after Jan 2027 (`audit.create_monthly_partition()` exists, nothing calls it) | nowhere | **No** (see OPS-05) |
| 7 | Temporal DB role/databases on staging (`CREATE ROLE temporal_app`, `CREATE DATABASE … OWNER`) | comment in `docker-compose.vps.yml:~428` | No runbook |
| 8 | Postgres superuser `maagi_user` credentials rotated/removed from runtime env ("Phase 7 pending") | `dev-prod-role-parity/PROGRESS.md:17` | Pending |
| 9 | Vault unseal / `vault-init.sh` secrets (`secret/maagi/{database,migration,s3,s3-backup,auth…}`) | `scripts/vault-init.sh`, `docs/operations/vault-integration.md` | Partially |
| 10 | `scripts/migrate.sh` (stops the whole stack, offers to delete volumes, references pre-rename schemas `auth,user_management…` and `maagi_user/podman-compose`) | CLAUDE.md "Migrations" points operators at it indirectly | Dangerous stale script |

### 1.3 Concurrent-startup verdict (2 lines)
No advisory lock anywhere around Goose (legacy package-level `goose.Up`, no `WithSessionLocker`; the only advisory locks in the repo are config-baseline snapshots and owner-gate/renter-credit). Production avoids the race by design (single pre-flight one-shot, serving slots run `SKIP_STARTUP_MIGRATION=true`); staging/dev migrate inside `main()` **before** the HTTP listener starts (so a booting instance never serves while migrating), 3 retries with 5/10 s backoff then `log.Fatalf`; each migration file is one transaction, so a failed file rolls back cleanly and earlier files stay applied. Two concurrent runs (two un-grouped deploy workflow runs — no `concurrency:` key in either deploy workflow — or operator + CI) would race on DDL and can double-insert `goose_db_version` rows (no unique on `version_id`).
