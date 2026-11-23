services:
  postgres:
    image: postgres:${postgres_version}
    container_name: maagi-postgres
    restart: unless-stopped
    environment:
      POSTGRES_DB: ${db_name}
      POSTGRES_USER: ${db_user}
      POSTGRES_PASSWORD: ${db_password}
    ports:
      - "0.0.0.0:5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./init:/docker-entrypoint-initdb.d
    command:
      - "postgres"
      - "-c"
      - "listen_addresses=*"
      - "-c"
      - "max_connections=200"
      - "-c"
      - "shared_buffers=1GB"
      - "-c"
      - "effective_cache_size=3GB"
      - "-c"
      - "maintenance_work_mem=256MB"
      - "-c"
      - "wal_buffers=16MB"
      - "-c"
      - "random_page_cost=1.1"
      - "-c"
      - "effective_io_concurrency=200"
      - "-c"
      - "log_min_duration_statement=1000"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${db_user} -d ${db_name}"]
      interval: 10s
      timeout: 5s
      retries: 5

  # Automated DB backup to Hetzner Object Storage (S3-compatible)
  # Runs on a cron schedule. Manual backup: docker compose exec backup sh backup.sh
  backup:
    image: eeshugerman/postgres-backup-s3:16
    container_name: maagi-db-backup
    restart: unless-stopped
    depends_on:
      postgres:
        condition: service_healthy
    environment:
      POSTGRES_HOST: postgres
      POSTGRES_DATABASE: ${db_name}
      POSTGRES_USER: ${db_user}
      POSTGRES_PASSWORD: ${db_password}
      # Hetzner Object Storage (NOT AWS — S3-compatible endpoint)
      S3_ENDPOINT: ${s3_endpoint}
      S3_REGION: ${s3_region}
      S3_ACCESS_KEY_ID: ${s3_access_key}
      S3_SECRET_ACCESS_KEY: ${s3_secret_key}
      S3_BUCKET: ${s3_backup_bucket}
      S3_PREFIX: backups
      # Schedule and retention
      SCHEDULE: "${backup_schedule}"
      BACKUP_KEEP_DAYS: "${backup_retention}"

volumes:
  postgres_data:
    driver: local
