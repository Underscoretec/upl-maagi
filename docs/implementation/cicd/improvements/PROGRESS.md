# Production Resilience — Implementation Progress

## Improvement 1: DB Connection Resilience
- [x] Add `ConnMaxIdleTime` to connection pool config
- [x] Change Docker HEALTHCHECK to `/health/ready` (includes DB ping)
- [x] Add tests for connection pool configuration
- [x] Verify auto-recovery after postgres restart

## Improvement 2: Deploy Rollback
- [x] DB deploy: use `--no-recreate` for postgres by default
- [x] App deploy: auto-rollback on health check failure (stops failed slot)
- [x] Traffic switch: backup routing.yml before switch + auto-revert on failure

## Improvement 3: Service Watchdog + Alerting
- [x] Create watchdog script with health checks (`scripts/watchdog.sh`)
- [x] Create systemd timer unit files (`configs/deployment/systemd/`)
- [x] Add Slack webhook alerting
- [x] Add tests for watchdog logic (`scripts/test-watchdog.sh`)

## Improvement 4: Vault Role Cleanup
- [x] Create cleanup script for expired `v-approle-*` roles (`scripts/cleanup-vault-roles.sh`)
- [x] Add systemd timer for daily cleanup (`configs/deployment/systemd/maagi-vault-cleanup.*`)
- [x] Make the cleanup script Docker/Podman-friendly (2026-09-27) — auto-detect the
      running postgres container and run psql inside it (prod/dev have no host psql);
      also fixed the subshell counter bug that always reported `dropped=0 failed=0`.

## Improvement 5: App-Side Vault Credential Refresh — the real fix (NOT DONE)
> Opened after the 2026-09-27 recurrence: watchdog pre-renewal (Improvement 3) did
> not prevent the outage. The pgx pools capture the Vault DSN once at startup and
> never re-fetch on lease expiry, so River's `producer` and the app fail auth in a
> retry loop until restarted.
- [ ] Main pool (`internal/shared/infrastructure/database/`): `BeforeConnect`
      credential re-resolution + bounded `MaxConnLifetime` (< Vault lease TTL)
- [ ] River pool (`financial/infrastructure/jobs/river_runtime.go: NewRiverPool`):
      same `BeforeConnect` + `MaxConnLifetime`
- [ ] Verify a Vault lease roll no longer needs an app restart (River auto-recovers)

## Known-good manual remediation (until Improvement 5 lands)
1. `docker restart maagi-api-blue` (or the active slot) → re-fetches a fresh credential.
2. `PG_CONTAINER=maagi-postgres scripts/cleanup-vault-roles.sh --apply` on the DB server
   → drops the accumulated expired `v-approle-*` roles.
