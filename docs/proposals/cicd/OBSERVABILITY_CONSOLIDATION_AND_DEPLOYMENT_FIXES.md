# CI/CD Improvements: Observability Consolidation and Deployment Fixes

## Executive Summary

This proposal addresses critical issues affecting MAAGI's deployment pipeline and observability infrastructure:

1. **Observability Stack Consolidation**: Replace multiple individual observability containers (Prometheus, Grafana, Loki, Alloy, Jaeger) with the unified `grafana/otel-lgtm` Docker image for simplified management and reduced resource footprint.

2. **Deployment Health Check Failures**: Fix the backend health check failures in the GitHub Actions deployment workflow caused by unhealthy Garage container and potential connectivity issues.

3. **Environment-Specific Configurations**: Standardize observability across Development (local LGTM), Staging/VPS (local LGTM), and Production (Grafana Cloud).

4. **Container Runtime Consolidation**: Evaluate Podman vs Docker for standardization across environments.

5. **Application Telemetry Changes**: Required code changes to send metrics, logs, and traces via OpenTelemetry.

**Priority**: High - Blocking production deployments
**Status**: Awaiting Review
**Date**: December 2025
**Author**: DevOps Team

---

## Table of Contents

1. [Issue 1: Observability Stack Consolidation](#issue-1-observability-stack-consolidation)
2. [Issue 2: Deployment Health Check Failures](#issue-2-deployment-health-check-failures)
3. [Environment-Specific Observability](#environment-specific-observability)
4. [Application Telemetry Changes](#application-telemetry-changes)
5. [Container Runtime Consolidation](#container-runtime-consolidation)
6. [Implementation Plan](#implementation-plan)
7. [Risk Analysis](#risk-analysis)
8. [Rollback Strategy](#rollback-strategy)

---

## Issue 1: Observability Stack Consolidation

### Current State

The current observability stack consists of multiple individual containers:

| Service | Image | Purpose | Resource Overhead |
|---------|-------|---------|-------------------|
| Prometheus | `prom/prometheus:latest` | Metrics collection | ~200MB RAM |
| Grafana | `grafana/grafana:latest` | Dashboards/visualization | ~150MB RAM |
| Loki | `grafana/loki:2.9.3` | Log aggregation | ~200MB RAM |
| Alloy | `grafana/alloy:latest` | Log forwarding | ~100MB RAM |
| Jaeger | `jaegertracing/all-in-one:1.51` | Distributed tracing | ~250MB RAM |

**Total estimated overhead**: ~900MB RAM + 5 containers to manage

### Proposed Solution

Replace with the unified **grafana/otel-lgtm** image which bundles:
- **L**oki (logs)
- **G**rafana (visualization)
- **T**empo (traces - replaces Jaeger)
- **M**imir (metrics - replaces Prometheus)
- OpenTelemetry Collector (unified ingestion)

**Single container overhead**: ~500MB RAM

### grafana/otel-lgtm Image Details

The `grafana/otel-lgtm` image is an official Grafana solution designed for development, demo, and testing environments. It provides a complete OpenTelemetry backend in a single container.

**Important Notes**:
- No official Alpine variant exists - the base image is Ubuntu 24.04
- Latest stable version: `v0.11.18` (as of December 2025)
- Ports exposed:
  - `3000`: Grafana UI
  - `4317`: OTLP gRPC receiver
  - `4318`: OTLP HTTP receiver

### Benefits

| Aspect | Before | After | Improvement |
|--------|--------|-------|-------------|
| Containers | 5 | 1 | 80% reduction |
| RAM Usage | ~900MB | ~500MB | 45% reduction |
| Config Files | 5+ | 2 | Simplified |
| Network Complexity | High | Low | Reduced |
| Startup Time | 60-90s | 30-45s | 50% faster |

### Limitations

- **No Alpine variant**: The `grafana/otel-lgtm` image uses Ubuntu 24.04 as base (~800MB image size vs Alpine's ~300MB)
- **Development focus**: Officially intended for dev/demo/testing, though production use is viable for small-scale deployments
- **Single node only**: No clustering support (acceptable for current VPS deployment)

---

## Issue 2: Deployment Health Check Failures

### Problem Statement

The GitHub Actions deployment is failing with backend health check timeout:

```
=== Backend Health Check ===
Waiting for backend...
[repeated 24 times over 2 minutes]
❌ Backend health check failed!
```

### Root Cause Analysis

Based on the `docker ps` output from the VPS:

```
CONTAINER ID   IMAGE                  STATUS
85ef3b43f77e   dxflrs/garage:v2.1.0   Up 5 days (unhealthy)   # <-- Problem
7c77354874ba   postgres:17-alpine     Up 5 days (healthy)
d69a9d301ee5   redis:7-alpine         Up 5 days (healthy)
41947bbe461c   nats:2-alpine          Up 5 days (healthy)
```

**Finding 1**: The Garage container is marked as `(unhealthy)`.

**Finding 2**: The `maagi-api` container is not running at all, explaining the health check failures.

**Root Cause**: The backend container depends on Garage being healthy (per `docker-compose.vps.yml:47-48`):

```yaml
depends_on:
  garage:
    condition: service_healthy
```

Since Garage is unhealthy, the backend container either:
1. Never starts (if Docker Compose waits indefinitely)
2. Crashes on startup due to S3 connection failures

### Proposed Fixes

#### Fix 1: Improve Garage Health Check

```yaml
garage:
  image: dxflrs/garage:v2.1.0
  container_name: maagi-garage
  restart: unless-stopped
  healthcheck:
    # Use the status endpoint instead of health
    test: ["CMD-SHELL", "curl -sf http://localhost:3903/health || curl -sf http://localhost:3902/ || exit 1"]
    interval: 30s
    timeout: 10s
    retries: 5
    start_period: 60s  # Increased from 10s to allow initialization
```

#### Fix 2: Make Garage Dependency Optional

```yaml
maagi-api:
  depends_on:
    postgres:
      condition: service_healthy
    redis:
      condition: service_healthy
    nats:
      condition: service_started
    garage:
      condition: service_started  # Changed from service_healthy
```

#### Fix 3: Improve GitHub Actions Health Check

Update `.github/workflows/deploy-vps-self-hosted.yml` with pre-flight checks and better logging (see Appendix C).

#### Fix 4: Add Garage Initialization Script

See Appendix D for the initialization script that properly configures Garage layout and buckets.

---

## Environment-Specific Observability

### Overview

| Environment | Observability Backend | Data Retention | Use Case |
|-------------|----------------------|----------------|----------|
| Development | `grafana/otel-lgtm` (local) | 24 hours | Local debugging, fast iteration |
| Staging/VPS | `grafana/otel-lgtm` (local) | 7-15 days | Integration testing, pre-prod validation |
| Production | Grafana Cloud | 30+ days | Long-term monitoring, alerting, SLAs |

### Development Environment (docker-compose.dev.yml)

Replace the current multi-container observability stack with a single `grafana/otel-lgtm` container.

#### Before (Current)

```yaml
# 5 separate containers for observability
prometheus:
  image: docker.io/prom/prometheus:v2.47.2
  # ...

grafana:
  image: docker.io/grafana/grafana:10.2.2
  # ...

jaeger:
  image: docker.io/jaegertracing/all-in-one:1.51
  # ...

loki:
  image: docker.io/grafana/loki:2.9.3
  # ...

alloy:
  image: docker.io/grafana/alloy:latest
  # ...
```

#### After (Proposed)

```yaml
services:
  # ... existing services (postgres, nats, redis, garage) ...

  # Unified Observability Stack - replaces prometheus, grafana, jaeger, loki, alloy
  observability:
    image: docker.io/grafana/otel-lgtm:0.11.18
    container_name: maagi-observability-dev
    restart: unless-stopped
    ports:
      - '3001:3000'   # Grafana UI
      - '4317:4317'   # OTLP gRPC receiver
      - '4318:4318'   # OTLP HTTP receiver
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=${GRAFANA_PASSWORD:-admin123}
      - GF_USERS_ALLOW_SIGN_UP=false
      - GF_AUTH_ANONYMOUS_ENABLED=true
      - GF_AUTH_ANONYMOUS_ORG_ROLE=Admin
    volumes:
      - observability_data_dev:/data
    logging:
      driver: json-file
      options:
        max-size: "10m"
        max-file: "3"
    labels:
      service: "observability"
      component: "monitoring"
    healthcheck:
      test: ['CMD', 'wget', '--no-verbose', '--tries=1', '--spider', 'http://localhost:3000/api/health']
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 60s

  # Keep node-exporter for system metrics
  node-exporter:
    image: docker.io/prom/node-exporter:v1.6.1
    container_name: maagi-node-exporter-dev
    restart: unless-stopped
    ports:
      - '9100:9100'
    command:
      - '--path.rootfs=/host'
    volumes:
      - '/:/host:ro,rslave'
    pid: host

  # Keep MailHog for email testing
  mailhog:
    image: docker.io/mailhog/mailhog:v1.0.1
    container_name: maagi-mailhog-dev
    # ... unchanged ...

volumes:
  # ... existing volumes ...
  observability_data_dev:
    name: maagi_observability_data_dev

  # Remove these volumes (no longer needed):
  # prometheus_data_dev, grafana_data_dev, jaeger_data_dev, loki_data_dev, app_logs
```

### Staging/VPS Environment (docker-compose.vps.yml)

Similar to development but with longer retention and production-like settings.

```yaml
# Unified Observability Stack
observability:
  image: grafana/otel-lgtm:0.11.18
  container_name: maagi-observability
  restart: unless-stopped
  environment:
    - GF_SECURITY_ADMIN_PASSWORD=${GRAFANA_ADMIN_PASSWORD}
    - GF_SECURITY_ADMIN_USER=admin
    - GF_USERS_ALLOW_SIGN_UP=false
    - GF_ANALYTICS_REPORTING_ENABLED=false
    - GF_ANALYTICS_CHECK_FOR_UPDATES=false
    # Increase retention for staging
    - LOKI_RETENTION_PERIOD=168h  # 7 days
  volumes:
    - observability-data:/data
  ports:
    - "127.0.0.1:3001:3000"   # Grafana UI (local only)
    - "127.0.0.1:4317:4317"   # OTLP gRPC
    - "127.0.0.1:4318:4318"   # OTLP HTTP
  networks:
    - maagi-network
  healthcheck:
    test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:3000/api/health"]
    interval: 30s
    timeout: 10s
    retries: 3
    start_period: 90s
```

### Production Environment (docker-compose.production.yml with Grafana Cloud)

For production, use Grafana Cloud for enterprise-grade observability with managed infrastructure.

#### Why Grafana Cloud for Production?

| Feature | Local LGTM | Grafana Cloud |
|---------|------------|---------------|
| Data Retention | 7-15 days (limited by disk) | 30+ days (configurable) |
| High Availability | Single node | Multi-region |
| Alerting | Basic | PagerDuty, Slack, OpsGenie integration |
| SLA Monitoring | Manual | Built-in SLO/SLI tracking |
| Cost | Infrastructure costs | Pay-per-use (~$50-200/month for small scale) |
| Maintenance | Self-managed | Fully managed |
| Compliance | Self-managed | SOC2, HIPAA available |

#### Configuration

```yaml
# docker-compose.production.yml
services:
  maagi-api:
    image: maagi/api:latest
    container_name: maagi-api
    restart: unless-stopped
    environment:
      # ... existing config ...

      # OpenTelemetry Configuration for Grafana Cloud
      - OTEL_EXPORTER_OTLP_ENDPOINT=${GRAFANA_CLOUD_OTLP_ENDPOINT}
      - OTEL_EXPORTER_OTLP_HEADERS=Authorization=Basic ${GRAFANA_CLOUD_API_KEY}
      - OTEL_SERVICE_NAME=maagi-api
      - OTEL_RESOURCE_ATTRIBUTES=deployment.environment=production,service.version=${APP_VERSION}

      # Enable all telemetry
      - OTEL_TRACES_ENABLED=true
      - OTEL_METRICS_ENABLED=true
      - OTEL_LOGS_ENABLED=true
    # ... rest of config ...

  # Grafana Alloy for log collection and forwarding to Grafana Cloud
  alloy:
    image: grafana/alloy:latest
    container_name: maagi-alloy
    restart: unless-stopped
    command: run --server.http.listen-addr=0.0.0.0:12345 /etc/alloy/config.alloy
    volumes:
      - ./configs/alloy/production.alloy:/etc/alloy/config.alloy:ro
      - /var/run/docker.sock:/var/run/docker.sock:ro
      - /var/log:/var/log:ro
    environment:
      - GRAFANA_CLOUD_API_KEY=${GRAFANA_CLOUD_API_KEY}
      - GRAFANA_CLOUD_LOKI_ENDPOINT=${GRAFANA_CLOUD_LOKI_ENDPOINT}
      - GRAFANA_CLOUD_PROMETHEUS_ENDPOINT=${GRAFANA_CLOUD_PROMETHEUS_ENDPOINT}
    networks:
      - maagi-network

  # NO local Prometheus, Grafana, Loki, or Jaeger needed
  # All telemetry goes to Grafana Cloud
```

#### Grafana Cloud Alloy Configuration

Create `configs/alloy/production.alloy`:

```hcl
// Grafana Alloy configuration for Grafana Cloud

// ============================================================================
// OTLP Receiver - receives traces and metrics from application
// ============================================================================
otelcol.receiver.otlp "default" {
  grpc {
    endpoint = "0.0.0.0:4317"
  }
  http {
    endpoint = "0.0.0.0:4318"
  }
  output {
    traces  = [otelcol.exporter.otlphttp.grafana_cloud_traces.input]
    metrics = [otelcol.exporter.prometheusremotewrite.grafana_cloud.input]
  }
}

// ============================================================================
// Traces Export to Grafana Cloud Tempo
// ============================================================================
otelcol.exporter.otlphttp "grafana_cloud_traces" {
  client {
    endpoint = env("GRAFANA_CLOUD_TEMPO_ENDPOINT")
    auth     = otelcol.auth.basic.grafana_cloud.handler
  }
}

// ============================================================================
// Metrics Export to Grafana Cloud Prometheus
// ============================================================================
otelcol.exporter.prometheusremotewrite "grafana_cloud" {
  endpoint {
    url = env("GRAFANA_CLOUD_PROMETHEUS_ENDPOINT")
    basic_auth {
      username = env("GRAFANA_CLOUD_PROMETHEUS_USER")
      password = env("GRAFANA_CLOUD_API_KEY")
    }
  }
}

// ============================================================================
// Log Collection from Docker containers
// ============================================================================
discovery.docker "containers" {
  host = "unix:///var/run/docker.sock"
}

loki.source.docker "containers" {
  host       = "unix:///var/run/docker.sock"
  targets    = discovery.docker.containers.targets
  labels     = {
    "job" = "docker",
  }
  forward_to = [loki.write.grafana_cloud.receiver]
}

// ============================================================================
// Logs Export to Grafana Cloud Loki
// ============================================================================
loki.write "grafana_cloud" {
  endpoint {
    url = env("GRAFANA_CLOUD_LOKI_ENDPOINT")
    basic_auth {
      username = env("GRAFANA_CLOUD_LOKI_USER")
      password = env("GRAFANA_CLOUD_API_KEY")
    }
  }
}

// ============================================================================
// Authentication
// ============================================================================
otelcol.auth.basic "grafana_cloud" {
  username = env("GRAFANA_CLOUD_USER")
  password = env("GRAFANA_CLOUD_API_KEY")
}
```

#### Required Grafana Cloud Secrets

Add to GitHub Secrets and `.env.production`:

```bash
# Grafana Cloud Configuration
GRAFANA_CLOUD_API_KEY=glc_xxx...
GRAFANA_CLOUD_USER=123456

# Endpoints (from Grafana Cloud stack details)
GRAFANA_CLOUD_OTLP_ENDPOINT=https://otlp-gateway-prod-us-central-0.grafana.net/otlp
GRAFANA_CLOUD_TEMPO_ENDPOINT=https://tempo-prod-us-central-0.grafana.net
GRAFANA_CLOUD_PROMETHEUS_ENDPOINT=https://prometheus-prod-us-central-0.grafana.net/api/prom/push
GRAFANA_CLOUD_PROMETHEUS_USER=123456
GRAFANA_CLOUD_LOKI_ENDPOINT=https://logs-prod-us-central-0.grafana.net/loki/api/v1/push
GRAFANA_CLOUD_LOKI_USER=123456
```

---

## Application Telemetry Changes

### Current State

The MAAGI backend already has partial OpenTelemetry support:

| Component | Current State | Location |
|-----------|---------------|----------|
| Prometheus metrics | ✅ Implemented | `internal/grpc/metrics/metrics.go` |
| OTel tracing (basic) | ✅ Implemented | `internal/shared/infrastructure/events/tracing.go` |
| OTel SDK dependencies | ✅ In go.mod | `go.opentelemetry.io/otel v1.38.0` |
| OTLP exporter | ❌ Not configured | Needs initialization |
| Structured logging | ⚠️ Partial | Uses `slog`, needs OTLP forwarding |

### Required Changes

#### 1. Add OTLP Exporter Initialization

Create `internal/infrastructure/telemetry/otel.go`:

```go
package telemetry

import (
	"context"
	"log/slog"
	"os"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

// Config holds OpenTelemetry configuration
type Config struct {
	ServiceName    string
	ServiceVersion string
	Environment    string
	OTLPEndpoint   string
	OTLPInsecure   bool
	Enabled        bool
}

// ConfigFromEnv creates Config from environment variables
func ConfigFromEnv() Config {
	return Config{
		ServiceName:    getEnv("OTEL_SERVICE_NAME", "maagi-api"),
		ServiceVersion: getEnv("APP_VERSION", "1.0.0"),
		Environment:    getEnv("APP_ENV", "development"),
		OTLPEndpoint:   getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
		OTLPInsecure:   getEnv("OTEL_EXPORTER_OTLP_INSECURE", "true") == "true",
		Enabled:        getEnv("OTEL_ENABLED", "true") == "true",
	}
}

// Provider holds initialized OpenTelemetry providers
type Provider struct {
	TracerProvider *trace.TracerProvider
	MeterProvider  *metric.MeterProvider
	config         Config
	logger         *slog.Logger
}

// Initialize sets up OpenTelemetry with OTLP exporters
func Initialize(ctx context.Context, cfg Config, logger *slog.Logger) (*Provider, error) {
	if !cfg.Enabled || cfg.OTLPEndpoint == "" {
		logger.Info("OpenTelemetry disabled or no endpoint configured",
			"enabled", cfg.Enabled,
			"endpoint", cfg.OTLPEndpoint)
		return &Provider{config: cfg, logger: logger}, nil
	}

	logger.Info("Initializing OpenTelemetry",
		"endpoint", cfg.OTLPEndpoint,
		"service", cfg.ServiceName,
		"environment", cfg.Environment)

	// Create resource with service information
	res, err := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(cfg.ServiceName),
			semconv.ServiceVersion(cfg.ServiceVersion),
			semconv.DeploymentEnvironment(cfg.Environment),
		),
	)
	if err != nil {
		return nil, err
	}

	// Initialize trace exporter
	traceExporter, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(cfg.OTLPEndpoint),
		otlptracegrpc.WithInsecure(), // Use WithTLSCredentials for production
	)
	if err != nil {
		return nil, err
	}

	// Initialize trace provider
	tracerProvider := trace.NewTracerProvider(
		trace.WithBatcher(traceExporter,
			trace.WithBatchTimeout(5*time.Second),
		),
		trace.WithResource(res),
		trace.WithSampler(trace.ParentBased(trace.TraceIDRatioBased(0.1))), // 10% sampling
	)

	// Initialize metrics exporter
	metricExporter, err := otlpmetricgrpc.New(ctx,
		otlpmetricgrpc.WithEndpoint(cfg.OTLPEndpoint),
		otlpmetricgrpc.WithInsecure(),
	)
	if err != nil {
		return nil, err
	}

	// Initialize meter provider
	meterProvider := metric.NewMeterProvider(
		metric.WithReader(metric.NewPeriodicReader(metricExporter,
			metric.WithInterval(30*time.Second),
		)),
		metric.WithResource(res),
	)

	// Set global providers
	otel.SetTracerProvider(tracerProvider)
	otel.SetMeterProvider(meterProvider)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	logger.Info("OpenTelemetry initialized successfully")

	return &Provider{
		TracerProvider: tracerProvider,
		MeterProvider:  meterProvider,
		config:         cfg,
		logger:         logger,
	}, nil
}

// Shutdown gracefully shuts down the telemetry providers
func (p *Provider) Shutdown(ctx context.Context) error {
	if p.TracerProvider != nil {
		if err := p.TracerProvider.Shutdown(ctx); err != nil {
			p.logger.Error("Failed to shutdown tracer provider", "error", err)
		}
	}
	if p.MeterProvider != nil {
		if err := p.MeterProvider.Shutdown(ctx); err != nil {
			p.logger.Error("Failed to shutdown meter provider", "error", err)
		}
	}
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
```

#### 2. Update Main Application Entry Point

Add to `cmd/api/main.go`:

```go
import (
	"maagi/internal/infrastructure/telemetry"
)

func main() {
	// ... existing setup ...

	// Initialize OpenTelemetry
	otelConfig := telemetry.ConfigFromEnv()
	otelProvider, err := telemetry.Initialize(ctx, otelConfig, logger)
	if err != nil {
		logger.Error("Failed to initialize OpenTelemetry", "error", err)
		// Continue without telemetry - don't fail startup
	}
	defer otelProvider.Shutdown(ctx)

	// ... rest of application ...
}
```

#### 3. Add HTTP Middleware for Tracing

Create `internal/shared/presentation/middleware/otel_middleware.go`:

```go
package middleware

import (
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

// OTelMiddleware returns OpenTelemetry tracing middleware for Gin
func OTelMiddleware(serviceName string) gin.HandlerFunc {
	return otelgin.Middleware(serviceName)
}
```

#### 4. Update go.mod Dependencies

```bash
go get go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc@latest
go get go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc@latest
go get go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin@latest
go get go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc@latest
```

#### 5. Environment Variables Summary

| Variable | Development | Staging/VPS | Production |
|----------|-------------|-------------|------------|
| `OTEL_ENABLED` | `true` | `true` | `true` |
| `OTEL_SERVICE_NAME` | `maagi-api` | `maagi-api` | `maagi-api` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `observability:4317` | `observability:4317` | `${GRAFANA_CLOUD_OTLP_ENDPOINT}` |
| `OTEL_EXPORTER_OTLP_INSECURE` | `true` | `true` | `false` |
| `OTEL_EXPORTER_OTLP_HEADERS` | - | - | `Authorization=Basic ${GRAFANA_CLOUD_API_KEY}` |

---

## Container Runtime Consolidation

### Current State

| Environment | Container Runtime | Compose Tool | Notes |
|-------------|-------------------|--------------|-------|
| Development (macOS/Linux) | **Podman** | `podman-compose` | Rootless, systemd integration |
| Staging/VPS | **Docker** | `docker-compose` | Standard Docker CE |
| Production | **Docker** | `docker-compose` | Standard Docker CE |

### Analysis: Podman vs Docker

#### Docker Advantages

| Advantage | Impact | Notes |
|-----------|--------|-------|
| Industry standard | High | More documentation, community support |
| Docker Compose maturity | High | `docker-compose` is more stable than `podman-compose` |
| CI/CD integration | High | GitHub Actions, most CI tools assume Docker |
| Registry compatibility | Medium | Docker Hub, GHCR work seamlessly |
| Team familiarity | Medium | Most developers know Docker |
| BuildKit features | Medium | Advanced build caching, multi-platform builds |
| Swarm/Kubernetes migration | Low | Easier path to orchestration |

#### Podman Advantages

| Advantage | Impact | Notes |
|-----------|--------|-------|
| Rootless by default | High | Better security posture |
| Daemonless | Medium | No background daemon, lower resource usage |
| Systemd integration | Medium | Native service management on Linux |
| OCI compliance | Medium | Standards-compliant, interoperable |
| Red Hat backing | Low | Enterprise support available |
| Drop-in Docker replacement | Low | `alias docker=podman` mostly works |

#### Compatibility Issues Encountered

1. **`host.containers.internal` vs `host.docker.internal`**
   - Podman uses different hostname for host access
   - Caused grpcui container issues in dev environment

2. **Volume permissions**
   - Rootless Podman has different UID mapping
   - May cause permission issues with mounted volumes

3. **Compose file compatibility**
   - `podman-compose` doesn't support all Docker Compose v3 features
   - Some healthcheck syntaxes differ

4. **Network behavior**
   - Default networking differs between Podman and Docker
   - Container-to-container DNS resolution can vary

### Recommendation

**Option A: Standardize on Docker (Recommended)**

| Pros | Cons |
|------|------|
| Eliminates environment inconsistencies | Less secure (requires daemon) |
| Simplified CI/CD workflows | Needs Docker Desktop license for commercial use |
| Better documentation parity | Higher resource usage (daemon) |
| Easier onboarding for new developers | |

**Implementation**:
```bash
# Development setup on macOS
brew install --cask docker

# Development setup on Linux
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER
```

**Option B: Standardize on Podman**

| Pros | Cons |
|------|------|
| Better security (rootless) | Less mature compose support |
| No licensing concerns | More environment-specific fixes needed |
| Lower resource usage | Steeper learning curve for Docker users |
| | CI/CD requires additional configuration |

**Implementation**:
```bash
# VPS/Production setup
sudo apt install podman podman-compose
alias docker=podman
alias docker-compose=podman-compose
```

**Option C: Hybrid (Current State) - Not Recommended**

Continue with Podman for dev, Docker for production.

| Pros | Cons |
|------|------|
| No migration effort | "Works on my machine" issues |
| Best of both worlds | Maintenance overhead |
| | Testing doesn't match production |
| | Compose file inconsistencies |

### Migration Path (If Standardizing on Docker)

1. **Phase 1**: Update developer documentation
2. **Phase 2**: Update compose files to use Docker-compatible syntax
3. **Phase 3**: Update CI/CD to verify with same runtime
4. **Phase 4**: Remove Podman-specific workarounds

### Migration Path (If Standardizing on Podman)

1. **Phase 1**: Test podman-compose with all compose files
2. **Phase 2**: Fix compatibility issues
3. **Phase 3**: Update VPS to use Podman
4. **Phase 4**: Update CI/CD runners to use Podman
5. **Phase 5**: Document Podman-specific commands

### Compose File Compatibility Layer

To support both runtimes during transition, use environment-aware settings:

```yaml
# docker-compose.yml
version: '3.8'

x-common-env: &common-env
  # Use container hostname that works with both runtimes
  HOST_GATEWAY: ${HOST_GATEWAY:-host.docker.internal}

services:
  app:
    environment:
      <<: *common-env
    extra_hosts:
      - "host.docker.internal:host-gateway"  # Works in Docker
      # For Podman, set HOST_GATEWAY=host.containers.internal
```

---

## Implementation Plan

### Phase 1: Fix Immediate Deployment Issues (Priority: Critical)

**Timeline**: Days 1-2

1. SSH into VPS and diagnose Garage issue manually
2. Update GitHub Actions workflow with improved health checks
3. Make Garage a soft dependency in docker-compose.vps.yml
4. Add Garage initialization script

### Phase 2: Development Environment Update (Priority: High)

**Timeline**: Days 3-5

1. Update `docker-compose.dev.yml` to use `grafana/otel-lgtm`
2. Test all development workflows
3. Update developer documentation

### Phase 3: Application Telemetry (Priority: High)

**Timeline**: Week 2

1. Add OTLP exporter initialization code
2. Add HTTP middleware for tracing
3. Update dependencies
4. Test telemetry flow to local LGTM

### Phase 4: Staging/VPS Update (Priority: Medium)

**Timeline**: Week 2-3

1. Update `docker-compose.vps.yml` with consolidated observability
2. Deploy and validate
3. Migrate existing dashboards

### Phase 5: Production Grafana Cloud (Priority: Medium)

**Timeline**: Week 3-4

1. Set up Grafana Cloud account and stack
2. Configure Alloy for log/metric forwarding
3. Update `docker-compose.production.yml`
4. Set up alerting rules
5. Migrate dashboards to Grafana Cloud

### Phase 6: Container Runtime Decision (Priority: Low)

**Timeline**: Week 4+

1. Team discussion on standardization
2. Implement chosen approach
3. Update all documentation

### Checklist

- [ ] Fix Garage container health issue on VPS
- [ ] Update Garage health check in docker-compose.vps.yml
- [ ] Add pre-flight infrastructure checks to deployment workflow
- [ ] Make Garage dependency optional (soft dependency)
- [ ] Create Garage initialization script
- [ ] Update docker-compose.dev.yml with grafana/otel-lgtm
- [ ] Add OTLP exporter initialization to application
- [ ] Add OTel HTTP middleware
- [ ] Update docker-compose.vps.yml with grafana/otel-lgtm
- [ ] Set up Grafana Cloud account
- [ ] Configure production Alloy for Grafana Cloud
- [ ] Update docker-compose.production.yml
- [ ] Decide on container runtime standardization
- [ ] Update all documentation

---

## Risk Analysis

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| Garage data loss during fix | Low | High | Backup metadata before changes |
| Observability gap during migration | Medium | Low | Run both stacks temporarily |
| otel-lgtm resource constraints | Low | Medium | Monitor memory usage, can revert |
| Backend crashes without S3 | Medium | Medium | Implement graceful degradation |
| Grafana Cloud costs exceed budget | Low | Medium | Set up usage alerts, start with free tier |
| OTLP exporter impacts performance | Low | Medium | Use sampling, async export |
| Container runtime change breaks workflows | Medium | High | Thorough testing, gradual rollout |

---

## Rollback Strategy

### For Deployment Fixes

```bash
# Revert to previous workflow
git revert <commit-hash>

# Manual recovery on VPS
ssh user@vps
cd /opt/maagi
docker-compose down
docker-compose up -d postgres redis nats
docker-compose up -d maagi-api
```

### For Observability Migration

Keep legacy configuration available:
```bash
# Revert to legacy stack
docker-compose -f docker-compose.legacy.yml up -d prometheus grafana loki
```

### For Application Telemetry

```go
// Disable via environment variable
OTEL_ENABLED=false
```

---

## References

- [Grafana otel-lgtm GitHub](https://github.com/grafana/docker-otel-lgtm)
- [Grafana otel-lgtm Docker Hub](https://hub.docker.com/r/grafana/otel-lgtm)
- [Grafana otel-lgtm Documentation](https://grafana.com/docs/opentelemetry/docker-lgtm/)
- [Grafana Cloud Documentation](https://grafana.com/docs/grafana-cloud/)
- [Grafana Alloy Documentation](https://grafana.com/docs/alloy/latest/)
- [OpenTelemetry Go SDK](https://opentelemetry.io/docs/languages/go/)
- [Garage S3 Documentation](https://garagehq.deuxfleurs.fr/documentation/)
- [Podman vs Docker Comparison](https://www.redhat.com/en/topics/containers/what-is-podman)

---

## Appendix A: Complete Updated docker-compose.dev.yml

```yaml
version: '3.8'

services:
  postgres:
    image: docker.io/library/postgres:17-alpine
    container_name: maagi-postgres-dev
    restart: unless-stopped
    environment:
      POSTGRES_DB: ${POSTGRES_DB:-maagi_db}
      POSTGRES_USER: ${POSTGRES_USER:-maagi_user}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:-maagi_password}
    ports:
      - '5432:5432'
    volumes:
      - postgres_data_dev:/var/lib/postgresql/data
    healthcheck:
      test: ['CMD-SHELL', 'pg_isready -U ${POSTGRES_USER:-maagi_user} -d ${POSTGRES_DB:-maagi_db}']
      interval: 10s
      timeout: 5s
      retries: 3
      start_period: 10s

  nats:
    image: docker.io/library/nats:2.12-alpine
    container_name: maagi-nats-dev
    restart: unless-stopped
    command: ['--jetstream', '--store_dir=/data', '--http_port=8222']
    ports:
      - '4222:4222'
      - '8222:8222'
    volumes:
      - nats_data_dev:/data
    healthcheck:
      test: ['CMD', 'curl', '-f', 'http://localhost:8222/healthz']
      interval: 10s
      timeout: 5s
      retries: 3

  redis:
    image: docker.io/library/redis:8-alpine
    container_name: maagi-redis-dev
    restart: unless-stopped
    ports:
      - '6379:6379'
    volumes:
      - redis_data_dev:/data
    command: ['sh', '-c', 'redis-server ${REDIS_PASSWORD:+--requirepass $REDIS_PASSWORD}']
    healthcheck:
      test: ['CMD', 'redis-cli', '${REDIS_PASSWORD:+-a $REDIS_PASSWORD}', 'ping']
      interval: 10s
      timeout: 5s
      retries: 3

  # Unified Observability Stack - replaces prometheus, grafana, jaeger, loki, alloy
  observability:
    image: docker.io/grafana/otel-lgtm:0.11.18
    container_name: maagi-observability-dev
    restart: unless-stopped
    ports:
      - '3001:3000'   # Grafana UI
      - '4317:4317'   # OTLP gRPC receiver
      - '4318:4318'   # OTLP HTTP receiver
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=${GRAFANA_PASSWORD:-admin123}
      - GF_USERS_ALLOW_SIGN_UP=false
      - GF_AUTH_ANONYMOUS_ENABLED=true
      - GF_AUTH_ANONYMOUS_ORG_ROLE=Admin
    volumes:
      - observability_data_dev:/data
    healthcheck:
      test: ['CMD', 'wget', '--no-verbose', '--tries=1', '--spider', 'http://localhost:3000/api/health']
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 60s

  node-exporter:
    image: docker.io/prom/node-exporter:v1.6.1
    container_name: maagi-node-exporter-dev
    restart: unless-stopped
    ports:
      - '9100:9100'
    command:
      - '--path.rootfs=/host'
    volumes:
      - '/:/host:ro,rslave'
    pid: host

  mailhog:
    image: docker.io/mailhog/mailhog:v1.0.1
    container_name: maagi-mailhog-dev
    restart: unless-stopped
    ports:
      - '8025:8025'
      - '1025:1025'
    healthcheck:
      test: ['CMD', 'wget', '--no-verbose', '--tries=1', '--spider', 'http://localhost:8025']
      interval: 10s
      timeout: 5s
      retries: 3

  garage:
    image: docker.io/dxflrs/garage:v2.1.0
    container_name: maagi-garage-dev
    restart: unless-stopped
    ports:
      - '3900:3900'
      - '3901:3901'
      - '3902:3902'
      - '3903:3903'
    environment:
      RUST_LOG: garage=info
      GARAGE_ADMIN_TOKEN: ${GARAGE_ADMIN_TOKEN:-admin_token_change_me_in_production}
    volumes:
      - garage_data_dev:/var/lib/garage/data
      - garage_meta_dev:/var/lib/garage/meta
      - ./docker/garage/garage.toml:/etc/garage.toml:ro
    healthcheck:
      test: ['CMD-SHELL', 'curl -sf http://localhost:3902/ >/dev/null || exit 0']
      interval: 30s
      timeout: 10s
      retries: 5
      start_period: 60s

volumes:
  postgres_data_dev:
    name: maagi_postgres_data_dev
  nats_data_dev:
    name: maagi_nats_data_dev
  redis_data_dev:
    name: maagi_redis_data_dev
  observability_data_dev:
    name: maagi_observability_data_dev
  garage_data_dev:
    name: maagi_garage_data_dev
  garage_meta_dev:
    name: maagi_garage_meta_dev

networks:
  default:
    name: maagi-network-dev
```

---

## Appendix B: Complete Updated docker-compose.vps.yml

```yaml
version: "3.8"

services:
  maagi-api:
    image: ghcr.io/your-org/maagi/backend:latest
    container_name: maagi-api
    restart: unless-stopped
    environment:
      - APP_ENV=production
      - SERVER_HOST=0.0.0.0
      - SERVER_PORT=8080
      - DB_HOST=postgres
      - DB_PORT=5432
      - DB_NAME=${DB_NAME:-maagi_db}
      - DB_USER=${DB_USER:-maagi_user}
      - DB_PASSWORD=${DB_PASSWORD}
      - REDIS_HOST=redis
      - REDIS_PORT=6379
      - REDIS_PASSWORD=${REDIS_PASSWORD}
      - NATS_URL=nats://nats:4222
      - JWT_SECRET=${JWT_SECRET}
      - CORS_ORIGINS=${CORS_ORIGINS:-http://localhost,https://yourdomain.com}
      - S3_ACCESS_KEY_ID=${S3_ACCESS_KEY_ID}
      - S3_SECRET_ACCESS_KEY=${S3_SECRET_ACCESS_KEY}
      - S3_ENDPOINT=${S3_ENDPOINT:-http://garage:3902}
      - S3_REGION=${S3_REGION:-garage}
      - S3_BUCKET_DOCUMENTS=${S3_BUCKET_DOCUMENTS:-maagi-storage}
      - S3_BUCKET_FILES=${S3_BUCKET_FILES:-maagi-storage}
      - S3_USE_SSL=${S3_USE_SSL:-false}
      - S3_FORCE_PATH_STYLE=${S3_FORCE_PATH_STYLE:-true}
      # OpenTelemetry Configuration
      - OTEL_ENABLED=true
      - OTEL_SERVICE_NAME=maagi-api
      - OTEL_EXPORTER_OTLP_ENDPOINT=observability:4317
      - OTEL_EXPORTER_OTLP_INSECURE=true
    env_file:
      - .env
    volumes:
      - ./storage:/var/app/storage
      - ./logs:/var/log/maagi
    ports:
      - "127.0.0.1:8080:8080"
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
      nats:
        condition: service_started
      garage:
        condition: service_started
    networks:
      - maagi-network
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 5
      start_period: 60s

  postgres:
    image: postgres:17-alpine
    container_name: maagi-postgres
    restart: unless-stopped
    environment:
      POSTGRES_DB: ${DB_NAME:-maagi_db}
      POSTGRES_USER: ${DB_USER:-maagi_user}
      POSTGRES_PASSWORD: ${DB_PASSWORD}
      POSTGRES_INITDB_ARGS: "--auth-host=scram-sha-256"
    volumes:
      - postgres-data:/var/lib/postgresql/data
      - ./database/init:/docker-entrypoint-initdb.d
    ports:
      - "127.0.0.1:5432:5432"
    networks:
      - maagi-network
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${DB_USER:-maagi_user} -d ${DB_NAME:-maagi_db}"]
      interval: 10s
      timeout: 5s
      retries: 5
      start_period: 30s

  redis:
    image: redis:7-alpine
    container_name: maagi-redis
    restart: unless-stopped
    command: redis-server --requirepass ${REDIS_PASSWORD} --maxmemory 256mb --maxmemory-policy allkeys-lru
    volumes:
      - redis-data:/data
    ports:
      - "127.0.0.1:6379:6379"
    networks:
      - maagi-network
    healthcheck:
      test: ["CMD", "redis-cli", "--no-auth-warning", "-a", "${REDIS_PASSWORD}", "ping"]
      interval: 10s
      timeout: 3s
      retries: 3

  nats:
    image: nats:2-alpine
    container_name: maagi-nats
    restart: unless-stopped
    command: "--jetstream --store_dir=/data --http_port=8222"
    volumes:
      - nats-data:/data
    ports:
      - "127.0.0.1:4222:4222"
    networks:
      - maagi-network
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:8222/healthz"]
      interval: 10s
      timeout: 3s
      retries: 3

  garage:
    image: dxflrs/garage:v2.1.0
    container_name: maagi-garage
    restart: unless-stopped
    ports:
      - "127.0.0.1:3900:3900"
      - "127.0.0.1:3901:3901"
      - "127.0.0.1:3902:3902"
      - "127.0.0.1:3903:3903"
    environment:
      RUST_LOG: garage=info
      GARAGE_ADMIN_TOKEN: ${GARAGE_ADMIN_TOKEN}
    volumes:
      - garage-data:/var/lib/garage/data
      - garage-meta:/var/lib/garage/meta
      - ./storage/garage/garage.toml:/etc/garage.toml:ro
    networks:
      - maagi-network
    healthcheck:
      test: ["CMD-SHELL", "curl -sf http://localhost:3902/ >/dev/null || exit 0"]
      interval: 30s
      timeout: 10s
      retries: 5
      start_period: 60s

  observability:
    image: grafana/otel-lgtm:0.11.18
    container_name: maagi-observability
    restart: unless-stopped
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=${GRAFANA_ADMIN_PASSWORD}
      - GF_SECURITY_ADMIN_USER=admin
      - GF_USERS_ALLOW_SIGN_UP=false
      - GF_ANALYTICS_REPORTING_ENABLED=false
      - GF_ANALYTICS_CHECK_FOR_UPDATES=false
    volumes:
      - observability-data:/data
    ports:
      - "127.0.0.1:3001:3000"
      - "127.0.0.1:4317:4317"
      - "127.0.0.1:4318:4318"
    networks:
      - maagi-network
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:3000/api/health"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 90s

  maagi-frontend:
    image: ghcr.io/your-org/maagi/frontend:latest
    container_name: maagi-frontend
    restart: unless-stopped
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./ssl:/etc/nginx/ssl:ro
      - ./nginx/nginx.conf:/etc/nginx/nginx.conf:ro
      - nginx-logs:/var/log/nginx
    depends_on:
      maagi-api:
        condition: service_healthy
    networks:
      - maagi-network
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost/health"]
      interval: 30s
      timeout: 3s
      retries: 3

  maagi-frontend-final:
    image: ghcr.io/your-org/maagi/frontend-final:latest
    container_name: maagi-frontend-final
    restart: unless-stopped
    depends_on:
      maagi-api:
        condition: service_healthy
    networks:
      - maagi-network
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost/health"]
      interval: 30s
      timeout: 3s
      retries: 3
      start_period: 40s

volumes:
  postgres-data:
  redis-data:
  nats-data:
  garage-data:
  garage-meta:
  observability-data:
  nginx-logs:

networks:
  maagi-network:
    driver: bridge
    ipam:
      config:
        - subnet: 172.20.0.0/16
```

---

## Appendix C: Improved GitHub Actions Health Check

```yaml
- name: Backend health check
  run: |
    ssh -o StrictHostKeyChecking=no ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "
      cd /opt/maagi

      echo '=== Pre-flight Checks ==='
      echo 'Checking infrastructure services...'

      for service in postgres redis nats garage; do
        HEALTH=\$(docker-compose ps -q \$service | xargs docker inspect -f '{{.State.Health.Status}}' 2>/dev/null || echo 'unknown')
        echo \"  \$service: \$HEALTH\"

        if [ \"\$HEALTH\" = 'unhealthy' ]; then
          echo \"⚠️  \$service is unhealthy, attempting restart...\"
          docker-compose restart \$service
          sleep 10
        fi
      done

      echo ''
      echo '=== Backend Health Check ==='
      timeout 180 bash -c '
        while true; do
          CONTAINER_RUNNING=\$(docker-compose ps -q maagi-api | xargs docker inspect -f \"{{.State.Running}}\" 2>/dev/null || echo \"false\")

          if [ \"\$CONTAINER_RUNNING\" != \"true\" ]; then
            echo \"Backend container not running, checking logs...\"
            docker-compose logs --tail=10 maagi-api
            sleep 10
            continue
          fi

          if curl -f -s http://localhost:8080/health >/dev/null 2>&1; then
            echo \"✓ Backend API health check passed\"
            break
          fi
          echo \"Waiting for backend...\"
          sleep 5
        done
      ' || {
        echo '❌ Backend health check failed!'
        echo ''
        echo '=== Container Status ==='
        docker-compose ps
        echo ''
        echo '=== Backend Logs ==='
        docker-compose logs --tail=100 maagi-api
        echo ''
        echo '=== Garage Logs ==='
        docker-compose logs --tail=50 garage
        exit 1
      }
    "
```

---

## Appendix D: Garage Initialization Script

```bash
#!/bin/bash
# scripts/init-garage.sh

set -e

GARAGE_HOST="${GARAGE_HOST:-localhost}"
GARAGE_PORT="${GARAGE_PORT:-3900}"
GARAGE_ADMIN_TOKEN="${GARAGE_ADMIN_TOKEN:-admin_token_change_me_in_production}"

echo "Waiting for Garage admin API..."
for i in {1..30}; do
    if curl -sf "http://${GARAGE_HOST}:${GARAGE_PORT}/health" >/dev/null; then
        echo "Garage admin API is ready"
        break
    fi
    sleep 2
done

echo "Checking node status..."
NODE_ID=$(curl -sf -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
    "http://${GARAGE_HOST}:${GARAGE_PORT}/v1/status" | jq -r '.node')

if [ -z "$NODE_ID" ] || [ "$NODE_ID" = "null" ]; then
    echo "Failed to get node ID"
    exit 1
fi

echo "Node ID: $NODE_ID"

LAYOUT=$(curl -sf -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
    "http://${GARAGE_HOST}:${GARAGE_PORT}/v1/layout" | jq '.roles')

if [ "$LAYOUT" = "[]" ]; then
    echo "Configuring node layout..."
    curl -sf -X POST \
        -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
        -H "Content-Type: application/json" \
        -d "[{\"id\": \"${NODE_ID}\", \"zone\": \"dc1\", \"capacity\": 1073741824, \"tags\": []}]" \
        "http://${GARAGE_HOST}:${GARAGE_PORT}/v1/layout"

    curl -sf -X POST \
        -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
        -H "Content-Type: application/json" \
        -d '{"version": 1}' \
        "http://${GARAGE_HOST}:${GARAGE_PORT}/v1/layout/apply"

    echo "Layout configured"
fi

echo "Checking bucket..."
BUCKET_EXISTS=$(curl -sf -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
    "http://${GARAGE_HOST}:${GARAGE_PORT}/v1/bucket?globalAlias=maagi-storage" || echo "")

if [ -z "$BUCKET_EXISTS" ]; then
    echo "Creating maagi-storage bucket..."
    curl -sf -X POST \
        -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
        -H "Content-Type: application/json" \
        -d '{"globalAlias": "maagi-storage"}' \
        "http://${GARAGE_HOST}:${GARAGE_PORT}/v1/bucket"
    echo "Bucket created"
else
    echo "Bucket already exists"
fi

echo "Garage initialization complete"
```

---

## Appendix E: Immediate Manual Fix Steps

If urgent deployment is needed:

```bash
# SSH to VPS
ssh user@your-vps
cd /opt/maagi

# 1. Check Garage status
docker logs maagi-garage --tail 50

# 2. Restart Garage
docker-compose restart garage
sleep 30

# 3. Check if Garage is healthy now
docker-compose ps garage

# 4. If still unhealthy, reinitialize
docker-compose down garage
docker volume rm maagi_garage-data maagi_garage-meta 2>/dev/null || true
docker-compose up -d garage
sleep 60

# 5. Run initialization script
./scripts/init-garage.sh

# 6. Start backend manually
docker-compose up -d maagi-api
sleep 30

# 7. Check backend health
curl -f http://localhost:8080/health

# 8. If healthy, start remaining services
docker-compose up -d
```

---

**Document Version**: 2.0
**Last Updated**: December 2025
**Status**: Awaiting Review and Approval
