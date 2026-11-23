# gRPC Deployment Guide

**Version**: 1.0  
**Date**: 2025-09-11  
**Author**: MAAGI Backend Team  

## Overview

This guide provides step-by-step instructions for deploying the enhanced gRPC services in the MAAGI backend system. It covers development, testing, staging, and production deployment scenarios.

## Prerequisites

### System Requirements
- Go 1.21 or higher
- PostgreSQL 17
- NATS JetStream 2.9+
- Redis 7.0+
- Docker/Podman for containerization

### Dependencies
- gRPC Go libraries
- Protocol Buffers compiler (protoc)
- Buf for protocol buffer management
- Database migrations (Goose)

## Development Environment Setup

### 1. Enable gRPC Development Mode

```bash
# Set environment variables for gRPC development
export GRPC_SERVER_ENABLED=true
export GRPC_SERVER_PORT=9090
export GRPC_SERVER_ADDRESS=localhost:9090

# Enable specific services
export USE_GRPC_USER=true
export USE_GRPC_PROPERTY=true
export USE_GRPC_NOTIFICATION=true

# Set traffic routing (start with 0% for testing)
export GRPC_TRAFFIC_PERCENT=0

# Enable performance optimizations
export ENABLE_COMPRESSION=true
export CONNECTION_POOLING=true
export MAX_CONNECTIONS=50

# Enable monitoring
export ENABLE_METRICS=true
export LOG_GRPC_REQUESTS=true
```

### 2. Start Development Services

```bash
# Start all required services (PostgreSQL, NATS, Redis, etc.)
make dev-services

# Generate Protocol Buffer files
make proto-gen

# Run database migrations
make migrate

# Start the backend with gRPC enabled
make run-local
```

### 3. Verify gRPC Services

```bash
# Check gRPC server health
grpc_health_probe -addr=localhost:9090

# List available services
grpcurl -plaintext localhost:9090 list

# Test a specific service method
grpcurl -plaintext -d '{"email": "test@example.com"}' \
  localhost:9090 user.v1.UserManagementService/GetUserByEmail
```

## Feature Flag Configuration

### 1. Configuration File Setup

Create or update `configs/feature_flags.json`:

```json
{
  "use_grpc_financial": false,
  "use_grpc_auth": false,
  "use_grpc_notify": false,
  "use_grpc_property": false,
  "use_grpc_user": false,
  "grpc_traffic_percent": 0,
  "grpc_server_enabled": false,
  "grpc_server_port": 9090,
  "grpc_server_address": "localhost:9090",
  "enable_fallback": true,
  "fallback_timeout": "5s",
  "circuit_breaker_threshold": 5,
  "enable_metrics": true,
  "enable_tracing": false,
  "log_grpc_requests": true,
  "log_grpc_responses": false,
  "enable_compression": true,
  "connection_pooling": true,
  "max_connections": 50,
  "keepalive_time": "30s",
  "keepalive_timeout": "5s"
}
```

### 2. Runtime Feature Flag Updates

```bash
# Update feature flags via API (if management endpoint is enabled)
curl -X POST http://localhost:8080/api/v1/admin/feature-flags \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d '{
    "use_grpc_user": true,
    "grpc_traffic_percent": 10
  }'
```

### 3. Environment Variable Override

```bash
# Override specific flags via environment variables
export USE_GRPC_USER=true
export GRPC_TRAFFIC_PERCENT=25
export ENABLE_FALLBACK=true

# Restart service to pick up new settings
systemctl restart maagi-backend
```

## Gradual Rollout Strategy

### Phase 1: Monitoring Only (0% Traffic)

```bash
# Enable gRPC server but route no traffic
export GRPC_SERVER_ENABLED=true
export GRPC_TRAFFIC_PERCENT=0
export ENABLE_METRICS=true

# This allows monitoring gRPC service health without affecting traffic
make run-local
```

**Validation:**
- gRPC services start successfully
- Health checks pass
- Metrics are collected
- No impact on existing REST traffic

### Phase 2: Limited Traffic (10% Traffic)

```bash
# Route 10% of traffic to gRPC
export GRPC_TRAFFIC_PERCENT=10
export ENABLE_FALLBACK=true

# Monitor for 24-48 hours
```

**Monitoring:**
- Error rates remain stable
- Response times improve
- No authentication issues
- Circuit breaker remains closed

### Phase 3: Increased Traffic (50% Traffic)

```bash
# Increase to 50% traffic after successful Phase 2
export GRPC_TRAFFIC_PERCENT=50

# Continue monitoring
```

**Validation:**
- Performance improvements are visible
- Error rates remain acceptable
- System resources are stable

### Phase 4: Full Migration (100% Traffic)

```bash
# Full gRPC migration
export GRPC_TRAFFIC_PERCENT=100

# Monitor for stability
```

### Phase 5: REST Deprecation

```bash
# After successful full migration, disable fallback
export ENABLE_FALLBACK=false

# Plan REST endpoint deprecation
```

## Testing Procedures

### Unit Tests

```bash
# Run gRPC-specific unit tests
go test ./internal/grpc/test/... -v

# Run with coverage
go test ./internal/grpc/test/... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

### Integration Tests

```bash
# Start test environment
make test-env

# Run integration tests
make test-integration

# Test specific services
go test -tags=integration ./internal/grpc/test/user_management_integration_test.go
```

### Load Testing

```bash
# Enable load testing mode
export ENABLE_LOAD_TESTING=true
export MAX_CONCURRENCY=100

# Run load tests
./scripts/grpc-load-test.sh

# Monitor performance metrics
./scripts/grpc-metrics.sh
```

### Authentication Testing

```bash
# Test JWT authentication
export TEST_JWT_TOKEN="your-test-token"

# Test with valid token
grpcurl -plaintext \
  -H "authorization: Bearer $TEST_JWT_TOKEN" \
  -d '{"id": "user-123"}' \
  localhost:9090 user.v1.UserManagementService/GetUser

# Test with invalid token (should fail)
grpcurl -plaintext \
  -H "authorization: Bearer invalid-token" \
  -d '{"id": "user-123"}' \
  localhost:9090 user.v1.UserManagementService/GetUser
```

## Production Deployment

### 1. Pre-deployment Checklist

- [ ] All tests pass (unit, integration, load)
- [ ] Security audit completed
- [ ] Performance benchmarks meet requirements
- [ ] Monitoring dashboards configured
- [ ] Rollback procedures documented
- [ ] Database migrations tested
- [ ] TLS certificates configured

### 2. Deployment Steps

#### Step 1: Infrastructure Preparation

```bash
# Update Kubernetes/Docker configurations
kubectl apply -f k8s/grpc-services/

# Verify service mesh configuration
istioctl analyze

# Check resource allocations
kubectl top nodes
kubectl top pods
```

#### Step 2: Database Migrations

```bash
# Run database migrations
kubectl exec -it backend-pod -- make migrate

# Verify schema changes
kubectl exec -it postgres-pod -- psql -U maagi_user -d maagi_db -c "\\dt"
```

#### Step 3: Service Deployment

```bash
# Deploy with gRPC enabled but 0% traffic
kubectl set env deployment/backend-api GRPC_SERVER_ENABLED=true
kubectl set env deployment/backend-api GRPC_TRAFFIC_PERCENT=0

# Wait for deployment to complete
kubectl rollout status deployment/backend-api

# Verify gRPC services are healthy
kubectl exec -it backend-pod -- grpc_health_probe -addr=localhost:9090
```

#### Step 4: Gradual Traffic Routing

```bash
# Phase 1: 10% traffic
kubectl set env deployment/backend-api GRPC_TRAFFIC_PERCENT=10

# Monitor for 2 hours
./scripts/monitor-metrics.sh

# Phase 2: 25% traffic
kubectl set env deployment/backend-api GRPC_TRAFFIC_PERCENT=25

# Continue monitoring...
```

### 3. Production Configuration

#### Kubernetes ConfigMap

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: grpc-config
data:
  feature_flags.json: |
    {
      "grpc_server_enabled": true,
      "grpc_server_port": 9090,
      "grpc_server_address": "0.0.0.0:9090",
      "use_grpc_user": true,
      "use_grpc_property": true,
      "grpc_traffic_percent": 100,
      "enable_fallback": true,
      "enable_compression": true,
      "connection_pooling": true,
      "max_connections": 100,
      "keepalive_time": "30s",
      "keepalive_timeout": "5s",
      "enable_metrics": true,
      "log_grpc_requests": false,
      "log_grpc_responses": false
    }
```

#### Service Definition

```yaml
apiVersion: v1
kind: Service
metadata:
  name: backend-grpc
  labels:
    app: backend-api
spec:
  type: ClusterIP
  ports:
  - name: grpc
    port: 9090
    targetPort: 9090
    protocol: TCP
  selector:
    app: backend-api
```

## Monitoring and Alerting

### 1. Metrics Dashboard

Configure Grafana dashboard with these key metrics:

- gRPC request rate and latency
- Error rates by service
- Connection pool utilization
- Circuit breaker state
- Authentication success/failure rates
- Service mesh health

### 2. Alerting Rules

```yaml
# Prometheus alerting rules
groups:
- name: grpc_alerts
  rules:
  - alert: GRPCHighErrorRate
    expr: rate(grpc_server_handled_total{grpc_code!="OK"}[5m]) > 0.05
    for: 2m
    annotations:
      summary: "High gRPC error rate detected"
    
  - alert: GRPCHighLatency
    expr: histogram_quantile(0.95, rate(grpc_server_handling_seconds_bucket[5m])) > 0.5
    for: 5m
    annotations:
      summary: "gRPC latency is high"
    
  - alert: CircuitBreakerOpen
    expr: circuit_breaker_state{state="open"} > 0
    for: 1m
    annotations:
      summary: "Circuit breaker is open for service"
```

### 3. Log Analysis

```bash
# Monitor gRPC specific logs
kubectl logs -f deployment/backend-api | grep -i grpc

# Check error patterns
kubectl logs deployment/backend-api --previous | grep -i "grpc.*error"

# Monitor authentication logs
kubectl logs deployment/backend-api | grep -i "auth.*grpc"
```

## Troubleshooting

### Common Issues and Solutions

#### 1. Connection Refused Errors

```bash
# Check if gRPC server is running
netstat -tlnp | grep :9090

# Verify firewall rules
iptables -L | grep 9090

# Check service configuration
kubectl describe service backend-grpc
```

#### 2. Authentication Failures

```bash
# Verify JWT token configuration
kubectl logs deployment/backend-api | grep -i "jwt.*error"

# Check auth service connectivity
curl -v http://auth-service:8080/api/v1/auth/validate

# Verify user permissions
kubectl exec -it postgres-pod -- psql -U maagi_user -d maagi_db -c \
  "SELECT * FROM user_management.user_roles WHERE user_id = 'user-id';"
```

#### 3. Performance Issues

```bash
# Check connection pool utilization
kubectl logs deployment/backend-api | grep -i "connection.*pool"

# Monitor resource usage
kubectl top pod backend-api

# Check circuit breaker status
curl http://backend-api:8080/api/v1/admin/circuit-breaker/status
```

#### 4. Protocol Buffer Issues

```bash
# Regenerate proto files
make proto-clean
make proto-gen

# Verify proto file syntax
buf lint proto/

# Check for breaking changes
buf breaking --against '.git#branch=main'
```

### Rollback Procedures

#### Emergency Rollback (Immediate)

```bash
# Disable gRPC traffic routing immediately
kubectl set env deployment/backend-api GRPC_TRAFFIC_PERCENT=0

# Or disable gRPC server entirely
kubectl set env deployment/backend-api GRPC_SERVER_ENABLED=false

# Monitor for traffic return to REST endpoints
./scripts/monitor-rollback.sh
```

#### Planned Rollback

```bash
# Gradual traffic reduction
kubectl set env deployment/backend-api GRPC_TRAFFIC_PERCENT=50
# Wait and monitor...

kubectl set env deployment/backend-api GRPC_TRAFFIC_PERCENT=25
# Wait and monitor...

kubectl set env deployment/backend-api GRPC_TRAFFIC_PERCENT=0
# Verify full rollback
```

## Security Considerations

### 1. TLS Configuration

```bash
# Generate TLS certificates for production
openssl req -x509 -newkey rsa:4096 -keyout server.key -out server.crt -days 365

# Update gRPC server configuration for TLS
export GRPC_TLS_ENABLED=true
export GRPC_TLS_CERT_FILE=/path/to/server.crt
export GRPC_TLS_KEY_FILE=/path/to/server.key
```

### 2. Authentication Security

```bash
# Verify JWT secret configuration
kubectl get secret jwt-secret -o yaml

# Check service-to-service token configuration
kubectl get secret service-tokens -o yaml

# Audit authentication logs
kubectl logs deployment/backend-api | grep -i "auth.*success"
kubectl logs deployment/backend-api | grep -i "auth.*failed"
```

### 3. Network Security

```bash
# Verify service mesh security policies
istioctl auth check

# Check network policies
kubectl get networkpolicies

# Audit inter-service communication
istioctl proxy-status
```

## Performance Optimization

### 1. Connection Pool Tuning

```bash
# Monitor connection utilization
kubectl logs deployment/backend-api | grep -i "connection.*utilization"

# Adjust pool size based on load
kubectl set env deployment/backend-api MAX_CONNECTIONS=200

# Monitor impact
./scripts/monitor-performance.sh
```

### 2. Compression Optimization

```bash
# Enable compression for all services
kubectl set env deployment/backend-api ENABLE_COMPRESSION=true

# Monitor bandwidth usage
kubectl top node --use-protocol-buffers
```

### 3. Circuit Breaker Tuning

```bash
# Adjust circuit breaker thresholds
kubectl set env deployment/backend-api CIRCUIT_BREAKER_THRESHOLD=10

# Monitor circuit breaker behavior
curl http://backend-api:8080/api/v1/admin/circuit-breaker/metrics
```

## Maintenance Procedures

### 1. Service Updates

```bash
# Update gRPC service definitions
kubectl apply -f k8s/grpc-services/

# Rolling update with zero downtime
kubectl rollout restart deployment/backend-api
kubectl rollout status deployment/backend-api
```

### 2. Certificate Rotation

```bash
# Update TLS certificates
kubectl create secret tls grpc-tls --cert=new-server.crt --key=new-server.key

# Restart services to pick up new certificates
kubectl rollout restart deployment/backend-api
```

### 3. Configuration Updates

```bash
# Update feature flags
kubectl patch configmap grpc-config --patch '{"data":{"feature_flags.json":"{...}"}}'

# Restart services if needed
kubectl rollout restart deployment/backend-api
```

## Conclusion

This deployment guide provides comprehensive instructions for deploying gRPC enhancements in the MAAGI backend system. Follow the gradual rollout strategy to minimize risk and ensure stable operation. Monitor key metrics throughout the deployment process and be prepared to rollback if issues arise.

For additional support, consult the implementation report and reach out to the backend architecture team.

---

**Document Version**: 1.0  
**Last Updated**: 2025-09-11  
**Next Review**: 2025-10-11