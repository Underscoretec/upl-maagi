#!/bin/bash
set -euo pipefail

# Configure AWS CLI for S3-compatible storage
export AWS_ACCESS_KEY_ID="${S3_ACCESS_KEY_ID:?S3_ACCESS_KEY_ID is required}"
export AWS_SECRET_ACCESS_KEY="${S3_SECRET_ACCESS_KEY:?S3_SECRET_ACCESS_KEY is required}"
export AWS_DEFAULT_REGION="${S3_REGION:-us-east-1}"

# cron starts jobs with an empty environment, so capture the settings the job
# needs. Database credentials are left out on purpose: backup.sh reads the
# Vault-rendered file on every run, because the dynamic ones expire.
mkdir -p /etc/backup /var/lib/backup
export -p | grep -E '^declare -x (POSTGRES_HOST|POSTGRES_PORT|POSTGRES_DATABASES?|S3_|AWS_|BACKUP_)' \
  > /etc/backup/env
chmod 600 /etc/backup/env
date -u +%s > /var/lib/backup/started

SCHEDULE="${SCHEDULE:-}"

if [ -z "$SCHEDULE" ]; then
  echo "[$(date)] No SCHEDULE set — running one-time backup."
  exec backup.sh
fi

echo "[$(date)] Backup sidecar started. Schedule: ${SCHEDULE}"
echo "[$(date)] Databases: ${POSTGRES_DATABASES:-${POSTGRES_DATABASE:-maagi_db}} @ ${POSTGRES_HOST:-?} → s3://${S3_BUCKET:-?}/${S3_PREFIX:-backups}/<run>/"

# Job output goes to the container's stdout/stderr so `docker logs` keeps it.
echo "${SCHEDULE} /usr/local/bin/backup.sh > /proc/1/fd/1 2> /proc/1/fd/2" > /etc/crontabs/root

# Run crond in foreground
exec crond -f -l 2
