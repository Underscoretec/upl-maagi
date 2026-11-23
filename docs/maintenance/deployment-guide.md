# Maintenance Module Deployment Guide

## Overview

This guide covers the deployment of the Maintenance Module across different environments, from development to production, including containerization, orchestration, and monitoring.

## Prerequisites

- Docker 20.10+
- Kubernetes 1.25+ (for K8s deployment)
- PostgreSQL 15+
- Redis 7+ (for caching and sessions)
- Go 1.25+ (for local development)

## Environment Configurations

### Development Environment

#### Local Development Setup

```bash
# Clone repository
git clone https://github.com/yourusername/maagi.git
cd maagi

# Install dependencies
go mod download

# Set up environment variables
cp .env.example .env.development
```

#### Environment Variables

```bash
# .env.development
APP_ENV=development
APP_PORT=8080
APP_DEBUG=true

# Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=maagi_maintenance_dev
DB_USER=postgres
DB_PASSWORD=postgres
DB_SSL_MODE=disable
DB_MAX_CONNECTIONS=25
DB_MAX_IDLE_CONNECTIONS=5
DB_CONNECTION_MAX_LIFETIME=5m

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_MAX_RETRIES=3

# JWT
JWT_SECRET=your-development-jwt-secret
JWT_EXPIRY=24h

# External Services
PROPERTY_SERVICE_URL=http://localhost:8081
RENTAL_SERVICE_URL=http://localhost:8082

# File Storage
STORAGE_TYPE=local
STORAGE_PATH=./uploads

# Logging
LOG_LEVEL=debug
LOG_FORMAT=text

# Metrics
METRICS_ENABLED=true
METRICS_PORT=9090

# Tracing
JAEGER_ENDPOINT=http://localhost:14268/api/traces
```

#### Docker Compose for Development

```yaml
# docker-compose.dev.yml
version: '3.8'

services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: maagi_maintenance_dev
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    ports:
      - "5432:5432"
    volumes:
      - postgres_dev_data:/var/lib/postgresql/data
      - ./scripts/init.sql:/docker-entrypoint-initdb.d/init.sql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 30s
      timeout: 10s
      retries: 3

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_dev_data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 30s
      timeout: 10s
      retries: 3

  maintenance-api:
    build:
      context: .
      dockerfile: Dockerfile.dev
    ports:
      - "8080:8080"
      - "9090:9090" # metrics
    environment:
      - APP_ENV=development
      - DB_HOST=postgres
      - REDIS_HOST=redis
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    volumes:
      - .:/app
      - ./uploads:/app/uploads
    command: go run cmd/server/main.go

  jaeger:
    image: jaegertracing/all-in-one:1.46
    ports:
      - "14268:14268"
      - "16686:16686"
    environment:
      - COLLECTOR_OTLP_ENABLED=true

volumes:
  postgres_dev_data:
  redis_dev_data:
```

#### Development Dockerfile

```dockerfile
# Dockerfile.dev
FROM golang:1.25-alpine AS development

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git curl

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Install development tools
RUN go install github.com/cosmtrek/air@latest
RUN go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Expose ports
EXPOSE 8080 9090

# Use air for hot reloading in development
CMD ["air", "-c", ".air.toml"]
```

### Staging Environment

#### Configuration

```bash
# .env.staging
APP_ENV=staging
APP_PORT=8080
APP_DEBUG=false

# Database
DB_HOST=staging-postgres.internal
DB_PORT=5432
DB_NAME=maagi_maintenance_staging
DB_USER=maintenance_user
DB_PASSWORD=${DB_PASSWORD}
DB_SSL_MODE=require
DB_MAX_CONNECTIONS=50
DB_MAX_IDLE_CONNECTIONS=10
DB_CONNECTION_MAX_LIFETIME=10m

# Redis
REDIS_HOST=staging-redis.internal
REDIS_PORT=6379
REDIS_PASSWORD=${REDIS_PASSWORD}
REDIS_DB=0

# JWT
JWT_SECRET=${JWT_SECRET}
JWT_EXPIRY=24h

# External Services
PROPERTY_SERVICE_URL=https://property-staging.maagi.com
RENTAL_SERVICE_URL=https://rental-staging.maagi.com

# File Storage
STORAGE_TYPE=s3
S3_BUCKET=maagi-staging-maintenance-files
S3_REGION=us-west-2
AWS_ACCESS_KEY_ID=${AWS_ACCESS_KEY_ID}
AWS_SECRET_ACCESS_KEY=${AWS_SECRET_ACCESS_KEY}

# Logging
LOG_LEVEL=info
LOG_FORMAT=json

# Monitoring
SENTRY_DSN=${SENTRY_DSN}
METRICS_ENABLED=true
```

### Production Environment

#### Configuration

```bash
# .env.production
APP_ENV=production
APP_PORT=8080
APP_DEBUG=false

# Database - Using connection pooling
DB_HOST=prod-postgres-cluster.internal
DB_PORT=5432
DB_NAME=maagi_maintenance_prod
DB_USER=maintenance_user
DB_PASSWORD=${DB_PASSWORD}
DB_SSL_MODE=require
DB_MAX_CONNECTIONS=100
DB_MAX_IDLE_CONNECTIONS=20
DB_CONNECTION_MAX_LIFETIME=30m

# Redis Cluster
REDIS_CLUSTER_ENDPOINTS=redis-cluster-1.internal:6379,redis-cluster-2.internal:6379,redis-cluster-3.internal:6379
REDIS_PASSWORD=${REDIS_PASSWORD}

# JWT
JWT_SECRET=${JWT_SECRET}
JWT_EXPIRY=24h

# External Services
PROPERTY_SERVICE_URL=https://property.maagi.com
RENTAL_SERVICE_URL=https://rental.maagi.com

# File Storage
STORAGE_TYPE=s3
S3_BUCKET=maagi-prod-maintenance-files
S3_REGION=us-west-2
AWS_ACCESS_KEY_ID=${AWS_ACCESS_KEY_ID}
AWS_SECRET_ACCESS_KEY=${AWS_SECRET_ACCESS_KEY}

# Logging
LOG_LEVEL=warn
LOG_FORMAT=json

# Monitoring
SENTRY_DSN=${SENTRY_DSN}
METRICS_ENABLED=true
JAEGER_ENDPOINT=${JAEGER_ENDPOINT}

# Rate Limiting
RATE_LIMIT_ENABLED=true
RATE_LIMIT_REQUESTS_PER_MINUTE=1000

# Security
CORS_ALLOWED_ORIGINS=https://app.maagi.com,https://admin.maagi.com
TRUSTED_PROXIES=10.0.0.0/8,172.16.0.0/12,192.168.0.0/16
```

## Containerization

### Production Dockerfile

```dockerfile
# Dockerfile
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags '-extldflags "-static"' -o maintenance-api cmd/server/main.go

# Final stage
FROM scratch

# Copy certificates and timezone data
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Copy the binary
COPY --from=builder /app/maintenance-api /maintenance-api

# Copy migration files
COPY --from=builder /app/migrations /migrations

# Copy static files if any
COPY --from=builder /app/static /static

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/maintenance-api", "healthcheck"]

# Run the binary
ENTRYPOINT ["/maintenance-api"]
```

### Multi-stage Build Optimization

```dockerfile
# Dockerfile.optimized
FROM golang:1.25-alpine AS base
WORKDIR /app
RUN apk add --no-cache git ca-certificates tzdata
COPY go.mod go.sum ./
RUN go mod download

FROM base AS development
COPY . .
RUN go install github.com/cosmtrek/air@latest
EXPOSE 8080 9090
CMD ["air", "-c", ".air.toml"]

FROM base AS builder
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo \
    -ldflags '-w -s -extldflags "-static"' \
    -o maintenance-api cmd/server/main.go

FROM scratch AS production
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /app/maintenance-api /maintenance-api
COPY --from=builder /app/migrations /migrations
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/maintenance-api", "healthcheck"]
ENTRYPOINT ["/maintenance-api"]
```

## Kubernetes Deployment

### Namespace and RBAC

```yaml
# k8s/namespace.yml
apiVersion: v1
kind: Namespace
metadata:
  name: maintenance
  labels:
    name: maintenance
    environment: production

---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: maintenance-api
  namespace: maintenance

---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: maintenance-api
rules:
- apiGroups: [""]
  resources: ["pods", "services", "endpoints"]
  verbs: ["get", "list", "watch"]

---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: maintenance-api
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: maintenance-api
subjects:
- kind: ServiceAccount
  name: maintenance-api
  namespace: maintenance
```

### ConfigMap and Secrets

```yaml
# k8s/configmap.yml
apiVersion: v1
kind: ConfigMap
metadata:
  name: maintenance-config
  namespace: maintenance
data:
  APP_ENV: "production"
  APP_PORT: "8080"
  APP_DEBUG: "false"
  LOG_LEVEL: "info"
  LOG_FORMAT: "json"
  METRICS_ENABLED: "true"
  RATE_LIMIT_ENABLED: "true"
  RATE_LIMIT_REQUESTS_PER_MINUTE: "1000"
  DB_HOST: "postgres-service.database.svc.cluster.local"
  DB_PORT: "5432"
  DB_NAME: "maagi_maintenance_prod"
  DB_SSL_MODE: "require"
  DB_MAX_CONNECTIONS: "100"
  DB_MAX_IDLE_CONNECTIONS: "20"
  DB_CONNECTION_MAX_LIFETIME: "30m"
  REDIS_HOST: "redis-service.cache.svc.cluster.local"
  REDIS_PORT: "6379"
  PROPERTY_SERVICE_URL: "http://property-service.property.svc.cluster.local:8080"
  RENTAL_SERVICE_URL: "http://rental-service.rental.svc.cluster.local:8080"

---
apiVersion: v1
kind: Secret
metadata:
  name: maintenance-secrets
  namespace: maintenance
type: Opaque
data:
  DB_PASSWORD: <base64-encoded-password>
  REDIS_PASSWORD: <base64-encoded-password>
  JWT_SECRET: <base64-encoded-jwt-secret>
  AWS_ACCESS_KEY_ID: <base64-encoded-access-key>
  AWS_SECRET_ACCESS_KEY: <base64-encoded-secret-key>
  SENTRY_DSN: <base64-encoded-sentry-dsn>
```

### Deployment

```yaml
# k8s/deployment.yml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: maintenance-api
  namespace: maintenance
  labels:
    app: maintenance-api
    version: v1
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 1
      maxSurge: 1
  selector:
    matchLabels:
      app: maintenance-api
  template:
    metadata:
      labels:
        app: maintenance-api
        version: v1
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "9090"
        prometheus.io/path: "/metrics"
    spec:
      serviceAccountName: maintenance-api
      securityContext:
        runAsNonRoot: true
        runAsUser: 65534
        fsGroup: 65534
      containers:
      - name: maintenance-api
        image: maagi/maintenance-api:v1.0.0
        imagePullPolicy: IfNotPresent
        ports:
        - containerPort: 8080
          name: http
          protocol: TCP
        - containerPort: 9090
          name: metrics
          protocol: TCP
        envFrom:
        - configMapRef:
            name: maintenance-config
        - secretRef:
            name: maintenance-secrets
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
          timeoutSeconds: 5
          failureThreshold: 3
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
          timeoutSeconds: 3
          failureThreshold: 3
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          capabilities:
            drop:
            - ALL
        volumeMounts:
        - name: tmp
          mountPath: /tmp
        - name: cache
          mountPath: /cache
      volumes:
      - name: tmp
        emptyDir: {}
      - name: cache
        emptyDir: {}
      affinity:
        podAntiAffinity:
          preferredDuringSchedulingIgnoredDuringExecution:
          - weight: 100
            podAffinityTerm:
              labelSelector:
                matchExpressions:
                - key: app
                  operator: In
                  values:
                  - maintenance-api
              topologyKey: kubernetes.io/hostname
```

### Service and Ingress

```yaml
# k8s/service.yml
apiVersion: v1
kind: Service
metadata:
  name: maintenance-api-service
  namespace: maintenance
  labels:
    app: maintenance-api
spec:
  type: ClusterIP
  ports:
  - port: 8080
    targetPort: 8080
    protocol: TCP
    name: http
  - port: 9090
    targetPort: 9090
    protocol: TCP
    name: metrics
  selector:
    app: maintenance-api

---
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: maintenance-api-ingress
  namespace: maintenance
  annotations:
    kubernetes.io/ingress.class: nginx
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/use-regex: "true"
    nginx.ingress.kubernetes.io/rate-limit: "100"
    nginx.ingress.kubernetes.io/rate-limit-window: "1m"
    cert-manager.io/cluster-issuer: letsencrypt-prod
spec:
  tls:
  - hosts:
    - api.maagi.com
    secretName: maagi-api-tls
  rules:
  - host: api.maagi.com
    http:
      paths:
      - path: /api/v1/maintenance
        pathType: Prefix
        backend:
          service:
            name: maintenance-api-service
            port:
              number: 8080
```

### Horizontal Pod Autoscaler

```yaml
# k8s/hpa.yml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: maintenance-api-hpa
  namespace: maintenance
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: maintenance-api
  minReplicas: 3
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 300
      policies:
      - type: Percent
        value: 10
        periodSeconds: 60
    scaleUp:
      stabilizationWindowSeconds: 0
      policies:
      - type: Percent
        value: 100
        periodSeconds: 15
      - type: Pods
        value: 4
        periodSeconds: 15
      selectPolicy: Max
```

## Database Deployment

### PostgreSQL on Kubernetes

```yaml
# k8s/postgres.yml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: postgres-pvc
  namespace: maintenance
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 100Gi
  storageClassName: ssd

---
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: postgres
  namespace: maintenance
spec:
  serviceName: postgres
  replicas: 1
  selector:
    matchLabels:
      app: postgres
  template:
    metadata:
      labels:
        app: postgres
    spec:
      containers:
      - name: postgres
        image: postgres:15-alpine
        ports:
        - containerPort: 5432
        env:
        - name: POSTGRES_DB
          value: maagi_maintenance_prod
        - name: POSTGRES_USER
          value: maintenance_user
        - name: POSTGRES_PASSWORD
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: password
        - name: PGDATA
          value: /var/lib/postgresql/data/pgdata
        volumeMounts:
        - name: postgres-storage
          mountPath: /var/lib/postgresql/data
        resources:
          requests:
            memory: "1Gi"
            cpu: "500m"
          limits:
            memory: "2Gi"
            cpu: "1000m"
        livenessProbe:
          exec:
            command:
            - pg_isready
            - -h
            - localhost
            - -U
            - maintenance_user
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          exec:
            command:
            - pg_isready
            - -h
            - localhost
            - -U
            - maintenance_user
          initialDelaySeconds: 5
          periodSeconds: 5
      volumes:
      - name: postgres-storage
        persistentVolumeClaim:
          claimName: postgres-pvc

---
apiVersion: v1
kind: Service
metadata:
  name: postgres-service
  namespace: maintenance
spec:
  type: ClusterIP
  ports:
  - port: 5432
    targetPort: 5432
  selector:
    app: postgres
```

## Monitoring and Observability

### Prometheus Configuration

```yaml
# k8s/prometheus-config.yml
apiVersion: v1
kind: ConfigMap
metadata:
  name: prometheus-config
  namespace: monitoring
data:
  prometheus.yml: |
    global:
      scrape_interval: 15s
      evaluation_interval: 15s
    
    rule_files:
      - "/etc/prometheus/rules/*.yml"
    
    scrape_configs:
    - job_name: 'maintenance-api'
      kubernetes_sd_configs:
      - role: pod
        namespaces:
          names:
          - maintenance
      relabel_configs:
      - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_scrape]
        action: keep
        regex: true
      - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_path]
        action: replace
        target_label: __metrics_path__
        regex: (.+)
      - source_labels: [__address__, __meta_kubernetes_pod_annotation_prometheus_io_port]
        action: replace
        regex: ([^:]+)(?::\d+)?;(\d+)
        replacement: $1:$2
        target_label: __address__
      - action: labelmap
        regex: __meta_kubernetes_pod_label_(.+)
      - source_labels: [__meta_kubernetes_namespace]
        action: replace
        target_label: kubernetes_namespace
      - source_labels: [__meta_kubernetes_pod_name]
        action: replace
        target_label: kubernetes_pod_name

---
apiVersion: v1
kind: ConfigMap
metadata:
  name: prometheus-rules
  namespace: monitoring
data:
  maintenance.yml: |
    groups:
    - name: maintenance.rules
      rules:
      - alert: MaintenanceAPIDown
        expr: up{job="maintenance-api"} == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Maintenance API is down"
          description: "Maintenance API has been down for more than 1 minute."
      
      - alert: MaintenanceAPIHighErrorRate
        expr: |
          (
            rate(http_requests_total{job="maintenance-api",status=~"5.."}[5m]) /
            rate(http_requests_total{job="maintenance-api"}[5m])
          ) > 0.05
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High error rate in Maintenance API"
          description: "Error rate is {{ $value | humanizePercentage }} for more than 5 minutes."
      
      - alert: MaintenanceAPIHighLatency
        expr: |
          histogram_quantile(0.95, rate(http_request_duration_seconds_bucket{job="maintenance-api"}[5m])) > 1
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High latency in Maintenance API"
          description: "95th percentile latency is {{ $value }}s for more than 5 minutes."
```

### Grafana Dashboard

```json
{
  "dashboard": {
    "id": null,
    "title": "Maintenance Module Dashboard",
    "tags": ["maintenance", "api"],
    "timezone": "browser",
    "panels": [
      {
        "id": 1,
        "title": "Request Rate",
        "type": "stat",
        "targets": [
          {
            "expr": "sum(rate(http_requests_total{job=\"maintenance-api\"}[5m]))",
            "legendFormat": "Requests/sec"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "unit": "reqps"
          }
        }
      },
      {
        "id": 2,
        "title": "Error Rate",
        "type": "stat",
        "targets": [
          {
            "expr": "sum(rate(http_requests_total{job=\"maintenance-api\",status=~\"5..\"}[5m])) / sum(rate(http_requests_total{job=\"maintenance-api\"}[5m])) * 100",
            "legendFormat": "Error Rate %"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "unit": "percent",
            "thresholds": {
              "steps": [
                {"color": "green", "value": null},
                {"color": "yellow", "value": 1},
                {"color": "red", "value": 5}
              ]
            }
          }
        }
      },
      {
        "id": 3,
        "title": "Response Time",
        "type": "timeseries",
        "targets": [
          {
            "expr": "histogram_quantile(0.50, rate(http_request_duration_seconds_bucket{job=\"maintenance-api\"}[5m]))",
            "legendFormat": "50th percentile"
          },
          {
            "expr": "histogram_quantile(0.95, rate(http_request_duration_seconds_bucket{job=\"maintenance-api\"}[5m]))",
            "legendFormat": "95th percentile"
          },
          {
            "expr": "histogram_quantile(0.99, rate(http_request_duration_seconds_bucket{job=\"maintenance-api\"}[5m]))",
            "legendFormat": "99th percentile"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "unit": "s"
          }
        }
      }
    ],
    "time": {
      "from": "now-1h",
      "to": "now"
    },
    "refresh": "30s"
  }
}
```

## Migration Strategy

### Database Migrations

```go
// migrations/001_initial_schema.up.sql
BEGIN;

CREATE SCHEMA IF NOT EXISTS maintenance;
SET search_path TO maintenance, public;

-- Enable extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Create tables
-- (Include all table creation statements from database schema)

-- Create indexes
-- (Include all index creation statements)

-- Enable RLS
-- (Include all RLS policy statements)

COMMIT;
```

### Migration Runner

```go
// cmd/migrate/main.go
package main

import (
    "database/sql"
    "flag"
    "log"
    "os"
    
    "github.com/golang-migrate/migrate/v4"
    "github.com/golang-migrate/migrate/v4/database/postgres"
    _ "github.com/golang-migrate/migrate/v4/source/file"
    _ "github.com/lib/pq"
)

func main() {
    var (
        direction = flag.String("direction", "up", "Migration direction (up/down)")
        steps     = flag.Int("steps", 0, "Number of migration steps (0 = all)")
    )
    flag.Parse()
    
    databaseURL := os.Getenv("DATABASE_URL")
    if databaseURL == "" {
        log.Fatal("DATABASE_URL environment variable is required")
    }
    
    db, err := sql.Open("postgres", databaseURL)
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    defer db.Close()
    
    driver, err := postgres.WithInstance(db, &postgres.Config{})
    if err != nil {
        log.Fatal("Failed to create migration driver:", err)
    }
    
    m, err := migrate.NewWithDatabaseInstance(
        "file://migrations",
        "postgres", driver)
    if err != nil {
        log.Fatal("Failed to create migration instance:", err)
    }
    
    switch *direction {
    case "up":
        if *steps > 0 {
            err = m.Steps(*steps)
        } else {
            err = m.Up()
        }
    case "down":
        if *steps > 0 {
            err = m.Steps(-*steps)
        } else {
            err = m.Down()
        }
    default:
        log.Fatal("Invalid direction. Use 'up' or 'down'")
    }
    
    if err != nil && err != migrate.ErrNoChange {
        log.Fatal("Migration failed:", err)
    }
    
    log.Println("Migration completed successfully")
}
```

### Kubernetes Migration Job

```yaml
# k8s/migration-job.yml
apiVersion: batch/v1
kind: Job
metadata:
  name: maintenance-migration
  namespace: maintenance
spec:
  template:
    spec:
      restartPolicy: Never
      containers:
      - name: migration
        image: maagi/maintenance-api:v1.0.0
        command: ["/maintenance-api", "migrate"]
        envFrom:
        - configMapRef:
            name: maintenance-config
        - secretRef:
            name: maintenance-secrets
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "256Mi"
            cpu: "200m"
  backoffLimit: 3
```

## CI/CD Pipeline

### GitHub Actions

```yaml
# .github/workflows/deploy.yml
name: Deploy Maintenance Module

on:
  push:
    branches: [main]
    paths: ['internal/modules/maintenance/**']

env:
  REGISTRY: ghcr.io
  IMAGE_NAME: maagi/maintenance-api

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Go
      uses: actions/setup-go@v3
      with:
        go-version: 1.25.1
    
    - name: Run tests
      run: |
        go test -v -race ./internal/modules/maintenance/...
        go test -v -tags=integration ./tests/integration/...

  build:
    needs: test
    runs-on: ubuntu-latest
    outputs:
      image: ${{ steps.image.outputs.image }}
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Docker Buildx
      uses: docker/setup-buildx-action@v2
    
    - name: Log in to Container Registry
      uses: docker/login-action@v2
      with:
        registry: ${{ env.REGISTRY }}
        username: ${{ github.actor }}
        password: ${{ secrets.GITHUB_TOKEN }}
    
    - name: Build and push image
      id: image
      uses: docker/build-push-action@v4
      with:
        context: .
        push: true
        tags: |
          ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}:latest
          ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}:${{ github.sha }}
        cache-from: type=gha
        cache-to: type=gha,mode=max

  deploy-staging:
    needs: build
    runs-on: ubuntu-latest
    environment: staging
    steps:
    - uses: actions/checkout@v3
    
    - name: Configure kubectl
      uses: azure/k8s-set-context@v1
      with:
        method: kubeconfig
        kubeconfig: ${{ secrets.STAGING_KUBECONFIG }}
    
    - name: Deploy to staging
      run: |
        sed -i 's|IMAGE_TAG|${{ github.sha }}|g' k8s/staging/deployment.yml
        kubectl apply -f k8s/staging/
        kubectl rollout status deployment/maintenance-api -n maintenance-staging

  deploy-production:
    needs: [build, deploy-staging]
    runs-on: ubuntu-latest
    environment: production
    if: github.ref == 'refs/heads/main'
    steps:
    - uses: actions/checkout@v3
    
    - name: Configure kubectl
      uses: azure/k8s-set-context@v1
      with:
        method: kubeconfig
        kubeconfig: ${{ secrets.PRODUCTION_KUBECONFIG }}
    
    - name: Run database migrations
      run: |
        kubectl apply -f k8s/migration-job.yml
        kubectl wait --for=condition=complete job/maintenance-migration -n maintenance --timeout=300s
    
    - name: Deploy to production
      run: |
        sed -i 's|IMAGE_TAG|${{ github.sha }}|g' k8s/production/deployment.yml
        kubectl apply -f k8s/production/
        kubectl rollout status deployment/maintenance-api -n maintenance --timeout=600s
```

## Security Considerations

### Network Policies

```yaml
# k8s/network-policy.yml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: maintenance-api-network-policy
  namespace: maintenance
spec:
  podSelector:
    matchLabels:
      app: maintenance-api
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          name: ingress-nginx
    ports:
    - protocol: TCP
      port: 8080
  - from:
    - namespaceSelector:
        matchLabels:
          name: monitoring
    ports:
    - protocol: TCP
      port: 9090
  egress:
  - to:
    - namespaceSelector:
        matchLabels:
          name: database
    ports:
    - protocol: TCP
      port: 5432
  - to:
    - namespaceSelector:
        matchLabels:
          name: cache
    ports:
    - protocol: TCP
      port: 6379
  - to: []
    ports:
    - protocol: TCP
      port: 53
    - protocol: UDP
      port: 53
```

### Pod Security Policy

```yaml
# k8s/pod-security-policy.yml
apiVersion: policy/v1beta1
kind: PodSecurityPolicy
metadata:
  name: maintenance-api-psp
spec:
  privileged: false
  allowPrivilegeEscalation: false
  requiredDropCapabilities:
    - ALL
  volumes:
    - 'configMap'
    - 'emptyDir'
    - 'projected'
    - 'secret'
    - 'downwardAPI'
    - 'persistentVolumeClaim'
  hostNetwork: false
  hostIPC: false
  hostPID: false
  runAsUser:
    rule: 'MustRunAsNonRoot'
  supplementalGroups:
    rule: 'MustRunAs'
    ranges:
      - min: 1
        max: 65535
  fsGroup:
    rule: 'MustRunAs'
    ranges:
      - min: 1
        max: 65535
  readOnlyRootFilesystem: true
```

## Backup and Recovery

### Database Backup

```bash
#!/bin/bash
# scripts/backup-database.sh

set -e

# Configuration
NAMESPACE="maintenance"
BACKUP_BUCKET="maagi-backups"
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_FILE="maintenance_backup_${DATE}.sql"

# Create backup
kubectl exec -n $NAMESPACE deployment/postgres -- pg_dump \
  -h localhost \
  -U maintenance_user \
  -d maagi_maintenance_prod \
  --no-password \
  --format=custom \
  --no-privileges \
  --no-tablespaces \
  > "/tmp/${BACKUP_FILE}"

# Compress backup
gzip "/tmp/${BACKUP_FILE}"

# Upload to S3
aws s3 cp "/tmp/${BACKUP_FILE}.gz" "s3://${BACKUP_BUCKET}/database/"

# Cleanup local file
rm "/tmp/${BACKUP_FILE}.gz"

echo "Backup completed: ${BACKUP_FILE}.gz"
```

### Automated Backup CronJob

```yaml
# k8s/backup-cronjob.yml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: database-backup
  namespace: maintenance
spec:
  schedule: "0 2 * * *" # Daily at 2 AM
  jobTemplate:
    spec:
      template:
        spec:
          restartPolicy: OnFailure
          containers:
          - name: backup
            image: postgres:15-alpine
            command:
            - /bin/sh
            - -c
            - |
              pg_dump -h postgres-service -U maintenance_user -d maagi_maintenance_prod \
                --no-password --format=custom --no-privileges --no-tablespaces \
                | gzip > /backup/maintenance_backup_$(date +%Y%m%d_%H%M%S).sql.gz
            env:
            - name: PGPASSWORD
              valueFrom:
                secretKeyRef:
                  name: postgres-secret
                  key: password
            volumeMounts:
            - name: backup-storage
              mountPath: /backup
          volumes:
          - name: backup-storage
            persistentVolumeClaim:
              claimName: backup-pvc
```

## Disaster Recovery

### Recovery Procedures

```bash
#!/bin/bash
# scripts/restore-database.sh

set -e

BACKUP_FILE=$1
NAMESPACE="maintenance"

if [ -z "$BACKUP_FILE" ]; then
    echo "Usage: $0 <backup-file>"
    exit 1
fi

echo "Restoring database from $BACKUP_FILE..."

# Download backup from S3
aws s3 cp "s3://maagi-backups/database/$BACKUP_FILE" "/tmp/"

# Extract if compressed
if [[ $BACKUP_FILE == *.gz ]]; then
    gunzip "/tmp/$BACKUP_FILE"
    BACKUP_FILE=${BACKUP_FILE%.gz}
fi

# Restore database
kubectl exec -n $NAMESPACE -i deployment/postgres -- psql \
  -h localhost \
  -U maintenance_user \
  -d maagi_maintenance_prod \
  < "/tmp/$BACKUP_FILE"

echo "Database restored successfully"
```

## Performance Optimization

### Resource Requests and Limits

```yaml
# Optimized resource configuration
resources:
  requests:
    memory: "256Mi"
    cpu: "200m"
    ephemeral-storage: "1Gi"
  limits:
    memory: "1Gi"
    cpu: "1000m"
    ephemeral-storage: "2Gi"
```

### JVM Tuning (if applicable)

```yaml
env:
- name: GOMAXPROCS
  valueFrom:
    resourceFieldRef:
      resource: limits.cpu
- name: GOMEMLIMIT
  valueFrom:
    resourceFieldRef:
      resource: limits.memory
```

## Troubleshooting

### Common Issues

1. **Pod CrashLoopBackOff**
   ```bash
   kubectl logs -n maintenance deployment/maintenance-api
   kubectl describe pod -n maintenance <pod-name>
   ```

2. **Database Connection Issues**
   ```bash
   kubectl exec -n maintenance deployment/maintenance-api -- nc -zv postgres-service 5432
   ```

3. **High Memory Usage**
   ```bash
   kubectl top pods -n maintenance
   kubectl exec -n maintenance <pod-name> -- ps aux
   ```

4. **Network Connectivity**
   ```bash
   kubectl exec -n maintenance deployment/maintenance-api -- nslookup postgres-service
   ```

### Debugging Commands

```bash
# Get pod logs
kubectl logs -f -n maintenance deployment/maintenance-api

# Exec into pod
kubectl exec -it -n maintenance deployment/maintenance-api -- /bin/sh

# Port forward for local debugging
kubectl port-forward -n maintenance service/maintenance-api-service 8080:8080

# Check resource usage
kubectl top pods -n maintenance
kubectl top nodes

# Check events
kubectl get events -n maintenance --sort-by=.metadata.creationTimestamp
```

## Maintenance Operations

### Rolling Updates

```bash
# Update deployment image
kubectl set image deployment/maintenance-api maintenance-api=maagi/maintenance-api:v1.1.0 -n maintenance

# Check rollout status
kubectl rollout status deployment/maintenance-api -n maintenance

# Rollback if needed
kubectl rollout undo deployment/maintenance-api -n maintenance
```

### Scaling

```bash
# Manual scaling
kubectl scale deployment maintenance-api --replicas=5 -n maintenance

# Check HPA status
kubectl get hpa -n maintenance
kubectl describe hpa maintenance-api-hpa -n maintenance
```

This comprehensive deployment guide covers all aspects of deploying the Maintenance Module from development to production, including security, monitoring, backup, and disaster recovery procedures.
