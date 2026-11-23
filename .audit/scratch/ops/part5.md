
## 8. Cross-module leads, doc-vs-code mismatches, not verified

### 8.1 Cross-module leads (one line each)
- **AUTH/PLT**: gRPC `RegisterUser` reaches `authService.RegisterUser` without the REST `SELF_SIGNUP_ENABLED` check → AUTH-01 is reachable east-west whatever the flag says (OPS-32).
- **SEC/ENV**: `configs/deployment/traefik/dynamic/middlewares.yml:51-54` commits the `dashboard-auth` bcrypt hash at **cost 5** (`$2y$05$…`) protecting `/traefik`, `/grafana`, `/temporal`; the `sed -i 's|__X__|${secret}|'` env templating in both deploy workflows breaks on secrets containing `|`/`&` (and ENV-04 covers argv exposure).
- **DOC-01**: the app reads `bucket_backups` into `S3_BUCKET_BACKUPS` and shares `S3_ENDPOINT` with the backup job; whether the app S3 key can presign `s3://maagi-db-backups/…` is a provider-side fact (OPS-30).
- **OWN-09/FLED**: owner statements and payment-method analytics silently truncate at 100 properties / 1 000 payments (OPS-14).
- **TEN/IMP**: `identity.sessions` has no `tenant_id`-leading index and hot refresh paths scan by `user_id` only (OPS-16); `messaging.event_outbox/inbox` stay RLS-free (L6) and are written via the SuperPgxPool whose role ownership is uncertain after OPS-01.
- **PLT-12/OPS-22**: bulk notification endpoints sleep per batch in the request path and log PII; combine with the open mail relay.
- **FRONTEND (Phase 3)**: `maagi-ui` vitest suite (207 files) is not run by any workflow; `maagi-ui-final` has 16 test files and is deployed.
- **L8**: manual ledger REVOKE: state unknown (OPS-06).

### 8.2 Doc vs code mismatches found (this pass)
1. `docs/operations/p5-lockdown-runbook.md` — executes the REVOKE as `app_user` via `goose -dir manual up` (OPS-06).
2. `docs/operations/temporal.md:267` and Temporal PROGRESS 0.B.4 — "backup covers `temporal*` via `BACKUP_DATABASES`": no such code (OPS-29); `temporal.md:313` references a non-existent `configs/monitoring/alerts.yml` (OPS-20).
3. Workflow/env.template/PHASE5 runbook — "Goose runs as `migration_role`": prod one-shot runs as `maagi_user` (OPS-01).
4. `scripts/dev-bootstrap-db.sh:4` — "Production gets them from the deploy workflow": it only creates `maagi_app` (OPS-03).
5. `migrations-baseline/README.md` — baseline "NOT committed" (it is); CLAUDE.md migration list/`goose up` instructions (OPS-09).
6. `deploy-production-hetzner.yml:705-714` comment — "If the KV path is absent, Phase 2's fallback engages": with `DB_MIGRATION_USER=migration_role` set in env the fallback (`config.go:267-281`, user empty) never engages; the API fails to start instead of falling back.
7. `secure_saas_vault_postgres_oidc_backups.md` §12-13 (GPG, 14/8/12 retention) vs `backup.sh` (OPS-30).
8. Dynamic-credentials/temporal PROGRESS "[x] backup refactor / restorability" vs `76e1c46ca` (OPS-29, OPS-27).
9. `production-go-1.25.yaml` OTel `sampling_rate: 0.1` vs code default 100 % (OPS-19).
10. `watchdog.sh` probes `/api/v1/health/ready` (not registered) (OPS-20).
11. `internal/modules/rental/.../deprecation.go` and `outbox_handler.go` "410 after 2026-07-31 / 11 Aug" vs routes still live (OPS-35).
12. CLAUDE.md gRPC section (flag defaults `false`/`0`, RoleManagementService "live", `configs/feature_flags.json`) vs code (OPS-33).
13. `server.go` logs "HTTP server shutdown complete" although `http.Server.Shutdown` is never called (OPS-10).

### 8.3 Not verified statically (and what would verify it)
- Prod table ownership / `\dp` on `financial.ledger_entries` / existence of the demo users (OPS-01/06/08): one `psql` session on the DB host.
- Backup bucket contents and whether a dump restores (OPS-26/27/30): `aws s3 ls`, `gunzip -c | grep -c COPY financial.payments`, restore into scratch DB.
- Busybox behaviour of the retention loop (OPS-30): run `backup.sh` once in the sidecar image.
- `grpcurl -plaintext` from a sibling container; whether gRPC services work without a tenant tx (OPS-32).
- Traefik default entrypoint timeouts (OPS-10) and Hetzner Object Storage key scoping (OPS-30).
- Actual latency of the worst-15 list: `EXPLAIN (ANALYZE, BUFFERS)` on a seeded large tenant; connection counts under load (`pg_stat_activity`) for OPS-11.
- Whether handlers hold the request tx across outbound calls (OPS-11): trace spans under load.
- Vault storage backend/backups on the prod app host; where the field-encryption key actually lives (OPS-29).
