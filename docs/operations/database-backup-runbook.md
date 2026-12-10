# Production Database Backups — Runbook

## Revision History

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-11-28 | First version, written with the backup fix: what the backup does, rollout of the fix, daily checks, restore and the monthly restore test. |
| 1.1 | 2026-11-28 | Vault step: `backup-role` needs only a Vault token; the root token location; passing the token into the container. |
| 1.2 | 2026-11-28 | First production backup and restore test recorded. Expired Vault users: cause, check and one-time clean-up. |
| 1.3 | 2026-11-28 | Restore test: the clean-up step is required. |

## 1. What runs

The `maagi-db-backup` sidecar on the DB server (`docker-compose.production-db.yml`, image from `docker/backup`):

- **When:** daily at 02:00 UTC (`BACKUP_SCHEDULE`), via cron inside the container.
- **What:** roles and grants (`globals.sql.gz`, without passwords; Vault re-creates those) and every database (`maagi_db`, `temporal`, `temporal_visibility`) as `pg_dump` custom-format archives. Each archive is checked with `pg_restore --list`.
- **Where:** `s3://$S3_BUCKET/backups/<UTC run timestamp>/` on Hetzner Object Storage. Each upload's size is checked.
- **Retention:** run folders older than `BACKUP_RETENTION_DAYS` (default 30) are deleted at the end of each successful run.
- **Credentials:** a short-lived database user from Vault (`database/creds/maagi-backup-dynamic`). It is read-only, with `BYPASSRLS` and `pg_read_all_data`, because tenant tables force row-level security. Vault Agent keeps it renewed in `/opt/maagi-db/secrets/backup/backup-dynamic-creds.env`, which the backup reads at the start of every run.
- **Status:**
  - each run logs to `docker logs maagi-db-backup`;
  - the container turns **unhealthy** when the last run failed, or when no backup succeeded in 26 hours (`docker ps`).

### Why this exists (2026-11-28)

Before this fix, production had **no backups in the bucket**:

| Problem | Effect |
|---|---|
| Cron jobs ran without the container's environment | every scheduled run stopped at its first check |
| The Vault user could read nothing | `NOINHERIT` and an unused `app_readonly` membership, so every table was refused |
| Credentials were frozen at container start | they expired within 4 hours |
| Only `maagi_db` was included | the Temporal databases had no backup |
| The log lived inside the container, and the deploy recreated it | the log was lost on every deploy |
| The clean-up used GNU-only tools | old backups were never deleted |

Separately, the deploy's backup step recreated Postgres on an image change, bypassing `--no-recreate`. It now runs with `--no-deps`.

## 2. Rolling out the fix (once)

Run these during a quiet period. Nothing here stops Postgres. Commands run on the servers through `docker exec`, never with a host `psql`.

1. **Read-only checks on the DB server:**
   ```
   docker exec maagi-postgres psql -U maagi_user -d maagi_db -tAc "select rolname, rolsuper, rolbypassrls from pg_roles where rolname = current_user"
   docker exec maagi-postgres psql -U maagi_user -d postgres -tAc "select datname, has_database_privilege('pg_read_all_data', datname, 'CONNECT') from pg_database where datname in ('maagi_db','temporal','temporal_visibility')"
   ```
   The first query confirms the user Vault connects with is a superuser (so it can create `BYPASSRLS` users). The second confirms all three databases accept connections.
2. **Update the Vault backup role** on the app server (where Vault runs), with a token allowed to write `database/roles/*` (the root token in `/root/.vault-root-token`, read with `sudo` so it never appears on screen):
   ```
   VAULT_TOKEN="$(sudo cat /root/.vault-root-token)" ./scripts/vault-dynamic-db-setup.sh backup-role
   docker exec -e VAULT_ADDR=http://127.0.0.1:8200 -e VAULT_TOKEN="$(sudo cat /root/.vault-root-token)" \
     maagi-vault vault read -field=creation_statements database/roles/maagi-backup-dynamic
   ```
   The read shows the `BYPASSRLS` and `GRANT pg_read_all_data` statements. To run `vault` directly, pass the token **into** the container with `docker exec -e VAULT_TOKEN=…`: a `VAULT_TOKEN=… docker exec …` prefix sets it only for the host's `docker` command, and the container's `vault` doesn't see it (a 403).
   New leases get the new definition. Existing ones expire within 4 hours.
3. **Deploy the DB server**: production workflow, *What to deploy* = `db-only` (or `all`). It copies the new backup files and the Vault Agent config, restarts Vault Agent, and rebuilds and restarts only the backup container. Postgres is not touched.
4. **Check the credentials file** is rendered in its new place (the deploy now recreates Vault Agent; before that change, it had to be recreated by hand with `docker compose up -d --force-recreate --no-deps vault-agent`):
   ```
   ls -l /opt/maagi-db/secrets/backup/backup-dynamic-creds.env
   ```
   The old `/opt/maagi-db/secrets/backup-dynamic-creds.env` is no longer used and can be removed.
5. **Run one backup by hand and watch it:**
   ```
   docker exec maagi-db-backup backup.sh
   ```
   Expect lines for `globals.sql.gz` and the three `.dump` files, then `Uploaded 4 files` and `complete`.

   If the upload fails with "Connection was closed" or a checksum error, the object store rejects AWS CLI's default checksums. Set `AWS_REQUEST_CHECKSUM_CALCULATION=when_required` and `AWS_RESPONSE_CHECKSUM_VALIDATION=when_required` in the backup service's environment and retry.
6. **Restore test** (§4) on the run you just made. The fix is done only when this passes.
7. Next morning: `docker ps` shows `maagi-db-backup` **healthy**, and the 02:00 run appears in `docker logs maagi-db-backup` and in the bucket.

## 3. Daily and weekly checks

- `docker ps --filter name=maagi-db-backup` shows **healthy**. Unhealthy means the last run failed or is overdue; read `docker logs maagi-db-backup --since 26h`.
- The bucket has a folder for every day of the retention window:
  ```
  docker exec maagi-db-backup bash -c '. /etc/backup/env; aws s3 ls "s3://$S3_BUCKET/backups/" ${S3_ENDPOINT:+--endpoint-url "$S3_ENDPOINT"} | tail -3'
  ```

## 4. Restoring

### Restore test (monthly, and after any change to the backup)

On the DB server, into a throwaway container. Production is not touched.

```
RUN=$(docker exec maagi-db-backup bash -c '. /etc/backup/env; aws s3 ls "s3://$S3_BUCKET/backups/" ${S3_ENDPOINT:+--endpoint-url "$S3_ENDPOINT"} | awk "/PRE/ {print \$2}" | tail -1')
mkdir -p /tmp/restore-test && docker exec maagi-db-backup bash -c ". /etc/backup/env; aws s3 cp --recursive \"s3://\$S3_BUCKET/backups/$RUN\" /tmp/restore-test/ \${S3_ENDPOINT:+--endpoint-url \"\$S3_ENDPOINT\"}" && docker cp maagi-db-backup:/tmp/restore-test/. /tmp/restore-test/
docker run -d --name restore-test -e POSTGRES_PASSWORD=restore-test -v /tmp/restore-test:/restore:ro postgres:17.12-alpine
sleep 10
docker exec restore-test sh -c 'gunzip -c /restore/globals.sql.gz | psql -q -U postgres >/dev/null 2>&1; for db in maagi_db temporal temporal_visibility; do createdb -U postgres $db && pg_restore -U postgres -d $db -j 4 /restore/$db.dump; done'
```

Compare row counts with production for a few key tables, for example:

```
for t in rental.renters rental.leases financial.invoices financial.ledger_entries; do
  echo "$t prod=$(docker exec maagi-postgres psql -U maagi_user -d maagi_db -tAc "select count(*) from $t") restored=$(docker exec restore-test psql -U postgres -d maagi_db -tAc "select count(*) from $t")"
done
```

Counts can be slightly higher in production when writes happened after the backup. Then clean up. Don't skip this: a leftover `restore-test` keeps a full copy of the database and its memory on the DB server (found still running after the first test):

```
docker rm -f restore-test && rm -rf /tmp/restore-test && docker exec maagi-db-backup rm -rf /tmp/restore-test
```

Record the date and result in the log below.

### Real restore (disaster recovery)

1. Stop writers: API (blue and green), Temporal.
2. Fetch the chosen run folder as above.
3. On the target Postgres (same major version):
   - restore `globals.sql.gz` first (roles; passwords are re-created by Vault and the setup scripts);
   - `createdb` each database;
   - `pg_restore -j 4 --no-owner` per database;
   - `vacuumdb --all --analyze-in-stages`.
4. Re-run the Vault database role setup if needed, start Temporal, then the API, then smoke-test.

## 5. Expired Vault database users

Vault creates a database user for every credential it issues and must drop it when the credential expires. Until 2026-11-28 that drop failed: the API and backup users held a grant (`USAGE ON SCHEMA app`), and a bare `DROP ROLE` refuses a user with grants. 587 expired users had piled up (493 backup, 94 API, 3 manual), none owning any table. The revocation statements now run `DROP OWNED` first.

Check, read-only (DB server):

```
docker exec maagi-postgres psql -U maagi_user -d postgres -tAc "select count(*) total, count(*) filter (where rolvaliduntil < now()) expired from pg_roles where rolname like 'v-%'"
```

One-time clean-up of users that expired more than an hour ago. Each user is handled on its own, so one failure doesn't stop the rest:

```
docker exec -i maagi-postgres psql -U maagi_user -d maagi_db <<'SQL'
DO $$
DECLARE r record; dropped int := 0; failed int := 0;
BEGIN
  FOR r IN SELECT rolname FROM pg_roles
           WHERE rolname LIKE 'v-%' AND rolvaliduntil < now() - interval '1 hour'
  LOOP
    BEGIN
      EXECUTE format('REASSIGN OWNED BY %I TO maagi_user', r.rolname);
      EXECUTE format('DROP OWNED BY %I', r.rolname);
      EXECUTE format('DROP ROLE %I', r.rolname);
      dropped := dropped + 1;
    EXCEPTION WHEN others THEN
      failed := failed + 1;
      RAISE NOTICE 'kept %: %', r.rolname, SQLERRM;
    END;
  END LOOP;
  RAISE NOTICE 'dropped %, kept %', dropped, failed;
END $$;
SQL
```

`DROP OWNED` removes grants only in the database it runs in (`maagi_db`, where the `app` schema grants live). A user kept with "privileges for database …" holds grants elsewhere: rerun the block with `-d` set to that database.

## 6. Restore test log

| Date | Run restored | Result | By |
|---|---|---|---|
| 2026-11-28 | 20261128T054204Z (first production backup) | Pass: all three databases restored; renters 659, leases 694, invoices 245, ledger entries 1605, owners 141, properties 212 identical to production | operator |
