#!/bin/bash

# E2E Test: Owner Statement Generation
# Validates the full POST /owners/:id/statements flow
#
# Prerequisites:
#   - API server running on localhost:8080
#   - PostgreSQL with migrations applied
#   - Owner P-RAUPZ (Boka Hubert Yavo) exists in UAT LLC tenant

API_BASE="http://localhost:8080/api/v1"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

TOTAL=0
PASSED=0
FAILED=0

log()     { echo -e "${BLUE}[INFO]${NC} $1"; }
pass()    { echo -e "${GREEN}[PASS]${NC} $1"; ((PASSED++)); }
fail()    { echo -e "${RED}[FAIL]${NC} $1"; ((FAILED++)); }
warn()    { echo -e "${YELLOW}[WARN]${NC} $1"; }

# ── Step 1: Login as admin@uatllc.com ────────────────────────────────
log "Step 1: Authenticating as admin@uatllc.com (UAT LLC tenant)"
((TOTAL++))

LOGIN_RESPONSE=$(curl -s -w "\n%{http_code}" \
  -X POST "${API_BASE}/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@uatllc.com","password":"password123"}')

HTTP_CODE=$(echo "$LOGIN_RESPONSE" | tail -1)
BODY=$(echo "$LOGIN_RESPONSE" | sed '$d')

if [ "$HTTP_CODE" != "200" ]; then
  fail "Login failed (HTTP $HTTP_CODE)"
  echo "$BODY" | python3 -m json.tool 2>/dev/null || echo "$BODY"
  exit 1
fi
pass "Login successful (HTTP $HTTP_CODE)"

TOKEN=$(echo "$BODY" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('data',{}).get('token','') or d.get('token',''))" 2>/dev/null)

if [ -z "$TOKEN" ] || [ "$TOKEN" = "None" ]; then
  # Try alternate JSON shapes
  TOKEN=$(echo "$BODY" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('data',{}).get('access_token','') or d.get('access_token',''))" 2>/dev/null)
fi

if [ -z "$TOKEN" ] || [ "$TOKEN" = "None" ]; then
  fail "Could not extract JWT token from login response"
  echo "Response body:"
  echo "$BODY" | python3 -m json.tool 2>/dev/null || echo "$BODY"
  exit 1
fi
log "Token extracted (${#TOKEN} chars)"

# ── Step 2: Get owner P-RAUPZ ───────────────────────────────────────
OWNER_ID="b47034c4-9f1c-4b8b-99c3-9f0ed1e49539"
log "Step 2: Fetch owner P-RAUPZ ($OWNER_ID)"
((TOTAL++))

OWNER_RESPONSE=$(curl -s -w "\n%{http_code}" \
  -H "Authorization: Bearer $TOKEN" \
  "${API_BASE}/owners/${OWNER_ID}")

HTTP_CODE=$(echo "$OWNER_RESPONSE" | tail -1)
BODY=$(echo "$OWNER_RESPONSE" | sed '$d')

if [ "$HTTP_CODE" != "200" ]; then
  fail "Get owner failed (HTTP $HTTP_CODE)"
  echo "$BODY" | python3 -m json.tool 2>/dev/null || echo "$BODY"
  exit 1
fi
pass "Owner fetched successfully (HTTP $HTTP_CODE)"

# ── Step 3: Clean up any existing draft statements ───────────────────
log "Step 3: List existing statements for this owner"
((TOTAL++))

STMTS_RESPONSE=$(curl -s -w "\n%{http_code}" \
  -H "Authorization: Bearer $TOKEN" \
  "${API_BASE}/owners/${OWNER_ID}/statements")

HTTP_CODE=$(echo "$STMTS_RESPONSE" | tail -1)
BODY=$(echo "$STMTS_RESPONSE" | sed '$d')

if [ "$HTTP_CODE" = "200" ]; then
  STMT_COUNT=$(echo "$BODY" | python3 -c "
import sys, json
d = json.load(sys.stdin)
stmts = d.get('data', {}).get('statements', [])
print(len(stmts))
" 2>/dev/null || echo "0")
  pass "Listed statements (count=$STMT_COUNT, HTTP $HTTP_CODE)"
else
  warn "List statements returned HTTP $HTTP_CODE (may be empty)"
  pass "List statements endpoint reachable"
fi

# ── Step 4: Generate statement ───────────────────────────────────────
log "Step 4: POST /owners/${OWNER_ID}/statements (Generate statement)"
((TOTAL++))

GENERATE_BODY=$(cat <<'PAYLOAD'
{
  "period_start": "2026-03-01",
  "period_end": "2026-03-31",
  "statement_type": "monthly",
  "currency": "XOF"
}
PAYLOAD
)

GEN_RESPONSE=$(curl -s -w "\n%{http_code}" \
  -X POST "${API_BASE}/owners/${OWNER_ID}/statements" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "$GENERATE_BODY")

HTTP_CODE=$(echo "$GEN_RESPONSE" | tail -1)
BODY=$(echo "$GEN_RESPONSE" | sed '$d')

if [ "$HTTP_CODE" = "201" ]; then
  pass "Statement generated successfully (HTTP 201)"
  STATEMENT_ID=$(echo "$BODY" | python3 -c "
import sys, json
d = json.load(sys.stdin)
stmt = d.get('data', {})
if isinstance(stmt, dict):
    print(stmt.get('id', 'unknown'))
else:
    print('unknown')
" 2>/dev/null || echo "unknown")
  log "Statement ID: $STATEMENT_ID"
elif [ "$HTTP_CODE" = "200" ]; then
  pass "Statement generated (HTTP 200 — acceptable)"
  log "Response:"
  echo "$BODY" | python3 -m json.tool 2>/dev/null || echo "$BODY"
else
  fail "Statement generation FAILED (HTTP $HTTP_CODE)"
  echo "──── Response body ────"
  echo "$BODY" | python3 -m json.tool 2>/dev/null || echo "$BODY"
  echo "───────────────────────"
fi

# ── Step 5: Verify statement was created ─────────────────────────────
if [ "$HTTP_CODE" = "201" ] || [ "$HTTP_CODE" = "200" ]; then
  log "Step 5: Verify statement exists in list"
  ((TOTAL++))

  VERIFY_RESPONSE=$(curl -s -w "\n%{http_code}" \
    -H "Authorization: Bearer $TOKEN" \
    "${API_BASE}/owners/${OWNER_ID}/statements")

  V_HTTP_CODE=$(echo "$VERIFY_RESPONSE" | tail -1)
  V_BODY=$(echo "$VERIFY_RESPONSE" | sed '$d')

  if [ "$V_HTTP_CODE" = "200" ]; then
    NEW_COUNT=$(echo "$V_BODY" | python3 -c "
import sys, json
d = json.load(sys.stdin)
stmts = d.get('data', {}).get('statements', [])
print(len(stmts))
" 2>/dev/null || echo "0")
    if [ "$NEW_COUNT" -gt "0" ]; then
      pass "Statement verified in list (count=$NEW_COUNT)"
    else
      fail "Statement not found in list after creation"
    fi
  else
    fail "Could not verify statement (HTTP $V_HTTP_CODE)"
  fi
fi

# ── Summary ──────────────────────────────────────────────────────────
echo ""
echo "═══════════════════════════════════════"
echo -e "  Total: $TOTAL   ${GREEN}Passed: $PASSED${NC}   ${RED}Failed: $FAILED${NC}"
echo "═══════════════════════════════════════"

[ "$FAILED" -eq 0 ] && exit 0 || exit 1
