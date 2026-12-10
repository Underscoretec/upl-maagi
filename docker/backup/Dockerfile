# Lightweight PostgreSQL backup sidecar
# Uses pg_dump from the official PostgreSQL 17 Alpine client package
# and AWS CLI for S3-compatible uploads (Hetzner Object Storage, MinIO, etc.)
FROM alpine:3.25

RUN apk add --no-cache \
    postgresql17-client \
    aws-cli \
    bash \
    gzip \
    curl

COPY backup.sh /usr/local/bin/backup.sh
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
COPY healthcheck.sh /usr/local/bin/healthcheck.sh
RUN chmod +x /usr/local/bin/backup.sh /usr/local/bin/entrypoint.sh /usr/local/bin/healthcheck.sh

ENTRYPOINT ["entrypoint.sh"]
