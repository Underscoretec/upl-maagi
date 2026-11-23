# CI/CD Deployment Optimization Guide

## Problem: 40+ Minute ARM Deployment Times

The current deployment workflow (`.github/workflows/deploy-vps.yml`) takes 40+ minutes to complete when deploying to ARM64 architecture. This document outlines the bottlenecks and solutions.

---

## Bottleneck Analysis

### 1. **ARM Cross-Compilation** (20-30 minutes) 🐌
**Issue**: Building ARM64 images on GitHub's AMD64 runners requires QEMU emulation, which is extremely slow.

**Evidence**:
- Backend build with Go cross-compilation: ~15-20 mins
- Frontend build with Node.js: ~10-15 mins
- Total: ~25-35 mins just for image builds

**Location**: `deploy-vps.yml` lines 194-237

### 2. **Integration Tests with Docker** (5-8 minutes)
**Issue**: Running `make test-integration-docker` with testcontainers on every deploy.

**Location**: `deploy-vps.yml` lines 83-89

### 3. **Sequential Docker Operations** (5-10 minutes)
**Issue**: Multiple SSH commands with sleep delays for image pulls and health checks.

**Location**: `deploy-vps.yml` lines 391-538

### 4. **Network Latency** (3-5 minutes)
**Issue**: Pushing/pulling large Docker images over network to/from GitHub Container Registry.

---

## Solutions Overview

| Solution | Time Saved | Complexity | Cost |
|----------|-----------|------------|------|
| **Option 1: Build on VPS** | 30-35 mins → **5-8 mins** | Low | Free |
| **Option 2: Self-Hosted ARM Runner** | 30-35 mins → **8-12 mins** | Medium | Free (uses VPS) |
| **Option 3: GitHub ARM Runners** | 30-35 mins → **8-12 mins** | Low | $$$  |
| **Option 4: Optimize Current** | 30-35 mins → **15-20 mins** | Low | Free |

---

## RECOMMENDED: Option 1 - Build on VPS

### Overview
Build Docker images directly on the VPS instead of using GitHub runners for ARM cross-compilation.

### How It Works
1. Run fast unit tests on GitHub runners (AMD64)
2. Use `rsync` to sync code to VPS (~30 seconds)
3. Build Docker images natively on ARM VPS (~3-5 mins)
4. Deploy immediately (no registry push/pull)

### Workflow File
Use: `.github/workflows/deploy-vps-fast.yml`

### Expected Timeline
```
Tests:           2-3 minutes  (unit tests only)
Code sync:       0.5 minutes  (rsync)
Build on VPS:    3-5 minutes  (native ARM builds)
Deploy:          1-2 minutes  (docker-compose up)
-----------------------------------
Total:           ~8-12 minutes
```

### Advantages
- ✅ Fastest option (8-12 mins total)
- ✅ No additional infrastructure needed
- ✅ No registry push/pull overhead
- ✅ Uses VPS's native ARM architecture
- ✅ Builds are cached on VPS

### Disadvantages
- ❌ No image versioning in registry
- ❌ Slightly less portable (tied to VPS)

### Implementation

1. **Update docker-compose.vps.yml** to use local images:
```yaml
services:
  maagi-api:
    image: maagi-backend:latest  # Instead of ghcr.io/...
    build:
      context: .
      dockerfile: docker/backend/Dockerfile
```

2. **Enable the workflow**:
```bash
# Rename to activate
mv .github/workflows/deploy-vps-fast.yml .github/workflows/deploy-vps.yml

# Or test it first
git push  # Workflow runs on push to main
```

---

## Option 2: Self-Hosted ARM Runner on VPS

### Overview
Set up GitHub Actions runner directly on your ARM VPS for native builds.

### Setup Steps

1. **Install GitHub Actions Runner on VPS**:
```bash
ssh your-vps

# Create runner user
sudo useradd -m -s /bin/bash github-runner
sudo usermod -aG docker github-runner

# Download runner
sudo su - github-runner
mkdir actions-runner && cd actions-runner
curl -o actions-runner-linux-arm64-2.311.0.tar.gz -L \
  https://github.com/actions/runner/releases/download/v2.311.0/actions-runner-linux-arm64-2.311.0.tar.gz
tar xzf ./actions-runner-linux-arm64-2.311.0.tar.gz

# Configure (get token from GitHub repo settings)
./config.sh --url https://github.com/YOUR-ORG/MAAGI \
            --token YOUR-TOKEN \
            --name vps-arm-runner \
            --labels self-hosted,ARM64

# Install as service
sudo ./svc.sh install
sudo ./svc.sh start
```

2. **Use the workflow**:
```yaml
# .github/workflows/deploy-vps-optimized.yml
build-arm:
  runs-on:
    labels:
      - self-hosted
      - ARM64
```

### Expected Timeline
```
Tests:           2-3 minutes  (unit tests on GitHub runner)
Build:           5-8 minutes  (native ARM on self-hosted)
Push to registry: 2-3 minutes
Deploy:          3-5 minutes
-----------------------------------
Total:           ~12-19 minutes
```

### Advantages
- ✅ Native ARM builds (fast)
- ✅ Image versioning in registry
- ✅ Clean separation of build/deploy
- ✅ Can be reused for other ARM projects

### Disadvantages
- ❌ Requires VPS maintenance
- ❌ Runner needs to be kept updated
- ❌ Consumes VPS resources during builds

---

## Option 3: GitHub-Hosted ARM Runners

### Overview
Use GitHub's managed ARM64 runners (when available).

### Implementation
```yaml
# .github/workflows/deploy-vps.yml
build:
  runs-on: ubuntu-latest-arm64-4core  # GitHub's ARM runner
```

### Expected Timeline
```
Tests:           2-3 minutes
Build (ARM):     5-8 minutes  (native, no QEMU)
Push to registry: 2-3 minutes
Deploy:          3-5 minutes
-----------------------------------
Total:           ~12-19 minutes
```

### Advantages
- ✅ Fully managed by GitHub
- ✅ Native ARM performance
- ✅ No infrastructure to maintain

### Disadvantages
- ❌ **Costs money** (~$0.16/min for 4-core ARM)
- ❌ **Not generally available yet** (private beta)
- ❌ Limited to GitHub Team/Enterprise plans

---

## Option 4: Optimize Current Workflow

### Changes to Make

#### 4.1 Skip Integration Tests (Save 5-8 mins)
```yaml
# Comment out or remove:
# - name: Run backend integration tests
#   run: make test-integration-docker
```

#### 4.2 Use Registry Layer Caching (Save 5-10 mins)
```yaml
cache-from: type=registry,ref=${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}/backend:buildcache
cache-to: type=registry,ref=${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}/backend:buildcache,mode=max
```

#### 4.3 Parallel File Copies (Save 1-2 mins)
```yaml
# Copy all files in parallel using background jobs
scp file1 user@host:/path &
scp file2 user@host:/path &
scp file3 user@host:/path &
wait
```

#### 4.4 Reduce Health Check Timeouts (Save 2-3 mins)
```yaml
# Change from 180s to 60s
timeout 60 bash -c 'while true; do ...'
```

#### 4.5 Use Docker Compose Smart Updates (Save 2-3 mins)
```yaml
# Instead of down + up:
docker-compose up -d --no-build --remove-orphans
# Only recreates changed containers
```

### Expected Timeline with All Optimizations
```
Tests:           2-3 minutes  (unit only)
Build (ARM):     20-25 minutes (still QEMU, but cached)
Push to registry: 1-2 minutes (layer caching)
Deploy:          2-3 minutes (optimized)
-----------------------------------
Total:           ~25-33 minutes  (save 10-15 mins)
```

---

## Recommended Approach by Use Case

### For Development/Staging: **Option 1** (Build on VPS)
- Fastest iteration time
- No infrastructure overhead
- Perfect for frequent deployments

### For Production: **Option 2** (Self-Hosted Runner)
- Clean build artifacts in registry
- Image versioning and rollback capability
- One-time setup, long-term benefit

### If You Have Budget: **Option 3** (GitHub ARM Runners)
- Zero maintenance
- Best for teams with multiple ARM projects

### Quick Win: **Option 4** (Optimize Current)
- No workflow changes needed
- Incremental improvements
- Apply while planning long-term solution

---

## Implementation Steps

### Quick Start (Option 1 - Recommended)

1. **Test the fast workflow**:
```bash
# Try it on a test branch first
git checkout -b test-fast-deploy
cp .github/workflows/deploy-vps-fast.yml .github/workflows/deploy-vps.yml
git add .github/workflows/deploy-vps.yml
git commit -m "test: fast deployment workflow"
git push origin test-fast-deploy
```

2. **Monitor the deployment**:
- Check GitHub Actions tab
- Should complete in ~8-12 minutes

3. **Verify on VPS**:
```bash
ssh your-vps
cd /opt/maagi
docker-compose ps
curl http://localhost:8080/health
```

4. **If successful, merge to main**:
```bash
git checkout main
git merge test-fast-deploy
git push origin main
```

---

## Monitoring & Metrics

### Track Deployment Times
Add to workflow:
```yaml
- name: Record deployment time
  run: |
    echo "Deployment started: $(date -Iseconds)"
    # ... deployment steps ...
    echo "Deployment completed: $(date -Iseconds)"
```

### GitHub Actions Metrics
View in: `https://github.com/YOUR-ORG/MAAGI/actions`
- Workflow run time
- Step-by-step duration
- Success/failure rate

---

## Rollback Plan

If new workflow causes issues:

1. **Revert to original**:
```bash
git revert HEAD
git push origin main
```

2. **Or use workflow_dispatch**:
```yaml
# Keep both workflows
# Original: deploy-vps-stable.yml (manual trigger only)
# New: deploy-vps.yml (automatic)
```

3. **Emergency hotfix**:
```bash
# SSH to VPS and manually deploy
ssh your-vps
cd /opt/maagi
git pull
docker-compose up -d --build
```

---

## Cost Analysis

### Current Workflow (40 mins)
- GitHub Actions minutes: 40 mins
- Cost: $0 (free tier: 2000 mins/month)
- **Problem**: Wastes developer time waiting

### Option 1 (8-12 mins)
- GitHub Actions minutes: 3 mins (tests only)
- VPS build time: 5 mins (free, already paying for VPS)
- Cost: $0
- **Savings**: 30+ mins per deployment

### Option 2 (12-19 mins)
- GitHub Actions minutes: 3 mins (tests)
- Self-hosted runner: 10 mins (free, uses VPS)
- Cost: $0
- **Savings**: 20+ mins per deployment

### Option 3 (12-19 mins)
- GitHub Actions minutes: 3 mins (tests)
- ARM runner minutes: 10 mins @ $0.16/min = $1.60
- Cost per deployment: **$1.60**
- Cost per month (20 deploys): **$32**

---

## FAQ

### Q: Will building on VPS affect performance?
**A**: Minimal impact. Builds run with low priority and Docker limits CPU/memory usage.

### Q: What if the VPS is down during deployment?
**A**: GitHub Actions will fail gracefully. You can manually deploy once VPS is back up.

### Q: Can I still use the registry for rollbacks?
**A**: Yes, but you'll need to tag and push images manually or use Option 2.

### Q: How do I test integration tests?
**A**: Run them on VPS post-deploy or in a separate nightly workflow.

---

## Next Steps

1. **Choose your approach** based on use case above
2. **Test on a development branch** first
3. **Monitor the first few deployments** closely
4. **Document your specific setup** for your team
5. **Set up alerts** for failed deployments

---

## Additional Resources

- [GitHub Actions Self-Hosted Runners](https://docs.github.com/en/actions/hosting-your-own-runners)
- [Docker BuildKit Cache](https://docs.docker.com/build/cache/)
- [GitHub ARM Runners (beta)](https://github.blog/changelog/2024-06-03-actions-arm-based-linux-and-windows-runners-are-now-in-public-beta/)
- [Optimizing Docker Builds](https://docs.docker.com/build/building/best-practices/)
