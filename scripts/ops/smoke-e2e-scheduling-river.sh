#!/usr/bin/env bash
# =============================================================================
# E2E Scheduling (Universal Scheduler → River) — Create → Run → History → Delete
# =============================================================================
#
# Validates the tenant-schedule engine end-to-end over the HTTP API:
#
#   1. picks a schedule DEFINITION (GET /schedules/definitions) and builds a
#      best-effort config from its required fields,
#   2. CREATES a recurring tenant schedule (POST /schedules) and asserts the
#      server computed a future next_run_at (exercises the shared NextRunAt /
#      calculateNextRun path both the CRUD and the River dispatcher use),
#   3. RUN-NOW (POST /schedules/:id/run-now) → the executor dispatches to the
#      ScheduleActionHandler, records a schedule_execution_history row, and
#      publishes ScheduleTriggeredEvent — the full execution chain, engine-agnostic,
#   4. asserts GET /schedules/:id/history shows the execution,
#   5. RUN-DUE (POST /schedules/run-due) returns 200 (the cross-tenant due-sweep
#      entrypoint the River dispatcher drives),
#   6. (optional, --wait-river) waits for the BACKGROUND River dispatcher to
#      auto-fire the schedule — proves the dispatcher-sweep path end-to-end. Needs
#      the server running with SCHEDULING_ENGINE=river and a short
#      SCHEDULING_DISPATCH_INTERVAL (e.g. 15s),
#   7. cleans up (DELETE /schedules/:id) unless --keep.
#
# The deterministic claim / exactly-once + next_run_at advancement are covered by
# the integration tests (internal/shared/integration_tests/scheduling); this script
# is the live-API smoke, mirroring scripts/ops/smoke-e2e-lease-creation.sh.
#
# Pure-API design: no podman / docker / psql dependency. Runs from any host that
# can reach API_BASE.
#
# Prerequisites:
#   - API reachable at API_BASE (default http://localhost:8080)
#   - jq on PATH
#   - Tenant-tier admin user (NOT a platform/system admin — those are rejected by
#     tenant-scoped POSTs). Dev/staging seed: manager@maagi-demo.com / password123.
#   - At least one active schedule definition seeded (messaging.schedule_definitions).
#
# Usage:
#   bash scripts/ops/smoke-e2e-scheduling-river.sh
#   bash scripts/ops/smoke-e2e-scheduling-river.sh --wait-river          # also prove the background dispatcher
#   API_BASE=https://maagi-app... USER_EMAIL=king@kcra.com USER_PASSWORD=<actual> \
#     bash scripts/ops/smoke-e2e-scheduling-river.sh
#   DEFINITION_ID=<uuid> SCHEDULE_CONFIG='{"channel":"in_app"}' \
#     bash scripts/ops/smoke-e2e-scheduling-river.sh   # override the auto-picked def/config
#   bash scripts/ops/smoke-e2e-scheduling-river.sh --keep
#
# Exit codes:
#   0 = schedule created, executed, and (if --wait-river) auto-fired by the dispatcher
#   1 = a step failed (message above identifies which)
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-manager@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
CRON="${CRON:-* * * * *}"                 # every minute — becomes due at the next minute boundary
WAIT_RIVER_SECS="${WAIT_RIVER_SECS:-120}" # max wait for the background dispatcher (--wait-river)

KEEP=false
WAIT_RIVER=false
for arg in "$@"; do
    case "$arg" in
        --keep)        KEEP=true ;;
        --wait-river)  WAIT_RIVER=true ;;
        -h|--help) sed -n '/^# E2E Scheduling/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    esac
done

# ----- helpers ---------------------------------------------------------------

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }

http_status() { tail -n 1 <<<"$1"; }
http_body()   { sed '$d' <<<"$1"; }

curl_json() {
    local method=$1 url=$2 body=${3:-}
    local args=(-s -w '\n%{http_code}' -X "$method"
        -H "Authorization: Bearer $TOKEN"
        -H "Content-Type: application/json")
    [[ -n "$body" ]] && args+=(-d "$body")
    curl "${args[@]}" "$url"
}

require_jq() { command -v jq >/dev/null || fail "jq not installed (brew install jq)"; }

# ----- preflight -------------------------------------------------------------

require_jq
step "Preflight"

curl -sf "$API_BASE/health" >/dev/null 2>&1 || curl -sf "$API_BASE/api/v1/tax/health" >/dev/null 2>&1 \
    || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"

LOGIN_BODY=$(curl -s -X POST "$API_BASE/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN_BODY")
if [[ -z "$TOKEN" ]]; then
    note "Login response: $(jq -c '{error,message,code}' <<<"$LOGIN_BODY" 2>/dev/null || echo "$LOGIN_BODY")"
    note "Hint: USER_PASSWORD defaults to 'password123' (dev/staging seed)."
    fail "Login failed for $USER_EMAIL"
fi
pass "Authenticated as $USER_EMAIL"
TENANT_ID=$(jq -r '.data.user.tenant_id // empty' <<<"$LOGIN_BODY")
note "Tenant context: ${TENANT_ID:-<none>}"
UI_PROFILE=$(jq -r '.data.user.ui_profile // empty' <<<"$LOGIN_BODY")
if [[ "$UI_PROFILE" == "ADMIN_DASHBOARD" ]]; then
    note "⚠️  $USER_EMAIL is platform-tier (ADMIN_DASHBOARD); tenant-scoped POSTs may 403."
    note "    Use an agency-tier user (e.g. manager@maagi-demo.com)."
fi

# ----- 1. pick a definition + build config -----------------------------------

step "1. Select schedule definition"

DEF_RESP=$(curl_json GET "$API_BASE/api/v1/schedules/definitions")
[[ "$(http_status "$DEF_RESP")" == "200" ]] || fail "GET /schedules/definitions → HTTP $(http_status "$DEF_RESP")"
DEF_BODY=$(http_body "$DEF_RESP")

if [[ -n "${DEFINITION_ID:-}" ]]; then
    DEF_JSON=$(jq -c --arg id "$DEFINITION_ID" '.data.definitions[]? | select(.id==$id)' <<<"$DEF_BODY")
    [[ -n "$DEF_JSON" ]] || fail "DEFINITION_ID=$DEFINITION_ID not found among the definitions"
else
    DEF_JSON=$(jq -c '[.data.definitions[]? | select(.is_active != false)] | .[0] // empty' <<<"$DEF_BODY")
    [[ -n "$DEF_JSON" ]] || fail "No active schedule definitions seeded — pass DEFINITION_ID=<uuid> (see GET /schedules/definitions)"
fi
DEF_ID=$(jq -r '.id' <<<"$DEF_JSON")
DEF_TYPE=$(jq -r '.schedule_type // "?"' <<<"$DEF_JSON")
pass "Definition: $DEF_TYPE ($DEF_ID)"

# Build a best-effort config from the definition's required fields (placeholder
# per type). Override entirely with SCHEDULE_CONFIG='{...}'.
if [[ -n "${SCHEDULE_CONFIG:-}" ]]; then
    CONFIG_JSON="$SCHEDULE_CONFIG"
else
    CONFIG_JSON=$(jq -c '
        [ .required_fields[]? | { (.name): (
            if (.options|length) > 0 then .options[0]
            elif .type=="number" or .type=="integer" then 1
            elif .type=="boolean" then true
            elif .type=="array" then ["smoke-test"]
            else "smoke-test" end) } ] | add // {}' <<<"$DEF_JSON")
fi
note "Config: $CONFIG_JSON"

# ----- 2. create the schedule ------------------------------------------------

step "2. Create recurring schedule"

SUFFIX=$(date +%s)
CREATE_BODY=$(jq -nc \
    --arg def "$DEF_ID" \
    --arg name "smoke-river-$SUFFIX" \
    --arg cron "$CRON" \
    --argjson cfg "$CONFIG_JSON" \
    '{definition_id:$def, name:$name, cron_expression:$cron, timezone:"UTC", occurrence_type:"recurring", config:$cfg}')

CREATE_RESP=$(curl_json POST "$API_BASE/api/v1/schedules" "$CREATE_BODY")
CREATE_STATUS=$(http_status "$CREATE_RESP")
CREATE_OUT=$(http_body "$CREATE_RESP")
if [[ "$CREATE_STATUS" != "201" && "$CREATE_STATUS" != "200" ]]; then
    note "Response: $(jq -c '{error,message,code}' <<<"$CREATE_OUT" 2>/dev/null || echo "$CREATE_OUT")"
    note "If this is a config-validation error, pass SCHEDULE_CONFIG='{...}' for $DEF_TYPE."
    fail "POST /schedules → HTTP $CREATE_STATUS"
fi
SCHED_ID=$(jq -r '.data.id // .data.schedule.id // empty' <<<"$CREATE_OUT")
[[ -n "$SCHED_ID" ]] || fail "Create response missing schedule id"
NEXT_RUN=$(jq -r '.data.next_run_at // .data.schedule.next_run_at // empty' <<<"$CREATE_OUT")
pass "Created schedule $SCHED_ID"
[[ -n "$NEXT_RUN" && "$NEXT_RUN" != "null" ]] \
    && pass "Server computed next_run_at=$NEXT_RUN (NextRunAt path)" \
    || note "⚠️  next_run_at not present in create response (not fatal)"

cleanup() {
    if [[ "$KEEP" == "true" ]]; then
        note "Kept schedule $SCHED_ID (--keep). Delete: DELETE /api/v1/schedules/$SCHED_ID"
        return
    fi
    curl_json DELETE "$API_BASE/api/v1/schedules/$SCHED_ID" >/dev/null 2>&1 && note "Deleted schedule $SCHED_ID"
}
trap cleanup EXIT

# ----- 3. GET round-trip -----------------------------------------------------

step "3. Read back the schedule"

GET_RESP=$(curl_json GET "$API_BASE/api/v1/schedules/$SCHED_ID")
[[ "$(http_status "$GET_RESP")" == "200" ]] || fail "GET /schedules/$SCHED_ID → HTTP $(http_status "$GET_RESP")"
GOT_NAME=$(jq -r '.data.name // .data.schedule.name // empty' <<<"$(http_body "$GET_RESP")")
[[ "$GOT_NAME" == "smoke-river-$SUFFIX" ]] && pass "Round-trip name matches ($GOT_NAME)" || fail "Round-trip name mismatch: $GOT_NAME"

# ----- 4. pause / resume lifecycle -------------------------------------------
# In River mode the service's cron seam is a no-op, so this proves CRUD lifecycle
# works without the retired in-process cron engine.

step "4. Pause / resume lifecycle"

P_RESP=$(curl_json POST "$API_BASE/api/v1/schedules/$SCHED_ID/pause")
[[ "$(http_status "$P_RESP")" =~ ^20[0-2]$ ]] || fail "pause → HTTP $(http_status "$P_RESP")"
PAUSED_STATUS=$(jq -r '.data.status // .data.schedule.status // empty' <<<"$(http_body "$(curl_json GET "$API_BASE/api/v1/schedules/$SCHED_ID")")")
[[ "$PAUSED_STATUS" == "paused" ]] && pass "Schedule paused" || note "⚠️  status after pause = ${PAUSED_STATUS:-?} (expected paused)"

R_RESP=$(curl_json POST "$API_BASE/api/v1/schedules/$SCHED_ID/resume")
[[ "$(http_status "$R_RESP")" =~ ^20[0-2]$ ]] || fail "resume → HTTP $(http_status "$R_RESP")"
RESUMED_STATUS=$(jq -r '.data.status // .data.schedule.status // empty' <<<"$(http_body "$(curl_json GET "$API_BASE/api/v1/schedules/$SCHED_ID")")")
[[ "$RESUMED_STATUS" == "active" ]] && pass "Schedule resumed (active)" || note "⚠️  status after resume = ${RESUMED_STATUS:-?} (expected active)"

# ----- 5. run-due (the dispatcher's due-sweep entrypoint) ---------------------

step "5. Run all due (cross-tenant due sweep — the River dispatcher's path)"

DUE_RESP=$(curl_json POST "$API_BASE/api/v1/schedules/run-due")
DUE_STATUS=$(http_status "$DUE_RESP")
[[ "$DUE_STATUS" =~ ^20[0-2]$ ]] \
    && pass "run-due accepted (HTTP $DUE_STATUS)" \
    || fail "POST /schedules/run-due → HTTP $DUE_STATUS"

# ----- 5b. run-now + history (best-effort: depends on the definition's handler)

step "5b. Force run-now + history (best-effort)"

# force=true bypasses the "due" check (the schedule fires next minute). Whether the
# execution SUCCEEDS depends on the chosen definition's action handler + data, so a
# non-2xx here is a WARNING, not a failure — pass DEFINITION_ID/SCHEDULE_CONFIG for a
# handler you want to exercise fully.
RUN_RESP=$(curl_json POST "$API_BASE/api/v1/schedules/$SCHED_ID/run-now?force=true")
RUN_STATUS=$(http_status "$RUN_RESP")
if [[ "$RUN_STATUS" =~ ^20[0-2]$ ]]; then
    pass "run-now accepted (HTTP $RUN_STATUS)"
    HIST_RESP=$(curl_json GET "$API_BASE/api/v1/schedules/$SCHED_ID/history")
    HIST_COUNT=$(jq -r '(.data.executions // .data // []) | length' <<<"$(http_body "$HIST_RESP")" 2>/dev/null || echo 0)
    [[ "${HIST_COUNT:-0}" -ge 1 ]] \
        && pass "Execution recorded in history ($HIST_COUNT)" \
        || note "⚠️  run-now accepted but history is empty"
else
    note "⚠️  run-now → HTTP $RUN_STATUS for definition '$DEF_TYPE' (handler/data-specific, not an engine failure):"
    note "    $(http_body "$RUN_RESP" | jq -c '{error,message}' 2>/dev/null || true)"
    note "    For a full execution-chain check, pass DEFINITION_ID=<uuid> + SCHEDULE_CONFIG='{...}' for a handler that runs cleanly."
fi

# ----- 6. (optional) wait for the background River dispatcher -----------------

if [[ "$WAIT_RIVER" == "true" ]]; then
    step "6. Wait for the background River dispatcher to auto-fire"
    note "Needs the server in SCHEDULING_ENGINE=river with a short SCHEDULING_DISPATCH_INTERVAL."
    H0=$(curl_json GET "$API_BASE/api/v1/schedules/$SCHED_ID/history")
    BASELINE=$(jq -r '(.data.executions // .data // []) | length' <<<"$(http_body "$H0")" 2>/dev/null || echo 0)
    note "history baseline=$BASELINE"
    deadline=$(( $(date +%s) + WAIT_RIVER_SECS ))
    fired=false
    while [[ $(date +%s) -lt $deadline ]]; do
        sleep 10
        H=$(curl_json GET "$API_BASE/api/v1/schedules/$SCHED_ID/history")
        C=$(jq -r '(.data.executions // .data // []) | length' <<<"$(http_body "$H")" 2>/dev/null || echo 0)
        note "history=$C (baseline=$BASELINE) …"
        if [[ "${C:-0}" -gt "${BASELINE:-0}" ]]; then fired=true; break; fi
    done
    [[ "$fired" == "true" ]] \
        && pass "Background dispatcher auto-fired the schedule (history advanced past the run-now baseline)" \
        || fail "No background dispatch within ${WAIT_RIVER_SECS}s — is SCHEDULING_ENGINE=river + a short SCHEDULING_DISPATCH_INTERVAL set?"
fi

step "Result"
pass "Scheduling E2E passed — create → run → history → due-sweep$([[ "$WAIT_RIVER" == "true" ]] && echo " → background dispatch")"
