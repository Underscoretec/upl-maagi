#!/bin/bash
set -euo pipefail

# Configure AWS CLI for S3-compatible storage
export AWS_ACCESS_KEY_ID="${S3_ACCESS_KEY_ID:?S3_ACCESS_KEY_ID is required}"
export AWS_SECRET_ACCESS_KEY="${S3_SECRET_ACCESS_KEY:?S3_SECRET_ACCESS_KEY is required}"
export AWS_DEFAULT_REGION="${S3_REGION:-us-east-1}"

SCHEDULE="${SCHEDULE:-}"

if [ -z "$SCHEDULE" ]; then
  echo "[$(date)] No SCHEDULE set — running one-time backup."
  exec backup.sh
fi

echo "[$(date)] Backup sidecar started. Schedule: ${SCHEDULE}"
echo "[$(date)] Next backup targets: ${POSTGRES_DATABASE:-?}@${POSTGRES_HOST:-?} → s3://${S3_BUCKET:-?}/${S3_PREFIX:-backups}/"

# Write crontab
echo "${SCHEDULE} /usr/local/bin/backup.sh >> /var/log/backup.log 2>&1" > /etc/crontabs/root

# Run crond in foreground
crond -f -l 2
