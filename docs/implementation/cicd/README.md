# CI/CD Implementation Documentation

This directory contains documentation for the MAAGI CI/CD pipeline implementation and optimizations.

---

## 📚 Documentation Index

### 1. [Parallel Workflow Optimization](./parallel-workflow-optimization.md)
**Comprehensive guide to the parallel CI/CD workflow**

**Topics covered:**
- Architecture overview and improvements
- Job breakdown and dependencies
- Performance metrics and comparisons
- Implementation details
- Security considerations
- Deployment safety measures
- Monitoring and debugging
- Future optimization opportunities

**Read this if you:**
- Want to understand the entire workflow architecture
- Need to modify or extend the workflow
- Are investigating performance issues
- Need detailed troubleshooting guidance

**Time to read:** ~20 minutes

---

### 2. [Workflow Quick Reference](./workflow-quick-reference.md)
**Quick reference guide for daily development**

**Topics covered:**
- Visual workflow diagram (ASCII)
- Job execution conditions
- Common scenarios and timings
- Triggering workflows (automatic & manual)
- Debugging failures
- Quick fixes and tips

**Read this if you:**
- Need quick answers about workflow behavior
- Want to understand which jobs run when
- Are debugging a failed workflow
- Need to trigger a manual deployment

**Time to read:** ~5 minutes

---

## 🚀 Quick Start

### For Developers

**I just pushed code to `main`, what happens now?**
→ Read: [Workflow Quick Reference - When Does Each Job Run?](./workflow-quick-reference.md#when-does-each-job-run)

**My tests are passing locally but failing in CI**
→ Read: [Quick Reference - Debugging Failed Workflows](./workflow-quick-reference.md#debugging-failed-workflows)

**How long will my deployment take?**
→ Read: [Quick Reference - Common Scenarios](./workflow-quick-reference.md#common-scenarios)

**I need to deploy manually**
→ Read: [Quick Reference - Manual Dispatch](./workflow-quick-reference.md#manual-dispatch)

---

### For DevOps/Platform Engineers

**Understanding the workflow architecture**
→ Read: [Optimization Guide - Architecture Overview](./parallel-workflow-optimization.md#architecture-overview)

**Modifying job dependencies**
→ Read: [Optimization Guide - Job Breakdown](./parallel-workflow-optimization.md#job-breakdown)

**Performance tuning and optimization**
→ Read: [Optimization Guide - Resource Management](./parallel-workflow-optimization.md#resource-management)

**Security and secret management**
→ Read: [Optimization Guide - Security Considerations](./parallel-workflow-optimization.md#security-considerations)

---

## 📊 Key Metrics

### Performance Improvements

| Metric | Before | After | Improvement |
|--------|--------|-------|-------------|
| Backend-only deployment | ~15-20 min | ~8-10 min | **50% faster** |
| Frontend-only deployment | ~15-20 min | ~6-8 min | **60% faster** |
| Full-stack deployment | ~25-30 min | ~12-15 min | **50% faster** |
| Documentation changes | ~2 min | Skipped | **100% faster** |

### Architecture

```
Before: Sequential (25-30 min for full deployment)
┌─────────┐ → ┌──────────┐ → ┌───────┐ → ┌────────┐ → ┌────────┐
│ Changes │   │ Backend  │   │Frontend│   │ Build  │   │ Deploy │
│ Detect  │   │ Tests    │   │ Tests  │   │ Images │   │        │
└─────────┘   └──────────┘   └────────┘   └────────┘   └────────┘

After: Parallel (12-15 min for full deployment)
                ┌─ Backend Tests → Backend Build ─┐
┌─────────┐    │                                   │    ┌────────┐
│ Changes │ ──┤        (parallel execution)        ├──→ │ Deploy │
│ Detect  │    │                                   │    │        │
└─────────┘    └─ Frontend Tests → Frontend Build ┘    └────────┘
```

---

## 🔧 Related Files

### Workflow Definition
- **File**: `.github/workflows/deploy-vps-self-hosted.yml`
- **Purpose**: Main CI/CD workflow definition
- **Language**: YAML (GitHub Actions)

### Docker Compose
- **File**: `docker-compose.vps.yml`
- **Purpose**: VPS deployment configuration
- **Services**: Backend API, Frontend, PostgreSQL, Redis, NATS, Prometheus, Grafana

### Configuration Templates
- **Environment**: `deployment/configs/env.template`
- **Prometheus**: `deployment/configs/prometheus.yml`
- **Grafana**: `deployment/configs/grafana-datasource.yml`
- **Nginx**: `deployment/configs/nginx.conf`

### Dockerfiles
- **Backend**: `docker/backend/Dockerfile`
- **Frontend**: `docker/frontend/Dockerfile`

---

## 🎯 Common Tasks

### View Workflow Runs

**GitHub UI:**
```
Repository → Actions tab → "Deploy to VPS with Self-Hosted Runner"
```

**GitHub CLI:**
```bash
gh run list --workflow=deploy-vps-self-hosted.yml
gh run watch  # Watch current run
gh run view --log  # View logs
```

---

### Trigger Manual Deployment

**GitHub UI:**
```
Actions → Deploy to VPS → Run workflow → Select options → Run
```

**GitHub CLI:**
```bash
# Production deployment (ARM64)
gh workflow run deploy-vps-self-hosted.yml

# Staging deployment (AMD64)
gh workflow run deploy-vps-self-hosted.yml \
  -f environment=staging \
  -f platform=linux/amd64
```

---

### Debug Failed Deployment

**Step 1: Check workflow logs**
```
Actions → Click failed run → Click failed job → Expand failed step
```

**Step 2: Check VPS logs**
```bash
ssh <VPS_USER>@<VPS_HOST>
cd /opt/maagi
docker-compose logs --tail=100 maagi-api
docker-compose logs --tail=100 maagi-frontend
```

**Step 3: Verify health**
```bash
# On VPS
curl http://localhost:8080/health  # Backend
curl http://localhost/health       # Frontend
docker-compose ps                   # Service status
```

---

### Monitor Cache Performance

**View caches:**
```bash
gh cache list
```

**Cache keys:**
- Go modules: `${{ runner.os }}-go-${{ hashFiles('**/go.sum') }}`
- NPM packages: Automatic with `setup-node@v4`
- Docker layers: GitHub Actions cache (`type=gha`)

**Low cache hit rate?**
- Check if dependencies are stable
- Review cache size limits
- Consider cache cleanup frequency

---

## 🔐 Security

### Required Secrets

Configure in: **Repository Settings → Secrets and variables → Actions**

**Essential Secrets:**
- `TS_AUTH_KEY` - Tailscale VPN authentication
- `VPS_USER`, `VPS_HOST` - VPS connection
- `GITHUB_TOKEN` - Automatically provided
- `DB_PASSWORD`, `REDIS_PASSWORD` - Database credentials
- `JWT_SECRET`, `ENCRYPTION_KEY` - Application security
- `CORS_ORIGINS` - CORS configuration
- `GRAFANA_ADMIN_PASSWORD` - Monitoring access

**Security Features:**
- Secrets never logged
- Tailscale encrypted VPN
- Vulnerability scanning (Trivy)
- Health checks before go-live
- Automatic rollback on failure

---

## 📈 Monitoring

### GitHub Actions Metrics

**Monitor:**
- Workflow duration trends
- Job success/failure rates
- Cache hit rates
- Deployment frequency

**Access:**
```
Repository → Insights → Actions usage
```

---

### Deployment Health

**Automated Checks:**
1. Container running status (3-min timeout)
2. Backend API health (`/health`)
3. Frontend health (`/health`)
4. Asset file verification
5. API proxy verification

**Manual Verification:**
```bash
# Connect via Tailscale
tailscale ssh <VPS_HOST>

# Check all services
cd /opt/maagi
docker-compose ps
docker-compose logs --tail=50 maagi-api
docker-compose logs --tail=50 maagi-frontend

# Test endpoints
curl http://localhost:8080/health
curl http://localhost/health
curl http://localhost/api/v1/notifications/health
```

---

## 🐛 Troubleshooting

### Workflow Won't Start

**Possible Causes:**
- Branch protection rules
- Insufficient permissions
- Workflow disabled
- Self-hosted runner offline

**Check:**
```bash
# Verify workflow is enabled
gh workflow list

# Check runner status (in repository settings)
Settings → Actions → Runners
```

---

### Tests Pass Locally, Fail in CI

**Common Reasons:**
1. Environment differences
2. Missing dependencies
3. Timing issues (race conditions)
4. Resource constraints

**Debug:**
```bash
# Backend
make test
make test-integration-docker

# Frontend
cd frontend/maagi-ui
npm run build-only
npm run type-check
```

---

### Deployment Succeeds but App Not Working

**Check:**
1. Environment variables correctly set
2. Database migrations applied
3. Network connectivity (Tailscale)
4. Container logs for errors
5. Health endpoints responding

**Debug:**
```bash
# On VPS
docker-compose ps              # All running?
docker-compose logs maagi-api  # Any errors?
curl http://localhost:8080/health  # Backend OK?
curl http://localhost/health       # Frontend OK?

# Check environment
cd /opt/maagi
grep -v "PASSWORD\|SECRET\|KEY" .env | head -20
```

---

## 🚦 Status Indicators

### Job Status Colors

| Status | Color | Symbol | Action |
|--------|-------|--------|--------|
| Success | 🟢 Green | ✅ | Continue |
| In Progress | 🟡 Yellow | ⏳ | Wait |
| Failure | 🔴 Red | ❌ | Fix |
| Skipped | ⚪ Gray | ⏭️ | OK |
| Cancelled | ⚫ Black | 🚫 | Retry |

---

## 📝 Maintenance

### Regular Tasks

**Weekly:**
- [ ] Review failed workflow runs
- [ ] Check cache hit rates
- [ ] Monitor deployment frequency

**Monthly:**
- [ ] Review workflow duration trends
- [ ] Update action versions if available
- [ ] Audit secret rotation needs
- [ ] Review security scan results

**Quarterly:**
- [ ] Performance optimization review
- [ ] Documentation updates
- [ ] Workflow architecture assessment
- [ ] Runner capacity planning

---

## 📖 Additional Resources

### GitHub Actions Documentation
- [Workflow Syntax](https://docs.github.com/en/actions/using-workflows/workflow-syntax-for-github-actions)
- [Self-Hosted Runners](https://docs.github.com/en/actions/hosting-your-own-runners)
- [Caching Dependencies](https://docs.github.com/en/actions/using-workflows/caching-dependencies-to-speed-up-workflows)

### Docker Documentation
- [Multi-Stage Builds](https://docs.docker.com/build/building/multi-stage/)
- [Docker Compose](https://docs.docker.com/compose/)
- [BuildKit Cache](https://docs.docker.com/build/cache/)

### Tailscale
- [GitHub Actions](https://tailscale.com/kb/1132/github-actions/)
- [SSH Access](https://tailscale.com/kb/1193/tailscale-ssh/)

---

## 🤝 Contributing

### Proposing Changes

**For workflow modifications:**
1. Test locally with `act` (GitHub Actions local runner)
2. Create branch with descriptive name
3. Test with manual dispatch first
4. Document changes in this directory
5. Update quick reference if behavior changes

**For documentation improvements:**
1. Follow existing structure and style
2. Keep quick reference concise
3. Add detailed explanations to optimization guide
4. Update README if adding new sections

---

## 📞 Support

**Questions about workflow behavior?**
→ Read: [Workflow Quick Reference](./workflow-quick-reference.md)

**Need architectural details?**
→ Read: [Optimization Guide](./parallel-workflow-optimization.md)

**Deployment issues?**
→ Check: [Troubleshooting](#troubleshooting) section above

**Still need help?**
→ Contact: DevOps team or create GitHub issue

---

**Last Updated**: November 2, 2025
**Maintained By**: Development Team
**Next Review**: February 2, 2026
