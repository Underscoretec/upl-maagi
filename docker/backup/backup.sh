#!/bin/bash
set -euo pipefail

: "${POSTGRES_HOST:?POSTGRES_HOST is required}"
: "${POSTGRES_DATABASE:?POSTGRES_DATABASE is required}"
: "${POSTGRES_USER:?POSTGRES_USER is required}"
: "${S3_BUCKET:?S3_BUCKET is required}"

S3_PREFIX="${S3_PREFIX:-backups}"
TIMESTAMP=$(date +%Y%m%dT%H%M%S)
FILENAME="${POSTGRES_DATABASE}_${TIMESTAMP}.sql.gz"
S3_PATH="s3://${S3_BUCKET}/${S3_PREFIX}/${FILENAME}"

echo "[$(date)] Starting backup of ${POSTGRES_DATABASE}..."

# Run pg_dump and compress
export PGPASSWORD="${POSTGRES_PASSWORD:-}"
pg_dump -h "$POSTGRES_HOST" -p "${POSTGRES_PORT:-5432}" -U "$POSTGRES_USER" \
  -d "$POSTGRES_DATABASE" --no-owner --no-acl | gzip > "/tmp/${FILENAME}"

FILESIZE=$(stat -c%s "/tmp/${FILENAME}" 2>/dev/null || stat -f%z "/tmp/${FILENAME}")
echo "[$(date)] Backup created: ${FILENAME} ($(numfmt --to=iec ${FILESIZE} 2>/dev/null || echo "${FILESIZE} bytes"))"

# Configure S3 endpoint for non-AWS providers
S3_ENDPOINT_FLAG=""
if [ -n "${S3_ENDPOINT:-}" ]; then
  S3_ENDPOINT_FLAG="--endpoint-url ${S3_ENDPOINT}"
fi

# Upload to S3
echo "[$(date)] Uploading to ${S3_PATH}..."
aws s3 cp "/tmp/${FILENAME}" "${S3_PATH}" \
  --region "${S3_REGION:-us-east-1}" \
  ${S3_ENDPOINT_FLAG}

echo "[$(date)] Upload complete."
rm -f "/tmp/${FILENAME}"

# Cleanup old backups
KEEP_DAYS="${BACKUP_KEEP_DAYS:-30}"
if [ "$KEEP_DAYS" -gt 0 ]; then
  echo "[$(date)] Cleaning up backups older than ${KEEP_DAYS} days..."
  CUTOFF=$(date -d "-${KEEP_DAYS} days" +%Y%m%d 2>/dev/null || date -v-${KEEP_DAYS}d +%Y%m%d)

  aws s3 ls "s3://${S3_BUCKET}/${S3_PREFIX}/" \
    --region "${S3_REGION:-us-east-1}" \
    ${S3_ENDPOINT_FLAG} | while read -r line; do
    FILE=$(echo "$line" | awk '{print $4}')
    # Extract date from filename: dbname_YYYYMMDDTHHmmss.sql.gz
    FILE_DATE=$(echo "$FILE" | grep -oP '\d{8}T' | tr -d 'T' || true)
    if [ -n "$FILE_DATE" ] && [ "$FILE_DATE" -lt "$CUTOFF" ]; then
      echo "  Deleting old backup: ${FILE}"
      aws s3 rm "s3://${S3_BUCKET}/${S3_PREFIX}/${FILE}" \
        --region "${S3_REGION:-us-east-1}" \
        ${S3_ENDPOINT_FLAG}
    fi
  done
fi

echo "[$(date)] Backup complete."
