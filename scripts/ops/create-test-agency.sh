#!/usr/bin/env bash
# =============================================================================
# Create the Côte d'Ivoire test agency (E2E Test Agency) on an environment
# =============================================================================
#
# What the e2e smokes and live tests sign in as, so they never write to a real
# agency. Idempotent: an agency with the same name is reused.
#
#   1. Signs in as a platform administrator.
#   2. Creates "E2E Test Agency" (country CI, XOF, Africa/Abidjan, French,
#      Starter plan) with AGENCY_ADMIN_EMAIL as its administrator, unless it
#      exists. The administrator receives an activation code by email.
#   3. Activates the agency.
#   With --activate CODE: activates the administrator's account with the code
#   from that email and AGENCY_ADMIN_PASSWORD, then checks they can sign in.
#   With MAILPIT_URL set (staging catches its mail in Mailpit), the script reads
#   the code itself: creating the agency also activates the administrator, and
#   --activate needs no code.
#   With --set-country NAME: sets country CI on the agency named NAME when it
#   has none (the country cannot be changed once set).
#
# Pure-API: no podman / docker / psql. jq required.
#
# Usage:
#   API_BASE=https://staging.example AGENCY_ADMIN_EMAIL=you+e2e@example.com \
#     bash scripts/ops/create-test-agency.sh
#   AGENCY_ADMIN_PASSWORD=… bash scripts/ops/create-test-agency.sh --activate 123456
#   MAILPIT_URL=https://staging.example/mail MAILPIT_AUTH=admin:… \
#     AGENCY_ADMIN_PASSWORD=… bash scripts/ops/create-test-agency.sh
#   bash scripts/ops/create-test-agency.sh --set-country "MAAGI Demo Company"
#
# Env:
#   API_BASE                 (default http://localhost:8080)
#   PLATFORM_ADMIN_EMAIL     platform administrator (required)
#   PLATFORM_ADMIN_PASSWORD  (required; never printed)
#   PLATFORM_ADMIN_TENANT_ID the organization to sign in to, when the email
#                            belongs to several (the error lists them)
#   AGENCY_NAME              (default "E2E Test Agency")
#   AGENCY_ADMIN_EMAIL       a mailbox you can read: the activation code is
#                            sent there (required to create)
#   AGENCY_ADMIN_PASSWORD    password to set when activating
#   MAILPIT_URL              Mailpit catching the environment's mail, e.g.
#                            https://<staging host>/mail (optional)
#   MAILPIT_AUTH             user:password for Mailpit's basic auth (optional;
#                            never printed)
# =============================================================================
set -euo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
API="$API_BASE/api/v1"
AGENCY_NAME="${AGENCY_NAME:-E2E Test Agency}"

MODE=create
ARG=""
case "${1:-}" in
  --activate) MODE=activate; ARG="${2:-}"
    [ -n "$ARG" ] || [ -n "${MAILPIT_URL:-}" ] || { echo "--activate needs the code from the email (or MAILPIT_URL)" >&2; exit 2; } ;;
  --set-country) MODE=set-country; ARG="${2:?--set-country needs the agency name}" ;;
  "") ;;
  *) echo "unknown option: $1" >&2; exit 2 ;;
esac

command -v jq >/dev/null || { echo "jq is required" >&2; exit 1; }

fail() { echo "FAIL: $*" >&2; exit 1; }
ok() { echo "  ok  $*"; }

# call METHOD PATH [BODY] → sets STATUS (HTTP code) and RES (body). Not meant
# for $( ): a subshell would lose both.
call() {
  local method="$1" path="$2" body="${3:-}" out
  out=$(mktemp)
  local args=(-s -o "$out" -w '%{http_code}' -X "$method" "$API$path"
    -H 'Content-Type: application/json'
    -H 'X-Change-Reason: test agency setup (create-test-agency.sh)')
  [ -n "${TOKEN:-}" ] && args+=(-H "Authorization: Bearer $TOKEN")
  [ -n "$body" ] && args+=(-d "$body")
  STATUS=$(curl "${args[@]}") || STATUS=000
  RES=$(cat "$out")
  rm -f "$out"
}

# why → the API's error code or message from RES, for failure lines
why() {
  echo "$RES" | jq -r '.code // .message // .error // empty' 2>/dev/null | head -1 | cut -c1-300
}

# mailpit PATH → GET from Mailpit's API
mailpit() {
  local args=(-sf "${MAILPIT_URL%/}/api/v1$1")
  [ -n "${MAILPIT_AUTH:-}" ] && args+=(-u "$MAILPIT_AUTH")
  curl "${args[@]}"
}

# newest_mail_id EMAIL → id of the newest message to EMAIL, or nothing
newest_mail_id() {
  local q
  q=$(jq -rn --arg e "$1" '"to:\"" + $e + "\""|@uri')
  mailpit "/search?query=$q&limit=1" | jq -r '.messages[0].ID // empty'
}

# activation_code EMAIL [NOT_ID] → the code in the newest activation email to
# EMAIL (other than NOT_ID), waiting up to a minute for it to arrive
activation_code() {
  local id code i
  for i in $(seq 1 30); do
    id=$(newest_mail_id "$1" || true)
    if [ -n "$id" ] && [ "$id" != "${2:-}" ]; then
      code=$(mailpit "/message/$id" | jq -r '(.HTML // "") + " " + (.Text // "")' |
        grep -oE '[?&](amp;)?code=[A-Za-z0-9-]+' | head -1 | sed 's/.*code=//')
      [ -n "$code" ] && { echo "$code"; return 0; }
    fi
    sleep 2
  done
  return 1
}

# activate CODE → activates the administrator and checks they can sign in
activate() {
  : "${AGENCY_ADMIN_EMAIL:?AGENCY_ADMIN_EMAIL is required}"
  : "${AGENCY_ADMIN_PASSWORD:?AGENCY_ADMIN_PASSWORD is required}"
  local body res
  TOKEN=""
  body=$(jq -n --arg e "$AGENCY_ADMIN_EMAIL" --arg c "$1" --arg p "$AGENCY_ADMIN_PASSWORD" \
    '{email:$e, activation_code:$c, password:$p}')
  call POST /auth/activate "$body"; res=$RES
  [ "$STATUS" = 200 ] || fail "activation refused ($STATUS): $(why)"
  ok "administrator account activated"
  body=$(jq -n --arg e "$AGENCY_ADMIN_EMAIL" --arg p "$AGENCY_ADMIN_PASSWORD" '{email:$e, password:$p}')
  call POST /auth/login "$body"; res=$RES
  echo "$res" | jq -e '.data.access_token' >/dev/null || fail "sign-in failed ($STATUS $(why))"
  TOKEN=$(echo "$res" | jq -r '.data.access_token')
  call GET /tenants/current; res=$RES
  ok "signs in to $(echo "$res" | jq -r '.data.name') (country $(echo "$res" | jq -r '.data.country // "none"'))"
}

if [ "$MODE" = activate ]; then
  if [ -z "$ARG" ]; then
    ARG=$(activation_code "${AGENCY_ADMIN_EMAIL:?AGENCY_ADMIN_EMAIL is required}") ||
      fail "no activation email to $AGENCY_ADMIN_EMAIL in Mailpit"
    ok "activation code read from Mailpit"
  fi
  activate "$ARG"
  exit 0
fi

: "${PLATFORM_ADMIN_EMAIL:?PLATFORM_ADMIN_EMAIL is required}"
: "${PLATFORM_ADMIN_PASSWORD:?PLATFORM_ADMIN_PASSWORD is required}"

echo "== $API_BASE"
body=$(jq -n --arg e "$PLATFORM_ADMIN_EMAIL" --arg p "$PLATFORM_ADMIN_PASSWORD" --arg t "${PLATFORM_ADMIN_TENANT_ID:-}" \
  '{email:$e, password:$p} + (if $t != "" then {tenant_id:$t} else {} end)')
call POST /auth/login "$body"; res=$RES
if [ "$STATUS" = 409 ]; then
  echo "$PLATFORM_ADMIN_EMAIL belongs to several organizations; set PLATFORM_ADMIN_TENANT_ID to one of:" >&2
  echo "$res" | jq -r '(.details.tenants // [])[] | "  \(.tenant_id)  \(.tenant_name // .name // "")"' >&2
  exit 1
fi
echo "$res" | jq -e '.data.access_token' >/dev/null || fail "platform administrator sign-in failed ($STATUS $(why))"
TOKEN=$(echo "$res" | jq -r '.data.access_token')
ok "signed in as platform administrator"

# find_agency NAME → prints the agency JSON (exact name match) or nothing
find_agency() {
  local q
  q=$(jq -rn --arg n "$1" '$n|@uri')
  call GET "/admin/tenants/search?q=$q&limit=50"
  echo "$RES" |
    jq -c --arg n "$1" '(.data.tenants // .data // [])[] | select(.name == $n)' | head -1
}

if [ "$MODE" = set-country ]; then
  agency=$(find_agency "$ARG")
  [ -n "$agency" ] || fail "no agency named \"$ARG\""
  id=$(echo "$agency" | jq -r .id)
  country=$(echo "$agency" | jq -r '.country // ""')
  if [ -n "$country" ]; then
    ok "\"$ARG\" already has country $country (it cannot be changed)"
    exit 0
  fi
  call PUT "/admin/tenants/$id" '{"country":"CI"}'; res=$RES
  [ "$STATUS" = 200 ] || fail "country not set ($STATUS): $(why)"
  ok "\"$ARG\" country set to CI"
  exit 0
fi

: "${AGENCY_ADMIN_EMAIL:?AGENCY_ADMIN_EMAIL is required (a mailbox you can read)}"

agency=$(find_agency "$AGENCY_NAME")
if [ -n "$agency" ]; then
  id=$(echo "$agency" | jq -r .id)
  ok "\"$AGENCY_NAME\" exists ($id)"
else
  body=$(jq -n --arg n "$AGENCY_NAME" --arg e "$AGENCY_ADMIN_EMAIL" '{
    organization_name: $n, admin_email: $e,
    admin_first_name: "E2E", admin_last_name: "Admin",
    plan_type: "starter", template: "real-estate", agency_type: "independent_agency",
    country: "CI", currency: "XOF", timezone: "Africa/Abidjan", language: "fr",
    created_by: "system_admin"}')
  before=""
  [ -n "${MAILPIT_URL:-}" ] && before=$(newest_mail_id "$AGENCY_ADMIN_EMAIL" || true)
  call POST /tenants/express "$body"; res=$RES
  [ "$STATUS" = 201 ] || fail "agency not created ($STATUS): $(why)"
  id=$(echo "$res" | jq -r .data.tenant_id)
  ok "\"$AGENCY_NAME\" created ($id), administrator $AGENCY_ADMIN_EMAIL"
  created=1
fi

call GET "/admin/tenants/$id"
status=$(echo "$RES" | jq -r '.data.status')
if [ "$status" = active ]; then
  ok "agency is active"
else
  call PATCH "/admin/tenants/$id" '{"action":"activate"}'; res=$RES
  [ "$STATUS" = 200 ] || fail "agency not activated ($STATUS): $(why)"
  ok "agency activated (was $status)"
fi

if [ -n "${MAILPIT_URL:-}" ] && [ -n "${created:-}" ] && [ -n "${AGENCY_ADMIN_PASSWORD:-}" ]; then
  code=$(activation_code "$AGENCY_ADMIN_EMAIL" "$before") ||
    fail "no activation email to $AGENCY_ADMIN_EMAIL in Mailpit"
  ok "activation code read from Mailpit"
  activate "$code"
  exit 0
fi

echo
echo "Next: the administrator's activation code was emailed to $AGENCY_ADMIN_EMAIL. Then:"
echo "  AGENCY_ADMIN_EMAIL=$AGENCY_ADMIN_EMAIL AGENCY_ADMIN_PASSWORD=… \\"
echo "    API_BASE=$API_BASE bash scripts/ops/create-test-agency.sh --activate <code>"
