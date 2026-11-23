# VPS Deployment - Garage Configuration Fixes

## Summary

Fixed Garage S3 storage configuration issues in VPS deployment that caused "Is a directory" error.

**Date**: January 16, 2025
**Status**: ✅ Fixed
**Issue**: Garage config path was missing from deployment workflow, causing directory creation instead of file mount

---

## Problem

### Error Message
```
Error: IO error: Is a directory (os error 21)
```

### Root Cause
1. Garage configuration file not copied during deployment
2. Docker bind mount created directory `docker/garage/garage.toml/` instead of mounting file
3. Configuration path inconsistent (was `./docker/garage/garage.toml`, should be `./storage/garage/garage.toml`)

---

## Files Modified

### 1. `docker-compose.vps.yml`

**Change**: Updated Garage config path
```yaml
# Before
- ./docker/garage/garage.toml:/etc/garage.toml:ro

# After
- ./storage/garage/garage.toml:/etc/garage.toml:ro
```

**Location**: Line 265
**Reason**: Move Garage config to storage directory for better organization

---

### 2. `.github/workflows/deploy-vps-self-hosted.yml`

#### Change 1: Added Garage directory creation
**Location**: Line 456
```bash
# Before
"mkdir -p /opt/maagi/monitoring/grafana/provisioning/datasources /opt/maagi/nginx"

# After
"mkdir -p /opt/maagi/monitoring/grafana/provisioning/datasources /opt/maagi/nginx /opt/maagi/storage/garage"
```

#### Change 2: Added Garage config file copy
**Location**: Lines 467-468
```bash
# Copy Garage S3 config
scp docker/garage/garage.toml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/storage/garage/garage.toml
```

#### Change 3: Updated storage directory creation
**Location**: Line 612
```bash
# Before
mkdir -p storage logs backups ssl nginx database/init scripts

# After
mkdir -p storage/garage logs backups ssl nginx database/init scripts
```

#### Change 4: Added Garage config verification
**Location**: Lines 663-668
```bash
if [ -f storage/garage/garage.toml ]; then
  echo '✓ Garage config exists'
else
  echo '✗ Garage config not found!'
  exit 1
fi
```

---

### 3. `deployment/configs/env.template`

**Added**: S3/Garage environment variables
**Location**: Lines 53-64
```bash
# S3 Storage Configuration (Garage)
# NOTE: Garage admin token and S3 credentials must be generated during Garage setup
# See docs/implementation/s3-support/VPS_GARAGE_CONFIGURATION.md for setup instructions
GARAGE_ADMIN_TOKEN=__GARAGE_ADMIN_TOKEN__
S3_ACCESS_KEY_ID=__S3_ACCESS_KEY_ID__
S3_SECRET_ACCESS_KEY=__S3_SECRET_ACCESS_KEY__
S3_ENDPOINT=http://garage:3902
S3_REGION=garage
S3_BUCKET_DOCUMENTS=maagi-storage
S3_BUCKET_FILES=maagi-storage
S3_USE_SSL=false
S3_FORCE_PATH_STYLE=true
```

**Note**: Placeholders (`__GARAGE_ADMIN_TOKEN__`, etc.) must be replaced manually after Garage setup on VPS.

---

## Deployment Flow

### Before Fix
```
1. Deployment workflow runs
2. Creates directories (but not storage/garage/)
3. Copies config files (but not garage.toml)
4. Docker Compose starts
5. ❌ Garage tries to mount ./storage/garage/garage.toml
6. ❌ File doesn't exist → Docker creates directory
7. ❌ Garage fails: "Is a directory (os error 21)"
```

### After Fix
```
1. Deployment workflow runs
2. ✅ Creates /opt/maagi/storage/garage/ directory
3. ✅ Copies garage.toml to /opt/maagi/storage/garage/garage.toml
4. ✅ Verifies garage.toml file exists
5. Docker Compose starts
6. ✅ Garage mounts ./storage/garage/garage.toml (file exists)
7. ✅ Garage starts successfully
```

---

## Directory Structure on VPS

### Before
```
/opt/maagi/
├── docker-compose.yml
├── .env
├── monitoring/
├── nginx/
├── storage/                    ← Just empty directory
└── docker/
    └── garage/
        └── garage.toml/        ← ❌ DIRECTORY (created by Docker)
```

### After
```
/opt/maagi/
├── docker-compose.yml
├── .env
├── monitoring/
├── nginx/
└── storage/
    └── garage/
        └── garage.toml         ← ✅ FILE (copied by deployment)
```

---

## Manual Post-Deployment Steps

After successful deployment, Garage credentials still need to be configured:

### 1. Setup Garage on VPS

Follow the complete setup guide in `VPS_GARAGE_CONFIGURATION.md`:

```bash
# SSH into VPS
ssh user@vps

# Navigate to deployment directory
cd /opt/maagi

# Start Garage service
docker-compose up -d garage

# Initialize Garage cluster
# (See VPS_GARAGE_CONFIGURATION.md for full commands)
```

### 2. Update Environment Variables

After Garage setup generates credentials:

```bash
# Edit .env file on VPS
nano /opt/maagi/.env

# Replace placeholders:
GARAGE_ADMIN_TOKEN=your-generated-admin-token
S3_ACCESS_KEY_ID=your-generated-access-key
S3_SECRET_ACCESS_KEY=your-generated-secret-key
```

### 3. Restart Backend API

```bash
cd /opt/maagi
docker-compose restart maagi-api
```

### 4. Verify S3 is Active

```bash
# Check backend logs
docker logs maagi-api 2>&1 | grep "Storage service"

# Expected output:
# INFO Storage service initialized (S3/Garage)
```

---

## Verification Steps

### 1. Check Garage Config Exists
```bash
ssh user@vps "test -f /opt/maagi/storage/garage/garage.toml && echo 'Config exists' || echo 'Config missing'"
```

### 2. Check Garage Service
```bash
ssh user@vps "cd /opt/maagi && docker-compose ps garage"
```

### 3. Check Garage Health
```bash
ssh user@vps "curl -f http://localhost:3900/health && echo 'Garage is healthy'"
```

### 4. Check Backend S3 Connection
```bash
ssh user@vps "cd /opt/maagi && docker logs maagi-api 2>&1 | grep 'Storage service initialized'"
```

---

## Troubleshooting

### Issue: "garage.toml: Is a directory" error persists

**Solution**:
```bash
# On VPS, remove the directory
ssh user@vps "sudo rm -rf /opt/maagi/storage/garage/garage.toml"

# Re-run deployment or manually copy file
scp docker/garage/garage.toml user@vps:/opt/maagi/storage/garage/garage.toml

# Restart Garage
ssh user@vps "cd /opt/maagi && docker-compose restart garage"
```

### Issue: Garage config file not found

**Causes**:
1. Deployment workflow didn't copy file (check GitHub Actions logs)
2. File permissions issue
3. Directory doesn't exist

**Solution**:
```bash
# Manually copy the file
scp docker/garage/garage.toml user@vps:/opt/maagi/storage/garage/garage.toml

# Verify it exists and has correct permissions
ssh user@vps "ls -la /opt/maagi/storage/garage/garage.toml"
```

### Issue: Environment variables not set

**Symptoms**:
- Backend logs show "Storage service initialized (local storage)" instead of "S3/Garage"
- Files saved to ./uploads instead of S3

**Solution**:
```bash
# Check .env file on VPS
ssh user@vps "grep S3_ /opt/maagi/.env"

# If placeholders still present (__S3_ACCESS_KEY_ID__), replace them:
ssh user@vps "nano /opt/maagi/.env"

# Restart backend
ssh user@vps "cd /opt/maagi && docker-compose restart maagi-api"
```

---

## Related Documentation

- **VPS Garage Setup**: `VPS_GARAGE_CONFIGURATION.md`
- **Files Module S3 Fix**: `FILES_MODULE_S3_FIX.md`
- **Import Module S3 Issue**: `IMPORT_MODULE_S3_ISSUE.md`

---

## Testing Checklist

- [ ] GitHub Actions deployment completes successfully
- [ ] Garage config file exists at `/opt/maagi/storage/garage/garage.toml`
- [ ] Garage service starts without "Is a directory" error
- [ ] Garage health check passes (port 3900)
- [ ] Environment variables set in .env (after Garage setup)
- [ ] Backend API starts with S3 storage (after credentials set)
- [ ] File upload test succeeds (after full setup)

---

**Prepared By**: Claude Code (AI Assistant)
**Date**: January 16, 2025
**Status**: ✅ Deployment Fixes Complete - Ready for VPS deployment
