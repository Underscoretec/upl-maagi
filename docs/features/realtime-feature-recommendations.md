# Real-time Feature Implementation Recommendations for MAAGI

## Executive Summary

After analyzing the current MAAGI architecture with NATS JetStream as the event backbone, I recommend implementing a **hybrid approach** using **WebSockets with NATS as the backend message broker**. This provides the best balance of real-time performance, scalability, and developer experience.

## Current State Analysis

### Existing Infrastructure
- **NATS JetStream**: Already implemented and operational
- **Event-Driven Architecture**: Complete event system with domain events
- **Multi-tenant Support**: Row-level security and tenant isolation
- **JWT Authentication**: Bearer token-based auth system
- **Gin Framework**: HTTP router with middleware support

### Gap Analysis
- ❌ No WebSocket implementation
- ❌ No real-time client communication layer
- ❌ No SSE (Server-Sent Events) endpoints
- ❌ No real-time notification delivery
- ❌ No live dashboard updates

## Real-time Technology Options Evaluation

### Option 1: WebSockets + NATS (⭐ RECOMMENDED)

**Architecture:**
```
Client <--> WebSocket <--> Go Server <--> NATS JetStream <--> Services
```

**Pros:**
- ✅ Full-duplex bidirectional communication
- ✅ Low latency (sub-millisecond)
- ✅ Wide browser support
- ✅ Supports binary data
- ✅ Perfect for chat, live updates, collaborative features
- ✅ Can leverage existing NATS infrastructure
- ✅ Scales horizontally with NATS clustering

**Cons:**
- ❌ More complex than SSE
- ❌ Requires connection management
- ❌ Needs reconnection logic

**Implementation Complexity:** Medium-High

### Option 2: Server-Sent Events (SSE) + NATS

**Architecture:**
```
Client <-- SSE <-- Go Server <--> NATS JetStream <--> Services
```

**Pros:**
- ✅ Simple to implement
- ✅ Auto-reconnection built-in
- ✅ Works over HTTP/2
- ✅ Good for one-way notifications
- ✅ Lower server resource usage

**Cons:**
- ❌ Unidirectional only (server to client)
- ❌ Limited to text data
- ❌ 6 connection limit per browser
- ❌ Not suitable for chat or bidirectional features

**Implementation Complexity:** Low

### Option 3: NATS WebSocket Direct

**Architecture:**
```
Client <--> NATS.ws <--> NATS Server <--> Services
```

**Pros:**
- ✅ Direct NATS connection from browser
- ✅ Minimal backend code
- ✅ Built-in pub/sub patterns
- ✅ Native NATS features

**Cons:**
- ❌ Exposes NATS directly to clients
- ❌ Complex authorization management
- ❌ Limited client library support
- ❌ Security concerns with direct access

**Implementation Complexity:** Low (but high security risk)

### Option 4: Hybrid Approach (WebSocket + SSE + NATS)

**Architecture:**
```
Chat/Collaboration: Client <--> WebSocket <--> Server <--> NATS
Notifications: Client <-- SSE <-- Server <--> NATS  
```

**Pros:**
- ✅ Best tool for each use case
- ✅ Optimal resource usage
- ✅ Gradual implementation possible

**Cons:**
- ❌ More complex architecture
- ❌ Multiple protocols to maintain

## Recommended Architecture

### Primary Recommendation: WebSocket + NATS Hub Pattern

```go
// Proposed Architecture Components

1. WebSocket Hub (Central Manager)
   - Manages all WebSocket connections
   - Routes messages between clients and NATS
   - Handles authentication and authorization
   - Implements connection pooling

2. NATS Integration Layer
   - Subscribes to relevant NATS subjects
   - Publishes client messages to NATS
   - Handles message transformation

3. Client Connection Manager
   - Tracks active connections per tenant
   - Implements presence detection
   - Handles reconnection logic

4. Message Protocol
   - JSON-based message format
   - Event types matching domain events
   - Request/Response correlation
```

### Implementation Phases

#### Phase 1: Core WebSocket Infrastructure (Week 1)
```go
// Core components to implement

1. WebSocket Hub Service
   - Connection management
   - Message routing
   - Authentication middleware

2. NATS Bridge
   - Subscribe to domain events
   - Transform and forward to clients

3. Client SDK
   - JavaScript/TypeScript client
   - Auto-reconnection
   - Message queuing
```

#### Phase 2: Real-time Features (Week 2)
```go
// Feature implementation

1. Live Notifications
   - Property updates
   - New messages
   - System alerts

2. Live Dashboard
   - Real-time metrics
   - Activity feed
   - Online users

3. Property Viewing Updates
   - Live availability
   - Instant booking confirmations
```

#### Phase 3: Advanced Features (Week 3-4)
```go
// Advanced capabilities

1. Real-time Chat
   - Agent-client messaging
   - Group conversations
   - Message history

2. Collaborative Features
   - Live document editing
   - Shared property viewing
   - Real-time annotations

3. Live Tracking
   - Maintenance request progress
   - Payment status updates
   - Document upload progress
```

## Technical Implementation Details

### 1. WebSocket Hub Architecture

```go
package realtime

import (
    "github.com/gorilla/websocket"
    "github.com/nats-io/nats.go"
)

type Hub struct {
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
    natsConn   *nats.Conn
    tenants    map[string]map[*Client]bool
}

type Client struct {
    hub      *Hub
    conn     *websocket.Conn
    send     chan []byte
    tenantID string
    userID   string
    roles    []string
}

type Message struct {
    Type      string                 `json:"type"`
    Topic     string                 `json:"topic"`
    Data      interface{}            `json:"data"`
    TenantID  string                 `json:"tenant_id"`
    Timestamp int64                  `json:"timestamp"`
}
```

### 2. NATS Event Bridge

```go
package realtime

type NATSBridge struct {
    hub      *Hub
    nc       *nats.Conn
    js       nats.JetStreamContext
    handlers map[string]EventHandler
}

func (b *NATSBridge) SubscribeToEvents() error {
    // Subscribe to relevant NATS subjects
    subjects := []string{
        "property.>",
        "user.>",
        "maintenance.>",
        "rental.>",
        "financial.>",
    }
    
    for _, subject := range subjects {
        _, err := b.js.Subscribe(subject, b.handleNATSMessage)
        if err != nil {
            return err
        }
    }
    return nil
}

func (b *NATSBridge) handleNATSMessage(msg *nats.Msg) {
    // Route NATS messages to WebSocket clients
    b.hub.BroadcastToTenant(msg.Subject, msg.Data)
}
```

### 3. Authentication & Security

```go
package realtime

func AuthenticateWebSocket(c *gin.Context) (*Claims, error) {
    // Extract JWT from query parameter or header
    token := c.Query("token")
    if token == "" {
        token = c.GetHeader("Authorization")
    }
    
    // Validate JWT and extract claims
    claims, err := ValidateToken(token)
    if err != nil {
        return nil, err
    }
    
    // Verify tenant access
    if !HasTenantAccess(claims.TenantID, claims.UserID) {
        return nil, ErrUnauthorized
    }
    
    return claims, nil
}
```

### 4. Client Implementation Example

```typescript
// TypeScript Client SDK

class MAAGIRealtimeClient {
    private ws: WebSocket;
    private subscriptions: Map<string, Function[]>;
    private reconnectAttempts: number = 0;
    
    constructor(private url: string, private token: string) {
        this.subscriptions = new Map();
        this.connect();
    }
    
    private connect(): void {
        this.ws = new WebSocket(`${this.url}?token=${this.token}`);
        
        this.ws.onopen = () => {
            console.log('Connected to MAAGI Realtime');
            this.reconnectAttempts = 0;
            this.resubscribe();
        };
        
        this.ws.onmessage = (event) => {
            const message = JSON.parse(event.data);
            this.handleMessage(message);
        };
        
        this.ws.onclose = () => {
            this.reconnect();
        };
    }
    
    public subscribe(topic: string, callback: Function): void {
        if (!this.subscriptions.has(topic)) {
            this.subscriptions.set(topic, []);
        }
        this.subscriptions.get(topic)!.push(callback);
        
        // Send subscription request to server
        this.send({
            type: 'subscribe',
            topic: topic
        });
    }
    
    public publish(topic: string, data: any): void {
        this.send({
            type: 'publish',
            topic: topic,
            data: data
        });
    }
}
```

## Performance Considerations

### Scalability Metrics
- **Target:** 10,000 concurrent connections per server
- **Message throughput:** 100,000 messages/second
- **Latency:** < 100ms for 95% of messages
- **Reconnection time:** < 5 seconds

### Resource Requirements
```yaml
# Per 1000 concurrent connections
CPU: 2 cores
Memory: 2GB RAM
Network: 10 Mbps
NATS Storage: 100MB (for persistence)
```

### Load Balancing Strategy
```nginx
# Nginx configuration for WebSocket load balancing
upstream websocket_backend {
    ip_hash;  # Sticky sessions for WebSocket
    server backend1:8080;
    server backend2:8080;
    server backend3:8080;
}

location /ws {
    proxy_pass http://websocket_backend;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_set_header X-Real-IP $remote_addr;
    proxy_read_timeout 86400;
}
```

## Security Recommendations

### 1. Authentication
- Use JWT tokens for initial WebSocket authentication
- Implement token refresh mechanism
- Validate permissions for each message type

### 2. Rate Limiting
```go
type RateLimiter struct {
    requests map[string][]time.Time
    limit    int
    window   time.Duration
}

func (rl *RateLimiter) Allow(clientID string) bool {
    // Implement sliding window rate limiting
    // 100 messages per minute per client
}
```

### 3. Message Validation
- Validate all incoming messages
- Sanitize data before broadcasting
- Implement message size limits

### 4. Encryption
- Use WSS (WebSocket Secure) in production
- Implement end-to-end encryption for sensitive data

## Monitoring & Observability

### Metrics to Track
```go
// Prometheus metrics
websocket_connections_total
websocket_messages_sent_total
websocket_messages_received_total
websocket_errors_total
websocket_latency_histogram
nats_bridge_messages_processed
```

### Logging Strategy
```go
// Structured logging for real-time events
logger.Info("websocket_event", 
    zap.String("event", "connection_established"),
    zap.String("tenant_id", tenantID),
    zap.String("user_id", userID),
    zap.Duration("connection_time", duration),
)
```

## Testing Strategy

### Unit Tests
- Hub message routing
- NATS bridge functionality
- Authentication logic
- Rate limiting

### Integration Tests
- End-to-end message flow
- Reconnection scenarios
- Multi-tenant isolation
- Load testing

### Performance Tests
```bash
# Using Artillery for WebSocket load testing
artillery quick --count 1000 --num 100 wss://api.maagi.com/ws
```

## Implementation Timeline

### Week 1: Foundation
- [ ] WebSocket Hub implementation
- [ ] NATS Bridge setup
- [ ] Basic authentication
- [ ] Simple message routing

### Week 2: Core Features
- [ ] Live notifications
- [ ] Dashboard updates
- [ ] Property updates
- [ ] Client SDK

### Week 3: Advanced Features
- [ ] Real-time chat
- [ ] Presence detection
- [ ] Message history
- [ ] Collaborative features

### Week 4: Production Readiness
- [ ] Performance optimization
- [ ] Security hardening
- [ ] Monitoring setup
- [ ] Documentation

## Alternative: Quick SSE Implementation

If you need a quicker solution for one-way notifications:

```go
func (h *NotificationHandler) StreamNotifications(c *gin.Context) {
    c.Header("Content-Type", "text/event-stream")
    c.Header("Cache-Control", "no-cache")
    c.Header("Connection", "keep-alive")
    
    clientChan := make(chan string)
    h.hub.Register(clientChan)
    defer h.hub.Unregister(clientChan)
    
    c.Stream(func(w io.Writer) bool {
        select {
        case msg := <-clientChan:
            c.SSEvent("message", msg)
            return true
        case <-c.Request.Context().Done():
            return false
        }
    })
}
```

## Conclusion

### Recommended Approach: WebSocket + NATS
This provides the most flexible and scalable solution for MAAGI's real-time needs:

1. **Immediate Implementation**: WebSocket Hub with NATS bridge
2. **Quick Win**: SSE for simple notifications (optional)
3. **Long-term**: Full WebSocket implementation with all features

### Key Success Factors
- Leverage existing NATS infrastructure
- Maintain multi-tenant security
- Ensure horizontal scalability
- Provide excellent developer experience

### Next Steps
1. Review and approve architecture
2. Set up development environment
3. Implement Phase 1 (Core Infrastructure)
4. Deploy to staging for testing
5. Gradual rollout to production

## Appendix: Required Dependencies

```bash
# Add to go.mod
go get github.com/gorilla/websocket
go get github.com/centrifugal/centrifuge-go
go get github.com/olahol/melody  # Alternative WebSocket framework
```

## References
- [NATS WebSocket Documentation](https://docs.nats.io/running-a-nats-service/configuration/websocket)
- [Gorilla WebSocket](https://github.com/gorilla/websocket)
- [Gin SSE Support](https://github.com/gin-gonic/gin#server-sent-events)
- [WebSocket Security Best Practices](https://owasp.org/www-project-web-security-testing-guide/)