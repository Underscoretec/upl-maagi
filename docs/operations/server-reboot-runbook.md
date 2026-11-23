# Server Reboot Runbook

**Last updated:** 2026-04-19  
**Applies to:** Hetzner VPS production servers (app + db)

---

## Background

The "System restart required" message appears after kernel or library updates
(`linux-image-*`, `needrestart`). Both the app server and DB server run Docker
containers with named volumes.

### Incident History

#### 2026-04 — Volume Name Mismatch (DB Server)

**Symptom:** After DB server reboot, row counts were lower and migration version
was a month behind (`20260320` instead of `20260418`).

**Root cause:** A rogue Docker Compose file at `/opt/docker-compose/maagi-db/docker-compose.yml`
was auto-loaded alongside `/opt/maagi-db/docker-compose.yml`. The rogue file defined the
volume as `postgres_data` (underscores) while the main file uses `postgres-data` (hyphens).
Docker Compose prefixes volume names with the project name, creating three separate volumes:

| Volume | Size | Source |
|--------|------|--------|
| `maagi-db-postgres-data` | 207MB | Main compose (`postgres-data`) — **production data** |
| `maagi-db_postgres-data` | 184MB | Unknown origin |
| `maagi-db_postgres_data` | 184MB | Rogue compose (`postgres_data`) — **stale data** |

After reboot, Docker Compose merged both files and the container mounted the stale volume.

**Fix:** Stopped postgres, disabled the rogue compose file (`mv /opt/docker-compose/maagi-db
/opt/docker-compose/maagi-db.disabled`), restarted with only the main compose file.
Data recovered — all row counts matched pre-reboot snapshot.

**Prevention:**
- Disabled `/opt/docker-compose/maagi-db/` to prevent future auto-loading
- Added volume name verification to post-reboot checks

#### Earlier — Project Name Change (App Server)

Docker Compose prefixes volume names with the project name (e.g., `maagi_postgres-data`
vs `opt-maagi_postgres-data`). If `docker compose` is invoked from a different directory
or with a different `-p` flag, it creates new empty volumes instead of reattaching existing
ones.

---

## Pre-Reboot Checklist

Run these on **both** servers before rebooting.

### DB Server

```bash
# 0. Create persistent directory for pre-reboot state (survives reboot, unlike /tmp)
mkdir -p /opt/maagi-db/reboot-state /opt/maagi-db/backups

# 1. Record the Docker Compose project name (critical — must match after reboot)
docker compose ls | tee /opt/maagi-db/reboot-state/compose-project-before-reboot.txt

# 2. Record all Docker volume names
docker volume ls | tee /opt/maagi-db/reboot-state/volumes-before-reboot.txt

# 3. Verify the database volume name and mount point
docker inspect maagi-postgres --format='{{range .Mounts}}{{.Name}} -> {{.Destination}}{{"\n"}}{{end}}' \
  | tee /opt/maagi-db/reboot-state/postgres-mounts-before-reboot.txt

# 4. CRITICAL: Verify no rogue compose files will be auto-loaded
#    There should be only ONE compose file for maagi-db.
#    If /opt/docker-compose/maagi-db/ exists, it MUST be disabled.
ls /opt/docker-compose/maagi-db/ 2>/dev/null && echo "WARNING: rogue compose dir exists!" || echo "OK"

# 5. Backup the database (streams compressed binary dump directly to host)
#    -Fc = custom format (compressed, supports selective/parallel restore)
docker exec maagi-postgres pg_dump -U maagi_user -d maagi_db -Fc \
  > /opt/maagi-db/backups/maagi_backup_$(date +%Y%m%d_%H%M%S).dump

# 6. Verify backup was written and is non-empty
ls -lh /opt/maagi-db/backups/maagi_backup_*.dump | tail -1

# 7. Record running containers
docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Image}}' \
  | tee /opt/maagi-db/reboot-state/containers-before-reboot.txt

# 8. Record current migration version
docker exec maagi-postgres psql -U maagi_user -d maagi_db -c \
  "SELECT version_id FROM goose_db_version WHERE is_applied = true ORDER BY id DESC LIMIT 1;" \
  | tee /opt/maagi-db/reboot-state/migration-version-before-reboot.txt

# 9. Record row counts for critical tables
docker exec maagi-postgres psql -U maagi_user -d maagi_db -c "
  SELECT 'leases' AS t, COUNT(*) FROM rental.leases
  UNION ALL SELECT 'rent_payments', COUNT(*) FROM rental.rent_payments
  UNION ALL SELECT 'properties', COUNT(*) FROM property.properties
  UNION ALL SELECT 'owners', COUNT(*) FROM owner.owners
  UNION ALL SELECT 'tenants', COUNT(*) FROM tenant.organizations;
" | tee /opt/maagi-db/reboot-state/row-counts-before-reboot.txt
```

### App Server

```bash
# 0. Create persistent directory for pre-reboot state
mkdir -p /opt/maagi/reboot-state

# 1. Record the Docker Compose project name
docker compose ls | tee /opt/maagi/reboot-state/compose-project-before-reboot.txt

# 2. Record all Docker volume names
docker volume ls | tee /opt/maagi/reboot-state/volumes-before-reboot.txt

# 3. Record running containers
docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Image}}' \
  | tee /opt/maagi/reboot-state/containers-before-reboot.txt

# 4. Record which API container is active (blue/green)
docker ps --filter "name=maagi-api" --format '{{.Names}} {{.Status}}'
```

---

## Reboot Order

**Always reboot DB server first, then app server.**

The app server depends on the DB server. If you reboot the app first, it will
fail to connect to the database and enter a crash loop.

### Step 1: Reboot DB Server

```bash
sudo reboot
```

Wait for the server to come back online (typically 1-3 minutes). Then SSH in and verify:

```bash
# 1. Verify volumes survived (should show no differences)
docker volume ls | diff - /opt/maagi-db/reboot-state/volumes-before-reboot.txt

# 2. Verify compose project name matches — CRITICAL
#    If this shows differences (extra compose files being loaded), STOP.
#    See "Troubleshooting > Rogue Compose Files" below.
docker compose ls | diff - /opt/maagi-db/reboot-state/compose-project-before-reboot.txt

# 3. Verify the SAME volume is mounted (not a similarly-named one)
docker inspect maagi-postgres --format='{{range .Mounts}}{{.Name}} -> {{.Destination}}{{"\n"}}{{end}}'
# Compare with /opt/maagi-db/reboot-state/postgres-mounts-before-reboot.txt
# The volume name MUST be identical (e.g., maagi-db-postgres-data)

# 4. Start DB containers (if not auto-started by restart policy)
cd /opt/maagi-db
docker compose -f docker-compose.yml up -d --no-build postgres

# 5. Wait for PostgreSQL to be ready
docker exec maagi-postgres pg_isready -U maagi_user -d maagi_db

# 6. Verify data is intact — compare row counts
docker exec maagi-postgres psql -U maagi_user -d maagi_db -c "
  SELECT 'leases' AS t, COUNT(*) FROM rental.leases
  UNION ALL SELECT 'rent_payments', COUNT(*) FROM rental.rent_payments
  UNION ALL SELECT 'properties', COUNT(*) FROM property.properties
  UNION ALL SELECT 'owners', COUNT(*) FROM owner.owners
  UNION ALL SELECT 'tenants', COUNT(*) FROM tenant.organizations;
"
# Compare with /opt/maagi-db/reboot-state/row-counts-before-reboot.txt
# Counts MUST match exactly. If they don't, see "Troubleshooting > Wrong Volume Mounted"

# 7. Verify migration version unchanged
docker exec maagi-postgres psql -U maagi_user -d maagi_db -c \
  "SELECT version_id FROM goose_db_version WHERE is_applied = true ORDER BY id DESC LIMIT 1;"
# Compare with /opt/maagi-db/reboot-state/migration-version-before-reboot.txt
```

**DO NOT proceed to Step 2 until all DB checks pass.**

### Step 2: Reboot App Server

```bash
sudo reboot
```

Wait for the server to come back. Then:

```bash
# 1. Verify volumes survived
docker volume ls | diff - /opt/maagi/reboot-state/volumes-before-reboot.txt

# 2. Verify compose project name matches
docker compose ls | diff - /opt/maagi/reboot-state/compose-project-before-reboot.txt

# 3. Start infrastructure containers first
cd /opt/maagi
docker compose -f docker-compose.production-infra.yml up -d

# 4. Wait for infra services (Redis, NATS, Traefik, OCR)
sleep 10
docker ps --filter "name=maagi-redis" --format '{{.Names}} {{.Status}}'
docker ps --filter "name=maagi-nats" --format '{{.Names}} {{.Status}}'
docker ps --filter "name=maagi-traefik" --format '{{.Names}} {{.Status}}'
docker ps --filter "name=maagi-ocr" --format '{{.Names}} {{.Status}}'

# 5. Start app containers
docker compose -f docker-compose.production-app.yml up -d

# 6. Verify API health
docker exec maagi-api-green curl -s http://localhost:8080/health | jq .status
# Should return "healthy"
# If unhealthy, the API may have a stale DB connection — restart it:
#   docker restart maagi-api-green

# 7. Verify frontend is serving
curl -s -o /dev/null -w "%{http_code}" https://api.maagi.ethoscloud.com/
# Should return 200

# 8. Verify OCR sidecar
docker exec maagi-api-green curl -s http://maagi-ocr:8000/health | jq .status
# Should return "healthy"
```

---

## Troubleshooting

### Rogue Compose Files (the 2026-04 incident)

**Symptom:** `docker compose ls` shows a compose file you didn't expect (e.g.,
`/opt/docker-compose/maagi-db/docker-compose.yml` merged with your main file).

**Why it matters:** The extra compose file may define volumes with different names
(e.g., `postgres_data` vs `postgres-data`), causing Docker to create a new empty
volume and mount it instead of the production data volume.

**Fix:**

```bash
# 1. STOP — do not start the app server yet

# 2. Check which volume postgres is actually using
docker inspect maagi-postgres --format='{{range .Mounts}}{{.Name}} -> {{.Destination}}{{"\n"}}{{end}}'

# 3. Compare with the pre-reboot mount
cat /opt/maagi-db/reboot-state/postgres-mounts-before-reboot.txt

# 4. If different, disable the rogue compose file
sudo mv /opt/docker-compose/maagi-db /opt/docker-compose/maagi-db.disabled

# 5. Stop and remove the postgres container (NOT the volumes)
docker stop maagi-postgres
docker rm maagi-postgres

# 6. Restart with only the main compose file
cd /opt/maagi-db
docker compose -f docker-compose.yml up -d --no-build postgres

# 7. Verify the correct volume is now mounted and data matches
```

### Wrong Volume Mounted

**Symptom:** Row counts or migration version don't match pre-reboot snapshot.

**Diagnosis:**

```bash
# List all postgres-related volumes with sizes
docker system df -v 2>/dev/null | grep -i postgres

# The LARGEST volume is likely the production data
# The currently mounted volume (with 1 reference) may be the wrong one
```

**Fix:**

```bash
# 1. Stop postgres
docker stop maagi-postgres && docker rm maagi-postgres

# 2. Identify the correct volume (largest size, matches pre-reboot name)
docker system df -v | grep postgres

# 3. Restart with the correct volume
cd /opt/maagi-db
docker compose -f docker-compose.yml up -d --no-build postgres

# 4. Verify data is intact
```

### Volumes Missing After Reboot

If `docker volume ls` shows different volumes than before:

```bash
# Check if old volumes exist with a different project prefix
docker volume ls | grep -i postgres
docker volume ls | grep -i data

# If found under a different prefix, the compose project name changed.
# Fix: run docker compose from the same directory with the correct project name.
cd /opt/maagi-db
docker compose -f docker-compose.yml up -d --no-build postgres
```

### Database Won't Start

```bash
# Check logs
docker logs maagi-postgres --tail 50

# If corrupted, restore from backup
docker exec maagi-postgres pg_dump -U maagi_user -d maagi_db -Fc \
  > /opt/maagi-db/backups/maagi_pre_restore_$(date +%Y%m%d_%H%M%S).dump

docker cp /opt/maagi-db/backups/maagi_backup_YYYYMMDD_HHMMSS.dump maagi-postgres:/tmp/
docker exec maagi-postgres pg_restore -U maagi_user -d maagi_db -c /tmp/maagi_backup_YYYYMMDD_HHMMSS.dump
```

### API Crash Loop / Stale DB Connection

```bash
# Check logs
docker logs maagi-api-green --tail 50

# Common causes:
# 1. DB not ready → wait and retry
# 2. Migration failure → check goose_db_version
# 3. NATS not ready → restart NATS first
# 4. Stale DB connection pool from before reboot → restart the API container
docker restart maagi-api-green
# or
docker restart maagi-api-blue
```

### Vault Agent Dynamic Credentials Failure

After a DB reboot, Vault agent may fail to connect to postgres for dynamic
credential rotation. This is transient — Vault retries automatically.

**Symptom in logs:**
```
unable to start transaction: failed to connect to host=10.0.1.2 ... connection refused
```

**Fix:** Wait 30-60 seconds. Vault agent retries and recovers once postgres is ready.
If it doesn't recover, restart the vault agent:

```bash
docker restart maagi-vault-agent
```

### Container Names Conflict

```bash
# If "name already in use" error:
docker rm <container_name>
docker compose -f <compose-file> up -d
```

---

## Prevention Checklist

### DB Server
- Always run `docker compose` from `/opt/maagi-db/`
- Only use `/opt/maagi-db/docker-compose.yml` — no other compose files
- Ensure `/opt/docker-compose/maagi-db/` does NOT exist (or is renamed `.disabled`)
- Check for rogue compose files before every reboot: `docker compose ls`
- Verify the volume name in `docker inspect` matches pre-reboot after every restart
- Keep at least one recent database backup in `/opt/maagi-db/backups/`

### App Server
- Always run `docker compose` from `/opt/maagi/`
- Always use the same compose files as the CI/CD deployment workflow
- Start infra before app: `docker-compose.production-infra.yml` then `docker-compose.production-app.yml`

### Both Servers
- Record the compose project name before reboot: `docker compose ls`
- After reboot, verify volumes match before starting containers
- Never use `docker compose down -v` (the `-v` flag deletes volumes)
- Never use `docker system prune --volumes` without checking first
- Store pre-reboot state in `/opt/maagi-db/reboot-state/` or `/opt/maagi/reboot-state/`
  (persistent, unlike `/tmp/` which is cleared on reboot)
