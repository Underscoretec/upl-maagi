#!/usr/bin/env bash
# =============================================================================
# Config consolidation — readiness check for the GATED drops (CFG.3c / 5c / C3.5)
# =============================================================================
#
# READ-ONLY. Runs SELECT-only queries against one environment's Postgres and
# reports whether the consolidated config.* stores are populated enough that the
# irreversible blob/old-table drops would NOT lose data. Safe to run in prod.
#
# The three gated drops this gates:
#   CFG.3c  drop tenant.organizations.settings  (+ dead tenant.tenant_settings)
#           → needs config.tenant_settings populated for every tenant that holds
#             real L2 config (the "all-tenants decomposition rollout").
#   CFG.5c  repoint /config/history + /config/rollback old tenant.* → config.*,
#           then drop the old version tables
#           → needs the NEW config.*_versions tables populated (else history
#             reads come back empty after the repoint).
#   C3.5    drop rental.leases.settings
#           → needs config.entity_configs populated (delta form) from the
#             re-import.
#
# WHAT THIS PROVES — and what it does NOT:
#   It is a COARSE operational gate. It confirms the stores are populated and the
#   new version tables are active. It does NOT prove per-key value equivalence
#   between store and blob: the blob is struct-tag-keyed and the canonical-key
#   mapping + echo-suppression (a value equal to the inherited parent is
#   intentionally NOT stored) both live in Go. Per-key equivalence is established
#   by (a) the sharedcfg integration suite (overlay/decompose/dual-write) and
#   (b) running the decomposition rollout for every tenant through that proven
#   code. Treat a GREEN here as "no obvious data-loss gap"; treat any RED as a
#   hard blocker.
#
# Usage:
#   bash scripts/ops/check-config-consolidation-readiness.sh
#   PG_CONTAINER=maagi-postgres-staging bash scripts/ops/check-config-consolidation-readiness.sh
#
# Env (defaults = local dev):
#   PG_CONTAINER   container running Postgres          (default: maagi-postgres-dev)
#   PG_USER        psql role                           (default: maagi_user)
#   PG_DB          database                            (default: maagi_db)
#   CONTAINER_CMD  podman | docker                     (default: auto-detect)
#   PGPASSWORD     password, if the role needs one     (passed into the container)
#   PSQL           full psql command override; if set, CONTAINER_CMD/PG_CONTAINER
#                  are ignored, e.g. PSQL="psql 'postgresql://user:pw@host:5432/db'"
#
# Exit code: 0 = no hard blocker (review WARN/notes); 1 = at least one RED gate;
#            2 = could not connect / config schema not deployed.
# =============================================================================

set -uo pipefail

PG_CONTAINER="${PG_CONTAINER:-maagi-postgres-dev}"
PG_USER="${PG_USER:-maagi_user}"
PG_DB="${PG_DB:-maagi_db}"

# Container runtime — fully agnostic. Honor an explicit CONTAINER_CMD (or PSQL bypass);
# otherwise pick whichever of docker/podman can actually exec PG_CONTAINER (so dev=podman
# and prod=docker both just work with no flag). Falls back to the first installed runtime
# for a clear error if neither can reach the container.
CONTAINER_CMD="${CONTAINER_CMD:-}"
if [[ -z "$CONTAINER_CMD" && -z "${PSQL:-}" ]]; then
  for _c in docker podman; do
    command -v "$_c" >/dev/null 2>&1 || continue
    [[ -z "$CONTAINER_CMD" ]] && CONTAINER_CMD="$_c"            # first installed = fallback
    if "$_c" exec "$PG_CONTAINER" true >/dev/null 2>&1; then CONTAINER_CMD="$_c"; break; fi
  done
  CONTAINER_CMD="${CONTAINER_CMD:-docker}"
fi

# q <sql> → single scalar (read-only). stderr is NOT suppressed here so callers can
# surface failures; numeric gathers use qn() which tolerates errors.
q() {
  local sql="$1"
  if [[ -n "${PSQL:-}" ]]; then
    eval "$PSQL -tA -c \"\$sql\""
  else
    "$CONTAINER_CMD" exec ${PGPASSWORD:+-e PGPASSWORD="$PGPASSWORD"} "$PG_CONTAINER" \
      psql -U "$PG_USER" -d "$PG_DB" -tA -c "$sql"
  fi
}

# qn <sql> → integer (0 when empty/error). Robust against missing tables + whitespace.
qn() { local v; v="$(q "$1" 2>/dev/null | tr -cd '0-9')"; echo "${v:-0}"; }

# ----- colors (fall back to plain when not a tty) -----
if [[ -t 1 ]]; then R="\033[31m"; G="\033[32m"; Y="\033[33m"; B="\033[1m"; D="\033[2m"; X="\033[0m"
else R=""; G=""; Y=""; B=""; D=""; X=""; fi

RED_COUNT=0
pass(){ echo -e "  ${G}✔ PASS${X}  $1"; }
warn(){ echo -e "  ${Y}▲ WARN${X}  $1"; }
fail(){ echo -e "  ${R}✘ RED ${X}  $1"; RED_COUNT=$((RED_COUNT+1)); }
note(){ echo -e "  ${D}·${X} $1"; }

# ----- connectivity (surface the real error) -----
probe="$(q 'SELECT 1' 2>&1)"
if [[ "$(printf '%s' "$probe" | tr -cd '0-9')" != "1" ]]; then
  echo -e "${R}${B}Cannot reach Postgres.${X}"
  if [[ -n "${PSQL:-}" ]]; then echo -e "  ${D}using PSQL override${X}"
  else echo -e "  ${D}command:${X} $CONTAINER_CMD exec $PG_CONTAINER psql -U $PG_USER -d $PG_DB …"; fi
  echo -e "  ${D}output:${X}  ${probe:-<empty>}"
  echo    "  hints:"
  echo    "   • wrong runtime? set CONTAINER_CMD=docker  (auto-detected: $CONTAINER_CMD)"
  echo    "   • wrong container name? list them:  $CONTAINER_CMD ps --format '{{.Names}}'"
  echo    "   • role needs a password? export PGPASSWORD=… before running"
  echo    "   • or bypass the container:  PSQL=\"psql 'postgresql://user:pw@host:5432/db'\" bash \$0"
  exit 2
fi

# ----- config schema deployed? (distinguish 'not migrated' from 'empty') -----
HAVE_CFG="$(q "SELECT to_regclass('config.tenant_settings') IS NOT NULL AND to_regclass('config.entity_configs') IS NOT NULL" 2>/dev/null | tr -d '[:space:]')"
if [[ "$HAVE_CFG" != "t" ]]; then
  echo -e "${R}${B}The config.* consolidation schema is not deployed in this env.${X}"
  echo -e "  ${D}config.tenant_settings / config.entity_configs are missing — deploy the build (migrations) here first, then re-run.${X}"
  exit 2
fi

target="${PSQL:+custom DSN}"; target="${target:-$PG_CONTAINER/$PG_DB}"
echo -e "${B}Config consolidation readiness${X}  ·  ${D}$target${X}  ·  ${D}read-only${X}"
echo    "────────────────────────────────────────────────────────────────────"

# ----- gather (read-only; qn → 0 on empty/error) -----
BLOB_TENANTS=$(qn "SELECT count(*) FROM tenant.organizations WHERE settings IS NOT NULL AND settings <> '{}'::jsonb")
L2_ROWS=$(qn "SELECT count(*) FROM config.tenant_settings")
L2_VERS=$(qn "SELECT count(*) FROM config.tenant_settings_versions")
L2_OLD_VERS=$(qn "SELECT count(*) FROM tenant.tenant_settings_versions")

L3_BLOB=$(qn "SELECT count(*) FROM rental.leases WHERE settings IS NOT NULL AND settings <> '{}'::jsonb")
L3_ROWS=$(qn "SELECT count(*) FROM config.entity_configs WHERE entity_type = 'lease'")
L3_VERS=$(qn "SELECT count(*) FROM config.entity_config_versions")

L1_VERS=$(qn "SELECT count(*) FROM config.country_profile_versions")
L1_OLD_VERS=$(qn "SELECT count(*) FROM tenant.regulatory_profile_versions")

# ============================================================================
echo -e "\n${B}CFG.3c — drop tenant.organizations.settings (L2 blob)${X}"
echo -e "  ${D}tenants with blob settings: ${BLOB_TENANTS}   config.tenant_settings rows: ${L2_ROWS}   versions: ${L2_VERS}${X}"
if [[ "$BLOB_TENANTS" -gt 0 && "$L2_ROWS" -eq 0 ]]; then
  fail "L2 store is EMPTY while ${BLOB_TENANTS} tenants hold blob settings — the all-tenants decomposition rollout has not run here. Dropping the blob would lose L2 config."
  note "Remediation: run the decomposition rollout (DecomposeTenantSettings for every tenant) in this env, then re-run."
elif [[ "$L2_ROWS" -gt 0 ]]; then
  warn "L2 store has ${L2_ROWS} row(s). PARTIAL signal: tenants whose values all equal the inherited default legitimately have NO row (echo suppression), so a count < ${BLOB_TENANTS} is expected — this is NOT by itself a problem."
  note "Definitive completeness check: re-run the rollout dry-run — 'decompose-tenant-settings --dry-run'. '0 would change' across all tenants confirms every tenant is fully decomposed and 3c is safe (this coarse row count can't distinguish echo-suppressed from not-yet-decomposed)."
else
  warn "No tenants hold blob settings AND no store rows — nothing to decompose here (fresh env)."
fi

# ============================================================================
echo -e "\n${B}CFG.5c — repoint /config history+rollback, drop old version tables${X}"
echo -e "  ${D}new config.tenant_settings_versions: ${L2_VERS}   old tenant.tenant_settings_versions: ${L2_OLD_VERS}${X}"
echo -e "  ${D}new config.country_profile_versions: ${L1_VERS}   old tenant.regulatory_profile_versions: ${L1_OLD_VERS}${X}"
if [[ "$L2_OLD_VERS" -gt 0 && "$L2_VERS" -eq 0 ]]; then
  fail "New config.tenant_settings_versions is EMPTY while the old table has ${L2_OLD_VERS} rows — repointing /config/history to the new table would return empty L2 history."
  note "Remediation: the decomposition rollout + ongoing dual-writes populate the new versions table. Re-run after the 3c rollout."
else
  pass "New L2 version table is populated (or old is empty) — history repoint will not go blank."
fi
if [[ "$L1_OLD_VERS" -gt 0 && "$L1_VERS" -eq 0 ]]; then
  warn "New config.country_profile_versions is empty while old regulatory has ${L1_OLD_VERS} rows — fine if no country edits yet (CFG.6-country writes populate it); revisit if regulatory history must carry over."
fi

# ============================================================================
echo -e "\n${B}C3.5 — drop rental.leases.settings (L3 blob)${X}"
echo -e "  ${D}leases with blob settings: ${L3_BLOB}   config.entity_configs (lease) rows: ${L3_ROWS}   versions: ${L3_VERS}${X}"
if [[ "$L3_BLOB" -gt 0 && "$L3_ROWS" -eq 0 ]]; then
  fail "L3 store is EMPTY while ${L3_BLOB} leases hold blob settings — re-import has not populated config.entity_configs. Dropping leases.settings would lose L3 config."
  note "Remediation: run the full re-import in this env (repopulates config.entity_configs in delta form), then re-run."
elif [[ "$L3_ROWS" -gt 0 ]]; then
  pass "L3 store populated (${L3_ROWS} delta rows). Delta form: far fewer rows than leases is expected (leases matching defaults store nothing). Confirm via the sharedcfg equivalence tests."
else
  warn "No L3 lease data in this env — C3.5 is trivially safe here (nothing to drop) but can't be validated; rely on an env that has leases (dev/prod)."
fi

# ============================================================================
echo -e "\n────────────────────────────────────────────────────────────────────"
if [[ "$RED_COUNT" -eq 0 ]]; then
  echo -e "${G}${B}No hard blocker.${X} Review WARN/notes, then confirm per-key equivalence via the sharedcfg integration suite + the decomposition-rollout report before the irreversible drops."
  exit 0
else
  echo -e "${R}${B}${RED_COUNT} RED gate(s) — NOT ready for the gated drops in this env.${X} Resolve the remediation(s) above and re-run (per env: dev, staging, prod)."
  exit 1
fi
