#!/usr/bin/env bash
# load-e2e-document-render.sh — load test of document generation as jobs.
#
# Generates COUNT documents through POST /api/v1/documents/generate, CONCURRENCY
# at a time, as an agency user would. Each answers 201 (PDF ready within the
# interactive wait) or 202 (still being prepared by its job). The script then
# reads every document's revisions until each is ready or failed, and reports:
# how the requests were answered, how long the renders took, and any document
# whose render failed or never finished.
#
# Stopping the renderer while it runs (the resilience half of the test) is done
# outside the script, e.g. in another terminal:
#   podman stop maagi-pdf-renderer-dev; sleep 60; podman start maagi-pdf-renderer-dev
# Jobs retry with backoff (about 1 s, 16 s, 1.5 min, 4 min), so an outage of a
# minute or two should end with every document ready.
#
# API-only: no database access. Run it against an agency used for tests (it
# creates COUNT documents there), never against a real agency's data.
#
# Usage:
#   USER_EMAIL=admin@e2e-agency.test USER_PASSWORD=… \
#     bash scripts/ops/load-e2e-document-render.sh
#
# Environment:
#   API_BASE       default http://localhost:8080
#   USER_EMAIL     agency user allowed to generate documents (required)
#   USER_PASSWORD  (required; never printed)
#   COUNT          documents to generate (default 2000)
#   CONCURRENCY    requests in flight (default 20)
#   WAIT_TIMEOUT   seconds to wait for the renders after the last request (default 900)
#   DOC_TYPE       document type (default letter)
#   MODE           generate (default): COUNT new documents of DOC_TYPE.
#                  rent_notices: COUNT regenerations of the agency's issued rent
#                  notices, round-robin (PATCH /rent-notices/:id regenerate):
#                  real notices from real lease and invoice data. A notice
#                  already rendering joins its job, so the renders done are
#                  counted from the documents' revisions.
#
# Each document carries its data in the request rather than an entity
# reference, and is numbered by the documents' own sequence. Rent notices are
# not used: they are numbered from the agency's scheme only and issued from
# their invoices, never through this generic endpoint.
set -euo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
COUNT="${COUNT:-2000}"
CONCURRENCY="${CONCURRENCY:-20}"
WAIT_TIMEOUT="${WAIT_TIMEOUT:-900}"
DOC_TYPE="${DOC_TYPE:-letter}"
MODE="${MODE:-generate}"
: "${USER_EMAIL:?USER_EMAIL is required}"
: "${USER_PASSWORD:?USER_PASSWORD is required}"

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }

command -v jq >/dev/null || fail "jq not installed (brew install jq)"
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

step "Preflight"
curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
LOGIN=$(jq -n --arg e "$USER_EMAIL" --arg p "$USER_PASSWORD" '{email:$e,password:$p}' |
    curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d @-)
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "login failed for $USER_EMAIL: $(jq -c '{message,code}' <<<"$LOGIN" 2>/dev/null)"
pass "signed in as $USER_EMAIL"

LEASES=$(curl -s -H "Authorization: Bearer $TOKEN" "$API_BASE/api/v1/leases?limit=200" |
    jq -r '.data | (.leases // .items // .data // .) | .[]? | .id // empty')
LEASE_COUNT=$(grep -c . <<<"$LEASES" || true)
[[ "$LEASE_COUNT" -gt 0 ]] || fail "the agency has no lease to generate documents from"
printf '%s\n' "$LEASES" >"$WORK/leases"
if [[ "$MODE" == "rent_notices" ]]; then
    : >"$WORK/notices"
    page=1
    while :; do
        body=$(curl -s -H "Authorization: Bearer $TOKEN" "$API_BASE/api/v1/rent-notices?page=$page&page_size=100")
        jq -r '.data.items[]? | select(.document_id != null) | "\(.id) \(.document_id)"' <<<"$body" >>"$WORK/notices"
        [[ "$(jq -r '.data.has_next' <<<"$body")" == "true" ]] || break
        page=$((page + 1))
    done
    NOTICE_COUNT=$(grep -c . "$WORK/notices" || true)
    [[ "$NOTICE_COUNT" -gt 0 ]] || fail "the agency has no issued rent notice with a PDF"
    awk '{print $2}' "$WORK/notices" | sort -u >"$WORK/notice_docs"
    revisions_now() {
        local total=0 id n
        while read -r id; do
            n=$(curl -s -H "Authorization: Bearer $TOKEN" "$API_BASE/api/v1/documents/$id/revisions" | jq -r '.data.revisions | length')
            total=$((total + n))
        done <"$WORK/notice_docs"
        echo "$total"
    }
    REV_BEFORE=$(revisions_now)
    pass "$NOTICE_COUNT rent notices ($REV_BEFORE revisions); regenerating $COUNT times, $CONCURRENCY at a time"
else
    pass "$LEASE_COUNT leases; generating $COUNT documents, $CONCURRENCY at a time"
fi

# One request: prints "<http status> <document id> <seconds>".
generate_one() {
    local n=$1 lease
    lease=$(sed -n "$(((n % LEASE_COUNT) + 1))p" "$WORK/leases")
    local body
    body=$(jq -n --arg t "$DOC_TYPE" --arg l "$lease" --arg title "Load test $n" --arg n "$n" \
        '{document_type:$t, language:"fr", title:$title,
          data:{lease_id:$l, reference:("LOAD-" + $n), period:"2026-12", amount_due:150000, currency:"XOF"}}')
    local out
    out=$(curl -s -w '\n%{http_code} %{time_total}' -X POST "$API_BASE/api/v1/documents/generate" \
        -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -d "$body")
    local tail_line status secs id
    tail_line=$(tail -n 1 <<<"$out")
    status=${tail_line%% *}
    secs=${tail_line##* }
    id=$(sed '$d' <<<"$out" | jq -r '.data.document_id // "-"' 2>/dev/null || echo "-")
    printf '%s %s %s\n' "$status" "$id" "$secs"
}
# One regeneration: prints "<http status> <document id> <seconds>".
regenerate_one() {
    local n=$1 line out tail_line
    line=$(sed -n "$(((n % NOTICE_COUNT) + 1))p" "$WORK/notices")
    out=$(curl -s -w '\n%{http_code} %{time_total}' -X PATCH "$API_BASE/api/v1/rent-notices/${line%% *}" \
        -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -d '{"action":"regenerate"}')
    tail_line=$(tail -n 1 <<<"$out")
    printf '%s %s %s\n' "${tail_line%% *}" "${line##* }" "${tail_line##* }"
}
export -f generate_one regenerate_one
export API_BASE TOKEN DOC_TYPE WORK LEASE_COUNT NOTICE_COUNT

step "1. Requests"
START=$(date +%s)
ONE=generate_one
[[ "$MODE" == "rent_notices" ]] && ONE=regenerate_one
seq 1 "$COUNT" | xargs -P "$CONCURRENCY" -I{} bash -c "$ONE {}" >"$WORK/results"
REQ_SECS=$(($(date +%s) - START))
note "sent in ${REQ_SECS}s"
awk '{print $1}' "$WORK/results" | sort | uniq -c | while read -r n code; do note "HTTP $code: $n"; done
awk '{s+=$3; if ($3>m) m=$3} END {printf "        request time: mean %.2fs, max %.2fs\n", s/NR, m}' "$WORK/results"
OK_CODES='$1 != "201" && $1 != "202"'
[[ "$MODE" == "rent_notices" ]] && OK_CODES='$1 != "200" && $1 != "202"'
BAD=$(awk "$OK_CODES" "$WORK/results" | wc -l | tr -d ' ')
awk '$2 != "-" {print $2}' "$WORK/results" | sort -u >"$WORK/ids"
DOCS=$(wc -l <"$WORK/ids" | tr -d ' ')
if [[ "$MODE" == "rent_notices" ]]; then note "$DOCS notices regenerated"; else note "$DOCS documents created"; fi

step "2. Renders"
DEADLINE=$(($(date +%s) + WAIT_TIMEOUT))
cp "$WORK/ids" "$WORK/pending"
: >"$WORK/failed"
while [[ -s "$WORK/pending" && $(date +%s) -lt $DEADLINE ]]; do
    : >"$WORK/still"
    while read -r id; do
        latest=$(curl -s -H "Authorization: Bearer $TOKEN" "$API_BASE/api/v1/documents/$id/revisions" |
            jq -r '.data.revisions[0] | "\(.status) \(.failure_code // "")"' 2>/dev/null || echo "unknown")
        case "$latest" in
            ready*) ;;
            failed*) echo "$id ${latest#failed }" >>"$WORK/failed" ;;
            *) echo "$id" >>"$WORK/still" ;;
        esac
    done <"$WORK/pending"
    mv "$WORK/still" "$WORK/pending"
    left=$(wc -l <"$WORK/pending" | tr -d ' ')
    note "$(( $(date +%s) - START ))s: $left still rendering, $(wc -l <"$WORK/failed" | tr -d ' ') failed"
    [[ "$left" -gt 0 ]] && sleep 10
done
TOTAL_SECS=$(($(date +%s) - START))
PENDING=$(wc -l <"$WORK/pending" | tr -d ' ')
FAILED=$(wc -l <"$WORK/failed" | tr -d ' ')

step "Result"
note "all renders settled ${TOTAL_SECS}s after the first request"
if [[ "$MODE" == "rent_notices" ]]; then
    REV_AFTER=$(revisions_now)
    note "renders done: $((REV_AFTER - REV_BEFORE)) new revisions over $NOTICE_COUNT notices (requests for a notice already rendering joined its job)"
fi
note "ready: $((DOCS - PENDING - FAILED))  failed: $FAILED  still rendering: $PENDING"
[[ "$FAILED" -eq 0 ]] || { awk '{print $2}' "$WORK/failed" | sort | uniq -c | while read -r n c; do note "failed with $c: $n"; done; }
[[ "$BAD" -eq 0 ]] || fail "$BAD requests answered with an unexpected status"
if [[ "$MODE" != "rent_notices" ]]; then
    [[ "$DOCS" -eq "$COUNT" ]] || fail "$((COUNT - DOCS)) requests created no document"
fi
[[ "$PENDING" -eq 0 ]] || fail "$PENDING documents still rendering after ${WAIT_TIMEOUT}s"
[[ "$FAILED" -eq 0 ]] || fail "$FAILED documents failed to render"
if [[ "$MODE" == "rent_notices" ]]; then pass "$COUNT regenerations answered, every notice rendered"; else pass "$COUNT documents generated and rendered"; fi
