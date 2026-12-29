#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Tax register and tax tasks (property tax redesign P0.5a)
# =============================================================================
#
# Read-only by default:
#   1. Register       GET /tax/register for FISCAL_YEAR (default: this year):
#                     the totals add up the rows (per accounting post and in
#                     all); a row's assessed and paid match its tax file
#                     (GET /tax/dossiers/{id}).
#   2. Filters        flag=overdue keeps only overdue rows; an unknown flag is
#                     refused (tax.invalid_flag); a search that matches nothing
#                     returns no row.
#   3. Tasks          GET /tasks?source=tax: every open tax task has category
#                     tax and a known kind.
#
# With --write (on the test agency):
#   4. Owner note     PATCH /tax/dossiers/{id} set_owner_note on the first row's
#                     tax file; the register shows it; the previous note is put
#                     back.
#   5. Sync           the write asks for a tax task sync; within 30 s the open
#                     tax tasks match the register's flags (a statement file
#                     missing has its task). An open tax task cannot be
#                     completed by hand (409 TASK_MANAGED_BY_SOURCE); its time
#                     spent is set and cleared.
#
# WHAT IT LEAVES BEHIND: nothing (the note is restored, the time spent cleared).
# Resolving a statement difference is permanent and left to the live spec.
#
# Pure API: no podman / docker / psql. jq and curl required.
#
# Usage:
#   USER_EMAIL=admin@e2e-agency.test USER_PASSWORD=... bash scripts/ops/smoke-e2e-tax-register.sh [--write]
#
# Env: API_BASE (http://localhost:8080), USER_EMAIL, USER_PASSWORD or
#      USER_PASSWORD_FILE, FISCAL_YEAR (this year).
#
# Exit: 0 = all checks passed; 1 = a step failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@e2e-agency.test}"
FISCAL_YEAR="${FISCAL_YEAR:-$(date -u +%Y)}"
if [[ -z "${USER_PASSWORD:-}" && -n "${USER_PASSWORD_FILE:-}" ]]; then
    USER_PASSWORD=$(<"$USER_PASSWORD_FILE")
fi
USER_PASSWORD="${USER_PASSWORD:-password123}"

WRITE=false
for arg in "$@"; do case "$arg" in
    --write) WRITE=true ;;
    -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
esac; done

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
warn() { printf "\033[33m  WARN\033[0m  %s\n" "$1"; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }
http_status() { tail -n 1 <<<"$1"; }
http_body()   { sed '$d' <<<"$1"; }
curl_json() { # method url [body]
    local args=(-s -w '\n%{http_code}' -X "$1" -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json")
    [[ -n "${3:-}" ]] && args+=(-d "$3")
    curl "${args[@]}" "$2"
}
expect() { # response expected-status label
    local st; st=$(http_status "$1")
    [[ "$st" == "$2" ]] || fail "$3 -> HTTP $st (expected $2): $(http_body "$1" | jq -c '{code,error,message}' 2>/dev/null || http_body "$1" | head -c 300)"
}
command -v jq >/dev/null || fail "jq not installed"

NOTE_DOSSIER=""; NOTE_BEFORE=""; NOTE_SET=false; TIME_TASK=""
cleanup() {
    if [[ "$NOTE_SET" == "true" ]]; then
        curl_json PATCH "$API_BASE/api/v1/tax/dossiers/$NOTE_DOSSIER" "$(jq -nc --arg n "$NOTE_BEFORE" '{action:"set_owner_note", owner_note:$n}')" >/dev/null \
            && note "owner note restored"
    fi
    if [[ -n "$TIME_TASK" ]]; then
        curl_json PATCH "$API_BASE/api/v1/tasks/$TIME_TASK" '{"action":"set_time_spent","time_spent_minutes":null}' >/dev/null && note "time spent cleared"
    fi
}
trap cleanup EXIT

step "Preflight"
curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" \
    -d "$(jq -nc --arg e "$USER_EMAIL" --arg p "$USER_PASSWORD" '{email:$e, password:$p}')")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
pass "Authenticated as $USER_EMAIL"

# =============================================================================
step "1. Register $FISCAL_YEAR"
R=$(curl_json GET "$API_BASE/api/v1/tax/register?fiscal_year=$FISCAL_YEAR"); expect "$R" 200 "GET /tax/register"
REG=$(http_body "$R" | jq '.data')
ROWS=$(jq '.rows | length' <<<"$REG")
[[ "$ROWS" -gt 0 ]] || { warn "no tax file in $FISCAL_YEAR (open the year first); nothing more to check"; exit 0; }
pass "$ROWS tax files"
jq -e '.totals.rows == (.rows | length)
       and .totals.assessed == ([.rows[].assessed] | add)
       and .totals.paid == ([.rows[].paid.total] | add)
       and .totals.remaining == ([.rows[].remaining] | add)' <<<"$REG" >/dev/null || fail "the totals do not add up the rows"
jq -e '([.totals_by_accounting_post[].rows] | add) == .totals.rows
       and ([.totals_by_accounting_post[].assessed] | add) == .totals.assessed' <<<"$REG" >/dev/null || fail "the totals per post do not add up"
jq -e '.totals.reserve_available == ([.rows[] | {o: .owner.id, r: .reserve_available}] | unique_by(.o) | map(.r) | add)' <<<"$REG" >/dev/null \
    || fail "an owner's reserve is not counted once"
pass "totals add up (per post and in all; each owner's reserve once)"
FIRST=$(jq -c '.rows[0]' <<<"$REG")
DID=$(jq -r '.dossier_id' <<<"$FIRST")
F=$(curl_json GET "$API_BASE/api/v1/tax/dossiers/$DID"); expect "$F" 200 "GET /tax/dossiers/$DID"
FILE=$(http_body "$F" | jq '.data')
[[ "$(jq '.assessed' <<<"$FIRST")" == "$(jq '.totals.assessed.amount' <<<"$FILE")" ]] || fail "assessed differs from the tax file"
[[ "$(jq '.paid.total' <<<"$FIRST")" == "$(jq '.totals.paid.amount' <<<"$FILE")" ]] || fail "paid differs from the tax file"
pass "row of $(jq -r '.owner.name' <<<"$FIRST") matches its tax file (assessed $(jq '.assessed' <<<"$FIRST"), paid $(jq '.paid.total' <<<"$FIRST"))"

# =============================================================================
step "2. Filters"
R=$(curl_json GET "$API_BASE/api/v1/tax/register?fiscal_year=$FISCAL_YEAR&flag=overdue"); expect "$R" 200 "flag=overdue"
http_body "$R" | jq -e '[.data.rows[].flags | index("overdue")] | all' >/dev/null || fail "flag=overdue kept a row without the flag"
pass "flag=overdue: $(http_body "$R" | jq '.data.rows | length') rows, all overdue"
R=$(curl_json GET "$API_BASE/api/v1/tax/register?fiscal_year=$FISCAL_YEAR&flag=nonsense"); expect "$R" 400 "unknown flag"
[[ "$(http_body "$R" | jq -r '.code // .error.code // empty')" == "tax.invalid_flag" ]] || note "code: $(http_body "$R" | jq -c '{code,error}')"
pass "unknown flag refused"
R=$(curl_json GET "$API_BASE/api/v1/tax/register?fiscal_year=$FISCAL_YEAR&search=zz-no-such-owner-zz"); expect "$R" 200 "search"
[[ "$(http_body "$R" | jq '.data.rows | length')" == "0" ]] || fail "a search that matches nothing returned rows"
pass "search with no match returns no row"

# =============================================================================
step "3. Tax tasks"
R=$(curl_json GET "$API_BASE/api/v1/tasks?source=tax&status=open,in_progress,snoozed&limit=200"); expect "$R" 200 "GET /tasks?source=tax"
TASKS=$(http_body "$R" | jq '.data.tasks // []')
jq -e 'all(.[]; .category == "tax" and (.source_params.kind | IN("statement_file_missing","statement_difference","receipt_to_collect","taxpayer_account_missing")))' <<<"$TASKS" >/dev/null \
    || fail "a tax task has another category or an unknown kind"
pass "$(jq 'length' <<<"$TASKS") open tax tasks: $(jq -c 'group_by(.source_params.kind) | map({(.[0].source_params.kind): length}) | add // {}' <<<"$TASKS")"

if [[ "$WRITE" != "true" ]]; then
    note "read-only run; pass --write for the owner note and the sync checks"
    exit 0
fi

# =============================================================================
step "4. Owner note"
NOTE_DOSSIER="$DID"; NOTE_BEFORE="$(jq -r '.owner_note // ""' <<<"$FILE")"
TEXT="Smoke test $(date -u +%Y%m%d%H%M%S): waiting for the January rent"
R=$(curl_json PATCH "$API_BASE/api/v1/tax/dossiers/$DID" "$(jq -nc --arg n "$TEXT" '{action:"set_owner_note", owner_note:$n}')"); expect "$R" 200 "set_owner_note"
NOTE_SET=true
[[ "$(http_body "$R" | jq -r '.data.owner_note')" == "$TEXT" ]] || fail "the tax file does not return the note"
R=$(curl_json GET "$API_BASE/api/v1/tax/register?fiscal_year=$FISCAL_YEAR"); expect "$R" 200 "register"
[[ "$(http_body "$R" | jq -r --arg d "$DID" '.data.rows[] | select(.dossier_id == $d) | .owner_note')" == "$TEXT" ]] || fail "the register does not show the note"
pass "note shown on the tax file and the register"
LONG=$(printf 'x%.0s' $(seq 1 2001))
R=$(curl_json PATCH "$API_BASE/api/v1/tax/dossiers/$DID" "$(jq -nc --arg n "$LONG" '{action:"set_owner_note", owner_note:$n}')")
[[ "$(http_status "$R")" =~ ^4 ]] || fail "a note over 2000 characters was accepted"
pass "a note over 2000 characters is refused"

# =============================================================================
step "5. Tax task sync"
WANT_FILES=$(curl_json GET "$API_BASE/api/v1/tax/account-statements?status=recorded&file_missing=true&page_size=100" | sed '$d' | jq '.data.total // (.data.items | length) // 0')
for _ in $(seq 1 15); do
    R=$(curl_json GET "$API_BASE/api/v1/tasks?source=tax&source_key_prefix=statement_file_missing:&status=open,in_progress,snoozed&limit=200")
    HAVE=$(http_body "$R" | jq '.data.total // 0')
    [[ "$HAVE" == "$WANT_FILES" ]] && break
    sleep 2
done
[[ "$HAVE" == "$WANT_FILES" ]] || fail "statement file tasks: $HAVE open, $WANT_FILES statements without file"
pass "one open task per recorded statement without its file ($HAVE)"
TASK=$(curl_json GET "$API_BASE/api/v1/tasks?source=tax&status=open,in_progress&limit=1" | sed '$d' | jq -r '.data.tasks[0].id // empty')
if [[ -z "$TASK" ]]; then
    warn "no open tax task to try the guards on"
else
    R=$(curl_json PATCH "$API_BASE/api/v1/tasks/$TASK" '{"action":"complete"}'); expect "$R" 409 "complete a tax task"
    pass "an open tax task cannot be completed by hand (TASK_MANAGED_BY_SOURCE)"
    TIME_TASK="$TASK"
    R=$(curl_json PATCH "$API_BASE/api/v1/tasks/$TASK" '{"action":"set_time_spent","time_spent_minutes":25}'); expect "$R" 200 "set_time_spent"
    [[ "$(http_body "$R" | jq '.data.time_spent_minutes')" == "25" ]] || fail "time spent not kept"
    pass "time spent recorded on a tax task"
fi

step "Done"
pass "tax register and tax tasks"
