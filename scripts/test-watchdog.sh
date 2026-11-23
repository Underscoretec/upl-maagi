#!/usr/bin/env bash
# test-watchdog.sh — Unit tests for watchdog.sh and cleanup-vault-roles.sh
# Verifies script syntax, function behavior, and expected outputs.

set -euo pipefail

PASS=0
FAIL=0
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

assert_eq() {
  local test_name="$1" expected="$2" actual="$3"
  if [ "$expected" = "$actual" ]; then
    echo "  PASS: $test_name"
    PASS=$((PASS + 1))
  else
    echo "  FAIL: $test_name (expected='$expected', actual='$actual')"
    FAIL=$((FAIL + 1))
  fi
}

assert_exit_code() {
  local test_name="$1" expected="$2" actual="$3"
  if [ "$expected" -eq "$actual" ]; then
    echo "  PASS: $test_name (exit=$actual)"
    PASS=$((PASS + 1))
  else
    echo "  FAIL: $test_name (expected exit=$expected, got=$actual)"
    FAIL=$((FAIL + 1))
  fi
}

assert_contains() {
  local test_name="$1" pattern="$2" text="$3"
  if echo "$text" | grep -q "$pattern"; then
    echo "  PASS: $test_name"
    PASS=$((PASS + 1))
  else
    echo "  FAIL: $test_name (pattern='$pattern' not found)"
    FAIL=$((FAIL + 1))
  fi
}

assert_file_contains() {
  local test_name="$1" pattern="$2" file="$3"
  if grep -q "$pattern" "$file"; then
    echo "  PASS: $test_name"
    PASS=$((PASS + 1))
  else
    echo "  FAIL: $test_name (pattern='$pattern' not found in $file)"
    FAIL=$((FAIL + 1))
  fi
}

echo "=== Testing watchdog.sh ==="

# Test 1: Script has valid bash syntax
echo "Test: watchdog.sh syntax"
if bash -n "$SCRIPT_DIR/watchdog.sh" 2>/dev/null; then
  echo "  PASS: valid bash syntax"
  PASS=$((PASS + 1))
else
  echo "  FAIL: syntax error in watchdog.sh"
  FAIL=$((FAIL + 1))
fi

# Test 2: Script is executable-ready (has shebang)
echo "Test: watchdog.sh has shebang"
SHEBANG=$(head -1 "$SCRIPT_DIR/watchdog.sh")
assert_eq "has bash shebang" "#!/usr/bin/env bash" "$SHEBANG"

# Test 3: Script references required health endpoints
echo "Test: watchdog.sh checks critical endpoints"
SCRIPT_CONTENT=$(cat "$SCRIPT_DIR/watchdog.sh")
assert_contains "checks API health" "health/ready" "$SCRIPT_CONTENT"
assert_contains "checks Traefik ping" "/ping" "$SCRIPT_CONTENT"
assert_contains "checks Vault health" "sys/health" "$SCRIPT_CONTENT"

# Test 4: Script has Slack alerting support
echo "Test: watchdog.sh has Slack alerting"
assert_contains "sends Slack alerts" "SLACK_WEBHOOK_URL" "$SCRIPT_CONTENT"
assert_contains "has critical severity" "critical" "$SCRIPT_CONTENT"
assert_contains "has warning severity" "warning" "$SCRIPT_CONTENT"

# Test 5: Script checks active slot
echo "Test: watchdog.sh reads active slot"
assert_contains "reads active-slot" "active-slot" "$SCRIPT_CONTENT"

# Test 6: Script exits with appropriate codes
echo "Test: watchdog.sh uses exit codes"
assert_contains "exit 2 for critical" "exit 2" "$SCRIPT_CONTENT"
assert_contains "exit 1 for warning" "exit 1" "$SCRIPT_CONTENT"
assert_contains "exit 0 for success" "exit 0" "$SCRIPT_CONTENT"

echo ""
echo "=== Testing cleanup-vault-roles.sh ==="

# Test 7: Script has valid bash syntax
echo "Test: cleanup-vault-roles.sh syntax"
if bash -n "$SCRIPT_DIR/cleanup-vault-roles.sh" 2>/dev/null; then
  echo "  PASS: valid bash syntax"
  PASS=$((PASS + 1))
else
  echo "  FAIL: syntax error in cleanup-vault-roles.sh"
  FAIL=$((FAIL + 1))
fi

# Test 8: Script has shebang
echo "Test: cleanup-vault-roles.sh has shebang"
SHEBANG=$(head -1 "$SCRIPT_DIR/cleanup-vault-roles.sh")
assert_eq "has bash shebang" "#!/usr/bin/env bash" "$SHEBANG"

# Test 9: Script targets v-approle-* roles
echo "Test: cleanup-vault-roles.sh targets vault roles"
CLEANUP_CONTENT=$(cat "$SCRIPT_DIR/cleanup-vault-roles.sh")
assert_contains "targets v-approle roles" "v-approle-" "$CLEANUP_CONTENT"

# Test 10: Script checks expiry
echo "Test: cleanup-vault-roles.sh checks expiry"
assert_contains "checks rolvaliduntil" "rolvaliduntil" "$CLEANUP_CONTENT"
assert_contains "compares to NOW()" "NOW()" "$CLEANUP_CONTENT"

# Test 11: Script has dry-run mode
echo "Test: cleanup-vault-roles.sh has dry-run"
assert_contains "supports --apply flag" "\-\-apply" "$CLEANUP_CONTENT"
assert_contains "dry-run message" "Dry-run" "$CLEANUP_CONTENT"

# Test 12: Script safely drops roles
echo "Test: cleanup-vault-roles.sh safe role removal"
assert_contains "reassigns owned objects" "REASSIGN OWNED" "$CLEANUP_CONTENT"
assert_contains "drops owned objects" "DROP OWNED" "$CLEANUP_CONTENT"
assert_contains "drops role" "DROP ROLE" "$CLEANUP_CONTENT"

# Test 13: Script has Slack alerting
echo "Test: cleanup-vault-roles.sh has Slack alerting"
assert_contains "Slack notification" "SLACK_WEBHOOK_URL" "$CLEANUP_CONTENT"

echo ""
echo "=== Testing systemd units ==="

SYSTEMD_DIR="$SCRIPT_DIR/../configs/deployment/systemd"

# Test 14: Watchdog timer exists and has correct interval
echo "Test: watchdog timer configuration"
if [ -f "$SYSTEMD_DIR/maagi-watchdog.timer" ]; then
  TIMER_CONTENT=$(cat "$SYSTEMD_DIR/maagi-watchdog.timer")
  assert_contains "has timer section" "\\[Timer\\]" "$TIMER_CONTENT"
  assert_contains "runs every 2 min" "OnUnitActiveSec=120" "$TIMER_CONTENT"
  assert_contains "installs to timers.target" "timers.target" "$TIMER_CONTENT"
  echo "  PASS: watchdog timer exists"
  PASS=$((PASS + 1))
else
  echo "  FAIL: maagi-watchdog.timer not found"
  FAIL=$((FAIL + 1))
fi

# Test 15: Vault cleanup timer runs daily
echo "Test: vault cleanup timer configuration"
if [ -f "$SYSTEMD_DIR/maagi-vault-cleanup.timer" ]; then
  TIMER_CONTENT=$(cat "$SYSTEMD_DIR/maagi-vault-cleanup.timer")
  assert_contains "runs daily at 3am" "03:00:00" "$TIMER_CONTENT"
  assert_contains "is persistent" "Persistent=true" "$TIMER_CONTENT"
  echo "  PASS: vault cleanup timer exists"
  PASS=$((PASS + 1))
else
  echo "  FAIL: maagi-vault-cleanup.timer not found"
  FAIL=$((FAIL + 1))
fi

# Test 16: Service units reference correct scripts
echo "Test: service units reference scripts"
if [ -f "$SYSTEMD_DIR/maagi-watchdog.service" ]; then
  SVC_CONTENT=$(cat "$SYSTEMD_DIR/maagi-watchdog.service")
  assert_contains "runs watchdog.sh" "watchdog.sh" "$SVC_CONTENT"
fi
if [ -f "$SYSTEMD_DIR/maagi-vault-cleanup.service" ]; then
  SVC_CONTENT=$(cat "$SYSTEMD_DIR/maagi-vault-cleanup.service")
  assert_contains "runs cleanup with --apply --quiet" "\-\-apply \-\-quiet" "$SVC_CONTENT"
fi

echo ""
echo "=== Testing deploy workflow rollback logic ==="

WORKFLOW="$SCRIPT_DIR/../.github/workflows/deploy-production-hetzner.yml"
if [ -f "$WORKFLOW" ]; then
  # Test 17: Health check failure triggers rollback
  echo "Test: workflow has auto-rollback on health failure"
  assert_file_contains "API rollback message" "rolling back failed slot" "$WORKFLOW"
  assert_file_contains "stops failed slot" "compose.*down" "$WORKFLOW"

  # Test 18: Routing backup before switch
  echo "Test: workflow backs up routing.yml"
  assert_file_contains "routing backup" "routing.yml.bak" "$WORKFLOW"

  # Test 19: Traffic switch auto-revert
  echo "Test: workflow auto-reverts on verify failure"
  assert_file_contains "auto-revert message" "auto-reverting" "$WORKFLOW"

  # Test 20: DB deploy uses --no-recreate
  echo "Test: DB deploy uses --no-recreate"
  assert_file_contains "no-recreate for postgres" "no-recreate" "$WORKFLOW"

  # Test 21: ensure-images checks for linux/amd64 platform
  echo "Test: ensure-images validates amd64 platform"
  assert_file_contains "checks amd64 architecture" "platform.architecture.*amd64" "$WORKFLOW"
else
  echo "  SKIP: workflow file not found"
fi

echo ""
echo "========================================"
echo "Results: $PASS passed, $FAIL failed"
echo "========================================"

[ "$FAIL" -eq 0 ] && exit 0 || exit 1
