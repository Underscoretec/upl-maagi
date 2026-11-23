# GitHub Actions Deployment Proposal for MAAGI

## Executive Summary

This proposal outlines multiple strategies for deploying the MAAGI real estate management system to Virtual Private Servers (VPS) using GitHub Actions for continuous deployment. We evaluate deployment options for both Hetzner Cloud and DigitalOcean, considering the dual-architecture nature of MAAGI (Go backend + Vue.js frontend).

## Table of Contents

1. [Current Architecture Overview](#current-architecture-overview)
2. [Deployment Requirements](#deployment-requirements)
3. [VPS Provider Comparison](#vps-provider-comparison)
4. [Deployment Strategy Options](#deployment-strategy-options)
5. [GitHub Actions Workflow Designs](#github-actions-workflow-designs)
6. [Security Considerations](#security-considerations)
7. [Cost Analysis](#cost-analysis)
8. [Recommendations](#recommendations)

## Current Architecture Overview

### Application Stack
- **Backend**: Go 1.21+ with Gin framework
- **Frontend**: Vue.js 3 with Vite
- **Database**: PostgreSQL 17
- **Message Queue**: NATS JetStream
- **Cache**: Redis
- **Monitoring**: Prometheus + Grafana
- **Container Runtime**: Docker/Podman

### Current Services Required
- PostgreSQL (Primary Database)
- NATS JetStream (Event Streaming)
- Redis (Caching)
- Prometheus (Metrics)
- Grafana (Dashboards)

## Deployment Requirements

### Minimum Infrastructure Needs
- **CPU**: 4 vCPUs minimum (8 recommended for production)
- **RAM**: 8GB minimum (16GB recommended)
- **Storage**: 100GB SSD minimum
- **Network**: Public IPv4, internal networking for services
- **SSL/TLS**: Let's Encrypt integration
- **Backup**: Automated database backups
- **Monitoring**: Health checks and alerts

### Scalability Requirements
- Ability to scale horizontally (multiple backend instances)
- Load balancer support
- Database replication capability
- CDN integration for static assets

## VPS Provider Comparison

### Hetzner Cloud

**Pros:**
- Excellent price-to-performance ratio
- European data centers (low latency for EU)
- Robust API for automation
- Native IPv6 support
- Floating IPs available
- Volume snapshots for backups

**Cons:**
- Limited global presence (mainly EU/US)
- Smaller ecosystem compared to major clouds
- Less managed services

**Pricing Example (CPX31):**
- 4 vCPUs, 8GB RAM, 160GB SSD: ~€16/month
- 8 vCPUs, 16GB RAM, 240GB SSD: ~€32/month

### DigitalOcean

**Pros:**
- Global data center presence
- Excellent developer experience
- Managed databases available
- Built-in monitoring
- Spaces (S3-compatible storage)
- App Platform for simplified deployments

**Cons:**
- Higher pricing than Hetzner
- Limited advanced networking features

**Pricing Example:**
- 4 vCPUs, 8GB RAM, 160GB SSD: ~$48/month
- 8 vCPUs, 16GB RAM, 320GB SSD: ~$96/month

## Deployment Strategy Options

### Option 1: Docker Compose on Single VPS (Simplest)

**Architecture:**
```
┌─────────────────────────────────────┐
│          VPS Instance               │
│                                     │
│  ┌──────────┐    ┌──────────┐     │
│  │  Nginx   │───▶│ Frontend │     │
│  │ (Reverse │    │  (Vite)  │     │
│  │  Proxy)  │    └──────────┘     │
│  └─────┬────┘                      │
│        │         ┌──────────┐     │
│        └────────▶│ Backend  │     │
│                  │   (Go)   │     │
│                  └────┬─────┘     │
│                       │            │
│  ┌──────────────────┬─┴──────┐    │
│  │PostgreSQL│ NATS  │ Redis  │    │
│  └──────────┴───────┴────────┘    │
└─────────────────────────────────────┘
```

**Deployment Flow:**
1. GitHub Actions builds Docker images
2. Pushes images to registry (GitHub Container Registry or DockerHub)
3. SSH to VPS and pulls new images
4. Runs docker-compose up with new versions

**Pros:**
- Simple to set up and maintain
- Cost-effective for small to medium scale
- Easy rollback capability

**Cons:**
- Single point of failure
- Limited scalability
- Downtime during deployments

**GitHub Actions Workflow:**
```yaml
name: Deploy to VPS (Docker Compose)
on:
  push:
    branches: [main]

jobs:
  build-and-deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Build Backend Docker Image
        run: |
          docker build -t ghcr.io/${{ github.repository }}/backend:${{ github.sha }} .
          docker tag ghcr.io/${{ github.repository }}/backend:${{ github.sha }} ghcr.io/${{ github.repository }}/backend:latest

      - name: Build Frontend Docker Image
        run: |
          cd frontend/maagi-ui
          docker build -t ghcr.io/${{ github.repository }}/frontend:${{ github.sha }} .
          docker tag ghcr.io/${{ github.repository }}/frontend:${{ github.sha }} ghcr.io/${{ github.repository }}/frontend:latest

      - name: Push to GitHub Container Registry
        run: |
          echo ${{ secrets.GITHUB_TOKEN }} | docker login ghcr.io -u ${{ github.actor }} --password-stdin
          docker push ghcr.io/${{ github.repository }}/backend:${{ github.sha }}
          docker push ghcr.io/${{ github.repository }}/backend:latest
          docker push ghcr.io/${{ github.repository }}/frontend:${{ github.sha }}
          docker push ghcr.io/${{ github.repository }}/frontend:latest

      - name: Deploy to VPS
        uses: appleboy/ssh-action@v0.1.5
        with:
          host: ${{ secrets.VPS_HOST }}
          username: ${{ secrets.VPS_USER }}
          key: ${{ secrets.VPS_SSH_KEY }}
          script: |
            cd /opt/maagi
            docker-compose pull
            docker-compose up -d --remove-orphans
            docker system prune -af
```

### Option 2: Kubernetes (K3s) Deployment (Scalable)

**Architecture:**
```
┌─────────────────────────────────────────────┐
│              K3s Cluster                    │
│                                             │
│  ┌─────────────────────────────────┐       │
│  │         Ingress (Traefik)       │       │
│  └──────┬──────────────┬───────────┘       │
│         │              │                    │
│  ┌──────▼────┐  ┌─────▼──────┐            │
│  │ Frontend  │  │   Backend   │            │
│  │ (3 pods)  │  │  (3 pods)   │            │
│  └───────────┘  └──────┬──────┘            │
│                        │                    │
│  ┌─────────────────────▼──────────┐        │
│  │   StatefulSets (Databases)     │        │
│  │  PostgreSQL │ NATS │ Redis     │        │
│  └────────────────────────────────┘        │
└─────────────────────────────────────────────┘
```

**Deployment Flow:**
1. GitHub Actions builds and pushes container images
2. Updates Kubernetes manifests or Helm values
3. Applies changes using kubectl or Helm

**Pros:**
- Highly scalable
- Zero-downtime deployments
- Self-healing capabilities
- Better resource utilization

**Cons:**
- Complex setup
- Requires Kubernetes knowledge
- Higher resource overhead

**GitHub Actions Workflow:**
```yaml
name: Deploy to K3s Cluster
on:
  push:
    branches: [main]

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Build and Push Images
        run: |
          # Build and push logic here

      - name: Deploy to K3s
        run: |
          echo "${{ secrets.KUBECONFIG }}" | base64 -d > kubeconfig
          export KUBECONFIG=kubeconfig

          # Update image tags in manifests
          kubectl set image deployment/backend backend=ghcr.io/${{ github.repository }}/backend:${{ github.sha }}
          kubectl set image deployment/frontend frontend=ghcr.io/${{ github.repository }}/frontend:${{ github.sha }}

          # Wait for rollout
          kubectl rollout status deployment/backend
          kubectl rollout status deployment/frontend
```

### Option 3: Blue-Green Deployment (Zero Downtime)

**Architecture:**
```
┌──────────────────────────────────────────┐
│          Load Balancer (Nginx)           │
└─────────────┬────────────┬───────────────┘
              │            │
    ┌─────────▼───┐  ┌────▼─────────┐
    │    Blue     │  │    Green     │
    │ Environment │  │ Environment  │
    │  (Active)   │  │  (Standby)   │
    └─────────────┘  └──────────────┘
```

**Deployment Flow:**
1. Deploy to inactive environment (Green)
2. Run smoke tests on Green
3. Switch load balancer to Green
4. Keep Blue as rollback option

**Pros:**
- Zero downtime
- Easy rollback
- Production testing capability

**Cons:**
- Requires double resources
- More complex networking

**GitHub Actions Workflow:**
```yaml
name: Blue-Green Deployment
on:
  push:
    branches: [main]

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - name: Determine Target Environment
        id: target
        run: |
          # Check which environment is currently active
          ACTIVE=$(ssh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "cat /opt/maagi/active")
          if [ "$ACTIVE" = "blue" ]; then
            echo "target=green" >> $GITHUB_OUTPUT
          else
            echo "target=blue" >> $GITHUB_OUTPUT
          fi

      - name: Deploy to ${{ steps.target.outputs.target }}
        run: |
          # Deploy to inactive environment
          ssh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "
            cd /opt/maagi/${{ steps.target.outputs.target }}
            docker-compose pull
            docker-compose up -d
          "

      - name: Health Check
        run: |
          # Run health checks on new deployment
          ./scripts/health-check.sh ${{ steps.target.outputs.target }}

      - name: Switch Traffic
        if: success()
        run: |
          ssh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "
            echo '${{ steps.target.outputs.target }}' > /opt/maagi/active
            nginx -s reload
          "
```

### Option 4: Containerized with Managed Services (Hybrid)

**Architecture:**
```
┌────────────────────────────────┐
│         VPS Instance           │
│                                │
│  ┌──────────┐  ┌──────────┐  │
│  │  Nginx   │  │ Frontend │  │
│  └─────┬────┘  │  (CDN)   │  │
│        │       └──────────┘  │
│        │                      │
│  ┌─────▼──────┐               │
│  │  Backend   │               │
│  │    (Go)    │               │
│  └─────┬──────┘               │
└────────┼───────────────────────┘
         │
    ┌────▼─────────────────┐
    │  Managed Services    │
    │  - PostgreSQL (DO)   │
    │  - Redis (DO)        │
    │  - S3 Storage        │
    └──────────────────────┘
```

**Pros:**
- Reduced operational overhead
- Professional database management
- Better reliability for critical services

**Cons:**
- Higher cost
- Vendor lock-in for some services
- Network latency between services

### Option 5: GitOps with ArgoCD (Advanced)

**Architecture:**
```
GitHub Actions → Build Images → Update Manifests
                                      ↓
                              ArgoCD watches repo
                                      ↓
                            Auto-deploys to cluster
```

**Pros:**
- Declarative deployments
- Automatic sync
- Built-in rollback
- Audit trail

**Cons:**
- Complex initial setup
- Requires separate config repo
- Learning curve

## GitHub Actions Workflow Designs

### Base Workflow Components

#### 1. Build Stage
```yaml
build:
  runs-on: ubuntu-latest
  outputs:
    backend-image: ${{ steps.image.outputs.backend }}
    frontend-image: ${{ steps.image.outputs.frontend }}
  steps:
    - uses: actions/checkout@v3

    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version: '1.21'

    - name: Run Tests
      run: make test

    - name: Build Backend
      run: make build

    - name: Set up Node
      uses: actions/setup-node@v3
      with:
        node-version: '18'

    - name: Build Frontend
      working-directory: frontend/maagi-ui
      run: |
        npm ci
        npm run build
```

#### 2. Security Scanning
```yaml
security:
  runs-on: ubuntu-latest
  steps:
    - name: Run Trivy Security Scan
      uses: aquasecurity/trivy-action@master
      with:
        image-ref: ghcr.io/${{ github.repository }}/backend:${{ github.sha }}
        format: 'sarif'
        output: 'trivy-results.sarif'

    - name: Upload Trivy results to GitHub Security
      uses: github/codeql-action/upload-sarif@v2
      with:
        sarif_file: 'trivy-results.sarif'
```

#### 3. Database Migration
```yaml
migrate:
  runs-on: ubuntu-latest
  needs: [build]
  steps:
    - name: Run Database Migrations
      run: |
        ssh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "
          docker run --rm \
            --network maagi_network \
            -e DATABASE_URL=${{ secrets.DATABASE_URL }} \
            ghcr.io/${{ github.repository }}/backend:${{ github.sha }} \
            /app/maagi migrate up
        "
```

### Environment-Specific Workflows

#### Development Deployment
```yaml
name: Deploy to Development
on:
  pull_request:
    types: [opened, synchronize]

jobs:
  deploy-preview:
    runs-on: ubuntu-latest
    steps:
      - name: Create Preview Environment
        run: |
          # Deploy PR-specific environment
          PREVIEW_URL="pr-${{ github.event.pull_request.number }}.dev.maagi.com"
          # Deployment logic here

      - name: Comment PR with Preview URL
        uses: actions/github-script@v6
        with:
          script: |
            github.rest.issues.createComment({
              issue_number: context.issue.number,
              owner: context.repo.owner,
              repo: context.repo.repo,
              body: '🚀 Preview environment deployed to: ' + process.env.PREVIEW_URL
            })
```

#### Staging Deployment
```yaml
name: Deploy to Staging
on:
  push:
    branches: [develop]

jobs:
  deploy-staging:
    runs-on: ubuntu-latest
    environment: staging
    steps:
      # Deployment steps with staging-specific configs
```

#### Production Deployment
```yaml
name: Deploy to Production
on:
  push:
    tags: ['v*']

jobs:
  deploy-production:
    runs-on: ubuntu-latest
    environment: production
    steps:
      - name: Create GitHub Release
        uses: actions/create-release@v1
        with:
          tag_name: ${{ github.ref }}
          release_name: Release ${{ github.ref }}

      # Production deployment with approval gates
```

## Security Considerations

### Secrets Management

#### GitHub Secrets Required
```yaml
# VPS Access
VPS_HOST: IP address of VPS
VPS_USER: SSH username
VPS_SSH_KEY: Private SSH key (base64 encoded)

# Container Registry
REGISTRY_USERNAME: Container registry username
REGISTRY_PASSWORD: Container registry password

# Application Secrets
DATABASE_URL: PostgreSQL connection string
JWT_SECRET: JWT signing secret
NATS_URL: NATS connection string
REDIS_URL: Redis connection string

# Monitoring
SLACK_WEBHOOK: Deployment notifications
SENTRY_DSN: Error tracking
```

#### Secret Rotation Strategy
```yaml
name: Rotate Secrets
on:
  schedule:
    - cron: '0 0 1 * *'  # Monthly

jobs:
  rotate:
    runs-on: ubuntu-latest
    steps:
      - name: Generate New Secrets
        run: |
          # Generate new secrets
          NEW_JWT_SECRET=$(openssl rand -base64 32)

      - name: Update Application
        run: |
          # Update secrets in VPS
          # Trigger rolling restart
```

### Network Security

#### Firewall Configuration
```bash
# UFW rules for VPS
ufw default deny incoming
ufw default allow outgoing
ufw allow ssh
ufw allow http
ufw allow https
ufw allow from 10.0.0.0/8 to any port 5432  # PostgreSQL internal only
ufw allow from 10.0.0.0/8 to any port 4222  # NATS internal only
ufw allow from 10.0.0.0/8 to any port 6379  # Redis internal only
```

#### SSL/TLS Setup
```yaml
- name: Setup Let's Encrypt
  run: |
    ssh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "
      certbot --nginx -d maagi.com -d www.maagi.com \
        --non-interactive --agree-tos \
        --email admin@maagi.com
    "
```

## Cost Analysis

### Hetzner Cloud Setup

#### Single VPS (Option 1)
- **VPS**: CPX31 (4 vCPU, 8GB RAM): €16/month
- **Backup**: Snapshots: €1.20/month
- **Total**: ~€17.20/month (~$19/month)

#### K3s Cluster (Option 2)
- **Master Node**: CPX21 (3 vCPU, 4GB RAM): €8.50/month
- **Worker Nodes**: 2x CPX31 (4 vCPU, 8GB RAM): €32/month
- **Load Balancer**: €5/month
- **Total**: ~€45.50/month (~$50/month)

#### Blue-Green (Option 3)
- **2x VPS**: 2x CPX31: €32/month
- **Load Balancer**: €5/month
- **Total**: ~€37/month (~$41/month)

### DigitalOcean Setup

#### Single Droplet (Option 1)
- **Droplet**: 4 vCPU, 8GB RAM: $48/month
- **Backup**: $9.60/month
- **Total**: ~$57.60/month

#### Kubernetes Cluster (Option 2)
- **K8s Cluster**: 3 nodes (2 vCPU, 4GB each): $90/month
- **Load Balancer**: $12/month
- **Total**: ~$102/month

#### Managed Services (Option 4)
- **App Platform**: $40/month (2 containers)
- **Managed PostgreSQL**: $60/month
- **Managed Redis**: $60/month
- **Total**: ~$160/month

## Monitoring & Observability

### Health Check Implementation
```yaml
- name: Health Check After Deployment
  run: |
    for i in {1..30}; do
      if curl -f https://api.maagi.com/health; then
        echo "Health check passed"
        exit 0
      fi
      echo "Waiting for service to be healthy..."
      sleep 10
    done
    echo "Health check failed"
    exit 1
```

### Rollback Strategy
```yaml
- name: Automatic Rollback on Failure
  if: failure()
  run: |
    ssh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "
      cd /opt/maagi
      docker-compose down
      docker-compose up -d backend:previous frontend:previous
    "
```

## Recommendations

### For Initial Launch (MVP)
**Recommended: Option 1 - Docker Compose on Single VPS with Hetzner**

**Reasons:**
- Lowest cost (~$19/month)
- Simplest to implement and maintain
- Sufficient for initial user base
- Easy to migrate to more complex setups later

**Implementation Timeline:**
- Week 1: Setup VPS, configure firewall, install Docker
- Week 2: Create GitHub Actions workflow, test deployments
- Week 3: Add monitoring, backups, and alerts
- Week 4: Production deployment and documentation

### For Growth Phase (6-12 months)
**Recommended: Option 3 - Blue-Green Deployment**

**Reasons:**
- Zero-downtime deployments
- Easy rollback capability
- Better testing in production-like environment
- Reasonable cost increase

### For Scale Phase (12+ months)
**Recommended: Option 2 - Kubernetes with K3s**

**Reasons:**
- True horizontal scalability
- Self-healing infrastructure
- Better resource utilization
- Industry-standard deployment platform

## Implementation Checklist

### Phase 1: Basic Setup
- [ ] Choose VPS provider (Hetzner vs DigitalOcean)
- [ ] Provision VPS instance
- [ ] Setup SSH keys and secure access
- [ ] Install Docker/Docker Compose
- [ ] Configure firewall rules
- [ ] Setup domain and DNS
- [ ] Configure SSL with Let's Encrypt

### Phase 2: CI/CD Pipeline
- [ ] Create Dockerfile for backend
- [ ] Create Dockerfile for frontend
- [ ] Setup GitHub Container Registry
- [ ] Create base GitHub Actions workflow
- [ ] Add build and test stages
- [ ] Add deployment stage
- [ ] Configure secrets in GitHub

### Phase 3: Production Readiness
- [ ] Setup database backups
- [ ] Configure monitoring (Prometheus/Grafana)
- [ ] Add health checks
- [ ] Implement rollback mechanism
- [ ] Setup error tracking (Sentry)
- [ ] Configure log aggregation
- [ ] Create deployment documentation

### Phase 4: Optimization
- [ ] Add caching layers
- [ ] Optimize Docker images
- [ ] Implement CDN for static assets
- [ ] Setup horizontal scaling triggers
- [ ] Add performance monitoring

## Migration Path

### From Option 1 → Option 3 (Blue-Green)
1. Provision second VPS
2. Duplicate environment setup
3. Update GitHub Actions workflow
4. Test blue-green switching
5. Migrate DNS

### From Option 1 → Option 2 (Kubernetes)
1. Provision K3s cluster nodes
2. Install K3s
3. Create Kubernetes manifests
4. Migrate data volumes
5. Update GitHub Actions workflow
6. Test scaling capabilities

## Risk Mitigation

### Deployment Risks
- **Risk**: Failed deployment breaks production
- **Mitigation**: Implement health checks and automatic rollback

### Security Risks
- **Risk**: Exposed secrets in logs
- **Mitigation**: Use GitHub secrets, mask sensitive outputs

### Availability Risks
- **Risk**: Single point of failure
- **Mitigation**: Regular backups, quick recovery procedures

### Performance Risks
- **Risk**: Slow deployments affecting users
- **Mitigation**: Blue-green deployment, CDN for static assets

## Decision Matrix

| Criteria | Option 1 | Option 2 | Option 3 | Option 4 | Option 5 |
|----------|----------|----------|----------|----------|----------|
| Initial Cost | ⭐⭐⭐⭐⭐ | ⭐⭐ | ⭐⭐⭐ | ⭐ | ⭐⭐ |
| Complexity | ⭐⭐⭐⭐⭐ | ⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐ |
| Scalability | ⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| Maintenance | ⭐⭐⭐⭐ | ⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐ |
| Reliability | ⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| Time to Deploy | ⭐⭐⭐⭐⭐ | ⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐ | ⭐ |

## Conclusion

For MAAGI's current stage, we recommend starting with **Option 1 (Docker Compose on Hetzner VPS)** for its simplicity and cost-effectiveness. This provides a solid foundation that can be evolved as the application grows.

The proposed GitHub Actions workflows provide automated, secure deployments with proper testing and rollback capabilities. As the application scales, the migration path to more sophisticated options is clear and well-documented.

## Next Steps

1. **Review and approve** deployment strategy
2. **Select VPS provider** (Hetzner vs DigitalOcean)
3. **Create infrastructure** provisioning scripts
4. **Implement GitHub Actions** workflows
5. **Test deployment pipeline** in staging environment
6. **Document operational procedures**
7. **Train team** on deployment processes

---

**Document Version**: 1.0
**Date**: September 2024
**Author**: MAAGI DevOps Team
**Status**: Awaiting Decision