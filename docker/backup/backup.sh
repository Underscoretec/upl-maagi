#!/bin/bash
# One backup run: roles and grants, then each database, checked and uploaded to
# S3 under one folder per run (<prefix>/<UTC timestamp>/). Exits non-zero on any
# failure and records the outcome for the container healthcheck.
set -euo pipefail

STATE_DIR=/var/lib/backup
mkdir -p "$STATE_DIR"

log() { echo "[$(date -u +%Y-%m-%dT%H:%M:%SZ)] $*"; }

fail() {
  log "BACKUP FAILED: $*"
  date -u +%s > "$STATE_DIR/last_failure"
  exit 1
}
trap 'fail "unexpected error on line $LINENO"' ERR

# cron starts jobs with an empty environment: load the settings the entrypoint
# captured at container start.
if [ -f /etc/backup/env ]; then
  # shellcheck disable=SC1091
  . /etc/backup/env
fi

# Vault Agent renews the dynamic database credentials and re-renders this file;
# read it on every run so a long-running container never uses expired ones.
CREDS_FILE="${BACKUP_CREDS_FILE:-/vault/secrets/backup/backup-dynamic-creds.env}"
if [ -f "$CREDS_FILE" ]; then
  set -a
  # shellcheck disable=SC1090
  . "$CREDS_FILE"
  set +a
fi

: "${POSTGRES_HOST:?POSTGRES_HOST is required}"
: "${POSTGRES_USER:?POSTGRES_USER is required (from ${CREDS_FILE})}"
: "${S3_BUCKET:?S3_BUCKET is required}"
: "${AWS_ACCESS_KEY_ID:?AWS_ACCESS_KEY_ID is required}"
: "${AWS_SECRET_ACCESS_KEY:?AWS_SECRET_ACCESS_KEY is required}"

export PGHOST="$POSTGRES_HOST" PGPORT="${POSTGRES_PORT:-5432}"
export PGUSER="$POSTGRES_USER" PGPASSWORD="${POSTGRES_PASSWORD:-}"
export AWS_DEFAULT_REGION="${S3_REGION:-us-east-1}"

DATABASES="${POSTGRES_DATABASES:-${POSTGRES_DATABASE:-maagi_db}}"
S3_PREFIX="${S3_PREFIX:-backups}"
RUN_ID=$(date -u +%Y%m%dT%H%M%SZ)
S3_RUN="s3://${S3_BUCKET}/${S3_PREFIX}/${RUN_ID}"
S3_ARGS=()
if [ -n "${S3_ENDPOINT:-}" ]; then
  S3_ARGS+=(--endpoint-url "$S3_ENDPOINT")
fi

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

log "Backup ${RUN_ID} starting: databases [${DATABASES}] on ${PGHOST} as ${PGUSER} → ${S3_RUN}/"

# Roles and grants (no passwords: those live in Vault and are re-created by it).
pg_dumpall --globals-only --no-role-passwords --database=postgres \
  | gzip > "$WORK/globals.sql.gz" || fail "pg_dumpall --globals-only"
log "globals.sql.gz: $(stat -c %s "$WORK/globals.sql.gz") bytes"

for db in $DATABASES; do
  out="$WORK/${db}.dump"
  pg_dump --dbname="$db" --format=custom --no-owner --no-acl --file="$out" \
    || fail "pg_dump ${db}"
  # The archive must be readable by pg_restore; an empty table of contents means
  # nothing was dumped.
  entries=$(pg_restore --list "$out" | grep -cv '^;' || true)
  [ "$entries" -gt 0 ] || fail "pg_restore --list ${db}: empty archive"
  log "${db}.dump: $(stat -c %s "$out") bytes, ${entries} archive entries"
done

for f in "$WORK"/*; do
  name=$(basename "$f")
  aws s3 cp --only-show-errors "$f" "${S3_RUN}/${name}" "${S3_ARGS[@]}" \
    || fail "upload ${name}"
  remote=$(aws s3 ls "${S3_RUN}/${name}" "${S3_ARGS[@]}" | awk '{print $3}')
  [ "$remote" = "$(stat -c %s "$f")" ] || fail "upload ${name}: size mismatch (local $(stat -c %s "$f"), remote ${remote:-none})"
done
log "Uploaded $(ls "$WORK" | wc -l) files to ${S3_RUN}/"

# Retention: delete run folders older than BACKUP_KEEP_DAYS (folder names start
# with their UTC date, so they compare as numbers).
KEEP_DAYS="${BACKUP_KEEP_DAYS:-30}"
if [ "$KEEP_DAYS" -gt 0 ]; then
  cutoff=$(date -u -d "@$(( $(date -u +%s) - KEEP_DAYS * 86400 ))" +%Y%m%d)
  aws s3 ls "s3://${S3_BUCKET}/${S3_PREFIX}/" "${S3_ARGS[@]}" \
    | awk '$1 == "PRE" {print $2}' | while read -r folder; do
      day=${folder:0:8}
      if [[ "$day" =~ ^[0-9]{8}$ ]] && [ "$day" -lt "$cutoff" ]; then
        log "Retention: deleting ${folder} (older than ${KEEP_DAYS} days)"
        aws s3 rm --recursive --only-show-errors "s3://${S3_BUCKET}/${S3_PREFIX}/${folder}" "${S3_ARGS[@]}"
      fi
    done
fi

date -u +%s > "$STATE_DIR/last_success"
log "Backup ${RUN_ID} complete."
