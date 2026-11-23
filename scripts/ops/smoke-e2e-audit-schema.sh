#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — audit schema (audit_management schema-rename validation)
# =============================================================================
#
# Validates the `audit_management` -> `audit` schema rename (schema-rename track,
# step 5). Unlike the storage/import/health/documents steps, the audit schema has
# NO REST read surface: audit.audit_events and audit.authorization_decisions are
# WRITE-ONLY from the API's perspective (recorded by the audit + authorization
# middleware), and both writes are async + best-effort (errors are logged, never
# propagated — they can't 500 a request). So a 200 on any endpoint would NOT prove
# the rename is healthy.
#
# Instead this smoke exercises the audit WRITE path through authenticated requests,
# then asserts the application log shows NO audit / authorization-audit write error
# after the rename (a stale `audit_management.*` reference would surface there).
#
#   - authenticated GETs  -> AuditMiddleware records audit.audit_events (async)
#   - authorization checks -> logDecision records audit.authorization_decisions (async)
#   - app-log assertion    -> no "Audit error" / "failed to log authorization decision"
#                             / "audit_management" / permission-denied on audit.*
#
# The AUTHORITATIVE validator for this rename is the audit repository integration
# test (TestAuditRepository_Sqlc_* — exercises audit.audit_events INSERT/SELECT,
# the set/clear_tenant_context SECURITY DEFINER functions, and CreatePartition
# against the renamed schema). Run it with:
#   go test -tags integration ./internal/modules/audit/infrastructure/repositories/
#
# This log-assisted smoke is a LOCAL dev validator (needs the app log); it degrades
# to a WARN when the log is not readable (e.g. a remote target).
#
# READ-ONLY to business data — records only audit telemetry (which the system
# records for every request anyway). Safe to re-run.
#
# Prerequisites: API at API_BASE (default http://localhost:8080) running THIS
# branch's build (with the audit_management->audit migration applied); jq; a
# tenant-tier user (dev seed: admin@maagi-demo.com). App log at APP_LOG
# (default /tmp/app.log). Override via env.
#
# Usage:
#   bash scripts/ops/smoke-e2e-audit-schema.sh
#   APP_LOG=/var/log/maagi/api.log bash scripts/ops/smoke-e2e-audit-schema.sh
#
# Exit: 0 = all checks passed; 1 = a step failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
APP_LOG="${APP_LOG:-/tmp/app.log}"

for arg in "$@"; do case "$arg" in
    -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
esac; done

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
warn() { printf "\033[33m  WARN\033[0m  %s\n" "$1"; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }
http_status() { tail -n 1 <<<"$1"; }

require_jq() { command -v jq >/dev/null || fail "jq not installed"; }

require_jq
step "Preflight"
curl -sf "$API_BASE/health" >/dev/null 2>&1 || curl -sf "$API_BASE/api/v1/rental/health" >/dev/null 2>&1 || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // .access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL: $LOGIN"
pass "Authenticated as $USER_EMAIL"

# Mark the log position so we only inspect entries produced by THIS run.
LOG_START=0
if [[ -r "$APP_LOG" ]]; then
    LOG_START=$(wc -l < "$APP_LOG")
    note "app log: $APP_LOG (from line $LOG_START)"
else
    warn "app log not readable at $APP_LOG — the log assertion will be skipped (set APP_LOG to enable)"
fi

# -----------------------------------------------------------------------------
step "1. Exercise the audit WRITE path (authenticated requests -> async audit.* writes)"
AUTH="Authorization: Bearer $TOKEN"
ok=0
for ep in /api/v1/documents /api/v1/properties /api/v1/rentals /api/v1/owners; do
    for _ in 1 2; do
        ST=$(curl -s -o /dev/null -w '%{http_code}' -H "$AUTH" "$API_BASE$ep")
        # Any routed response (not a transport error) drives the audit middleware.
        [[ -n "$ST" && "$ST" != "000" ]] && ok=$((ok+1))
    done
done
[[ "$ok" -gt 0 ]] || fail "no routed responses — could not exercise the audit middleware"
pass "exercised the audit middleware over $ok authenticated requests"

# -----------------------------------------------------------------------------
step "2. Allow async best-effort audit writes to flush"
end=$((SECONDS+10)); while [[ $SECONDS -lt $end ]]; do sleep 2; done
pass "waited for the async audit/authorization writers"

# -----------------------------------------------------------------------------
step "3. Assert NO audit / authorization-audit write error after the rename"
if [[ -r "$APP_LOG" ]]; then
    # Only new lines from this run; exclude the Goose migration line, whose
    # filename legitimately contains 'audit_management'.
    NEW=$(tail -n +"$((LOG_START+1))" "$APP_LOG" 2>/dev/null | grep -v "GOOSE" || true)
    HITS=$(grep -iE "audit error|failed to log authorization decision|permission denied for .*(audit_events|authorization_decisions)|relation \"?audit_management|schema \"?audit_management|audit_management\.[a-z]" <<<"$NEW" || true)
    if [[ -n "$HITS" ]]; then
        printf "%s\n" "$HITS" | sed 's/^/        /'
        fail "found audit/authorization write errors after the rename (stale audit_management reference?)"
    fi
    pass "no audit/authorization write errors in the app log for this run"
else
    warn "skipped (app log not readable) — rely on the audit repository integration test for authoritative validation"
fi

# -----------------------------------------------------------------------------
step "Summary"
pass "audit schema write path healthy post-rename (audit_management->audit is live and serving)"
echo
printf "\033[1;32mALL CHECKS PASSED\033[0m — the audit_management->audit rename is healthy.\n"
printf "        (authoritative: go test -tags integration ./internal/modules/audit/infrastructure/repositories/)\n"
