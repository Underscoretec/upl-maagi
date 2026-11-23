# Proposal: CI/CD Pipeline Simplification & Optimization

**Author**: Claude Code
**Date**: 2026-02-15
**Status**: Draft
**File**: `.github/workflows/deploy-vps-self-hosted.yml`

---

## Executive Summary

The current deployment pipeline is 1,469 lines across 15 jobs and 68 steps, with **65% of the file being inline bash scripts**. It makes 28 separate SSH connections and establishes 4 independent Tailscale VPN tunnels per deployment. This proposal recommends 6 targeted changes to reduce the pipeline to ~500 lines, cut deployment time by ~40%, and make the system significantly easier to debug and maintain.

**Impact summary**:

| Metric | Current | Proposed |
|--------|---------|----------|
| Workflow lines | 1,469 | ~500 |
| SSH connections per deploy | 28 | 6-8 |
| Tailscale VPN setups | 4 | 1 |
| Registry logins | 4 | 1 |
| Jobs | 15 | 10 |
| Inline bash scripts | ~950 lines | ~50 lines |
| Deploy scripts (repo) | 0 | 3 |

---

## Table of Contents

1. [Problem Analysis](#1-problem-analysis)
2. [Recommendation 1: Extract Inline Bash to Deploy Scripts](#2-recommendation-1-extract-inline-bash-to-deploy-scripts)
3. [Recommendation 2: Merge Deploy Jobs into a Single Job](#3-recommendation-2-merge-deploy-jobs-into-a-single-job)
4. [Recommendation 3: Use a Reusable Workflow for Build Jobs](#4-recommendation-3-use-a-reusable-workflow-for-build-jobs)
5. [Recommendation 4: Replace sed-Based Image Tagging with Environment Variables](#5-recommendation-4-replace-sed-based-image-tagging-with-environment-variables)
6. [Recommendation 5: Add Rollback Mechanism](#6-recommendation-5-add-rollback-mechanism)
7. [Recommendation 6: Move Security Scan to PR Workflow](#7-recommendation-6-move-security-scan-to-pr-workflow)
8. [Implementation Plan](#8-implementation-plan)
9. [Risk Analysis](#9-risk-analysis)

---

## 1. Problem Analysis

### 1.1 Structural Issues

**Inline bash dominance**: 65% of the workflow file is bash embedded in YAML heredocs with painful escaping (`\$`, `\\\"`, `\\\\\\$\\\\\\$`). This makes it:
- Nearly impossible to lint or test locally
- Hard to review in PRs (YAML + bash + SSH escaping = 3 layers)
- Fragile — one missed backslash breaks the entire deploy

**Repeated boilerplate across deploy jobs**: The three deploy jobs (`deploy-backend`, `deploy-frontend`, `deploy-frontend-final`) follow an identical 5-step pattern:

```
1. Setup Tailscale VPN         (identical, 6 lines)
2. Login to registry on VPS    (identical, 4 lines)
3. Pull image                  (1-line difference: service name)
4. Stop/remove/recreate        (1-line difference: service name)
5. Health check                (varies, 40-80 lines inline bash)
6. Cleanup old images          (identical, 3 lines)
```

Steps 1, 2, and 6 are copy-pasted verbatim. The duplication means 3x the Tailscale VPN connections, 3x the registry logins, and 3x the SSH handshakes.

### 1.2 Performance Issues

**Sequential VPN setup per job**: Each deploy job runs on a fresh `ubuntu-latest` runner and re-establishes Tailscale. With 4 jobs doing this (setup + 3 deploys), that's ~60s of overhead per deploy.

**Excessive SSH connections**: 28 `ssh` invocations total. Each one opens a new TCP connection, authenticates, and tears down. Many adjacent steps could be combined into a single SSH session.

**Fixed sleep timers**: The pipeline uses `sleep 15`, `sleep 10`, `sleep 5`, `sleep 30` in multiple places — adding ~75s of unconditional waiting that could be replaced with polling loops.

### 1.3 Maintainability Issues

**Monolithic setup-deployment job** (lines 411-951): 540 lines in a single job that does 12 different things: Tailscale setup, checkout, directory creation, file copy, SSL certs, env file templating, config verification, registry login, image reference updates, hostname extraction, infrastructure service orchestration, Traefik startup, and RLS role pre-creation.

**No rollback mechanism**: If a new backend image fails health checks, the only option is manual intervention. There's no automated way to roll back to the previous working image.

**Health checks are inline novels**: The backend health check alone is 80+ lines of bash embedded in YAML. These cannot be tested independently.

---

## 2. Recommendation 1: Extract Inline Bash to Deploy Scripts

**Impact**: High | **Effort**: Medium | **Risk**: Low

Move the 950 lines of inline bash into 3 testable scripts committed to the repo under `scripts/deploy/`:

```
scripts/deploy/
├── setup-infra.sh       # Infrastructure services, Traefik, RLS role
├── deploy-service.sh    # Generic: pull → stop → recreate → health check
└── health-check.sh      # Per-service health check logic
```

### 2.1 `setup-infra.sh`

Replaces the 540-line `setup-deployment` job's inline bash. Accepts environment variables for configuration:

```bash
#!/usr/bin/env bash
set -euo pipefail

# Usage: setup-infra.sh
# Expects: MAAGI_DIR, TAILSCALE_HOSTNAME env vars set
# Runs ON the VPS (copied via scp, executed via ssh)

MAAGI_DIR="${MAAGI_DIR:-/opt/maagi}"
cd "$MAAGI_DIR"

# --- Check infrastructure services ---
check_container() {
  docker inspect -f '{{.State.Status}}' "$1" 2>/dev/null || echo 'not_found'
}

for svc in maagi-postgres maagi-redis maagi-nats maagi-garage; do
  status=$(check_container "$svc")
  echo "  $svc: $status"
  if [ "$status" = "exited" ] || [ "$status" = "dead" ]; then
    docker rm -f "$svc" 2>/dev/null || true
  fi
done

docker compose up -d --force-recreate postgres redis nats vault
# ... (rest of infra setup, Garage init, Traefik start)
```

### 2.2 `deploy-service.sh`

A **single generic script** that replaces 3 nearly identical deploy jobs:

```bash
#!/usr/bin/env bash
set -euo pipefail

# Usage: deploy-service.sh <service-name> [health-url] [timeout]
# Example: deploy-service.sh maagi-api /api/health 180

SERVICE="$1"
HEALTH_PATH="${2:-/health}"
TIMEOUT="${3:-120}"

cd /opt/maagi

echo "=== Deploying $SERVICE ==="

# Pull latest image
docker compose pull "$SERVICE"

# Stop and remove old container
docker compose stop "$SERVICE" || true
docker rm -f "$SERVICE" 2>/dev/null || true

# Start fresh
docker compose up -d --no-deps --force-recreate "$SERVICE"

# Wait for healthy with polling (no fixed sleep)
echo "Waiting for $SERVICE to be healthy (timeout: ${TIMEOUT}s)..."
ELAPSED=0
while [ "$ELAPSED" -lt "$TIMEOUT" ]; do
  STATUS=$(docker inspect -f '{{.State.Status}}' "$SERVICE" 2>/dev/null || echo "not_found")

  if [ "$STATUS" = "exited" ]; then
    echo "Container exited unexpectedly:"
    docker logs "$SERVICE" --tail=30
    exit 1
  fi

  if [ "$STATUS" = "running" ]; then
    if curl -sf -k "https://localhost${HEALTH_PATH}" >/dev/null 2>&1 ||
       curl -sf "http://localhost${HEALTH_PATH}" >/dev/null 2>&1; then
      echo "Health check passed for $SERVICE"
      exit 0
    fi
  fi

  sleep 5
  ELAPSED=$((ELAPSED + 5))
done

echo "Health check timed out for $SERVICE"
docker compose logs --tail=50 "$SERVICE"
exit 1
```

### Benefits

- **Testable locally**: `bash -n scripts/deploy/deploy-service.sh` catches syntax errors before deploy
- **ShellCheck-able**: Can run `shellcheck` in CI against deploy scripts
- **No YAML escaping**: Eliminates the `\$`, `\\\"`, `\\\\\\$\\\\\\$` pain
- **Single source of truth**: Deploy logic in one place, not duplicated 3 times
- **Diffable**: Changes to deploy logic show as clean bash diffs, not YAML heredoc diffs

---

## 3. Recommendation 2: Merge Deploy Jobs into a Single Job

**Impact**: High | **Effort**: Medium | **Risk**: Low

Currently, 3 separate deploy jobs each provision their own Tailscale VPN tunnel, registry login, and SSH session. Merge them into one `deploy` job with conditional steps.

### Current (3 jobs, 3 VPNs, 12 SSH connections)

```
setup-deployment ──→ deploy-backend      (Tailscale + SSH x4)
                 ──→ deploy-frontend     (Tailscale + SSH x4)
                 ──→ deploy-frontend-final (Tailscale + SSH x4)
```

### Proposed (1 job, 1 VPN, 2-3 SSH connections)

```
setup-and-deploy (single job)
  ├── Tailscale VPN (once)
  ├── Registry login (once, via SSH)
  ├── Copy deploy scripts (once, via scp)
  ├── Deploy backend (if changed) → ssh deploy-service.sh maagi-api
  ├── Deploy frontend (if changed) → ssh deploy-service.sh maagi-frontend
  ├── Deploy frontend-final (if changed) → ssh deploy-service.sh maagi-frontend-final
  └── RLS role verification
```

### Workflow excerpt

```yaml
deploy:
  runs-on: ubuntu-latest
  needs: [changes, build-backend, build-frontend, build-frontend-final]
  if: # at least one build succeeded
  environment: ${{ github.event.inputs.environment || 'production' }}
  steps:
    - uses: actions/checkout@v4

    - name: Tailscale
      uses: tailscale/github-action@v4
      with:
        oauth-client-id: ${{ secrets.TS_OAUTH_CLIENT_ID }}
        oauth-secret: ${{ secrets.TS_OAUTH_SECRET }}
        tags: tag:ci

    - name: Copy deploy scripts to VPS
      run: |
        scp scripts/deploy/*.sh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/scripts/deploy/

    - name: Setup infrastructure
      run: |
        ssh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} \
          "bash /opt/maagi/scripts/deploy/setup-infra.sh"

    - name: Deploy backend
      if: needs.build-backend.result == 'success'
      run: |
        ssh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} \
          "bash /opt/maagi/scripts/deploy/deploy-service.sh maagi-api /api/health 180"

    - name: Deploy frontend
      if: needs.build-frontend.result == 'success'
      run: |
        ssh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} \
          "bash /opt/maagi/scripts/deploy/deploy-service.sh maagi-frontend / 60"

    - name: Deploy frontend-final
      if: needs.build-frontend-final.result == 'success'
      run: |
        ssh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} \
          "bash /opt/maagi/scripts/deploy/deploy-service.sh maagi-frontend-final /v2/ 60"
```

### Trade-off: Parallel vs Sequential Deploys

The current pipeline deploys backend, frontend, and frontend-final in parallel (separate jobs). The proposed single job deploys them sequentially. In practice this is fine because:

- Frontend deploys take ~20s each (pull + recreate + health check)
- Sequential total: ~60s for all 3. Parallel saves ~40s but costs 3 extra VPN setups (~60s each)
- **Net effect: the sequential approach is actually faster** due to eliminated VPN overhead

If parallel deploys are important in the future, use a matrix strategy with a shared Tailscale connection via a self-hosted runner.

---

## 4. Recommendation 3: Use a Reusable Workflow for Build Jobs

**Impact**: Medium | **Effort**: Low | **Risk**: Low

The three build jobs (`build-backend`, `build-frontend`, `build-frontend-final`) are structurally identical: checkout, setup Buildx, login, extract metadata, build+push. Extract to a reusable workflow:

```yaml
# .github/workflows/build-image.yml
name: Build and Push Docker Image

on:
  workflow_call:
    inputs:
      component:
        required: true
        type: string        # "backend", "frontend", "frontend-final"
      dockerfile:
        required: true
        type: string        # "./docker/backend/Dockerfile"
      context:
        type: string
        default: "."
      platform:
        type: string
        default: "linux/arm64"
    outputs:
      image:
        value: ${{ jobs.build.outputs.image }}
      digest:
        value: ${{ jobs.build.outputs.digest }}

jobs:
  build:
    runs-on: self-hosted
    outputs:
      image: ${{ steps.meta.outputs.tags }}
      digest: ${{ steps.build.outputs.digest }}
    steps:
      - uses: actions/checkout@v4
      - uses: docker/setup-buildx-action@v3
      - uses: docker/login-action@v3
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}
      - uses: docker/metadata-action@v5
        id: meta
        with:
          images: ghcr.io/${{ github.repository }}/${{ inputs.component }}
          tags: |
            type=ref,event=branch
            type=sha,prefix={{branch}}-
            type=raw,value=latest,enable={{is_default_branch}}
      - uses: docker/build-push-action@v5
        id: build
        with:
          context: ${{ inputs.context }}
          file: ${{ inputs.dockerfile }}
          push: true
          tags: ${{ steps.meta.outputs.tags }}
          labels: ${{ steps.meta.outputs.labels }}
          cache-from: |
            type=gha
            type=registry,ref=ghcr.io/${{ github.repository }}/${{ inputs.component }}:latest
          cache-to: type=gha,mode=max
          platforms: ${{ inputs.platform }}
```

The main workflow then calls it 3 times:

```yaml
build-backend:
  needs: [changes, test-backend]
  if: needs.changes.outputs.backend == 'true' && needs.test-backend.result == 'success'
  uses: ./.github/workflows/build-image.yml
  with:
    component: backend
    dockerfile: ./docker/backend/Dockerfile

build-frontend:
  needs: [changes, test-frontend]
  if: needs.changes.outputs.frontend == 'true' && needs.test-frontend.result == 'success'
  uses: ./.github/workflows/build-image.yml
  with:
    component: frontend
    dockerfile: ./docker/frontend/Dockerfile

build-frontend-final:
  needs: [changes, test-frontend-final]
  if: needs.changes.outputs.frontend_final == 'true' && needs.test-frontend-final.result == 'success'
  uses: ./.github/workflows/build-image.yml
  with:
    component: frontend-final
    dockerfile: ./docker/frontend-final/Dockerfile
```

This replaces ~150 lines of duplicated build configuration with ~15 lines.

---

## 5. Recommendation 4: Replace sed-Based Image Tagging with Environment Variables

**Impact**: Low | **Effort**: Low | **Risk**: Low

Currently, image references are updated by running `sed` on docker-compose.yml after it's copied to the VPS:

```bash
sed -i 's|image: ghcr.io/your-org/maagi/backend:latest|image: ${BACKEND_IMAGE}|g' docker-compose.yml
```

This is fragile (breaks if the placeholder string changes) and leaves `your-org` as a magic string. Instead, use docker-compose environment variable interpolation.

### In `docker-compose.vps.yml`:

```yaml
services:
  maagi-api:
    image: ${BACKEND_IMAGE:-ghcr.io/your-org/maagi/backend:latest}
  maagi-frontend:
    image: ${FRONTEND_IMAGE:-ghcr.io/your-org/maagi/frontend:latest}
  maagi-frontend-final:
    image: ${FRONTEND_FINAL_IMAGE:-ghcr.io/your-org/maagi/frontend-final:latest}
```

### In deployment:

Write the image refs to the `.env` file on the VPS. The `sed` step is eliminated entirely. Docker Compose reads the variables from `.env` automatically.

---

## 6. Recommendation 5: Add Rollback Mechanism

**Impact**: High | **Effort**: Medium | **Risk**: Low

Currently there is no rollback. If a deploy fails health checks, the broken container stays up.

### Approach: Track Previous Image Digest

Before deploying, record the current running image. If health check fails, roll back:

```bash
# In deploy-service.sh, before pull:
PREV_IMAGE=$(docker inspect --format='{{.Config.Image}}' "$SERVICE" 2>/dev/null || echo "")

# ... deploy + health check ...

# On health check failure:
if [ -n "$PREV_IMAGE" ]; then
  echo "Rolling back $SERVICE to $PREV_IMAGE"
  docker compose stop "$SERVICE" || true
  docker rm -f "$SERVICE" 2>/dev/null || true
  docker run -d --name "$SERVICE" ... "$PREV_IMAGE"
  # Or: restore the previous image tag in .env and docker compose up
fi
```

This is not a full blue-green deployment, but it provides basic safety: a broken deploy won't leave the system down.

---

## 7. Recommendation 6: Move Security Scan to PR Workflow

**Impact**: Low | **Effort**: Low | **Risk**: None

The Trivy security scan (`security` job) runs on every push to main with `continue-on-error: true`. It never blocks deployment and adds ~2 minutes to pipeline time for results that are only visible in the GitHub Security tab.

Move it to a separate workflow that runs on pull requests. This gives developers security feedback earlier (at PR time) without adding latency to the deployment pipeline.

```yaml
# .github/workflows/security-scan.yml
name: Security Scan
on:
  pull_request:
    branches: [main]
jobs:
  trivy:
    runs-on: self-hosted
    steps:
      - uses: actions/checkout@v4
      - uses: aquasecurity/trivy-action@master
        with:
          scan-type: "fs"
          scan-ref: "."
          severity: "CRITICAL,HIGH"
```

---

## 8. Implementation Plan

### Phase 1: Extract scripts (low risk, high impact)

1. Create `scripts/deploy/deploy-service.sh` and `scripts/deploy/setup-infra.sh`
2. Test locally on VPS via SSH
3. Update workflow to `scp` + `ssh bash script.sh` instead of inline heredocs
4. Verify pipeline passes

### Phase 2: Merge deploy jobs (medium risk, high impact)

1. Combine 3 deploy jobs + setup-deployment into single `deploy` job
2. Remove 3 redundant Tailscale/registry login steps
3. Verify pipeline timing is comparable or better

### Phase 3: Reusable build workflow (low risk, medium impact)

1. Create `.github/workflows/build-image.yml`
2. Replace 3 build jobs with `workflow_call` references
3. Verify outputs (image tags, digests) still propagate correctly

### Phase 4: Polish (low risk, low impact)

1. Replace `sed` image tagging with env var interpolation
2. Move security scan to PR workflow
3. Add basic rollback to `deploy-service.sh`

---

## 9. Risk Analysis

| Change | Risk | Mitigation |
|--------|------|------------|
| Extract to scripts | Low | Scripts are tested via `bash -n` + `shellcheck` before merging |
| Merge deploy jobs | Medium | Sequential deploys are actually faster than parallel (VPN overhead). Can split back out if needed |
| Reusable workflows | Low | `workflow_call` is stable GitHub Actions feature. Outputs are well-documented |
| Env var image tags | Low | Default values in docker-compose ensure backwards compatibility |
| Rollback | Low | Additive change, no existing behavior modified |
| Security scan move | None | Purely organizational, no deployment logic changes |

### What NOT to change

- **Self-hosted runner for test/build**: These are correct. Build jobs need the ARM64 self-hosted runner for native builds.
- **Separate test and build phases**: The test-then-build dependency is correct and should remain.
- **`dorny/paths-filter` for change detection**: This works well and avoids unnecessary builds.
- **Tailscale VPN for deployment access**: This is the right security model. We're just reducing the number of VPN setups from 4 to 1.
