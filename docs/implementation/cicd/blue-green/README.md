# Blue-Green Deployment Implementation

Zero-downtime deployment pipeline for the 2-server Hetzner production architecture.

## Quick Reference

| Doc | Purpose |
|-----|---------|
| [PROGRESS.md](./PROGRESS.md) | Implementation tracker with per-task status and test requirements |
| [DEPLOYMENT_PROPOSALS.md](../../../deployment/releases/1.0/DEPLOYMENT_PROPOSALS.md) | Full proposal with architecture diagrams, comparison matrix, and credential flow |

## What This Changes

**Before:** Single `docker-compose.production-app.yml` with 11 services. Deploys run `docker compose down` (2-5 min downtime), then `docker compose up`.

**After:** Two compose files (infra + app), blue-green slot switching via Traefik file provider, pre-flight migrations in a one-shot container, preview gate for visual review before traffic switch.

## Architecture

```
App Server:
├── docker-compose.production-infra.yml   ← Deployed rarely
│   ├── Traefik, Redis, NATS, Vault       (always running)
│   └── LGTM, OTel Collector              (always running)
│
├── docker-compose.production-app.yml     ← Deployed per code change
│   ├── maagi-api-{blue|green}
│   ├── maagi-frontend-{blue|green}
│   └── maagi-frontend-final-{blue|green}
│
├── scripts/deploy-blue-green.sh          ← Orchestrates slot swap
└── /opt/maagi/active-slot                ← Tracks current slot
```

## Phases

1. **Backend changes** — `migrate` CLI subcommand + `SKIP_STARTUP_MIGRATION` flag
2. **Compose split** — Infrastructure and application layers
3. **Deploy script** — Blue-green orchestration with health checks and rollback
4. **Traefik routing** — File-based dynamic config for slot switching
5. **GHA workflow** — Updated pipeline with preview gate and approval flow
6. **Local dev testing** — Validation scripts and dev compose profile
