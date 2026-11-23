# RLS Expansion Plan — Closing the 101-Table Gap

Last updated: 2026-03-18

## Context

Phase 8 established the role architecture (`app_user`, `app_readonly`, `maagi_app` NOINHERIT).
The initial RLS migration (20260201) covered 35 tables with FORCE + policy.
101 tables with `tenant_id` still have **no RLS**. This plan closes that gap.

## Architecture Decisions

### Policy Pattern

All new policies use the `app.current_tenant()` helper (Phase 8.4):

```sql
ALTER TABLE schema.table ENABLE ROW LEVEL SECURITY;
ALTER TABLE schema.table FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON schema.table
    FOR ALL USING (tenant_id = app.current_tenant());
```

### FORCE ROW LEVEL SECURITY

All tables get FORCE. This also fixes the 11 existing tables that have RLS + policy but no FORCE.

### FK-Only Tables (No tenant_id)

Tables with no `tenant_id` column rely on FK joins for isolation. Two strategies:

1. **Short-term**: Add `tenant_id` column + RLS where the table is queried directly
2. **Defer**: Tables only accessed through parent JOINs stay FK-protected for now

### Event Bus Tables (messaging.event_inbox/outbox)

These are cross-tenant by design and accessed via SuperDB. **No RLS** — leave as-is.

### Auth Pre-Login Tables

Tables like `magic_links`, `otp_codes`, `password_reset_tokens`, `user_sessions` are accessed via SuperDB before authentication. Adding RLS won't break them (SuperDB bypasses RLS), but provides defense-in-depth if any authenticated endpoint queries them.

---

## Implementation Phases

### Wave 1: P0 — Sensitive Financial & Document Data (Migration 20260318000001)

**Risk**: Low (additive — only adds policies, no schema changes)
**Tables**: 22

| Schema | Table | Has tenant_id | Action |
|--------|-------|:---:|--------|
| owner | owner_statements | Yes | ENABLE + FORCE + policy |
| owner | owner_rental_incomes | Yes | ENABLE + FORCE + policy |
| owner | owner_adjustments | Yes | ENABLE + FORCE + policy |
| owner | payment_schedules | Yes | ENABLE + FORCE + policy |
| owner | management_agreements | Yes | ENABLE + FORCE + policy |
| owner | agreement_amendments | Yes | ENABLE + FORCE + policy |
| owner | agreement_templates | Yes | ENABLE + FORCE + policy |
| owner | agreement_notifications | Yes | ENABLE + FORCE + policy |
| owner | agreement_metrics | Yes | ENABLE + FORCE + policy |
| owner | tenant_payment_status | Yes | ENABLE + FORCE + policy |
| owner | legal_documents | Yes | ENABLE + FORCE + policy |
| owner | owner_messages | Yes | ENABLE + FORCE + policy |
| owner | owner_activities | Yes | ENABLE + FORCE + policy |
| owner | owner_group_members | Yes | ENABLE + FORCE + policy |
| owner | encryption_audit | Yes | ENABLE + FORCE + policy |
| financial | commissions | Yes | ENABLE + FORCE + policy |
| financial | recurring_invoice_schedules | Yes | ENABLE + FORCE + policy |
| financial | invoice_html_templates | Yes | ENABLE + FORCE + policy |
| financial | revenues | Yes | ENABLE + FORCE + policy |
| documents_management | documents | Yes | ENABLE + FORCE + policy |
| documents_management | templates | Yes | ENABLE + FORCE + policy |
| notifications | notifications | Yes | ENABLE + FORCE + policy |

### Wave 2: P1 — Business Data & Messaging (Migration 20260318000002)

**Tables**: 25

| Schema | Table | Has tenant_id | Action |
|--------|-------|:---:|--------|
| rental | tenant_profiles | Yes | ENABLE + FORCE + policy |
| rental | renter_activations | Yes | ENABLE + FORCE + policy |
| rental | renter_activation_attempts | Yes | ENABLE + FORCE + policy |
| rental | renter_activation_notifications | Yes | ENABLE + FORCE + policy |
| rental | bulk_import_jobs | Yes | ENABLE + FORCE + policy |
| rental | bulk_import_records | Yes | ENABLE + FORCE + policy |
| rental | bulk_import_validation_reports | Yes | ENABLE + FORCE + policy |
| rental | lease_parties | Yes | ENABLE + FORCE + policy |
| rental | prospect_lifecycle_events | Yes | ENABLE + FORCE + policy |
| rental | vetting_workflows | Yes | ENABLE + FORCE + policy |
| messaging | announcements | Yes | ENABLE + FORCE + policy |
| messaging | announcement_acknowledgments | Yes | ENABLE + FORCE + policy |
| messaging | conversations | Yes | ENABLE + FORCE + policy |
| messaging | messages | Yes | ENABLE + FORCE + policy |
| messaging | conversation_participants | Yes | ENABLE + FORCE + policy |
| messaging | message_templates | Yes | ENABLE + FORCE + policy |
| messaging | schedule_definitions | Yes | ENABLE + FORCE + policy |
| messaging | tenant_schedules | Yes | ENABLE + FORCE + policy |
| messaging | schedule_execution_history | Yes | ENABLE + FORCE + policy |
| documents_management | template_versions | Yes | ENABLE + FORCE + policy |
| documents_management | template_variables | Yes | ENABLE + FORCE + policy |
| documents_management | document_sequences | Yes | ENABLE + FORCE + policy |
| user_management | departments | Yes | ENABLE + FORCE + policy |
| user_management | team_invitations | Yes | ENABLE + FORCE + policy |
| user_management | role_audit_log | Yes | ENABLE + FORCE + policy |

### Wave 3: P2 — Auth, Tax, Health, Reporting & Remaining (Migration 20260318000003)

**Tables**: 25

| Schema | Table | Has tenant_id | Action |
|--------|-------|:---:|--------|
| user_management | activation_codes | Yes | ENABLE + FORCE + policy |
| user_management | magic_links | Yes | ENABLE + FORCE + policy |
| user_management | onboarding_progress | Yes | ENABLE + FORCE + policy |
| user_management | otp_codes | Yes | ENABLE + FORCE + policy |
| user_management | password_reset_tokens | Yes | ENABLE + FORCE + policy |
| user_management | role_hierarchy | Yes | ENABLE + FORCE + policy |
| user_management | tenant_policy_overrides | Yes | ENABLE + FORCE + policy |
| user_management | user_sessions | Yes | ENABLE + FORCE + policy |
| auth | api_keys | Yes | ENABLE + FORCE + policy |
| auth | passkey_credentials | Yes | ENABLE + FORCE + policy |
| auth | passkey_sessions | Yes | ENABLE + FORCE + policy |
| tax | tax_accounts | Yes | ENABLE + FORCE + policy |
| tax | tax_account_management_periods | Yes | ENABLE + FORCE + policy |
| property | property_code_audit | Yes | ENABLE + FORCE + policy |
| tenant | registrations | Yes | ENABLE + FORCE + policy |
| health_management | health_metrics | Yes | ENABLE + FORCE + policy |
| health_management | service_health_snapshots | Yes | ENABLE + FORCE + policy |
| health_management | tenant_health_scores | Yes | ENABLE + FORCE + policy |
| reporting | platform_analytics_snapshots | Yes | ENABLE + FORCE + policy |
| reporting | tenant_usage_analytics | Yes | ENABLE + FORCE + policy |
| audit_management | authorization_decisions | Yes | ENABLE + FORCE + policy |

### Wave 4: Fix Missing FORCE on Existing Tables (Migration 20260318000004)

These 11 tables already have RLS + policy but are missing `FORCE ROW LEVEL SECURITY`:

| Schema | Table |
|--------|-------|
| rental | lease_amendments |
| rental | lease_transfers |
| rental | lease_party_events |
| financial | agency_accounts |
| documents_management | brand_settings |
| documents_management | document_automation_settings |
| engagement | engagements |
| sales | listings |
| sales | offers |
| sales | viewings |
| sales | transactions |

Also migrates existing inline `NULLIF(current_setting(...))` policies to `app.current_tenant()` on the remaining ~30 tables not covered by Phase 8.4.2.

### Wave 5 (Future): Add tenant_id to FK-Only Tables

**Not in this PR.** Tracked here for completeness.

These ~20 tables have no `tenant_id` column. They rely on FK joins to parent tables:

- `owner.property_owners`, `owner.owner_documents`, `owner.owner_financial_accounts`,
  `owner.owner_payments`, `owner.owner_expenses`, `owner.revenue_sharing_rules`,
  `owner.owner_communications`
- `property.property_documents`, `property.property_images`
- `rental.rent_payments`, `rental.lease_renewals`
- `financial.invoice_items`, `financial.budget_items`
- `tax.*` chain tables (declarations, payments, schedules, installments, documents, reminders, exemptions, assessments, legal_proceedings)

**Each requires**:
1. Add `tenant_id UUID` column
2. Backfill from parent table
3. Add NOT NULL constraint
4. Enable RLS + FORCE + policy
5. Update GORM model to include TenantID

This is a separate migration per schema to limit blast radius.

---

## Background Code Path Prerequisites

Before Waves 1-3 can be deployed, the 14 background code paths identified in the
[rls-table-inventory.md](dynamic-credentials/rls-table-inventory.md) must be updated.

**Already done** (Phase 8.1.4a):
- Messaging scheduler (2 jobs) — `RunInSystemContext`
- Financial scheduler (2 jobs) — `RunInSystemContext`
- Schedule executor (3 functions) — `RunInSystemContext`

**Still needed** (10 paths, but 6 are dead code):
- Rental reminder scheduler (4 functions) — dead code, not bootstrapped
- Tax reminder scheduler (3 functions) — dead code, not bootstrapped
- Tax/doc action handlers (2 functions) — dead code, not bootstrapped

**Net result**: All active background code paths already updated. Waves 1-3 are safe to deploy.

---

## Testing Strategy

### Pre-deploy (per wave)

1. Apply migration to local dev database
2. `make test` — all unit tests pass
3. `make test-integration` — all integration tests pass
4. Manual: login as each UI profile, navigate key pages
5. Check logs for `permission denied` errors

### Post-deploy verification

```sql
-- Count tables with RLS enabled
SELECT COUNT(*) FROM pg_tables t
JOIN pg_class c ON c.relname = t.tablename
WHERE t.schemaname NOT IN ('pg_catalog', 'information_schema', 'public', 'app')
AND c.relrowsecurity = true;

-- Should be ~155 (all tables with tenant_id)

-- Count tables with FORCE
SELECT COUNT(*) FROM pg_tables t
JOIN pg_class c ON c.relname = t.tablename
WHERE t.schemaname NOT IN ('pg_catalog', 'information_schema', 'public', 'app')
AND c.relforcerowsecurity = true;

-- Should match the RLS count
```

### Rollback

Each migration has `-- +goose Down` that drops policies and disables RLS.
Rollback order: Wave 4 -> Wave 3 -> Wave 2 -> Wave 1.

---

## Post-Completion State

| Metric | Before | After Waves 1-4 | After Wave 5 |
|--------|--------|-----------------|--------------|
| Tables with RLS + FORCE + policy | 35 | ~107 | ~127 |
| Tables with tenant_id but no RLS | ~101 | ~29 (FK-only) | 0 |
| Tables missing FORCE | 19 | 0 | 0 |
| Event bus tables (intentionally no RLS) | 2 | 2 | 2 |
| Global catalogs (no tenant_id, no RLS needed) | ~17 | ~17 | ~17 |

---

## Schedule

| Wave | Scope | Tables | Risk | Estimate |
|------|-------|:------:|------|----------|
| 1 | P0: Owner financial + docs + notifications | 22 | Low | Now |
| 2 | P1: Rental + messaging + user_management | 25 | Low | Same PR |
| 3 | P2: Auth + tax + health + reporting | 21 | Low | Same PR |
| 4 | Fix FORCE + migrate policies | 11 + ~30 | Low | Same PR |
| 5 | Add tenant_id to FK-only tables | ~20 | Medium | Future PR |
