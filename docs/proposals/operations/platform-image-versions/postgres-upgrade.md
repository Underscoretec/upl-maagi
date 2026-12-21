# PostgreSQL Major Upgrade (17 → 18) with pgvector

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-11-27 | First version: target version, image and locale choice, method, rehearsal, cutover and rollback runbook, follow-on changes. |
| 0.2 | 2026-11-27 | Added what pgvector gives MAAGI (and what it doesn't on its own); linked the French search proposal, which doesn't wait for the upgrade. |
| 0.3 | 2026-11-28 | **Target decided: 18.** Timing moved before production traffic grows. Facts checked in throwaway containers: `vector` is not a trusted extension (created out of band); Alpine 3.24 has `postgresql18-client` 18.7; initdb uses `--locale=C.UTF-8`; French search functions and sort order unchanged on 18. Current state updated (two servers, pinned 17.12, new backup service). Role passwords kept through the cutover. |

Part of [Platform Image Versions](README.md); tracked in [IMPLEMENTATION-PLAN.md](IMPLEMENTATION-PLAN.md), phase 6.

## 1. Why now

- **pgvector.** It needs to be available for upcoming search and AI features. The official `postgres` image doesn't include it.
- **Support window.** Community support for each major version lasts five years: 17 until November 2029, 18 until November 2030, 19 until November 2031. Extensions, tools and managed providers tend to focus on newer versions well before that end date, and moving while the database is small keeps the move cheap.
- **Fix two foundations at once.** Both are hard to change later:
  - **Locale.** The databases use `en_US.utf8` with the libc provider on Alpine (musl), which in practice sorts by code point. Moving to a glibc image without care would change `ORDER BY` results and invalidate text indexes.
  - **Version drift.** Production runs 17.9 under a floating tag (see the version policy).

### What pgvector gives MAAGI

On its own, nothing visible. pgvector stores **embeddings**: numeric vectors a language model produces from text. It finds similar ones quickly. MAAGI has no embeddings today. Each use needs an embedding model plus a way to keep embeddings current when records change.

The model choice matters:
- a hosted API sends renter and owner data outside, which has to be weighed for personal data in West Africa;
- a small local multilingual model (CPU) needs memory on the 8 GB app server.

Candidate uses, by expected value:

1. **Payment matching.** Bank-transfer and mobile-money descriptions are free text ("loyer mars appt B Kouassi"). Similarity against renters, leases and past payments suggests the match to the agent.
2. **Expense categorisation from OCR.** Suggest the vendor and category for a scanned receipt from past ones.
3. **Search by meaning** across documents, notes and maintenance requests.
4. **Duplicate detection at import**, beyond the spelling-level matching `pg_trgm` already does.

Having the extension ready costs nothing during the upgrade. The first feature should start from a concrete need, most likely payment matching, as its own proposal.

**Not pgvector:** finding records regardless of accents, apostrophes and hyphens is a separate, required fix that works on today's Postgres 17. See [French-ready search](../../architecture/search/french-accent-insensitive-search.md).

## 2. Current state (2026-11-27)

| | Value |
|---|---|
| Production | `postgres:17.12-alpine` (pinned) on the **DB server** (3.7 GB RAM; Postgres container limited to 2 GB), separate from the app server; data on volume `postgres-data` mounted at `/var/lib/postgresql/data`; `--auth-host=scram-sha-256` |
| Staging | `postgres:17.12-alpine` in `docker-compose.vps.yml` (Raspberry Pi, arm64). Temporal has never run on staging. |
| Dev | `postgres:17.12-alpine` in compose (the running container may still be older until recreated), volume `postgres_data_dev` |
| Databases | `maagi_db` (157 MB on dev), `temporal`, `temporal_visibility` |
| Extensions | `btree_gin`, `pg_trgm`, `uuid-ossp`, `plpgsql` (all contrib). French search adds `app.search_key` / `app.search_pattern` (built-ins only, no extension). |
| Locale | `en_US.utf8` / `en_US.utf8`, provider libc (musl) |
| Consumers | API (pgx, River, goose migrations), Temporal (`postgres12` plugin), Vault database secrets engine, backup sidecar (`pg_dump` 17), `scripts/gen-sqlc-schema.sh` (`postgres:17-alpine`), integration tests (`postgres:17-alpine` in about 10 Go test files) |
| Backup | `maagi-db-backup` (since 2026-11-28): Alpine 3.24 with `postgresql17-client`, Vault-issued read-only role (`BYPASSRLS`, `pg_read_all_data`), dumps roles (without passwords) and all three databases daily, monthly restore test ([runbook](../../../operations/database-backup-runbook.md)) |
| Temporal | runs in production only, with its global kill switch on; may be removed. If removed before the upgrade, drop `temporal` and `temporal_visibility` from every step below. |

## 3. Decisions

### 3.1 Target version: **18** (decided 2026-11-28)

| | 18 | 19 |
|---|---|---|
| Latest | 18.7 (seven patch releases) | 19.0 (first release) |
| pgvector | 0.8.7 (`pgvector/pgvector:0.8.7-pg18`) | 0.8.7 (`…-pg19`) |
| Support until | Nov 2030 | Nov 2031 |
| Risk | low: mature, widely deployed | early `.0`; extensions and tools still catching up |

Decision: **18**. 18 → 19 later becomes a routine `pg_upgrade`: same image family and the same libc-independent locale.

**When:** while production is barely used, as with the other platform upgrades, so the cutover window and any rollback cost almost nothing. Ideally **before the KCRA go-live (planned for December 2026)**; otherwise in a quiet week after it settles. The dump and restore of today's data take minutes (§6).

**Temporal:** its docs list tested versions up to 16, and production already runs it on 17. Use the `postgres12` plugin (v12 and later), and treat the rehearsal (§5) as the compatibility check: start a workflow, let a timer fire, check visibility queries.

### 3.2 Image: `pgvector/pgvector:0.8.7-pg18-trixie`

| | Official pgvector image (Debian) | Custom Alpine image + pgvector built from source |
|---|---|---|
| Maintenance | upstream; Dependabot can track it | ours: rebuild for every Postgres patch |
| libc | glibc | musl (as today) |
| Size | about 150 MB compressed | about 110 MB |

Choose the official pgvector image, and remove the libc dependency of sorting through the locale (§3.3).

### 3.3 Locale: initialise with the **builtin** provider, `C.UTF-8`

- `initdb --locale-provider=builtin --locale=C.UTF-8 --encoding=UTF8` (available since PG 17). Use `--locale`, not `--builtin-locale`: with `--builtin-locale` alone, `LC_COLLATE`/`LC_CTYPE` are inherited from the image (`en_US.utf8`). Checked 2026-11-28 on `pgvector/pgvector:0.8.7-pg18-trixie`: `datlocprovider = b`, everything `C.UTF-8`.
- It sorts by code point, which matches today's effective musl behaviour, so `ORDER BY` results are unchanged. Checked: `Ange < Zoé < eric < zoe < Éric` on dev (17, musl) and on 18 builtin.
- French search (`app.search_key`, `app.search_pattern`): all shared test cases pass on 18 with this locale.
- It is identical across libc versions, so there are no collation-version warnings or forced reindexes on future OS or image updates.
- `upper()`/`lower()` use Unicode simple case mapping (é ↔ É), as `ILIKE` and `pg_trgm` expect.
- If linguistic sorting (French: e = é at the first level) is wanted later for specific columns, add ICU collations per column, deliberately. Don't change the database default.

### 3.4 Method: dump and restore (not `pg_upgrade`)

Data is small (hundreds of MB), so a logical dump and restore takes minutes. It also lets us change image, libc and locale in the same step. `pg_upgrade` can't change the locale provider, and would carry musl-built indexes into a glibc server.

## 4. Changes that ship with the upgrade

| Item | Change |
|---|---|
| Compose (prod DB, staging, dev) | image `pgvector/pgvector:0.8.7-pg18-trixie`; `POSTGRES_INITDB_ARGS: "--auth-host=scram-sha-256 --locale-provider=builtin --locale=C.UTF-8 --encoding=UTF8"` |
| **Volume mount** | The PG 18 image stores data in `/var/lib/postgresql/18/docker` (`PGDATA`). Mount a **new** volume (`postgres-data-18`) at **`/var/lib/postgresql`**, not `/var/lib/postgresql/data`. A volume left at the old path would hold nothing, and the database would live in the container layer and disappear on recreate. Keep the old volume untouched for rollback. |
| Backup sidecar | Stays on `alpine:3.24`; `postgresql17-client` → `postgresql18-client` (18.7 available, checked). A 17 `pg_dump` can't dump an 18 server, so this **must deploy with the cutover**. The runbook's restore test switches its scratch image to the new Postgres image at the same time. |
| `scripts/gen-sqlc-schema.sh` | the same image as production; regenerate `schema.sql` with `make sqlc-schema` (never by hand); review the diff from the newer `pg_dump` |
| Integration tests | one shared constant for the Postgres image (phase 7.1), set to the same image, so tests run what production runs |
| pgvector extension | **Out of band, not a Goose migration.** `vector.control` (0.8.7) has no `trusted = true`, so `migration_role` can't create it (and the static migration guard refuses `CREATE EXTENSION`). The cutover runs `CREATE EXTENSION IF NOT EXISTS vector WITH SCHEMA public` as the superuser in `maagi_db`, and `scripts/dev-bootstrap-db.sh`, `scripts/gen-sqlc-schema.sh` and the integration-test bootstraps add it next to `pg_trgm`. Later migrations can then use the `vector` type. |
| Dependabot | the ignore rule for Postgres majors now targets `pgvector/pgvector` (tags encode the PG major as `-pgNN`) |

PG 18 behaviour to check during the rehearsal:
- Data checksums are on by default for new clusters (fine).
- MD5 passwords are deprecated. Run `select rolname from pg_authid where rolpassword like 'md5%'` on production first (read-only, on the DB server through `docker exec`), and reset any MD5 role to SCRAM before dumping.
- **Role passwords must survive the cutover.** Vault connects as `maagi_user`, and `migration_role` and `temporal_app` log in with passwords. The cutover's globals dump therefore includes passwords (plain `pg_dumpall --globals-only`). The nightly backup leaves them out (`--no-role-passwords`) and is not the cutover source.
- The app's queries, River and Goose run unchanged (the unit and integration suites run on 18).

## 5. Rehearsal (staging, then a production-copy dry run)

1. **CI and dev first.** Switch integration tests and `gen-sqlc-schema.sh` to the new image. Both suites must pass. Upgrade dev with the cutover runbook below (dev is the first rehearsal).
2. **Staging.** Run the full cutover runbook on staging, then:
   - row counts per table before and after (`pg_stat_user_tables` / `count(*)` script);
   - spot-check sort order: `ORDER BY` on renter names, property titles and references gives identical results before and after;
   - live e2e spec;
   - Temporal: not on staging (it has never run there); checked in the production-copy dry run instead;
   - a River job runs;
   - Vault issues database credentials and the API connects with them;
   - the backup sidecar produces a dump, and that dump restores.
3. **Production-copy dry run** (DB server, throwaway containers, as in the backup runbook's restore test):
   - restore the latest production backup into a scratch PG 18 container and run the same checks;
   - start a throwaway Temporal (production's version) against the scratch `temporal` databases and run `temporal operator cluster health` and a namespace listing;
   - time the dump and restore for the window estimate;
   - remove the scratch containers afterwards.

## 6. Production cutover runbook (target window: 45 minutes)

Commands run inside containers (`docker exec`), never with a host `psql`. Mark each step done in the change ticket.

1. **Before the window:**
   - the new compose and images are pulled on the DB server (`docker compose pull`), with no restart;
   - MD5 roles are fixed;
   - the latest backup is verified (the backup container is healthy and the last restore test passed);
   - the new backup image (`postgresql18-client`) is built and ready to deploy with the cutover;
   - the window is announced.
2. **Stop writers.** Stop API (blue and green), Temporal, and OCR if it writes. Confirm no connections other than ours (`pg_stat_activity`).
3. **Dump from 17:**
   - `pg_dumpall --globals-only` (roles, grants **and passwords**: Vault, `migration_role` and `temporal_app` log in with them);
   - `pg_dump -Fc` for `maagi_db`, `temporal` and `temporal_visibility`.

   Copy the files off the server as an extra safety copy.
4. **Stop PG 17.** Leave its volume untouched (rollback).
5. **Start PG 18** with the new compose service on the new volume (§4). `initdb` runs with the builtin locale.
6. **Restore:**
   - globals, then create the three databases;
   - `pg_restore -j 4 --no-owner --role=…` per the ownership used today (follow the existing migration role and grants);
   - as the superuser in `maagi_db`: `CREATE EXTENSION IF NOT EXISTS vector WITH SCHEMA public`;
   - `vacuumdb --all --analyze-in-stages`.
7. **Verify:** row counts against step 3, `select version()`, extensions present, the locale provider is builtin (`pg_database.datlocprovider = 'b'`).
8. **Start** Vault's database connection check, Temporal, then the API (Goose runs pending migrations), then the rest. Smoke test: log in, open the dashboards, generate one PDF, start one Temporal workflow.
9. **Reopen.** Keep the PG 17 volume and the dump files for at least two weeks.

**Rollback** (before reopening, or if a blocking issue appears soon after): stop PG 18, start the PG 17 service on its untouched volume, restore the previous compose and backup image, restart the services. Data written after reopening would be lost, which is why verification happens before reopening.

## 7. Afterwards

- Record versions, timings and anything learned in the plan's log.
- 18 → 19 (or the next major) later: `pg_upgrade --link` within the same pgvector image family, rehearsed the same way.
