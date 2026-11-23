# Component-Based Deployment Architecture

**Date:** 2025-11-09
**Status:** Implemented
**Workflow:** `.github/workflows/deploy-vps-self-hosted.yml`

## Overview

The CI/CD pipeline has been restructured to support **independent component deployment**, where only changed components are deployed and failures in one component don't block deployment of others.

## Previous Architecture (Monolithic)

### Problems:
- **Single Point of Failure:** If any component failed to build or deploy, the entire deployment failed
- **All or Nothing:** Even if only backend changed, all components were deployed
- **Slow Recovery:** Had to fix all issues before any component could be deployed
- **Resource Waste:** Unnecessary deployments of unchanged components

### Workflow:
```
┌─────────────────────────────────────────┐
│  Monolithic Deployment (OLD)            │
├─────────────────────────────────────────┤
│  1. Build all components (parallel)     │
│  2. Wait for ALL builds to succeed      │
│  3. Deploy ALL components together      │
│  4. Run ALL health checks together      │
│  5. If ANY step fails → ENTIRE FAILURE  │
└─────────────────────────────────────────┘
```

## New Architecture (Component-Based)

### Benefits:
- ✅ **Independent Deployment:** Each component deploys only if it changed and built successfully
- ✅ **Partial Failure Tolerance:** Backend failure doesn't prevent frontend deployment
- ✅ **Faster Deployments:** Only deploy what changed
- ✅ **Better Debugging:** Clear per-component health check results
- ✅ **Resource Efficient:** No unnecessary deployments

### Workflow:
```
┌────────────────────────────────────────────────────────────────────┐
│  Component-Based Deployment (NEW)                                  │
├────────────────────────────────────────────────────────────────────┤
│  1. Detect Changes (changes job)                                   │
│      ├─> Backend changed?                                          │
│      ├─> Frontend changed?                                         │
│      └─> Frontend-final changed?                                   │
│                                                                     │
│  2. Build Components (parallel, independent)                       │
│      ├─> build-backend (only if backend changed)                   │
│      ├─> build-frontend (only if frontend changed)                 │
│      └─> build-frontend-final (only if frontend_final changed)     │
│                                                                     │
│  3. Setup Common Infrastructure (setup-deployment)                 │
│      ├─> Connect via Tailscale                                     │
│      ├─> Copy deployment files                                     │
│      ├─> Setup SSL certificates                                    │
│      ├─> Create environment files                                  │
│      └─> Ensure postgres/redis/nats are running                    │
│                                                                     │
│  4. Deploy Components (parallel, independent)                      │
│      ├─> deploy-backend                                            │
│      │    ├─ Run only if: backend changed AND build succeeded      │
│      │    ├─ Pull backend image                                    │
│      │    ├─ Deploy maagi-api service                              │
│      │    ├─ Run backend health checks                             │
│      │    └─ Cleanup old backend images                            │
│      │                                                              │
│      ├─> deploy-frontend                                           │
│      │    ├─ Run only if: frontend changed AND build succeeded     │
│      │    ├─ Pull frontend image                                   │
│      │    ├─ Deploy maagi-frontend service                         │
│      │    ├─ Run frontend health checks                            │
│      │    ├─ Test HTTPS configuration                              │
│      │    └─ Cleanup old frontend images                           │
│      │                                                              │
│      └─> deploy-frontend-final                                     │
│           ├─ Run only if: frontend_final changed AND build succeeded│
│           ├─ Pull frontend-final image                             │
│           ├─ Deploy maagi-frontend-final service                   │
│           ├─ Run frontend-final health checks                      │
│           └─ Cleanup old frontend-final images                     │
│                                                                     │
│  5. Deployment Summary (deployment-summary)                        │
│      ├─> Collect results from all component deployments            │
│      ├─> Report status: success/failure/skipped per component      │
│      └─> Overall deployment status                                 │
└────────────────────────────────────────────────────────────────────┘
```

## Job Structure

### 1. **changes** (Existing)
Detects which components changed using `dorny/paths-filter`.

**Outputs:**
- `backend`: true/false
- `frontend`: true/false
- `frontend_final`: true/false

### 2. **build-backend** (Existing)
Builds backend Docker image.

**Condition:** `needs.changes.outputs.backend == 'true'`

### 3. **build-frontend** (Existing)
Builds frontend Docker image.

**Condition:** `needs.changes.outputs.frontend == 'true'`

### 4. **build-frontend-final** (Existing)
Builds frontend-final Docker image.

**Condition:** `needs.changes.outputs.frontend_final == 'true'`

### 5. **setup-deployment** (Modified)
Sets up common infrastructure shared by all components.

**Condition:**
```yaml
if: |
  needs.changes.outputs.backend == 'true' ||
  needs.changes.outputs.frontend == 'true' ||
  needs.changes.outputs.frontend_final == 'true' ||
  github.event_name == 'workflow_dispatch'
```

**Responsibilities:**
- Tailscale connection
- Checkout code
- Copy deployment files (nginx.conf, docker-compose.yml, etc.)
- Generate/renew SSL certificates
- Create environment files
- Ensure infrastructure services running (postgres, redis, nats)

**Outputs:**
- `tailscale_host`: Tailscale hostname for HTTPS testing

### 6. **deploy-backend** (NEW)
Deploys backend API service independently.

**Dependencies:** `[changes, setup-deployment, build-backend]`

**Condition:**
```yaml
if: |
  needs.changes.outputs.backend == 'true' &&
  needs.build-backend.result == 'success'
```

**Steps:**
1. Connect via Tailscale
2. Pull `maagi-api` image
3. Deploy `maagi-api` service (`docker-compose up -d maagi-api`)
4. Wait for backend initialization (15s)
5. Run backend health checks:
   - API health endpoint (`http://localhost:8080/health`)
   - WebSocket endpoint test
6. Cleanup old backend images

**Health Checks:**
- Backend API must respond to `/health` within 2 minutes
- WebSocket endpoint must respond (401 or 101)

### 7. **deploy-frontend** (NEW)
Deploys main frontend (nginx reverse proxy) independently.

**Dependencies:** `[changes, setup-deployment, build-frontend]`

**Condition:**
```yaml
if: |
  needs.changes.outputs.frontend == 'true' &&
  needs.build-frontend.result == 'success'
```

**Steps:**
1. Connect via Tailscale
2. Pull `maagi-frontend` image
3. Deploy `maagi-frontend` service (`docker-compose up -d maagi-frontend`)
4. Wait for frontend initialization (10s)
5. Run frontend health checks:
   - Frontend health endpoint (`http://localhost/health`)
   - Frontend assets verification (index.html exists)
   - Frontend HTML serving test
   - HTTPS configuration test
6. Cleanup old frontend images

**Health Checks:**
- Frontend must serve HTML content
- `index.html` must exist in container
- HTTPS endpoint should be accessible
- HTTP to HTTPS redirect should work

### 8. **deploy-frontend-final** (NEW)
Deploys secondary frontend (V2).

**Dependencies:** `[changes, setup-deployment, build-frontend-final, deploy-frontend]`

**Note:** Depends on `deploy-frontend` because `/v2` routes through the main nginx reverse proxy (maagi-frontend).

**Condition:**
```yaml
if: |
  needs.changes.outputs.frontend_final == 'true' &&
  needs.build-frontend-final.result == 'success' &&
  (needs.deploy-frontend.result == 'success' || needs.deploy-frontend.result == 'skipped')
```

**Steps:**
1. Connect via Tailscale
2. Pull `maagi-frontend-final` image
3. Deploy `maagi-frontend-final` service (`docker-compose up -d maagi-frontend-final`)
4. Wait for frontend-final initialization (10s)
5. Run frontend-final health checks:
   - Frontend-final health endpoint (`http://localhost/v2/health`)
   - Frontend-final assets verification (index.html exists)
   - Frontend-final HTML serving test at `/v2`
6. Cleanup old frontend-final images

**Health Checks:**
- Frontend-final must serve HTML at `/v2`
- `index.html` must exist in container

### 9. **deployment-summary** (NEW)
Final status report after all component deployments.

**Dependencies:** `[deploy-backend, deploy-frontend, deploy-frontend-final]`

**Condition:** `always()` (runs even if components failed)

**Responsibilities:**
- Collect results from all component deployments
- Report status for each component:
  - `success`: Component deployed successfully
  - `failure`: Component deployment failed
  - `skipped`: Component didn't change or build failed
- Overall deployment status:
  - ✅ Success if all deployed components succeeded
  - ⚠️  Partial failure if some components failed
  - ℹ️  No changes if all components skipped

## Failure Scenarios

### Scenario 1: Backend Build Fails
**What Happens:**
```
✅ Frontend build succeeds
❌ Backend build fails
✅ Frontend-final build succeeds

Result:
- Backend deployment SKIPPED (build failed)
- Frontend deployment RUNS
- Frontend-final deployment RUNS
- Deployment summary shows partial success
```

**User Impact:** Frontend changes are live, backend changes not deployed

### Scenario 2: Backend Deployment Fails
**What Happens:**
```
✅ All builds succeed
❌ Backend health check fails
✅ Frontend deployment succeeds
✅ Frontend-final deployment succeeds

Result:
- Backend deployment FAILS
- Frontend deployment CONTINUES and SUCCEEDS
- Frontend-final deployment CONTINUES and SUCCEEDS
- Deployment summary shows partial failure
```

**User Impact:** Frontend changes are live, backend might be broken

### Scenario 3: No Changes to Frontend
**What Happens:**
```
Backend changes detected
No frontend changes
No frontend-final changes

Result:
- Only backend image is built
- Only backend deployment runs
- Frontend/frontend-final deployments SKIPPED
- Deployment summary shows backend-only deployment
```

**User Impact:** Only backend is updated, frontend unchanged

### Scenario 4: All Components Changed
**What Happens:**
```
All components changed
All builds succeed
All deployments succeed

Result:
- All three deployment jobs run in parallel
- Each component is deployed independently
- Deployment summary shows full success
```

**User Impact:** All components updated

## Deployment Flow Example

### Example: Backend and Frontend Changed

```bash
# 1. Developer pushes code
git push origin main

# 2. GitHub Actions detects changes
changes:
  backend: true
  frontend: true
  frontend_final: false

# 3. Parallel builds
build-backend:     ✅ STARTED
build-frontend:    ✅ STARTED
build-frontend-final: ⏭️  SKIPPED (no changes)

# 4. Setup deployment (waits for any build)
setup-deployment:  ⏳ WAITING for builds...
                  ✅ STARTED (after builds complete)
                  - Tailscale connected
                  - SSL certificates renewed (28 days left)
                  - Infrastructure services already running

# 5. Parallel component deployments
deploy-backend:    ⏳ WAITING for setup-deployment...
                  ✅ STARTED
                  - Pulled backend image
                  - Deployed maagi-api
                  ✅ Health checks passed

deploy-frontend:   ⏳ WAITING for setup-deployment...
                  ✅ STARTED
                  - Pulled frontend image
                  - Deployed maagi-frontend
                  ✅ Health checks passed

deploy-frontend-final: ⏭️  SKIPPED (no changes)

# 6. Deployment summary
deployment-summary: ✅ STARTED
                   Backend: success
                   Frontend: success
                   Frontend-Final: skipped
                   ✅ All deployed components are healthy!
```

## Configuration Reference

### Job Conditions

**Backend Deployment:**
```yaml
if: |
  needs.changes.outputs.backend == 'true' &&
  needs.build-backend.result == 'success'
```

**Frontend Deployment:**
```yaml
if: |
  needs.changes.outputs.frontend == 'true' &&
  needs.build-frontend.result == 'success'
```

**Frontend-Final Deployment:**
```yaml
if: |
  needs.changes.outputs.frontend_final == 'true' &&
  needs.build-frontend-final.result == 'success'
```

**Setup Deployment:**
```yaml
if: |
  needs.changes.outputs.backend == 'true' ||
  needs.changes.outputs.frontend == 'true' ||
  needs.changes.outputs.frontend_final == 'true' ||
  github.event_name == 'workflow_dispatch'
```

**Deployment Summary:**
```yaml
if: always()  # Always run to report status
```

## Monitoring Deployment Status

### Via GitHub Actions UI

Each deployment job shows independently:
- ✅ Success: Green checkmark
- ❌ Failure: Red X
- ⏭️  Skipped: Grey dash

### Via Deployment Summary

The `deployment-summary` job provides a consolidated report:

```
=== Deployment Summary ===

Backend: success
Frontend: success
Frontend-Final: skipped

✅ All deployed components are healthy!
```

Or in case of partial failure:

```
=== Deployment Summary ===

Backend: failure
Frontend: success
Frontend-Final: success

⚠️  One or more component deployments failed
Check individual job logs for details
```

## Rollback Strategy

Since each component deploys independently, rollback is also component-specific:

### Rollback Single Component

**Example: Rollback Backend**
```bash
# SSH to server
ssh user@rpi5-01.tail3d46db.ts.net

cd /opt/maagi

# Pull previous backend image (use specific tag if available)
docker pull ghcr.io/your-org/maagi/backend:previous-tag

# Restart backend service
docker-compose up -d maagi-api

# Verify
curl http://localhost:8080/health
```

**Frontend Rollback:**
```bash
docker pull ghcr.io/your-org/maagi/frontend:previous-tag
docker-compose up -d maagi-frontend
curl http://localhost/health
```

**Frontend-Final Rollback:**
```bash
docker pull ghcr.io/your-org/maagi/frontend-final:previous-tag
docker-compose up -d maagi-frontend-final
curl http://localhost/v2/health
```

### Emergency Full Rollback

```bash
ssh user@rpi5-01.tail3d46db.ts.net "cd /opt/maagi && docker-compose down && docker-compose up -d"
```

## Best Practices

### 1. **Atomic Changes**
When making changes that span multiple components, ensure backward compatibility:
- Deploy backend first with backward-compatible API changes
- Then deploy frontend with new features

### 2. **Testing Before Merge**
Each component has independent health checks. Monitor all of them:
- Backend: `/health` endpoint
- Frontend: HTML serving and HTTPS
- Frontend-Final: `/v2` endpoint

### 3. **Monitoring Deployments**
Watch the GitHub Actions UI for:
- Which components are deploying
- Independent health check results
- Deployment summary for overall status

### 4. **Handling Partial Failures**
If one component fails:
1. Review the failed component's logs
2. Fix the issue
3. Push a new commit (only failed component will redeploy)
4. Other components remain untouched

## Migration from Monolithic to Component-Based

### What Changed:

**Before:**
- Single `deploy` job handled everything
- Failure at any step blocked entire deployment
- All components deployed together

**After:**
- `setup-deployment`: Common infrastructure only
- `deploy-backend`: Backend-specific deployment
- `deploy-frontend`: Frontend-specific deployment
- `deploy-frontend-final`: Frontend-final specific deployment
- `deployment-summary`: Consolidated status report

### What Stayed the Same:

- Change detection mechanism (`changes` job)
- Build jobs (backend, frontend, frontend-final)
- SSL certificate automation
- Infrastructure services management (postgres, redis, nats)
- Health check endpoints
- Tailscale integration

## Troubleshooting

### Issue: Component Deployment Skipped Unexpectedly

**Check:**
1. Was the component actually changed? Review `changes` job output
2. Did the build succeed? Check build job status
3. Did `setup-deployment` succeed? Component deployments depend on it

### Issue: Infrastructure Services Not Starting

**Check:**
```bash
ssh user@rpi5-01 "cd /opt/maagi && docker-compose logs postgres redis nats"
```

Infrastructure setup is idempotent and reuses running services.

### Issue: Health Check Failing

**Per-Component Debug:**

**Backend:**
```bash
ssh user@rpi5-01 "cd /opt/maagi && docker-compose logs --tail=100 maagi-api"
curl http://localhost:8080/health
```

**Frontend:**
```bash
ssh user@rpi5-01 "cd /opt/maagi && docker-compose logs --tail=100 maagi-frontend"
curl http://localhost/health
docker exec maagi-frontend ls -la /usr/share/nginx/html/
```

**Frontend-Final:**
```bash
ssh user@rpi5-01 "cd /opt/maagi && docker-compose logs --tail=100 maagi-frontend-final"
curl http://localhost/v2/health
```

### Issue: Deployment Summary Shows Failure

Review individual component job logs to identify which component failed and why.

## Related Documentation

- **Main Workflow:** `.github/workflows/deploy-vps-self-hosted.yml`
- **WebSocket & SSL Automation:** `docs/deployment/cicd-websocket-ssl-integration.md`
- **Manual Deployment:** `docs/deployment/websocket-deployment-checklist.md`
- **WebSocket Fixes Summary:** `WEBSOCKET_FIXES_SUMMARY.md`

---

**Status:** ✅ Implemented
**Date:** 2025-11-09
**Benefits:** Independent component deployment, partial failure tolerance, faster deployments
