# Tenant Data Purge — Self-Service UI

**Date:** 2026-05-18
**Status:** Proposal — review pending
**Scope:** Expose the existing `scripts/clear_tenant_data.sh` capability as a tenant-admin self-service feature in the MAAGI UI, gated by a per-tenant feature flag, with strong destructive-action safeguards modelled on industry best practice.

## Revision History

| Date       | Change                                                                                                                                          |
| ---------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| 2026-05-18 | Initial proposal. Recommends Alternative B (async with 24h grace window + cancellation) over Alternative A (synchronous multi-gate). Captures shared security baseline and a 6-phase rollout. |
| 2026-05-18 | Discovered existing platform-admin endpoint `POST /api/v1/tenants/:id/reset` (`ResetTenantData`) that pre-dates this proposal. Added §1.1 documenting its three bugs (RLS silent filter, table-list drift vs. the script, dishonest success message) and §1.2 explaining how the proposed UI relates to the now-fixed endpoint. Updated §7 implementation plan to consume the fixed orchestrator instead of re-implementing it. |

---

## 1. Context

The platform team currently runs `scripts/clear_tenant_data.sh <tenant_id>` directly against production Postgres when an agency needs to wipe transactional data and start fresh (typical use cases: failed initial import, sandbox-to-prod transition, end-of-trial cleanup). The script:

- Wipes ~80 tables across 14 modules in a single FK-safe transaction
- Preserves `tenant.organizations`, `tenant.tenant_settings`, `tenant.lease_numbering_schemes`, all `user_management.*` and `auth.*` (users, roles, sessions, keys remain)
- Supports `--dry-run` (counts only) and a "type tenant name to confirm" prompt
- Auto-detects container runtime, validates UUID format, requires the tenant to exist

**Why expose it in the UI now.** During the KCRA customer onboarding (May 2026) the platform admin ran the script multiple times in production. Each run required SSH to the VPS, container exec, careful UUID copy/paste, and lacked an audit trail beyond shell history. The customer-side ask was repeated enough that self-service is now justified — but the destructive blast radius means we cannot simply wrap the script in an HTTP handler.

This document proposes the two architectural shapes that fit the requirement and recommends one for implementation.

### 1.1 Prior Art — Existing Broken Endpoint

A platform-admin endpoint already exists and pre-dates this proposal:

- **Route**: `POST /api/v1/tenants/:id/reset` — registered on `systemAdminRoutes`
- **Handler**: `internal/modules/tenant/presentation/handlers/tenant_handler.go:389` (`ResetTenantData`)
- **Service**: `internal/modules/tenant/application/services/tenant_service.go:743` (`ResetTenantData`)
- **Frontend**: `frontend/maagi-ui/src/features/tenants/composables/useTenantLifecycleService.ts` (lifecycle modal under platform-admin "Tenants" page)

It accepts `{reason, confirmation}` JSON and validates that `confirmation == tenant.name`. **The customer reported on 2026-05-18 that it "says successful but doesn't clear data".** Investigation found three independent defects, every one of which alone explains the symptom:

#### Bug 1 — RLS silently filters every DELETE to zero rows in production

- Production sets `DB_EXECUTION_ROLE=app_user`. The `app_user` role is NOT a superuser and does NOT have `BYPASSRLS` (confirmed via `pg_roles`).
- All tenant-scoped tables enforce `tenant_isolation FOR ALL USING (tenant_id = app.current_tenant())` with `relforcerowsecurity=t` (RLS forced even for the table owner).
- `RunInBackgroundRLSContext` (`internal/shared/infrastructure/database/tenant_context.go:282`) correctly sets `app.current_tenant_id` on a raw transaction via `set_config(..., true)`, then hands GORM a session whose `ConnPool` is forced to a `SavepointConnPool` via `gormTx.Statement.ConnPool = spPool`.
- That assignment only sticks for the current statement. Subsequent `tx.Exec(query, args...)` calls in the per-table loop can rebuild the statement against the original `s.db` ConnPool — a different physical connection with **no SET LOCAL** applied. `app.current_tenant()` returns NULL, the RLS USING clause becomes `tenant_id = NULL` (FALSE for every row), DELETE returns `RowsAffected = 0`, no error, no rollback.
- The service body `if r.RowsAffected > 0 { result.TablesReset++ }` then silently records zero. The handler unconditionally returns `200 OK "Tenant data reset successfully"` with `tables_reset: 0`.
- Dev hides this: `DB_EXECUTION_ROLE` is empty in dev → `SET ROLE` is skipped → DELETEs run as `maagi_user` (superuser, BYPASSRLS) → bug invisible until prod.

#### Bug 2 — Table-list drift vs. the shell script

Both paths target 118 tables, but they're **different 118 tables**. The script has been validated in prod; the service's list was hand-maintained separately.

**21 tables MISSING from the service that the script wipes** — including the two flagged "critical" by the script's own inline comments:
```
messaging.event_outbox        ← causes pending events to replay after re-import
messaging.event_inbox         ← processed-event idempotency markers reject re-imported events
financial.expenses            financial.vendors           financial.vendor_accounts
financial.budgets             financial.budget_items      financial.expense_categories
financial.bank_accounts       financial.ledger_adjustments
financial.owner_advances      financial.owner_advance_recoupments
financial.recurring_expense_schedules
messaging.messages            messaging.conversation_participants
messaging.announcement_acknowledgments  messaging.schedule_execution_history
ocr.ocr_jobs                  ocr.ocr_cache
reporting.report_executions   tenant.lease_sequence_counters
```

**21 tables WRONGLY DELETED by the service that the script intentionally preserves** (per script lines 543-549: "Intentionally preserved: ... all of `user_management.*` (users, roles, memberships) and `auth.*` (sessions, keys)"):
```
auth.sessions, auth.passkey_sessions, auth.passkey_credentials, auth.api_keys
user_management.activation_codes, magic_links, otp_codes, password_reset_tokens
user_management.permission_cache, onboarding_progress, role_audit_log
user_management.team_invitations, tenant_policy_overrides
audit_management.audit_events            ← never delete audit
documents_management.template_versions, template_variables
health_management.health_metrics, service_health_snapshots, tenant_health_scores
reporting.tenant_usage_analytics
tenant.registrations
```

In a working version of the API (post Bug-1 fix), these would log every user out, invalidate every passkey + API key, and delete the audit trail — much worse than the user expects from "reset data".

#### Bug 3 — Handler reports "successful" regardless of outcome

`tenant_handler.go:432` unconditionally returns `"Tenant data reset successfully"` even when `result.TablesReset == 0`. There is no defensive sanity check ("if zero tables were touched but the tenant has data, fail loud"). Combined with Bug 1, the customer received a green response while the database remained untouched.

#### Status

Fix dispatched in parallel with this proposal update (see task tracker). Once landed, the existing endpoint becomes the orchestration primitive that this proposal's tenant-admin UI consumes (see §1.2 and §7).

### 1.2 How This Proposal Relates to the Existing Endpoint

The existing endpoint and the proposed UI serve **different audiences** with **different safety profiles** — neither replaces the other:

| | Existing endpoint (post-fix) | This proposal |
|----|----|----|
| Audience | Platform admin (cross-tenant scope) | Tenant admin (self-service within own tenant) |
| Trigger | Direct API call (curl, admin console) | UI wizard in `/settings/danger-zone` |
| Authorisation | Platform-admin role | New `tenant:purge_data` permission (default: Agency Administrator only) |
| Feature flag | None — always available to platform admins | Per-tenant `tenant_data_purge_ui_enabled` (default OFF) |
| Re-auth window | None | Required: recent_auth_at < 5min + MFA |
| Confirmation | `confirmation == tenant.name` only | Same + typed re-entry + (Alt B) broadcast email |
| Audit | None (post-fix: add to `audit.tenant_destructive_actions`) | Same audit row, written by the same orchestrator |
| Snapshot | None (post-fix: optional) | Mandatory `pg_dump` to S3 before delete |
| Undo | None | 24h grace window with cancel (Alt B) |
| Underlying orchestrator | Fixed `ResetTenantData` service (raw-SQL, RLS-bypass-safe, script-parity table list) | **Same** — UI shares the orchestrator |

The proposal's implementation plan (§7) explicitly reuses the fixed orchestrator instead of re-implementing it. The proposal also mandates the parity test that would have caught Bug 2 — that test is delivered as part of the existing-endpoint fix and protects both code paths going forward.

---

## 2. Shared Security Baseline

Both alternatives implement these guarantees. They are the **non-negotiable floor** for any self-service destructive-action capability in a multi-tenant SaaS.

### 2.1 Authorisation

- New permission slug: `tenant:purge_data`.
- Granted by default ONLY to the `Agency Administrator` role within a tenant. NEVER to agency-manager, property-manager, finance-manager, owner, vendor, or renter roles.
- Platform administrators inherit it via the existing cross-tenant scope (so the script's current operator can drive the UI on behalf of a customer if needed).
- Wired through the existing RBAC middleware (`internal/modules/user/...`); reuses the standard `RequirePermission` guard pattern.

### 2.2 Feature flag

- New per-tenant flag: `tenant_data_purge_ui_enabled` in `configs/features/feature_flags.json`.
- Default OFF in production; ON in development.
- Flipping the flag does not grant permission — both must be true. This lets us pilot per-customer (e.g. enable for the sandbox tenant first, then for opt-in agencies, finally GA).

### 2.3 Re-authentication

- The destructive call requires a `recent_auth_at` claim < 5 minutes old on the bearer token.
- If older, the API returns 401 + a structured `code: "reauthentication_required"`; the frontend redirects to a re-auth modal (password + MFA if enabled) and replays the call on success.
- Re-uses the existing auth flow; no new tokens or refresh logic.

### 2.4 Bilateral confirmation

- The request body must include `confirmation_text` matching the tenant's `organizations.name` exactly (case-sensitive, trim-tolerant). Backend rejects mismatch with 400 + `code: "confirmation_mismatch"`.
- Mirrors the shell script's `read -p "Type '$TENANT_NAME' to confirm deletion"`.

### 2.5 Append-only audit

- New table `audit.tenant_destructive_actions` in a NEW `audit` schema. The schema is intentionally outside the wipe set so audit rows survive their own subject's purge.
- Columns: `id`, `action_type` (`data_purge`), `tenant_id`, `tenant_name_snapshot`, `initiator_user_id`, `initiator_email_snapshot`, `request_ip`, `user_agent`, `requested_at`, `executed_at`, `outcome` (`pending` | `cancelled` | `completed` | `failed`), `counts_before` JSONB, `counts_after` JSONB, `snapshot_url`, `error_message`, `cancelled_by_user_id`, `cancelled_at`.
- INSERT-only at the application level. No UPDATE/DELETE endpoints. The status fields are mutated via narrowly-scoped repository methods that only allow specific column updates and only on the row's own ID.
- Row-Level Security: tenant admins can SELECT their own tenant's rows; platform admins can SELECT all.

### 2.6 Snapshot before delete

- Before the DELETE transaction begins, take a logical export (`pg_dump --data-only --schema=…` for the tenant's data set, OR a custom SELECT-to-S3 dump) to encrypted S3 storage with 30-day retention.
- The S3 object URL is recorded in the audit row.
- This is the recovery mechanism. The platform team can re-INSERT from this dump if a tenant calls within 30 days to undo.
- Snapshot cost: KCRA-scale tenants are <100 MB. Negligible.

### 2.7 Email broadcast

- When a purge is requested, email every user with `tenant:purge_data` permission for the tenant (i.e. all agency admins) PLUS all platform admins.
- Email content: who initiated, when it executes (Alt B) or that it has just executed (Alt A), cancel link (Alt B), audit row link.
- Reuses the existing `notifications` module + `messaging.message_templates`.

### 2.8 Rate limit

- Max 1 successful purge per tenant per 24 hours, enforced by checking `audit.tenant_destructive_actions` for any row with `outcome='completed'` in the window.
- Returns 429 + `code: "purge_rate_limit"` on violation.
- `dry_run=true` calls do not count toward the limit.

### 2.9 Always-supported dry-run

- Both alternatives expose a `dry_run=true` mode that returns the same count rows the shell script's first SELECT block prints today.
- No state change. No audit row. No email. No rate-limit consumption.
- Used by the UI's "Preview" step.

---

## 3. Alternative A — Synchronous "Type-to-Confirm" Danger Zone *(REJECTED)*

Modelled after GitHub repository deletion and Stripe test-mode reset. The destructive action happens immediately upon a strong confirmation gate.

### 3.1 Shape

- Endpoint: `DELETE /api/v1/tenants/me/data?dry_run={true|false}`
- Body: `{ confirmation_text: "<tenant name>" }`
- Returns: 200 + counts (dry-run) or 200 + completion summary + audit ID (real run) or 504 on timeout (rolled back).
- Backend service: `internal/modules/tenant/application/services/data_purge_service.go`, owns the orchestration in Go, mirrors the script's FK-safe order, single transaction with `SET LOCAL statement_timeout = '5min'`.
- Frontend: `/settings/danger-zone` route, 3-step wizard (Preview → Confirm → Execute), 30-second progress spinner.

### 3.2 Why rejected

- **No undo window.** A click-by-mistake is unrecoverable except via the S3 snapshot restore — which is a manual platform-team process and inherently slower than self-service cancellation.
- **HTTP timeout risk grows with tenant size.** KCRA's ~74k rent_payments + ~321 engagements completes well under 5 min, but a 50× larger tenant (or a tenant with many invoice line items) could exceed the statement timeout. The transaction would roll back cleanly, but the failure UX is worse than the proactive deferral in Alt B.
- **No notification window for other tenant admins.** Other agency admins find out only after the data is gone. In Alt B, they get 24h to intervene.
- **The "I want it immediate" use case has a perfectly good escape hatch already** — the platform team can still run the shell script on behalf of customers who genuinely need a sub-24h purge (rare; primarily sandbox tenants).

### 3.3 When to revisit

If we end up with tenants where the 24h grace is unacceptable AND those tenants are not satisfied by the platform-admin shell-script escape hatch, we can add a flag `purge_grace_seconds` on the tenant settings and let those specific tenants run the Alt-A flow. This is a small extension of Alt B, not a different architecture.

---

## 4. Alternative B — Async Job with Grace Period & Cancellation *(RECOMMENDED)*

Modelled after AWS account closure (90-day grace), GitHub user deletion (14-day cooldown), Google Workspace tenant deletion (20-day reversible), and Stripe production-key rotation. Destructive intent is captured first; execution is deferred and cancellable.

### 4.1 Shape

- **Submit**: `POST /api/v1/tenants/me/data-purge-jobs`
  - Body: `{ confirmation_text: "<tenant name>", scheduled_for: <optional ISO ts within [now+1h, now+7d]> }`
  - Default `scheduled_for` is `NOW() + 24h`.
  - Synchronously: validates, takes the snapshot, inserts the audit row with `outcome='pending'`, inserts the job row, sends the broadcast email.
  - Returns 202 + `{ job_id, scheduled_at, snapshot_url, audit_id, countdown_seconds }`.
- **Inspect**: `GET /api/v1/tenants/me/data-purge-jobs/{id}` — returns the current state machine snapshot (`pending` | `executing` | `completed` | `cancelled` | `failed`), counts (before + after if completed), audit ID, snapshot URL, time until execution.
- **List recent**: `GET /api/v1/tenants/me/data-purge-jobs` — last 10 jobs for this tenant (audit trail visible to all tenant admins).
- **Cancel**: `DELETE /api/v1/tenants/me/data-purge-jobs/{id}` — allowed only while `outcome='pending'`. Marks the audit row `cancelled` with `cancelled_by_user_id` + `cancelled_at`. Returns 204.

### 4.2 Worker

- A cron-fired worker (already in `internal/infrastructure/scheduler/`) polls every 60s for jobs with `outcome='pending'` AND `scheduled_at <= NOW()`.
- For each job: re-verify the audit row is still `pending` (race guard), transition to `executing`, run the orchestration in the same transaction shape as Alt A, transition to `completed` (or `failed` with error_message), email completion notice.
- Idempotent: a worker restart mid-execution either rolls back (transaction in progress) or finds the job already `completed` (transaction committed before crash; state moved before email — email is at-most-once via outbox).
- Run time during off-peak: optionally honour a `preferred_run_hour_utc` on tenant settings so wipes don't land during business hours. Default: run as soon as `scheduled_at` elapses.

### 4.3 Frontend

- Route: `/settings/danger-zone` (hidden when feature flag off OR permission missing).
- If a `pending` job exists: a banner card with the tenant name, the scheduled execution time, a real-time countdown, and a prominent **Cancel** button.
- If no pending job: the 3-step wizard from Alt A, but the final button reads **"Schedule deletion (cancellable for 24h)"** and the wizard explains the grace window.
- After execution: completion screen with counts table, snapshot S3 URL, audit row link.
- Audit history table at the bottom — last 10 purge attempts for transparency.

### 4.4 Reminder emails

- T-12h and T-1h reminders to all tenant admins. Reminder includes one-click cancel link.

### 4.5 State machine

```
                ┌──────────┐    DELETE /jobs/{id}     ┌───────────┐
   POST /jobs──▶│ pending  │─────────────────────────▶│ cancelled │  (terminal)
                └────┬─────┘                          └───────────┘
                     │ worker picks up
                     │ when scheduled_at <= NOW()
                     ▼
                ┌──────────┐   transaction commits   ┌───────────┐
                │executing │────────────────────────▶│ completed │  (terminal)
                └────┬─────┘                         └───────────┘
                     │ tx rolled back / panic
                     ▼
                ┌──────────┐
                │  failed  │  (terminal — manual platform-admin retry)
                └──────────┘
```

### 4.6 Pros

- **Recoverable from human error during the grace window** — the largest single argument. Click-by-mistake → cancel button → no data lost.
- All tenant admins get a chance to intervene (broadcast + reminder emails) BEFORE data is gone.
- Worker runs off the HTTP request path → timeout-immune regardless of tenant size.
- Production audit: customers and regulators can prove "we gave you 24h to cancel".
- Worker can be scheduled in off-peak hours for large tenants (avoids resource contention with regular traffic on the 4 vCPU / 8 GB VPS).

### 4.7 Cons

- More moving parts: worker, scheduler, state machine, cancellation race guards.
- Latency: "I really want to reset our sandbox NOW" requires the 24h wait. Mitigated by the platform-admin escape hatch (shell script remains available) and the optional per-tenant `purge_grace_seconds` override (deferred to a later phase).
- Risk that the initiator forgets and is surprised in 24h. Mitigated by prominent in-app countdown banner on every page + reminder emails.

---

## 5. Comparison

| Dimension              | Alt A (Synchronous)                | Alt B (Async + Grace)              |
| ---------------------- | ---------------------------------- | ---------------------------------- |
| Undo window            | None (snapshot restore only)       | 24h cancellable from UI            |
| Other-admin awareness  | After the fact                     | Before execution + reminders       |
| HTTP timeout exposure  | Yes (statement_timeout 5min)       | No (worker, async)                 |
| Latency to effect      | Seconds                            | 24h (configurable)                 |
| Implementation surface | 1 endpoint, 1 service              | 4 endpoints, 1 service, 1 worker   |
| State machine          | None                               | 5 states (see §4.5)                |
| Race conditions        | None                               | Cancel-vs-execute (guarded)        |
| Customer trust model   | "We trust the click"               | "We give you a chance to retract"  |
| Industry analogue      | GitHub repo delete                 | AWS account close, GH user delete  |
| Best for tenant size   | Small (KCRA-scale)                 | Any                                |

---

## 6. Recommendation

**Adopt Alternative B.** The 24h grace window's cost (~6 hours of additional backend work for the worker + state machine vs. Alt A) is dwarfed by the operational benefit of being able to cancel an erroneous purge before it lands. The platform-admin shell script remains the escape hatch for sub-24h needs, and a future `purge_grace_seconds` tenant setting can expose that immediacy to specific tenants if needed.

---

## 7. Implementation Plan

Six phases. Each phase ends in a green test gate + a working slice deployable behind the feature flag.

### Phase 1 — Audit infrastructure + permission (foundation, no UI yet)

- New migration: `audit` schema + `tenant_destructive_actions` table + RLS policies. **Note**: there is an existing `audit_management` schema (with `audit_events`). Use a NEW `audit` schema (or extend `audit_management` if the team prefers consolidating) — the key invariant is that this table sits OUTSIDE the purge wipe set so destructive-action records survive their own subject. Confirm with the team before adding a new schema vs. reusing the existing one.
- New permission slug: `tenant:purge_data` added to the role-template YAML; backfilled to `Agency Administrator` for existing tenants via `RoleTemplateService.ProvisionRoles` (see memory: `feedback_yaml_driven_role_backfill`).
- New feature flag: `tenant_data_purge_ui_enabled` (default OFF).
- New `audit` module skeleton: domain, repository (INSERT + narrowly-scoped UPDATE), no HTTP handler yet.
- The existing platform-admin endpoint (§1.1) gets retrofitted to write an audit row of the SAME shape — so this proposal's tenant-admin UI and the existing platform-admin endpoint produce identical audit trails. One table, two writers.
- Tests: RLS isolation, permission gating, append-only enforcement.

### Phase 2 — Purge orchestration service (reuse the fixed `ResetTenantData`)

- **Do NOT re-implement.** The existing `internal/modules/tenant/application/services/tenant_service.go:ResetTenantData` was overhauled in the same sprint as this proposal (see §1.1) to fix the RLS-silent-filter bug, port the script's exact 118-table list verbatim, and ship a parity test. That overhauled orchestrator is the single source of truth.
- Extract two NEW thin methods alongside `ResetTenantData` so this proposal's UI doesn't need to duplicate orchestration:
  - `CountForTenant(ctx, tenantID) (map[string]int64, error)` — runs the same `SELECT COUNT(*)` block the script's first SQL block emits. Used by the UI's "Preview" step and by the dry-run mode. Already implicit in the fixed implementation; just needs to be exposed.
  - `ResetTenantDataWithSnapshot(ctx, tenantID, initiatorUserID, reason) (*TenantResetResult, error)` — wraps `ResetTenantData` with the pre-delete `pg_dump` to S3 step + writes an `audit.tenant_destructive_actions` row. The existing `ResetTenantData` is unchanged; the new wrapper is what Phase 3's job-execution worker calls.
- Snapshot helper: `SnapshotTenantToS3(ctx, tenantID) (s3URL, error)` — reuse the existing S3 storage abstraction from the file-storage module. New file `internal/modules/tenant/infrastructure/snapshot/pg_dump_snapshot.go`. Spawns `pg_dump --data-only` (or runs a SELECT-to-COPY-out pipeline) scoped to the tenant's rows; uploads encrypted to S3 with 30-day lifecycle.
- Add an end-to-end integration test exercising `ResetTenantDataWithSnapshot` against a fixture tenant, asserting (a) snapshot exists at the returned URL, (b) all wipe-set tables empty, (c) preserved tables untouched, (d) audit row present with `outcome='completed'`.

### Phase 3 — Job model + HTTP API + state machine

- New table `tenant.data_purge_jobs` with columns mirroring §4.1.
- Domain entity `DataPurgeJob` with state-transition guards (`Cancel()`, `Start()`, `Complete()`, `Fail()`).
- Four handlers: POST, GET (single), GET (list), DELETE — following the standard handler template from `CLAUDE-API-GUIDELINES.md`, using `SendErrorResponseWithCode` for all error paths with stable codes (`confirmation_mismatch`, `reauthentication_required`, `purge_rate_limit`, `purge_already_pending`, `purge_not_cancellable`).
- Backend i18n: NOT applicable — error codes only, per `feedback_backend_error_codes_not_i18n`.
- Audit row written synchronously on POST.

### Phase 4 — Worker + email notifications

- Worker registered in the existing scheduler module, polls every 60s.
- Cancellation race guard: `SELECT … FOR UPDATE` on the job + audit row, re-verify `outcome='pending'` before transitioning.
- Email templates (EN + FR) for: scheduled, T-12h reminder, T-1h reminder, completed, cancelled, failed. Live in `messaging.message_templates`, sent via the existing notifications module.
- Outbox-backed email send (already standard pattern in this codebase) ensures at-most-once delivery across worker restarts.
- Integration test: schedule a job with `scheduled_at = NOW() + 5s`, fast-forward (or `WHERE scheduled_at <= NOW() + interval '10s'` for the test), assert worker picks it up and completes.

### Phase 5 — Frontend Danger Zone UI

- New route `/settings/danger-zone` in `frontend/maagi-ui`, registered with both the feature flag and `tenant:purge_data` permission guard (use existing `PermissionGuard` component).
- Pinia store `useDataPurgeStore` wrapping the four endpoints.
- Three components:
  - `DataPurgeScheduleWizard.vue` — 3-step wizard (Preview → Confirm → Schedule).
  - `DataPurgePendingBanner.vue` — countdown + cancel, rendered globally when a `pending` job exists for the current tenant.
  - `DataPurgeHistoryTable.vue` — last 10 jobs.
- i18n keys in `src/locales/enhanced/{en,fr}/dangerZone.json` (new namespace).
- Playwright E2E: schedule → see banner countdown → cancel → banner disappears. And: schedule → wait → see completion screen.

### Phase 6 — Rollout

1. Enable feature flag on the dev tenant only. Run end-to-end through dev console.
2. Enable on KCRA sandbox tenant. Customer team validates.
3. Enable on KCRA production tenant. Platform team observes the first self-service purge.
4. Document in customer help centre (link to a "How to reset your test data" page).
5. GA: flip default to ON for new tenants signing up. Existing tenants opt-in via support request OR the platform team flips them in bulk.

---

## 8. Open Questions

1. **Snapshot retention.** 30 days is a guess. Compliance-relevant for some agencies — confirm with legal that 30 days does not breach data-residency policies for any planned market.
2. **Snapshot location.** Use the same S3 bucket as the file-storage module, or a separate bucket with stricter ACL (e.g. only platform-admin-readable)? Stricter is safer; cheaper bucket is operationally simpler.
3. **Granular purge.** Do we want a v2 that lets the admin purge only specific modules (e.g. "wipe rental payments but keep properties")? Out of scope for v1; capture as a follow-up.
4. **Per-tenant grace override.** Implement `purge_grace_seconds` in v1 (default 86400, settable to 0 for sandbox tenants), or defer until a customer asks? Recommend defer — KISS.
5. **What happens to in-flight imports?** If an import job is `running` for the tenant when the wipe executes, the FK chain will fail with `current transaction is aborted`. Should the worker refuse to run when an import is in flight? Recommend YES — refuse + reschedule for 1h later.
6. **What happens to file-storage objects?** The wipe deletes `files.files` rows but does NOT delete the underlying S3 objects. Add a follow-up sweep job, or accept orphaned blobs? Recommend a follow-up phase 7.

---

## 9. Related

- Current shell script: `scripts/clear_tenant_data.sh`
- Existing feature-flag infrastructure: `configs/features/feature_flags.json`
- Existing RBAC: `internal/modules/user/...`, `RequirePermission` middleware
- Existing scheduler: `internal/modules/financial/infrastructure/scheduler/` (template for new worker)
- Existing notifications: `internal/modules/notifications/...`, `messaging.message_templates`
- Audit-trail prior art: none yet — `audit` schema is new with this proposal
- Permission conventions: lowercase `module:action` slugs (see `feedback_slug_vs_permission_authz`)
- Error code conventions: lowercase_snake_case via `SendErrorResponseWithCode` (see `feedback_backend_error_codes_not_i18n`)
