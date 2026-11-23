# gRPC Audit Logging Architecture Design

## Overview

This document outlines the architecture for a comprehensive gRPC-based audit logging system for the MAAGI real estate management platform. The system provides unified audit tracking across both REST and gRPC communications with enhanced performance, security, and centralized management.

## Current State Analysis

### Problems with Current Audit System
1. **Interface Mismatches**: Multiple method signature conflicts between `UserActivityService` and `UserActivityServiceInterface`
2. **Disabled Functionality**: Audit logging completely disabled due to compilation errors
3. **Fragmented Approach**: REST-only audit middleware with no gRPC coverage
4. **False Logging**: Startup logs claim audit is "enabled" when it's actually disabled
5. **Performance Concerns**: Interface dependencies causing architectural bottlenecks

### Specific Interface Issues Identified
- `GetAuditTrail`: Parameter signature mismatch (string vs domain.ID)
- `GetTopActions`: Time parameter type mismatch (time.Time vs int)
- Additional methods with similar interface compliance issues

## Proposed gRPC Audit Logging Architecture

### 1. High-Level Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   REST Client   │    │   gRPC Client   │    │   Web Client    │
└─────────┬───────┘    └─────────┬───────┘    └─────────┬───────┘
          │                      │                      │
          ▼                      ▼                      ▼
┌─────────────────────────────────────────────────────────────────┐
│                    API Gateway Layer                            │
│  ┌─────────────────┐              ┌─────────────────┐          │
│  │  REST Endpoints │              │  gRPC Services  │          │
│  │                 │              │                 │          │
│  │ • Auth APIs     │              │ • UserService   │          │
│  │ • Property APIs │              │ • AuthService   │          │
│  │ • Financial APIs│              │ • PropertyService│         │
│  └─────────────────┘              └─────────────────┘          │
└─────────┬───────────────────────────────────┬───────────────────┘
          │                                   │
          ▼                                   ▼
┌─────────────────────────────────────────────────────────────────┐
│                  Unified Audit Layer                            │
│                                                                 │
│  ┌─────────────────┐              ┌─────────────────┐          │
│  │REST Audit       │              │gRPC Audit       │          │
│  │Middleware       │              │Interceptor      │          │
│  │                 │              │                 │          │
│  │• Request/Response│              │• Method Tracking│          │
│  │• User Context   │              │• Performance    │          │
│  │• Performance    │              │• Error Tracking │          │
│  └─────────┬───────┘              └─────────┬───────┘          │
│            │                                │                  │
│            └──────────┬──────────────────────┘                  │
│                       │                                         │
│            ┌─────────────────┐                                  │
│            │  Audit Event    │                                  │
│            │  Processor      │                                  │
│            │                 │                                  │
│            │ • Event         │                                  │
│            │   Normalization │                                  │
│            │ • Enrichment    │                                  │
│            │ • Validation    │                                  │
│            └─────────┬───────┘                                  │
└──────────────────────┼─────────────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────────────┐
│                   Storage & Analytics Layer                     │
│                                                                 │
│  ┌─────────────────┐              ┌─────────────────┐          │
│  │  Audit Event    │              │  Analytics &    │          │
│  │  Storage        │              │  Reporting      │          │
│  │                 │              │                 │          │
│  │ • PostgreSQL    │              │ • Real-time     │          │
│  │ • Time-series   │              │   Dashboards    │          │
│  │ • Partitioning  │              │ • Compliance    │          │
│  │ • Retention     │              │   Reports       │          │
│  └─────────────────┘              └─────────────────┘          │
└─────────────────────────────────────────────────────────────────┘
```

### 2. Core Components

#### 2.1 gRPC Audit Interceptor
- **Unary Interceptor**: Tracks single request/response operations
- **Stream Interceptor**: Handles bidirectional and streaming operations
- **Performance Monitoring**: Request duration, payload size, throughput
- **Error Tracking**: Comprehensive error context and stack traces
- **Security Events**: Authentication failures, authorization violations

#### 2.2 Audit Event Schema (Protobuf)
```protobuf
message AuditEvent {
  string event_id = 1;
  string correlation_id = 2;
  google.protobuf.Timestamp timestamp = 3;
  
  // Service Context
  string service_name = 4;
  string method_name = 5;
  string protocol = 6;  // "grpc" or "rest"
  
  // User Context
  string user_id = 7;
  string tenant_id = 8;
  string session_id = 9;
  
  // Request Context
  AuditRequest request = 10;
  AuditResponse response = 11;
  
  // Performance Metrics
  int64 duration_ms = 12;
  int64 request_size_bytes = 13;
  int64 response_size_bytes = 14;
  
  // Security Context
  SecurityContext security = 15;
  
  // Metadata
  map<string, string> metadata = 16;
  repeated string tags = 17;
}
```

#### 2.3 Unified Event Processing Pipeline
1. **Event Collection**: Both REST and gRPC audit data
2. **Normalization**: Convert to common audit event format
3. **Enrichment**: Add user context, geolocation, device info
4. **Validation**: Schema validation and data integrity checks
5. **Storage**: Persistent storage with efficient querying
6. **Analytics**: Real-time processing for dashboards and alerts

### 3. Technical Implementation Strategy

#### 3.1 gRPC Interceptor Implementation
```go
// Unary Server Interceptor
func AuditUnaryInterceptor(auditService AuditService) grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
        // Pre-processing: Start audit event
        auditEvent := startAuditEvent(ctx, info, req)
        
        // Execute RPC
        start := time.Now()
        resp, err := handler(ctx, req)
        duration := time.Since(start)
        
        // Post-processing: Complete audit event
        completeAuditEvent(auditEvent, resp, err, duration)
        
        // Async audit event storage
        go auditService.RecordEvent(ctx, auditEvent)
        
        return resp, err
    }
}
```

#### 3.2 Database Schema Design
```sql
-- Audit events table with time-series partitioning
CREATE TABLE audit_events (
    event_id UUID PRIMARY KEY,
    correlation_id UUID,
    timestamp TIMESTAMPTZ NOT NULL,
    
    -- Service context
    service_name VARCHAR(100) NOT NULL,
    method_name VARCHAR(100) NOT NULL,
    protocol VARCHAR(10) NOT NULL,
    
    -- User context
    user_id UUID,
    tenant_id UUID NOT NULL,
    session_id UUID,
    
    -- Performance metrics
    duration_ms BIGINT,
    request_size_bytes BIGINT,
    response_size_bytes BIGINT,
    
    -- Status and errors
    status_code INTEGER,
    error_message TEXT,
    
    -- Full event data (JSONB for flexibility)
    event_data JSONB NOT NULL,
    
    -- Indexing for common queries
    CONSTRAINT audit_events_timestamp_check CHECK (timestamp >= NOW() - INTERVAL '2 years')
) PARTITION BY RANGE (timestamp);

-- Indexes for performance
CREATE INDEX idx_audit_events_user_id_timestamp ON audit_events (user_id, timestamp DESC);
CREATE INDEX idx_audit_events_tenant_id_timestamp ON audit_events (tenant_id, timestamp DESC);
CREATE INDEX idx_audit_events_service_method ON audit_events (service_name, method_name);
CREATE INDEX idx_audit_events_correlation_id ON audit_events (correlation_id);
CREATE INDEX idx_audit_events_event_data_gin ON audit_events USING gin (event_data);
```

#### 3.3 Integration Points

**gRPC Server Integration**:
```go
// Add to gRPC server setup in internal/grpc/server/server.go
serverOpts := []grpc.ServerOption{
    // ... existing options
    grpc.UnaryInterceptor(grpc_middleware.ChainUnaryServer(
        // ... existing interceptors
        audit.AuditUnaryInterceptor(auditService),
    )),
    grpc.StreamInterceptor(grpc_middleware.ChainStreamServer(
        // ... existing interceptors  
        audit.AuditStreamInterceptor(auditService),
    )),
}
```

### 4. Performance Characteristics

#### 4.1 Performance Targets
- **Latency Impact**: < 1ms additional latency per request
- **Throughput**: Handle 10,000+ audit events per second
- **Storage Efficiency**: Compressed protobuf serialization
- **Query Performance**: Sub-100ms for typical audit queries

#### 4.2 Scalability Features
- **Async Processing**: Non-blocking audit event recording
- **Batch Operations**: Bulk insert capabilities
- **Partitioning**: Time-based table partitioning
- **Retention Policies**: Automated data lifecycle management

### 5. Security & Compliance

#### 5.1 Security Features
- **Data Encryption**: Audit data encrypted at rest and in transit
- **Access Controls**: Role-based access to audit data
- **Audit Integrity**: Cryptographic signatures for audit events
- **Privacy Protection**: PII masking and tokenization

#### 5.2 Compliance Support
- **GDPR**: Data subject request tracking and fulfillment
- **SOX**: Financial transaction audit trails
- **PCI DSS**: Payment processing audit requirements
- **Custom Compliance**: Configurable retention and reporting

### 6. Monitoring & Observability

#### 6.1 Real-time Dashboards
- **System Health**: Service availability and performance
- **User Activity**: Login patterns, API usage trends
- **Security Events**: Failed authentication attempts, suspicious activity
- **Business Metrics**: Transaction volumes, user engagement

#### 6.2 Alerting & Notifications
- **Security Alerts**: Unauthorized access attempts
- **Performance Alerts**: Service degradation detection
- **Compliance Alerts**: Audit trail gaps or anomalies
- **Business Alerts**: Critical transaction failures

## Implementation Phases

### Phase 1: Core Infrastructure (Week 1)
- [ ] Create audit protobuf definitions
- [ ] Implement basic gRPC interceptors
- [ ] Set up audit event storage schema
- [ ] Basic event recording functionality

### Phase 2: Enhanced Features (Week 2)
- [ ] Advanced event enrichment
- [ ] Performance optimization
- [ ] Security features implementation
- [ ] Comprehensive testing suite

### Phase 3: Integration & Analytics (Week 3)
- [ ] Full system integration
- [ ] Dashboard development
- [ ] Reporting capabilities
- [ ] Production deployment preparation

## Success Metrics

### Technical Metrics
- **Coverage**: 100% of gRPC methods covered
- **Performance**: < 1ms latency impact
- **Reliability**: 99.9% audit event capture rate
- **Storage**: < 50MB per 1M audit events

### Business Metrics
- **Compliance**: 100% audit trail completeness
- **Security**: Real-time threat detection
- **Operations**: Reduced investigation time by 80%
- **Cost**: 60% reduction in audit infrastructure costs

## Risk Mitigation

### Technical Risks
- **Performance Impact**: Async processing and optimization
- **Storage Growth**: Retention policies and compression
- **System Complexity**: Modular design and clear interfaces
- **Integration Issues**: Comprehensive testing and gradual rollout

### Operational Risks
- **Data Loss**: Redundancy and backup strategies
- **Security Breaches**: Encryption and access controls
- **Compliance Gaps**: Regular audits and automated validation
- **Scalability Limits**: Horizontal scaling capabilities

---

**Document Version**: 1.0  
**Last Updated**: 2025-09-11  
**Author**: Claude Code Implementation  
**Status**: Design Phase