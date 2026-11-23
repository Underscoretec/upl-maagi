# CI/CD Workflow Quick Reference

**Workflow**: `.github/workflows/deploy-vps-self-hosted.yml`
**Last Updated**: November 2, 2025

---

## TL;DR

Backend and frontend now **build in parallel**. Workflow only builds what changed. Deployment happens when both builds succeed (or skip).

---

## Workflow Jobs

```
┌──────────┐
│ changes  │ (10s) - Detect what changed
└────┬─────┘
     │
     ├──────────────┬──────────────┬────────────┐
     ▼              ▼              ▼            ▼
┌─────────────┐ ┌──────────────┐ ┌─────────┐  │
│test-backend │ │test-frontend │ │security │  │
│   (3-5min)  │ │   (2-4min)   │ │ (2-3min)│  │
└──────┬──────┘ └──────┬───────┘ └─────────┘  │
       │               │                       │
       ▼               ▼                       │
┌──────────────┐ ┌───────────────┐            │
│build-backend │ │build-frontend │            │
│   (4-6min)   │ │   (3-5min)    │            │
└──────┬───────┘ └───────┬───────┘            │
       │                 │                    │
       └────────┬────────┘                    │
                ▼                             ▼
           ┌─────────┐                  (non-blocking)
           │ deploy  │
           │(4-6min) │
           └─────────┘
```

**Total Time:**
- Backend only: ~8-10 min (was ~15-20 min)
- Frontend only: ~6-8 min (was ~15-20 min)
- Both: ~12-15 min (was ~25-30 min)

---

## When Does Each Job Run?

| Job | Condition | Runs When |
|-----|-----------|-----------|
| `changes` | Always | Every push/dispatch |
| `test-backend` | Backend changed | `cmd/`, `internal/`, `go.mod`, `go.sum`, `docker/backend/` changed |
| `test-frontend` | Frontend changed | `frontend/`, `docker/frontend/` changed |
| `security` | Always | Every push (non-blocking) |
| `build-backend` | Backend tests pass | Backend tests pass + backend changed |
| `build-frontend` | Frontend tests pass | Frontend tests pass + frontend changed |
| `deploy` | Both builds OK | Both builds succeed OR skip |

---

## Triggering the Workflow

### Automatic (Push to main)

```bash
git push origin main
```

**Behavior:**
- Skips if only docs changed (`docs/**`, `*.md`)
- Builds ARM64 images by default
- Deploys to production environment

### Manual Dispatch

**Via GitHub UI:**
1. Go to Actions tab
2. Select "Deploy to VPS with Self-Hosted Runner"
3. Click "Run workflow"
4. Choose options:
   - **Environment**: `staging` or `production`
   - **Platform**: `linux/arm64`, `linux/amd64`, or both

**Via GitHub CLI:**
```bash
# Deploy to production (ARM64)
gh workflow run deploy-vps-self-hosted.yml

# Deploy to staging (AMD64)
gh workflow run deploy-vps-self-hosted.yml \
  -f environment=staging \
  -f platform=linux/amd64

# Build for both architectures
gh workflow run deploy-vps-self-hosted.yml \
  -f platform=linux/amd64,linux/arm64
```

---

## Job Status Meanings

| Status | Symbol | Meaning | Deploy Action |
|--------|--------|---------|---------------|
| Success | ✅ | Job ran and passed | ✅ Proceed |
| Skipped | ⏭️ | Job didn't need to run | ✅ Proceed |
| Failure | ❌ | Job ran and failed | ❌ Block |
| Cancelled | 🚫 | Job was cancelled | ❌ Block |

**Examples:**
- ✅ Backend tests pass + Frontend skipped → **Deploy**
- ⏭️ Backend skipped + Frontend tests pass → **Deploy**
- ❌ Backend tests fail + Frontend skipped → **No Deploy**

---

## Common Scenarios

### Scenario 1: Backend Bug Fix

**Files Changed:** `internal/modules/auth/application/services/auth_service.go`

**Workflow Execution:**
```
changes → test-backend → build-backend → deploy
          (3-5 min)     (4-6 min)       (4-6 min)

test-frontend: skipped ⏭️
build-frontend: skipped ⏭️
```

**Total Time:** ~12-17 minutes

---

### Scenario 2: Frontend UI Update

**Files Changed:** `frontend/maagi-ui/src/components/PropertyCard.vue`

**Workflow Execution:**
```
changes → test-frontend → build-frontend → deploy
          (2-4 min)      (3-5 min)        (4-6 min)

test-backend: skipped ⏭️
build-backend: skipped ⏭️
```

**Total Time:** ~10-15 minutes

---

### Scenario 3: Full-Stack Feature

**Files Changed:**
- `internal/modules/property/domain/property.go`
- `frontend/maagi-ui/src/services/propertyService.ts`

**Workflow Execution:**
```
                   ┌─ test-backend (3-5min) ─ build-backend (4-6min) ─┐
changes (10s) ───┤                                                     ├─ deploy (4-6min)
                   └─ test-frontend (2-4min) ─ build-frontend (3-5min) ┘

                   (parallel)                  (parallel)
```

**Total Time:** ~12-17 minutes (not 25-30!)

---

### Scenario 4: Documentation Update

**Files Changed:** `docs/api/openapi.yaml`, `README.md`

**Workflow Execution:**
```
Skipped entirely (paths-ignore match) ⏭️
```

**Total Time:** 0 minutes (no workflow run)

---

## Debugging Failed Workflows

### Test Failures

**Backend Test Failed:**
```bash
# View logs in GitHub Actions UI
# Or run locally:
make test
make test-integration-docker
```

**Frontend Test Failed:**
```bash
cd frontend/maagi-ui
npm run build-only
npm run lint
npm run type-check
```

---

### Build Failures

**Backend Build Failed:**
```bash
# Check Dockerfile syntax
docker build -f docker/backend/Dockerfile .

# Check if dependencies are available
go mod download
go mod verify
```

**Frontend Build Failed:**
```bash
# Check Dockerfile syntax
docker build -f docker/frontend/Dockerfile .

# Verify frontend builds locally
cd frontend/maagi-ui
npm run build
```

---

### Deployment Failures

**View Deployment Logs:**
1. Go to failed workflow run
2. Click on "deploy" job
3. Expand failed step
4. Check error messages

**Common Issues:**

| Error | Likely Cause | Solution |
|-------|--------------|----------|
| "Health check timeout" | Service failed to start | Check container logs |
| "Container exited" | Application crash | Review application logs |
| "SSH connection failed" | Tailscale/VPS issue | Check VPS connectivity |
| "Image pull failed" | Registry auth issue | Check GITHUB_TOKEN |

**Manual Debugging:**
```bash
# Connect to VPS
tailscale ssh <VPS_HOST>

# Check service status
cd /opt/maagi
docker-compose ps

# View logs
docker-compose logs --tail=100 maagi-api
docker-compose logs --tail=100 maagi-frontend

# Check health
curl http://localhost:8080/health
curl http://localhost/health
```

---

## Quick Fixes

### Force Rebuild Everything

```bash
gh workflow run deploy-vps-self-hosted.yml \
  -f environment=production \
  -f platform=linux/arm64
```

Manual dispatch ignores change detection and builds everything.

---

### Skip CI/CD (Emergency Push)

```bash
# Add [skip ci] to commit message
git commit -m "docs: update README [skip ci]"
git push origin main
```

**⚠️ Use Sparingly**: Should only skip for documentation-only changes.

---

### Rollback Failed Deployment

Workflow automatically attempts rollback on failure. If manual rollback needed:

```bash
ssh <VPS_USER>@<VPS_HOST>
cd /opt/maagi
docker-compose down
docker-compose pull  # Get previous images
docker-compose up -d
```

---

## Monitoring

### View Workflow Status

**GitHub UI:**
- Repository → Actions tab
- Click on workflow run to see details
- Green ✅ = all good
- Yellow 🟡 = in progress
- Red ❌ = failure

**GitHub CLI:**
```bash
# List recent runs
gh run list --workflow=deploy-vps-self-hosted.yml

# Watch current run
gh run watch

# View logs
gh run view --log
```

---

### Cache Status

**View Cache:**
```bash
# List caches
gh cache list

# Cache keys used:
# - ${{ runner.os }}-go-${{ hashFiles('**/go.sum') }}
# - npm cache (automatic with setup-node)
# - Docker layers (GitHub Actions cache)
```

---

## Performance Tips

1. **Keep Go dependencies stable**: Changing `go.mod` invalidates cache
2. **Batch frontend changes**: Multiple files = one build
3. **Use manual dispatch for testing**: Faster iteration
4. **Monitor cache hit rates**: Low hits = slow builds

---

## Environment Variables

**Build-time (set in workflow):**
```yaml
REGISTRY: ghcr.io
IMAGE_NAME: ${{ github.repository }}
BUILD_PLATFORM: linux/arm64  # or from input
```

**Runtime (set on VPS via secrets):**
- Database: `DB_PASSWORD`, `POSTGRES_USER`, `POSTGRES_DB`
- Redis: `REDIS_PASSWORD`
- Application: `JWT_SECRET`, `ENCRYPTION_KEY`
- API: `SERVER_HOST`, `SERVER_PORT`, `CORS_ORIGINS`
- Monitoring: `GRAFANA_ADMIN_PASSWORD`

---

## Required Secrets

Configure in: **Repository Settings → Secrets and variables → Actions**

| Secret | Purpose | Example |
|--------|---------|---------|
| `TS_AUTH_KEY` | Tailscale VPN | `tskey-auth-xxx` |
| `VPS_USER` | SSH username | `ubuntu` |
| `VPS_HOST` | VPS hostname | `maagi-vps` |
| `DB_PASSWORD` | PostgreSQL | `secure_db_pass` |
| `REDIS_PASSWORD` | Redis | `secure_redis_pass` |
| `JWT_SECRET` | JWT signing | `64_char_random` |
| `ENCRYPTION_KEY` | Data encryption | `32_char_random` |
| `CORS_ORIGINS` | CORS config | `https://app.maagi.com` |
| `GRAFANA_ADMIN_PASSWORD` | Grafana | `secure_grafana_pass` |

**Note:** `GITHUB_TOKEN` is automatically provided by GitHub Actions.

---

## Getting Help

**Workflow Issues:**
1. Check workflow logs in GitHub Actions
2. Review this documentation
3. Check main documentation: `docs/implementation/cicd/parallel-workflow-optimization.md`

**Deployment Issues:**
1. Connect to VPS and check logs
2. Review health check output
3. Check container status

**Build Issues:**
1. Run builds locally first
2. Check Dockerfile syntax
3. Verify dependencies

---

## Related Documentation

- **Full Optimization Guide**: `docs/implementation/cicd/parallel-workflow-optimization.md`
- **Deployment Guide**: `docs/deployment/`
- **Docker Compose**: `docker-compose.vps.yml`
- **Environment Template**: `deployment/configs/env.template`

---

**Quick Links:**
- [GitHub Actions](https://github.com/your-org/maagi/actions)
- [Container Registry](https://github.com/orgs/your-org/packages?repo_name=maagi)
- [Workflow File](/.github/workflows/deploy-vps-self-hosted.yml)
