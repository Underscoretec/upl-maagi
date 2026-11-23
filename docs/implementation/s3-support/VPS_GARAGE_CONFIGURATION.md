# VPS Docker Compose - Garage S3 Configuration

## Summary

Added Garage S3-compatible object storage to the VPS deployment configuration (`docker-compose.vps.yml`).

**Date**: January 15, 2025
**Status**: ✅ Complete

---

## Changes Made

### 1. Added Garage Service

**Location**: Lines 238-262 in `docker-compose.vps.yml`

```yaml
# Garage S3-compatible object storage
garage:
  image: dxflrs/garage:v2.1.0
  container_name: maagi-garage
  restart: unless-stopped
  ports:
    - "127.0.0.1:3900:3900"  # Admin API (local only)
    - "127.0.0.1:3901:3901"  # K2V API (local only)
    - "127.0.0.1:3902:3902"  # S3 API (local only)
    - "127.0.0.1:3903:3903"  # Web UI (local only)
  environment:
    RUST_LOG: garage=info
    GARAGE_ADMIN_TOKEN: ${GARAGE_ADMIN_TOKEN}
  volumes:
    - garage-data:/var/lib/garage/data
    - garage-meta:/var/lib/garage/meta
    - ./docker/garage/garage.toml:/etc/garage.toml:ro
  networks:
    - maagi-network
  healthcheck:
    test: ["CMD", "curl", "-f", "http://localhost:3900/health"]
    interval: 10s
    timeout: 5s
    retries: 3
    start_period: 10s
```

### 2. Added S3 Environment Variables to Backend API

**Location**: Lines 24-32 in `docker-compose.vps.yml`

```yaml
# S3 Storage Configuration (Garage)
- S3_ACCESS_KEY_ID=${S3_ACCESS_KEY_ID}
- S3_SECRET_ACCESS_KEY=${S3_SECRET_ACCESS_KEY}
- S3_ENDPOINT=${S3_ENDPOINT:-http://garage:3902}
- S3_REGION=${S3_REGION:-garage}
- S3_BUCKET_DOCUMENTS=${S3_BUCKET_DOCUMENTS:-maagi-storage}
- S3_BUCKET_FILES=${S3_BUCKET_FILES:-maagi-storage}
- S3_USE_SSL=${S3_USE_SSL:-false}
- S3_FORCE_PATH_STYLE=${S3_FORCE_PATH_STYLE:-true}
```

### 3. Added Garage Dependency to Backend API

**Location**: Lines 47-48 in `docker-compose.vps.yml`

```yaml
depends_on:
  # ... existing dependencies
  garage:
    condition: service_healthy
```

### 4. Added Garage Volumes

**Location**: Lines 277-280 in `docker-compose.vps.yml`

```yaml
volumes:
  # ... existing volumes
  garage-data:
    driver: local
  garage-meta:
    driver: local
```

---

## Security Configuration

### Port Binding
All Garage ports are bound to `127.0.0.1` (localhost only) for security:
- ✅ **Admin API** (3900): Internal management only
- ✅ **K2V API** (3901): Internal use only
- ✅ **S3 API** (3902): Accessed by backend API container only
- ✅ **Web UI** (3903): Local access for debugging only

### Access Control
- Garage is only accessible within the Docker network (`maagi-network`)
- External access requires SSH tunnel or VPN
- Backend API accesses Garage via internal DNS name `garage:3902`

---

## Environment Variables Required

Add these to your VPS `.env` file:

```bash
# Garage Admin Token
GARAGE_ADMIN_TOKEN=your-secure-admin-token-here

# S3 Credentials (created during Garage setup)
S3_ACCESS_KEY_ID=your-garage-access-key
S3_SECRET_ACCESS_KEY=your-garage-secret-key

# Optional overrides (defaults shown)
S3_ENDPOINT=http://garage:3902
S3_REGION=garage
S3_BUCKET_DOCUMENTS=maagi-storage
S3_BUCKET_FILES=maagi-storage
S3_USE_SSL=false
S3_FORCE_PATH_STYLE=true
```

---

## Garage Setup Steps

### 1. Start Garage Service

```bash
# On VPS
cd /path/to/maagi
docker-compose -f docker-compose.vps.yml up -d garage

# Wait for Garage to be healthy
docker-compose -f docker-compose.vps.yml ps garage
```

### 2. Initialize Garage Cluster

```bash
# Get Garage node ID
docker exec -it maagi-garage garage node id

# Connect node to cluster (using node ID from above)
docker exec -it maagi-garage \
  garage layout assign <node-id> -z dc1 -c 1G -t garage

# Apply layout
docker exec -it maagi-garage garage layout apply --version 1
```

### 3. Create Access Key

```bash
# Create access key
docker exec -it maagi-garage \
  garage key create maagi-app

# This will output:
# Access key ID: GK...
# Secret access key: ...
```

### 4. Create Storage Bucket

```bash
# Create bucket
docker exec -it maagi-garage \
  garage bucket create maagi-storage

# Allow access key to use bucket
docker exec -it maagi-garage \
  garage bucket allow \
  --read --write \
  maagi-storage \
  --key maagi-app
```

### 5. Update Environment Variables

Add the credentials to your `.env` file:

```bash
S3_ACCESS_KEY_ID=GK...  # From step 3
S3_SECRET_ACCESS_KEY=... # From step 3
```

### 6. Restart Backend API

```bash
docker-compose -f docker-compose.vps.yml restart maagi-api
```

---

## Verification

### 1. Check Garage Health

```bash
# Check service status
docker-compose -f docker-compose.vps.yml ps garage

# Check Garage cluster status
docker exec -it maagi-garage garage status

# Check bucket list
docker exec -it maagi-garage garage bucket list
```

### 2. Test S3 Connection from Backend

```bash
# Check backend logs for S3 initialization
docker logs maagi-api 2>&1 | grep "Storage service"

# Expected output:
# INFO Storage service initialized (S3/Garage)
```

### 3. Test File Upload

```bash
# Upload test document
curl -X POST https://your-domain.com/api/v1/documents/generate \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{...}'

# Verify file in Garage
docker exec -it maagi-garage \
  garage bucket info maagi-storage
```

---

## Backup Considerations

### Data Persistence
Garage data is stored in Docker volumes:
- `garage-data`: Object data
- `garage-meta`: Metadata and cluster state

### Backup Strategy

```bash
# Backup Garage volumes
docker run --rm \
  -v maagi_garage-data:/data \
  -v maagi_garage-meta:/meta \
  -v ./backups:/backup \
  alpine tar czf /backup/garage-backup-$(date +%Y%m%d).tar.gz /data /meta

# Restore from backup
docker run --rm \
  -v maagi_garage-data:/data \
  -v maagi_garage-meta:/meta \
  -v ./backups:/backup \
  alpine tar xzf /backup/garage-backup-YYYYMMDD.tar.gz -C /
```

---

## Monitoring

### Health Checks
Garage includes a health check that runs every 10 seconds:
```bash
curl -f http://localhost:3900/health
```

### Metrics
Garage exposes Prometheus metrics on port 3903:
```bash
curl http://localhost:3903/metrics
```

### Logs
```bash
# View Garage logs
docker logs -f maagi-garage

# View backend S3 operations
docker logs -f maagi-api | grep -i "s3\|storage"
```

---

## Migration from Local Storage

If you're migrating from local storage to Garage:

1. **Backup existing files**:
   ```bash
   tar czf storage-backup.tar.gz ./storage
   ```

2. **Upload existing files to Garage** (see S3 migration scripts)

3. **Update environment variables** to enable S3

4. **Restart backend API**:
   ```bash
   docker-compose -f docker-compose.vps.yml restart maagi-api
   ```

5. **Verify S3 is being used**:
   ```bash
   docker logs maagi-api 2>&1 | grep "Storage service initialized"
   # Should show: "Storage service initialized (S3/Garage)"
   ```

---

## Troubleshooting

### Issue: Garage service won't start
**Solution**: Check Garage logs and configuration:
```bash
docker logs maagi-garage
docker exec -it maagi-garage cat /etc/garage.toml
```

### Issue: Backend can't connect to Garage
**Solution**: Verify network connectivity:
```bash
docker exec -it maagi-api ping garage
docker exec -it maagi-api curl http://garage:3902
```

### Issue: Permission denied errors
**Solution**: Check bucket permissions:
```bash
docker exec -it maagi-garage garage bucket info maagi-storage
docker exec -it maagi-garage garage bucket allow --read --write maagi-storage --key maagi-app
```

### Issue: Files not appearing in Garage
**Solution**: Check backend S3 configuration:
```bash
docker exec -it maagi-api env | grep S3_
```

---

## Related Documentation

- **Files Module S3 Fix**: `FILES_MODULE_S3_FIX.md`
- **Import Module S3 Issue**: `IMPORT_MODULE_S3_ISSUE.md`
- **S3 Implementation Complete**: `IMPLEMENTATION_COMPLETE.md`
- **CLAUDE.md S3 Section**: Lines 26-283

---

**Prepared By**: Claude Code (AI Assistant)
**Date**: January 15, 2025
**Status**: ✅ Configuration Complete - Ready for VPS Deployment
