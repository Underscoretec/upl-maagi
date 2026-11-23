#!/usr/bin/env bash
#
# authz_shadow_sweep.sh — drive the Casbin authz shadow (Phase 1) with a
# scripted request sweep so divergence data accumulates in dev/local WITHOUT
# waiting on organic traffic. This is the "local + simulated load" verification
# that gates flipping AUTHZ_CASBIN_ENFORCE_ENABLED (Phase 2).
#
# It logs in as a spread of real tenant users (all roles), hits endpoints guarded
# by the two-arg RequirePermission(resource, action) — the only ones the shadow
# observes — and then reads back the maagi_authz_shadow_* Prometheus counters and
# reports the divergence rate.
#
# COVERAGE: the default run is READ-ONLY (GET only) and safe against any DB.
# Set INCLUDE_WRITE_PROBES=1 to ALSO exercise write permission gates
# (POST/PATCH). Those probes are designed to be non-mutating: the authz gate runs
# in middleware BEFORE the handler, so an empty `{}` body / bogus UUID trips the
# shadow observation and the handler then rejects with 400/404 without writing.
# Write probes are LOCAL/DEV ONLY and refuse to run against a non-localhost BASE.
#
# Compatible with bash 3.2 (macOS default) — no associative arrays.
#
# Usage:  bash scripts/authz_shadow_sweep.sh [ITERATIONS]
#   BASE_URL             (default http://localhost:8080)
#   ITERATIONS           (default 3) — repeat the full matrix N times.
#   TEST_PASSWORD        (default password123)
#   INCLUDE_WRITE_PROBES (default 0) — 1 to add non-mutating write-gate probes.
#   REGRESSION_MODE      (default 0) — 1 to turn this into a PASS/FAIL gate:
#                        snapshots the maagi_authz_shadow_divergences_total counters
#                        before/after the sweep and EXITS NON-ZERO if Casbin diverged
#                        from the enforced decision on ANY request during the run
#                        (current=true,casbin=false = a would-be lock-out; the reverse
#                        = an over-grant). Use as a pre-deploy Dev gate now that
#                        enforcement is on. Requires /metrics reachable.

set -uo pipefail

BASE="${BASE_URL:-http://localhost:8080}"
ITER="${1:-3}"
PASS="${TEST_PASSWORD:-password123}"
INCLUDE_WRITE_PROBES="${INCLUDE_WRITE_PROBES:-0}"
REGRESSION_MODE="${REGRESSION_MODE:-0}"

# snapshot_divergences sums every maagi_authz_shadow_divergences_total counter
# value currently exposed at /metrics (0 if the metric/line is absent). Used by
# REGRESSION_MODE to compute the delta caused by this sweep.
snapshot_divergences() {
  curl -s "$BASE/metrics" \
    | awk '/^maagi_authz_shadow_divergences_total/ {s+=$NF} END {printf "%d", s+0}'
}
# Syntactically valid, effectively-never-existing UUID for :id write probes.
BOGUS_ID="00000000-0000-4000-8000-0000000000ff"

# Real tenant users spanning ALL role types so both ALLOW and DENY decisions
# (and cross-tenant) are exercised. password123 by default; any that don't
# authenticate are skipped. Edit for your dev DB — discover with:
#   SELECT u.email, string_agg(r.slug,',') FROM identity.users u
#     JOIN identity.user_roles ur ON ur.user_id=u.id
#     JOIN identity.roles r ON r.id=ur.role_id GROUP BY u.email;
USERS=(
  "sysadmin@maagi.com"          # platform_admin  (superuser slug → allow-all)
  "agencyowner@maagi-demo.com"  # agency_owner
  "admin@maagi-demo.com"        # agency_admin
  "agency@maagi-demo.com"       # agency_manager
  "finance@maagi-demo.com"      # finance_manager
  "awa.cisse@maagi-demo.com"    # agent / property_agent (DENY on most financial)
  "amadou.diop@example.com"     # property_owner (DENY on most financial)
  "bseho@cienergies.ci"         # tenant / renter (DENY on financial)
  "king@kcra.com"               # agency_owner — second tenant (cross-tenant)
  "ceo@butlerhomes.com"         # agency_owner — third tenant (cross-tenant)
)

# GET endpoints guarded by the two-arg RequirePermission(resource, action) —
# broadened across modules so the shadow observes far more of the permission
# surface than the original financial-only slice. Routes that don't exist in a
# given build simply 404 (no route → no middleware → no check) and are harmless.
ROUTES=(
  # financial
  "/api/v1/invoices"
  "/api/v1/invoices/stats"
  "/api/v1/payments"
  "/api/v1/payments/stats"
  "/api/v1/payments/methods"
  "/api/v1/revenue/stats"
  "/api/v1/expenses"
  "/api/v1/commissions"
  # accounts / owners / renters
  "/api/v1/accounts/renters"
  "/api/v1/accounts/renters/stats"
  "/api/v1/accounts/owners"
  "/api/v1/accounts/owners/stats"
  "/api/v1/accounts/owners/pending-payout"
  "/api/v1/owners"
  "/api/v1/renters"
  # property
  "/api/v1/properties"
  "/api/v1/properties/stats"
  "/api/v1/units"
  # rental
  "/api/v1/leases"
  "/api/v1/leases/stats"
  "/api/v1/prospects"
  # maintenance
  "/api/v1/maintenance/requests"
  "/api/v1/maintenance/work-orders"
  # tax
  "/api/v1/tax/declarations"
  "/api/v1/tax/installments"
  # user / tenant / documents / notifications
  "/api/v1/users"
  "/api/v1/tenants/current"
  "/api/v1/documents"
  "/api/v1/notifications"
  # reporting / analytics
  "/api/v1/reporting/jobs"
  "/api/v1/reporting/jobs"
  "/api/v1/dashboard/summary"
)

# Non-mutating write-gate probes (opt-in). Format: "METHOD PATH". POST bodies are
# empty `{}` (authz passes → handler 400s on validation, no create); PATCH/PUT
# target a bogus UUID (authz passes → handler 404s, no update). No DELETE — even
# a bogus-id DELETE is avoided out of caution. These exercise the write
# permission gates the API-simplification PATCH-with-action work will lean on.
WRITE_PROBES=(
  "POST /api/v1/invoices"
  "POST /api/v1/payments"
  "POST /api/v1/prospects"
  "POST /api/v1/maintenance/requests"
  "PATCH /api/v1/invoices/${BOGUS_ID}"
  "PATCH /api/v1/leases/${BOGUS_ID}"
  "PATCH /api/v1/properties/${BOGUS_ID}"
  "PATCH /api/v1/maintenance/requests/${BOGUS_ID}"
)

extract_token() {
  python3 -c "import sys,json
try:
  d=json.load(sys.stdin)
except Exception:
  print(''); sys.exit()
print(d.get('data',{}).get('access_token') or d.get('data',{}).get('token') or d.get('access_token') or d.get('token') or '')"
}

echo "== authz shadow sweep =="
echo "base=$BASE iterations=$ITER users=${#USERS[@]} routes=${#ROUTES[@]} write_probes=$INCLUDE_WRITE_PROBES"

if [ "$INCLUDE_WRITE_PROBES" = "1" ]; then
  case "$BASE" in
    http://localhost:*|http://127.0.0.1:*)
      echo "  write probes ENABLED (${#WRITE_PROBES[@]} non-mutating POST/PATCH gate checks)" ;;
    *)
      echo "  ERROR: INCLUDE_WRITE_PROBES=1 refused against non-localhost BASE ($BASE)." >&2
      echo "         Write probes are dev-only. Unset INCLUDE_WRITE_PROBES or use a localhost BASE." >&2
      exit 2 ;;
  esac
fi
echo

# --- login each user once; TOKENS is parallel to USERS (bash 3.2: no assoc arrays) ---
TOKENS=()
for u in "${USERS[@]}"; do
  body=$(curl -s -X POST "$BASE/api/v1/auth/login" -H "Content-Type: application/json" \
    -d "{\"email\":\"$u\",\"password\":\"$PASS\"}")
  tok=$(printf '%s' "$body" | extract_token)
  if [ -n "$tok" ]; then
    TOKENS+=("$tok")
    echo "  login OK   $u"
  else
    TOKENS+=("")
    echo "  login SKIP $u (no token — user may not exist in this dev DB)"
  fi
done
echo

# --- regression-mode baseline: divergences BEFORE this sweep ---
DIV_BEFORE=0
if [ "$REGRESSION_MODE" = "1" ]; then
  DIV_BEFORE="$(snapshot_divergences)"
  echo "== REGRESSION MODE: gate on new Casbin divergences (baseline=$DIV_BEFORE) =="
  echo
fi

# --- sweep ---
CODEFILE="$(mktemp)"
trap 'rm -f "$CODEFILE"' EXIT
total=0
for i in $(seq 1 "$ITER"); do
  idx=0
  for u in "${USERS[@]}"; do
    tok="${TOKENS[$idx]}"
    idx=$((idx + 1))
    [ -z "$tok" ] && continue
    for r in "${ROUTES[@]}"; do
      code=$(curl -s -o /dev/null -w "%{http_code}" "$BASE$r" -H "Authorization: Bearer $tok")
      echo "$code" >> "$CODEFILE"
      total=$((total + 1))
    done
    if [ "$INCLUDE_WRITE_PROBES" = "1" ]; then
      for wp in "${WRITE_PROBES[@]}"; do
        method="${wp%% *}"
        path="${wp#* }"
        code=$(curl -s -o /dev/null -w "%{http_code}" -X "$method" "$BASE$path" \
          -H "Authorization: Bearer $tok" -H "Content-Type: application/json" -d '{}')
        echo "$code" >> "$CODEFILE"
        total=$((total + 1))
      done
    fi
  done
  echo "  iteration $i/$ITER done ($total requests so far)"
done
echo
echo "== HTTP status distribution =="
sort "$CODEFILE" | uniq -c | sed 's/^/  /'
echo

# --- shadow metrics ---
echo "== shadow metrics (maagi_authz_shadow_*) =="
curl -s "$BASE/metrics" | grep -E "^maagi_authz_shadow" | grep -v "^#"
echo
echo "Interpretation:"
echo "  checks_total          = authz checks the shadow evaluated (allow + deny)"
echo "  divergences_total{current=\"X\",casbin=\"Y\"} = Casbin disagreed with the enforced decision"
echo "    (absent line = ZERO divergences — a labelled counter isn't emitted until first increment)"
echo "    current=true,casbin=false  -> Casbin STRICTER (would 403 on flip) — investigate"
echo "    current=false,casbin=true  -> Casbin more permissive (grants extra) — investigate"
echo "  enforce_errors_total  = Casbin Enforce errors (treated as non-decisions)"
echo "  dropped_total         = observations dropped (async queue full) — raise buffer if >0"
echo
echo "  Note: checks_total < total requests is expected — requests decided outside the"
echo "        permission gate (identity/slug guards, platform-admin short-circuit, 404s)"
echo "        are not shadowed; Casbin only governs RequirePermission(resource, action)."

# --- regression-mode gate ---
if [ "$REGRESSION_MODE" = "1" ]; then
  echo
  echo "== REGRESSION GATE =="
  DIV_AFTER="$(snapshot_divergences)"
  if [ -z "$DIV_AFTER" ]; then
    echo "  FAIL: could not read /metrics at $BASE — cannot verify divergences." >&2
    exit 2
  fi
  NEW=$((DIV_AFTER - DIV_BEFORE))
  echo "  divergences before=$DIV_BEFORE after=$DIV_AFTER new=$NEW"
  if [ "$NEW" -gt 0 ]; then
    echo "  FAIL: Casbin diverged from the enforced decision on $NEW request(s) during this sweep." >&2
    echo "        Offending counters (cumulative):" >&2
    curl -s "$BASE/metrics" | grep -E "^maagi_authz_shadow_divergences_total" | sed 's/^/          /' >&2
    echo "        current=true,casbin=false = would-be 403 (lock-out); reverse = over-grant." >&2
    exit 1
  fi
  echo "  PASS: no new Casbin/enforced divergences across ${total} probed requests."
fi
